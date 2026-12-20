package prcomment

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
	"github.com/aminbenmansour/terrakube-go/internal/vcs"
)

func TestPublishCommitStatus(t *testing.T) {
	type posted struct {
		path string
		body map[string]any
	}
	var requests []posted
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		requests = append(requests, posted{path: r.URL.Path, body: body})
		_, _ = io.WriteString(w, `{}`)
	}))
	t.Cleanup(server.Close)

	wsID, vcsID, source, token, commit := "ws-1", "vcs-1", server.URL+"/acme/infra", "token", "sha-1"
	stub := &stubStore{
		job: store.Job{
			ID: 7, OrganizationID: "org-1", WorkspaceID: wsID,
			Status: "failed", Via: "Github", CommitID: &commit,
		},
		workspace: store.Workspace{
			ID: wsID, Name: "infra", OrganizationID: "org-1",
			VcsID: &vcsID, Source: &source,
		},
		org:    store.Organization{ID: "org-1", Name: "Acme"},
		vcsRow: store.Vc{ID: vcsID, VcsType: "GITHUB", ApiUrl: &server.URL, AccessToken: &token},
		steps: []store.Step{{
			ID: "step-1", JobID: 7, StepNumber: 200,
			Output: new("Apply complete! Resources: 1 added, 0 changed, 0 destroyed."),
		}},
	}

	dispatcher := NewStatus(stub, &fakeBackend{objects: map[string][]byte{}},
		tfstate.NewLayout("local"), "https://terrakube.example.com", true, nil)
	dispatcher.Tick(context.Background())

	if len(requests) != 1 || requests[0].path != "/repos/acme/infra/statuses/sha-1" {
		t.Fatalf("requests = %+v", requests)
	}
	body := requests[0].body
	if body["state"] != "failure" {
		t.Errorf("state = %v, want failure", body["state"])
	}
	if body["description"] != "Your task has failed. "+
		"Apply complete! Resources: 1 added, 0 changed, 0 destroyed." {
		t.Errorf("description = %v", body["description"])
	}
	if body["context"] != "Terrakube - Acme - infra" {
		t.Errorf("context = %v", body["context"])
	}
	if body["target_url"] != "https://terrakube.example.com/organizations/org-1/workspaces/ws-1/runs/7" {
		t.Errorf("target_url = %v", body["target_url"])
	}
}

// A run without a VCS connection, or one started in the UI, must not post.
func TestPublishCommitStatusSkipsUnconnectedWorkspace(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
	}))
	t.Cleanup(server.Close)

	wsID, source, commit := "ws-1", server.URL+"/acme/infra", "sha-1"
	stub := &stubStore{
		job: store.Job{
			ID: 7, OrganizationID: "org-1", WorkspaceID: wsID,
			Status: "completed", Via: "UI", CommitID: &commit,
		},
		workspace: store.Workspace{ID: wsID, Name: "infra", OrganizationID: "org-1", Source: &source},
	}
	dispatcher := NewStatus(stub, &fakeBackend{objects: map[string][]byte{}},
		tfstate.NewLayout("local"), "https://terrakube.example.com", true, nil)
	dispatcher.Tick(context.Background())

	if requests != 0 {
		t.Fatalf("requests = %d, want none", requests)
	}
}

func TestPublishCommitStatusUsesAzureManagedIdentityToken(t *testing.T) {
	original := vcs.AzureManagedIdentityToken
	vcs.AzureManagedIdentityToken = func(context.Context) (string, error) { return "mi-token", nil }
	t.Cleanup(func() { vcs.AzureManagedIdentityToken = original })

	var statusBody map[string]any
	authorized := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer mi-token" {
			t.Errorf("Authorization = %q, want bearer mi-token", r.Header.Get("Authorization"))
		}
		authorized = true
		switch {
		case r.Method == http.MethodGet:
			_, _ = io.WriteString(w, `{"id":"repo-id","project":{"id":"project-id"}}`)
		case r.Method == http.MethodPost:
			_ = json.NewDecoder(r.Body).Decode(&statusBody)
			_, _ = io.WriteString(w, `{}`)
		}
	}))
	t.Cleanup(server.Close)

	wsID, vcsID, source, commit := "ws-1", "vcs-1", server.URL+"/acme/project/_git/infra", "sha-mi"
	stub := &stubStore{
		job: store.Job{
			ID: 8, OrganizationID: "org-1", WorkspaceID: wsID,
			Status: "completed", Via: "AzureDevops", CommitID: &commit,
		},
		workspace: store.Workspace{
			ID: wsID, Name: "infra", OrganizationID: "org-1",
			VcsID: &vcsID, Source: &source,
		},
		org:    store.Organization{ID: "org-1", Name: "Acme"},
		vcsRow: store.Vc{ID: vcsID, VcsType: "AZURE_SP_MI", ApiUrl: &server.URL},
	}
	dispatcher := NewStatus(stub, &fakeBackend{objects: map[string][]byte{}},
		tfstate.NewLayout("local"), "https://terrakube.example.com", true, nil)
	dispatcher.Tick(context.Background())

	if !authorized || statusBody["state"] != "succeeded" {
		t.Fatalf("authorized = %v, body = %v", authorized, statusBody)
	}
	contextBody, _ := statusBody["context"].(map[string]any)
	if contextBody["name"] != "Acme-infra" || contextBody["genre"] != "Terrakube" {
		t.Fatalf("context = %v, want genre Terrakube and name Acme-infra", statusBody["context"])
	}
}
