package executor

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

type workspaceAuthStore struct {
	store.Querier
	vcs     map[string]store.Vc
	ssh     map[string]store.Ssh
	vars    []store.Variable
	globals []store.Globalvar
}

func (s *workspaceAuthStore) GetVCS(_ context.Context, id string) (store.Vc, error) {
	row, ok := s.vcs[id]
	if !ok {
		return store.Vc{}, errors.New("vcs not found")
	}
	return row, nil
}

func (s *workspaceAuthStore) GetSSHKey(_ context.Context, id string) (store.Ssh, error) {
	row, ok := s.ssh[id]
	if !ok {
		return store.Ssh{}, errors.New("ssh key not found")
	}
	return row, nil
}

func (s *workspaceAuthStore) ListVariablesByWorkspace(context.Context, string) ([]store.Variable, error) {
	return s.vars, nil
}

func (s *workspaceAuthStore) ListGlobalVariablesByOrganization(_ context.Context, orgID string) ([]store.Globalvar, error) {
	var out []store.Globalvar
	for _, variable := range s.globals {
		if variable.OrganizationID == orgID {
			out = append(out, variable)
		}
	}
	return out, nil
}

func testPrivateKey(kind, body string) string {
	return "-----BEGIN " + kind + " PRIVATE KEY-----\n" + body
}

func TestVCSAuthHeaderMappings(t *testing.T) {
	cases := []struct {
		name, kind, connectionType, user, password string
	}{
		{"github oauth", "GITHUB", "OAUTH", "tok", ""},
		{"github standalone", "GITHUB", "STANDALONE", "x-access-token", "tok"},
		{"gitlab", "GITLAB", "OAUTH", "oauth2", "tok"},
		{"bitbucket", "BITBUCKET", "STANDALONE", "x-token-auth", "tok"},
		{"azure devops", "AZURE_DEVOPS", "STANDALONE", "dummy", "tok"},
		{"azure managed identity", "AZURE_SP_MI", "STANDALONE", "dummy", "tok"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte(tc.user+":"+tc.password))
			if got := vcsAuthHeader(tc.kind, tc.connectionType, "tok"); got != want {
				t.Errorf("header = %q, want %q", got, want)
			}
		})
	}
	for _, tc := range []struct{ kind, connectionType, token string }{
		{"PUBLIC", "STANDALONE", "tok"},
		{"", "", "tok"},
		{"GITHUB", "OAUTH", ""},
	} {
		if got := vcsAuthHeader(tc.kind, tc.connectionType, tc.token); got != "" {
			t.Errorf("vcsAuthHeader(%q, %q, %q) = %q, want no header", tc.kind, tc.connectionType, tc.token, got)
		}
	}
}

func TestWriteSSHKeyFilePicksFileNameAndProtectsIt(t *testing.T) {
	st := &workspaceAuthStore{ssh: map[string]store.Ssh{
		"rsa":   {ID: "rsa", PrivateKey: ptr(testPrivateKey("RSA", "abc"))},
		"ed":    {ID: "ed", PrivateKey: ptr(testPrivateKey("OPENSSH", "xyz"))},
		"empty": {ID: "empty", PrivateKey: ptr("   ")},
	}}
	e := New(Deps{Store: st, Logger: testLogger()})
	workDir := t.TempDir()

	rsaPath, err := e.writeSSHKeyFile(context.Background(), "rsa", workDir, workspaceSSHDir)
	if err != nil {
		t.Fatalf("write RSA key: %v", err)
	}
	if rsaPath != filepath.Join(workDir, ".ssh", "id_rsa") {
		t.Errorf("RSA key path = %q", rsaPath)
	}
	data, err := os.ReadFile(rsaPath)
	if err != nil {
		t.Fatalf("read RSA key: %v", err)
	}
	if string(data) != testPrivateKey("RSA", "abc")+"\n" {
		t.Errorf("RSA key content = %q", data)
	}
	info, err := os.Stat(rsaPath)
	if err != nil {
		t.Fatalf("stat RSA key: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("RSA key mode = %v, want 0600", info.Mode().Perm())
	}

	edPath, err := e.writeSSHKeyFile(context.Background(), "ed", workDir, moduleSSHDir)
	if err != nil {
		t.Fatalf("write ed25519 key: %v", err)
	}
	if edPath != filepath.Join(workDir, ".sshModule", "id_ed25519") {
		t.Errorf("ed25519 key path = %q", edPath)
	}

	if _, err := e.writeSSHKeyFile(context.Background(), "empty", workDir, workspaceSSHDir); err == nil ||
		!strings.Contains(err.Error(), "no private key") {
		t.Errorf("empty key error = %v, want no private key", err)
	}
}

func TestWorkspaceCloneEnvAuthenticatesTheRepository(t *testing.T) {
	ctx := context.Background()
	e := New(Deps{
		Logger: testLogger(),
		Store: &workspaceAuthStore{vcs: map[string]store.Vc{
			"vcs-token":  {ID: "vcs-token", VcsType: "GITHUB", ConnectionType: ptr("OAUTH"), AccessToken: ptr("secret")},
			"vcs-public": {ID: "vcs-public", VcsType: "PUBLIC"},
		}},
	})

	tokenEnv, err := e.workspaceCloneEnv(ctx,
		store.Workspace{VcsID: ptr("vcs-token")}, gitEnv(), "", "https://example.test/org/repo.git")
	if err != nil {
		t.Fatalf("token clone env: %v", err)
	}
	wantHeader := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("secret:"))
	if got := environmentValue(tokenEnv, "GIT_CONFIG_VALUE_0"); got != wantHeader {
		t.Errorf("GIT_CONFIG_VALUE_0 = %q, want %q", got, wantHeader)
	}
	if got := environmentValue(tokenEnv, "GIT_CONFIG_KEY_0"); got != "http.extraHeader" {
		t.Errorf("GIT_CONFIG_KEY_0 = %q", got)
	}

	sshKey := filepath.Join(t.TempDir(), "id_rsa")
	sshEnv, err := e.workspaceCloneEnv(ctx, store.Workspace{SshID: ptr("ssh-1")}, gitEnv(), sshKey, "git@example.test:org/repo.git")
	if err != nil {
		t.Fatalf("ssh clone env: %v", err)
	}
	command := environmentValue(sshEnv, "GIT_SSH_COMMAND")
	for _, want := range []string{"-i '" + sshKey + "'", "IdentitiesOnly=yes", "PreferredAuthentications=publickey", "BatchMode=yes"} {
		if !strings.Contains(command, want) {
			t.Errorf("GIT_SSH_COMMAND = %q, want %q", command, want)
		}
	}

	publicEnv, err := e.workspaceCloneEnv(ctx,
		store.Workspace{VcsID: ptr("vcs-public")}, gitEnv(), "", "https://example.test/org/repo.git")
	if err != nil {
		t.Fatalf("public clone env: %v", err)
	}
	if environmentValue(publicEnv, "GIT_CONFIG_VALUE_0") != "" || environmentValue(publicEnv, "GIT_SSH_COMMAND") != "" {
		t.Errorf("public clone environment carries credentials: %v", publicEnv)
	}
}

func TestWorkspaceCloneEnvMintsGitHubAppToken(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	privateKey := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			t.Errorf("%s %s has no App JWT", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/acme/network/installation":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 7})
		case r.Method == http.MethodPost && r.URL.Path == "/app/installations/7/access_tokens":
			_ = json.NewEncoder(w).Encode(map[string]string{"token": "ghs_install"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	e := New(Deps{
		Logger:        testLogger(),
		VCSAllowLocal: true,
		Store: &workspaceAuthStore{vcs: map[string]store.Vc{
			"vcs-app": {
				ID: "vcs-app", VcsType: "GITHUB", ConnectionType: ptr("STANDALONE"),
				ClientID: ptr("42"), ApiUrl: ptr(server.URL), PrivateKey: &privateKey,
			},
		}},
	})
	env, err := e.workspaceCloneEnv(context.Background(),
		store.Workspace{VcsID: ptr("vcs-app")}, gitEnv(), "", "https://github.example.test/acme/network.git")
	if err != nil {
		t.Fatalf("workspaceCloneEnv() = %v", err)
	}
	want := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("x-access-token:ghs_install"))
	if got := environmentValue(env, "GIT_CONFIG_VALUE_0"); got != want {
		t.Errorf("GIT_CONFIG_VALUE_0 = %q, want %q", got, want)
	}
}

func TestPrepareWorkspaceClonesWithWorkspaceSSHKey(t *testing.T) {
	requireGit(t)
	repo := initGitRepo(t, "main.tf", `resource "terraform_data" "x" {}`)
	st := &workspaceAuthStore{ssh: map[string]store.Ssh{
		"ws-ssh": {ID: "ws-ssh", PrivateKey: ptr(testPrivateKey("RSA", "WS"))},
	}}
	e := New(Deps{Store: st, Logger: testLogger(), WorkDir: t.TempDir()})
	job := store.Job{ID: 8, OrganizationID: "org-1", WorkspaceID: "ws-1"}
	ws := store.Workspace{ID: "ws-1", Source: ptr(repo), Branch: ptr("main"), SshID: ptr("ws-ssh")}

	prepared, err := e.prepareWorkspace(context.Background(), job, ws, store.Step{ID: "step-1"}, jobflow.Step{})
	if err != nil {
		t.Fatalf("prepareWorkspace: %v", err)
	}
	defer os.RemoveAll(prepared.workDir)

	if _, err := os.Stat(filepath.Join(prepared.workDir, "main.tf")); err != nil {
		t.Fatalf("main.tf missing after clone: %v", err)
	}
	keyPath := filepath.Join(prepared.workDir, ".ssh", "id_rsa")
	if _, err := os.Stat(keyPath); err != nil {
		t.Fatalf("workspace ssh key missing: %v", err)
	}
	for _, env := range [][]string{prepared.env, prepared.cloneEnv} {
		command := environmentValue(env, "GIT_SSH_COMMAND")
		if !strings.Contains(command, "-i '"+keyPath+"'") {
			t.Errorf("GIT_SSH_COMMAND = %q, want key %s", command, keyPath)
		}
	}
}

func TestPrepareWorkspaceUsesModuleSSHKeyForTerraform(t *testing.T) {
	backend := newMemoryBackend()
	layout := tfstate.NewLayout("local")
	archive := tarGz(t, map[string]string{"main.tf": `resource "terraform_data" "x" {}`})
	if err := backend.Put(context.Background(), layout.Content("cv-auth"), strings.NewReader(string(archive)), int64(len(archive)), "application/gzip"); err != nil {
		t.Fatalf("seed configuration: %v", err)
	}
	st := &workspaceAuthStore{ssh: map[string]store.Ssh{
		"ws-ssh":  {ID: "ws-ssh", PrivateKey: ptr(testPrivateKey("RSA", "WS"))},
		"mod-ssh": {ID: "mod-ssh", PrivateKey: ptr(testPrivateKey("OPENSSH", "MOD"))},
	}}
	job := store.Job{
		ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1",
		OverrideSource: ptr("https://host/remote/tfe/v2/configuration-versions/cv-auth/terraformContent.tar.gz"),
	}
	for _, tc := range []struct {
		name       string
		moduleKey  *string
		wantSuffix string
	}{
		{"module key wins over the workspace key", ptr("mod-ssh"), filepath.Join(".sshModule", "id_ed25519")},
		{"workspace key is used without a module key", nil, filepath.Join(".ssh", "id_rsa")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ws := store.Workspace{ID: "ws-1", SshID: ptr("ws-ssh"), ModuleSshKey: tc.moduleKey}
			e := New(Deps{Store: st, Storage: backend, Layout: layout, Logger: testLogger(), WorkDir: t.TempDir()})
			prepared, err := e.prepareWorkspace(context.Background(), job, ws, store.Step{ID: "step-1"}, jobflow.Step{})
			if err != nil {
				t.Fatalf("prepareWorkspace: %v", err)
			}
			defer os.RemoveAll(prepared.workDir)

			wantKey := filepath.Join(prepared.workDir, tc.wantSuffix)
			if _, err := os.Stat(wantKey); err != nil {
				t.Fatalf("ssh key %s missing: %v", wantKey, err)
			}
			command := environmentValue(prepared.env, "GIT_SSH_COMMAND")
			if !strings.Contains(command, "-i '"+wantKey+"'") {
				t.Errorf("GIT_SSH_COMMAND = %q, want key %s", command, wantKey)
			}
		})
	}
}

func TestCloneConfigurationUpdatesSubmodules(t *testing.T) {
	requireGit(t)
	sub := initGitRepo(t, "sub.txt", "hello")
	repo := initGitRepo(t, "main.tf", "root")
	gitOutput(t, repo, "-c", "protocol.file.allow=always", "submodule", "add", sub, "modules/sub")
	gitOutput(t, repo, "commit", "-m", "add submodule")

	env := append(gitEnv(),
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=protocol.file.allow",
		"GIT_CONFIG_VALUE_0=always",
	)
	dest := t.TempDir()
	e := New(Deps{Logger: testLogger()})
	if err := e.cloneConfiguration(context.Background(), gitConfig{URL: repo, Ref: "main"}, dest, env); err != nil {
		t.Fatalf("clone: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dest, "modules", "sub", "sub.txt"))
	if err != nil {
		t.Fatalf("read submodule file: %v", err)
	}
	if string(data) != "hello" {
		t.Errorf("submodule file = %q, want hello", data)
	}
}
