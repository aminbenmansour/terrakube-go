package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/dbtest"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func createTestProject(t *testing.T, q *store.Queries, orgID, name string) store.Project {
	t.Helper()
	project, err := q.CreateProject(t.Context(), store.CreateProjectParams{
		ID: uuid.NewString(), Name: name, OrganizationID: orgID,
	})
	if err != nil {
		t.Fatalf("create project %q: %v", name, err)
	}
	return project
}

func createTestWorkspace(t *testing.T, q *store.Queries, orgID, name string, projectID *string) store.Workspace {
	t.Helper()
	workspace, err := q.CreateWorkspace(t.Context(), store.CreateWorkspaceParams{
		ID: uuid.NewString(), Name: name, IacType: "terraform", OrganizationID: orgID, ProjectID: projectID,
	})
	if err != nil {
		t.Fatalf("create workspace %q: %v", name, err)
	}
	return workspace
}

func TestOrganizationDefaultProjectMigratesWorkspaces(t *testing.T) {
	q := store.New(dbtest.Pool(t))
	org := createListOrganization(t, q, "default-project")
	otherOrg := createListOrganization(t, q, "default-project-other")
	target := createTestProject(t, q, org.ID, "target")
	previous := createTestProject(t, q, org.ID, "previous")
	foreign := createTestProject(t, q, otherOrg.ID, "foreign")

	unassigned := createTestWorkspace(t, q, org.ID, "unassigned", nil)
	moved := createTestWorkspace(t, q, org.ID, "moved", &previous.ID)
	kept := createTestWorkspace(t, q, org.ID, "kept", &target.ID)
	handler := newTestAPI(t, q)

	patch := func(body string) *httptest.ResponseRecorder {
		return serveJSON(t, handler, http.MethodPatch, "/organization/"+org.ID, body)
	}

	if rec := patch(`{"data":{"type":"organization","id":"` + org.ID + `","attributes":{"default_project_id":"not-a-uuid"}}}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	if rec := patch(`{"data":{"type":"organization","id":"` + org.ID + `","attributes":{"default_project_id":"` + foreign.ID + `"}}}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("foreign project status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}

	rec := patch(`{"data":{"type":"organization","id":"` + org.ID + `","attributes":{"default_project_id":"` + target.ID + `"}}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("set default status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var doc struct {
		Data struct {
			Attributes struct {
				DefaultProjectID *string `json:"default_project_id"`
			} `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if doc.Data.Attributes.DefaultProjectID == nil || *doc.Data.Attributes.DefaultProjectID != target.ID {
		t.Errorf("response default_project_id = %v, want %s", doc.Data.Attributes.DefaultProjectID, target.ID)
	}

	for _, tc := range []struct {
		id   string
		want *string
	}{
		{id: unassigned.ID, want: &target.ID},
		{id: moved.ID, want: &target.ID},
		{id: kept.ID, want: &target.ID},
	} {
		workspace, err := q.GetWorkspace(t.Context(), tc.id)
		if err != nil {
			t.Fatalf("get workspace %s: %v", tc.id, err)
		}
		switch {
		case tc.want == nil && workspace.ProjectID != nil:
			t.Errorf("workspace %s project = %v, want nil", tc.id, *workspace.ProjectID)
		case tc.want != nil && (workspace.ProjectID == nil || *workspace.ProjectID != *tc.want):
			t.Errorf("workspace %s project = %v, want %s", tc.id, workspace.ProjectID, *tc.want)
		}
	}

	if rec := patch(`{"data":{"type":"organization","id":"` + org.ID + `","attributes":{"default_project_id":null}}}`); rec.Code != http.StatusOK {
		t.Fatalf("clear default status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	cleared, err := q.GetOrganization(t.Context(), org.ID)
	if err != nil {
		t.Fatalf("get organization: %v", err)
	}
	if cleared.DefaultProjectID != nil {
		t.Errorf("default_project_id = %v, want nil", *cleared.DefaultProjectID)
	}
}
