package tfe

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func (s *stubQuerier) ListPolicyEvaluationsByJob(context.Context, int64) ([]store.ListPolicyEvaluationsByJobRow, error) {
	return s.evaluations, s.evaluationsErr
}

func (s *stubQuerier) GetPolicyEvaluation(context.Context, string) (store.GetPolicyEvaluationRow, error) {
	if s.evaluationErr != nil {
		return store.GetPolicyEvaluationRow{}, s.evaluationErr
	}
	return s.evaluation, nil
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
	row := evaluationRow()
	q := &stubQuerier{
		job:        store.Job{ID: 1, OrganizationID: "org-1", WorkspaceID: "ws-1"},
		workspace:  store.Workspace{ID: "ws-1", OrganizationID: "org-1"},
		evaluation: store.GetPolicyEvaluationRow(row),
	}
	handler := newTestAPI(t, q)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/policy-checks/eval-1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	q.evaluationErr = pgx.ErrNoRows
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/policy-checks/missing", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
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
			evaluations: []store.ListPolicyEvaluationsByJobRow{{ID: "eval-1", JobID: 1, Status: "FAILED", SoftMandatoryViolations: 1}},
			blocked:     true,
		},
		{
			name:        "engine failure",
			evaluations: []store.ListPolicyEvaluationsByJobRow{{ID: "eval-1", JobID: 1, Status: "FAILED"}},
			blocked:     true,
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
