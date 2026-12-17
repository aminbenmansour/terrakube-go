package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

func (s *stubQuerier) ListJobsByWorkspace(_ context.Context, workspaceID string) ([]store.Job, error) {
	if s.err != nil {
		return nil, s.err
	}
	var jobs []store.Job
	for _, job := range s.jobs {
		if job.WorkspaceID == workspaceID && !job.Deleted {
			jobs = append(jobs, job)
		}
	}
	return jobs, nil
}

func (s *stubQuerier) GetStepByJobAndNumber(_ context.Context, arg store.GetStepByJobAndNumberParams) (store.Step, error) {
	if s.err != nil {
		return store.Step{}, s.err
	}
	for _, step := range s.steps {
		if step.JobID == arg.JobID && step.StepNumber == arg.StepNumber {
			return step, nil
		}
	}
	return store.Step{}, pgx.ErrNoRows
}

type policyEvalFixture struct {
	stub    *stubQuerier
	handler http.Handler
	queue   *stubJobQueue
	ws      store.Workspace
	job     store.Job
	backend storage.Backend
	layout  tfstate.Layout
}

func newPolicyEvalFixture(t *testing.T, seedPlan bool) *policyEvalFixture {
	t.Helper()
	backend, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	layout := tfstate.NewLayout("local")
	ws := store.Workspace{
		ID:             authzWS,
		Name:           "demo",
		OrganizationID: authzOrg,
	}
	job := store.Job{
		ID:             42,
		OrganizationID: authzOrg,
		WorkspaceID:    authzWS,
		Status:         "completed",
		Via:            "CLI",
	}
	step := store.Step{ID: "70000000-0000-4000-8000-000000000042", JobID: 42, StepNumber: 100}
	stub := &stubQuerier{
		workspaces: []store.Workspace{ws},
		jobs:       []store.Job{job},
		steps:      []store.Step{step},
	}
	if seedPlan {
		key := layout.PlanJSON(authzOrg, authzWS, "42", step.ID)
		body := `{"format_version":"1.2"}`
		if err := backend.Put(context.Background(), key, strings.NewReader(body), int64(len(body)), "application/json"); err != nil {
			t.Fatalf("seed plan: %v", err)
		}
	}
	queue := &stubJobQueue{}
	handler := NewPolicyEvaluation(Deps{
		Store:     stub,
		Storage:   backend,
		Layout:    layout,
		Queue:     queue,
		Logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
		AuthToken: "dev-token",
	})
	return &policyEvalFixture{stub: stub, handler: handler, queue: queue, ws: ws, job: job, backend: backend, layout: layout}
}

func (f *policyEvalFixture) post(t *testing.T, orgID, wsID string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost,
		"/organization/"+orgID+"/workspace/"+wsID+"/evaluation", nil)
	req.Header.Set("Authorization", "Bearer dev-token")
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

func TestPolicyEvaluationQueuesAgainstArchivedPlan(t *testing.T) {
	f := newPolicyEvalFixture(t, true)
	rec := f.post(t, authzOrg, authzWS)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q", ct)
	}
	var body struct {
		JobID  string `json:"jobId"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.JobID == "" || body.Status != "pending" {
		t.Fatalf("body = %+v", body)
	}
	if len(f.stub.jobs) != 2 {
		t.Fatalf("jobs = %+v", f.stub.jobs)
	}
	created := f.stub.jobs[len(f.stub.jobs)-1]
	if created.Via != "UI" || created.TriggeredByJobID == nil || *created.TriggeredByJobID != 42 {
		t.Fatalf("created job = %+v", created)
	}
	if created.Tcl == nil {
		t.Fatal("created job has no flow")
	}
	decoded, err := base64.StdEncoding.DecodeString(*created.Tcl)
	if err != nil || !strings.Contains(string(decoded), "type: policyEvaluation") {
		t.Fatalf("tcl = %q, err = %v", *created.Tcl, err)
	}
	if len(f.stub.steps) != 2 || f.stub.steps[1].StepNumber != 100 {
		t.Fatalf("steps = %+v", f.stub.steps)
	}
	if len(f.queue.enqueued) != 1 {
		t.Fatalf("enqueued = %+v", f.queue.enqueued)
	}
}

func TestPolicyEvaluationRejectsWithoutSavedPlan(t *testing.T) {
	for name, seed := range map[string]bool{"no archived plan": false} {
		t.Run(name, func(t *testing.T) {
			f := newPolicyEvalFixture(t, seed)
			rec := f.post(t, authzOrg, authzWS)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), "no completed runs with a valid Terraform plan") {
				t.Fatalf("body = %s", rec.Body.String())
			}
		})
	}
}

func TestPolicyEvaluationStatusCodes(t *testing.T) {
	t.Run("invalid UUID", func(t *testing.T) {
		f := newPolicyEvalFixture(t, true)
		rec := f.post(t, "not-a-uuid", authzWS)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})
	t.Run("workspace in another organization", func(t *testing.T) {
		f := newPolicyEvalFixture(t, true)
		rec := f.post(t, authzOther, authzWS)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404: %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("locked workspace", func(t *testing.T) {
		f := newPolicyEvalFixture(t, true)
		f.stub.workspaces[0].Locked = true
		rec := f.post(t, authzOrg, authzWS)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want 409: %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("deleted workspace", func(t *testing.T) {
		f := newPolicyEvalFixture(t, true)
		f.stub.workspaces[0].Deleted = true
		rec := f.post(t, authzOrg, authzWS)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
		}
	})
}
