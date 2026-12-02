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
	rows := make([]store.ListPolicyEvaluationsByJobRow, len(s.evaluations))
	copy(rows, s.evaluations)
	if s.override != nil {
		for i := range rows {
			rows[i].OverrideID = &s.override.ID
		}
	}
	return rows, s.evaluationsErr
}

func (s *stubQuerier) GetPolicyEvaluation(_ context.Context, id string) (store.GetPolicyEvaluationRow, error) {
	if s.evaluationErr != nil {
		return store.GetPolicyEvaluationRow{}, s.evaluationErr
	}
	row := s.evaluation
	if id != "" {
		row.ID = id
	}
	if s.override != nil {
		row.OverrideID = &s.override.ID
	}
	return row, nil
}

func (s *stubQuerier) ListPolicySetsByOrganization(context.Context, string) ([]store.PolicySet, error) {
	return s.policySets, s.policySetsErr
}

func (s *stubQuerier) CreatePolicyOverride(_ context.Context, arg store.CreatePolicyOverrideParams) (store.PolicyOverride, error) {
	if s.overrideErr != nil {
		return store.PolicyOverride{}, s.overrideErr
	}
	s.createdOverride = &arg
	s.override = &store.PolicyOverride{
		ID:            arg.ID,
		EvaluationID:  arg.EvaluationID,
		OverriddenBy:  arg.OverriddenBy,
		OverriddenAt:  pgtype.Timestamptz{Time: time.Now(), Valid: true},
		Justification: arg.Justification,
	}
	return *s.override, nil
}

func (s *stubQuerier) GetPolicyOverrideByEvaluation(context.Context, string) (store.PolicyOverride, error) {
	if s.override == nil {
		return store.PolicyOverride{}, pgx.ErrNoRows
	}
	return *s.override, nil
}

func (s *stubQuerier) SetPolicyEvaluationStatus(_ context.Context, arg store.SetPolicyEvaluationStatusParams) (store.PolicyEvaluation, error) {
	s.evaluationStatus = &arg
	return store.PolicyEvaluation{ID: arg.ID, Status: arg.Status}, nil
}

func (s *stubQuerier) UpdateWorkspacePolicyCompliance(_ context.Context, arg store.UpdateWorkspacePolicyComplianceParams) error {
	s.compliance = &arg
	return nil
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
	r.Get("/policy-checks/{checkID}/output", a.getPolicyCheckOutput)
	r.Post("/policy-checks/{checkID}/actions/override", a.overridePolicyCheck)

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
		evaluation: store.GetPolicyEvaluationRow(softEvaluationRow()),
		override: &store.PolicyOverride{
			ID:            "override-1",
			EvaluationID:  "eval-1",
			OverriddenBy:  "ops@example.com",
			Justification: "temporary exception",
		},
	}
	a := policyTestAPI(q)

	rec := servePolicy(a, http.MethodGet, "/policy-checks/eval-1?include=override", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var doc struct {
		Data struct {
			ID            string                     `json:"id"`
			Relationships map[string]json.RawMessage `json:"relationships"`
		} `json:"data"`
		Included []struct {
			Type       string         `json:"type"`
			ID         string         `json:"id"`
			Attributes map[string]any `json:"attributes"`
		} `json:"included"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if doc.Data.ID != "eval-1" {
		t.Fatalf("id = %q", doc.Data.ID)
	}
	if _, ok := doc.Data.Relationships["override"]; !ok {
		t.Fatal("the policy check has no override relationship")
	}
	if len(doc.Included) != 1 || doc.Included[0].Type != "policy-overrides" {
		t.Fatalf("included = %+v", doc.Included)
	}
	if got := doc.Included[0].Attributes["overriddenBy"]; got != "ops@example.com" {
		t.Fatalf("overriddenBy = %v", got)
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

func TestOverridePolicyCheck(t *testing.T) {
	tests := []struct {
		name        string
		row         store.ListPolicyEvaluationsByJobRow
		identity    *internalauth.Identity
		policySets  []store.PolicySet
		orgs        []string
		teams       []store.Team
		wantStatus  int
		wantCreated bool
		wantComply  string
	}{
		{
			name:       "hard violations cannot be overridden",
			row:        evaluationRow(),
			identity:   &internalauth.Identity{Email: "ops@example.com"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "a passing check has nothing to override",
			row:        store.ListPolicyEvaluationsByJobRow{ID: "eval-1", JobID: 1, Status: "PASSED", PassedRules: 1},
			identity:   &internalauth.Identity{Email: "ops@example.com"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "a caller without a token is refused",
			row:        softEvaluationRow(),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "an unrelated user is refused",
			row:        softEvaluationRow(),
			identity:   &internalauth.Identity{Email: "outsider@example.com", Groups: []string{"other-team"}},
			orgs:       []string{"org-1"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:        "a member of the override team may override",
			row:         softEvaluationRow(),
			identity:    &internalauth.Identity{Email: "ops@example.com", Groups: []string{"policy-approvers"}},
			policySets:  []store.PolicySet{{ID: "set-1", OverrideTeam: stringPtr("policy-approvers")}},
			wantStatus:  http.StatusOK,
			wantCreated: true,
			wantComply:  "COMPLIANT",
		},
		{
			name:        "a team that manages the workspace may override",
			row:         softEvaluationRow(),
			identity:    &internalauth.Identity{Email: "admin@example.com", Groups: []string{"org-admins"}},
			orgs:        []string{"org-1"},
			teams:       []store.Team{{Name: "org-admins", Role: stringPtr("write"), OrganizationID: "org-1"}},
			wantStatus:  http.StatusOK,
			wantCreated: true,
			wantComply:  "COMPLIANT",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			q := &stubQuerier{
				job:                 store.Job{ID: 1, OrganizationID: "org-1", WorkspaceID: "ws-1"},
				workspace:           store.Workspace{ID: "ws-1", OrganizationID: "org-1"},
				evaluation:          store.GetPolicyEvaluationRow(test.row),
				evaluations:         []store.ListPolicyEvaluationsByJobRow{test.row},
				policySets:          test.policySets,
				memberOrganizations: test.orgs,
				teams:               test.teams,
			}
			a := policyTestAPI(q)
			rec := servePolicy(a, http.MethodPost, "/policy-checks/eval-1/actions/override",
				`{"justification":"planned migration"}`, test.identity)

			if rec.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, test.wantStatus, rec.Body.String())
			}
			if !test.wantCreated {
				if q.createdOverride != nil {
					t.Fatalf("an override was recorded: %+v", q.createdOverride)
				}
				return
			}
			if q.createdOverride == nil {
				t.Fatal("no override was recorded")
			}
			if q.createdOverride.OverriddenBy != test.identity.Email || q.createdOverride.Justification != "planned migration" {
				t.Fatalf("override = %+v", q.createdOverride)
			}
			if q.evaluationStatus == nil || q.evaluationStatus.Status != "PASSED" {
				t.Fatalf("evaluation status = %+v, want PASSED", q.evaluationStatus)
			}
			if q.compliance == nil || q.compliance.PolicyComplianceStatus != test.wantComply {
				t.Fatalf("compliance = %+v, want %s", q.compliance, test.wantComply)
			}
			if q.compliance.ID != "ws-1" {
				t.Fatalf("compliance updated workspace %q, want ws-1", q.compliance.ID)
			}
		})
	}
}

func TestOverridePolicyCheckIsIdempotent(t *testing.T) {
	q := &stubQuerier{
		job:        store.Job{ID: 1, OrganizationID: "org-1", WorkspaceID: "ws-1"},
		workspace:  store.Workspace{ID: "ws-1", OrganizationID: "org-1"},
		evaluation: store.GetPolicyEvaluationRow(softEvaluationRow()),
		policySets: []store.PolicySet{{ID: "set-1", OverrideTeam: stringPtr("policy-approvers")}},
		override: &store.PolicyOverride{
			ID:           "override-1",
			EvaluationID: "eval-1",
			OverriddenBy: "ops@example.com",
		},
	}
	a := policyTestAPI(q)
	identity := &internalauth.Identity{Email: "ops@example.com", Groups: []string{"policy-approvers"}}

	rec := servePolicy(a, http.MethodPost, "/policy-checks/eval-1/actions/override", `{}`, identity)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if q.createdOverride != nil {
		t.Fatal("a second override was recorded")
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

// TestOverrideLetsTheRunBeApproved walks the whole flow the UI sends: override
// the failed check, then approve the run.
func TestOverrideLetsTheRunBeApproved(t *testing.T) {
	q := &stubQuerier{
		job:         store.Job{ID: 1, OrganizationID: "org-1", WorkspaceID: "ws-1", Status: "waitingApproval"},
		workspace:   store.Workspace{ID: "ws-1", OrganizationID: "org-1"},
		evaluation:  store.GetPolicyEvaluationRow(softEvaluationRow()),
		evaluations: []store.ListPolicyEvaluationsByJobRow{softEvaluationRow()},
		policySets:  []store.PolicySet{{ID: "set-1", OverrideTeam: stringPtr("policy-approvers")}},
	}
	a := policyTestAPI(q)
	approver := &internalauth.Identity{Email: "ops@example.com", Groups: []string{"policy-approvers"}}

	rec := servePolicy(a, http.MethodPost, "/policy-checks/eval-1/actions/override", `{"justification":"planned migration"}`, approver)
	if rec.Code != http.StatusOK {
		t.Fatalf("override status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	apply := chi.NewRouter()
	apply.Post("/runs/{runID}/actions/apply", a.applyRun)
	req := httptest.NewRequest(http.MethodPost, "/runs/1/actions/apply", nil)
	rec = httptest.NewRecorder()
	apply.ServeHTTP(rec, req)
	if rec.Code == http.StatusConflict {
		t.Fatalf("the run is still blocked after the override: %s", rec.Body.String())
	}
}

func TestPolicyCheckOutput(t *testing.T) {
	tests := []struct {
		name     string
		row      store.ListPolicyEvaluationsByJobRow
		override *store.PolicyOverride
		want     []string
	}{
		{
			name: "a soft violation asks for an override",
			row:  softEvaluationRow(),
			want: []string{"[WARNING]  1 soft mandatory violation", "Overall Status: REQUIRES OVERRIDE APPROVAL"},
		},
		{
			name:     "an overridden check shows the actor and reason",
			row:      softEvaluationRow(),
			override: &store.PolicyOverride{ID: "override-1", EvaluationID: "eval-1", OverriddenBy: "ops@example.com", Justification: "planned migration"},
			want:     []string{"[OVERRIDDEN] 1 soft mandatory violation(s) overridden by ops@example.com", "Justification: planned migration", "Overall Status: OVERRIDDEN (Approved)"},
		},
		{
			name: "a hard violation halts",
			row:  evaluationRow(),
			want: []string{"[FAILED]   1 hard mandatory violation", "Overall Status: FAILED (Execution Halted)"},
		},
		{
			name: "a passing check passes",
			row:  store.ListPolicyEvaluationsByJobRow{ID: "eval-1", JobID: 1, Status: "PASSED", PassedRules: 4},
			want: []string{"[PASSED]   4 policy rule(s) passed", "Overall Status: PASSED"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			q := &stubQuerier{
				job:        store.Job{ID: 1, OrganizationID: "org-1", WorkspaceID: "ws-1"},
				workspace:  store.Workspace{ID: "ws-1", OrganizationID: "org-1"},
				evaluation: store.GetPolicyEvaluationRow(test.row),
				override:   test.override,
			}
			rec := servePolicy(policyTestAPI(q), http.MethodGet, "/policy-checks/eval-1/output", "", nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); got != "text/plain" {
				t.Fatalf("content type = %q, want text/plain", got)
			}
			for _, want := range test.want {
				if !strings.Contains(rec.Body.String(), want) {
					t.Fatalf("output %q does not contain %q", rec.Body.String(), want)
				}
			}
		})
	}

	q := &stubQuerier{evaluationErr: pgx.ErrNoRows}
	rec := servePolicy(policyTestAPI(q), http.MethodGet, "/policy-checks/missing/output", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Policy evaluation not found.") {
		t.Fatalf("missing check = %d %q, want 200 with the not-found message", rec.Code, rec.Body.String())
	}

	q = &stubQuerier{
		job:        store.Job{ID: 1, OrganizationID: "org-1", WorkspaceID: "ws-1"},
		workspace:  store.Workspace{ID: "ws-1", OrganizationID: "org-1"},
		evaluation: store.GetPolicyEvaluationRow(softEvaluationRow()),
	}
	outsider := &internalauth.Identity{Email: "outsider@example.com", Groups: []string{"other-team"}}
	if rec := servePolicy(policyTestAPI(q), http.MethodGet, "/policy-checks/eval-1/output", "", outsider); rec.Code != http.StatusForbidden {
		t.Fatalf("outsider status = %d, want 403", rec.Code)
	}
}
