package vcs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGitHubCommitStatus(t *testing.T) {
	var path string
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.Header.Get("Authorization") != "Bearer gh-token" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeGitHub, APIURL: server.URL, AccessToken: "gh-token", AllowLocal: true}
	err := SendCommitStatus(context.Background(), connection, server.URL+"/acme/infra",
		RunStatus{
			Commit:      "sha-1",
			State:       "completed",
			Context:     "Terrakube - Acme - infra",
			Description: StatusDescription("completed", "Plan: 1 to add, 0 to change, 0 to destroy."),
			TargetURL:   "https://terrakube.example.com/runs/7",
		})
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if path != "/repos/acme/infra/statuses/sha-1" {
		t.Fatalf("path = %q", path)
	}
	if body["state"] != "success" || body["context"] != "Terrakube - Acme - infra" ||
		body["target_url"] != "https://terrakube.example.com/runs/7" ||
		body["description"] != "Your task has been completed successfully. "+
			"Plan: 1 to add, 0 to change, 0 to destroy." {
		t.Fatalf("body = %v", body)
	}
}

func TestGitLabCommitStatus(t *testing.T) {
	var path string
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/projects/") && !strings.Contains(r.URL.Path, "/statuses/"):
			_, _ = io.WriteString(w, `{"id":42}`)
		case strings.HasSuffix(r.URL.Path, "/statuses/sha-2"):
			path = r.URL.Path
			_ = json.NewDecoder(r.Body).Decode(&body)
			_, _ = io.WriteString(w, `{}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeGitLab, APIURL: server.URL, AccessToken: "gl-token", AllowLocal: true}
	err := SendCommitStatus(context.Background(), connection, server.URL+"/acme/infra",
		RunStatus{Commit: "sha-2", State: "cancelled", Context: "ctx",
			Description: StatusDescription("cancelled", "")})
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if path != "/projects/42/statuses/sha-2" {
		t.Fatalf("path = %q", path)
	}
	if body["state"] != "failed" || body["name"] != "ctx" ||
		body["description"] != "Your task has failed." {
		t.Fatalf("body = %v", body)
	}
}

func TestGitLabCommitStatusRetriesTransientErrors(t *testing.T) {
	previous := commitStatusRetryDelay
	commitStatusRetryDelay = time.Millisecond
	t.Cleanup(func() { commitStatusRetryDelay = previous })

	statusCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/projects/") && !strings.Contains(r.URL.Path, "/statuses/"):
			_, _ = io.WriteString(w, `{"id":42}`)
		case strings.HasSuffix(r.URL.Path, "/statuses/sha-retry"):
			statusCalls++
			if statusCalls < 3 {
				http.Error(w, `{"message":"boom"}`, http.StatusInternalServerError)
				return
			}
			_, _ = io.WriteString(w, `{}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeGitLab, APIURL: server.URL, AccessToken: "gl-token", AllowLocal: true}
	if err := SendCommitStatus(context.Background(), connection, server.URL+"/acme/infra",
		RunStatus{Commit: "sha-retry", State: "completed"}); err != nil {
		t.Fatalf("send: %v", err)
	}
	if statusCalls != 3 {
		t.Fatalf("status calls = %d, want 3", statusCalls)
	}
}

func TestGitLabCommitStatusDoesNotRetryAClientError(t *testing.T) {
	statusCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/projects/") && !strings.Contains(r.URL.Path, "/statuses/"):
			_, _ = io.WriteString(w, `{"id":42}`)
		case strings.HasSuffix(r.URL.Path, "/statuses/sha-denied"):
			statusCalls++
			http.Error(w, `{"message":"denied"}`, http.StatusForbidden)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeGitLab, APIURL: server.URL, AccessToken: "gl-token", AllowLocal: true}
	if err := SendCommitStatus(context.Background(), connection, server.URL+"/acme/infra",
		RunStatus{Commit: "sha-denied", State: "completed"}); err == nil {
		t.Fatal("a 403 must fail")
	}
	if statusCalls != 1 {
		t.Fatalf("status calls = %d, want 1", statusCalls)
	}
}

func TestAzureCommitStatus(t *testing.T) {
	var path string
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/_apis/git/repositories/infra"):
			_, _ = io.WriteString(w, `{"id":"repo-id","project":{"id":"project-id"}}`)
		case strings.HasSuffix(r.URL.Path, "/commits/sha-3/statuses"):
			path = r.URL.Path
			_ = json.NewDecoder(r.Body).Decode(&body)
			_, _ = io.WriteString(w, `{}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeAzureDevOps, APIURL: server.URL, AccessToken: "az-token", AllowLocal: true}
	err := SendCommitStatus(context.Background(), connection,
		server.URL+"/acme/project/_git/infra",
		RunStatus{Commit: "sha-3", State: "unknown", Context: "Acme-infra",
			Description: StatusDescription("unknown", "")})
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if path != "/acme/project/_apis/git/repositories/repo-id/commits/sha-3/statuses" {
		t.Fatalf("path = %q", path)
	}
	context, _ := body["context"].(map[string]any)
	if body["state"] != "error" || context["name"] != "Acme-infra" || context["genre"] != "Terrakube" {
		t.Fatalf("body = %v", body)
	}
}

func TestBitbucketCommitStatusIsUnsupported(t *testing.T) {
	connection := Connection{Type: TypeBitbucket, AccessToken: "token"}
	err := SendCommitStatus(context.Background(), connection, "https://bitbucket.org/acme/infra",
		RunStatus{Commit: "sha-4", State: "completed"})
	if err != ErrUnsupported {
		t.Fatalf("error = %v, want ErrUnsupported", err)
	}
}
