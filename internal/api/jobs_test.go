package api

import (
	"context"
	"encoding/base64"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// jobStub is an in-memory job store. The job handlers must scope reads to the
// organization in the path and go through UpdateJobStatus (the path the
// jobstatus wrapper publishes) - a stub that answers blindly would hide both.
type jobStub struct {
	store.Querier
	jobs           []store.Job
	steps          []store.Step
	workspaces     []store.Workspace
	evaluations    []store.ListPolicyEvaluationsByJobRow
	lastJob        string
	cancelledSteps []int64
	clearedJobs    []int64
	err            error
}

func (s *jobStub) ListPolicyEvaluationsByJob(context.Context, int64) ([]store.ListPolicyEvaluationsByJobRow, error) {
	return s.evaluations, s.err
}

func (s *jobStub) GetJob(_ context.Context, id int64) (store.Job, error) {
	for _, job := range s.jobs {
		if job.ID == id {
			return job, nil
		}
	}
	return store.Job{}, pgx.ErrNoRows
}

func (s *jobStub) ListJobsByOrganization(_ context.Context, orgID string) ([]store.Job, error) {
	var out []store.Job
	for _, job := range s.jobs {
		if job.OrganizationID == orgID {
			out = append(out, job)
		}
	}
	return out, s.err
}

func (s *jobStub) ListStepsByJob(_ context.Context, jobID int64) ([]store.Step, error) {
	var out []store.Step
	for _, step := range s.steps {
		if step.JobID == jobID {
			out = append(out, step)
		}
	}
	return out, nil
}

func (s *jobStub) UpdateJobStatus(_ context.Context, arg store.UpdateJobStatusParams) (store.Job, error) {
	for i, job := range s.jobs {
		if job.ID != arg.ID {
			continue
		}
		if isCancelledStatus(job.Status) && !isCancelledStatus(arg.Status) {
			return store.Job{}, pgx.ErrNoRows
		}
		s.jobs[i].Status = arg.Status
		return s.jobs[i], nil
	}
	return store.Job{}, pgx.ErrNoRows
}

// ApproveJob mirrors the generated statement: the run records who approved it
// and returns to the queue as pending so the executor runs the next step.
func (s *jobStub) ApproveJob(_ context.Context, arg store.ApproveJobParams) (store.Job, error) {
	for i, job := range s.jobs {
		if job.ID != arg.ID {
			continue
		}
		s.jobs[i].Status = "pending"
		s.jobs[i].ApprovedBy = arg.ApprovedBy
		s.jobs[i].ApprovedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
		return s.jobs[i], nil
	}
	return store.Job{}, pgx.ErrNoRows
}

func (s *jobStub) CancelOpenSteps(_ context.Context, jobID int64) error {
	s.cancelledSteps = append(s.cancelledSteps, jobID)
	for i := range s.steps {
		if s.steps[i].JobID == jobID && (s.steps[i].Status == nil || *s.steps[i].Status == "pending" || *s.steps[i].Status == "running") {
			s.steps[i].Status = strPtr("cancelled")
		}
	}
	return nil
}

func (s *jobStub) SetWorkspaceLastJob(_ context.Context, arg store.SetWorkspaceLastJobParams) error {
	s.lastJob = arg.LastJobStatus
	return nil
}

func (s *jobStub) ClearJobPlanArtifacts(_ context.Context, id int64) error {
	s.clearedJobs = append(s.clearedJobs, id)
	return nil
}

func (s *jobStub) GetWorkspace(_ context.Context, id string) (store.Workspace, error) {
	for _, ws := range s.workspaces {
		if ws.ID == id {
			return ws, nil
		}
	}
	return store.Workspace{}, pgx.ErrNoRows
}

const (
	jobOrg  = "11111111-1111-4111-8111-111111111111"
	jobID   = int64(7)
	jobWSID = "22222222-2222-4222-8222-222222222222"
)

func newJobStub() *jobStub {
	return &jobStub{
		jobs: []store.Job{{
			ID:             jobID,
			OrganizationID: jobOrg,
			WorkspaceID:    jobWSID,
			Status:         "completed",
			Via:            "UI",
		}},
		steps: []store.Step{{
			ID:         "66666666-6666-4666-8666-666666666666",
			JobID:      jobID,
			StepNumber: 1,
			Name:       strPtr("Plan"),
			Status:     strPtr("completed"),
			Output:     strPtr("ok"),
		}},
		workspaces: []store.Workspace{{ID: jobWSID, OrganizationID: jobOrg, Name: "demo"}},
	}
}

func serveJob(t *testing.T, s *jobStub, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	return serveJobWithQueue(t, s, nil, method, path, body)
}

func serveJobWithQueue(t *testing.T, s *jobStub, queue JobQueue, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/vnd.api+json")
	}
	rec := httptest.NewRecorder()
	New(Deps{Store: s, Queue: queue, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}).ServeHTTP(rec, req)
	return rec
}

func TestJobGetMatchesTheOrganizationInThePath(t *testing.T) {
	rec := serveJob(t, newJobStub(), http.MethodGet, "/organization/"+jobOrg+"/job/7", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var doc nestedDocument
	if err := decodeJSON(rec, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if doc.Data.Type != "job" || doc.Data.ID != "7" {
		t.Errorf("data = %s/%s, want job/7", doc.Data.Type, doc.Data.ID)
	}
	if doc.Data.Attributes["status"] != "completed" {
		t.Errorf("status = %v, want completed", doc.Data.Attributes["status"])
	}
}

func TestJobGetReturnsTheApprovalTeam(t *testing.T) {
	team := "platform"
	s := newJobStub()
	s.jobs[0].ApprovalTeam = &team
	rec := serveJob(t, s, http.MethodGet, "/organization/"+jobOrg+"/job/7", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"approvalTeam":"platform"`) {
		t.Errorf("body = %s, want the approval team", rec.Body.String())
	}
}

func TestJobGetFromAnotherOrganizationIsNotFound(t *testing.T) {
	rec := serveJob(t, newJobStub(), http.MethodGet,
		"/organization/99999999-9999-4999-8999-999999999999/job/7", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
	}
}

func TestJobListReturnsTheOrganizationsJobs(t *testing.T) {
	rec := serveJob(t, newJobStub(), http.MethodGet, "/organization/"+jobOrg+"/job", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var doc struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := decodeJSON(rec, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(doc.Data) != 1 || doc.Data[0].ID != "7" {
		t.Fatalf("data = %v, want job 7", doc.Data)
	}
}

func TestJobIncludeReturnsStepsAndWorkspace(t *testing.T) {
	rec := serveJob(t, newJobStub(), http.MethodGet,
		"/organization/"+jobOrg+"/job/7?include=step,workspace", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var doc nestedDocument
	if err := decodeJSON(rec, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	var step, workspace bool
	for _, inc := range doc.Included {
		switch inc.Type {
		case "step":
			wantOutput := "/tfoutput/v1/organization/" + jobOrg + "/job/7/step/" + inc.ID
			step = inc.Attributes["name"] == "Plan" && inc.Attributes["stepNumber"] == float64(1) &&
				inc.Attributes["output"] == wantOutput
		case "workspace":
			workspace = inc.ID == jobWSID
		}
	}
	if !step || !workspace {
		t.Errorf("included = %v, want the job's step and workspace", doc.Included)
	}
}

func TestJobCancelIsNoContentAndReachesTheStatusPath(t *testing.T) {
	s := newJobStub()
	rec := serveJob(t, s, http.MethodPatch, "/organization/"+jobOrg+"/job/7",
		`{"data":{"type":"job","id":"7","attributes":{"status":"cancelled"}}}`)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", rec.Body.String())
	}
	if s.jobs[0].Status != "cancelled" {
		t.Errorf("job status = %q, want cancelled", s.jobs[0].Status)
	}
	if s.lastJob != "cancelled" {
		t.Errorf("workspace last job = %q, want cancelled", s.lastJob)
	}
	if len(s.cancelledSteps) != 1 || s.cancelledSteps[0] != jobID {
		t.Errorf("cancelled steps = %v, want job %d", s.cancelledSteps, jobID)
	}
}

func TestJobCancelMarksOpenStepsCancelled(t *testing.T) {
	s := newJobStub()
	running := "running"
	pending := "pending"
	s.steps = append(s.steps,
		store.Step{ID: "step-running", JobID: jobID, StepNumber: 2, Status: &running},
		store.Step{ID: "step-pending", JobID: jobID, StepNumber: 3, Status: &pending},
	)
	rec := serveJob(t, s, http.MethodPatch, "/organization/"+jobOrg+"/job/7",
		`{"data":{"type":"job","id":"7","attributes":{"status":"cancelled"}}}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	for _, step := range s.steps {
		if step.ID == "step-running" || step.ID == "step-pending" {
			if step.Status == nil || *step.Status != "cancelled" {
				t.Errorf("%s status = %v, want cancelled", step.ID, step.Status)
			}
		}
	}
	if step := s.steps[0]; step.Status == nil || *step.Status != "completed" {
		t.Errorf("completed step = %v, want it left alone", step.Status)
	}
}

func TestCancelledJobCannotBeMovedOn(t *testing.T) {
	s := newJobStub()
	s.jobs[0].Status = "cancelled"
	for _, status := range []string{"running", "completed", "failed", "approved"} {
		rec := serveJob(t, s, http.MethodPatch, "/organization/"+jobOrg+"/job/7",
			`{"data":{"type":"job","id":"7","attributes":{"status":"`+status+`"}}}`)
		if rec.Code != http.StatusConflict {
			t.Fatalf("%s: status = %d, want 409; body = %s", status, rec.Code, rec.Body.String())
		}
		var doc nestedDocument
		if err := decodeJSON(rec, &doc); err != nil {
			t.Fatalf("%s: decode: %v", status, err)
		}
		if len(doc.Errors) == 0 || !strings.Contains(doc.Errors[0].Detail, "is cancelled and cannot be moved") {
			t.Errorf("%s: errors = %v", status, doc.Errors)
		}
	}
	if s.jobs[0].Status != "cancelled" {
		t.Errorf("job status = %q, want cancelled", s.jobs[0].Status)
	}
}

func TestJobPatchRejectsAnUnknownStatus(t *testing.T) {
	rec := serveJob(t, newJobStub(), http.MethodPatch, "/organization/"+jobOrg+"/job/7",
		`{"data":{"type":"job","id":"7","attributes":{"status":"nonsense"}}}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	var doc nestedDocument
	if err := decodeJSON(rec, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(doc.Errors) == 0 || !strings.Contains(doc.Errors[0].Detail, "Invalid value: nonsense") {
		t.Errorf("errors = %v, want Invalid value: nonsense", doc.Errors)
	}
}

func TestJobApprovalRequiresWaitingApproval(t *testing.T) {
	rec := serveJob(t, newJobStub(), http.MethodPatch, "/organization/"+jobOrg+"/job/7",
		`{"data":{"type":"job","id":"7","attributes":{"status":"approved"}}}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body = %s", rec.Code, rec.Body.String())
	}

	s := newJobStub()
	s.jobs[0].Status = "waitingApproval"
	rec = serveJob(t, s, http.MethodPatch, "/organization/"+jobOrg+"/job/7",
		`{"data":{"type":"job","id":"7","attributes":{"status":"approved"}}}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("waitingApproval approve: status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	if !s.jobs[0].ApprovedAt.Valid {
		t.Errorf("job approved_at is not set")
	}
}

// A run that ends without an apply must not leave its plan artifacts bundle in
// storage, and must not keep pointing at it.
func TestTerminalStatusCleansUpPlanArtifacts(t *testing.T) {
	backend, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("local backend: %v", err)
	}
	ctx := context.Background()
	key := "plan-artifacts/org/ws/7/step-1/plan-artifacts.tar.gz"
	if err := backend.Put(ctx, key, strings.NewReader("bundle"), 6, "application/gzip"); err != nil {
		t.Fatalf("put bundle: %v", err)
	}

	s := newJobStub()
	s.jobs[0].TerraformPlanArtifacts = &key
	req := httptest.NewRequest(http.MethodPatch, "/organization/"+jobOrg+"/job/7",
		strings.NewReader(`{"data":{"type":"job","id":"7","attributes":{"status":"cancelled"}}}`))
	req.Header.Set("Content-Type", "application/vnd.api+json")
	rec := httptest.NewRecorder()
	New(Deps{
		Store: s, Storage: backend, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}).ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	if _, err := backend.Stat(ctx, key); err == nil {
		t.Errorf("bundle still exists after a terminal status")
	}
	if len(s.clearedJobs) != 1 || s.clearedJobs[0] != jobID {
		t.Errorf("cleared jobs = %v, want [%d]", s.clearedJobs, jobID)
	}
}

// A decision has to wake the run: the executor is the only place an approval
// step's commands or onReject scripts can run, and it is not polling the API.
func TestApprovalDecisionWakesTheRun(t *testing.T) {
	for _, decision := range []string{"approved", "rejected"} {
		t.Run(decision, func(t *testing.T) {
			s := newJobStub()
			s.jobs[0].Status = "waitingApproval"
			queue := &stubJobQueue{}
			body := `{"data":{"type":"job","id":"7","attributes":{"status":"` + decision + `"}}}`
			rec := serveJobWithQueue(t, s, queue, http.MethodPatch, "/organization/"+jobOrg+"/job/7", body)
			if rec.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
			}
			if len(queue.enqueued) != 1 || queue.enqueued[0] != jobID {
				t.Errorf("enqueued = %v, want [%d]", queue.enqueued, jobID)
			}
		})
	}
}

func TestJobApprovalIsBlockedByPolicy(t *testing.T) {
	tests := []struct {
		name        string
		evaluations []store.ListPolicyEvaluationsByJobRow
		blocked     bool
	}{
		{name: "hard violation", evaluations: []store.ListPolicyEvaluationsByJobRow{{Status: "FAILED", HardMandatoryViolations: 1}}, blocked: true},
		{name: "soft violation without override", evaluations: []store.ListPolicyEvaluationsByJobRow{{Status: "FAILED", SoftMandatoryViolations: 1}}, blocked: true},
		{name: "engine failure", evaluations: []store.ListPolicyEvaluationsByJobRow{{Status: "FAILED"}}, blocked: true},
		{name: "passed", evaluations: []store.ListPolicyEvaluationsByJobRow{{Status: "PASSED", PassedRules: 2}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := newJobStub()
			s.jobs[0].Status = "waitingApproval"
			s.evaluations = test.evaluations
			rec := serveJob(t, s, http.MethodPatch, "/organization/"+jobOrg+"/job/7",
				`{"data":{"type":"job","id":"7","attributes":{"status":"approved"}}}`)
			if test.blocked {
				if rec.Code != http.StatusConflict {
					t.Fatalf("status = %d, want 409; body = %s", rec.Code, rec.Body.String())
				}
				if s.jobs[0].Status != "waitingApproval" {
					t.Errorf("job status = %q, want waitingApproval", s.jobs[0].Status)
				}
				return
			}
			if rec.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
			}
		})
	}
}

// Upstream treats an empty attributes member as a no-op, not an error.
func TestJobPatchWithoutStatusChangesNothing(t *testing.T) {
	s := newJobStub()
	rec := serveJob(t, s, http.MethodPatch, "/organization/"+jobOrg+"/job/7",
		`{"data":{"type":"job","id":"7","attributes":{}}}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	if s.jobs[0].Status != "completed" {
		t.Errorf("status = %q, want untouched", s.jobs[0].Status)
	}
}

func TestJobJSONStringList(t *testing.T) {
	cases := []struct {
		name   string
		stored *string
		want   string
	}{
		{"none", nil, ""},
		{"empty column", strPtr(""), ""},
		{"list", strPtr(`["region","count"]`), "region,count"},
		{"broken column", strPtr("region"), ""},
	}
	for _, tc := range cases {
		got := strings.Join(jsonStringList(tc.stored), ",")
		if got != tc.want {
			t.Errorf("%s: names = %q, want %q", tc.name, got, tc.want)
		}
	}
}

const approveBody = `{"data":{"type":"job","id":"7","attributes":{"status":"approved"}}}`

func (s *stubQuerier) ListPolicyEvaluationsByJob(context.Context, int64) ([]store.ListPolicyEvaluationsByJobRow, error) {
	return nil, s.err
}

func approvalStub(role string, flags store.Team) *stubQuerier {
	flags.Name = "approvers"
	flags.OrganizationID = authzOrg
	flags.Role = strPtr(role)
	return &stubQuerier{
		org: store.Organization{ID: authzOrg, Name: "mine"},
		jobs: []store.Job{{
			ID: jobID, OrganizationID: authzOrg, WorkspaceID: authzWS, Status: "waitingApproval",
		}},
		workspaces: []store.Workspace{{ID: authzWS, OrganizationID: authzOrg, Name: "demo"}},
		teams:      []store.Team{flags},
	}
}

func TestJobApprovalNeedsTheApproveRight(t *testing.T) {
	q := approvalStub("plan", store.Team{})
	rec := authzRequest(t, authzAPI(t, q), "approvers", http.MethodPatch,
		"/organization/"+authzOrg+"/job/7", approveBody)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("plan role status = %d, want 403: %s", rec.Code, rec.Body.String())
	}

	q = approvalStub("write", store.Team{})
	rec = authzRequest(t, authzAPI(t, q), "approvers", http.MethodPatch,
		"/organization/"+authzOrg+"/job/7", approveBody)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("write role status = %d, want 204: %s", rec.Code, rec.Body.String())
	}
}

func TestJobApprovalTeamLimitsWhoMayDecide(t *testing.T) {
	team := "platform"
	q := approvalStub("write", store.Team{})
	q.jobs[0].ApprovalTeam = &team

	rec := authzRequest(t, authzAPI(t, q), "approvers", http.MethodPatch,
		"/organization/"+authzOrg+"/job/7", approveBody)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("outside the team status = %d, want 403: %s", rec.Code, rec.Body.String())
	}

	rec = authzRequest(t, authzAPI(t, q), "platform,approvers", http.MethodPatch,
		"/organization/"+authzOrg+"/job/7", approveBody)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("team member status = %d, want 204: %s", rec.Code, rec.Body.String())
	}
}

func TestJobApprovalOfADestroyNeedsTheDestroyRight(t *testing.T) {
	tcl := base64.StdEncoding.EncodeToString([]byte("flow:\n" +
		"  - type: terraformPlanDestroy\n    step: 100\n" +
		"  - type: approval\n    step: 150\n" +
		"  - type: terraformDestroy\n    step: 200\n"))

	q := approvalStub("custom", store.Team{ApproveJob: true})
	q.jobs[0].Tcl = &tcl
	rec := authzRequest(t, authzAPI(t, q), "approvers", http.MethodPatch,
		"/organization/"+authzOrg+"/job/7", approveBody)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("without destroy status = %d, want 403: %s", rec.Code, rec.Body.String())
	}

	q = approvalStub("custom", store.Team{ApproveJob: true, DestroyJob: true})
	q.jobs[0].Tcl = &tcl
	rec = authzRequest(t, authzAPI(t, q), "approvers", http.MethodPatch,
		"/organization/"+authzOrg+"/job/7", approveBody)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("with destroy status = %d, want 204: %s", rec.Code, rec.Body.String())
	}
}
