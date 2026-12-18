package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const (
	unknownAttrOrgID     = "11111111-1111-4111-8111-111111111111"
	unknownAttrProjectID = "22222222-2222-4222-8222-222222222222"
	unknownAttrTagID     = "33333333-3333-4333-8333-333333333333"
	unknownAttrWSID      = "44444444-4444-4444-8444-444444444444"
	unknownAttrBindingID = "55555555-5555-4555-8555-555555555555"
)

type unknownAttrStub struct {
	store.Querier
	org     store.Organization
	project store.Project
	tag     store.Tag
	ws      store.Workspace
	binding store.Workspacetag
	writes  []string
}

func (s *unknownAttrStub) GetOrganization(context.Context, string) (store.Organization, error) {
	return s.org, nil
}

func (s *unknownAttrStub) CreateOrganization(context.Context, store.CreateOrganizationParams) (store.Organization, error) {
	s.writes = append(s.writes, "createOrganization")
	return s.org, nil
}

func (s *unknownAttrStub) UpdateOrganization(context.Context, store.UpdateOrganizationParams) (store.Organization, error) {
	s.writes = append(s.writes, "updateOrganization")
	return s.org, nil
}

func (s *unknownAttrStub) GetProject(context.Context, string) (store.Project, error) {
	return s.project, nil
}

func (s *unknownAttrStub) CreateProject(context.Context, store.CreateProjectParams) (store.Project, error) {
	s.writes = append(s.writes, "createProject")
	return s.project, nil
}

func (s *unknownAttrStub) UpdateProject(context.Context, store.UpdateProjectParams) (store.Project, error) {
	s.writes = append(s.writes, "updateProject")
	return s.project, nil
}

func (s *unknownAttrStub) GetTag(context.Context, string) (store.Tag, error) {
	return s.tag, nil
}

func (s *unknownAttrStub) CreateTag(context.Context, store.CreateTagParams) (store.Tag, error) {
	s.writes = append(s.writes, "createTag")
	return s.tag, nil
}

func (s *unknownAttrStub) UpdateTag(context.Context, store.UpdateTagParams) (store.Tag, error) {
	s.writes = append(s.writes, "updateTag")
	return s.tag, nil
}

func (s *unknownAttrStub) GetWorkspace(context.Context, string) (store.Workspace, error) {
	return s.ws, nil
}

func (s *unknownAttrStub) GetWorkspaceTag(context.Context, string) (store.Workspacetag, error) {
	return s.binding, nil
}

func (s *unknownAttrStub) CreateWorkspaceTag(context.Context, store.CreateWorkspaceTagParams) (store.Workspacetag, error) {
	s.writes = append(s.writes, "createWorkspaceTag")
	return s.binding, nil
}

func (s *unknownAttrStub) UpdateWorkspaceTagValue(context.Context, store.UpdateWorkspaceTagValueParams) (store.Workspacetag, error) {
	s.writes = append(s.writes, "updateWorkspaceTagValue")
	return s.binding, nil
}

func TestUnknownAttributesAreRejectedOnOrganizationProjectAndTags(t *testing.T) {
	base := func() *unknownAttrStub {
		return &unknownAttrStub{
			org:     store.Organization{ID: unknownAttrOrgID, Name: "acme", ExecutionMode: "remote"},
			project: store.Project{ID: unknownAttrProjectID, Name: "infra", OrganizationID: unknownAttrOrgID},
			tag:     store.Tag{ID: unknownAttrTagID, Name: strPtr("env"), OrganizationID: unknownAttrOrgID},
			ws:      store.Workspace{ID: unknownAttrWSID, Name: "prod", OrganizationID: unknownAttrOrgID},
			binding: store.Workspacetag{ID: unknownAttrBindingID, TagID: unknownAttrTagID, WorkspaceID: unknownAttrWSID},
		}
	}

	for _, tc := range []struct {
		name, method, path, body, resourceType string
	}{
		{
			name: "organization create", method: http.MethodPost, path: "/organization",
			resourceType: "organization",
			body:         `{"data":{"type":"organization","attributes":{"name":"acme","bogus":true}}}`,
		},
		{
			name: "organization patch", method: http.MethodPatch, path: "/organization/" + unknownAttrOrgID,
			resourceType: "organization",
			body:         `{"data":{"type":"organization","id":"` + unknownAttrOrgID + `","attributes":{"description":"x","bogus":true}}}`,
		},
		{
			name: "project create", method: http.MethodPost, path: "/organization/" + unknownAttrOrgID + "/project",
			resourceType: "project",
			body:         `{"data":{"type":"project","attributes":{"name":"infra","bogus":true}}}`,
		},
		{
			name: "project patch", method: http.MethodPatch, path: "/organization/" + unknownAttrOrgID + "/project/" + unknownAttrProjectID,
			resourceType: "project",
			body:         `{"data":{"type":"project","id":"` + unknownAttrProjectID + `","attributes":{"description":"x","bogus":true}}}`,
		},
		{
			name: "tag create", method: http.MethodPost, path: "/organization/" + unknownAttrOrgID + "/tag",
			resourceType: "tag",
			body:         `{"data":{"type":"tag","attributes":{"name":"env","bogus":true}}}`,
		},
		{
			name: "tag patch", method: http.MethodPatch, path: "/organization/" + unknownAttrOrgID + "/tag/" + unknownAttrTagID,
			resourceType: "tag",
			body:         `{"data":{"type":"tag","id":"` + unknownAttrTagID + `","attributes":{"name":"env","bogus":true}}}`,
		},
		{
			name: "workspace tag create", method: http.MethodPost,
			path:         "/organization/" + unknownAttrOrgID + "/workspace/" + unknownAttrWSID + "/workspaceTag",
			resourceType: "workspacetag",
			body:         `{"data":{"type":"workspacetag","attributes":{"value":"prod","bogus":true}}}`,
		},
		{
			name: "workspace tag patch", method: http.MethodPatch,
			path:         "/organization/" + unknownAttrOrgID + "/workspace/" + unknownAttrWSID + "/workspaceTag/" + unknownAttrBindingID,
			resourceType: "workspacetag",
			body:         `{"data":{"type":"workspacetag","id":"` + unknownAttrBindingID + `","attributes":{"value":"prod","bogus":true}}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := base()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			newTestAPI(t, q).ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404: %s", rec.Code, rec.Body.String())
			}
			want := fmt.Sprintf("Unknown attribute bogus in %s", tc.resourceType)
			if !strings.Contains(rec.Body.String(), want) {
				t.Errorf("body = %s, want %q", rec.Body.String(), want)
			}
			if len(q.writes) != 0 {
				t.Errorf("store writes = %v, want none", q.writes)
			}
		})
	}
}
