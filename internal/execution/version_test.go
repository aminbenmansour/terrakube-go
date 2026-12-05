package execution

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type fakeStore struct {
	store.Querier
	job     store.Job
	missing bool
	pinRows int64
	params  store.PinJobResolvedVersionParams
}

func (s *fakeStore) GetJob(context.Context, int64) (store.Job, error) {
	if s.missing {
		return store.Job{}, pgx.ErrNoRows
	}
	return s.job, nil
}

func (s *fakeStore) PinJobResolvedVersion(_ context.Context, arg store.PinJobResolvedVersionParams) (int64, error) {
	s.params = arg
	if s.pinRows == 1 {
		s.job.ResolvedTerraformVersion = arg.ResolvedTerraformVersion
	}
	return s.pinRows, nil
}

// staticVerifier accepts one token and returns a signed-in user.
type staticVerifier struct{ token string }

func (v staticVerifier) Verify(_ context.Context, raw string) (*internalauth.Identity, error) {
	if raw != v.token {
		return nil, errors.New("unknown token")
	}
	return &internalauth.Identity{Email: "user@example.com"}, nil
}

var testSecret = base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))

func executorToken(t *testing.T) string {
	t.Helper()
	token, err := internalauth.Sign(testSecret, internalauth.Claims{Subject: internalauth.SubjectExecutor})
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func versionRequest(t *testing.T, deps Deps, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	validator, err := internalauth.NewValidator(testSecret)
	if err != nil {
		t.Fatalf("validator: %v", err)
	}
	deps.InternalAuth = validator
	handler := NewVersion(deps)
	request := httptest.NewRequest(http.MethodPut, "/organization/org-1/job/7", strings.NewReader(body))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func activeJob() store.Job {
	return store.Job{ID: 7, OrganizationID: "org-1", Status: "running"}
}

func TestPinResolvedVersion(t *testing.T) {
	stub := &fakeStore{job: activeJob(), pinRows: 1}
	recorder := versionRequest(t, Deps{Store: stub}, `{"version":"1.16.5"}`, executorToken(t))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body)
	}
	var response map[string]string
	_ = json.Unmarshal(recorder.Body.Bytes(), &response)
	if response["version"] != "1.16.5" {
		t.Fatalf("response = %v", response)
	}
	if stub.params.ID != 7 || stub.params.OrganizationID != "org-1" ||
		stub.params.ResolvedTerraformVersion == nil || *stub.params.ResolvedTerraformVersion != "1.16.5" {
		t.Fatalf("params = %+v", stub.params)
	}
}

func TestPinResolvedVersionKeepsTheFirstVersion(t *testing.T) {
	existing := "1.9.4"
	stub := &fakeStore{job: activeJob()}
	stub.job.ResolvedTerraformVersion = &existing
	recorder := versionRequest(t, Deps{Store: stub}, `{"version":"1.9.5"}`, executorToken(t))

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body)
	}
	var response map[string]string
	_ = json.Unmarshal(recorder.Body.Bytes(), &response)
	if response["version"] != existing {
		t.Fatalf("response = %v", response)
	}
}

func TestPinResolvedVersionRejectsTerminalJob(t *testing.T) {
	for _, status := range []string{"completed", "nochanges", "cancelled", "UnknownStatus"} {
		job := activeJob()
		job.Status = status
		recorder := versionRequest(t, Deps{Store: &fakeStore{job: job}}, `{"version":"1.16.5"}`, executorToken(t))

		if recorder.Code != http.StatusConflict {
			t.Fatalf("%s: status = %d, body = %s", status, recorder.Code, recorder.Body)
		}
		var response map[string]string
		_ = json.Unmarshal(recorder.Body.Bytes(), &response)
		if response["error"] != "Cannot pin a version on a job that is "+status {
			t.Fatalf("%s: response = %v", status, response)
		}
	}
}

func TestPinResolvedVersionValidatesInput(t *testing.T) {
	for _, body := range []string{`{"version":"latest"}`, `{"version":""}`, `{}`, `not json`} {
		recorder := versionRequest(t, Deps{Store: &fakeStore{job: activeJob()}}, body, executorToken(t))
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d", body, recorder.Code)
		}
	}
}

func TestPinResolvedVersionUnknownOrForeignJob(t *testing.T) {
	recorder := versionRequest(t, Deps{Store: &fakeStore{missing: true}}, `{"version":"1.16.5"}`, executorToken(t))
	if recorder.Code != http.StatusNotFound {
		t.Errorf("missing job status = %d", recorder.Code)
	}

	foreign := activeJob()
	foreign.OrganizationID = "org-2"
	recorder = versionRequest(t, Deps{Store: &fakeStore{job: foreign}}, `{"version":"1.16.5"}`, executorToken(t))
	if recorder.Code != http.StatusNotFound {
		t.Errorf("foreign job status = %d", recorder.Code)
	}
}

func TestPinResolvedVersionRequiresExecutorService(t *testing.T) {
	stepToken, err := internalauth.Sign(testSecret, internalauth.Claims{
		JobID: "7", StepID: "step-1", WorkspaceID: "ws-1",
	})
	if err != nil {
		t.Fatalf("sign step token: %v", err)
	}
	if recorder := versionRequest(t, Deps{Store: &fakeStore{job: activeJob(), pinRows: 1}},
		`{"version":"1.16.5"}`, stepToken); recorder.Code != http.StatusForbidden {
		t.Errorf("step token status = %d", recorder.Code)
	}

	deps := Deps{Store: &fakeStore{job: activeJob()}, Verifiers: []internalauth.Verifier{staticVerifier{token: "user-token"}}}
	if recorder := versionRequest(t, deps, `{"version":"1.16.5"}`, "user-token"); recorder.Code != http.StatusForbidden {
		t.Errorf("user token status = %d", recorder.Code)
	}
	if recorder := versionRequest(t, Deps{Store: &fakeStore{job: activeJob()}}, `{"version":"1.16.5"}`, ""); recorder.Code != http.StatusUnauthorized {
		t.Errorf("missing token status = %d", recorder.Code)
	}
}

func TestCapabilities(t *testing.T) {
	handler := NewCapabilities(Deps{AuthToken: "dev-token"})
	request := httptest.NewRequest(http.MethodGet, "/capabilities", nil)
	request.Header.Set("Authorization", "Bearer dev-token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	body, _ := io.ReadAll(recorder.Body)
	if strings.TrimSpace(string(body)) != `{"jobVariables":true}` {
		t.Fatalf("body = %s", body)
	}

	request = httptest.NewRequest(http.MethodGet, "/capabilities", nil)
	recorder = httptest.NewRecorder()
	NewCapabilities(Deps{AuthToken: "dev-token"}).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d", recorder.Code)
	}
}
