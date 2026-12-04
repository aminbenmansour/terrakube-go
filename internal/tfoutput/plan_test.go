package tfoutput

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

const samplePlanJSON = `{
  "resource_changes": [
    {
      "address": "aws_instance.web",
      "type": "aws_instance",
      "name": "web",
      "change": {
        "actions": ["create"],
        "before": null,
        "after": {"name": "web", "password": "secret"},
        "after_sensitive": {"password": true}
      }
    },
    {
      "address": "aws_instance.same",
      "type": "aws_instance",
      "name": "same",
      "change": {"actions": ["no-op"], "before": {}, "after": {}}
    },
    {
      "address": "aws_db.db",
      "type": "aws_db",
      "name": "db",
      "change": {
        "actions": ["update"],
        "before": {"password": "old"},
        "after": {"password": "new"},
        "before_sensitive": {"password": true},
        "after_sensitive": {"password": true}
      }
    },
    {
      "address": "module.m.terraform_data.x",
      "type": "terraform_data",
      "name": "x",
      "module_address": "module.m",
      "change": {
        "actions": ["create"],
        "before": null,
        "after": {"input": "hunter2", "output": null},
        "after_sensitive": {"input": true}
      }
    }
  ],
  "output_changes": {
    "endpoint": {
      "actions": ["create"],
      "before": null,
      "after": "https://example",
      "after_sensitive": false
    },
    "same": {"actions": ["no-op"], "before": "x", "after": "x"}
  },
  "diagnostics": [
    {
      "severity": "warning",
      "summary": "Deprecated attribute",
      "detail": "Use new_attribute instead.",
      "range": {"filename": "main.tf", "start": {"line": 12}}
    },
    {
      "severity": "error",
      "summary": "Provider authentication failed",
      "address": "aws_instance.web"
    },
    {
      "severity": "info",
      "summary": "not rendered"
    }
  ]
}`

func TestBuildPlanChangesMatchesUIshape(t *testing.T) {
	changes, diagnostics, err := buildPlan([]byte(samplePlanJSON))
	if err != nil {
		t.Fatalf("buildPlan() error = %v", err)
	}
	if len(changes) != 4 {
		t.Fatalf("changes = %d, want 4: %+v", len(changes), changes)
	}

	create := changes[0]
	if create.Address != "aws_instance.web" || create.Action != "create" {
		t.Errorf("create entry = %+v", create)
	}
	if create.After == nil {
		t.Error("create entry lost its after value")
	}
	after, _ := create.After.(map[string]any)
	if after["password"] != nil {
		t.Errorf("sensitive value leaked: %v", after["password"])
	}
	if after["name"] != "web" {
		t.Errorf("non-sensitive value = %v, want web", after["name"])
	}
	if changed, ok := create.ChangedSensitive.(map[string]any); !ok || changed["password"] != true {
		t.Errorf("changedSensitive = %#v, want password changed", create.ChangedSensitive)
	}

	update := changes[1]
	if update.Action != "update" {
		t.Errorf("update action = %q", update.Action)
	}
	if before, _ := update.Before.(map[string]any); before["password"] != nil {
		t.Errorf("before sensitive value leaked: %v", before["password"])
	}
	if changed, ok := update.ChangedSensitive.(map[string]any); !ok || changed["password"] != true {
		t.Errorf("update changedSensitive = %#v, want password changed", update.ChangedSensitive)
	}

	dynamic := changes[2]
	sensitive, _ := dynamic.AfterSensitive.(map[string]any)
	if sensitive["output"] != true {
		t.Errorf("terraform_data output sensitivity = %v, want true", sensitive["output"])
	}
	if after, _ := dynamic.After.(map[string]any); after["output"] != nil {
		t.Errorf("terraform_data output leaked: %v", after["output"])
	}

	output := changes[3]
	if !output.IsOutputChange || output.Address != "endpoint" || output.ResourceType != "output" {
		t.Errorf("output change entry = %+v", output)
	}

	if len(diagnostics) != 2 {
		t.Fatalf("diagnostics = %+v, want the warning and the error", diagnostics)
	}
	if diagnostics[0].Severity != "warning" || diagnostics[0].Summary != "Deprecated attribute" ||
		diagnostics[0].Detail != "Use new_attribute instead." || diagnostics[0].Location != "main.tf:12" {
		t.Errorf("warning diagnostic = %+v", diagnostics[0])
	}
	if diagnostics[1].Severity != "error" || diagnostics[1].Location != "" {
		t.Errorf("error diagnostic = %+v, want no location", diagnostics[1])
	}
}

func TestBuildPlanChangesEmptyPlanIsNotNil(t *testing.T) {
	changes, diagnostics, err := buildPlan([]byte(`{"resource_changes":[]}`))
	if err != nil {
		t.Fatalf("buildPlan() error = %v", err)
	}
	if changes == nil {
		t.Fatal("empty plan returned nil, want an empty slice")
	}
	if len(changes) != 0 {
		t.Fatalf("changes = %+v, want none", changes)
	}
	if diagnostics == nil || len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v, want an empty slice", diagnostics)
	}
}

func TestContextServesArchivedStructuredPlan(t *testing.T) {
	backend := &logBackend{objects: map[string][]byte{}}
	layout := tfstate.NewLayout("local")
	job := store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"}
	planStep := store.Step{ID: "step-plan", JobID: 7, StepNumber: 1}
	applyStep := store.Step{ID: "step-apply", JobID: 7, StepNumber: 2}

	key := layout.PlanJSON("org-1", "ws-1", "7", "step-plan")
	backend.objects[key] = []byte(samplePlanJSON)

	q := &stubQuerier{
		job:   job,
		steps: []store.Step{planStep, applyStep},
	}
	handler := NewContext(Deps{
		Store:     q,
		Storage:   backend,
		Layout:    layout,
		AuthToken: "dev-token",
	})

	rec := getContext(t, handler, "/7", "dev-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var body jobContextResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.StructuredOutputStatus == nil || body.StructuredOutputStatus.State != "PERSISTED" {
		t.Errorf("structuredOutputStatus = %+v, want PERSISTED", body.StructuredOutputStatus)
	}
	if len(body.PlanStructuredOutput["step-plan"]) != 4 {
		t.Errorf("plan changes = %+v", body.PlanStructuredOutput["step-plan"])
	}
	if diagnostics := body.JobDiagnostics["step-plan"]; len(diagnostics) != 2 || diagnostics[0].Location != "main.tf:12" {
		t.Errorf("job diagnostics = %+v, want the archived plan's diagnostics", diagnostics)
	}
	if _, ok := body.JobDiagnostics["step-apply"]; ok {
		t.Error("apply step without a plan JSON should have no diagnostics")
	}
	if _, ok := body.PlanStructuredOutput["step-apply"]; ok {
		t.Error("apply step without a plan JSON should be skipped")
	}
	if body.TerrakubeUI["step-plan"] != structuredPlanMarker {
		t.Errorf("terrakubeUI marker = %q", body.TerrakubeUI["step-plan"])
	}
	if body.NoChangePlan != nil {
		t.Errorf("noChangePlan = %+v, want none", body.NoChangePlan)
	}
	if strings.Contains(rec.Body.String(), "secret") || strings.Contains(rec.Body.String(), "hunter2") {
		t.Errorf("context leaked a sensitive value: %s", rec.Body.String())
	}
}

func TestContextServesArchivedTerraformOutputs(t *testing.T) {
	backend := &logBackend{objects: map[string][]byte{}}
	layout := tfstate.NewLayout("local")
	state := `{"version":4,"outputs":{
		"endpoint":{"value":"https://example","type":"string","sensitive":false},
		"token":{"value":"secret-token","type":"string","sensitive":true},
		"count":{"value":3,"type":"number","sensitive":false}
	}}`
	backend.objects[layout.JSONState("org-1", "ws-1", "history-1")] = []byte(state)

	q := &stubQuerier{
		job:     store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"},
		steps:   []store.Step{{ID: "step-apply", JobID: 7, StepNumber: applyStepNumber}},
		history: store.History{ID: "history-1", WorkspaceID: "ws-1"},
	}
	handler := NewContext(Deps{Store: q, Storage: backend, Layout: layout, AuthToken: "dev-token"})

	rec := getContext(t, handler, "/7", "dev-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var body jobContextResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	outputs := body.TerraformOutputs["step-apply"]
	if len(outputs) != 3 {
		t.Fatalf("outputs = %+v, want 3", outputs)
	}
	if outputs[0].Name != "count" || outputs[1].Name != "endpoint" || outputs[2].Name != "token" {
		t.Errorf("outputs are not sorted by name: %+v", outputs)
	}
	if outputs[1].Value != "https://example" {
		t.Errorf("endpoint value = %v", outputs[1].Value)
	}
	if !outputs[2].Sensitive || outputs[2].Value != nil {
		t.Errorf("sensitive output = %+v, want a null value", outputs[2])
	}
	if strings.Contains(rec.Body.String(), "secret-token") {
		t.Errorf("context leaked a sensitive output: %s", rec.Body.String())
	}
}

func TestContextMarksNoChangePlan(t *testing.T) {
	backend := &logBackend{objects: map[string][]byte{}}
	layout := tfstate.NewLayout("local")
	key := layout.PlanJSON("org-1", "ws-1", "7", "step-plan")
	backend.objects[key] = []byte(`{"resource_changes":[]}`)

	q := &stubQuerier{
		job:   store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"},
		steps: []store.Step{{ID: "step-plan", JobID: 7, StepNumber: 1}},
	}
	handler := NewContext(Deps{Store: q, Storage: backend, Layout: layout, AuthToken: "dev-token"})

	rec := getContext(t, handler, "/7", "dev-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var body jobContextResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.NoChangePlan == nil || body.NoChangePlan.PlanStepID != "step-plan" {
		t.Errorf("noChangePlan = %+v", body.NoChangePlan)
	}
	if changes, ok := body.PlanStructuredOutput["step-plan"]; !ok || len(changes) != 0 {
		t.Errorf("plan changes = %+v, want an empty list", changes)
	}
}
