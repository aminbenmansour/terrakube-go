package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/dbtest"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func serveJSON(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/vnd.api+json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestOrganizationNameValidation(t *testing.T) {
	q := store.New(dbtest.Pool(t))
	org := createListOrganization(t, q, "name-validation")
	handler := newTestAPI(t, q)

	for _, name := range []string{"bad:org", "bad org", strings.Repeat("x", 33)} {
		rec := serveJSON(t, handler, http.MethodPost, "/organization",
			`{"data":{"type":"organization","attributes":{"name":"`+name+`"}}}`)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("create %q status = %d, want 400; body = %s", name, rec.Code, rec.Body.String())
		}
	}
	if rec := serveJSON(t, handler, http.MethodPost, "/organization",
		`{"data":{"type":"organization","attributes":{"name":"`+strings.Repeat("x", 32)+`"}}}`); rec.Code != http.StatusCreated {
		t.Errorf("32-character name status = %d, want 201; body = %s", rec.Code, rec.Body.String())
	}

	if rec := serveJSON(t, handler, http.MethodPatch, "/organization/"+org.ID,
		`{"data":{"type":"organization","id":"`+org.ID+`","attributes":{"name":"bad:x"}}}`); rec.Code != http.StatusBadRequest {
		t.Errorf("rename status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}

	// A legacy invalid name stays editable while the name is not touched.
	legacy := createListOrganization(t, q, "legacy.org")
	if rec := serveJSON(t, handler, http.MethodPatch, "/organization/"+legacy.ID,
		`{"data":{"type":"organization","id":"`+legacy.ID+`","attributes":{"description":"updated"}}}`); rec.Code != http.StatusOK {
		t.Errorf("legacy description update status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
}

func TestWorkspaceNameValidation(t *testing.T) {
	q := store.New(dbtest.Pool(t))
	org := createListOrganization(t, q, "ws-name-validation")
	handler := newTestAPI(t, q)

	path := "/organization/" + org.ID + "/workspace"
	for _, name := range []string{"bad:name", "bad name", strings.Repeat("x", 129)} {
		rec := serveJSON(t, handler, http.MethodPost, path,
			`{"data":{"type":"workspace","attributes":{"name":"`+name+`"}}}`)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("create %q status = %d, want 400; body = %s", name, rec.Code, rec.Body.String())
		}
	}

	created := serveJSON(t, handler, http.MethodPost, path,
		`{"data":{"type":"workspace","attributes":{"name":"valid"}}}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("valid create status = %d, want 201; body = %s", created.Code, created.Body.String())
	}
	var doc struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if rec := serveJSON(t, handler, http.MethodPatch, path+"/"+doc.Data.ID,
		`{"data":{"type":"workspace","id":"`+doc.Data.ID+`","attributes":{"name":"bad:rename"}}}`); rec.Code != http.StatusBadRequest {
		t.Errorf("rename status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}

	legacy, err := q.CreateWorkspace(t.Context(), store.CreateWorkspaceParams{
		ID: uuid.NewString(), Name: "legacy.name", IacType: "terraform", OrganizationID: org.ID,
	})
	if err != nil {
		t.Fatalf("create legacy workspace: %v", err)
	}
	if rec := serveJSON(t, handler, http.MethodPatch, path+"/"+legacy.ID,
		`{"data":{"type":"workspace","id":"`+legacy.ID+`","attributes":{"description":"updated"}}}`); rec.Code != http.StatusNoContent {
		t.Errorf("legacy description update status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
}

func TestProjectNameValidation(t *testing.T) {
	q := store.New(dbtest.Pool(t))
	org := createListOrganization(t, q, "project-name-validation")
	handler := newTestAPI(t, q)

	path := "/organization/" + org.ID + "/project"
	for _, name := range []string{"core:prod", " leading", "trailing ", strings.Repeat("x", 257)} {
		rec := serveJSON(t, handler, http.MethodPost, path,
			`{"data":{"type":"project","attributes":{"name":"`+name+`"}}}`)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("create %q status = %d, want 400; body = %s", name, rec.Code, rec.Body.String())
		}
	}

	created := serveJSON(t, handler, http.MethodPost, path,
		`{"data":{"type":"project","attributes":{"name":"Platform Core"}}}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("name with spaces status = %d, want 201; body = %s", created.Code, created.Body.String())
	}
	var doc struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if rec := serveJSON(t, handler, http.MethodPatch, "/project/"+doc.Data.ID,
		`{"data":{"type":"project","id":"`+doc.Data.ID+`","attributes":{"name":"bad:rename"}}}`); rec.Code != http.StatusBadRequest {
		t.Errorf("rename status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}

	legacy, err := q.CreateProject(t.Context(), store.CreateProjectParams{
		ID: uuid.NewString(), Name: "legacy.project", OrganizationID: org.ID,
	})
	if err != nil {
		t.Fatalf("create legacy project: %v", err)
	}
	if rec := serveJSON(t, handler, http.MethodPatch, "/project/"+legacy.ID,
		`{"data":{"type":"project","id":"`+legacy.ID+`","attributes":{"description":"updated"}}}`); rec.Code != http.StatusOK {
		t.Errorf("legacy description update status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
}
