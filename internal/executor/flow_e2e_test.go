package executor

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/config"
	"github.com/aminbenmansour/terrakube-go/internal/db"
	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
	"github.com/aminbenmansour/terrakube-go/migrations"
)

// TestExecutorRunsTheTemplateFlow proves the executor follows a job's TCL flow
// instead of assuming plan, approval and apply: a plan-only template finishes
// with the plan, and an unreadable one fails before running anything.
func TestExecutorRunsTheTemplateFlow(t *testing.T) {
	databaseURL := os.Getenv("TERRAKUBE_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TERRAKUBE_TEST_DATABASE_URL to run the executor template flow test")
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

	orgID := uuid.NewString()
	if _, err := st.CreateOrganization(ctx, store.CreateOrganizationParams{
		ID: orgID, Name: "flow-e2e-" + orgID[:8], ExecutionMode: "remote",
	}); err != nil {
		t.Fatalf("create organization: %v", err)
	}
	projectID := uuid.NewString()
	if _, err := st.CreateProject(ctx, store.CreateProjectParams{
		ID: projectID, Name: "flow-e2e", OrganizationID: orgID,
	}); err != nil {
		t.Fatalf("create project: %v", err)
	}
	wsID := uuid.NewString()
	vcsID := uuid.NewString()
	if _, err := st.CreateVCS(ctx, store.CreateVCSParams{
		ID: vcsID, Name: "flow-e2e", VcsType: "GITHUB",
		AccessToken: stringPointer("vcs-token"), OrganizationID: orgID,
	}); err != nil {
		t.Fatalf("create vcs connection: %v", err)
	}
	if _, err := st.CreateWorkspace(ctx, store.CreateWorkspaceParams{
		ID: wsID, Name: "flow-e2e", OrganizationID: orgID,
		ProjectID: &projectID, IacType: "opentofu", VcsID: &vcsID,
	}); err != nil {
		t.Fatalf("create workspace: %v", err)
	}

	contentID := uuid.NewString()
	archive := tarGz(t, map[string]string{"main.tf": `resource "terraform_data" "example" {}`})
	if err := backend.Put(ctx, layout.Content(contentID), bytes.NewReader(archive), int64(len(archive)), "application/gzip"); err != nil {
		t.Fatalf("store configuration: %v", err)
	}
	source := "https://example.invalid/remote/tfe/v2/configuration-versions/" + contentID + "/terraformContent.tar.gz"

	script := "#!/bin/sh\ncase \"$1\" in\n  plan) echo plan > tfplan ;;\nesac\nexit 0\n"
	binary := filepath.Join(t.TempDir(), "tofu")
	if err := os.WriteFile(binary, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake terraform: %v", err)
	}

	e := New(Deps{
		Store: st, Storage: backend, Layout: layout, Logger: testLogger(),
		PublicURL: "https://example.invalid", Binary: binary, WorkDir: t.TempDir(),
	})

	encode := func(flow string) *string {
		tcl := base64.StdEncoding.EncodeToString([]byte(flow))
		return &tcl
	}
	createJob := func(tcl *string) store.Job {
		t.Helper()
		job, err := st.CreateJob(ctx, store.CreateJobParams{
			OrganizationID: orgID, WorkspaceID: wsID, Status: "pending",
			Via: "SCHEDULE", Refresh: true, Tcl: tcl,
		})
		if err != nil {
			t.Fatalf("create job: %v", err)
		}
		if _, err := st.SetJobOverrideSource(ctx, store.SetJobOverrideSourceParams{
			ID: job.ID, OverrideSource: &source, OverrideBranch: stringPointer("remote-content"),
		}); err != nil {
			t.Fatalf("set configuration source: %v", err)
		}
		if err := jobflow.CreateSteps(ctx, st, job.ID, jobflow.Seed(tcl)); err != nil {
			t.Fatalf("seed steps: %v", err)
		}
		return job
	}

	t.Run("plan only", func(t *testing.T) {
		job := createJob(encode("flow:\n  - type: terraformPlan\n    name: Plan Only\n    step: 100\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed (a plan-only flow has no approval to wait for)", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if len(steps) != 1 || steps[0].StepNumber != 100 || deref(steps[0].Status) != "completed" {
			t.Fatalf("steps = %+v, want one completed plan", steps)
		}
	})
	t.Run("approval waits for its team", func(t *testing.T) {
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n" +
			"  - type: approval\n    step: 150\n    team: platform\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "waitingApproval" {
			t.Fatalf("status = %q, want waitingApproval", final.Status)
		}
		if final.ApprovalTeam == nil || *final.ApprovalTeam != "platform" {
			t.Fatalf("approval team = %v, want platform", final.ApprovalTeam)
		}
	})
	t.Run("approving a run executes the approval step's commands", func(t *testing.T) {
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n" +
			"  - type: approval\n    step: 150\n" +
			"    commands:\n" +
			"      - runtime: BASH\n        priority: 100\n        script: echo APPROVED_MARK\n" +
			"  - type: terraformApply\n    step: 200\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		if _, err := st.ApproveJob(ctx, store.ApproveJobParams{
			ID: job.ID, ApprovedBy: stringPointer("tester"),
		}); err != nil {
			t.Fatalf("approve job: %v", err)
		}
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() after approval = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		var approval *store.Step
		for i := range steps {
			if steps[i].StepNumber == 150 {
				approval = &steps[i]
			}
		}
		if approval == nil || deref(approval.Status) != "completed" {
			t.Fatalf("approval step = %+v, want one completed", approval)
		}
		if output := deref(approval.Output); !strings.Contains(output, "APPROVED_MARK") {
			t.Errorf("output = %q, want the approval command's echo", output)
		}
	})
	t.Run("rejecting a run executes the approval step's onReject scripts", func(t *testing.T) {
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n" +
			"  - type: approval\n    step: 150\n" +
			"    onReject:\n" +
			"      - runtime: BASH\n        priority: 100\n        script: echo REJECTED_MARK\n" +
			"  - type: terraformApply\n    step: 200\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		if _, err := st.UpdateJobStatus(ctx, store.UpdateJobStatusParams{ID: job.ID, Status: "rejected"}); err != nil {
			t.Fatalf("reject job: %v", err)
		}
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() after rejection = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "rejected" {
			t.Fatalf("status = %q, want rejected", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		for _, step := range steps {
			if step.StepNumber == 150 && !strings.Contains(deref(step.Output), "REJECTED_MARK") {
				t.Errorf("approval output = %q, want the onReject echo", deref(step.Output))
			}
			if step.StepNumber == 200 && strings.Contains(deref(step.Output), "Executing terraform apply") {
				t.Errorf("apply output = %q, a rejected run must not apply", deref(step.Output))
			}
			if step.StepNumber == 200 && deref(step.Status) != "failed" {
				t.Errorf("apply status = %q, want failed", deref(step.Status))
			}
		}
	})
	t.Run("a plan hands its artifact files to the apply", func(t *testing.T) {
		script := "#!/bin/sh\n" +
			"case \"$1\" in\n" +
			"  init) exit 0 ;;\n" +
			"  plan) : > tfplan; exit 2 ;;\n" +
			"  apply) [ -f build/app.zip ] || exit 1; exit 0 ;;\n" +
			"esac\nexit 0\n"
		binaryPath := filepath.Join(t.TempDir(), "tofu")
		if err := os.WriteFile(binaryPath, []byte(script), 0o755); err != nil {
			t.Fatalf("write fake terraform: %v", err)
		}
		withArtifacts := New(Deps{
			Store: st, Storage: backend, Layout: layout, Logger: testLogger(),
			PublicURL: "https://example.invalid", Binary: binaryPath, WorkDir: t.TempDir(),
		})
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n    artifacts:\n      - build/**\n" +
			"    commands:\n      - runtime: BASH\n        priority: 100\n        after: true\n" +
			"        script: mkdir -p build && echo artifact > build/app.zip\n" +
			"  - type: terraformApply\n    step: 200\n"))
		if err := withArtifacts.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed (the apply must have found the artifact)", final.Status)
		}
		if final.TerraformPlanArtifacts != nil {
			t.Errorf("artifacts location = %v, want it cleared after apply", final.TerraformPlanArtifacts)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		var applyStep store.Step
		for _, step := range steps {
			if step.StepNumber == 200 {
				applyStep = step
			}
		}
		if output := deref(applyStep.Output); !strings.Contains(output, "Restored 1 plan artifact file(s) before apply") {
			t.Errorf("apply output = %q, want the restore note", output)
		}
	})
	t.Run("a missing required artifact fails the plan", func(t *testing.T) {
		script := "#!/bin/sh\ncase \"$1\" in\n  plan) : > tfplan; exit 2 ;;\nesac\nexit 0\n"
		binaryPath := filepath.Join(t.TempDir(), "tofu")
		if err := os.WriteFile(binaryPath, []byte(script), 0o755); err != nil {
			t.Fatalf("write fake terraform: %v", err)
		}
		withArtifacts := New(Deps{
			Store: st, Storage: backend, Layout: layout, Logger: testLogger(),
			PublicURL: "https://example.invalid", Binary: binaryPath, WorkDir: t.TempDir(),
		})
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n    artifacts:\n      - build/**\n" +
			"  - type: terraformApply\n    step: 200\n"))
		if err := withArtifacts.processJob(ctx, job.ID); err == nil {
			t.Fatal("processJob() = nil, want the missing artifact failure")
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "failed" {
			t.Fatalf("status = %q, want failed", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if output := deref(steps[0].Output); !strings.Contains(output, `"build/**" matched no file`) {
			t.Errorf("plan output = %q, want the unmatched pattern", output)
		}
	})
	t.Run("a step runs the commands its repository imports", func(t *testing.T) {
		repository, branch := newCommandsRepository(t, "shared", "commands:\n"+
			"  - runtime: BASH\n"+
			"    script: echo imported-command-ran\n"+
			"    after: true\n")
		job := createJob(encode(fmt.Sprintf("flow:\n"+
			"  - type: terraformPlan\n"+
			"    step: 100\n"+
			"    importCommands:\n"+
			"      repository: %s\n"+
			"      folder: shared\n"+
			"      branch: %s\n", repository, branch)))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if output := deref(steps[0].Output); !strings.Contains(output, "imported-command-ran") {
			t.Errorf("plan output = %q, want the imported command's output", output)
		}
	})
	t.Run("step inputs pick organization globals", func(t *testing.T) {
		for _, global := range []store.CreateGlobalVariableParams{
			{ID: uuid.NewString(), VariableKey: "SHARED_ENV", VariableValue: "env-value", VariableCategory: "ENV", OrganizationID: orgID},
			{ID: uuid.NewString(), VariableKey: "UNUSED_ENV", VariableValue: "unused", VariableCategory: "ENV", OrganizationID: orgID},
			{ID: uuid.NewString(), VariableKey: "SHARED_TF", VariableValue: "tf-value", VariableCategory: "TERRAFORM", OrganizationID: orgID},
		} {
			if _, err := st.CreateGlobalVariable(ctx, global); err != nil {
				t.Fatalf("create global variable: %v", err)
			}
		}
		job := createJob(encode("flow:\n" +
			"  - type: customScripts\n    step: 100\n" +
			"    inputsEnv:\n      MY_ENV: $SHARED_ENV\n" +
			"    inputsTerraform:\n      my_var: $SHARED_TF\n" +
			"    commands:\n" +
			"      - runtime: BASH\n        priority: 100\n" +
			"        script: |\n" +
			"          echo \"MY_ENV=$MY_ENV\"\n" +
			"          echo \"TF_VAR=$TF_VAR_my_var\"\n" +
			"          echo \"UNUSED=${UNUSED_ENV:-missing}\"\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if len(steps) != 1 || deref(steps[0].Status) != "completed" {
			t.Fatalf("steps = %+v, want one completed script", steps)
		}
		output := deref(steps[0].Output)
		for _, want := range []string{"MY_ENV=env-value", "TF_VAR=tf-value", "UNUSED=missing"} {
			if !strings.Contains(output, want) {
				t.Errorf("output = %q, want %q", output, want)
			}
		}
	})

	t.Run("step hooks run around terraform", func(t *testing.T) {
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n" +
			"    commands:\n" +
			"      - runtime: BASH\n        priority: 100\n        beforeInit: true\n        script: echo BEFORE_INIT_MARK\n" +
			"      - runtime: BASH\n        priority: 200\n        before: true\n        script: echo BEFORE_MARK\n" +
			"      - runtime: BASH\n        priority: 300\n        after: true\n        script: echo AFTER_MARK\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if len(steps) != 1 || deref(steps[0].Status) != "completed" {
			t.Fatalf("steps = %+v, want one completed plan", steps)
		}
		output := deref(steps[0].Output)
		order := []string{"BEFORE_INIT_MARK", "Executing terraform init", "BEFORE_MARK", "Executing terraform plan", "AFTER_MARK"}
		previous := -1
		for _, marker := range order {
			at := strings.Index(output, marker)
			if at < 0 || at < previous {
				t.Fatalf("output = %q, want %q after the previous marker", output, marker)
			}
			previous = at
		}
	})

	t.Run("a before script fails the run without planning", func(t *testing.T) {
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n" +
			"    commands:\n" +
			"      - runtime: BASH\n        priority: 100\n        before: true\n        script: exit 4\n"))
		if err := e.processJob(ctx, job.ID); err == nil {
			t.Fatalf("processJob() = nil, want the script failure")
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "failed" {
			t.Fatalf("status = %q, want failed", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if len(steps) != 1 || deref(steps[0].Status) != "failed" {
			t.Fatalf("steps = %+v, want one failed plan", steps)
		}
		output := deref(steps[0].Output)
		if !strings.Contains(output, "Script exit code != 0") {
			t.Errorf("output = %q, want the script failure", output)
		}
		if strings.Contains(output, "Executing terraform plan") {
			t.Errorf("output = %q, the plan must not run after a failed before script", output)
		}
	})

	t.Run("requireSavedPlan applies the plan the previous step saved", func(t *testing.T) {
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n" +
			"  - type: terraformApply\n    step: 200\n    requireSavedPlan: true\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed", final.Status)
		}
	})

	t.Run("requireSavedPlan fails an apply without a plan artifact", func(t *testing.T) {
		job := createJob(encode("flow:\n" +
			"  - type: terraformApply\n    step: 200\n    requireSavedPlan: true\n"))
		if err := e.processJob(ctx, job.ID); err == nil || !strings.Contains(err.Error(), "requireSavedPlan") {
			t.Fatalf("processJob() = %v, want the requireSavedPlan refusal", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "failed" {
			t.Fatalf("status = %q, want failed", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if len(steps) != 1 || deref(steps[0].Status) != "failed" {
			t.Fatalf("steps = %+v, want one failed apply", steps)
		}
	})

	t.Run("ignoreError keeps a failed plan from failing the run", func(t *testing.T) {
		planFails := filepath.Join(t.TempDir(), "tofu")
		if err := os.WriteFile(planFails, []byte("#!/bin/sh\ncase \"$1\" in init) exit 0;; esac\nexit 1\n"), 0o755); err != nil {
			t.Fatalf("write failing terraform: %v", err)
		}
		ignoring := New(Deps{
			Store: st, Storage: backend, Layout: layout, Logger: testLogger(),
			PublicURL: "https://example.invalid", Binary: planFails, WorkDir: t.TempDir(),
		})
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n    ignoreError: true\n"))
		if err := ignoring.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if len(steps) != 1 || deref(steps[0].Status) != "completed" {
			t.Fatalf("steps = %+v, want one completed plan", steps)
		}
		if output := deref(steps[0].Output); !strings.Contains(output, "continuing because ignoreError is set") {
			t.Errorf("output = %q, want the ignoreError note", output)
		}
	})

	t.Run("ignoreError keeps a failed apply from failing the run", func(t *testing.T) {
		applyFails := filepath.Join(t.TempDir(), "tofu")
		if err := os.WriteFile(applyFails, []byte("#!/bin/sh\ncase \"$1\" in plan) : > tfplan;; apply) exit 1;; esac\nexit 0\n"), 0o755); err != nil {
			t.Fatalf("write failing terraform: %v", err)
		}
		ignoring := New(Deps{
			Store: st, Storage: backend, Layout: layout, Logger: testLogger(),
			PublicURL: "https://example.invalid", Binary: applyFails, WorkDir: t.TempDir(),
		})
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n" +
			"  - type: terraformApply\n    step: 200\n    ignoreError: true\n" +
			"    commands:\n" +
			"      - runtime: BASH\n        priority: 100\n        after: true\n        script: echo AFTER_IGNORED\n"))
		if err := ignoring.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if len(steps) != 2 {
			t.Fatalf("steps = %+v, want the plan and the apply", steps)
		}
		if deref(steps[1].Status) != "completed" {
			t.Fatalf("apply = %q, want completed", deref(steps[1].Status))
		}
		if output := deref(steps[1].Output); !strings.Contains(output, "AFTER_IGNORED") {
			t.Errorf("output = %q, want the after script to run anyway", output)
		}
	})

	t.Run("onFailure scripts run when terraform fails", func(t *testing.T) {
		failingBinary := filepath.Join(t.TempDir(), "tofu")
		if err := os.WriteFile(failingBinary, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
			t.Fatalf("write failing terraform: %v", err)
		}
		failing := New(Deps{
			Store: st, Storage: backend, Layout: layout, Logger: testLogger(),
			PublicURL: "https://example.invalid", Binary: failingBinary, WorkDir: t.TempDir(),
		})
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n" +
			"    onFailure:\n" +
			"      - runtime: BASH\n        priority: 100\n        script: echo ON_FAILURE\n"))
		if err := failing.processJob(ctx, job.ID); err == nil {
			t.Fatalf("processJob() = nil, want the terraform failure")
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if len(steps) != 1 || deref(steps[0].Status) != "failed" {
			t.Fatalf("steps = %+v, want one failed plan", steps)
		}
		if output := deref(steps[0].Output); !strings.Contains(output, "ON_FAILURE") {
			t.Errorf("output = %q, want the onFailure script's echo", output)
		}
	})

	t.Run("policy evaluation step", func(t *testing.T) {
		job := createJob(encode("flow:\n" +
			"  - type: terraformPlan\n    step: 100\n" +
			"  - type: policyEvaluation\n    step: 150\n" +
			"  - type: terraformApply\n    step: 200\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed (the policy ran with the plan)", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if len(steps) != 3 {
			t.Fatalf("steps = %+v, want three", steps)
		}
		for _, step := range steps {
			if deref(step.Status) != "completed" {
				t.Errorf("step %d = %q, want completed", step.StepNumber, deref(step.Status))
			}
		}
	})

	t.Run("schedule templates", func(t *testing.T) {
		templateName := "nightly-" + orgID[:8]
		template, err := st.CreateTemplate(ctx, store.CreateTemplateParams{
			ID: uuid.NewString(), Name: &templateName, OrganizationID: orgID, Tcl: encode("flow:\n  - type: terraformPlan\n    step: 100\n"),
		})
		if err != nil {
			t.Fatalf("create template: %v", err)
		}
		job := createJob(encode("flow:\n" +
			"  - type: scheduleTemplates\n    step: 100\n" +
			"    templates:\n      - name: " + templateName + "\n        schedule: '0 0 0 * * ?'\n" +
			"  - type: terraformPlan\n    step: 200\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed (the plan after the schedules ran)", final.Status)
		}
		schedules, err := st.ListSchedulesByWorkspace(ctx, wsID)
		if err != nil {
			t.Fatalf("list schedules: %v", err)
		}
		if len(schedules) != 1 || !schedules[0].Enabled ||
			schedules[0].TemplateReference == nil || *schedules[0].TemplateReference != template.ID {
			t.Fatalf("schedules = %+v, want one enabled schedule for %s", schedules, template.ID)
		}
	})

	t.Run("disable workspace", func(t *testing.T) {
		disabledWS := uuid.NewString()
		if _, err := st.CreateWorkspace(ctx, store.CreateWorkspaceParams{
			ID: disabledWS, Name: "flow-e2e-disabled", OrganizationID: orgID,
			ProjectID: &projectID, IacType: "opentofu",
		}); err != nil {
			t.Fatalf("create workspace: %v", err)
		}
		cron := "0 0 0 * * ?"
		if _, err := st.CreateSchedule(ctx, store.CreateScheduleParams{
			ID: uuid.NewString(), Cron: &cron, Enabled: true, WorkspaceID: disabledWS,
		}); err != nil {
			t.Fatalf("create schedule: %v", err)
		}
		waiting, err := st.CreateJob(ctx, store.CreateJobParams{
			OrganizationID: orgID, WorkspaceID: disabledWS, Status: "pending", Via: "SCHEDULE",
		})
		if err != nil {
			t.Fatalf("create waiting job: %v", err)
		}
		job, err := st.CreateJob(ctx, store.CreateJobParams{
			OrganizationID: orgID, WorkspaceID: disabledWS, Status: "pending",
			Via: "SCHEDULE", Tcl: encode("flow:\n  - type: disableWorkspace\n    step: 100\n"),
		})
		if err != nil {
			t.Fatalf("create job: %v", err)
		}
		if err := jobflow.CreateSteps(ctx, st, job.ID, jobflow.Seed(job.Tcl)); err != nil {
			t.Fatalf("seed steps: %v", err)
		}
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed", final.Status)
		}
		var deleted bool
		if err := pool.QueryRow(ctx, "SELECT deleted FROM workspace WHERE id = $1", disabledWS).Scan(&deleted); err != nil {
			t.Fatalf("load workspace: %v", err)
		}
		if !deleted {
			t.Errorf("workspace deleted = false, want true")
		}
		schedules, err := st.ListSchedulesByWorkspace(ctx, disabledWS)
		if err != nil {
			t.Fatalf("list schedules: %v", err)
		}
		if len(schedules) != 1 || schedules[0].Enabled {
			t.Errorf("schedules = %+v, want one disabled schedule", schedules)
		}
		cancelled, err := st.GetJob(ctx, waiting.ID)
		if err != nil {
			t.Fatalf("load waiting job: %v", err)
		}
		if cancelled.Status != "cancelled" {
			t.Errorf("waiting job = %q, want cancelled", cancelled.Status)
		}
	})

	t.Run("bash custom script", func(t *testing.T) {
		job := createJob(encode("flow:\n" +
			"  - type: customScripts\n    step: 100\n" +
			"    commands:\n" +
			"      - runtime: BASH\n        priority: 100\n" +
			"        script: |\n          echo hello from the script\n          printf 'written' > custom-output.txt\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if len(steps) != 1 || deref(steps[0].Status) != "completed" {
			t.Fatalf("steps = %+v, want one completed script", steps)
		}
		if !strings.Contains(deref(steps[0].Output), "hello from the script") {
			t.Errorf("output = %q, want the script's echo", deref(steps[0].Output))
		}
	})

	t.Run("a failing custom script fails the run", func(t *testing.T) {
		job := createJob(encode("flow:\n" +
			"  - type: customScripts\n    step: 100\n" +
			"    commands:\n" +
			"      - runtime: BASH\n        priority: 100\n" +
			"        script: |\n          echo refusing\n          exit 3\n"))
		if err := e.processJob(ctx, job.ID); err == nil {
			t.Fatalf("processJob() = nil, want the script failure")
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "failed" {
			t.Fatalf("status = %q, want failed", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		if len(steps) != 1 || deref(steps[0].Status) != "failed" {
			t.Fatalf("steps = %+v, want one failed script", steps)
		}
	})

	t.Run("groovy custom script", func(t *testing.T) {
		launcher := filepath.Join(t.TempDir(), "groovy")
		// The real launcher also binds the environment into script variables;
		// printing it here proves what the executor hands over.
		if err := os.WriteFile(launcher, []byte("#!/bin/sh\nenv | grep -E '^(terrakubeApi|terrakubeToken|workingDirectory|organizationId|workspaceId|jobId|stepId|source|branch|vcsType|accessToken|terraformVersion)=' | sort\ncat \"$1\"\n"), 0o755); err != nil {
			t.Fatalf("write fake groovy: %v", err)
		}
		e.deps.Groovy = launcher
		defer func() { e.deps.Groovy = "" }()
		job := createJob(encode("flow:\n" +
			"  - type: customScripts\n    step: 100\n" +
			"    commands:\n" +
			"      - runtime: GROOVY\n        priority: 100\n" +
			"        script: println 'hello from groovy'\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "completed" {
			t.Fatalf("status = %q, want completed", final.Status)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		output := deref(steps[0].Output)
		for _, want := range []string{
			"terrakubeApi=https://example.invalid",
			"organizationId=" + orgID,
			"workspaceId=" + wsID,
			"jobId=" + strconv.FormatInt(job.ID, 10),
			"source=" + source,
			"branch=remote-content",
			"vcsType=GITHUB",
			"accessToken=[REDACTED]",
			"getBinding().setVariable(\"terrakubeOutput\", System.out)",
			"println 'hello from groovy'",
		} {
			if !strings.Contains(output, want) {
				t.Errorf("output = %q, want %q", output, want)
			}
		}
	})

	t.Run("tools repository", func(t *testing.T) {
		repository := t.TempDir()
		gitOutput(t, repository, "init", "-q", "-b", "main")
		if err := os.WriteFile(filepath.Join(repository, "Infracost.groovy"), []byte("class Infracost {}\n"), 0o644); err != nil {
			t.Fatalf("write tool class: %v", err)
		}
		if err := os.WriteFile(filepath.Join(repository, "cost.sh"), []byte("#!/bin/sh\necho cost\n"), 0o644); err != nil {
			t.Fatalf("write tool script: %v", err)
		}
		gitOutput(t, repository, "add", ".")
		gitOutput(t, repository, "-c", "user.email=test@example.com", "-c", "user.name=test", "commit", "-q", "-m", "tools")

		launcher := filepath.Join(t.TempDir(), "groovy")
		if err := os.WriteFile(launcher, []byte("#!/bin/sh\nprintf 'args=%s\\n' \"$*\"\ntest -f \"$terrakubeToolsRepository/Infracost.groovy\" && echo tools-cloned\ncase \"$*\" in *\"$terrakubeToolsRepository\"*) echo classpath-from-tools;; esac\nenv | grep -E '^(terrakubeToolsRepository|bashToolsDirectory|PATH)=' | sort\n"), 0o755); err != nil {
			t.Fatalf("write fake groovy: %v", err)
		}
		e.deps.Groovy = launcher
		e.deps.ToolsRepository = repository
		e.deps.ToolsBranch = "main"
		defer func() { e.deps.Groovy, e.deps.ToolsRepository, e.deps.ToolsBranch = "", "", "" }()

		job := createJob(encode("flow:\n" +
			"  - type: customScripts\n    step: 100\n" +
			"    commands:\n" +
			"      - runtime: GROOVY\n        priority: 100\n" +
			"        script: new Infracost()\n"))
		if err := e.processJob(ctx, job.ID); err != nil {
			t.Fatalf("processJob() = %v", err)
		}
		steps, err := st.ListStepsByJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("list steps: %v", err)
		}
		output := deref(steps[0].Output)
		for _, want := range []string{
			"tools-cloned",
			"classpath-from-tools",
			"terrakubeToolsRepository=",
			"bashToolsDirectory=",
			"PATH=",
		} {
			if !strings.Contains(output, want) {
				t.Errorf("output = %q, want %q", output, want)
			}
		}
	})

	t.Run("unreadable template", func(t *testing.T) {
		job := createJob(stringPointer("not base64"))
		// A failed run reports its cause to the consumer, which logs it; the
		// job row is the record that matters.
		if err := e.processJob(ctx, job.ID); err == nil || !strings.Contains(err.Error(), "not base64 TCL") {
			t.Fatalf("processJob() = %v, want the template error", err)
		}
		final, err := st.GetJob(ctx, job.ID)
		if err != nil {
			t.Fatalf("load job: %v", err)
		}
		if final.Status != "failed" {
			t.Fatalf("status = %q, want failed", final.Status)
		}
	})
}
