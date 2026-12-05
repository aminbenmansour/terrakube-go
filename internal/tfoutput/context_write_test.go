package tfoutput

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

func writeFixture(status string) (http.Handler, *logBackend, tfstate.Layout) {
	backend := &logBackend{objects: map[string][]byte{}}
	layout := tfstate.NewLayout("local")
	job := store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1", Status: status}
	q := &stubQuerier{job: job}
	return NewContext(Deps{Store: q, Storage: backend, Layout: layout, AuthToken: "dev-token"}), backend, layout
}

func postContext(t *testing.T, handler http.Handler, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	handler.ServeHTTP(rec, request)
	return rec
}

func TestSaveContextStoresAndReadsSanitizedDocument(t *testing.T) {
	handler, backend, layout := writeFixture("running")
	body := `{"planStructuredOutput":{"step-1":[{"address":"aws_db.db",` +
		`"before":{"password":"hunter2","size":1},"beforeSensitive":{"password":true,"size":false},` +
		`"after":{"password":"new"},"afterSensitive":{"password":true}}]},` +
		`"terraformOutputs":{"step-2":[{"name":"token","sensitive":true,"value":"secret"}]}}`
	if rec := postContext(t, handler, "/7", body, "dev-token"); rec.Code != http.StatusOK {
		t.Fatalf("save = %d; body = %s", rec.Code, rec.Body.String())
	}
	stored := string(backend.objects[layout.Context(7)])
	if !strings.Contains(stored, "hunter2") {
		t.Fatalf("stored document = %s, want the raw snapshot", stored)
	}

	rec := getContext(t, handler, "/7", "dev-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("read = %d", rec.Code)
	}
	var document map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("decode: %v", err)
	}
	change := document["planStructuredOutput"].(map[string]any)["step-1"].([]any)[0].(map[string]any)
	before := change["before"].(map[string]any)
	if before["password"] != nil || before["size"] != float64(1) {
		t.Errorf("before = %+v, want the password redacted and size kept", before)
	}
	output := document["terraformOutputs"].(map[string]any)["step-2"].([]any)[0].(map[string]any)
	if output["value"] != nil {
		t.Errorf("sensitive output value = %v, want null", output["value"])
	}
}

func TestReplaceProtectsRevisionedEntries(t *testing.T) {
	handler, backend, layout := writeFixture("running")
	if rec := postContext(t, handler, "/7/patch", `{"revision":1,"set":{"revisioned":"kept"}}`, "dev-token"); rec.Code != http.StatusOK {
		t.Fatalf("patch = %d; body = %s", rec.Code, rec.Body.String())
	}
	if rec := postContext(t, handler, "/7", `{"revisioned":"overwritten","other":"new"}`, "dev-token"); rec.Code != http.StatusOK {
		t.Fatalf("replace = %d; body = %s", rec.Code, rec.Body.String())
	}
	var document map[string]any
	if err := json.Unmarshal(backend.objects[layout.Context(7)], &document); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if document["revisioned"] != "kept" {
		t.Errorf("revisioned = %v, want kept", document["revisioned"])
	}
	if document["other"] != "new" {
		t.Errorf("other = %v, want new", document["other"])
	}
}

func TestPatchSkipsStaleRevision(t *testing.T) {
	handler, backend, layout := writeFixture("running")
	postContext(t, handler, "/7/patch", `{"revision":2,"set":{"foo":"new"}}`, "dev-token")
	rec := postContext(t, handler, "/7/patch", `{"revision":1,"set":{"foo":"old"}}`, "dev-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("patch = %d", rec.Code)
	}
	var result map[string]int
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if result["applied"] != 0 || result["skipped"] != 1 {
		t.Errorf("result = %+v, want nothing applied", result)
	}
	var document map[string]any
	json.Unmarshal(backend.objects[layout.Context(7)], &document)
	if document["foo"] != "new" {
		t.Errorf("foo = %v, want new", document["foo"])
	}
}

func TestPatchParentSubsumesChild(t *testing.T) {
	handler, backend, layout := writeFixture("running")
	body := `{"revision":3,"set":{"parent":{"child":"x"},"parent/child":"ignored"}}`
	if rec := postContext(t, handler, "/7/patch", body, "dev-token"); rec.Code != http.StatusOK {
		t.Fatalf("patch = %d; body = %s", rec.Code, rec.Body.String())
	}
	var document map[string]any
	json.Unmarshal(backend.objects[layout.Context(7)], &document)
	parent := document["parent"].(map[string]any)
	if parent["child"] != "x" {
		t.Errorf("parent = %+v, want the child entry", parent)
	}
}

func TestPatchRejectsInvalidRevisionAndSet(t *testing.T) {
	handler, _, _ := writeFixture("running")
	for name, body := range map[string]string{
		"zero revision":    `{"revision":0,"set":{"foo":"x"}}`,
		"future revision":  `{"revision":9223372036854775807,"set":{"foo":"x"}}`,
		"empty set":        `{"revision":1,"set":{}}`,
		"bad path":         `{"revision":1,"set":{"a/b/c":"x"}}`,
		"revisions path":   `{"revision":1,"set":{"contextRevisions":"x"}}`,
		"rendered non-str": `{"revision":1,"set":{"planRenderedText/step":1}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if rec := postContext(t, handler, "/7/patch", body, "dev-token"); rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", rec.Code)
			}
		})
	}
}

func TestContextWritesRejectTerminalFailure(t *testing.T) {
	handler, _, _ := writeFixture("failed")
	if rec := postContext(t, handler, "/7", `{"foo":"x"}`, "dev-token"); rec.Code != http.StatusConflict {
		t.Errorf("replace status = %d, want 409", rec.Code)
	}
	if rec := postContext(t, handler, "/7/patch", `{"revision":1,"set":{"foo":"x"}}`, "dev-token"); rec.Code != http.StatusConflict {
		t.Errorf("patch status = %d, want 409", rec.Code)
	}
}

func TestContextWritesRequireAToken(t *testing.T) {
	handler, _, _ := writeFixture("running")
	if rec := postContext(t, handler, "/7", `{"foo":"x"}`, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}
