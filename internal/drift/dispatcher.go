// Package drift schedules policy drift evaluations, mirroring upstream's
// PolicyDriftEvaluationJob: every day the leader dispatches one
// policyEvaluation-only run for each workspace that has a saved plan, a policy
// set and no recent run. The run re-checks the last completed plan against the
// current policy sets.
package drift

import (
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

const (
	// Upstream's io.terrakube.policy.drift defaults.
	maxActiveDriftJobs = 5
	maxDriftJobsPerRun = 100
	cooldownHours      = 12

	// The flow stored for parity with upstream; the executor dispatches on the
	// job's via value and step number.
	driftTCL = "flow:\n  - type: policyEvaluation\n    step: 100\n    name: OPA Policy Drift Evaluation\n"

	planStepNumber = 100
)

// JobQueue is the slice of the queue the dispatcher publishes to.
type JobQueue interface {
	EnqueueJob(ctx context.Context, jobID int64, agentID *string) (string, error)
}

// Store is the slice of the generated queries the dispatcher needs.
type Store interface {
	ListPolicyDriftCandidates(ctx context.Context, hours int32) ([]store.ListPolicyDriftCandidatesRow, error)
	CountActiveDriftJobs(ctx context.Context) (int64, error)
	ListPolicySetsForWorkspace(ctx context.Context, arg store.ListPolicySetsForWorkspaceParams) ([]store.PolicySet, error)
	CreateJob(ctx context.Context, arg store.CreateJobParams) (store.Job, error)
	CreateStep(ctx context.Context, arg store.CreateStepParams) (store.Step, error)
	SetWorkspaceLastJob(ctx context.Context, arg store.SetWorkspaceLastJobParams) error
	UpdateJobStatus(ctx context.Context, arg store.UpdateJobStatusParams) (store.Job, error)
}

// Dispatcher scans workspaces and queues drift evaluations.
type Dispatcher struct {
	Store    Store
	Storage  storage.Backend
	Layout   tfstate.Layout
	Queue    JobQueue
	Logger   *slog.Logger
	Now      func() time.Time
	Interval time.Duration
}

// Run sweeps once and then daily until ctx is cancelled. The caller must hold
// the leader lease.
func (d *Dispatcher) Run(ctx context.Context) {
	interval := d.Interval
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	d.Sweep(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			d.Sweep(ctx)
		}
	}
}

// Sweep dispatches at most maxDriftJobsPerRun evaluations, stopping at the
// active-job ceiling. A workspace with no policy set, no saved plan JSON, or a
// failed dispatch is skipped and retried on the next sweep.
func (d *Dispatcher) Sweep(ctx context.Context) {
	if d.Storage == nil {
		d.logger().Warn("policy drift evaluation needs object storage; skipping")
		return
	}
	active, err := d.Store.CountActiveDriftJobs(ctx)
	if err != nil {
		d.warn("could not count active drift jobs", "error", err)
		return
	}
	if active >= maxActiveDriftJobs {
		d.logger().Info("active drift jobs reached the ceiling; skipping this sweep", "active", active)
		return
	}

	candidates, err := d.Store.ListPolicyDriftCandidates(ctx, cooldownHours)
	if err != nil {
		d.warn("could not list drift candidates", "error", err)
		return
	}

	dispatched := 0
	for _, candidate := range candidates {
		if ctx.Err() != nil || dispatched >= maxDriftJobsPerRun || active >= maxActiveDriftJobs {
			break
		}
		if !d.eligible(ctx, candidate) {
			continue
		}
		if err := d.dispatch(ctx, candidate); err != nil {
			d.warn("could not dispatch drift evaluation", "workspace_id", candidate.ID, "error", err)
			continue
		}
		dispatched++
		active++
	}
	if dispatched > 0 {
		d.logger().Info("policy drift evaluations queued", "jobs", dispatched)
	}
}

// eligible reports whether the workspace has a policy set and the archived
// plan JSON the evaluation reads.
func (d *Dispatcher) eligible(ctx context.Context, candidate store.ListPolicyDriftCandidatesRow) bool {
	sets, err := d.Store.ListPolicySetsForWorkspace(ctx, store.ListPolicySetsForWorkspaceParams{
		OrganizationID: candidate.OrganizationID,
		WorkspaceID:    &candidate.ID,
		ProjectID:      candidate.ProjectID,
	})
	if err != nil {
		d.warn("could not resolve policy sets for drift", "workspace_id", candidate.ID, "error", err)
		return false
	}
	if len(sets) == 0 {
		return false
	}
	key := d.Layout.PlanJSON(candidate.OrganizationID, candidate.ID, fmt.Sprintf("%d", candidate.JobID), candidate.StepID)
	if _, err := d.Storage.Stat(ctx, key); err != nil {
		d.logger().Debug("no archived plan JSON for drift evaluation", "workspace_id", candidate.ID, "key", key, "error", err)
		return false
	}
	return true
}

// dispatch creates the policyEvaluation-only job and queues it. A failure after
// the job row exists marks it failed so it never sits pending.
func (d *Dispatcher) dispatch(ctx context.Context, candidate store.ListPolicyDriftCandidatesRow) error {
	tcl := base64.StdEncoding.EncodeToString([]byte(driftTCL))
	sourceJobID := candidate.JobID
	job, err := d.Store.CreateJob(ctx, store.CreateJobParams{
		OrganizationID:   candidate.OrganizationID,
		WorkspaceID:      candidate.ID,
		Status:           "pending",
		Via:              "DRIFT",
		Refresh:          true,
		PlanChanges:      true,
		CreatedBy:        strptr("serviceAccount"),
		Tcl:              &tcl,
		TriggeredByJobID: &sourceJobID,
	})
	if err != nil {
		return fmt.Errorf("create job: %w", err)
	}
	if _, err := d.Store.CreateStep(ctx, store.CreateStepParams{
		ID:         uuid.NewString(),
		JobID:      job.ID,
		StepNumber: planStepNumber,
		Name:       strptr("OPA Policy Drift Evaluation"),
		Status:     strptr("pending"),
		LogStatus:  strptr("pending"),
	}); err != nil {
		d.failJob(ctx, job.ID)
		return fmt.Errorf("create step: %w", err)
	}
	if err := d.Store.SetWorkspaceLastJob(ctx, store.SetWorkspaceLastJobParams{
		ID:            candidate.ID,
		LastJobStatus: "pending",
	}); err != nil {
		d.warn("could not update workspace last job", "workspace_id", candidate.ID, "error", err)
	}
	if d.Queue == nil {
		d.failJob(ctx, job.ID)
		return fmt.Errorf("run queue is not configured")
	}
	if _, err := d.Queue.EnqueueJob(ctx, job.ID, candidate.AgentID); err != nil {
		d.failJob(ctx, job.ID)
		return fmt.Errorf("enqueue job: %w", err)
	}
	d.logger().Info("policy drift evaluation queued", "workspace_id", candidate.ID,
		"job_id", job.ID, "source_job_id", candidate.JobID)
	return nil
}

func (d *Dispatcher) failJob(ctx context.Context, jobID int64) {
	if _, err := d.Store.UpdateJobStatus(ctx, store.UpdateJobStatusParams{ID: jobID, Status: "failed"}); err != nil {
		d.logger().Error("could not mark drift job failed", "job_id", jobID, "error", err)
	}
}

func (d *Dispatcher) logger() *slog.Logger {
	if d.Logger != nil {
		return d.Logger
	}
	return slog.Default()
}

func (d *Dispatcher) warn(message string, args ...any) {
	d.logger().Warn(message, args...)
}

func strptr(value string) *string { return &value }
