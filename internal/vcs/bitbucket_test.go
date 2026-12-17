package vcs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// bitbucketCloudPath makes a local test server's URL look like Cloud's
// apiUrl; the provider's Cloud/Server check looks for that host, as upstream.
const bitbucketCloudPath = "/api.bitbucket.org/2.0"

func TestBitbucketCloudDiscovery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = strings.TrimPrefix(r.URL.Path, bitbucketCloudPath)
		if r.Header.Get("Authorization") != "Bearer bb-token" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/workspaces":
			if r.URL.Query().Get("role") != "member" {
				t.Errorf("role = %q", r.URL.Query().Get("role"))
			}
			_, _ = io.WriteString(w, `{"values":[{"slug":"acme","name":"Acme"}]}`)
		case "/repositories/acme":
			if r.URL.Query().Get("sort") != "name" || r.URL.Query().Get("page") != "2" {
				t.Errorf("query = %s", r.URL.RawQuery)
			}
			_, _ = io.WriteString(w, `{"values":[{"name":"infra","full_name":"acme/infra","is_private":true,"mainbranch":{"name":"main"},"links":{"clone":[{"name":"https","href":"https://bitbucket.org/acme/infra.git"}],"html":{"href":"https://bitbucket.org/acme/infra"}}}],"next":"x"}`)
		case "/repositories/acme/infra/refs/branches":
			_, _ = io.WriteString(w, `{"values":[{"name":"main"},{"name":"dev"}],"next":"x"}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeBitbucket, APIURL: server.URL + bitbucketCloudPath, AccessToken: "bb-token", AllowLocal: true}
	groups, err := Groups(context.Background(), connection)
	if err != nil || len(groups) != 1 || groups[0].ID != "acme" {
		t.Fatalf("groups = %v, error = %v", groups, err)
	}
	page, err := Repositories(context.Background(), connection, "acme", "", 2)
	if err != nil {
		t.Fatalf("repositories: %v", err)
	}
	if !page.HasMore || len(page.Items) != 1 || page.Items[0].FullName != "acme/infra" ||
		page.Items[0].URL != "https://bitbucket.org/acme/infra.git" || !page.Items[0].PrivateRepo {
		t.Fatalf("page = %+v", page)
	}
	branches, err := Branches(context.Background(), connection, "acme/infra", 1)
	if err != nil || len(branches.Items) != 2 || !branches.HasMore {
		t.Fatalf("branches = %+v, error = %v", branches, err)
	}
}

func TestBitbucketServerDiscovery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rest/api/1.0/projects":
			_, _ = io.WriteString(w, `{"values":[{"key":"ACME","name":"Acme"}]}`)
		case "/rest/api/1.0/projects/ACME/repos":
			if r.URL.Query().Get("start") != "50" {
				t.Errorf("start = %q", r.URL.Query().Get("start"))
			}
			_, _ = io.WriteString(w, `{"isLastPage":false,"values":[{"name":"infra","slug":"infra","links":{"clone":[{"name":"http","href":"https://bb.example.com/scm/acme/infra.git"}]}}]}`)
		case "/rest/api/1.0/projects/ACME/repos/infra/branches":
			_, _ = io.WriteString(w, `{"isLastPage":true,"values":[{"displayId":"main"}]}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeBitbucket, APIURL: server.URL + "/rest/api/1.0", AccessToken: "bb-token", AllowLocal: true}
	groups, err := Groups(context.Background(), connection)
	if err != nil || len(groups) != 1 || groups[0].ID != "ACME" {
		t.Fatalf("groups = %v, error = %v", groups, err)
	}
	page, err := Repositories(context.Background(), connection, "ACME", "", 2)
	if err != nil || len(page.Items) != 1 || page.Items[0].FullName != "ACME/infra" || !page.HasMore {
		t.Fatalf("page = %+v, error = %v", page, err)
	}
	branches, err := Branches(context.Background(), connection, "ACME/infra", 1)
	if err != nil || len(branches.Items) != 1 || branches.Items[0].Name != "main" || branches.HasMore {
		t.Fatalf("branches = %+v, error = %v", branches, err)
	}
}

// A Server apiUrl without a /rest/api/1.0 suffix is still Server, as upstream
// only treats api.bitbucket.org as Cloud.
func TestBitbucketServerWithoutRESTPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/context/projects" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, `{"values":[{"key":"ACME","name":"Acme"}]}`)
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeBitbucket, APIURL: server.URL + "/context", AccessToken: "bb-token", AllowLocal: true}
	groups, err := Groups(context.Background(), connection)
	if err != nil || len(groups) != 1 || groups[0].ID != "ACME" {
		t.Fatalf("groups = %v, error = %v", groups, err)
	}
}

func TestBitbucketWebhookRegistration(t *testing.T) {
	var body map[string]any
	var method, path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = strings.TrimPrefix(r.URL.Path, bitbucketCloudPath)
		method, path = r.Method, r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = io.WriteString(w, `{"uuid":"{hook-1}"}`)
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeBitbucket, APIURL: server.URL + bitbucketCloudPath, AccessToken: "bb-token", AllowLocal: true}
	spec := WebhookSpec{
		SourceURL: "https://bitbucket.org/acme/infra.git", CallbackURL: "https://tb.example.com/webhook/v1/x",
		Secret: "s3cr3t", Events: []string{"PUSH", "PULL_REQUEST"}, PullRequestWorkflow: true,
	}
	remote, err := SyncWebhook(context.Background(), connection, spec, "")
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if remote != "{hook-1}" || method != http.MethodPost ||
		path != "/repositories/acme/infra/hooks" {
		t.Fatalf("remote = %q, method = %s, path = %s", remote, method, path)
	}
	if body["secret"] != "s3cr3t" || body["url"] != spec.CallbackURL || body["active"] != true {
		t.Errorf("body = %v", body)
	}
	events := body["events"].([]any)
	want := []string{"repo:push", "pullrequest:created", "pullrequest:updated", "pullrequest:comment_created"}
	if len(events) != len(want) {
		t.Fatalf("events = %v", events)
	}
	for index, name := range want {
		if events[index] != name {
			t.Errorf("events[%d] = %v, want %s", index, events[index], name)
		}
	}

	// Updating addresses the hook by id with PUT.
	if _, err := SyncWebhook(context.Background(), connection, spec, "{hook-1}"); err != nil {
		t.Fatalf("update: %v", err)
	}
	if method != http.MethodPut || path != "/repositories/acme/infra/hooks/{hook-1}" {
		t.Errorf("update method = %s, path = %s", method, path)
	}
}

func TestBitbucketDiffPaths(t *testing.T) {
	diff := "diff --git a/main.tf b/main.tf\n" +
		"diff --git a/modules/vpc/main.tf b/modules/vpc/main.tf\n" +
		"diff --git a/old.tf b/old.tf\n"
	files := diffPaths(diff)
	if len(files) != 3 || files[1] != "modules/vpc/main.tf" {
		t.Fatalf("files = %v", files)
	}
}

func TestBitbucketDiffRejectsForeignHost(t *testing.T) {
	connection := Connection{Type: TypeBitbucket, APIURL: "https://api.bitbucket.org/2.0", AccessToken: "x"}
	if files := DiffFiles(context.Background(), connection, "http://127.0.0.1:1/diff"); files != nil {
		t.Fatalf("files = %v, want none", files)
	}
}

func TestBitbucketRequiresToken(t *testing.T) {
	_, err := Groups(context.Background(), Connection{Type: TypeBitbucket})
	if err == nil || !strings.Contains(err.Error(), "no access token") {
		t.Fatalf("error = %v", err)
	}
}

func TestBitbucketPullRequestReadsBranchAndDiff(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/pullrequests/7"):
			_, _ = io.WriteString(w, `{"source":{"branch":{"name":"feature"},"commit":{"hash":"sha-feature"}},`+
				`"destination":{"branch":{"name":"main"}},`+
				`"links":{"diff":{"href":"`+server.URL+`/repos/acme/infra/pullrequests/7/diff"}}}`)
		case strings.HasSuffix(r.URL.Path, "/diff"):
			_, _ = io.WriteString(w, "diff --git a/main.tf b/main.tf\n")
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeBitbucket, APIURL: server.URL + bitbucketCloudPath, AccessToken: "bb-token", AllowLocal: true}
	info, err := PullRequest(context.Background(), connection, "https://bitbucket.org/acme/infra.git", 7)
	if err != nil {
		t.Fatalf("pull request: %v", err)
	}
	if info.Branch != "feature" || info.BaseBranch != "main" || info.Commit != "sha-feature" {
		t.Fatalf("info = %+v", info)
	}
	if len(info.Files) != 1 || info.Files[0] != "main.tf" {
		t.Fatalf("files = %v", info.Files)
	}
}

func TestBitbucketPullRequestComments(t *testing.T) {
	var posted, updated map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			_ = json.NewDecoder(r.Body).Decode(&posted)
			_, _ = io.WriteString(w, `{"id":11}`)
		case http.MethodPut:
			_ = json.NewDecoder(r.Body).Decode(&updated)
			w.WriteHeader(http.StatusCreated)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeBitbucket, APIURL: server.URL + bitbucketCloudPath, AccessToken: "bb-token", AllowLocal: true}
	id, err := PostPullRequestComment(context.Background(), connection,
		"https://bitbucket.org/acme/infra.git", 3, "## Terrakube Plan")
	if err != nil || id != "11" {
		t.Fatalf("id = %q, error = %v", id, err)
	}
	if content := posted["content"].(map[string]any)["raw"]; content != "## Terrakube Plan" {
		t.Fatalf("posted = %v", posted)
	}
	if err := UpdatePullRequestComment(context.Background(), connection,
		"https://bitbucket.org/acme/infra.git", 3, "11", "updated"); err != nil {
		t.Fatalf("update: %v", err)
	}
	if content := updated["content"].(map[string]any)["raw"]; content != "updated" {
		t.Fatalf("updated = %v", updated)
	}
}
