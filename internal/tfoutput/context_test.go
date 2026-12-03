package tfoutput

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func contextHandler(q store.Querier, identity *internalauth.Identity) http.Handler {
	return NewContext(Deps{
		Store:     q,
		AuthToken: "dev-token",
		Verifiers: []internalauth.Verifier{userVerifier{identity: identity}},
	})
}

func getContext(t *testing.T, handler http.Handler, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	handler.ServeHTTP(rec, req)
	return rec
}

func TestContextReturnsStoredPolicyEvaluation(t *testing.T) {
	q := &stubQuerier{
		job: store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"},
		evaluations: []store.ListPolicyEvaluationsByJobRow{{
			JobID:                   7,
			StepID:                  "plan-step",
			Status:                  "FAILED",
			PassedRules:             3,
			WarningRules:            1,
			SoftMandatoryViolations: 2,
			HardMandatoryViolations: 4,
			ShadowHardViolations:    5,
			ShadowSoftViolations:    6,
		}},
	}
	rec := getContext(t, contextHandler(q, nil), "/7", "dev-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("content type = %q", got)
	}
	var body jobContextResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	evaluation := body.PolicyEvaluation
	if evaluation == nil {
		t.Fatal("policyEvaluation missing")
	}
	if evaluation.JobID != 7 || evaluation.StepID != "plan-step" || evaluation.Status != "FAILED" {
		t.Errorf("evaluation identity = %+v", evaluation)
	}
	if evaluation.PassedRules != 3 || evaluation.WarningRules != 1 ||
		evaluation.SoftMandatoryViolations != 2 || evaluation.HardMandatoryViolations != 4 ||
		evaluation.ShadowHardViolations != 5 || evaluation.ShadowSoftViolations != 6 {
		t.Errorf("evaluation counts = %+v", evaluation)
	}
}

func TestContextWithoutEvaluationIsPending(t *testing.T) {
	q := &stubQuerier{job: store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"}}
	rec := getContext(t, contextHandler(q, nil), "/7", "dev-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body jobContextResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.PolicyEvaluation != nil {
		t.Errorf("policyEvaluation = %+v, want nil", body.PolicyEvaluation)
	}
	if body.StructuredOutputStatus == nil || body.StructuredOutputStatus.State != "PENDING" {
		t.Errorf("structuredOutputStatus = %+v, want PENDING", body.StructuredOutputStatus)
	}
}

func TestContextUnknownJobIsNotFound(t *testing.T) {
	q := &stubQuerier{job: store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"}}
	for _, path := range []string{"/8", "/not-a-number"} {
		rec := getContext(t, contextHandler(q, nil), path, "dev-token")
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s status = %d, want 404", path, rec.Code)
		}
	}
}

func TestContextRejectsUserOutsideOrganization(t *testing.T) {
	q := &stubQuerier{
		job: store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"},
	}
	identity := &internalauth.Identity{Groups: []string{"terrakube-viewers"}}
	rec := getContext(t, contextHandler(q, identity), "/7", "user-token")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestInternalMayRead(t *testing.T) {
	job := store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"}
	executor := &internalauth.Claims{
		RegisteredClaims: jwt.RegisteredClaims{Issuer: internalauth.Issuer, Subject: internalauth.SubjectExecutor},
	}
	if !internalMayRead(executor, job) {
		t.Error("executor service token should read any job")
	}
	runner := &internalauth.Claims{
		RegisteredClaims: jwt.RegisteredClaims{Issuer: internalauth.Issuer},
		OrganizationID:   "org-1",
		WorkspaceID:      "ws-1",
		JobID:            "7",
	}
	if !internalMayRead(runner, job) {
		t.Error("workspace executor token should read its own job")
	}
	other := *runner
	other.JobID = "8"
	if internalMayRead(&other, job) {
		t.Error("workspace executor token should not read another job")
	}
	registry := &internalauth.Claims{
		RegisteredClaims: jwt.RegisteredClaims{Issuer: internalauth.Issuer, Subject: internalauth.SubjectRegistry},
	}
	if internalMayRead(registry, job) {
		t.Error("registry token should not read job context")
	}
}

func TestContextRequiresAuthentication(t *testing.T) {
	q := &stubQuerier{job: store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1"}}
	rec := getContext(t, contextHandler(q, nil), "/7", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
