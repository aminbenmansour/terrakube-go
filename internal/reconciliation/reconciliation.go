// Package reconciliation repairs jobs stuck non-terminal with no executable
// step left, mirroring upstream's JobTerminalStateDeriver and
// JobReconciliationService.
package reconciliation

import "github.com/aminbenmansour/terrakube-go/internal/store"

// DerivedOutcome is the terminal status implied by a job's persisted step
// outcomes. Only terminal-transition outcomes carry a target status.
type DerivedOutcome string

const (
	OutcomeAlreadyTerminal       DerivedOutcome = "ALREADY_TERMINAL"
	OutcomeFailed                DerivedOutcome = "FAILED"
	OutcomeCancelled             DerivedOutcome = "CANCELLED"
	OutcomeRejected              DerivedOutcome = "REJECTED"
	OutcomeCompleted             DerivedOutcome = "COMPLETED"
	OutcomeRetainWaitingApproval DerivedOutcome = "RETAIN_WAITING_APPROVAL"
	OutcomeAnomaly               DerivedOutcome = "ANOMALY"
)

// TargetStatus is the job status a transition outcome moves to.
func (o DerivedOutcome) TargetStatus() *string {
	var target string
	switch o {
	case OutcomeFailed:
		target = "failed"
	case OutcomeCancelled:
		target = "cancelled"
	case OutcomeRejected:
		target = "rejected"
	case OutcomeCompleted:
		target = "completed"
	default:
		return nil
	}
	return &target
}

// IsTerminalTransition reports whether the outcome moves the job to a target.
func (o DerivedOutcome) IsTerminalTransition() bool {
	return o.TargetStatus() != nil
}

// Disposition says what one reconciliation result means for the job.
type Disposition string

const (
	DispositionApplied         Disposition = "APPLIED"
	DispositionAlreadyTerminal Disposition = "ALREADY_TERMINAL"
	DispositionDryRun          Disposition = "DRY_RUN"
	DispositionHeldAnomaly     Disposition = "HELD_ANOMALY"
	DispositionSkippedHasWork  Disposition = "SKIPPED_HAS_WORK"
	DispositionRace            Disposition = "RACE"
)

// StepEvidence is one persisted step outcome included in a report.
type StepEvidence struct {
	StepNumber int32   `json:"stepNumber"`
	Status     *string `json:"status"`
}

// ReconciliationResult is the JSON shape upstream's controller returns for a
// report entry or one reconcile call.
type ReconciliationResult struct {
	JobID          int64           `json:"jobId"`
	CurrentStatus  string          `json:"currentStatus"`
	DerivedOutcome *DerivedOutcome `json:"derivedOutcome"`
	TargetStatus   *string         `json:"targetStatus"`
	Disposition    Disposition     `json:"disposition"`
	Evidence       []StepEvidence  `json:"evidence"`
}

// Derive applies upstream's precedence to a non-terminal job with no active
// step: terminal job, failed step, cancelled step, rejected job or step,
// waiting approval, all done-ok, then anomaly.
func Derive(job store.Job, steps []store.Step) DerivedOutcome {
	if isTerminalJobStatus(job.Status) {
		return OutcomeAlreadyTerminal
	}
	if hasStepStatus(steps, "failed") {
		return OutcomeFailed
	}
	if hasStepStatus(steps, "cancelled") {
		return OutcomeCancelled
	}
	if job.Status == "rejected" || hasStepStatus(steps, "rejected") {
		return OutcomeRejected
	}
	if job.Status == "waitingApproval" {
		return OutcomeRetainWaitingApproval
	}
	if len(steps) > 0 && allStepsDoneOK(steps) {
		return OutcomeCompleted
	}
	return OutcomeAnomaly
}

func isTerminalJobStatus(status string) bool {
	switch status {
	case "completed", "failed", "rejected", "cancelled", "noChanges":
		return true
	default:
		return false
	}
}

func hasStepStatus(steps []store.Step, status string) bool {
	for _, step := range steps {
		if step.Status != nil && *step.Status == status {
			return true
		}
	}
	return false
}

func allStepsDoneOK(steps []store.Step) bool {
	for _, step := range steps {
		if step.Status == nil {
			return false
		}
		if *step.Status != "completed" && *step.Status != "notExecuted" {
			return false
		}
	}
	return len(steps) > 0
}
