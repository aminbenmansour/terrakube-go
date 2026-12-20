package reconciliation

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/aminbenmansour/terrakube-go/internal/jobstatus"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// Store is the persistence the service needs. LockJob runs fn in a
// transaction holding the job row lock.
type Store interface {
	ListJobsForReconciliation(ctx context.Context) ([]store.Job, error)
	ListStepsByJob(ctx context.Context, jobID int64) ([]store.Step, error)
	LockJob(ctx context.Context, jobID int64, fn func(store.Querier) error) error
}

// Publisher publishes a job status event after a committed transition.
type Publisher func(ctx context.Context, event jobstatus.Event) error

// Service reports and reconciles stuck non-terminal jobs.
type Service struct {
	store   Store
	publish Publisher
}

// NewService builds a reconciliation service.
func NewService(store Store, publish Publisher) *Service {
	return &Service{store: store, publish: publish}
}

// Report lists active jobs with at least one step and no active step, each
// with its derived outcome and deterministic target as a dry run.
func (s *Service) Report(ctx context.Context) ([]ReconciliationResult, error) {
	jobs, err := s.store.ListJobsForReconciliation(ctx)
	if err != nil {
		return nil, fmt.Errorf("reconciliation: list jobs: %w", err)
	}
	results := make([]ReconciliationResult, 0, len(jobs))
	for _, job := range jobs {
		steps, err := s.store.ListStepsByJob(ctx, job.ID)
		if err != nil {
			return nil, fmt.Errorf("reconciliation: list steps for job %d: %w", job.ID, err)
		}
		if len(steps) == 0 || hasActiveWork(steps) {
			continue
		}
		outcome := Derive(job, steps)
		disposition := DispositionHeldAnomaly
		if outcome.IsTerminalTransition() {
			disposition = DispositionDryRun
		}
		results = append(results, resultFor(job, &outcome, outcome.TargetStatus(), disposition, evidenceFor(steps)))
	}
	return results, nil
}

// Reconcile locks one job, derives its outcome, and (unless dryRun) applies
// deterministic transitions atomically with an event row and workspace status
// refresh. Already-terminal jobs and anomalies are left untouched.
func (s *Service) Reconcile(ctx context.Context, jobID int64, dryRun bool) (ReconciliationResult, error) {
	var result ReconciliationResult
	var applied *store.Job
	err := s.store.LockJob(ctx, jobID, func(q store.Querier) error {
		job, err := q.LockJobForUpdate(ctx, jobID)
		if err != nil {
			return fmt.Errorf("reconciliation: lock job %d: %w", jobID, err)
		}
		steps, err := q.ListStepsByJob(ctx, jobID)
		if err != nil {
			return fmt.Errorf("reconciliation: list steps for job %d: %w", jobID, err)
		}
		evidence := evidenceFor(steps)
		if hasActiveWork(steps) {
			result = resultFor(job, nil, nil, DispositionSkippedHasWork, evidence)
			return nil
		}
		outcome := Derive(job, steps)
		switch outcome {
		case OutcomeAlreadyTerminal:
			result = resultFor(job, &outcome, nil, DispositionAlreadyTerminal, evidence)
			return nil
		case OutcomeRetainWaitingApproval, OutcomeAnomaly:
			result = resultFor(job, &outcome, nil, DispositionHeldAnomaly, evidence)
			return nil
		}
		target := outcome.TargetStatus()
		if target == nil {
			result = resultFor(job, &outcome, nil, DispositionHeldAnomaly, evidence)
			return nil
		}
		if dryRun {
			result = resultFor(job, &outcome, target, DispositionDryRun, evidence)
			return nil
		}
		updated, err := q.UpdateJobStatus(ctx, store.UpdateJobStatusParams{ID: job.ID, Status: *target})
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			return fmt.Errorf("reconciliation: update job %d: %w", job.ID, err)
		}
		if err := q.SetWorkspaceLastJob(ctx, store.SetWorkspaceLastJobParams{
			ID: job.WorkspaceID, LastJobStatus: *target,
		}); err != nil {
			return fmt.Errorf("reconciliation: refresh workspace %s: %w", job.WorkspaceID, err)
		}
		// UpdateJobStatus's final SELECT reads the statement snapshot, so its
		// returned row still carries the previous status.
		updated.Status = *target
		result = resultFor(updated, &outcome, target, DispositionApplied, evidence)
		applied = &updated
		return nil
	})
	if err != nil {
		return ReconciliationResult{}, err
	}
	if applied != nil && s.publish != nil {
		_ = s.publish(ctx, jobstatus.Event{
			JobID:          applied.ID,
			WorkspaceID:    applied.WorkspaceID,
			OrganizationID: applied.OrganizationID,
			Status:         applied.Status,
		})
	}
	return result, nil
}

func resultFor(
	job store.Job,
	outcome *DerivedOutcome,
	target *string,
	disposition Disposition,
	evidence []StepEvidence,
) ReconciliationResult {
	return ReconciliationResult{
		JobID:          job.ID,
		CurrentStatus:  job.Status,
		DerivedOutcome: outcome,
		TargetStatus:   target,
		Disposition:    disposition,
		Evidence:       evidence,
	}
}

func evidenceFor(steps []store.Step) []StepEvidence {
	ordered := make([]store.Step, len(steps))
	copy(ordered, steps)
	slices.SortStableFunc(ordered, func(a, b store.Step) int {
		return cmp.Compare(a.StepNumber, b.StepNumber)
	})
	evidence := make([]StepEvidence, 0, len(ordered))
	for _, step := range ordered {
		evidence = append(evidence, StepEvidence{StepNumber: step.StepNumber, Status: step.Status})
	}
	return evidence
}

func hasActiveWork(steps []store.Step) bool {
	for _, step := range steps {
		if step.Status == nil {
			continue
		}
		switch *step.Status {
		case "pending", "running", "queue":
			return true
		}
	}
	return false
}
