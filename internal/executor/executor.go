// Package executor consumes Terraform/OpenTofu jobs from the Redis queue and
// runs them against the API state backend. It implements the minimal M3
// execution slice: configuration download, workspace variables, init, plan,
// saved-plan apply, live logs, final logs, state history and job status.
package executor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/jobstatus"
	"github.com/aminbenmansour/terrakube-go/internal/queue"
	"github.com/aminbenmansour/terrakube-go/internal/schedule"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/telemetry"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
	vcsprovider "github.com/aminbenmansour/terrakube-go/internal/vcs"
	"github.com/aminbenmansour/terrakube-go/internal/workloadidentity"
)

const (
	// Group is the Redis consumer group the executor uses on the job stream.
	Group = "terrakube-executor"

	planStepNumber     int32 = 100
	approvalStepNumber int32 = 150
	applyStepNumber    int32 = 200

	maxLogStreamEntries int64 = 200000

	// maxJobAttempts bounds how often a transient failure is retried before
	// the job is marked failed. Attempts are carried in the queue message.
	maxJobAttempts = 3
)

// errJobCancelled reports that the job was cancelled while it was running. It
// is not a failure: the API already stored the cancelled status.
var errJobCancelled = errors.New("job cancelled")

// JobLocker takes an exclusive lease on a job so two executors cannot run the
// same job at the same time.
type JobLocker interface {
	TryLock(ctx context.Context, jobID int64) (release func(), ok bool, err error)
}

// Deps are the collaborators the executor needs.
type Deps struct {
	Store               store.Querier
	Storage             storage.Backend
	Queue               JobQueue
	Locker              JobLocker
	Layout              tfstate.Layout
	Logger              *slog.Logger
	PublicURL           string
	InternalTokenSecret string
	Binary              string
	// OPA is the Open Policy Agent binary used to evaluate policy sets. Empty
	// resolves the policy set's opa_version, falling back to "opa" on PATH.
	OPA string
	// Groovy is the Groovy launcher used for a GROOVY script. Empty falls back
	// to "groovy" on PATH, which the executor image provides.
	Groovy string
	// ToolsRepository is cloned per job into .terrakube/toolsRepository and
	// added to the Groovy classpath and Bash PATH. Empty disables the clone;
	// scripts still run with the directories the workspace provides.
	ToolsRepository string
	// ToolsBranch is the branch of ToolsRepository. Empty uses its default
	// branch.
	ToolsBranch string
	// VCSAllowLocal permits loopback VCS API URLs, as the API's discovery
	// setting does. GitHub App workspace tokens are minted over this API.
	VCSAllowLocal bool
	WorkDir       string
	// TerraformReleasesURL and TofuReleasesURL are the release indexes used to
	// resolve a workspace's version constraint. Empty disables resolution and
	// the CLI on PATH is used, as before.
	TerraformReleasesURL string
	TofuReleasesURL      string
	// VersionDir caches the CLI releases the executor installs. Empty uses
	// <user cache dir>/terrakube/versions.
	VersionDir string
	// AgentID makes this executor a self-hosted agent: it consumes only the
	// jobs of that agent instead of the shared stream.
	AgentID string
	// JobTimeout bounds a single job, including configuration acquisition and
	// every Terraform command. Zero disables the timeout.
	JobTimeout time.Duration
	// StatusEvents streams job status changes so a cancel stops the run within
	// a second. Without it the executor polls the database while a job runs.
	StatusEvents StatusEvents
	// WorkloadIdentity mints dynamic credentials for runs that enable them.
	WorkloadIdentity *workloadidentity.Service
}

// StatusEvents is the job-status bus the API publishes to; jobstatus.Bus
// implements it.
type StatusEvents interface {
	SubscribeJobStatus(ctx context.Context) (<-chan jobstatus.Event, error)
}

// Executor processes jobs from the Redis stream.
type Executor struct {
	deps     Deps
	consumer string

	// retryDelay is the pause before republishing a transiently failed job.
	// It is a field so tests can run without sleeping.
	retryDelay func(attempt int) time.Duration
	// cancelPollInterval is how often a running job's status is checked for
	// cancellation. It is the safety net behind the status bus.
	cancelPollInterval time.Duration
	// claimInterval is how often the executor looks for messages left behind
	// by a dead executor.
	claimInterval time.Duration
	// lockedDelay is how long a run held by a locked workspace waits before it
	// is looked at again. Upstream's scheduler rechecks every 30 seconds.
	lockedDelay time.Duration
	// cache holds the CLI release indexes and the version each PATH binary
	// reported.
	cache *versionCache
	// watchers maps a running job to its cancel function so the status bus can
	// stop the job without a database round trip.
	watchMu  sync.Mutex
	watchers map[int64]context.CancelFunc
}

// New builds an executor.
func New(deps Deps) *Executor {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	host, _ := os.Hostname()
	poll := 2 * time.Second
	if deps.StatusEvents != nil {
		// The bus cancels a run; polling only covers a dropped subscription.
		poll = 30 * time.Second
	}
	return &Executor{
		deps:               deps,
		consumer:           fmt.Sprintf("%s-%d-%s", host, os.Getpid(), uuid.NewString()[:8]),
		retryDelay:         defaultRetryDelay,
		cancelPollInterval: poll,
		claimInterval:      time.Minute,
		lockedDelay:        30 * time.Second,
		cache:              newVersionCache(),
		watchers:           map[int64]context.CancelFunc{},
	}
}

func defaultRetryDelay(attempt int) time.Duration {
	delay := time.Second << attempt
	if delay > 8*time.Second {
		delay = 8 * time.Second
	}
	return delay
}

// Run consumes jobs until the context is cancelled.
func (e *Executor) Run(ctx context.Context) error {
	if runningAsRoot() {
		e.deps.Logger.Warn("executor is running as root; run it as an unprivileged user so a job cannot modify the host")
	}
	if err := cleanupStaleWorkspaces(e.deps.WorkDir, e.staleWorkspaceAge()); err != nil {
		e.deps.Logger.Warn("could not clean stale job workspaces", "error", err)
	}

	stream := e.jobStream()
	if err := e.deps.Queue.EnsureGroup(ctx, stream, Group); err != nil {
		return err
	}
	e.deps.Logger.Info("executor consuming jobs", "stream", stream, "group", Group, "consumer", e.consumer)

	if e.deps.StatusEvents != nil {
		go e.watchStatuses(ctx)
	}

	// Pick up jobs that were delivered before a previous executor stopped.
	e.reclaimStale(ctx)
	lastClaim := time.Now()

	for {
		if time.Since(lastClaim) >= e.claimInterval {
			e.reclaimStale(ctx)
			lastClaim = time.Now()
		}
		messages, err := e.deps.Queue.ReadGroup(ctx, stream, Group, e.consumer, 1, time.Second)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			e.deps.Logger.Error("read job queue failed", "error", err)
			time.Sleep(time.Second)
			continue
		}
		for _, message := range messages {
			e.handle(ctx, message)
		}
	}
}

// jobStream is the stream this process consumes. A self-hosted agent reads its
// own stream; any other executor reads the shared one.
func (e *Executor) jobStream() string {
	if e.deps.AgentID != "" {
		return queue.AgentJobsStream(e.deps.AgentID)
	}
	return queue.JobsStream
}

// reclaimStale hands messages left by a dead executor to this one. The idle
// window must exceed the job timeout, otherwise a live worker running a long
// plan would have its message stolen and the job would run twice.
func (e *Executor) reclaimStale(ctx context.Context) {
	messages, err := e.deps.Queue.ClaimStale(ctx, e.jobStream(), Group, e.consumer, e.staleClaimIdle(), 10)
	if err != nil {
		if ctx.Err() == nil {
			e.deps.Logger.Warn("could not claim stale jobs", "error", err)
		}
		return
	}
	for _, message := range messages {
		e.handle(ctx, message)
	}
}

// staleClaimIdle is how long a delivered message must sit untouched before it
// is treated as abandoned.
func (e *Executor) staleClaimIdle() time.Duration {
	if e.deps.JobTimeout > 0 {
		return e.deps.JobTimeout + 15*time.Minute
	}
	return 24 * time.Hour
}

// staleWorkspaceAge keeps a job directory for one timeout window plus an hour
// so a concurrently running executor is never cleaned up underneath.
func (e *Executor) staleWorkspaceAge() time.Duration {
	if e.deps.JobTimeout > 0 {
		return e.deps.JobTimeout + time.Hour
	}
	return 24 * time.Hour
}

func (e *Executor) handle(ctx context.Context, message queue.Message) {
	jobID, err := strconv.ParseInt(fmt.Sprint(message.Values["job_id"]), 10, 64)
	if err != nil {
		e.deps.Logger.Error("job message has no usable job_id", "message_id", message.ID, "error", err)
		e.ack(ctx, message.ID)
		return
	}
	attempt := parseAttempt(message.Values["attempt"])

	// Continue the producer's trace, so one run is one trace from the API
	// request through the queue to this executor.
	ctx = telemetry.Extract(ctx, message.Values)
	ctx, span := otel.Tracer("terrakube-go/executor").Start(ctx, "job.execute",
		trace.WithAttributes(attribute.Int64("job.id", jobID)))
	defer span.End()

	release, ok, lockErr := e.lockJob(ctx, jobID)
	if lockErr == nil && !ok {
		// Another executor owns this job; it will finish it. Acknowledging the
		// duplicate stops it from being redelivered forever.
		e.deps.Logger.Info("job is already claimed by another executor", "job_id", jobID)
		e.ack(ctx, message.ID)
		return
	}
	released := false
	releaseLease := func() {
		if release != nil && !released {
			released = true
			release()
		}
	}
	defer releaseLease()
	if lockErr != nil {
		err = transient(lockErr)
	} else {
		err = e.processJob(ctx, jobID)
		if ctx.Err() == nil && !errors.Is(err, errWorkspaceLocked) {
			e.dropLiveLogs(ctx, jobID)
		}
	}

	if ctx.Err() != nil {
		// Shutting down: hand the run back to the queue now. The lease goes
		// first, otherwise the next executor sees the message as a duplicate
		// and drops it. The interrupted step stays "running" and is resumed.
		releaseLease()
		e.requeueInterrupted(ctx, message, jobID, attempt)
		return
	}

	switch {
	case err == nil, errors.Is(err, errJobCancelled):
		e.ack(ctx, message.ID)
	case errors.Is(err, errWorkspaceLocked):
		e.deferLocked(ctx, message, jobID, attempt)
	case isTransient(err) && attempt+1 < maxJobAttempts:
		e.retry(ctx, message, jobID, attempt, err)
	default:
		if isTransient(err) {
			e.failExhausted(ctx, jobID, err)
		}
		e.ack(ctx, message.ID)
	}
}

// errWorkspaceLocked parks a run whose workspace is locked. The lock blocks
// dispatch, not run creation, so the run waits instead of failing.
var errWorkspaceLocked = errors.New("workspace is locked")

// workspaceBlocksDispatch reports whether the workspace lock holds this run.
// A PR-apply run whose own "terrakube apply" comment set the lock is exempt:
// it has to run to post its result and clear the lock.
func workspaceBlocksDispatch(job store.Job, ws store.Workspace) bool {
	if !ws.Locked {
		return false
	}
	return job.PrNumber == nil || ws.LockDescription == nil ||
		*ws.LockDescription != vcsprovider.PRApplyLockDescription(int(*job.PrNumber))
}

// deferLocked republishes a held run later, off the consume loop, without
// spending a retry: a lock may last days and must not fail the job. The
// attempt count is kept so the run's own retry budget is untouched.
func (e *Executor) deferLocked(ctx context.Context, message queue.Message, jobID int64, attempt int) {
	go func() {
		select {
		case <-time.After(e.lockedDelay):
		case <-ctx.Done():
			return
		}
		values := map[string]any{
			"job_id":  strconv.FormatInt(jobID, 10),
			"attempt": attempt,
		}
		telemetry.Inject(ctx, values)
		if _, err := e.deps.Queue.Publish(ctx, e.jobStream(), values); err != nil {
			e.deps.Logger.Warn("could not requeue a run held by a locked workspace",
				"job_id", jobID, "error", err)
			return
		}
		e.ack(ctx, message.ID)
	}()
}

// lockJob takes the job's lease. Without a locker the executor runs
// unguarded, which is what the single-process development setup does.
func (e *Executor) lockJob(ctx context.Context, jobID int64) (func(), bool, error) {
	if e.deps.Locker == nil {
		return func() {}, true, nil
	}
	return e.deps.Locker.TryLock(ctx, jobID)
}

func (e *Executor) ack(ctx context.Context, messageID string) {
	if err := e.deps.Queue.Ack(ctx, e.jobStream(), Group, messageID); err != nil {
		e.deps.Logger.Warn("ack job message failed", "message_id", messageID, "error", err)
		return
	}
	// Acknowledgement only clears the pending list; the entry itself stays in
	// Redis until it is deleted.
	if err := e.deps.Queue.Delete(ctx, e.jobStream(), messageID); err != nil {
		e.deps.Logger.Warn("delete job message failed", "message_id", messageID, "error", err)
	}
}

// dropLiveLogs removes the per-job log stream once the job is over. Finished
// step logs are archived, so the UI falls back to them.
func (e *Executor) dropLiveLogs(ctx context.Context, jobID int64) {
	if err := e.deps.Queue.DeleteStream(ctx, strconv.FormatInt(jobID, 10)); err != nil {
		e.deps.Logger.Warn("could not delete live log stream", "job_id", jobID, "error", err)
	}
}

// requeueInterrupted hands a run this executor can no longer work on back to
// the queue at once. The caller releases the job lease first: a message
// published while the lease is still held reaches the next executor as a
// duplicate, which it acknowledges and drops.
func (e *Executor) requeueInterrupted(ctx context.Context, message queue.Message, jobID int64, attempt int) {
	publishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	values := map[string]any{
		"job_id":  strconv.FormatInt(jobID, 10),
		"attempt": attempt,
	}
	telemetry.Inject(publishCtx, values)
	if _, err := e.deps.Queue.Publish(publishCtx, e.jobStream(), values); err != nil {
		e.deps.Logger.Error("could not hand an interrupted run to another executor; it waits for the stale claim window",
			"job_id", jobID, "error", err)
		return
	}
	e.ack(publishCtx, message.ID)
}

// retry republishes a transiently failed job with an incremented attempt. The
// original message is only acknowledged after the retry is queued; a publish
// failure leaves it pending for ClaimStale instead of losing the job.
func (e *Executor) retry(ctx context.Context, message queue.Message, jobID int64, attempt int, cause error) {
	delay := e.retryDelay(attempt)
	if delay > 0 {
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return
		}
	}
	values := map[string]any{
		"job_id":  strconv.FormatInt(jobID, 10),
		"attempt": attempt + 1,
	}
	telemetry.Inject(ctx, values)
	_, err := e.deps.Queue.Publish(ctx, e.jobStream(), values)
	if err != nil {
		e.deps.Logger.Error("could not republish failed job; leaving message pending",
			"job_id", jobID, "attempt", attempt+1, "error", err, "cause", cause)
		return
	}
	e.deps.Logger.Warn("retrying job after transient failure",
		"job_id", jobID, "attempt", attempt+1, "error", cause)
	e.ack(ctx, message.ID)
}

// failExhausted marks a job failed once its retry budget is spent.
func (e *Executor) failExhausted(ctx context.Context, jobID int64, cause error) {
	job, err := e.deps.Store.GetJob(ctx, jobID)
	if err != nil {
		e.deps.Logger.Error("could not load job after retries", "job_id", jobID, "error", err)
		return
	}
	if isTerminalStatus(job.Status) {
		return
	}
	if _, err := e.deps.Store.UpdateJobStatus(ctx, store.UpdateJobStatusParams{
		ID:     jobID,
		Status: "failed",
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return
		}
		e.deps.Logger.Error("could not mark job failed after retries", "job_id", jobID, "error", err)
		return
	}
	e.deps.Logger.Error("job failed after retries", "job_id", jobID, "error", cause)
}

func parseAttempt(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case string:
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return 0
}

// transientError marks failures worth retrying (database, storage or network).
// Terraform failures are permanent and are handled by failJob instead.
type transientError struct{ err error }

func (t transientError) Error() string { return t.err.Error() }
func (t transientError) Unwrap() error { return t.err }

func transient(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, errJobCancelled) {
		return err
	}
	return transientError{err: err}
}

func isTransient(err error) bool {
	var target transientError
	return errors.As(err, &target)
}

// processJob advances a job through its pending steps.
func (e *Executor) processJob(ctx context.Context, jobID int64) error {
	job, err := e.deps.Store.GetJob(ctx, jobID)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("job %d does not exist", jobID)
	}
	if err != nil {
		return transient(err)
	}
	ws, err := e.deps.Store.GetWorkspace(ctx, job.WorkspaceID)
	if err != nil {
		return transient(fmt.Errorf("load workspace: %w", err))
	}
	// A rejected run stays rejected, but the approval step's onReject scripts
	// still run once, as upstream's scheduler dispatches them.
	if strings.EqualFold(job.Status, "rejected") {
		return e.runRejectedApproval(ctx, job, ws)
	}
	if isTerminalStatus(job.Status) {
		return nil
	}
	if workspaceBlocksDispatch(job, ws) {
		e.deps.Logger.Debug("workspace is locked; holding the run", "job_id", job.ID, "workspace_id", ws.ID)
		return errWorkspaceLocked
	}

	for {
		// Steps and approval change the job row, so always work from a fresh
		// copy instead of the snapshot loaded when the message arrived.
		current, err := e.deps.Store.GetJob(ctx, job.ID)
		if err != nil {
			return transient(err)
		}
		job = current
		if isCancelledStatus(job.Status) {
			return errJobCancelled
		}

		step, err := e.deps.Store.GetPendingStepByJob(ctx, job.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			return e.finishJob(ctx, job, ws, "completed")
		}
		if err != nil {
			return transient(err)
		}

		flow, found, err := jobflow.TypeForStep(job.Tcl, step.StepNumber)
		if err != nil {
			return e.failJob(ctx, job, ws, step, err)
		}
		flowType := flow.Type
		if !found {
			// A run without a template TCL (a Terraform CLI run) keeps the
			// upstream step numbers.
			switch step.StepNumber {
			case planStepNumber:
				flowType = jobflow.TypeTerraformPlan
			case approvalStepNumber:
				flowType = jobflow.TypeApproval
			case applyStepNumber:
				flowType = jobflow.TypeTerraformApply
			}
		}
		if found && flow.ImportCommands != nil {
			// The step's scripts come from a repository instead of the
			// template, so they are fetched before anything runs.
			flow, err = e.resolveImportCommands(ctx, job, flow)
			if err != nil {
				return e.failJob(ctx, job, ws, step, err)
			}
		}

		switch flowType {
		case jobflow.TypeTerraformPlan, jobflow.TypeTerraformPlanDestroy:
			if job.Via == "DRIFT" {
				if err := e.runDriftEvaluation(ctx, job, ws, step); err != nil {
					if errors.Is(err, errJobCancelled) || ctx.Err() != nil || isTransient(err) {
						return err
					}
					return e.failJob(ctx, job, ws, step, err)
				}
				return nil
			}
			destroy := flowType == jobflow.TypeTerraformPlanDestroy ||
				(job.Command != nil && strings.EqualFold(*job.Command, "destroy"))
			if err := e.runPlan(ctx, job, ws, step, flow, destroy); err != nil {
				if errors.Is(err, errJobCancelled) || ctx.Err() != nil || isTransient(err) {
					return err
				}
				return e.failJob(ctx, job, ws, step, err)
			}
			job, _ = e.deps.Store.GetJob(ctx, job.ID)
			if e.isSpeculative(ctx, job) {
				// Upstream's speculative "Plan" template has no approval or
				// apply step; the run finishes with the plan.
				return e.finishJob(ctx, job, ws, "completed")
			}
			if job.AutoApply {
				// Policy results gate auto-approval exactly as they gate a
				// manual approval: a blocked job waits for a human instead.
				blocked, err := e.policyNeedsOverride(ctx, job.ID)
				if err != nil {
					return err
				}
				if !blocked {
					if err := e.approveAutomatically(ctx, job); err != nil {
						return err
					}
					continue
				}
				e.deps.Logger.Warn("job is not auto-approved: policy violations need review", "job_id", job.ID)
			}
			// A plan-only template has no further step, so the run finishes;
			// an approval step waits for its decision.
			continue
		case jobflow.TypeApproval:
			if job.ApprovedAt.Valid {
				// Approving a flow runs the approval step's own commands,
				// upstream's executeApprovedJobs; without any it is a plain
				// status flip.
				if len(flow.Commands) > 0 {
					if err := e.runCustomScripts(ctx, job, ws, step, flow); err != nil {
						if errors.Is(err, errJobCancelled) || ctx.Err() != nil || isTransient(err) {
							return err
						}
						return e.failJob(ctx, job, ws, step, err)
					}
				} else {
					_, _ = e.deps.Store.UpdateStepStatus(ctx, store.UpdateStepStatusParams{
						ID:     step.ID,
						Status: stringPointer("completed"),
					})
				}
				job, _ = e.deps.Store.GetJob(ctx, job.ID)
				continue
			}
			return e.waitForApproval(ctx, job, ws, flow.Team)
		case jobflow.TypeTerraformApply, jobflow.TypeTerraformDestroy:
			// An approval is its own flow step, so an apply that follows one
			// only runs once that step is done. A template without one applies
			// directly, as upstream does.
			destroy := flowType == jobflow.TypeTerraformDestroy ||
				(job.Command != nil && strings.EqualFold(*job.Command, "destroy"))
			if err := e.runApply(ctx, job, ws, step, flow, destroy); err != nil {
				if errors.Is(err, errJobCancelled) || ctx.Err() != nil || isTransient(err) {
					return err
				}
				return e.failJob(ctx, job, ws, step, err)
			}
			return e.finishJob(ctx, job, ws, "completed")
		case jobflow.TypeDisableWorkspace:
			// Upstream runs this in the API: the run completes, the workspace's
			// schedules stop, its other runs are cancelled and the workspace is
			// soft deleted.
			if err := e.disableWorkspaceFlow(ctx, job, ws, step); err != nil {
				if errors.Is(err, errJobCancelled) || ctx.Err() != nil || isTransient(err) {
					return err
				}
				return e.failJob(ctx, job, ws, step, err)
			}
			return nil
		case jobflow.TypeScheduleTemplates:
			if err := e.scheduleFlowTemplates(ctx, job, ws, step, flow); err != nil {
				if errors.Is(err, errJobCancelled) || ctx.Err() != nil || isTransient(err) {
					return err
				}
				return e.failJob(ctx, job, ws, step, err)
			}
			continue
		case jobflow.TypePolicyEvaluation:
			if job.TriggeredByJobID != nil && (job.Via == "DRIFT" || job.Via == "UI") {
				// Manual and scheduled evaluations reuse the archived plan
				// instead of planning the workspace again.
				if err := e.runDriftEvaluation(ctx, job, ws, step); err != nil {
					if errors.Is(err, errJobCancelled) || ctx.Err() != nil || isTransient(err) {
						return err
					}
					return e.failJob(ctx, job, ws, step, err)
				}
				return nil
			}
			// Go evaluates the policies inside the plan step, which stored the
			// job's evaluations and gates its approval, so upstream's separate
			// OPA step has nothing left to do.
			e.deps.Logger.Info("policy evaluation already ran with the plan; completing the step",
				"job_id", job.ID, "step_number", step.StepNumber)
			_, _ = e.deps.Store.UpdateStepStatus(ctx, store.UpdateStepStatusParams{
				ID:     step.ID,
				Status: stringPointer("completed"),
			})
		case jobflow.TypeCustomScripts:
			if err := e.runCustomScripts(ctx, job, ws, step, flow); err != nil {
				if errors.Is(err, errJobCancelled) || ctx.Err() != nil || isTransient(err) {
					return err
				}
				return e.failJob(ctx, job, ws, step, err)
			}
			continue
		case jobflow.TypeYamlError:
			message := flow.Error
			if message == "" {
				message = "the template's flow could not be read"
			}
			return e.failJob(ctx, job, ws, step, errors.New(message))
		case "":
			e.deps.Logger.Warn("skipping unknown step", "job_id", job.ID, "step_number", step.StepNumber)
			_, _ = e.deps.Store.UpdateStepStatus(ctx, store.UpdateStepStatusParams{
				ID:     step.ID,
				Status: stringPointer("completed"),
			})
		default:
			return e.failJob(ctx, job, ws, step,
				fmt.Errorf("the template's %q step type is not supported yet", flowType))
		}
	}
}

// disableWorkspaceFlow finishes the run and soft deletes its workspace, the
// same effects upstream's ScheduleJob has for a disableWorkspace step. The
// schedule and job clean-up is best effort, as upstream logs and carries on.
func (e *Executor) disableWorkspaceFlow(ctx context.Context, job store.Job, ws store.Workspace, step store.Step) error {
	if _, err := e.deps.Store.UpdateStepStatus(ctx, store.UpdateStepStatusParams{
		ID:     step.ID,
		Status: stringPointer("completed"),
	}); err != nil {
		return err
	}
	if err := e.finishJob(ctx, job, ws, "completed"); err != nil {
		return err
	}
	e.deps.Logger.Info("disabling workspace", "job_id", job.ID, "workspace_id", ws.ID)
	if err := e.deps.Store.DisableWorkspaceSchedules(ctx, ws.ID); err != nil {
		e.deps.Logger.Warn("disable workspace schedules", "workspace_id", ws.ID, "error", err)
	}
	jobs, err := e.deps.Store.ListActiveJobsByWorkspace(ctx, ws.ID)
	if err != nil {
		e.deps.Logger.Warn("list a disabled workspace's runs", "workspace_id", ws.ID, "error", err)
	}
	for _, other := range jobs {
		if _, err := e.deps.Store.UpdateJobStatus(ctx, store.UpdateJobStatusParams{ID: other.ID, Status: "cancelled"}); err != nil {
			e.deps.Logger.Warn("cancel a disabled workspace's run", "job_id", other.ID, "error", err)
			continue
		}
		if err := e.deps.Store.CancelOpenSteps(ctx, other.ID); err != nil {
			e.deps.Logger.Warn("cancel a disabled workspace's steps", "job_id", other.ID, "error", err)
		}
	}
	if err := e.deps.Store.SoftDeleteWorkspace(ctx, ws.ID); err != nil {
		e.deps.Logger.Warn("soft delete a disabled workspace", "workspace_id", ws.ID, "error", err)
	}
	return nil
}

// scheduleFlowTemplates creates one schedule per entry of a scheduleTemplates
// step, each naming a template of the workspace's organization by name, then
// lets the run continue with its next step.
func (e *Executor) scheduleFlowTemplates(ctx context.Context, job store.Job, ws store.Workspace, step store.Step, flow jobflow.Step) error {
	templates, err := e.deps.Store.ListTemplatesByOrganization(ctx, ws.OrganizationID)
	if err != nil {
		return fmt.Errorf("list templates: %w", err)
	}
	byName := make(map[string]store.Template, len(templates))
	for _, template := range templates {
		byName[derefString(template.Name)] = template
	}
	for _, entry := range flow.Templates {
		template, ok := byName[entry.Name]
		if entry.Name == "" || !ok {
			return fmt.Errorf("the scheduleTemplates step names template %q, which is not in the workspace's organization", entry.Name)
		}
		cron := entry.Schedule
		if _, err := schedule.Parse(cron); err != nil {
			return fmt.Errorf("schedule template %q has an unsupported cron %q: %w", entry.Name, cron, err)
		}
		if _, err := e.deps.Store.CreateSchedule(ctx, store.CreateScheduleParams{
			ID:                uuid.NewString(),
			Cron:              &cron,
			Description:       stringPointer("Schedule from Job " + strconv.FormatInt(job.ID, 10)),
			TemplateReference: &template.ID,
			Enabled:           true,
			WorkspaceID:       ws.ID,
		}); err != nil {
			return fmt.Errorf("create schedule from job %d: %w", job.ID, err)
		}
	}
	_, err = e.deps.Store.UpdateStepStatus(ctx, store.UpdateStepStatusParams{
		ID:     step.ID,
		Status: stringPointer("completed"),
	})
	return err
}

func (e *Executor) approveAutomatically(ctx context.Context, job store.Job) error {
	approval, err := e.deps.Store.GetStepByJobAndNumber(ctx, store.GetStepByJobAndNumberParams{
		JobID:      job.ID,
		StepNumber: approvalStepNumber,
	})
	if err == nil {
		if _, err := e.deps.Store.UpdateStepStatus(ctx, store.UpdateStepStatusParams{
			ID:     approval.ID,
			Status: stringPointer("completed"),
		}); err != nil {
			return err
		}
	}
	_, err = e.deps.Store.ApproveJob(ctx, store.ApproveJobParams{
		ID:         job.ID,
		ApprovedBy: stringPointer("auto-apply"),
	})
	return err
}

func (e *Executor) isSpeculative(ctx context.Context, job store.Job) bool {
	if job.Command != nil && strings.EqualFold(*job.Command, "destroy") {
		return false
	}
	contentID := contentIDFromSource(job.OverrideSource)
	if contentID == "" {
		return false
	}
	content, err := e.deps.Store.GetContent(ctx, contentID)
	if err != nil {
		return false
	}
	return content.Speculative != nil && *content.Speculative
}

func (e *Executor) waitForApproval(ctx context.Context, job store.Job, ws store.Workspace, team string) error {
	if _, err := e.deps.Store.UpdateJobStatus(ctx, store.UpdateJobStatusParams{
		ID:     job.ID,
		Status: "waitingApproval",
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errJobCancelled
		}
		return err
	}
	if team != "" {
		if err := e.deps.Store.SetJobApprovalTeam(ctx, store.SetJobApprovalTeamParams{
			ID:           job.ID,
			ApprovalTeam: &team,
		}); err != nil {
			return err
		}
	}
	e.setWorkspaceLastJob(ctx, ws, "waitingApproval")
	return nil
}

func (e *Executor) finishJob(ctx context.Context, job store.Job, ws store.Workspace, status string) error {
	if _, err := e.deps.Store.UpdateJobStatus(ctx, store.UpdateJobStatusParams{
		ID:     job.ID,
		Status: status,
	}); err != nil {
		// A cancel that landed after the loop's last read wins: the run is
		// already stored as cancelled and must not be completed over it.
		if errors.Is(err, pgx.ErrNoRows) {
			return errJobCancelled
		}
		return err
	}
	e.setWorkspaceLastJob(ctx, ws, status)
	return nil
}

func (e *Executor) failJob(ctx context.Context, job store.Job, ws store.Workspace, step store.Step, cause error) error {
	e.deps.Logger.Error("step failed", "job_id", job.ID, "step", step.StepNumber, "error", cause)
	_, _ = e.deps.Store.UpdateStepStatus(ctx, store.UpdateStepStatusParams{
		ID:     step.ID,
		Status: stringPointer("failed"),
	})
	if _, err := e.deps.Store.UpdateJobStatus(ctx, store.UpdateJobStatusParams{
		ID:     job.ID,
		Status: "failed",
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errJobCancelled
		}
		return err
	}
	e.setWorkspaceLastJob(ctx, ws, "failed")
	return cause
}

func (e *Executor) setWorkspaceLastJob(ctx context.Context, ws store.Workspace, status string) {
	if err := e.deps.Store.SetWorkspaceLastJob(ctx, store.SetWorkspaceLastJobParams{
		ID:            ws.ID,
		LastJobStatus: status,
	}); err != nil {
		e.deps.Logger.Warn("could not update workspace last job", "workspace_id", ws.ID, "error", err)
	}
}

func (e *Executor) markStep(ctx context.Context, step store.Step, status string, output string) error {
	if _, err := e.deps.Store.UpdateStepStatus(ctx, store.UpdateStepStatusParams{
		ID:     step.ID,
		Status: stringPointer(status),
	}); err != nil {
		return err
	}
	if output != "" {
		if err := e.deps.Store.UpdateStepOutput(ctx, store.UpdateStepOutputParams{
			ID:     step.ID,
			Output: stringPointer(output),
		}); err != nil {
			return err
		}
	}
	return nil
}

func isTerminalStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "completed", "failed", "cancelled", "canceled", "nochanges", "rejected", "notexecuted", "neverexecuted":
		return true
	default:
		return false
	}
}

func isCancelledStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "cancelled", "canceled":
		return true
	default:
		return false
	}
}

// watchStatuses subscribes to job status changes once for the whole executor
// and cancels the local run when the API reports it cancelled. Without it every
// running job polls the database on its own ticker.
func (e *Executor) watchStatuses(ctx context.Context) {
	for ctx.Err() == nil {
		stream, err := e.deps.StatusEvents.SubscribeJobStatus(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			e.deps.Logger.Warn("could not subscribe to job status; cancels fall back to polling", "error", err)
			if !waitOrDone(ctx, 5*time.Second) {
				return
			}
			continue
		}
		for event := range stream {
			if !isCancelledStatus(event.Status) {
				continue
			}
			e.watchMu.Lock()
			cancel, ok := e.watchers[event.JobID]
			e.watchMu.Unlock()
			if ok {
				cancel()
			}
		}
		if !waitOrDone(ctx, 5*time.Second) {
			return
		}
	}
}

func waitOrDone(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

// watchJob returns a context that is cancelled when the job is cancelled in the
// API. Terraform commands run under it, so a discard stops the child process
// instead of letting it finish and overwrite the cancelled status.
func (e *Executor) watchJob(ctx context.Context, jobID int64) (context.Context, context.CancelFunc) {
	jobCtx, cancel := context.WithCancel(ctx)
	interval := e.cancelPollInterval
	if interval <= 0 {
		interval = 2 * time.Second
	}
	e.watchMu.Lock()
	e.watchers[jobID] = cancel
	e.watchMu.Unlock()
	go func() {
		defer func() {
			e.watchMu.Lock()
			delete(e.watchers, jobID)
			e.watchMu.Unlock()
		}()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-jobCtx.Done():
				return
			case <-ticker.C:
				job, err := e.deps.Store.GetJob(jobCtx, jobID)
				if err != nil {
					continue
				}
				if isCancelledStatus(job.Status) {
					cancel()
					return
				}
				if isTerminalStatus(job.Status) {
					return
				}
			}
		}
	}()
	return jobCtx, cancel
}

func stringPointer(value string) *string {
	return &value
}
