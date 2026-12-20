package registry

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/vcs"
)

func TestModuleRefreshMintsAzureManagedIdentityToken(t *testing.T) {
	original := vcs.AzureManagedIdentityToken
	vcs.AzureManagedIdentityToken = func(context.Context) (string, error) { return "mi-token", nil }
	t.Cleanup(func() { vcs.AzureManagedIdentityToken = original })

	stored := "stored-token"
	r := &Refresher{}
	env, err := r.vcsGitEnv(context.Background(), gitEnv(),
		store.Vc{VcsType: "AZURE_SP_MI", AccessToken: &stored},
		"https://dev.azure.com/acme/project/_git/infra")
	if err != nil {
		t.Fatalf("vcsGitEnv() = %v", err)
	}
	want := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("dummy:mi-token"))
	found := false
	for _, entry := range env {
		if strings.HasPrefix(entry, "GIT_CONFIG_VALUE_0=") {
			found = true
			if entry != "GIT_CONFIG_VALUE_0="+want {
				t.Fatalf("header = %q, want %q", entry, "GIT_CONFIG_VALUE_0="+want)
			}
		}
	}
	if !found {
		t.Fatalf("env = %v, want a git auth header", env)
	}
}

func TestModuleRefreshReportsAzureManagedIdentityMintFailure(t *testing.T) {
	original := vcs.AzureManagedIdentityToken
	vcs.AzureManagedIdentityToken = func(context.Context) (string, error) { return "", errors.New("no credential") }
	t.Cleanup(func() { vcs.AzureManagedIdentityToken = original })

	r := &Refresher{}
	_, err := r.vcsGitEnv(context.Background(), gitEnv(),
		store.Vc{VcsType: "AZURE_SP_MI"}, "https://dev.azure.com/acme/project/_git/infra")
	if err == nil || !strings.Contains(err.Error(), "Azure managed identity") {
		t.Fatalf("vcsGitEnv() error = %v, want Azure identity failure", err)
	}
}
