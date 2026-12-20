package vcs

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func withAzureManagedIdentityToken(t *testing.T, token string, err error) *int {
	t.Helper()
	original := AzureManagedIdentityToken
	calls := 0
	AzureManagedIdentityToken = func(context.Context) (string, error) {
		calls++
		return token, err
	}
	t.Cleanup(func() { AzureManagedIdentityToken = original })
	return &calls
}

func TestAzureManagedIdentityDiscoveryStaysUnsupported(t *testing.T) {
	calls := withAzureManagedIdentityToken(t, "mi-token", nil)
	connection := Connection{Type: TypeAzureSPMI, AccessToken: "stored-token"}
	if err := ValidateConnection(connection); err != nil {
		t.Fatalf("ValidateConnection() = %v, want the type accepted", err)
	}
	for name, call := range map[string]func() error{
		"groups": func() error {
			_, err := Groups(context.Background(), connection)
			return err
		},
		"repositories": func() error {
			_, err := Repositories(context.Background(), connection, "acme", "", 1)
			return err
		},
		"branches": func() error {
			_, err := Branches(context.Background(), connection, "acme/project/infra", 1)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := call()
			var providerErr *Error
			if !errors.As(err, &providerErr) || providerErr.Status != http.StatusUnprocessableEntity {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
	if *calls != 0 {
		t.Fatalf("minted %d tokens for discovery, want 0", *calls)
	}
}

func TestAzureManagedIdentityMintsForProviderOperations(t *testing.T) {
	calls := withAzureManagedIdentityToken(t, "mi-token", nil)
	var statusState string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requireBearer(t, r, "mi-token")
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/_apis/git/repositories/infra"):
			_, _ = io.WriteString(w, `{"id":"repo-id","project":{"id":"project-id"}}`)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/statuses"):
			var body struct {
				State string `json:"state"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			statusState = body.State
			_, _ = io.WriteString(w, `{}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	connection := Connection{
		Type: TypeAzureSPMI, APIURL: server.URL, AccessToken: "stored-token", AllowLocal: true,
	}
	token, err := RepositoryToken(context.Background(), connection, server.URL+"/acme/project/_git/infra")
	if err != nil || token != "mi-token" {
		t.Fatalf("RepositoryToken() = %q, %v", token, err)
	}
	err = SendCommitStatus(context.Background(), connection,
		server.URL+"/acme/project/_git/infra",
		RunStatus{Commit: "sha-1", State: "completed", Context: "terrakube", Description: "done"})
	if err != nil {
		t.Fatalf("SendCommitStatus() = %v", err)
	}
	if statusState != "succeeded" {
		t.Fatalf("status state = %q, want succeeded", statusState)
	}
	if *calls < 3 {
		t.Fatalf("minted %d tokens, want one per provider call", *calls)
	}
}

func TestAzureManagedIdentityMintFailureIsReported(t *testing.T) {
	withAzureManagedIdentityToken(t, "", errors.New("no credential"))
	connection := Connection{Type: TypeAzureSPMI, APIURL: "https://dev.azure.com"}
	_, err := RepositoryToken(context.Background(), connection, "https://dev.azure.com/acme/project/_git/infra")
	var providerErr *Error
	if !errors.As(err, &providerErr) || providerErr.Status != http.StatusBadGateway {
		t.Fatalf("RepositoryToken() error = %v, want 502", err)
	}
}
