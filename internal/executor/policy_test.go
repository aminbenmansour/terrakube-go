package executor

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func policySink() *logSink {
	return newLogSink(context.Background(), nil, testLogger(), 0, "", newRedactor(nil))
}

func TestParseOPAResult(t *testing.T) {
	tests := []struct {
		name string
		json string
		deny int
		soft int
		warn int
	}{
		{
			name: "passing policy",
			json: `{"result":[{"expressions":[{"value":{"deny":[],"soft_mandatory":[],"warn":[]}}]}]}`,
		},
		{
			name: "hard violation",
			json: `{"result":[{"expressions":[{"value":{"deny":[{"rule_id":"no_public_bucket","resource":"aws_s3_bucket.x","msg":"bucket must not be public"}]}}]}]}`,
			deny: 1,
		},
		{
			name: "soft violation",
			json: `{"result":[{"expressions":[{"value":{"soft_mandatory":[{"rule_id":"naming","msg":"name too short"}]}}]}]}`,
			soft: 1,
		},
		{
			name: "warning",
			json: `{"result":[{"expressions":[{"value":{"warn":["tag the resource"]}}]}]}`,
			warn: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			deny, soft, warn, err := parseOPAResult([]byte(test.json))
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if len(deny) != test.deny || len(soft) != test.soft || len(warn) != test.warn {
				t.Fatalf("violations = %d/%d/%d, want %d/%d/%d", len(deny), len(soft), len(warn), test.deny, test.soft, test.warn)
			}
		})
	}

	t.Run("opa error document", func(t *testing.T) {
		if _, _, _, err := parseOPAResult([]byte(`{"errors":[{"message":"rego_parse_error"}]}`)); err == nil {
			t.Fatal("expected the OPA error to be returned")
		}
	})
}

func TestFinalizePolicyResult(t *testing.T) {
	deny := policyViolation{RuleID: "no_public_bucket", Address: "aws_s3_bucket.x", Message: "bucket must not be public"}
	warn := policyViolation{RuleID: "naming", Address: "global", Message: "tag the resource", Status: "WARNING"}

	tests := []struct {
		name        string
		enforcement string
		violations  []policyViolation
		wantStatus  string
		wantHard    int32
		wantSoft    int32
		wantWarn    int32
	}{
		{name: "hard", enforcement: enforcementHard, violations: []policyViolation{deny}, wantStatus: evaluationFailed, wantHard: 1},
		{name: "soft", enforcement: enforcementSoft, violations: []policyViolation{deny}, wantStatus: evaluationWaitingApproval, wantSoft: 1},
		{name: "advisory", enforcement: enforcementAdvisory, violations: []policyViolation{deny}, wantStatus: evaluationWarning, wantWarn: 1},
		{name: "warning only", enforcement: enforcementHard, violations: []policyViolation{warn}, wantStatus: evaluationWarning, wantWarn: 1},
		{name: "no violations", enforcement: enforcementHard, wantStatus: evaluationPassed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := policyResult{Violations: test.violations}
			finalizePolicyResult(&result, test.enforcement, "", policySink())
			if result.Status != test.wantStatus {
				t.Errorf("status = %q, want %q", result.Status, test.wantStatus)
			}
			if result.HardMandatoryViolations != test.wantHard ||
				result.SoftMandatoryViolations != test.wantSoft ||
				result.WarningRules != test.wantWarn {
				t.Errorf("counts = %d/%d/%d, want %d/%d/%d",
					result.HardMandatoryViolations, result.SoftMandatoryViolations, result.WarningRules,
					test.wantHard, test.wantSoft, test.wantWarn)
			}
		})
	}

	t.Run("shadow level reports without blocking", func(t *testing.T) {
		result := policyResult{Violations: []policyViolation{deny}}
		finalizePolicyResult(&result, enforcementSoft, enforcementHard, policySink())
		if result.HardMandatoryViolations != 0 {
			t.Fatalf("hard violations = %d, want 0", result.HardMandatoryViolations)
		}
		if result.SoftMandatoryViolations != 1 || result.ShadowHardViolations != 1 {
			t.Fatalf("soft/shadow hard = %d/%d, want 1/1", result.SoftMandatoryViolations, result.ShadowHardViolations)
		}
	})
}

func TestPolicyExemptions(t *testing.T) {
	exemptions := []store.PolicyExemption{
		{PolicySetID: "set-1", RuleID: "no_public_bucket", TicketReference: "OPS-1", Justification: "migration"},
		{PolicySetID: "set-2", RuleID: "no_public_bucket", TicketReference: "OPS-2"},
	}
	deny := []policyViolation{{RuleID: "no_public_bucket", Address: "aws_s3_bucket.x", Message: "bucket must not be public"}}

	result := policyResult{}
	applyPolicyExemptions(&result, "set-1", deny, nil, nil, exemptions, policySink())

	if len(result.Violations) != 0 {
		t.Fatalf("violations = %d, want 0 after the exemption", len(result.Violations))
	}
	if len(result.ExemptedViolations) != 1 || result.ExemptedViolations[0].TicketReference != "OPS-1" {
		t.Fatalf("exempted violations = %+v", result.ExemptedViolations)
	}

	t.Run("expired exemption does not apply", func(t *testing.T) {
		expired := []store.PolicyExemption{{
			PolicySetID: "set-1",
			RuleID:      "no_public_bucket",
			ExpiresAt:   pgtype.Timestamptz{Time: time.Now().Add(-time.Hour), Valid: true},
		}}
		result := policyResult{}
		applyPolicyExemptions(&result, "set-1", deny, nil, nil, expired, policySink())
		if len(result.Violations) != 1 {
			t.Fatalf("violations = %d, want 1 for an expired exemption", len(result.Violations))
		}
	})

	t.Run("other policy set does not apply", func(t *testing.T) {
		result := policyResult{}
		applyPolicyExemptions(&result, "set-3", deny, nil, nil, exemptions, policySink())
		if len(result.Violations) != 1 {
			t.Fatalf("violations = %d, want 1", len(result.Violations))
		}
	})
}

func TestConfinedDir(t *testing.T) {
	base := t.TempDir()
	if dir, err := confinedDir(base, "/"); err != nil || dir != base {
		t.Fatalf("root folder = %q, %v; want %q", dir, err, base)
	}
	if _, err := confinedDir(base, "../escape"); err == nil {
		t.Fatal("expected a traversal error")
	}
	if dir, err := confinedDir(base, "policies"); err != nil || !strings.HasSuffix(dir, "policies") {
		t.Fatalf("nested folder = %q, %v", dir, err)
	}
}
