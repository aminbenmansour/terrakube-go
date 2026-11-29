package executor

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/config"
	"github.com/aminbenmansour/terrakube-go/internal/db"
	"github.com/aminbenmansour/terrakube-go/internal/policy"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
	"github.com/aminbenmansour/terrakube-go/migrations"
)

// TestExecutorPolicyGate runs the plan step against a real database with a fake
// OPA binary. It proves the four outcomes the policy engine has to produce: a
// passing set lets the auto-applied run finish, a hard violation blocks the
// apply, an engine failure fails closed, and a workspace with no attached set is
// never evaluated.
func TestExecutorPolicyGate(t *testing.T) {
	databaseURL := os.Getenv("TERRAKUBE_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TERRAKUBE_TEST_DATABASE_URL to run the executor policy gate test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	pool, err := db.NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool, migrations.Files, "."); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	st := store.New(pool)

	backend, err := storage.New(ctx, config.Storage{Type: config.StorageTypeLocal, LocalPath: t.TempDir()})
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	layout := tfstate.NewLayout("local")

	tests := []struct {
		name       string
		attachSet  bool
		opa        string
		wantStatus string
		wantEval   string
		wantHard   int32
		wantSoft   int32
		wantPassed int32
		compliance string
	}{
		{
			name:       "no policy set",
			wantStatus: "completed",
			compliance: "UNKNOWN",
		},
		{
			name:       "passing policy",
			attachSet:  true,
			opa:        `echo '{"result":[{"expressions":[{"value":{"deny":[],"soft_mandatory":[],"warn":[]}}]}]}'`,
			wantStatus: "completed",
			wantEval:   "PASSED",
			wantPassed: 1,
			compliance: "COMPLIANT",
		},
		{
			name:       "hard violation blocks the apply",
			attachSet:  true,
			opa:        `echo '{"result":[{"expressions":[{"value":{"deny":[{"rule_id":"no_public_bucket","resource":"aws_s3_bucket.x","msg":"bucket must not be public"}]}}]}]}'`,
			wantStatus: "waitingApproval",
			wantEval:   "FAILED",
			wantHard:   1,
			compliance: "NON_COMPLIANT",
		},
		{
			name:       "engine failure fails closed",
			attachSet:  true,
			opa:        `echo "opa exploded" >&2; exit 1`,
			wantStatus: "waitingApproval",
			wantEval:   "FAILED",
			wantHard:   1,
			compliance: "NON_COMPLIANT",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			job, orgID, wsID := seedPolicyJob(t, ctx, st, backend, layout, test.attachSet)

			deps := Deps{
				Store:     st,
				Storage:   backend,
				Layout:    layout,
				Logger:    testLogger(),
				PublicURL: "https://example.invalid",
				Binary:    fakeTerraform(t),
				WorkDir:   t.TempDir(),
			}
			if test.attachSet {
				deps.OPA = fakeOPA(t, test.opa)
			}

			if err := New(deps).processJob(ctx, job.ID); err != nil {
				t.Fatalf("process job: %v", err)
			}

			final, err := st.GetJob(ctx, job.ID)
			if err != nil {
				t.Fatalf("load job: %v", err)
			}
			if final.Status != test.wantStatus {
				t.Fatalf("job status = %q, want %q", final.Status, test.wantStatus)
			}

			evaluations, err := st.ListPolicyEvaluationsByJob(ctx, job.ID)
			if err != nil {
				t.Fatalf("list evaluations: %v", err)
			}
			if !test.attachSet {
				if len(evaluations) != 0 {
					t.Fatalf("evaluations = %d, want 0 for a workspace without policies", len(evaluations))
				}
			} else {
				if len(evaluations) != 1 {
					t.Fatalf("evaluations = %d, want 1", len(evaluations))
				}
				evaluation := evaluations[0]
				if evaluation.Status != test.wantEval ||
					evaluation.HardMandatoryViolations != test.wantHard ||
					evaluation.SoftMandatoryViolations != test.wantSoft ||
					evaluation.PassedRules != test.wantPassed {
					t.Fatalf("evaluation = %+v, want %s %d/%d/%d",
						evaluation, test.wantEval, test.wantHard, test.wantSoft, test.wantPassed)
				}
				if test.wantHard > 0 && evaluation.StorageUri == nil {
					t.Error("violations were not archived")
				}
			}

			ws, err := st.GetWorkspace(ctx, wsID)
			if err != nil {
				t.Fatalf("load workspace: %v", err)
			}
			if ws.PolicyComplianceStatus != test.compliance {
				t.Errorf("compliance = %q, want %q", ws.PolicyComplianceStatus, test.compliance)
			}

			// The approval guard must agree with the stored evaluation, so the
			// executor and both approval endpoints cannot drift.
			blocked := policy.BlockingReason(evaluations) != ""
			if blocked != (test.wantStatus != "completed") {
				t.Errorf("guard blocked = %v for job status %q", blocked, final.Status)
			}

			if test.wantStatus == "waitingApproval" {
				step, err := st.GetStepByJobAndNumber(ctx, store.GetStepByJobAndNumberParams{
					JobID:      job.ID,
					StepNumber: planStepNumber,
				})
				if err != nil {
					t.Fatalf("load plan step: %v", err)
				}
				if step.Output == nil || !strings.Contains(*step.Output, "violation") {
					t.Errorf("plan step output does not report the violation: %v", deref(step.Output))
				}
			}

			if orgID == "" {
				t.Fatal("seed returned an empty organization")
			}
		})
	}
}

func seedPolicyJob(t *testing.T, ctx context.Context, st *store.Queries, backend storage.Backend, layout tfstate.Layout, attachSet bool) (store.Job, string, string) {
	t.Helper()

	orgID := uuid.NewString()
	if _, err := st.CreateOrganization(ctx, store.CreateOrganizationParams{
		ID:            orgID,
		Name:          "policy-e2e-" + orgID[:8],
		ExecutionMode: "remote",
	}); err != nil {
		t.Fatalf("create organization: %v", err)
	}
	projectID := uuid.NewString()
	if _, err := st.CreateProject(ctx, store.CreateProjectParams{
		ID:             projectID,
		Name:           "policy-e2e",
		OrganizationID: orgID,
	}); err != nil {
		t.Fatalf("create project: %v", err)
	}
	wsID := uuid.NewString()
	if _, err := st.CreateWorkspace(ctx, store.CreateWorkspaceParams{
		ID:             wsID,
		Name:           "policy-e2e",
		OrganizationID: orgID,
		ProjectID:      &projectID,
		IacType:        "opentofu",
	}); err != nil {
		t.Fatalf("create workspace: %v", err)
	}

	if attachSet {
		setID := uuid.NewString()
		if _, err := st.CreatePolicySet(ctx, store.CreatePolicySetParams{
			ID:               setID,
			Name:             "policy-e2e",
			EnforcementLevel: "HARD_MANDATORY",
			OrganizationID:   orgID,
		}); err != nil {
			t.Fatalf("create policy set: %v", err)
		}
		if _, err := st.CreatePolicyAttachment(ctx, store.CreatePolicyAttachmentParams{
			ID:          uuid.NewString(),
			PolicySetID: setID,
			WorkspaceID: &wsID,
		}); err != nil {
			t.Fatalf("attach policy set: %v", err)
		}
	}

	contentID := uuid.NewString()
	archive := tarGz(t, map[string]string{"main.tf": `resource "terraform_data" "example" {}`})
	if err := backend.Put(ctx, layout.Content(contentID), bytes.NewReader(archive), int64(len(archive)), "application/gzip"); err != nil {
		t.Fatalf("store configuration: %v", err)
	}
	source := "https://example.invalid/remote/tfe/v2/configuration-versions/" + contentID + "/terraformContent.tar.gz"

	job, err := st.CreateJob(ctx, store.CreateJobParams{
		OrganizationID: orgID,
		WorkspaceID:    wsID,
		Status:         "pending",
		Via:            "cli",
		AutoApply:      true,
		Refresh:        true,
	})
	if err != nil {
		t.Fatalf("create job: %v", err)
	}
	if _, err := st.SetJobOverrideSource(ctx, store.SetJobOverrideSourceParams{
		ID:             job.ID,
		OverrideSource: &source,
		OverrideBranch: stringPointer("remote-content"),
	}); err != nil {
		t.Fatalf("set configuration source: %v", err)
	}
	for _, spec := range []struct {
		number int32
		name   string
	}{
		{planStepNumber, "Plan"},
		{approvalStepNumber, "Approve"},
		{applyStepNumber, "Apply"},
	} {
		if _, err := st.CreateStep(ctx, store.CreateStepParams{
			ID:         uuid.NewString(),
			JobID:      job.ID,
			StepNumber: spec.number,
			Name:       stringPointer(spec.name),
			Status:     stringPointer("pending"),
			LogStatus:  stringPointer("pending"),
		}); err != nil {
			t.Fatalf("create step %d: %v", spec.number, err)
		}
	}
	return job, orgID, wsID
}

func fakeTerraform(t *testing.T) string {
	t.Helper()
	script := "#!/bin/sh\n" +
		"echo \"fake tofu $*\"\n" +
		"case \"$1\" in\n" +
		"  plan) : > tfplan ;;\n" +
		"  show) echo '{\"format_version\":\"1.2\"}' ;;\n" +
		"esac\n" +
		"exit 0\n"
	return writeScript(t, script)
}

func fakeOPA(t *testing.T, body string) string {
	t.Helper()
	return writeScript(t, "#!/bin/sh\n"+body+"\n")
}

func writeScript(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "script")
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}
	return path
}
