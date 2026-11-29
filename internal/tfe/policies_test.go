package tfe

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func (s *stubQuerier) ListPolicyEvaluationsByJob(context.Context, int64) ([]store.ListPolicyEvaluationsByJobRow, error) {
	return s.evaluations, s.evaluationsErr
}

func (s *stubQuerier) GetPolicyEvaluation(_ context.Context, id string) (store.GetPolicyEvaluationRow, error) {
	if s.evaluationErr != nil {
		return store.GetPolicyEvaluationRow{}, s.evaluationErr
	}
	row := s.evaluation
	if id != "" {
		row.ID = id
	}
	return row, nil
}

func (s *stubQuerier) ListOrganizationIDsByGroupNames(context.Context, []string) ([]string, error) {
	return s.memberOrganizations, nil
}

func (s *stubQuerier) ListTeamsByOrganizationAndNames(context.Context, store.ListTeamsByOrganizationAndNamesParams) ([]store.Team, error) {
	return s.teams, nil
}

func (s *stubQuerier) ListAccessByWorkspaceAndNames(context.Context, store.ListAccessByWorkspaceAndNamesParams) ([]store.Access, error) {
	return s.accessRows, nil
}

func (s *stubQuerier) ListProjectAccessByProjectAndNames(context.Context, store.ListProjectAccessByProjectAndNamesParams) ([]store.ProjectAccess, error) {
	return nil, nil
}

func evaluationRow() store.ListPolicyEvaluationsByJobRow {
	return store.ListPolicyEvaluationsByJobRow{
		ID:                      "eval-1",
		JobID:                   1,
		StepID:                  "step-1",
		Status:                  "FAILED",
		PassedRules:             2,
		HardMandatoryViolations: 1,
		CreatedDate:             pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
}

func softEvaluationRow() store.ListPolicyEvaluationsByJobRow {
	return store.ListPolicyEvaluationsByJobRow{
		ID:                      "eval-1",
		JobID:                   1,
		StepID:                  "step-1",
		Status:                  "WAITING_APPROVAL",
		SoftMandatoryViolations: 1,
		CreatedDate:             pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
}

func policyTestAPI(q store.Querier) *API {
	return &API{deps: Deps{Store: q, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}}
}

// servePolicy calls one policy handler with the given caller attached, the way
// the authenticated router would.
func servePolicy(a *API, method, path, body string, identity *internalauth.Identity) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Get("/runs/{runID}/policy-checks", a.getRunPolicyChecks)
	r.Get("/policy-checks/{checkID}", a.getPolicyCheck)

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if identity != nil {
		req = req.WithContext(internalauth.WithIdentity(req.Context(), identity))
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRunPolicyChecks(t *testing.T) {
	q := &stubQuerier{
		job:         store.Job{ID: 1, OrganizationID: "org-1", WorkspaceID: "ws-1", Status: "waitingApproval"},
		workspace:   store.Workspace{ID: "ws-1", OrganizationID: "org-1"},
		evaluations: []store.ListPolicyEvaluationsByJobRow{evaluationRow()},
	}
	handler := newTestAPI(t, q)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/runs/1/policy-checks", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var doc struct {
		Data []struct {
			Type       string         `json:"type"`
			ID         string         `json:"id"`
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(doc.Data) != 1 || doc.Data[0].ID != "eval-1" || doc.Data[0].Type != "policy-checks" {
		t.Fatalf("data = %+v", doc.Data)
	}
	if status := doc.Data[0].Attributes["status"]; status != "hard_failed" {
		t.Fatalf("status = %v, want hard_failed", status)
	}
}

func TestGetPolicyCheck(t *testing.T) {
	q := &stubQuerier{
		job:        store.Job{ID: 1, OrganizationID: "org-1", WorkspaceID: "ws-1"},
		workspace:  store.Workspace{ID: "ws-1", OrganizationID: "org-1"},
		evaluation: store.GetPolicyEvaluationRow(evaluationRow()),
	}
	a := policyTestAPI(q)

	rec := servePolicy(a, http.MethodGet, "/policy-checks/eval-1", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var doc struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if doc.Data.ID != "eval-1" {
		t.Fatalf("id = %q", doc.Data.ID)
	}

	q.evaluationErr = pgx.ErrNoRows
	rec = servePolicy(a, http.MethodGet, "/policy-checks/missing", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestPolicyCheckReadRequiresMembership(t *testing.T) {
	q := &stubQuerier{
		job:        store.Job{ID: 1, OrganizationID: "org-1", WorkspaceID: "ws-1"},
		workspace:  store.Workspace{ID: "ws-1", OrganizationID: "org-1"},
		evaluation: store.GetPolicyEvaluationRow(softEvaluationRow()),
	}
	a := policyTestAPI(q)

	outsider := &internalauth.Identity{Email: "outsider@example.com", Groups: []string{"other-team"}}
	if rec := servePolicy(a, http.MethodGet, "/policy-checks/eval-1", "", outsider); rec.Code != http.StatusForbidden {
		t.Fatalf("outsider status = %d, want 403: %s", rec.Code, rec.Body.String())
	}

	q.memberOrganizations = []string{"org-1"}
	member := &internalauth.Identity{Email: "member@example.com", Groups: []string{"org-team"}}
	if rec := servePolicy(a, http.MethodGet, "/policy-checks/eval-1", "", member); rec.Code != http.StatusOK {
		t.Fatalf("member status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}

func TestApplyRunBlockedByPolicy(t *testing.T) {
	tests := []struct {
		name        string
		evaluations []store.ListPolicyEvaluationsByJobRow
		blocked     bool
	}{
		{name: "hard violation", evaluations: []store.ListPolicyEvaluationsByJobRow{evaluationRow()}, blocked: true},
		{
			name:        "soft violation without override",
			evaluations: []store.ListPolicyEvaluationsByJobRow{softEvaluationRow()},
			blocked:     true,
		},
		{
			name:        "engine failure",
			evaluations: []store.ListPolicyEvaluationsByJobRow{{ID: "eval-1", JobID: 1, Status: "FAILED"}},
			blocked:     true,
		},
		{
			name: "overridden soft violation",
			evaluations: []store.ListPolicyEvaluationsByJobRow{{
				ID:                      "eval-1",
				JobID:                   1,
				Status:                  "PASSED",
				SoftMandatoryViolations: 1,
				OverrideID:              stringPtr("override-1"),
			}},
		},
		{name: "passed", evaluations: []store.ListPolicyEvaluationsByJobRow{{ID: "eval-1", JobID: 1, Status: "PASSED", PassedRules: 3}}},
		{name: "no policies", evaluations: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			q := &stubQuerier{
				job:         store.Job{ID: 1, OrganizationID: "org-1", WorkspaceID: "ws-1", Status: "waitingApproval"},
				workspace:   store.Workspace{ID: "ws-1", OrganizationID: "org-1"},
				evaluations: test.evaluations,
			}
			handler := newTestAPI(t, q)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/runs/1/actions/apply", nil))

			if test.blocked {
				if rec.Code != http.StatusConflict {
					t.Fatalf("status = %d, want 409: %s", rec.Code, rec.Body.String())
				}
				if q.updatedJob != nil {
					t.Fatalf("job was approved despite the policy block: %+v", q.updatedJob)
				}
				return
			}
			if rec.Code == http.StatusConflict {
				t.Fatalf("run was blocked without a blocking policy: %s", rec.Body.String())
			}
		})
	}
}
