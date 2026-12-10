package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// workspaceStub records what the handlers ask the store to write. The project
// relationship is the point: a stub that ignored ProjectID would let the tests
// pass while nothing moves.
type workspaceStub struct {
	store.Querier
	orgs              []store.Organization
	workspaces        []store.Workspace
	projects          []store.Project
	sshKeys           []store.Ssh
	agents            []store.Agent
	vcs               []store.Vc
	created           *store.CreateWorkspaceParams
	updated           *store.UpdateWorkspaceParams
	nameTaken         bool
	jobs              []store.Job
	steps             []store.Step
	softDeleted       []string
	disabledSchedules []string
}

func (s *workspaceStub) GetOrganization(_ context.Context, id string) (store.Organization, error) {
	for _, org := range s.orgs {
		if org.ID == id {
			return org, nil
		}
	}
	return store.Organization{}, pgx.ErrNoRows
}

func (s *workspaceStub) GetWorkspace(_ context.Context, id string) (store.Workspace, error) {
	for _, ws := range s.workspaces {
		if ws.ID == id {
			return ws, nil
		}
	}
	return store.Workspace{}, pgx.ErrNoRows
}

func (s *workspaceStub) GetProject(_ context.Context, id string) (store.Project, error) {
	for _, project := range s.projects {
		if project.ID == id {
			return project, nil
		}
	}
	return store.Project{}, pgx.ErrNoRows
}

func (s *workspaceStub) CreateWorkspace(_ context.Context, arg store.CreateWorkspaceParams) (store.Workspace, error) {
	s.created = &arg
	return store.Workspace{
		ID:                 arg.ID,
		Name:               arg.Name,
		OrganizationID:     arg.OrganizationID,
		ProjectID:          arg.ProjectID,
		DefaultTemplate:    arg.DefaultTemplate,
		GlobalRemoteState:  arg.GlobalRemoteState,
		ProjectRemoteState: arg.ProjectRemoteState,
	}, nil
}

func (s *workspaceStub) WorkspaceNameTaken(context.Context, store.WorkspaceNameTakenParams) (bool, error) {
	return s.nameTaken, nil
}

func (s *workspaceStub) WorkspaceNameTakenByOther(context.Context, store.WorkspaceNameTakenByOtherParams) (bool, error) {
	return s.nameTaken, nil
}

func (s *workspaceStub) UpdateWorkspace(_ context.Context, arg store.UpdateWorkspaceParams) (store.Workspace, error) {
	s.updated = &arg
	for _, ws := range s.workspaces {
		if ws.ID == arg.ID {
			ws.ProjectID = arg.ProjectID
			return ws, nil
		}
	}
	return store.Workspace{}, pgx.ErrNoRows
}

const (
	relOrgID     = "70000000-0000-4000-8000-000000000001"
	relWorkspace = "70000000-0000-4000-8000-000000000002"
	relProjectA  = "70000000-0000-4000-8000-000000000010"
	relProjectB  = "70000000-0000-4000-8000-000000000020"
	relConsumer  = "70000000-0000-4000-8000-000000000003"
	relConsumerB = "70000000-0000-4000-8000-000000000004"
	foreignOrg   = "70000000-0000-4000-8000-000000000099"
	foreignProj  = "70000000-0000-4000-8000-000000000098"
	unknownProj  = "00000000-0000-0000-0000-000000000000"
)

func newWorkspaceStub() *workspaceStub {
	return &workspaceStub{
		orgs: []store.Organization{{ID: relOrgID, Name: "simple-governance"}},
		workspaces: []store.Workspace{{
			ID: relWorkspace, OrganizationID: relOrgID, Name: "capture-rel-workspace",
			ProjectID: strPtr(relProjectA),
		}, {
			ID: relConsumer, OrganizationID: relOrgID, Name: "consumer", ProjectID: strPtr(relProjectA),
		}, {
			ID: relConsumerB, OrganizationID: relOrgID, Name: "consumer-b", ProjectID: strPtr(relProjectB),
		}},
		projects: []store.Project{
			{ID: relProjectA, Name: "governance-terraform", OrganizationID: relOrgID},
			{ID: relProjectB, Name: "governance-tofu", OrganizationID: relOrgID},
			{ID: foreignProj, Name: "demo-project", OrganizationID: foreignOrg},
		},
		sshKeys: []store.Ssh{
			{ID: "70000000-0000-4000-8000-000000000032", OrganizationID: relOrgID},
		},
		agents: []store.Agent{
			{ID: "70000000-0000-4000-8000-000000000033", OrganizationID: relOrgID},
		},
		vcs: []store.Vc{
			{ID: "70000000-0000-4000-8000-000000000031", OrganizationID: relOrgID},
		},
	}
}

func (s *workspaceStub) SoftDeleteWorkspace(_ context.Context, id string) error {
	s.softDeleted = append(s.softDeleted, id)
	return nil
}

func (s *workspaceStub) DisableWorkspaceSchedules(_ context.Context, workspaceID string) error {
	s.disabledSchedules = append(s.disabledSchedules, workspaceID)
	return nil
}

func (s *workspaceStub) ListActiveJobsByWorkspace(_ context.Context, workspaceID string) ([]store.Job, error) {
	var out []store.Job
	for _, job := range s.jobs {
		switch job.Status {
		case "pending", "approved", "running", "queue", "waitingApproval":
			if job.WorkspaceID == workspaceID {
				out = append(out, job)
			}
		}
	}
	return out, nil
}

func (s *workspaceStub) UpdateJobStatus(_ context.Context, arg store.UpdateJobStatusParams) (store.Job, error) {
	for i, job := range s.jobs {
		if job.ID == arg.ID {
			s.jobs[i].Status = arg.Status
			return s.jobs[i], nil
		}
	}
	return store.Job{}, pgx.ErrNoRows
}

func (s *workspaceStub) CancelOpenSteps(_ context.Context, jobID int64) error {
	for i := range s.steps {
		status := s.steps[i].Status
		if s.steps[i].JobID == jobID && (status == nil || *status == "pending" || *status == "running") {
			cancelled := "cancelled"
			s.steps[i].Status = &cancelled
		}
	}
	return nil
}

func (s *workspaceStub) GetSSHKey(_ context.Context, id string) (store.Ssh, error) {
	for _, key := range s.sshKeys {
		if key.ID == id {
			return key, nil
		}
	}
	return store.Ssh{}, pgx.ErrNoRows
}

func (s *workspaceStub) GetVCS(_ context.Context, id string) (store.Vc, error) {
	for _, provider := range s.vcs {
		if provider.ID == id {
			return provider, nil
		}
	}
	return store.Vc{}, pgx.ErrNoRows
}

func (s *workspaceStub) GetAgent(_ context.Context, id string) (store.Agent, error) {
	for _, agent := range s.agents {
		if agent.ID == id {
			return agent, nil
		}
	}
	return store.Agent{}, pgx.ErrNoRows
}

func serveWorkspace(t *testing.T, s *workspaceStub, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/vnd.api+json")
	}
	rec := httptest.NewRecorder()
	newTestAPI(t, s).ServeHTTP(rec, req)
	return rec
}

func TestCreateWorkspaceStoresTheProjectRelationship(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPost, "/organization/"+relOrgID+"/workspace",
		`{"data":{"type":"workspace","attributes":{"name":"from-vcs"},
		  "relationships":{"project":{"data":{"type":"project","id":"`+relProjectA+`"}}}}}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body = %s", rec.Code, rec.Body.String())
	}
	if s.created == nil || s.created.ProjectID == nil || *s.created.ProjectID != relProjectA {
		t.Fatalf("created project = %v, want %s", s.created, relProjectA)
	}
	var doc nestedDocument
	if err := decodeJSON(rec, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got := string(doc.Data.Relationships["project"].Data); !strings.Contains(got, relProjectA) {
		t.Errorf("relationships.project.data = %s, want %s", got, relProjectA)
	}
}

func TestCreateWorkspaceRefusesAForeignProject(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPost, "/organization/"+relOrgID+"/workspace",
		`{"data":{"type":"workspace","attributes":{"name":"from-vcs"},
		  "relationships":{"project":{"data":{"type":"project","id":"`+foreignProj+`"}}}}}`)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body = %s", rec.Code, rec.Body.String())
	}
	if s.created != nil {
		t.Errorf("workspace was created with project %v, want refusal", s.created.ProjectID)
	}
	var doc nestedDocument
	if err := decodeJSON(rec, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(doc.Errors) == 0 || doc.Errors[0].Detail != "Project does not belong to the workspace organization" {
		t.Errorf("errors = %v, want upstream's foreign-project detail", doc.Errors)
	}
}

func TestCreateWorkspaceReportsAnUnknownProject(t *testing.T) {
	rec := serveWorkspace(t, newWorkspaceStub(), http.MethodPost, "/organization/"+relOrgID+"/workspace",
		`{"data":{"type":"workspace","attributes":{"name":"from-vcs"},
		  "relationships":{"project":{"data":{"type":"project","id":"`+unknownProj+`"}}}}}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
	}
	var doc nestedDocument
	if err := decodeJSON(rec, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := "Unknown identifier " + unknownProj + " for project"
	if len(doc.Errors) == 0 || doc.Errors[0].Detail != want {
		t.Errorf("errors = %v, want %q", doc.Errors, want)
	}
}

func TestPatchWorkspaceMovesTheProject(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPatch, "/organization/"+relOrgID+"/workspace/"+relWorkspace,
		`{"data":{"type":"workspace","id":"`+relWorkspace+`",
		  "relationships":{"project":{"data":{"type":"project","id":"`+relProjectB+`"}}}}}`)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", rec.Body.String())
	}
	if s.updated == nil || s.updated.ProjectID == nil || *s.updated.ProjectID != relProjectB {
		t.Fatalf("updated project = %v, want %s", s.updated, relProjectB)
	}
}

func TestPatchWorkspaceClearsTheProject(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPatch, "/organization/"+relOrgID+"/workspace/"+relWorkspace,
		`{"data":{"type":"workspace","id":"`+relWorkspace+`",
		  "relationships":{"project":{"data":null}}}}`)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	if s.updated == nil || s.updated.ProjectID != nil {
		t.Errorf("updated project = %v, want nil", s.updated)
	}
}

func TestPatchWorkspaceRefusesAForeignProject(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPatch, "/organization/"+relOrgID+"/workspace/"+relWorkspace,
		`{"data":{"type":"workspace","id":"`+relWorkspace+`",
		  "relationships":{"project":{"data":{"type":"project","id":"`+foreignProj+`"}}}}}`)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body = %s", rec.Code, rec.Body.String())
	}
	if s.updated != nil {
		t.Errorf("workspace was updated with project %v, want refusal", s.updated.ProjectID)
	}
}

// Upstream answers attribute-only patches with 204 too; the UI refetches.
func TestPatchWorkspaceAnswersNoContent(t *testing.T) {
	rec := serveWorkspace(t, newWorkspaceStub(), http.MethodPatch,
		"/organization/"+relOrgID+"/workspace/"+relWorkspace,
		`{"data":{"type":"workspace","id":"`+relWorkspace+`","attributes":{"description":"after"}}}`)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", rec.Body.String())
	}
}

// The UI's create form sends vcs, ssh and agent relationships through the
// atomic endpoint; the same fields must survive a direct POST.
func TestCreateWorkspaceStoresLinksAndSSHSettings(t *testing.T) {
	s := newWorkspaceStub()
	const vcs, ssh, agent = "70000000-0000-4000-8000-000000000031", "70000000-0000-4000-8000-000000000032", "70000000-0000-4000-8000-000000000033"
	rec := serveWorkspace(t, s, http.MethodPost, "/organization/"+relOrgID+"/workspace",
		`{"data":{"type":"workspace","attributes":{"name":"from-vcs","moduleSshKey":"`+ssh+`","sharedIds":"`+relWorkspace+`"},
		  "relationships":{"vcs":{"data":{"type":"vcs","id":"`+vcs+`"}},
		                   "ssh":{"data":{"type":"ssh","id":"`+ssh+`"}},
		                   "agent":{"data":{"type":"agent","id":"`+agent+`"}}}}}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body = %s", rec.Code, rec.Body.String())
	}
	if s.created == nil {
		t.Fatal("no create recorded")
	}
	if s.created.VcsID == nil || *s.created.VcsID != vcs || s.created.SshID == nil || *s.created.SshID != ssh ||
		s.created.AgentID == nil || *s.created.AgentID != agent {
		t.Errorf("links = %v/%v/%v, want %s/%s/%s", s.created.VcsID, s.created.SshID, s.created.AgentID, vcs, ssh, agent)
	}
	if s.created.ModuleSshKey == nil || *s.created.ModuleSshKey != ssh {
		t.Errorf("moduleSshKey = %v, want %s", s.created.ModuleSshKey, ssh)
	}
	if s.created.SharedIds == nil || *s.created.SharedIds != relWorkspace {
		t.Errorf("sharedIds = %v, want %s", s.created.SharedIds, relWorkspace)
	}
}

func TestCreateWorkspaceCarriesTheDefaultTemplate(t *testing.T) {
	s := newWorkspaceStub()
	const template = "00000000-0000-4000-8000-000000000099"
	rec := serveWorkspace(t, s, http.MethodPost, "/organization/"+relOrgID+"/workspace",
		`{"data":{"type":"workspace","attributes":{"name":"from-template","source":"https://github.com/example/repo.git","branch":"main","terraformVersion":"1.9.0","defaultTemplate":"`+template+`"}}}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body = %s", rec.Code, rec.Body.String())
	}
	if s.created == nil || s.created.DefaultTemplate == nil || *s.created.DefaultTemplate != template {
		t.Fatalf("defaultTemplate = %v, want %s", s.created, template)
	}
	if !strings.Contains(rec.Body.String(), `"defaultTemplate":"`+template+`"`) {
		t.Errorf("body = %s, want the template echoed", rec.Body.String())
	}
}

func TestPatchWorkspaceRelationshipSetsAndClearsLinks(t *testing.T) {
	const vcs = "70000000-0000-4000-8000-000000000031"

	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPatch,
		"/organization/"+relOrgID+"/workspace/"+relWorkspace+"/relationships/vcs",
		`{"data":{"type":"vcs","id":"`+vcs+`"}}`)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	if s.updated == nil || s.updated.VcsID == nil || *s.updated.VcsID != vcs {
		t.Fatalf("updated vcs = %v, want %s", s.updated, vcs)
	}

	rec = serveWorkspace(t, s, http.MethodPatch,
		"/organization/"+relOrgID+"/workspace/"+relWorkspace+"/relationships/vcs",
		`{"data":null}`)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	if s.updated.VcsID != nil {
		t.Errorf("updated vcs = %v, want cleared", *s.updated.VcsID)
	}
}

func TestPatchWorkspaceRelationshipValidatesProject(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPatch,
		"/organization/"+relOrgID+"/workspace/"+relWorkspace+"/relationships/project",
		`{"data":{"type":"project","id":"`+foreignProj+`"}}`)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body = %s", rec.Code, rec.Body.String())
	}

	rec = serveWorkspace(t, s, http.MethodPatch,
		"/organization/"+relOrgID+"/workspace/"+relWorkspace+"/relationships/project",
		`{"data":{"type":"project","id":"`+unknownProj+`"}}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
	}
}

func TestPatchWorkspaceRelationshipRejectsUnknownAndMismatched(t *testing.T) {
	rec := serveWorkspace(t, newWorkspaceStub(), http.MethodPatch,
		"/organization/"+relOrgID+"/workspace/"+relWorkspace+"/relationships/nope",
		`{"data":null}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
	}

	rec = serveWorkspace(t, newWorkspaceStub(), http.MethodPatch,
		"/organization/"+relOrgID+"/workspace/"+relWorkspace+"/relationships/vcs",
		`{"data":{"type":"ssh","id":"`+relProjectA+`"}}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
}

// The UI dereferences relationships.vcs without a guard when it opens a run,
// so an unset link must still be present as null rather than omitted.
func TestWorkspaceResourceKeepsUnsetLinksAsNull(t *testing.T) {
	resource := workspaceResource(store.Workspace{ID: relWorkspace, OrganizationID: relOrgID})
	for _, name := range []string{"project", "vcs", "ssh", "agent"} {
		rel, ok := resource.Relationships[name]
		if !ok {
			t.Errorf("relationship %q missing", name)
			continue
		}
		if !rel.Null {
			t.Errorf("relationship %q is not null", name)
		}
	}
}

func TestCreateWorkspaceRejectsBothStateSharingScopes(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPost, "/organization/"+relOrgID+"/workspace",
		`{"data":{"type":"workspace","attributes":{"name":"shared","globalRemoteState":true,"projectRemoteState":true},
		  "relationships":{"project":{"data":{"type":"project","id":"`+relProjectA+`"}}}}}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	if s.created != nil {
		t.Errorf("workspace was created, want refusal")
	}
	var doc nestedDocument
	if err := decodeJSON(rec, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(doc.Errors) == 0 || doc.Errors[0].Detail != "Organization-wide and project-wide state sharing cannot both be enabled" {
		t.Errorf("errors = %v, want the upstream detail", doc.Errors)
	}
}

func TestCreateWorkspaceRequiresAProjectForProjectStateSharing(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPost, "/organization/"+relOrgID+"/workspace",
		`{"data":{"type":"workspace","attributes":{"name":"shared","globalRemoteState":false,"projectRemoteState":true}}}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	if s.created != nil {
		t.Errorf("workspace was created, want refusal")
	}
	var doc nestedDocument
	if err := decodeJSON(rec, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(doc.Errors) == 0 || doc.Errors[0].Detail != "Project-wide state sharing requires the workspace to belong to a project" {
		t.Errorf("errors = %v, want the upstream detail", doc.Errors)
	}
}

func TestCreateWorkspaceStoresProjectStateSharing(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPost, "/organization/"+relOrgID+"/workspace",
		`{"data":{"type":"workspace","attributes":{"name":"shared","globalRemoteState":false,"projectRemoteState":true},
		  "relationships":{"project":{"data":{"type":"project","id":"`+relProjectA+`"}}}}}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body = %s", rec.Code, rec.Body.String())
	}
	if s.created == nil || !s.created.ProjectRemoteState || s.created.GlobalRemoteState {
		t.Fatalf("created sharing = %+v, want project only", s.created)
	}
	var doc nestedDocument
	if err := decodeJSON(rec, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got, ok := doc.Data.Attributes["projectRemoteState"]; !ok || got != true {
		t.Errorf("projectRemoteState = %v (present %v), want true", got, ok)
	}
}

func TestPatchWorkspaceRequiresAProjectForProjectStateSharing(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPatch, "/organization/"+relOrgID+"/workspace/"+relWorkspace,
		`{"data":{"type":"workspace","id":"`+relWorkspace+`",
		  "attributes":{"globalRemoteState":false,"projectRemoteState":true},
		  "relationships":{"project":{"data":null}}}}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	if s.updated != nil {
		t.Errorf("workspace was updated, want refusal")
	}
}

func TestPatchWorkspaceRejectsBothStateSharingScopes(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPatch, "/organization/"+relOrgID+"/workspace/"+relWorkspace,
		`{"data":{"type":"workspace","id":"`+relWorkspace+`",
		  "attributes":{"globalRemoteState":true,"projectRemoteState":true}}}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
}

func TestPatchWorkspaceRejectsAnIndividualGrantCoveredByTheProject(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPatch, "/organization/"+relOrgID+"/workspace/"+relWorkspace,
		`{"data":{"type":"workspace","id":"`+relWorkspace+`",
		  "attributes":{"globalRemoteState":false,"projectRemoteState":true,"sharedIds":"`+relConsumer+`"}}}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	if s.updated != nil {
		t.Errorf("workspace was updated, want refusal")
	}
}

func TestPatchWorkspaceAllowsAnIndividualGrantOutsideTheProject(t *testing.T) {
	s := newWorkspaceStub()
	rec := serveWorkspace(t, s, http.MethodPatch, "/organization/"+relOrgID+"/workspace/"+relWorkspace,
		`{"data":{"type":"workspace","id":"`+relWorkspace+`",
		  "attributes":{"globalRemoteState":false,"projectRemoteState":true,"sharedIds":"`+relConsumerB+`"}}}`)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	if s.updated == nil || !s.updated.ProjectRemoteState {
		t.Fatalf("updated sharing = %+v, want project sharing on", s.updated)
	}
}

func TestDeleteWorkspaceCancelsItsActiveRuns(t *testing.T) {
	s := newWorkspaceStub()
	pending := "pending"
	s.jobs = []store.Job{
		{ID: 10, WorkspaceID: relWorkspace, OrganizationID: relOrgID, Status: "running"},
		{ID: 11, WorkspaceID: relWorkspace, OrganizationID: relOrgID, Status: "completed"},
	}
	s.steps = []store.Step{{ID: "step-1", JobID: 10, Status: &pending}}

	rec := serveWorkspace(t, s, http.MethodDelete, "/organization/"+relOrgID+"/workspace/"+relWorkspace, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	if len(s.softDeleted) != 1 || s.softDeleted[0] != relWorkspace {
		t.Fatalf("soft deleted = %v, want %s", s.softDeleted, relWorkspace)
	}
	if len(s.disabledSchedules) != 1 || s.disabledSchedules[0] != relWorkspace {
		t.Errorf("disabled schedules = %v, want %s", s.disabledSchedules, relWorkspace)
	}
	if s.jobs[0].Status != "cancelled" {
		t.Errorf("running job = %q, want cancelled", s.jobs[0].Status)
	}
	if s.jobs[1].Status != "completed" {
		t.Errorf("finished job = %q, want untouched", s.jobs[1].Status)
	}
	if s.steps[0].Status == nil || *s.steps[0].Status != "cancelled" {
		t.Errorf("step = %v, want cancelled", s.steps[0].Status)
	}
}
