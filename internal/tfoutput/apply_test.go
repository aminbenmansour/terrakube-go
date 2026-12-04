package tfoutput

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

func applyTestPlan() []planChange {
	return []planChange{
		{Address: "aws_instance.web", ResourceType: "aws_instance", ResourceName: "web", Actions: []string{"create"}, Action: "create"},
		{Address: "aws_instance.db", ResourceType: "aws_instance", ResourceName: "db", Actions: []string{"update"}, Action: "update"},
		{Address: "aws_instance.old", ResourceType: "aws_instance", ResourceName: "old", Actions: []string{"delete"}, Action: "delete"},
		{Address: "endpoint", ResourceType: "output", ResourceName: "endpoint", Action: "create", IsOutputChange: true},
	}
}

func TestApplyChangesFromLogMarksCompletedResources(t *testing.T) {
	log := "aws_instance.web: Creating...\n" +
		"aws_instance.web: Creation complete after 2s [id=i-1]\n" +
		"aws_instance.db: Modifying... [id=db-1]\n" +
		"aws_instance.db: Modifications complete after 1s [id=db-1]\n" +
		"aws_instance.old: Destroying... [id=old-1]\n" +
		"aws_instance.old: Destruction complete after 0s\n" +
		"random.thing: Creating...\n"
	changes := applyChangesFromLog(applyTestPlan(), log, "completed")

	if len(changes) != 3 {
		t.Fatalf("changes = %d, want the 3 resource changes", len(changes))
	}
	for _, change := range changes {
		if change.Status != applyStatusApplied {
			t.Errorf("%s status = %q, want applied", change.Address, change.Status)
		}
	}
	if changes[0].ElapsedSeconds == nil || *changes[0].ElapsedSeconds != 2 {
		t.Errorf("web elapsed = %v, want 2", changes[0].ElapsedSeconds)
	}
	if changes[0].Action != "create" || len(changes[0].Actions) != 1 {
		t.Errorf("plan fields lost: %+v", changes[0].planChange)
	}
}

func TestApplyChangesFromLogReconcilesAFailedStep(t *testing.T) {
	log := "aws_instance.web: Creating...\n" +
		"aws_instance.web: Creation complete after 2s [id=i-1]\n" +
		"aws_instance.db: Modifying... [id=db-1]\n"
	changes := applyChangesFromLog(applyTestPlan(), log, "failed")

	want := map[string]string{
		"aws_instance.web": applyStatusApplied,
		"aws_instance.db":  applyStatusErrored,
		"aws_instance.old": applyStatusNotStarted,
	}
	for _, change := range changes {
		if change.Status != want[change.Address] {
			t.Errorf("%s status = %q, want %q", change.Address, change.Status, want[change.Address])
		}
	}
}

func TestApplyChangesFromLogInterruptsACancelledStep(t *testing.T) {
	changes := applyChangesFromLog(applyTestPlan(), "aws_instance.web: Creating...\n", "cancelled")

	want := map[string]string{
		"aws_instance.web": applyStatusInterrupted,
		"aws_instance.db":  applyStatusNotStarted,
		"aws_instance.old": applyStatusNotStarted,
	}
	for _, change := range changes {
		if change.Status != want[change.Address] {
			t.Errorf("%s status = %q, want %q", change.Address, change.Status, want[change.Address])
		}
	}
}

func TestApplyChangesFromLogKeepsProgressElapsed(t *testing.T) {
	log := "aws_instance.web: Still creating... [10s elapsed]\n"
	changes := applyChangesFromLog(applyTestPlan(), log, "failed")

	if changes[0].Status != applyStatusErrored {
		t.Errorf("status = %q, want errored", changes[0].Status)
	}
	if changes[0].ElapsedSeconds == nil || *changes[0].ElapsedSeconds != 10 {
		t.Errorf("elapsed = %v, want 10", changes[0].ElapsedSeconds)
	}
}

func TestApplyChangeJSONFlattensThePlanFields(t *testing.T) {
	change := applyChange{
		planChange: planChange{Address: "aws_instance.web", Action: "create", Actions: []string{"create"}},
		Status:     applyStatusApplied,
	}
	document, err := json.Marshal(change)
	if err != nil {
		t.Fatalf("marshal apply change: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(document, &decoded); err != nil {
		t.Fatalf("decode apply change: %v", err)
	}
	if decoded["address"] != "aws_instance.web" || decoded["status"] != applyStatusApplied {
		t.Errorf("apply change = %s", document)
	}
}

func TestContextServesDerivedApplyOutput(t *testing.T) {
	backend := &logBackend{objects: map[string][]byte{}}
	layout := tfstate.NewLayout("local")
	job := store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"}
	planStep := store.Step{ID: "step-plan", JobID: 7, StepNumber: planStepNumber, Status: stringPtr("completed")}
	applyStep := store.Step{ID: "step-apply", JobID: 7, StepNumber: applyStepNumber, Status: stringPtr("completed")}
	backend.objects[layout.PlanJSON("org-1", "ws-1", "7", "step-plan")] = []byte(samplePlanJSON)
	backend.objects[layout.Output("org-1", 7, "step-apply")] = []byte(
		"aws_instance.web: Creating...\n" +
			"aws_instance.web: Creation complete after 2s [id=i-1]\n" +
			"aws_db.db: Modifying... [id=db-1]\n" +
			"aws_db.db: Modifications complete after 1s [id=db-1]\n" +
			"module.m.terraform_data.x: Creating...\n" +
			"module.m.terraform_data.x: Creation complete after 0s\n")

	q := &stubQuerier{job: job, steps: []store.Step{planStep, applyStep}}
	handler := NewContext(Deps{Store: q, Storage: backend, Layout: layout, AuthToken: "dev-token"})

	rec := getContext(t, handler, "/7", "dev-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var body jobContextResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	changes := body.ApplyStructuredOutput["step-apply"]
	if len(changes) != 3 {
		t.Fatalf("apply changes = %+v, want the 3 resource changes", changes)
	}
	for _, change := range changes {
		if change.Status != applyStatusApplied {
			t.Errorf("%s status = %q, want applied", change.Address, change.Status)
		}
	}
	for _, change := range changes {
		if change.IsOutputChange {
			t.Errorf("apply view includes output change %q", change.Address)
		}
	}
}

func TestContextSkipsApplyOutputWhileRunning(t *testing.T) {
	backend := &logBackend{objects: map[string][]byte{}}
	layout := tfstate.NewLayout("local")
	job := store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"}
	planStep := store.Step{ID: "step-plan", JobID: 7, StepNumber: planStepNumber, Status: stringPtr("completed")}
	applyStep := store.Step{ID: "step-apply", JobID: 7, StepNumber: applyStepNumber, Status: stringPtr("running")}
	backend.objects[layout.PlanJSON("org-1", "ws-1", "7", "step-plan")] = []byte(samplePlanJSON)

	q := &stubQuerier{job: job, steps: []store.Step{planStep, applyStep}}
	handler := NewContext(Deps{Store: q, Storage: backend, Layout: layout, AuthToken: "dev-token"})

	rec := getContext(t, handler, "/7", "dev-token")
	var body jobContextResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.ApplyStructuredOutput != nil {
		t.Errorf("apply output = %+v, want none while the step runs", body.ApplyStructuredOutput)
	}
}
