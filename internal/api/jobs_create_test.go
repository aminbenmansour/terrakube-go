package api

import (
	"context"
	"encoding/base64"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// stubJobQueue records the runs the API hands to the executor.
type stubJobQueue struct {
	enqueued []int64
	agents   []*string
}

func (q *stubJobQueue) EnqueueJob(_ context.Context, jobID int64, agentID *string) (string, error) {
	q.enqueued = append(q.enqueued, jobID)
	q.agents = append(q.agents, agentID)
	return "1-0", nil
}

func createRunAPI(t *testing.T, q *stubQuerier, queue JobQueue) http.Handler {
	t.Helper()
	return New(Deps{
		Store:      q,
		Logger:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		Verifiers:  []auth.Verifier{groupVerifier{}},
		AdminGroup: "TERRAKUBE_ADMIN",
		Queue:      queue,
	})
}

const (
	runWorkspace = "70000000-0000-0000-0000-000000000067"
	runTemplate  = "70000000-0000-0000-0000-000000000020"
)

func runTcl(flow string) *string {
	encoded := base64.StdEncoding.EncodeToString([]byte(flow))
	return &encoded
}

func createRunStub(team store.Team, ws store.Workspace, tcl *string) *stubQuerier {
	team.Name = "planners"
	team.OrganizationID = authzOrg
	ws.ID = runWorkspace
	ws.OrganizationID = authzOrg
	ws.Name = "demo"
	ws.Branch = strPtr("main")
	return &stubQuerier{
		org:        store.Organization{ID: authzOrg, Name: "mine"},
		teams:      []store.Team{team},
		workspaces: []store.Workspace{ws},
		templates:  []store.Template{{ID: runTemplate, OrganizationID: authzOrg, Name: strPtr("Apply"), Tcl: tcl}},
	}
}

func runBody(branch string) string {
	return `{"data":{"type":"job","attributes":{"templateReference":"` + runTemplate +
		`","overrideBranch":"` + branch + `"},"relationships":{"workspace":{"data":{"type":"workspace","id":"` +
		runWorkspace + `"}}}}}`
}

func (s *stubQuerier) CreateJob(_ context.Context, arg store.CreateJobParams) (store.Job, error) {
	if s.err != nil {
		return store.Job{}, s.err
	}
	job := store.Job{
		ID: int64(len(s.jobs) + 1), OrganizationID: arg.OrganizationID, WorkspaceID: arg.WorkspaceID,
		Status: arg.Status, Via: arg.Via, CreatedBy: arg.CreatedBy, Tcl: arg.Tcl,
		TemplateReference: arg.TemplateReference, CommitID: arg.CommitID, OverrideBranch: arg.OverrideBranch,
		PlanChanges: arg.PlanChanges, Refresh: arg.Refresh, TriggeredByJobID: arg.TriggeredByJobID,
	}
	s.jobs = append(s.jobs, job)
	return job, nil
}

func (s *stubQuerier) CreateStep(_ context.Context, arg store.CreateStepParams) (store.Step, error) {
	step := store.Step{ID: arg.ID, JobID: arg.JobID, StepNumber: arg.StepNumber, Name: arg.Name, Status: arg.Status}
	if s.err == nil {
		s.steps = append(s.steps, step)
	}
	return step, s.err
}

func (s *stubQuerier) CreateAddress(context.Context, store.CreateAddressParams) (store.Address, error) {
	return store.Address{}, s.err
}

func (s *stubQuerier) SetJobVariables(_ context.Context, arg store.SetJobVariablesParams) (store.Job, error) {
	s.jobVariables = &arg
	for i := range s.jobs {
		if s.jobs[i].ID == arg.ID {
			s.jobs[i].EncryptedVariables = arg.EncryptedVariables
			s.jobs[i].VariableNames = arg.VariableNames
			s.jobs[i].VariablesAsArguments = arg.VariablesAsArguments
			return s.jobs[i], nil
		}
	}
	return store.Job{}, pgx.ErrNoRows
}

func (s *stubQuerier) SetJobAddresses(_ context.Context, arg store.SetJobAddressesParams) (store.Job, error) {
	for i := range s.jobs {
		if s.jobs[i].ID == arg.ID {
			s.jobs[i].TargetAddrs = arg.TargetAddrs
			s.jobs[i].ReplaceAddrs = arg.ReplaceAddrs
			return s.jobs[i], nil
		}
	}
	return store.Job{}, pgx.ErrNoRows
}

func (s *stubQuerier) DeleteJob(_ context.Context, id int64) error {
	for i, job := range s.jobs {
		if job.ID == id {
			s.jobs = append(s.jobs[:i], s.jobs[i+1:]...)
			return nil
		}
	}
	return nil
}

func TestCreateRunRequiresPlan(t *testing.T) {
	q := createRunStub(store.Team{Role: strPtr("read")}, store.Workspace{}, runTcl("flow:\n  - type: terraformPlan\n    step: 100\n"))
	rec := authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("main"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateRunDestroysWithoutApprovalNeedsTheDestroyRight(t *testing.T) {
	tcl := runTcl("flow:\n  - type: terraformPlanDestroy\n    step: 100\n  - type: terraformDestroy\n    step: 200\n")

	q := createRunStub(store.Team{Role: strPtr("custom"), PlanJob: true, ApproveJob: true}, store.Workspace{}, tcl)
	rec := authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("main"))
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "cannot start a run that destroys") {
		t.Fatalf("status = %d, want the destroy refusal: %s", rec.Code, rec.Body.String())
	}

	agent := "80000000-0000-0000-0000-000000000001"
	queue := &stubJobQueue{}
	q = createRunStub(store.Team{Role: strPtr("custom"), PlanJob: true, DestroyJob: true}, store.Workspace{AgentID: &agent}, tcl)
	rec = authzRequest(t, createRunAPI(t, q, queue), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("main"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if len(queue.enqueued) != 1 || queue.enqueued[0] != 1 {
		t.Errorf("enqueued = %v, want the new run", queue.enqueued)
	}
	if len(queue.agents) != 1 || queue.agents[0] == nil || *queue.agents[0] != agent {
		t.Errorf("agent = %v, want the workspace's agent stream", queue.agents)
	}
}

func TestCreateRunApplyWithoutApprovalNeedsTheApproveRight(t *testing.T) {
	tcl := runTcl("flow:\n  - type: terraformPlan\n    step: 100\n  - type: terraformApply\n    step: 200\n")

	q := createRunStub(store.Team{Role: strPtr("plan")}, store.Workspace{RequireApproveToApply: true}, tcl)
	rec := authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("main"))
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "requires the permission to approve runs") {
		t.Fatalf("status = %d, want the approve refusal: %s", rec.Code, rec.Body.String())
	}

	q = createRunStub(store.Team{Role: strPtr("write")}, store.Workspace{RequireApproveToApply: true}, tcl)
	rec = authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("main"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateRunWaitsForApproval(t *testing.T) {
	tcl := runTcl("flow:\n  - type: terraformPlan\n    step: 100\n" +
		"  - type: approval\n    step: 150\n  - type: terraformApply\n    step: 200\n")
	queue := &stubJobQueue{}
	q := createRunStub(store.Team{Role: strPtr("plan")}, store.Workspace{RequireApproveToApply: true}, tcl)
	rec := authzRequest(t, createRunAPI(t, q, queue), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("main"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if len(queue.enqueued) != 1 {
		t.Errorf("enqueued = %v, want the approval-gated run", queue.enqueued)
	}
}

func TestCreateRunEnforcesTheBranchPolicy(t *testing.T) {
	tcl := runTcl("flow:\n  - type: terraformPlan\n    step: 100\n  - type: terraformApply\n    step: 200\n")
	restricted := store.Workspace{RestrictApplyToConfiguredBranch: true, Branch: strPtr("main")}

	q := createRunStub(store.Team{Role: strPtr("write")}, restricted, tcl)
	rec := authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("feature"))
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "only allows plan runs on branches other than main") {
		t.Fatalf("status = %d, want the branch refusal: %s", rec.Code, rec.Body.String())
	}

	q = createRunStub(store.Team{Role: strPtr("write")}, restricted, tcl)
	rec = authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("refs/heads/main"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("configured branch status = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	planOnly := runTcl("flow:\n  - type: terraformPlan\n    step: 100\n")
	q = createRunStub(store.Team{Role: strPtr("write")}, restricted, planOnly)
	rec = authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("feature"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("plan-only status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateRunAsInstanceOwner(t *testing.T) {
	tcl := runTcl("flow:\n  - type: terraformPlan\n    step: 100\n")
	q := createRunStub(store.Team{Role: strPtr("read")}, store.Workspace{}, tcl)
	rec := authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "TERRAKUBE_ADMIN", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("main"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 for the instance owner: %s", rec.Code, rec.Body.String())
	}

	destroy := runTcl("flow:\n  - type: terraformPlan\n    step: 100\n" +
		"  - type: terraformApply\n    step: 200\n  - type: terraformDestroy\n    step: 300\n")
	q = createRunStub(store.Team{Role: strPtr("read")}, store.Workspace{RequireApproveToApply: true}, destroy)
	rec = authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "TERRAKUBE_ADMIN", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("main"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("destroy status = %d, want 201 for the instance owner: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateRunRejectsAnotherOrganizationsTemplate(t *testing.T) {
	q := createRunStub(store.Team{Role: strPtr("write")}, store.Workspace{}, runTcl("flow:\n  - type: terraformPlan\n    step: 100\n"))
	q.templates[0].OrganizationID = authzOther
	rec := authzRequest(t, createRunAPI(t, q, &stubJobQueue{}), "planners", http.MethodPost,
		"/organization/"+authzOrg+"/job", runBody("main"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}
