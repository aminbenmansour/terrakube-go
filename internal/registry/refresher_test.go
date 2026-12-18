package registry

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type refreshStore struct {
	store.Querier
	modules  []store.Module
	versions map[string][]store.ModuleVersion
	vcs      map[string]store.Vc
	ssh      map[string]store.Ssh
	created  []store.CreateModuleVersionParams
	updated  []store.UpdateModuleParams
	listErr  error
}

func (s *refreshStore) GetVCS(_ context.Context, id string) (store.Vc, error) {
	row, ok := s.vcs[id]
	if !ok {
		return store.Vc{}, errors.New("vcs not found")
	}
	return row, nil
}

func (s *refreshStore) GetSSHKey(_ context.Context, id string) (store.Ssh, error) {
	row, ok := s.ssh[id]
	if !ok {
		return store.Ssh{}, errors.New("ssh key not found")
	}
	return row, nil
}

func (s *refreshStore) ListModules(context.Context) ([]store.Module, error) {
	return s.modules, nil
}

func (s *refreshStore) ListModuleVersions(_ context.Context, moduleID string) ([]store.ModuleVersion, error) {
	return s.versions[moduleID], nil
}

func (s *refreshStore) CreateModuleVersion(_ context.Context, arg store.CreateModuleVersionParams) (store.ModuleVersion, error) {
	s.created = append(s.created, arg)
	return store.ModuleVersion{
		ID: arg.ID, ModuleID: arg.ModuleID, Version: arg.Version,
		CommitInfo: arg.CommitInfo, GitTag: arg.GitTag, Status: arg.Status,
	}, nil
}

func (s *refreshStore) UpdateModule(_ context.Context, arg store.UpdateModuleParams) (store.Module, error) {
	s.updated = append(s.updated, arg)
	return store.Module{ID: arg.ID, LatestVersion: arg.LatestVersion}, nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func testModule() store.Module {
	prefix := "mod-"
	return store.Module{
		ID: "module-1", Name: "network", Provider: "aws",
		Source: "https://example.test/network.git", TagPrefix: &prefix,
	}
}

func TestRefreshModuleAddsNewVersions(t *testing.T) {
	module := testModule()
	st := &refreshStore{
		modules: []store.Module{module},
		versions: map[string][]store.ModuleVersion{
			module.ID: {{Version: "1.0.0", Status: "active"}},
		},
	}
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		ListTags: func(context.Context, string) (map[string]string, error) {
			return map[string]string{
				"mod-v1.0.0":   "commit-1.0.0",
				"mod-v1.2.0":   "commit-1.2.0",
				"mod-2.0.0":    "commit-2.0.0",
				"other-v9.9.9": "commit-9.9.9",
				"mod-nonsense": "commit-nonsense",
			}, nil
		},
	}

	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}

	if len(st.created) != 2 {
		t.Fatalf("created %d versions, want 2: %+v", len(st.created), st.created)
	}
	got := map[string]store.CreateModuleVersionParams{}
	for _, created := range st.created {
		got[created.Version] = created
	}
	if created := got["1.2.0"]; created.GitTag == nil || *created.GitTag != "mod-v1.2.0" || created.CommitInfo != "commit-1.2.0" {
		t.Errorf("1.2.0 = %+v, want tag mod-v1.2.0 and commit-1.2.0", created)
	}
	if created := got["2.0.0"]; created.Status != "active" {
		t.Errorf("2.0.0 status = %q, want active", created.Status)
	}
	if len(st.updated) != 1 {
		t.Fatalf("updated module %d times, want 1", len(st.updated))
	}
	if latest := st.updated[0].LatestVersion; latest == nil || *latest != "2.0.0" {
		t.Errorf("latest version = %v, want 2.0.0", latest)
	}
}

func TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(t *testing.T) {
	module := testModule()
	st := &refreshStore{
		modules: []store.Module{module},
		versions: map[string][]store.ModuleVersion{
			module.ID: {
				{Version: "1.0.0", Status: "active"},
				{Version: "2.0.0", Status: "removed"},
			},
		},
	}
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		ListTags: func(context.Context, string) (map[string]string, error) {
			return map[string]string{
				"mod-v1.5.0": "commit-1.5.0",
				"mod-v2.0.0": "commit-2.0.0",
			}, nil
		},
	}

	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}

	if len(st.created) != 1 || st.created[0].Version != "1.5.0" {
		t.Fatalf("created = %+v, want only 1.5.0", st.created)
	}
	if latest := st.updated[0].LatestVersion; latest == nil || *latest != "1.5.0" {
		t.Errorf("latest version = %v, want 1.5.0 (2.0.0 is removed)", latest)
	}
}

func TestRefreshModuleSkipsCollidingVersions(t *testing.T) {
	module := testModule()
	st := &refreshStore{
		modules:  []store.Module{module},
		versions: map[string][]store.ModuleVersion{module.ID: nil},
	}
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		ListTags: func(context.Context, string) (map[string]string, error) {
			return map[string]string{
				"mod-v1.1.0": "commit-a",
				"mod-1.1.0":  "commit-b",
			}, nil
		},
	}

	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}
	if len(st.created) != 0 {
		t.Errorf("created = %+v, want none for colliding tags", st.created)
	}
}

func TestRefreshModuleLeavesVersionsAloneWhenRemoteFails(t *testing.T) {
	module := testModule()
	st := &refreshStore{
		modules:  []store.Module{module},
		versions: map[string][]store.ModuleVersion{module.ID: nil},
	}
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		ListTags: func(context.Context, string) (map[string]string, error) {
			return nil, errors.New("repository not found")
		},
	}

	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}
	if len(st.created) != 0 || len(st.updated) != 0 {
		t.Errorf("wrote %d versions and %d modules after a failed refresh, want none", len(st.created), len(st.updated))
	}
}

func TestRefreshAllContinuesAfterOneModuleFails(t *testing.T) {
	broken := testModule()
	broken.ID = "broken"
	working := testModule()
	working.ID = "working"
	working.Source = "https://example.test/working.git"
	st := &refreshStore{
		modules: []store.Module{broken, working},
		versions: map[string][]store.ModuleVersion{
			broken.ID:  nil,
			working.ID: nil,
		},
	}
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		ListTags: func(_ context.Context, source string) (map[string]string, error) {
			if source == broken.Source {
				return nil, errors.New("unreachable")
			}
			return map[string]string{"mod-v1.0.0": "commit"}, nil
		},
	}

	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}
	if len(st.created) != 1 || st.created[0].ModuleID != working.ID {
		t.Fatalf("created = %+v, want one version for the working module", st.created)
	}
}

func stringPtr(value string) *string {
	return &value
}

func gitEnvValue(env []string, key string) string {
	prefix := key + "="
	value := ""
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			value = strings.TrimPrefix(entry, prefix)
		}
	}
	return value
}

func TestRefreshModuleVCSConnectionAuth(t *testing.T) {
	cases := []struct {
		name           string
		vcsType        string
		connectionType string
		wantHeader     string
	}{
		{
			name: "github standalone", vcsType: "GITHUB", connectionType: "STANDALONE",
			wantHeader: "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("x-access-token:secret")),
		},
		{
			name: "github oauth", vcsType: "GITHUB", connectionType: "OAUTH",
			wantHeader: "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("secret:")),
		},
		{
			name: "gitlab", vcsType: "GITLAB",
			wantHeader: "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("oauth2:secret")),
		},
		{
			name: "bitbucket", vcsType: "BITBUCKET",
			wantHeader: "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("x-token-auth:secret")),
		},
		{
			name: "azure devops", vcsType: "AZURE_DEVOPS",
			wantHeader: "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("dummy:secret")),
		},
		{name: "public", vcsType: "PUBLIC"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			module := testModule()
			vcsID := "vcs-1"
			module.VcsID = &vcsID
			st := &refreshStore{
				modules:  []store.Module{module},
				versions: map[string][]store.ModuleVersion{module.ID: nil},
				vcs: map[string]store.Vc{vcsID: {
					ID: vcsID, VcsType: tc.vcsType, ConnectionType: stringPtr(tc.connectionType),
					AccessToken: stringPtr("secret"),
				}},
			}
			var capturedEnv []string
			refresher := &Refresher{
				Store: st, Logger: testLogger(),
				runGit: func(_ context.Context, env []string, args ...string) ([]byte, string, error) {
					capturedEnv = append([]string(nil), env...)
					wantArgs := []string{"ls-remote", "--tags", "--", module.Source}
					if strings.Join(args, "\x00") != strings.Join(wantArgs, "\x00") {
						t.Errorf("git args = %v, want %v", args, wantArgs)
					}
					return []byte("sha\trefs/tags/mod-v1.0.0\n"), "", nil
				},
			}
			if err := refresher.RefreshAll(context.Background()); err != nil {
				t.Fatalf("RefreshAll() error = %v", err)
			}
			if len(st.created) != 1 {
				t.Fatalf("created = %+v, want one version", st.created)
			}
			if got := gitEnvValue(capturedEnv, "GIT_CONFIG_VALUE_0"); got != tc.wantHeader {
				t.Errorf("GIT_CONFIG_VALUE_0 = %q, want %q", got, tc.wantHeader)
			}
			if got := gitEnvValue(capturedEnv, "GIT_CONFIG_KEY_0"); tc.wantHeader != "" && got != "http.extraHeader" {
				t.Errorf("GIT_CONFIG_KEY_0 = %q, want http.extraHeader", got)
			}
			if got := gitEnvValue(capturedEnv, "GIT_TERMINAL_PROMPT"); got != "0" {
				t.Errorf("GIT_TERMINAL_PROMPT = %q, want 0", got)
			}
		})
	}
}

func TestRefreshModuleUsesSSHKeyAndRemovesIt(t *testing.T) {
	module := testModule()
	module.Source = "git@example.test:acme/network.git"
	sshID := "ssh-1"
	module.SshID = &sshID
	privateKey := "-----BEGIN OPENSSH PRIVATE KEY-----\ntest-key\n-----END OPENSSH PRIVATE KEY-----"
	st := &refreshStore{
		modules:  []store.Module{module},
		versions: map[string][]store.ModuleVersion{module.ID: nil},
		ssh: map[string]store.Ssh{sshID: {
			ID: sshID, PrivateKey: stringPtr(privateKey), SshType: stringPtr("ed25519"),
		}},
	}
	var keyPath string
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		runGit: func(_ context.Context, env []string, _ ...string) ([]byte, string, error) {
			command := gitEnvValue(env, "GIT_SSH_COMMAND")
			const prefix = "ssh -i '"
			if !strings.HasPrefix(command, prefix) {
				t.Fatalf("GIT_SSH_COMMAND = %q, want an ssh -i command", command)
			}
			rest := strings.TrimPrefix(command, prefix)
			end := strings.Index(rest, "'")
			if end < 0 {
				t.Fatalf("GIT_SSH_COMMAND = %q has no closing quote", command)
			}
			keyPath = rest[:end]
			info, err := os.Stat(keyPath)
			if err != nil {
				t.Fatalf("ssh key file: %v", err)
			}
			if info.Mode().Perm() != 0o600 {
				t.Errorf("ssh key file mode = %v, want 0600", info.Mode().Perm())
			}
			contents, err := os.ReadFile(keyPath)
			if err != nil {
				t.Fatalf("read ssh key file: %v", err)
			}
			if strings.TrimSpace(string(contents)) != privateKey {
				t.Errorf("ssh key file = %q, want the stored key", contents)
			}
			for _, option := range []string{"IdentitiesOnly=yes", "PreferredAuthentications=publickey", "BatchMode=yes", "StrictHostKeyChecking=no"} {
				if !strings.Contains(command, option) {
					t.Errorf("GIT_SSH_COMMAND = %q is missing %s", command, option)
				}
			}
			return []byte("sha\trefs/tags/mod-v1.0.0\n"), "", nil
		},
	}
	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}
	if len(st.created) != 1 {
		t.Fatalf("created = %+v, want one version", st.created)
	}
	if keyPath == "" {
		t.Fatal("ssh key file was never created")
	}
	if _, err := os.Stat(keyPath); !os.IsNotExist(err) {
		t.Errorf("ssh key file still exists after refresh: %v", err)
	}
}

func TestRefreshModuleSkipsSSHKeyWithoutPrivateKey(t *testing.T) {
	module := testModule()
	module.Source = "git@example.test:acme/network.git"
	sshID := "ssh-1"
	module.SshID = &sshID
	st := &refreshStore{
		modules:  []store.Module{module},
		versions: map[string][]store.ModuleVersion{module.ID: nil},
		ssh:      map[string]store.Ssh{sshID: {ID: sshID}},
	}
	called := false
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		runGit: func(context.Context, []string, ...string) ([]byte, string, error) {
			called = true
			return []byte("sha\trefs/tags/mod-v1.0.0\n"), "", nil
		},
	}
	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}
	if called {
		t.Error("git ran for an ssh key without a private key")
	}
	if len(st.created) != 0 {
		t.Errorf("created = %+v, want none", st.created)
	}
}

func TestRefreshModuleMintsGitHubAppToken(t *testing.T) {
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

	module := testModule()
	module.Source = "https://github.example.test/acme/network.git"
	vcsID := "vcs-app"
	module.VcsID = &vcsID
	st := &refreshStore{
		modules:  []store.Module{module},
		versions: map[string][]store.ModuleVersion{module.ID: nil},
		vcs: map[string]store.Vc{vcsID: {
			ID: vcsID, VcsType: "GITHUB", ConnectionType: stringPtr("STANDALONE"),
			ClientID: stringPtr("42"), ApiUrl: stringPtr(server.URL), PrivateKey: &privateKey,
		}},
	}
	var capturedEnv []string
	refresher := &Refresher{
		Store: st, Logger: testLogger(), VCSAllowLocal: true,
		runGit: func(_ context.Context, env []string, _ ...string) ([]byte, string, error) {
			capturedEnv = append([]string(nil), env...)
			return []byte("sha\trefs/tags/mod-v1.0.0\n"), "", nil
		},
	}
	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}
	if len(st.created) != 1 {
		t.Fatalf("created = %+v, want one version", st.created)
	}
	want := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("x-access-token:ghs_install"))
	if got := gitEnvValue(capturedEnv, "GIT_CONFIG_VALUE_0"); got != want {
		t.Errorf("GIT_CONFIG_VALUE_0 = %q, want %q", got, want)
	}
}
