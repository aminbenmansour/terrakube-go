package executor

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/vcs"
)

func stubAzureManagedIdentityToken(t *testing.T, token string, err error) {
	t.Helper()
	original := vcs.AzureManagedIdentityToken
	vcs.AzureManagedIdentityToken = func(context.Context) (string, error) { return token, err }
	t.Cleanup(func() { vcs.AzureManagedIdentityToken = original })
}

func TestWorkspaceCloneEnvMintsAzureManagedIdentityToken(t *testing.T) {
	stubAzureManagedIdentityToken(t, "mi-token", nil)
	stored := "stored-token"
	e := New(Deps{
		Logger: testLogger(),
		Store: &workspaceAuthStore{vcs: map[string]store.Vc{
			"vcs-mi": {ID: "vcs-mi", VcsType: "AZURE_SP_MI", AccessToken: &stored},
		}},
	})
	env, err := e.workspaceCloneEnv(context.Background(),
		store.Workspace{VcsID: ptr("vcs-mi")}, gitEnv(), "", "https://example.test/acme/project/_git/infra")
	if err != nil {
		t.Fatalf("workspaceCloneEnv() = %v", err)
	}
	want := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("dummy:mi-token"))
	if got := environmentValue(env, "GIT_CONFIG_VALUE_0"); got != want {
		t.Fatalf("header = %q, want %q", got, want)
	}
}

func TestWorkspaceCloneEnvReportsAzureManagedIdentityMintFailure(t *testing.T) {
	stubAzureManagedIdentityToken(t, "", errors.New("no credential"))
	e := New(Deps{
		Logger: testLogger(),
		Store: &workspaceAuthStore{vcs: map[string]store.Vc{
			"vcs-mi": {ID: "vcs-mi", VcsType: "AZURE_SP_MI"},
		}},
	})
	if _, err := e.workspaceCloneEnv(context.Background(),
		store.Workspace{VcsID: ptr("vcs-mi")}, gitEnv(), "", "https://example.test/acme/project/_git/infra"); err == nil ||
		!strings.Contains(err.Error(), "Azure managed identity") {
		t.Fatalf("workspaceCloneEnv() error = %v, want Azure identity failure", err)
	}
}

func TestPrivateExtensionVariablesDoNotMintAzureManagedIdentityToken(t *testing.T) {
	stubAzureManagedIdentityToken(t, "mi-token", nil)
	e := &Executor{deps: Deps{
		Logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		ToolsRepository: "https://example.test/tools.git",
		Store: &vcsStub{row: store.Vc{
			VcsType: "AZURE_SP_MI", ConnectionType: stringPointer("STANDALONE"),
		}},
	}}
	env, secrets, err := e.privateExtensionVariables(context.Background(),
		[]string{"PRIVATE_EXTENSION_VCS_ID_AUTH=vcs-1"})
	if err != nil {
		t.Fatalf("privateExtensionVariables() = %v", err)
	}
	if got := environmentValue(env, "TERRAKUBE_PRIVATE_EXTENSION_REPO_TYPE"); got != "AZURE_SP_MI" {
		t.Fatalf("private extension type = %q, want AZURE_SP_MI", got)
	}
	if got := environmentValue(env, "TERRAKUBE_PRIVATE_EXTENSION_REPO_TOKEN"); got != "" || len(secrets) != 0 {
		t.Fatalf("private extension token = %q, secrets = %v, want none", got, secrets)
	}
}
