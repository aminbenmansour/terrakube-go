package executor

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// runDriftEvaluation evaluates the plan archived by the run that dispatched
// this drift job. It mirrors upstream's policyEvaluation flow: no configuration
// checkout, no approval and no apply, just OPA against the saved plan JSON.
func (e *Executor) runDriftEvaluation(ctx context.Context, job store.Job, ws store.Workspace, step store.Step) error {
	jobCtx, stopWatching := e.watchJob(ctx, job.ID)
	defer stopWatching()
	jobCtx, stopTimeout := e.jobContext(jobCtx)
	defer stopTimeout()

	sink := newLogSink(ctx, e.deps.Queue, e.deps.Logger, job.ID, step.ID, newRedactor(nil))
	if !e.startStep(ctx, job, step) {
		return errJobCancelled
	}
	fail := func(err error) error {
		_ = e.completeStep(ctx, job, step, sink, "failed")
		return err
	}

	sourceJobID, err := driftSourceJob(job)
	if err != nil {
		return fail(err)
	}
	planJSON, err := e.loadDriftPlan(jobCtx, job, sourceJobID)
	if err != nil {
		return fail(err)
	}
	sink.WriteString(fmt.Sprintf("Evaluating policy drift against run %d\n", sourceJobID))

	runDir, err := os.MkdirTemp(e.deps.WorkDir, fmt.Sprintf("terrakube-drift-%d-", job.ID))
	if err != nil {
		return fail(fmt.Errorf("create drift workspace: %w", err))
	}
	defer func() { _ = os.RemoveAll(runDir) }()

	sets, exemptions, err := e.resolvePolicySets(jobCtx, job, ws)
	if err != nil {
		return fail(err)
	}
	if len(sets) == 0 {
		sink.WriteString("No policy set applies; nothing to evaluate\n")
		if err := e.completeStep(ctx, job, step, sink, "completed"); err != nil {
			return err
		}
		return e.finishJob(ctx, job, ws, "completed")
	}

	summary, err := e.evaluatePolicySets(jobCtx, job, ws, step, runDir, sets, exemptions, planJSON, sink)
	if err != nil {
		return fail(err)
	}

	// Upstream fails the drift run on hard violations and finishes it
	// otherwise. A soft violation has no approval step to wait on here, so the
	// evaluation stays WAITING_APPROVAL and the run completes.
	status := "completed"
	if summary.hard > 0 {
		status = "failed"
	}
	if err := e.completeStep(ctx, job, step, sink, status); err != nil {
		return err
	}
	if err := e.finishJob(ctx, job, ws, status); err != nil {
		return err
	}
	e.notifyPolicyViolations(ctx, job, ws, sets, summary, status)
	return nil
}

func driftSourceJob(job store.Job) (int64, error) {
	if job.TriggeredByJobID == nil {
		return 0, fmt.Errorf("drift job %d has no source run", job.ID)
	}
	return *job.TriggeredByJobID, nil
}

// loadDriftPlan reads the plan JSON archived by the source run's plan step.
func (e *Executor) loadDriftPlan(ctx context.Context, job store.Job, sourceJobID int64) ([]byte, error) {
	if e.deps.Storage == nil {
		return nil, fmt.Errorf("drift evaluation needs object storage")
	}
	sourceStep, err := e.deps.Store.GetStepByJobAndNumber(ctx, store.GetStepByJobAndNumberParams{
		JobID:      sourceJobID,
		StepNumber: planStepNumber,
	})
	if err != nil {
		return nil, fmt.Errorf("find source plan step: %w", err)
	}
	key := e.deps.Layout.PlanJSON(job.OrganizationID, job.WorkspaceID, strconv.FormatInt(sourceJobID, 10), sourceStep.ID)
	body, err := e.deps.Storage.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("read archived plan JSON: %w", err)
	}
	defer body.Close()
	document, err := io.ReadAll(body)
	if err != nil {
		return nil, fmt.Errorf("read archived plan JSON: %w", err)
	}
	if len(document) == 0 {
		return nil, fmt.Errorf("archived plan JSON is empty")
	}
	return document, nil
}
