package executor

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
	"github.com/aminbenmansour/terrakube-go/internal/workloadidentity"
)

type dynamicStore struct {
	store.Querier
	vars    []store.Variable
	org     store.Organization
	project *store.Project
}

func (s *dynamicStore) ListVariablesByWorkspace(context.Context, string) ([]store.Variable, error) {
	return s.vars, nil
}

func (s *dynamicStore) ListGlobalVariablesByOrganization(context.Context, string) ([]store.Globalvar, error) {
	return nil, nil
}

func (s *dynamicStore) GetOrganization(context.Context, string) (store.Organization, error) {
	return s.org, nil
}

func (s *dynamicStore) GetProject(context.Context, string) (store.Project, error) {
	if s.project == nil {
		return store.Project{}, nil
	}
	return *s.project, nil
}

func workloadKey(t *testing.T) (privatePath, publicPath string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey() error = %v", err)
	}
	dir := t.TempDir()
	privatePath = filepath.Join(dir, "private.pem")
	publicPath = filepath.Join(dir, "public.pem")
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("MarshalPKCS8PrivateKey() error = %v", err)
	}
	if err := os.WriteFile(privatePath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	publicDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatalf("MarshalPKIXPublicKey() error = %v", err)
	}
	if err := os.WriteFile(publicPath, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	return privatePath, publicPath
}

func newDynamicExecutor(t *testing.T, st store.Querier, service *workloadidentity.Service, workDir string) (*Executor, store.Job, store.Workspace) {
	t.Helper()
	backend := newMemoryBackend()
	layout := tfstate.NewLayout("local")
	archive := tarGz(t, map[string]string{"main.tf": `resource "terraform_data" "x" {}`})
	ctx := context.Background()
	if err := backend.Put(ctx, layout.Content("cv-1"), strings.NewReader(string(archive)), int64(len(archive)), "application/gzip"); err != nil {
		t.Fatalf("seed configuration: %v", err)
	}
	job := store.Job{
		ID:             42,
		OrganizationID: "org-1",
		WorkspaceID:    "ws-1",
		OverrideSource: ptr("https://host/remote/tfe/v2/configuration-versions/cv-1/terraformContent.tar.gz"),
	}
	ws := store.Workspace{ID: "ws-1", Name: "workspace", ProjectID: ptr("proj-1")}
	e := New(Deps{
		Store:            st,
		Storage:          backend,
		Layout:           layout,
		Logger:           testLogger(),
		PublicURL:        "https://example.invalid",
		WorkDir:          workDir,
		WorkloadIdentity: service,
	})
	return e, job, ws
}

func newWorkloadService(t *testing.T, privatePath, publicPath string) *workloadidentity.Service {
	t.Helper()
	return workloadidentity.New(workloadidentity.Config{
		Hostname:            "terrakube.example.com",
		Kid:                 "kid-1",
		TTL:                 30 * time.Minute,
		PrivateKeyPath:      privatePath,
		PublicKeyPath:       publicPath,
		VaultConnectTimeout: time.Second,
		VaultReadTimeout:    time.Second,
		VaultDeadline:       5 * time.Second,
	}, testLogger())
}

func TestPrepareWorkspaceInjectsDynamicCredentials(t *testing.T) {
	privatePath, publicPath := workloadKey(t)
	st := &dynamicStore{
		org:     store.Organization{ID: "org-1", Name: "org"},
		project: &store.Project{ID: "proj-1", Name: "project"},
		vars: []store.Variable{
			{VariableKey: "ENABLE_DYNAMIC_CREDENTIALS_AZURE", VariableValue: "true", VariableCategory: "ENV"},
			{VariableKey: "WORKLOAD_IDENTITY_AUDIENCE_AZURE", VariableValue: "api://AzureADTokenExchange", VariableCategory: "ENV"},
			{VariableKey: "ENABLE_DYNAMIC_CREDENTIALS_AWS", VariableValue: "true", VariableCategory: "ENV"},
			{VariableKey: "WORKLOAD_IDENTITY_AUDIENCE_AWS", VariableValue: "sts.amazonaws.com", VariableCategory: "ENV"},
			{VariableKey: "WORKLOAD_IDENTITY_ROLE_AWS", VariableValue: "arn:aws:iam::123456789012:role/test", VariableCategory: "ENV"},
			{VariableKey: "ENABLE_DYNAMIC_CREDENTIALS_GCP", VariableValue: "true", VariableCategory: "ENV"},
			{VariableKey: "WORKLOAD_IDENTITY_AUDIENCE_GCP", VariableValue: "//iam.googleapis.com/pool/provider", VariableCategory: "ENV"},
			{VariableKey: "WORKLOAD_IDENTITY_SERVICE_ACCOUNT_EMAIL", VariableValue: "sa@project.iam.gserviceaccount.com", VariableCategory: "ENV"},
		},
	}
	workRoot := t.TempDir()
	e, job, ws := newDynamicExecutor(t, st, newWorkloadService(t, privatePath, publicPath), workRoot)
	prepared, err := e.prepareWorkspace(context.Background(), job, ws, store.Step{ID: "step-1"}, jobflow.Step{})
	if err != nil {
		t.Fatalf("prepareWorkspace() error = %v", err)
	}
	defer func() { _ = os.RemoveAll(prepared.workDir) }()

	azure := environmentValue(prepared.env, "ARM_OIDC_TOKEN")
	if azure == "" {
		t.Fatal("ARM_OIDC_TOKEN is empty")
	}
	claims := decodeJWTClaims(t, azure)
	if claims["terrakube_organization_name"] != "org" ||
		claims["terrakube_workspace_name"] != "workspace" ||
		claims["terrakube_project_name"] != "project" ||
		claims["terrakube_job_id"] != "42" {
		t.Errorf("claims = %v", claims)
	}
	if !contains(prepared.secrets, azure) {
		t.Error("ARM_OIDC_TOKEN is not redacted as a secret")
	}
	if got := environmentValue(prepared.env, "AWS_ROLE_ARN"); got != "arn:aws:iam::123456789012:role/test" {
		t.Errorf("AWS_ROLE_ARN = %q", got)
	}
	awsPath := environmentValue(prepared.env, "AWS_WEB_IDENTITY_TOKEN_FILE")
	if want := filepath.Join(prepared.workDir, "terrakube_config_dynamic_credentials_aws.txt"); awsPath != want {
		t.Errorf("AWS_WEB_IDENTITY_TOKEN_FILE = %q, want %q", awsPath, want)
	}
	if _, err := os.Stat(awsPath); err != nil {
		t.Errorf("AWS token file: %v", err)
	}
	gcpPath := environmentValue(prepared.env, "GOOGLE_APPLICATION_CREDENTIALS")
	if want := filepath.Join(prepared.workDir, "terrakube_config_dynamic_credentials.json"); gcpPath != want {
		t.Errorf("GOOGLE_APPLICATION_CREDENTIALS = %q, want %q", gcpPath, want)
	}
	if _, err := os.Stat(gcpPath); err != nil {
		t.Errorf("GCP config file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(prepared.workDir, "terrakube_dynamic_credentials.json")); err != nil {
		t.Errorf("GCP token file: %v", err)
	}
}

func decodeJWTClaims(t *testing.T, token string) map[string]any {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d parts", len(parts))
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	return claims
}

func TestPrepareWorkspaceFailsWhenVaultLoginIsRejected(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"errors":["permission denied"]}`))
	}))
	defer server.Close()

	privatePath, publicPath := workloadKey(t)
	st := &dynamicStore{
		org: store.Organization{ID: "org-1", Name: "org"},
		vars: []store.Variable{
			{VariableKey: "ENABLE_DYNAMIC_CREDENTIALS_VAULT", VariableValue: "true", VariableCategory: "ENV"},
			{VariableKey: "WORKLOAD_IDENTITY_VAULT_AUDIENCE", VariableValue: "vault.example.com", VariableCategory: "ENV"},
			{VariableKey: "VAULT_ADDR", VariableValue: server.URL, VariableCategory: "ENV"},
			{VariableKey: "WORKLOAD_IDENTITY_VAULT_ROLE", VariableValue: "terrakube-role", VariableCategory: "ENV"},
		},
	}
	workRoot := t.TempDir()
	e, job, ws := newDynamicExecutor(t, st, newWorkloadService(t, privatePath, publicPath), workRoot)
	_, err := e.prepareWorkspace(context.Background(), job, ws, store.Step{ID: "step-1"}, jobflow.Step{})
	if err == nil || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("prepareWorkspace() error = %v, want HTTP 403", err)
	}
	if strings.Contains(err.Error(), "permission denied") {
		t.Errorf("error leaks the Vault response: %v", err)
	}
	entries, readErr := os.ReadDir(workRoot)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(entries) != 0 {
		t.Errorf("workspace was not cleaned up: %v", entries)
	}
}

func TestPrepareWorkspaceWithoutDynamicFlagSkipsCredentials(t *testing.T) {
	privatePath, publicPath := workloadKey(t)
	st := &dynamicStore{
		org:  store.Organization{ID: "org-1", Name: "org"},
		vars: []store.Variable{{VariableKey: "FOO", VariableValue: "bar", VariableCategory: "ENV"}},
	}
	workRoot := t.TempDir()
	e, job, ws := newDynamicExecutor(t, st, newWorkloadService(t, privatePath, publicPath), workRoot)
	prepared, err := e.prepareWorkspace(context.Background(), job, ws, store.Step{ID: "step-1"}, jobflow.Step{})
	if err != nil {
		t.Fatalf("prepareWorkspace() error = %v", err)
	}
	defer func() { _ = os.RemoveAll(prepared.workDir) }()
	if got := environmentValue(prepared.env, "ARM_OIDC_TOKEN"); got != "" {
		t.Errorf("ARM_OIDC_TOKEN = %q, want unset", got)
	}
	if len(prepared.secrets) != 0 {
		t.Errorf("secrets = %v, want none", prepared.secrets)
	}
}
