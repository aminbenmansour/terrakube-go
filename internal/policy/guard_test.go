package policy

import (
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func TestBlockingReason(t *testing.T) {
	tests := []struct {
		name        string
		rows        []store.ListPolicyEvaluationsByJobRow
		wantBlocked bool
	}{
		{
			name: "no evaluations",
		},
		{
			name: "passed",
			rows: []store.ListPolicyEvaluationsByJobRow{{Status: "PASSED", PassedRules: 4}},
		},
		{
			name:        "hard violation is never approvable",
			rows:        []store.ListPolicyEvaluationsByJobRow{{Status: "FAILED", HardMandatoryViolations: 1}},
			wantBlocked: true,
		},
		{
			name:        "engine failure without a violation still blocks",
			rows:        []store.ListPolicyEvaluationsByJobRow{{Status: "FAILED"}},
			wantBlocked: true,
		},
		{
			name:        "unresolved soft violation blocks",
			rows:        []store.ListPolicyEvaluationsByJobRow{{Status: "FAILED", SoftMandatoryViolations: 2}},
			wantBlocked: true,
		},
		{
			name: "overridden soft violation passes",
			rows: []store.ListPolicyEvaluationsByJobRow{{
				Status:                  "FAILED",
				SoftMandatoryViolations: 2,
				OverrideID:              ptr("override-1"),
			}},
		},
		{
			name: "shadow and advisory results never block",
			rows: []store.ListPolicyEvaluationsByJobRow{{
				Status:               "WARNING",
				WarningRules:         3,
				ShadowHardViolations: 2,
			}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reason := BlockingReason(test.rows)
			if (reason != "") != test.wantBlocked {
				t.Fatalf("BlockingReason = %q, want blocked=%v", reason, test.wantBlocked)
			}
		})
	}
}

func ptr(value string) *string { return &value }
