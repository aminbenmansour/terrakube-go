package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func jobVarsBody(variables string) string {
	return `{"data":{"type":"job","attributes":{"templateReference":"` + runTemplate +
		`","overrideBranch":"main","variables":` + variables +
		`},"relationships":{"workspace":{"data":{"type":"workspace","id":"` + runWorkspace + `"}}}}}`
}

func TestCreateRunStoresJobVariablesAndHidesTheirValues(t *testing.T) {
	q := createRunStub(store.Team{Role: strPtr("write")}, store.Workspace{}, runTcl("flow:\n  - type: terraformPlan\n    step: 100\n"))
	body := jobVarsBody(`{"private":"first-line\nsecond-line","empty":""}`)
	rec := authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "first-line") || strings.Contains(rec.Body.String(), `"variables"`) {
		t.Errorf("response leaks variables: %s", rec.Body.String())
	}
	if q.jobVariables == nil {
		t.Fatal("SetJobVariables was not called")
	}
	if got := *q.jobVariables.EncryptedVariables; got != `{"empty":"","private":"first-line\nsecond-line"}` {
		t.Errorf("stored variables = %q", got)
	}
	if got := *q.jobVariables.VariableNames; got != `["empty","private"]` {
		t.Errorf("stored names = %q, want sorted names", got)
	}
	if q.jobVariables.VariablesAsArguments {
		t.Error("variablesAsArguments = true, want false for job API variables")
	}
	if len(q.jobs) != 1 || q.jobs[0].VariablesAsArguments || q.jobs[0].VariableNames == nil {
		t.Errorf("stored job = %+v, want variable metadata without arguments", q.jobs)
	}
	var response struct {
		Data struct {
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if _, ok := response.Data.Attributes["variables"]; ok {
		t.Errorf("response attributes include variables: %v", response.Data.Attributes)
	}
	names, _ := response.Data.Attributes["variableNames"].([]any)
	if len(names) != 2 || names[0] != "empty" || names[1] != "private" {
		t.Errorf("variableNames = %v, want [empty private]", response.Data.Attributes["variableNames"])
	}
}

func TestCreateRunRejectsInvalidJobVariables(t *testing.T) {
	tooMany := make(map[string]string, 101)
	for i := 0; i < 101; i++ {
		tooMany[string(rune('a'+i%26))+string(rune('a'+i/26))] = "v"
	}
	tooManyJSON, _ := json.Marshal(tooMany)
	hugeValue := strings.Repeat("x", 64<<10)
	tests := []struct {
		name      string
		variables string
		want      string
	}{
		{"bad name", `{"bad name":"private-marker"}`, "valid Terraform names"},
		{"non-string value", `{"count":7}`, "string values"},
		{"NUL value", `{"key":"private\u0000marker"}`, "valid Terraform names"},
		{"TF_VAR prefix", `{"TF_VAR_region":"private-marker"}`, "must not start with TF_VAR_"},
		{"too many", string(tooManyJSON), "At most 100 job variables"},
		{"too large", `{"key":"` + hugeValue + `"}`, "exceed 64 KiB"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			q := createRunStub(store.Team{Role: strPtr("write")}, store.Workspace{}, runTcl("flow:\n  - type: terraformPlan\n    step: 100\n"))
			rec := authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
				"/organization/"+authzOrg+"/job", jobVarsBody(test.variables))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), test.want) {
				t.Errorf("body = %s, want detail %q", rec.Body.String(), test.want)
			}
			if strings.Contains(rec.Body.String(), "private-marker") || strings.Contains(rec.Body.String(), "xxxx") {
				t.Errorf("body leaks a variable value: %s", rec.Body.String())
			}
			if len(q.jobs) != 0 || q.jobVariables != nil {
				t.Errorf("invalid variables created a job: jobs=%d vars=%v", len(q.jobs), q.jobVariables)
			}
		})
	}
}

func TestCreateRunJobVariablesRequireManageWorkspace(t *testing.T) {
	q := createRunStub(store.Team{Role: strPtr("plan")}, store.Workspace{}, runTcl("flow:\n  - type: terraformPlan\n    step: 100\n"))
	rec := authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", jobVarsBody(`{"key":"private-marker"}`))
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "manage the workspace") {
		t.Fatalf("status = %d, want 403 about managing the workspace: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "private-marker") || len(q.jobs) != 0 {
		t.Errorf("refused create leaked or created: %s jobs=%d", rec.Body.String(), len(q.jobs))
	}

	q = createRunStub(store.Team{Role: strPtr("plan")}, store.Workspace{}, runTcl("flow:\n  - type: terraformPlan\n    step: 100\n"))
	plain := `{"data":{"type":"job","attributes":{"templateReference":"` + runTemplate +
		`","overrideBranch":"main"},"relationships":{"workspace":{"data":{"type":"workspace","id":"` + runWorkspace + `"}}}}}`
	rec = authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", plain)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status without variables = %d, want 201: %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateJobRejectsJobVariableAttributes(t *testing.T) {
	q := createRunStub(store.Team{Role: strPtr("write")}, store.Workspace{}, runTcl("flow:\n  - type: terraformPlan\n    step: 100\n"))
	q.jobs = []store.Job{{ID: 1, OrganizationID: authzOrg, WorkspaceID: runWorkspace, Status: "waitingApproval"}}
	for _, attr := range []string{"variables", "encryptedVariables", "variableNames", "variablesAsArguments"} {
		body := `{"data":{"type":"job","id":"1","attributes":{"` + attr + `":` + map[string]string{
			"variables":            `{"key":"replacement"}`,
			"encryptedVariables":   `"replacement"`,
			"variableNames":        `["key"]`,
			"variablesAsArguments": `true`,
		}[attr] + `}}}`
		rec := authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPatch,
			"/organization/"+authzOrg+"/job/1", body)
		if rec.Code != http.StatusForbidden {
			t.Errorf("PATCH %s status = %d, want 403: %s", attr, rec.Code, rec.Body.String())
		}
		if q.jobVariables != nil {
			t.Errorf("PATCH %s stored variables", attr)
		}
	}
}
