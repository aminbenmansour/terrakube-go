package vcs

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestGitHubRepositoryPermission(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/acme/infra/collaborators/alice/permission" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, `{"permission":"write"}`)
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeGitHub, APIURL: server.URL, AccessToken: "token", AllowLocal: true}
	permission, err := Permission(context.Background(), connection, "https://github.com/acme/infra.git", "alice", "")
	if err != nil || permission != "write" {
		t.Fatalf("permission = %q, err = %v, want write", permission, err)
	}

	// A login that could change the API path is refused before the call.
	for _, login := range []string{"", "alice/../bob", "alice bob"} {
		if _, err := Permission(context.Background(), connection, "https://github.com/acme/infra", login, ""); err == nil {
			t.Errorf("login %q was accepted", login)
		}
	}
}

func TestGitLabRepositoryPermissionUsesTheAccessLevel(t *testing.T) {
	for _, tc := range []struct {
		level int
		want  string
	}{
		{level: 20, want: "read"},
		{level: 30, want: "write"},
		{level: 40, want: "admin"},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, "/members/all/42"):
				_, _ = io.WriteString(w, `{"access_level":`+strconv.Itoa(tc.level)+`}`)
			case strings.Contains(r.URL.Path, "/projects/"):
				_, _ = io.WriteString(w, `{"id":123}`)
			default:
				http.NotFound(w, r)
			}
		}))
		t.Cleanup(server.Close)

		connection := Connection{Type: TypeGitLab, APIURL: server.URL, AccessToken: "token", AllowLocal: true}
		permission, err := Permission(context.Background(), connection, "https://gitlab.com/acme/infra.git", "alice", "42")
		if err != nil || permission != tc.want {
			t.Fatalf("level %d: permission = %q, err = %v, want %q", tc.level, permission, err, tc.want)
		}
	}

	connection := Connection{Type: TypeGitLab, APIURL: "http://127.0.0.1:1", AccessToken: "token", AllowLocal: true}
	if _, err := Permission(context.Background(), connection, "https://gitlab.com/acme/infra", "alice", "alice"); err == nil {
		t.Error("a non-numeric user id was accepted")
	}
}

func TestBitbucketRepositoryPermissionReadsOnlyTheAuthor(t *testing.T) {
	authorUUID := "{11111111-2222-3333-4444-555555555555}"
	otherUUID := "{99999999-8888-7777-6666-555555555555}"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/workspaces/acme/permissions/repositories/infra") {
			http.NotFound(w, r)
			return
		}
		if !strings.Contains(r.URL.Query().Get("q"), authorUUID) {
			t.Errorf("query = %q, want the author uuid", r.URL.Query().Get("q"))
		}
		_, _ = io.WriteString(w, `{"values":[`+
			`{"user":{"uuid":"`+otherUUID+`"},"permission":"admin"},`+
			`{"user":{"uuid":"`+authorUUID+`"},"permission":"read"}]}`)
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeBitbucket, APIURL: server.URL + "/api.bitbucket.org/2.0", AccessToken: "token", AllowLocal: true}
	permission, err := Permission(context.Background(), connection, "https://bitbucket.org/acme/infra.git", "Alice", authorUUID)
	if err != nil || permission != "read" {
		t.Fatalf("permission = %q, err = %v, want read", permission, err)
	}
}

func TestBitbucketRepositoryPermissionRefusesAnUnfilteredPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"values":[],"next":"https://api.bitbucket.org/2.0/next"}`)
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeBitbucket, APIURL: server.URL + "/api.bitbucket.org/2.0", AccessToken: "token", AllowLocal: true}
	if _, err := Permission(context.Background(), connection,
		"https://bitbucket.org/acme/infra", "Alice", "{11111111-2222-3333-4444-555555555555}"); err == nil {
		t.Fatal("an unfiltered page with a next link was accepted")
	}
}
