package vcs

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type reactionRequest struct {
	method string
	path   string
	body   map[string]any
}

func TestGitHubCommentReactions(t *testing.T) {
	requests := make(chan reactionRequest, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		requests <- reactionRequest{method: r.Method, path: r.URL.EscapedPath(), body: body}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":1}`))
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeGitHub, APIURL: server.URL, AccessToken: "token", AllowLocal: true}
	for _, tc := range []struct {
		reaction string
		content  string
	}{
		{CommentReactionEyes, "eyes"},
		{CommentReactionSuccess, "+1"},
		{CommentReactionFailure, "-1"},
	} {
		if err := ReactToPullRequestComment(context.Background(), connection,
			"https://github.com/acme/infra.git", 5, "42", tc.reaction); err != nil {
			t.Fatalf("%s: %v", tc.reaction, err)
		}
		got := <-requests
		if got.method != http.MethodPost || got.path != "/repos/acme/infra/issues/comments/42/reactions" {
			t.Errorf("%s: request = %s %s", tc.reaction, got.method, got.path)
		}
		if got.body["content"] != tc.content {
			t.Errorf("%s: content = %v, want %s", tc.reaction, got.body["content"], tc.content)
		}
	}
}

func TestGitLabCommentReactions(t *testing.T) {
	requests := make(chan reactionRequest, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.EscapedPath() == "/projects/acme%2Finfra" {
			_, _ = w.Write([]byte(`{"id":123}`))
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		requests <- reactionRequest{method: r.Method, path: r.URL.EscapedPath(), body: body}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeGitLab, APIURL: server.URL, AccessToken: "token", AllowLocal: true}
	for _, tc := range []struct {
		reaction string
		name     string
	}{
		{CommentReactionEyes, "eyes"},
		{CommentReactionSuccess, "white_check_mark"},
		{CommentReactionFailure, "x"},
	} {
		if err := ReactToPullRequestComment(context.Background(), connection,
			"https://gitlab.com/acme/infra.git", 5, "42", tc.reaction); err != nil {
			t.Fatalf("%s: %v", tc.reaction, err)
		}
		got := <-requests
		if got.method != http.MethodPost ||
			got.path != "/projects/123/merge_requests/5/notes/42/award_emoji" {
			t.Errorf("%s: request = %s %s", tc.reaction, got.method, got.path)
		}
		if got.body["name"] != tc.name {
			t.Errorf("%s: name = %v, want %s", tc.reaction, got.body["name"], tc.name)
		}
	}
}

func TestGitHubAppCommentReactionUsesInstallationToken(t *testing.T) {
	key, keyPEM := appKey(t)
	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/repos/acme/infra/installation": func(w http.ResponseWriter, r *http.Request) {
			requireAppJWT(t, r, key, "42")
			_, _ = w.Write([]byte(`{"id":123}`))
		},
		"/app/installations/123/access_tokens": func(w http.ResponseWriter, r *http.Request) {
			requireAppJWT(t, r, key, "42")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"token":"installation-token"}`))
		},
		"/repos/acme/infra/issues/comments/42/reactions": func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			requireBearer(t, r, "installation-token")
			var body struct {
				Content string `json:"content"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Content != "eyes" {
				t.Errorf("content = %q, want eyes", body.Content)
			}
			_, _ = w.Write([]byte(`{}`))
		},
	})

	err := ReactToPullRequestComment(context.Background(), appConnection(server.URL, keyPEM),
		"https://github.com/acme/infra", 5, "42", CommentReactionEyes)
	if err != nil {
		t.Fatalf("ReactToPullRequestComment: %v", err)
	}
}

// Bitbucket Cloud and Azure DevOps have no comment-reaction API; upstream
// ignores reactions there.
func TestProvidersWithoutCommentReactionsDoNothing(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))
	t.Cleanup(server.Close)

	for _, connection := range []Connection{
		{Type: TypeBitbucket, APIURL: server.URL + "/api.bitbucket.org/2.0", AccessToken: "token", AllowLocal: true},
		{Type: TypeAzureDevOps, APIURL: server.URL, AccessToken: "token", AllowLocal: true},
	} {
		if err := ReactToPullRequestComment(context.Background(), connection,
			"https://bitbucket.org/acme/infra.git", 5, "42", CommentReactionEyes); err != nil {
			t.Errorf("%s: %v", connection.Type, err)
		}
	}
	if called {
		t.Error("a reaction was sent to a provider without a comment-reaction API")
	}
}

func TestUnsupportedCommentReactionIsRefused(t *testing.T) {
	connection := Connection{Type: TypeGitHub, APIURL: "http://127.0.0.1:1", AccessToken: "token", AllowLocal: true}
	err := ReactToPullRequestComment(context.Background(), connection,
		"https://github.com/acme/infra", 5, "42", "rocket")
	if err == nil || !strings.Contains(err.Error(), "Unsupported comment reaction") {
		t.Fatalf("err = %v, want unsupported reaction", err)
	}
}
