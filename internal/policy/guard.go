// Package policy holds the rules that decide whether a run's policy
// evaluations let it be applied. It mirrors upstream's PolicyApprovalGuard.
package policy

import "github.com/aminbenmansour/terrakube-go/internal/store"

// evaluationFailed is the status the executor stores when the engine ran but
// reported violations, or when it could not run at all.
const evaluationFailed = "FAILED"

// BlockingReason returns why the run cannot be applied yet, or "" when it can.
// A hard violation is never approvable, an evaluation that failed without
// counting a violation means the engine never ran, and a soft violation needs
// an override first. Shadow and advisory results never block.
func BlockingReason(rows []store.ListPolicyEvaluationsByJobRow) string {
	for _, row := range rows {
		if row.HardMandatoryViolations > 0 {
			return "The run cannot be applied: a policy check has hard-mandatory violations, which cannot be overridden."
		}
	}
	for _, row := range rows {
		if row.Status == evaluationFailed && row.HardMandatoryViolations == 0 && row.SoftMandatoryViolations == 0 {
			return "The run cannot be applied: the policy engine failed, so the plan was not checked."
		}
	}
	for _, row := range rows {
		if row.SoftMandatoryViolations > 0 && row.OverrideID == nil {
			return "The run cannot be applied: a policy check has soft-mandatory violations that have not been overridden."
		}
	}
	return ""
}
