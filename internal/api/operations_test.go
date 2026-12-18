package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const atomicMedia = `application/vnd.api+json;ext="https://jsonapi.org/ext/atomic"`

func serveAtomic(t *testing.T, s *workspaceStub, body string, atomic bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/operations", strings.NewReader(body))
	if atomic {
		req.Header.Set("Content-Type", atomicMedia)
		req.Header.Set("Accept", atomicMedia)
	} else {
		req.Header.Set("Content-Type", "application/vnd.api+json")
	}
	rec := httptest.NewRecorder()
	newTestAPI(t, s).ServeHTTP(rec, req)
	return rec
}

func decodeAtomicResults(t *testing.T, rec *httptest.ResponseRecorder) []struct {
	Data map[string]any `json:"data"`
} {
	t.Helper()
	var doc struct {
		Results []struct {
			Data map[string]any `json:"data"`
		} `json:"atomic:results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode: %v; body = %s", err, rec.Body.String())
	}
	return doc.Results
}

type atomicFailureContainer struct {
	Errors []struct {
		Detail string `json:"detail"`
		Status string `json:"status"`
	} `json:"errors"`
}

func decodeAtomicFailures(t *testing.T, rec *httptest.ResponseRecorder) []atomicFailureContainer {
	t.Helper()
	var containers []atomicFailureContainer
	if err := json.Unmarshal(rec.Body.Bytes(), &containers); err != nil {
		t.Fatalf("decode failure array: %v; body = %s", err, rec.Body.String())
	}
	return containers
}

// The create screen sends op:add with a client-side lid and the same
// attributes and relationships POST /workspace accepts.
func TestAtomicOperationCreatesAWorkspace(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveAtomic(t, s, `{"atomic:operations":[{"op":"add","href":"/organization/`+relOrgID+`/workspace",
		"data":{"type":"workspace","lid":"11111111-1111-4111-8111-111111111111",
		"attributes":{"name":"from-ui","source":"https://github.com/x/y.git","branch":"main","terraformVersion":"1.9.0"},
		"relationships":{"project":{"data":{"type":"project","id":"`+relProjectA+`"}}}}}]}`, true)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	results := decodeAtomicResults(t, rec)
	if len(results) != 1 || results[0].Data == nil {
		t.Fatalf("results = %v, want one created resource", results)
	}
	if id, _ := results[0].Data["id"].(string); id == "" {
		t.Errorf("data.id = %v, want the stored id", results[0].Data["id"])
	}
	if s.created == nil || s.created.Name != "from-ui" || s.created.ProjectID == nil || *s.created.ProjectID != relProjectA {
		t.Errorf("created = %+v, want the workspace from the operation", s.created)
	}
}

func TestAtomicOperationUpdatesAWorkspace(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveAtomic(t, s, `{"atomic:operations":[{"op":"update","href":"/organization/`+relOrgID+`/workspace/`+relWorkspace+`",
		"data":{"type":"workspace","id":"`+relWorkspace+`","attributes":{"description":"after","sharedIds":"`+relWorkspace+`"}}}]}`, true)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	results := decodeAtomicResults(t, rec)
	if len(results) != 1 || results[0].Data != nil {
		t.Fatalf("results = %v, want one null result", results)
	}
	if s.updated == nil || s.updated.Description == nil || *s.updated.Description != "after" {
		t.Fatalf("updated = %+v, want the new description", s.updated)
	}
	if s.updated.SharedIds == nil || *s.updated.SharedIds != relWorkspace {
		t.Errorf("sharedIds = %v, want %s", s.updated.SharedIds, relWorkspace)
	}
}

func TestAtomicOperationRemovesAWorkspace(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveAtomic(t, s,
		`{"atomic:operations":[{"op":"remove","href":"/organization/`+relOrgID+`/workspace/`+relWorkspace+`"}]}`, true)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	results := decodeAtomicResults(t, rec)
	if len(results) != 1 || results[0].Data != nil {
		t.Fatalf("results = %v, want one null result", results)
	}
	if len(s.softDeleted) != 1 || s.softDeleted[0] != relWorkspace {
		t.Errorf("softDeleted = %v, want [%s]", s.softDeleted, relWorkspace)
	}
	if len(s.disabledSchedules) != 1 || s.disabledSchedules[0] != relWorkspace {
		t.Errorf("disabledSchedules = %v, want [%s]", s.disabledSchedules, relWorkspace)
	}
}

// Upstream asks for the atomic media type on both headers.
func TestAtomicOperationRequiresTheAtomicMediaType(t *testing.T) {
	rec := serveAtomic(t, newWorkspaceStub(), `{"atomic:operations":[]}`, false)

	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want 415; body = %s", rec.Code, rec.Body.String())
	}
}

// Elide parses op as an enum before running the batch, so an unknown code is a
// single JSON:API error rather than a per-operation result array.
func TestAtomicOperationRejectsAnUnknownOp(t *testing.T) {
	rec := serveAtomic(t, newWorkspaceStub(),
		`{"atomic:operations":[{"op":"replace","href":"/organization/`+relOrgID+`/workspace/`+relWorkspace+`"}]}`, true)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"atomic:results"`) || strings.HasPrefix(strings.TrimSpace(rec.Body.String()), "[") {
		t.Fatalf("body = %s, want a single JSON:API error document", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `Invalid Atomic Operations extension operation code:replace`) {
		t.Errorf("body = %s, want upstream's invalid op detail", rec.Body.String())
	}
}

// Elide's atomic extension answers a failed batch with HTTP 400 and one
// container per operation: earlier operations say a subsequent one failed, the
// failed one carries detail and status, later ones never ran.
func TestAtomicOperationFailureMatchesUpstreamEnvelope(t *testing.T) {
	unknown := "00000000-0000-0000-0000-000000000000"
	rec := serveAtomic(t, newWorkspaceStub(), `{"atomic:operations":[
		{"op":"update","href":"/organization/`+relOrgID+`/workspace/`+relWorkspace+`",
		 "data":{"type":"workspace","id":"`+relWorkspace+`","attributes":{"description":"first"}}},
		{"op":"update","href":"/organization/`+relOrgID+`/workspace/`+unknown+`",
		 "data":{"type":"workspace","id":"`+unknown+`","attributes":{"description":"second"}}},
		{"op":"update","href":"/organization/`+relOrgID+`/workspace/`+relWorkspace+`",
		 "data":{"type":"workspace","id":"`+relWorkspace+`","attributes":{"description":"third"}}}
	]}`, true)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	containers := decodeAtomicFailures(t, rec)
	if len(containers) != 3 {
		t.Fatalf("containers = %d, want 3; body = %s", len(containers), rec.Body.String())
	}
	if len(containers[0].Errors) != 1 || containers[0].Errors[0].Detail != "Subsequent operation failed." || containers[0].Errors[0].Status != "" {
		t.Errorf("first = %+v, want upstream's subsequent-failure notice", containers[0])
	}
	wantDetail := "Unknown identifier [" + unknown + "] for workspace"
	if len(containers[1].Errors) != 1 || containers[1].Errors[0].Detail != wantDetail || containers[1].Errors[0].Status != "404" {
		t.Errorf("second = %+v, want detail %q with status 404", containers[1], wantDetail)
	}
	wantNotRun := "Operation not executed. Terminated by earlier failure."
	if len(containers[2].Errors) != 1 || containers[2].Errors[0].Detail != wantNotRun || containers[2].Errors[0].Status != "" {
		t.Errorf("third = %+v, want upstream's not-executed notice", containers[2])
	}
}

// The duplicate-name check is a precommit lifecycle hook upstream, so its
// exception comes from outside the atomic processor: a single JSON:API error
// document with the hook's status rather than the per-operation array.
func TestAtomicOperationWorkspaceNameConflictIsASingleError(t *testing.T) {
	s := newWorkspaceStub()
	s.nameTaken = true
	rec := serveAtomic(t, s, `{"atomic:operations":[{"op":"add","href":"/organization/`+relOrgID+`/workspace",
		"data":{"type":"workspace","lid":"11111111-1111-4111-8111-111111111111",
		"attributes":{"name":"from-ui","source":"https://github.com/x/y.git","branch":"main","terraformVersion":"1.9.0"}}}]}`, true)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body = %s", rec.Code, rec.Body.String())
	}
	if strings.HasPrefix(strings.TrimSpace(rec.Body.String()), "[") ||
		strings.Contains(rec.Body.String(), "Subsequent operation failed.") {
		t.Fatalf("body = %s, want a single JSON:API error document", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "A workspace named from-ui already exists in this organization.") {
		t.Errorf("body = %s, want the duplicate-name detail", rec.Body.String())
	}
	if s.created != nil {
		t.Error("workspace was created despite the duplicate name")
	}
}

func TestAtomicOperationOnAnotherOrganizationsWorkspaceIsNotFound(t *testing.T) {
	rec := serveAtomic(t, newWorkspaceStub(),
		`{"atomic:operations":[{"op":"update","href":"/organization/`+foreignOrg+`/workspace/`+relWorkspace+`",
		"data":{"type":"workspace","id":"`+relWorkspace+`","attributes":{"description":"x"}}}]}`, true)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	containers := decodeAtomicFailures(t, rec)
	if len(containers) != 1 || len(containers[0].Errors) != 1 ||
		containers[0].Errors[0].Status != "404" ||
		containers[0].Errors[0].Detail != "Unknown identifier ["+relWorkspace+"] for workspace" {
		t.Fatalf("body = %s, want a 404 unknown-workspace container", rec.Body.String())
	}
}

func TestAtomicOperationWithNoOperationsReturnsNoResults(t *testing.T) {
	rec := serveAtomic(t, newWorkspaceStub(), `{"atomic:operations":[]}`, true)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"atomic:results":[]`) {
		t.Errorf("body = %s, want an empty atomic:results array", rec.Body.String())
	}
}
