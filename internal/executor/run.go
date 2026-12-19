package executor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const (
	planFileName  = "tfplan"
	maxLogBytes   = 10 << 20
	logLinePrefix = ""
)

func (e *Executor) runPlan(ctx context.Context, job store.Job, ws store.Workspace, step store.Step, flow jobflow.Step, destroy bool) error {
	jobCtx, stopWatching := e.watchJob(ctx, job.ID)
	defer stopWatching()
	jobCtx, stopTimeout := e.jobContext(jobCtx)
	defer stopTimeout()

	job, binary, err := e.binaryFor(jobCtx, job, ws)
	if err != nil {
		return err
	}
	prepared, err := e.prepareWorkspace(jobCtx, job, ws, step, flow)
	if err != nil {
		if e.timedOut(jobCtx) {
			return e.timeoutError(err)
		}
		if jobCtx.Err() != nil && ctx.Err() == nil {
			return errJobCancelled
		}
		return err
	}
	defer func() { _ = os.RemoveAll(prepared.workDir) }()

	sink := newLogSink(ctx, e.deps.Queue, e.deps.Logger, job.ID, step.ID, newRedactor(prepared.secrets))
	if !e.startStep(ctx, job, step) {
		return errJobCancelled
	}
	if err := e.runStepScripts(ctx, jobCtx, job, ws, step, prepared, sink, "beforeInit", flow.Commands); err != nil {
		return err
	}
	sink.WriteString("Executing terraform init\n")

	if err := e.runCommand(jobCtx, prepared.runDir, prepared.env, sink, binary, "init", "-input=false", "-no-color"); err != nil {
		e.runOnFailureScripts(ctx, jobCtx, job, ws, step, prepared, sink, flow.OnFailure)
		return e.handleCommandError(ctx, jobCtx, job, step, sink, "terraform init", err)
	}

	if err := e.runStepScripts(ctx, jobCtx, job, ws, step, prepared, sink, "before", flow.Commands); err != nil {
		return err
	}
	sink.WriteString("Executing terraform plan\n")
	args := []string{"plan", "-input=false", "-no-color", "-detailed-exitcode", "-out=" + planFileName}
	if destroy {
		args = []string{"plan", "-destroy", "-input=false", "-no-color", "-detailed-exitcode", "-out=" + planFileName}
	}
	variableArgs, err := jobVariableArguments(job)
	if err != nil {
		_ = e.completeStep(ctx, job, step, sink, "failed")
		return err
	}
	args = append(args, variableArgs...)
	addressArgs, err := jobAddressArguments(jobCtx, e.deps.Store, job.ID)
	if err != nil {
		_ = e.completeStep(ctx, job, step, sink, "failed")
		return fmt.Errorf("load run addresses: %w", err)
	}
	args = append(args, addressArgs...)
	planEnv := prepared.env
	if prepared.runVariablesFile != "" {
		// TF_CLI_ARGS_plan and TF_CLI_ARGS_destroy carry the structured values
		// Terraform cannot read from -var without losing their type.
		planEnv = withRunVariablesFile(prepared.env, prepared.runVariablesFile, "plan", "destroy")
	}
	err = e.runCommand(jobCtx, prepared.runDir, planEnv, sink, binary, args...)
	changes := false
	failed := false
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 2 && !e.timedOut(jobCtx) && jobCtx.Err() == nil {
			// -detailed-exitcode uses 2 to signal a non-empty diff.
			changes = true
		} else if flow.IgnoreError && !e.timedOut(jobCtx) && jobCtx.Err() == nil {
			// Upstream treats a failed plan as executable when the step sets
			// ignoreError, and does not run onFailure for it.
			failed = true
			sink.WriteString(fmt.Sprintf("Terraform plan failed, continuing because ignoreError is set: %v\n", err))
		} else {
			e.runOnFailureScripts(ctx, jobCtx, job, ws, step, prepared, sink, flow.OnFailure)
			return e.handleCommandError(ctx, jobCtx, job, step, sink, "terraform plan", err)
		}
	}

	if err := e.runStepScripts(ctx, jobCtx, job, ws, step, prepared, sink, "after", flow.Commands); err != nil {
		return err
	}
	if !failed {
		if err := e.savePlan(ctx, job, step, prepared.runDir); err != nil {
			_ = e.completeStep(ctx, job, step, sink, "failed")
			return fmt.Errorf("save plan artifact: %w", err)
		}
		// The JSON rendering is what drift evaluation reads later. It is
		// auxiliary: losing it only makes the next drift sweep skip this run.
		if err := e.savePlanJSON(jobCtx, job, step, prepared.runDir, prepared.env, binary); err != nil {
			e.deps.Logger.Warn("could not archive the plan JSON; drift evaluation will skip this run",
				"job_id", job.ID, "error", err)
		}
		if err := e.packagePlanArtifactsForStep(ctx, job, ws, step, flow, prepared, sink, changes, destroy); err != nil {
			_ = e.completeStep(ctx, job, step, sink, "failed")
			return fmt.Errorf("save plan artifacts: %w", err)
		}
	}
	if _, err := e.deps.Store.UpdateJobPlanChanges(ctx, store.UpdateJobPlanChangesParams{
		ID:          job.ID,
		PlanChanges: changes,
	}); err != nil {
		_ = e.completeStep(ctx, job, step, sink, "failed")
		return err
	}

	// Policy evaluation runs after the plan and before the approval step, as
	// upstream's OPA step does. A workspace with no policy sets attached is
	// untouched; an evaluation that cannot be recorded fails the step rather
	// than letting the apply through unchecked.
	if _, err := e.evaluatePolicies(ctx, job, ws, step, prepared.runDir, prepared.env, binary, sink); err != nil {
		_ = e.completeStep(ctx, job, step, sink, "failed")
		return err
	}

	return e.completeStep(ctx, job, step, sink, "completed")
}

func (e *Executor) runApply(ctx context.Context, job store.Job, ws store.Workspace, step store.Step, flow jobflow.Step, destroy bool) error {
	jobCtx, stopWatching := e.watchJob(ctx, job.ID)
	defer stopWatching()
	jobCtx, stopTimeout := e.jobContext(jobCtx)
	defer stopTimeout()

	job, binary, err := e.binaryFor(jobCtx, job, ws)
	if err != nil {
		return err
	}
	prepared, err := e.prepareWorkspace(jobCtx, job, ws, step, flow)
	if err != nil {
		if e.timedOut(jobCtx) {
			return e.timeoutError(err)
		}
		if jobCtx.Err() != nil && ctx.Err() == nil {
			return errJobCancelled
		}
		return err
	}
	defer func() { _ = os.RemoveAll(prepared.workDir) }()

	// The branch restriction is checked before the apply runs anything: a
	// release tag can point at a commit from another branch.
	if err := requireCommitOnBranch(jobCtx, job, ws, prepared.runDir, prepared.cloneEnv); err != nil {
		return err
	}

	sink := newLogSink(ctx, e.deps.Queue, e.deps.Logger, job.ID, step.ID, newRedactor(prepared.secrets))
	if !e.startStep(ctx, job, step) {
		return errJobCancelled
	}
	if err := e.restorePlanArtifacts(ctx, job, prepared, sink); err != nil {
		_ = e.completeStep(ctx, job, step, sink, "failed")
		return fmt.Errorf("restore plan artifacts: %w", err)
	}
	if err := e.runStepScripts(ctx, jobCtx, job, ws, step, prepared, sink, "beforeInit", flow.Commands); err != nil {
		return err
	}
	sink.WriteString("Executing terraform init\n")

	if err := e.runCommand(jobCtx, prepared.runDir, prepared.env, sink, binary, "init", "-input=false", "-no-color"); err != nil {
		e.runOnFailureScripts(ctx, jobCtx, job, ws, step, prepared, sink, flow.OnFailure)
		return e.handleCommandError(ctx, jobCtx, job, step, sink, "terraform init", err)
	}

	if err := e.runStepScripts(ctx, jobCtx, job, ws, step, prepared, sink, "before", flow.Commands); err != nil {
		return err
	}
	if destroy {
		sink.WriteString("Executing terraform destroy\n")
	} else {
		sink.WriteString("Executing terraform apply\n")
	}
	hasPlan := false
	if planStep, err := e.deps.Store.GetStepByJobAndNumber(ctx, store.GetStepByJobAndNumberParams{
		JobID:      job.ID,
		StepNumber: planStepNumber,
	}); err == nil {
		hasPlan = e.downloadPlan(jobCtx, job, planStep, prepared.runDir) == nil
	}
	if flow.RequireSavedPlan {
		planPath := filepath.Join(prepared.runDir, planFileName)
		info, statErr := os.Stat(planPath)
		if !hasPlan || statErr != nil || info.Size() == 0 {
			_ = e.completeStep(ctx, job, step, sink, "failed")
			return errors.New("requireSavedPlan is enabled, but the saved plan is missing or empty; run a new plan before applying")
		}
	}
	args := []string{"apply", "-auto-approve", "-input=false", "-no-color"}
	if hasPlan {
		args = append(args, planFileName)
	} else {
		sink.WriteString("Saved plan not available; applying a fresh plan\n")
		// A saved plan already carries the variables and addresses; a fresh
		// plan needs them again, and Terraform refuses -var when a saved plan
		// is given.
		variableArgs, err := jobVariableArguments(job)
		if err != nil {
			_ = e.completeStep(ctx, job, step, sink, "failed")
			return err
		}
		args = append(args, variableArgs...)
		addressArgs, err := jobAddressArguments(jobCtx, e.deps.Store, job.ID)
		if err != nil {
			_ = e.completeStep(ctx, job, step, sink, "failed")
			return fmt.Errorf("load run addresses: %w", err)
		}
		args = append(args, addressArgs...)
		if destroy {
			args = append(args, "-destroy")
		}
	}
	applyEnv := prepared.env
	if !hasPlan && prepared.runVariablesFile != "" {
		// An apply without a saved plan takes the variables again. With a
		// saved plan Terraform refuses -var and -var-file.
		applyEnv = withRunVariablesFile(prepared.env, prepared.runVariablesFile, "apply")
	}
	applyErr := e.runCommand(jobCtx, prepared.runDir, applyEnv, sink, binary, args...)
	if !e.timedOut(jobCtx) && jobCtx.Err() == nil {
		prepared.terraformOutput = e.captureTerraformOutput(jobCtx, binary, prepared)
	}
	if applyErr != nil {
		e.runOnFailureScripts(ctx, jobCtx, job, ws, step, prepared, sink, flow.OnFailure)
		if !flow.IgnoreError || e.timedOut(jobCtx) || jobCtx.Err() != nil {
			return e.handleCommandError(ctx, jobCtx, job, step, sink, "terraform apply", applyErr)
		}
		sink.WriteString(fmt.Sprintf("Terraform apply failed, continuing because ignoreError is set: %v\n", applyErr))
	}

	if err := e.runStepScripts(ctx, jobCtx, job, ws, step, prepared, sink, "after", flow.Commands); err != nil {
		return err
	}
	return e.finishApply(ctx, job, ws, step, sink)
}

// captureTerraformOutput reads the workspace outputs after apply or destroy
// for the step's scripts. A failed read leaves the script variables empty, as
// upstream logs and continues.
func (e *Executor) captureTerraformOutput(ctx context.Context, binary string, prepared *preparedWorkspace) string {
	cmd := exec.CommandContext(ctx, binary, "output", "-json")
	cmd.Dir = prepared.runDir
	cmd.Env = mergeEnvironment(baseEnvironment(), prepared.env)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		e.deps.Logger.Warn("could not read terraform outputs for scripts",
			"error", err,
			"stderr", newRedactor(prepared.secrets).redact(strings.TrimSpace(stderr.String())))
		return ""
	}
	return stdout.String()
}

// finishApply archives the state produced by apply and completes the step. A
// history upload failure is a run failure, not a warning.
func (e *Executor) finishApply(ctx context.Context, job store.Job, ws store.Workspace, step store.Step, sink *logSink) error {
	if err := e.archiveHistory(ctx, job, ws); err != nil {
		_ = e.completeStep(ctx, job, step, sink, "failed")
		return fmt.Errorf("archive state history: %w", err)
	}
	// The bundle has been used; a later run must not apply it again.
	e.cleanupPlanArtifacts(ctx, job)
	return e.completeStep(ctx, job, step, sink, "completed")
}

// startStep marks the job and step running. It returns false when the job was
// cancelled while the workspace was being prepared, so a discarded run is not
// resurrected by the executor.
func (e *Executor) startStep(ctx context.Context, job store.Job, step store.Step) bool {
	if current, err := e.deps.Store.GetJob(ctx, job.ID); err == nil && isCancelledStatus(current.Status) {
		return false
	}
	if _, err := e.deps.Store.UpdateJobStatus(ctx, store.UpdateJobStatusParams{
		ID:     job.ID,
		Status: "running",
	}); err != nil {
		// The conditional update refuses to move a cancelled job, which also
		// closes the gap between the read above and this write.
		if errors.Is(err, pgx.ErrNoRows) {
			return false
		}
		e.deps.Logger.Warn("could not mark job running", "job_id", job.ID, "error", err)
	}
	if _, err := e.deps.Store.UpdateStepStatus(ctx, store.UpdateStepStatusParams{
		ID:     step.ID,
		Status: stringPointer("running"),
	}); err != nil {
		e.deps.Logger.Warn("could not mark step running", "step_id", step.ID, "error", err)
	}
	return true
}

func (e *Executor) completeStep(ctx context.Context, job store.Job, step store.Step, sink *logSink, status string) error {
	sink.Flush()
	output := sink.String()

	effective := status
	archiveErr := e.archiveStepLog(ctx, job, step, output)
	if archiveErr != nil {
		e.deps.Logger.Warn("could not archive step log", "step_id", step.ID, "error", archiveErr)
		if status == "completed" {
			effective = "failed"
		}
	}

	if err := e.deps.Store.UpdateStepOutput(ctx, store.UpdateStepOutputParams{
		ID:     step.ID,
		Output: stringPointer(output),
	}); err != nil {
		e.deps.Logger.Warn("could not save step output", "step_id", step.ID, "error", err)
	}
	if err := e.deps.Store.UpdateJobOutput(ctx, store.UpdateJobOutputParams{
		ID:     job.ID,
		Output: stringPointer(output),
	}); err != nil {
		e.deps.Logger.Warn("could not save job output", "job_id", job.ID, "error", err)
	}
	if _, err := e.deps.Store.UpdateStepStatus(ctx, store.UpdateStepStatusParams{
		ID:     step.ID,
		Status: stringPointer(effective),
	}); err != nil {
		e.deps.Logger.Warn("could not save step status", "step_id", step.ID, "error", err)
	}

	if archiveErr != nil && status == "completed" {
		return fmt.Errorf("archive step log: %w", archiveErr)
	}
	return nil
}

// archiveStepLog writes the final console output under the upstream object
// key. The inline step.output column remains for the TFE log endpoints.
func (e *Executor) archiveStepLog(ctx context.Context, job store.Job, step store.Step, output string) error {
	if e.deps.Storage == nil {
		return nil
	}
	key := e.deps.Layout.Output(job.OrganizationID, job.ID, step.ID)
	return e.deps.Storage.Put(ctx, key, strings.NewReader(output), int64(len(output)), "text/plain")
}

// inheritedEnvKeys are the host variables a Terraform command receives. The
// executor's own environment holds database, Redis, storage and signing secrets
// that untrusted configuration must not be able to read.
var inheritedEnvKeys = []string{
	"PATH", "HOME", "TMPDIR", "TMP", "TEMP", "TZ", "LANG", "LC_ALL",
	"SSL_CERT_FILE", "SSL_CERT_DIR", "HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY",
	"http_proxy", "https_proxy", "no_proxy", "SYSTEMROOT",
}

func baseEnvironment() []string {
	env := make([]string, 0, len(inheritedEnvKeys))
	for _, key := range inheritedEnvKeys {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}
	return env
}

// mergeEnvironment appends overrides after base, dropping base entries whose key
// an override sets, so a script's PATH replaces the inherited one.
func mergeEnvironment(base, overrides []string) []string {
	set := make(map[string]bool, len(overrides))
	for _, entry := range overrides {
		if key, _, ok := strings.Cut(entry, "="); ok {
			set[key] = true
		}
	}
	merged := make([]string, 0, len(base)+len(overrides))
	for _, entry := range base {
		if key, _, ok := strings.Cut(entry, "="); ok && set[key] {
			continue
		}
		merged = append(merged, entry)
	}
	return append(merged, overrides...)
}

// handleCommandError records a failed command and classifies it. A timeout is
// a failed step, a job cancellation is a cancelled step, and anything else is
// an actionable Terraform error.
func (e *Executor) handleCommandError(ctx, jobCtx context.Context, job store.Job, step store.Step, sink *logSink, label string, err error) error {
	if ctx.Err() != nil {
		// Shutting down: leave the step running so the reclaimed job resumes it.
		return ctx.Err()
	}
	if e.timedOut(jobCtx) {
		sink.WriteString(fmt.Sprintf("Job timed out after %s\n", e.deps.JobTimeout))
		_ = e.completeStep(ctx, job, step, sink, "failed")
		return e.timeoutError(err)
	}
	if jobCtx.Err() != nil && ctx.Err() == nil {
		_ = e.completeStep(ctx, job, step, sink, "cancelled")
		return errJobCancelled
	}
	_ = e.completeStep(ctx, job, step, sink, "failed")
	return fmt.Errorf("%s: %w", label, err)
}

// jobContext bounds a job by the configured timeout. Without a timeout it only
// follows the parent context.
func (e *Executor) jobContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if e.deps.JobTimeout > 0 {
		return context.WithTimeout(ctx, e.deps.JobTimeout)
	}
	return context.WithCancel(ctx)
}

func (e *Executor) timedOut(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.DeadlineExceeded)
}

func (e *Executor) timeoutError(cause error) error {
	return fmt.Errorf("job timed out after %s: %w", e.deps.JobTimeout, cause)
}

func (e *Executor) runCommand(ctx context.Context, dir string, env []string, sink *logSink, binary string, args ...string) error {
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	cmd.Env = mergeEnvironment(baseEnvironment(), env)
	cmd.Stdout = sink
	cmd.Stderr = sink
	configureProcessGroup(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		sink.Flush()
		return err
	case <-ctx.Done():
		killProcessGroup(cmd.Process)
		<-done
		sink.Flush()
		return ctx.Err()
	}
}

func (e *Executor) savePlan(ctx context.Context, job store.Job, step store.Step, runDir string) error {
	if e.deps.Storage == nil {
		return nil
	}
	planPath := filepath.Join(runDir, planFileName)
	file, err := os.Open(planPath)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	key := e.deps.Layout.Plan(job.OrganizationID, job.WorkspaceID, fmt.Sprintf("%d", job.ID), step.ID)
	return e.deps.Storage.Put(ctx, key, file, info.Size(), "application/octet-stream")
}

// savePlanJSON archives `terraform show -json` next to the binary plan, as
// upstream's saveTerraformPlan does.
func (e *Executor) savePlanJSON(ctx context.Context, job store.Job, step store.Step, runDir string, env []string, binary string) error {
	if e.deps.Storage == nil {
		return nil
	}
	document, err := e.planJSON(ctx, runDir, env, binary)
	if err != nil {
		return err
	}
	key := e.deps.Layout.PlanJSON(job.OrganizationID, job.WorkspaceID, fmt.Sprintf("%d", job.ID), step.ID)
	return e.deps.Storage.Put(ctx, key, bytes.NewReader(document), int64(len(document)), "application/json")
}

func (e *Executor) downloadPlan(ctx context.Context, job store.Job, planStep store.Step, runDir string) error {
	if e.deps.Storage == nil {
		return storage.ErrNotFound
	}
	key := e.deps.Layout.Plan(job.OrganizationID, job.WorkspaceID, fmt.Sprintf("%d", job.ID), planStep.ID)
	rc, err := e.deps.Storage.Get(ctx, key)
	if err != nil {
		return err
	}
	defer rc.Close()

	file, err := os.OpenFile(filepath.Join(runDir, planFileName), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.ReadFrom(rc)
	return err
}

func (e *Executor) binary(ws store.Workspace) string {
	if e.deps.Binary != "" {
		return e.deps.Binary
	}
	if strings.Contains(strings.ToLower(ws.IacType), "tofu") {
		return "tofu"
	}
	if path, err := exec.LookPath("terraform"); err == nil {
		return path
	}
	return "tofu"
}

// logSink fans command output out to Redis and keeps the final log for the
// step row.
type logSink struct {
	ctx      context.Context
	queue    LogPublisher
	logger   *slog.Logger
	jobID    int64
	stepID   string
	redactor *redactor

	mu      sync.Mutex
	pending string
	output  strings.Builder
	trunc   bool
}

func newLogSink(ctx context.Context, q LogPublisher, logger *slog.Logger, jobID int64, stepID string, redact *redactor) *logSink {
	return &logSink{ctx: ctx, queue: q, logger: logger, jobID: jobID, stepID: stepID, redactor: redact}
}

func (s *logSink) Write(p []byte) (int, error) {
	s.mu.Lock()
	s.pending += string(p)
	var batch []string
	for {
		index := strings.IndexByte(s.pending, '\n')
		if index < 0 {
			break
		}
		line := s.pending[:index+1]
		s.pending = s.pending[index+1:]
		batch = append(batch, s.record(line))
	}
	s.mu.Unlock()
	s.publish(batch)
	return len(p), nil
}

func (s *logSink) WriteString(line string) {
	_, _ = s.Write([]byte(line))
}

// Flush publishes a trailing line that was not newline terminated.
func (s *logSink) Flush() {
	s.mu.Lock()
	var batch []string
	if s.pending != "" {
		batch = append(batch, s.record(s.pending))
		s.pending = ""
	}
	s.mu.Unlock()
	s.publish(batch)
}

// record redacts and stores one line, returning what to publish. The caller
// holds the mutex.
func (s *logSink) record(line string) string {
	line = s.redactor.redact(line)
	if !s.trunc {
		if s.output.Len()+len(line) > maxLogBytes {
			s.trunc = true
			s.output.WriteString("\n[terrakube: log truncated]\n")
		} else {
			s.output.WriteString(line)
		}
	}
	return logLinePrefix + line
}

// publish appends the batch as one live log entry after the mutex is released:
// the Redis round trip must not gate the command's output pipe or another
// writer.
func (s *logSink) publish(batch []string) {
	if len(batch) == 0 || s.queue == nil {
		return
	}
	if _, err := s.queue.PublishCapped(s.ctx, fmt.Sprintf("%d", s.jobID), map[string]any{
		"stepId": s.stepID,
		"output": strings.Join(batch, ""),
	}, maxLogStreamEntries); err != nil && s.logger != nil {
		s.logger.Warn("could not publish live log lines", "job_id", s.jobID, "error", err)
	}
}

func (s *logSink) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.output.String()
}
