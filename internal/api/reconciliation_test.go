package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/reconciliation"
)

type stubReconciliation struct {
	report     []reconciliation.ReconciliationResult
	reportErr  error
	results    map[int64]reconciliation.ReconciliationResult
	reconErr   error
	reconciled []int64
}

func (s *stubReconciliation) Report(context.Context) ([]reconciliation.ReconciliationResult, error) {
	if s.reportErr != nil {
		return nil, s.reportErr
	}
	return s.report, nil
}

func (s *stubReconciliation) Reconcile(_ context.Context, jobID int64, dryRun bool) (reconciliation.ReconciliationResult, error) {
	if dryRun {
		return reconciliation.ReconciliationResult{}, errors.New("scheduler reconciliation must not reconcile as a dry run")
	}
	s.reconciled = append(s.reconciled, jobID)
	if s.reconErr != nil {
		return reconciliation.ReconciliationResult{}, s.reconErr
	}
	if result, ok := s.results[jobID]; ok {
		return result, nil
	}
	return reconciliation.ReconciliationResult{}, errors.New("missing stub result")
}

const reconciliationPath = "/admin/v1/scheduler/reconciliation"

func reconciliationSecret() string {
	return base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x42}, 32))
}

func newReconciliationRouter(stub *stubReconciliation, authToken string, verifiers ...auth.Verifier) http.Handler {
	deps := Deps{
		Logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		AuthToken:      authToken,
		Verifiers:      verifiers,
		AdminGroup:     "TERRAKUBE_ADMIN",
		Reconciliation: stub,
	}
	validator, err := auth.NewValidator(reconciliationSecret())
	if err != nil {
		panic(err)
	}
	deps.InternalAuth = validator
	root := chi.NewRouter()
	root.Mount(reconciliationPath, NewReconciliation(deps))
	return root
}

func reconciliationRequest(handler http.Handler, method, token, body string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, reconciliationPath, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestReconciliationAccessControl(t *testing.T) {
	secret := reconciliationSecret()
	executor, err := auth.Sign(secret, auth.Claims{Subject: auth.SubjectExecutor})
	if err != nil {
		t.Fatalf("sign executor: %v", err)
	}
	workspaceExecutor, err := auth.Sign(secret, auth.Claims{
		Subject: "TerrakubeInternal (TOKEN)", WorkspaceID: "33333333-3333-4333-8333-333333333333",
	})
	if err != nil {
		t.Fatalf("sign workspace executor: %v", err)
	}
	registry, err := auth.Sign(secret, auth.Claims{Subject: auth.SubjectRegistry})
	if err != nil {
		t.Fatalf("sign registry: %v", err)
	}
	unknownInternal, err := auth.Sign(secret, auth.Claims{Subject: "TerrakubeInternal (TOKEN)"})
	if err != nil {
		t.Fatalf("sign unknown internal: %v", err)
	}

	verifier := stubIdentityVerifier{
		token:    "federated-token",
		identity: auth.Identity{Issuer: "https://token.actions.githubusercontent.com", Groups: []string{"ci-team"}},
	}
	stub := &stubReconciliation{}
	h := newReconciliationRouter(stub, "dev-token", groupVerifier{}, verifier)

	tests := []struct {
		name   string
		method string
		token  string
		want   int
	}{
		{"missing token", http.MethodGet, "", http.StatusUnauthorized},
		{"malformed token", http.MethodGet, "not-a-token", http.StatusUnauthorized},
		{"development token", http.MethodGet, "dev-token", http.StatusOK},
		{"owner group", http.MethodGet, "groups:TERRAKUBE_ADMIN", http.StatusOK},
		{"non-owner group", http.MethodGet, "groups:TERRAKUBE_DEVELOPERS", http.StatusForbidden},
		{"non-owner on apply", http.MethodPost, "groups:TERRAKUBE_DEVELOPERS", http.StatusForbidden},
		{"executor service token", http.MethodGet, executor, http.StatusOK},
		{"workspace executor token", http.MethodGet, workspaceExecutor, http.StatusForbidden},
		{"registry service token", http.MethodGet, registry, http.StatusForbidden},
		{"unknown internal token", http.MethodGet, unknownInternal, http.StatusForbidden},
		{"federated credential team only", http.MethodGet, "federated-token", http.StatusForbidden},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body := ""
			if test.method == http.MethodPost {
				body = `{"confirm":false}`
			}
			rec := reconciliationRequest(h, test.method, test.token, body)
			if rec.Code != test.want {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, test.want, rec.Body.String())
			}
			if test.want != http.StatusOK && test.method == http.MethodPost && len(stub.reconciled) != 0 {
				t.Errorf("denied request reconciled jobs: %v", stub.reconciled)
			}
		})
	}
}

func TestReconciliationAccessControlWhenAuthenticationIsUnconfigured(t *testing.T) {
	h := newReconciliationRouter(&stubReconciliation{}, "")
	rec := reconciliationRequest(h, http.MethodGet, "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body = %s", rec.Code, rec.Body.String())
	}
}

func TestReconciliationReportReturnsPlainJSONArray(t *testing.T) {
	completed := "completed"
	outcome := reconciliation.OutcomeCompleted
	stub := &stubReconciliation{report: []reconciliation.ReconciliationResult{{
		JobID: 755, CurrentStatus: "approved", DerivedOutcome: &outcome,
		TargetStatus: &completed, Disposition: reconciliation.DispositionDryRun,
		Evidence: []reconciliation.StepEvidence{},
	}}}
	h := newReconciliationRouter(stub, "dev-token")

	rec := reconciliationRequest(h, http.MethodGet, "dev-token", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	var results []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("decode report: %v (%s)", err, rec.Body.String())
	}
	if len(results) != 1 || results[0]["jobId"] != float64(755) ||
		results[0]["derivedOutcome"] != "COMPLETED" || results[0]["disposition"] != "DRY_RUN" {
		t.Fatalf("report = %s, want job 755 DRY_RUN COMPLETED", rec.Body.String())
	}
}

func TestReconciliationReportReturnsEmptyArray(t *testing.T) {
	h := newReconciliationRouter(&stubReconciliation{}, "dev-token")
	rec := reconciliationRequest(h, http.MethodGet, "dev-token", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("status = %d body = %q, want 200 []", rec.Code, rec.Body.String())
	}
}

func TestReconciliationReportMapsStoreErrorsTo500(t *testing.T) {
	h := newReconciliationRouter(&stubReconciliation{reportErr: errors.New("boom")}, "dev-token")
	rec := reconciliationRequest(h, http.MethodGet, "dev-token", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
	}
}

func TestReconciliationApplyRequiresConfirm(t *testing.T) {
	stub := &stubReconciliation{}
	h := newReconciliationRouter(stub, "dev-token")
	rec := reconciliationRequest(h, http.MethodPost, "dev-token", `{"confirm":false,"jobIds":[755]}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", rec.Body.String())
	}
	if len(stub.reconciled) != 0 {
		t.Errorf("reconciled = %v, want none", stub.reconciled)
	}
}

func TestReconciliationApplyRunsOnlyDeterministicTargets(t *testing.T) {
	completed := "completed"
	outcomeCompleted := reconciliation.OutcomeCompleted
	outcomeAnomaly := reconciliation.OutcomeAnomaly
	stub := &stubReconciliation{
		report: []reconciliation.ReconciliationResult{
			{
				JobID: 755, CurrentStatus: "approved", DerivedOutcome: &outcomeCompleted,
				TargetStatus: &completed, Disposition: reconciliation.DispositionDryRun,
				Evidence: []reconciliation.StepEvidence{},
			},
			{
				JobID: 756, CurrentStatus: "approved", DerivedOutcome: &outcomeAnomaly,
				Disposition: reconciliation.DispositionHeldAnomaly,
				Evidence:    []reconciliation.StepEvidence{},
			},
		},
		results: map[int64]reconciliation.ReconciliationResult{
			755: {
				JobID: 755, CurrentStatus: "completed", DerivedOutcome: &outcomeCompleted,
				TargetStatus: &completed, Disposition: reconciliation.DispositionApplied,
				Evidence: []reconciliation.StepEvidence{},
			},
		},
	}
	h := newReconciliationRouter(stub, "dev-token")

	rec := reconciliationRequest(h, http.MethodPost, "dev-token", `{"confirm":true,"jobIds":[755,756]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	if len(stub.reconciled) != 1 || stub.reconciled[0] != 755 {
		t.Fatalf("reconciled = %v, want [755]", stub.reconciled)
	}
	var results []reconciliation.ReconciliationResult
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("decode apply: %v (%s)", err, rec.Body.String())
	}
	if len(results) != 1 || results[0].JobID != 755 || results[0].Disposition != reconciliation.DispositionApplied {
		t.Fatalf("results = %+v, want applied job 755", results)
	}
}

func TestReconciliationApplyJobIDFilterSemantics(t *testing.T) {
	completed := "completed"
	outcome := reconciliation.OutcomeCompleted
	report := []reconciliation.ReconciliationResult{
		{JobID: 1, CurrentStatus: "approved", DerivedOutcome: &outcome, TargetStatus: &completed, Evidence: []reconciliation.StepEvidence{}},
		{JobID: 2, CurrentStatus: "approved", DerivedOutcome: &outcome, TargetStatus: &completed, Evidence: []reconciliation.StepEvidence{}},
	}
	results := map[int64]reconciliation.ReconciliationResult{
		1: {JobID: 1, CurrentStatus: "completed", DerivedOutcome: &outcome, TargetStatus: &completed, Disposition: reconciliation.DispositionApplied, Evidence: []reconciliation.StepEvidence{}},
		2: {JobID: 2, CurrentStatus: "completed", DerivedOutcome: &outcome, TargetStatus: &completed, Disposition: reconciliation.DispositionApplied, Evidence: []reconciliation.StepEvidence{}},
	}
	t.Run("absent jobIds applies all deterministic results", func(t *testing.T) {
		stub := &stubReconciliation{report: report, results: results}
		h := newReconciliationRouter(stub, "dev-token")
		rec := reconciliationRequest(h, http.MethodPost, "dev-token", `{"confirm":true}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		if len(stub.reconciled) != 2 {
			t.Fatalf("reconciled = %v, want both jobs", stub.reconciled)
		}
	})
	t.Run("empty jobIds applies none", func(t *testing.T) {
		stub := &stubReconciliation{report: report, results: results}
		h := newReconciliationRouter(stub, "dev-token")
		rec := reconciliationRequest(h, http.MethodPost, "dev-token", `{"confirm":true,"jobIds":[]}`)
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Fatalf("status = %d body = %s, want 200 []", rec.Code, rec.Body.String())
		}
		if len(stub.reconciled) != 0 {
			t.Fatalf("reconciled = %v, want none", stub.reconciled)
		}
	})
}

func TestReconciliationApplyMapsErrorsTo500(t *testing.T) {
	completed := "completed"
	outcome := reconciliation.OutcomeCompleted
	report := []reconciliation.ReconciliationResult{{
		JobID: 1, CurrentStatus: "approved", DerivedOutcome: &outcome,
		TargetStatus: &completed, Evidence: []reconciliation.StepEvidence{},
	}}
	t.Run("report error", func(t *testing.T) {
		stub := &stubReconciliation{reportErr: errors.New("boom")}
		h := newReconciliationRouter(stub, "dev-token")
		rec := reconciliationRequest(h, http.MethodPost, "dev-token", `{"confirm":true}`)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("reconcile error", func(t *testing.T) {
		stub := &stubReconciliation{report: report, reconErr: errors.New("boom")}
		h := newReconciliationRouter(stub, "dev-token")
		rec := reconciliationRequest(h, http.MethodPost, "dev-token", `{"confirm":true}`)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
		}
	})
}

func TestReconciliationApplyRejectsMalformedJSON(t *testing.T) {
	h := newReconciliationRouter(&stubReconciliation{}, "dev-token")
	rec := reconciliationRequest(h, http.MethodPost, "dev-token", `{"confirm":`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
}
