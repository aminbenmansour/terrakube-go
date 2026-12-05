package vcs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAzureDiscovery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/_apis/profile/profiles/me":
			_, _ = io.WriteString(w, `{"id":"member-1","displayName":"Alice"}`)
		case "/_apis/accounts":
			if r.URL.Query().Get("memberId") != "member-1" {
				t.Errorf("memberId = %q", r.URL.Query().Get("memberId"))
			}
			_, _ = io.WriteString(w, `{"value":[{"accountName":"acme"}]}`)
		case "/acme/_apis/git/repositories":
			var repos []string
			for index := 0; index < 51; index++ {
				repos = append(repos, fmt.Sprintf(
					`{"name":"repo-%02d","remoteUrl":"https://dev.azure.com/acme/project/_git/repo-%02d",`+
						`"defaultBranch":"refs/heads/main","project":{"name":"project"}}`, index, index))
			}
			_, _ = io.WriteString(w, `{"value":[`+strings.Join(repos, ",")+`]}`)
		case "/acme/project/_apis/git/repositories/repo-01/refs":
			if r.URL.Query().Get("filter") != "heads/" {
				t.Errorf("filter = %q", r.URL.Query().Get("filter"))
			}
			_, _ = io.WriteString(w, `{"value":[{"name":"refs/heads/main"},{"name":"refs/heads/dev"}]}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeAzureDevOps, APIURL: server.URL, AccessToken: "az-token", AllowLocal: true}
	groups, err := Groups(context.Background(), connection)
	if err != nil || len(groups) != 1 || groups[0].ID != "acme" {
		t.Fatalf("groups = %v, error = %v", groups, err)
	}
	page, err := Repositories(context.Background(), connection, "acme", "repo-", 2)
	if err != nil {
		t.Fatalf("repositories: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].FullName != "acme/project/repo-50" || page.HasMore {
		t.Fatalf("page = %+v", page)
	}
	if page.Items[0].DefaultBranch == nil || *page.Items[0].DefaultBranch != "main" || !page.Items[0].PrivateRepo {
		t.Fatalf("repository = %+v", page.Items[0])
	}
	branches, err := Branches(context.Background(), connection, "acme/project/repo-01", 1)
	if err != nil || len(branches.Items) != 2 || branches.Items[0].Name != "main" {
		t.Fatalf("branches = %+v, error = %v", branches, err)
	}
	message, err := Test(context.Background(), connection)
	if err != nil || message != "Connected as Alice" {
		t.Fatalf("test = %q, error = %v", message, err)
	}
}

func TestAzureWebhookSubscriptions(t *testing.T) {
	var bodies []map[string]any
	created, deleted := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/_apis/git/repositories/infra"):
			_, _ = io.WriteString(w, `{"id":"repo-id","project":{"id":"project-id"}}`)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/_apis/hooks/subscriptions"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			bodies = append(bodies, body)
			created++
			_, _ = fmt.Fprintf(w, `{"id":"sub-%d"}`, created)
		case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/_apis/hooks/subscriptions/"):
			deleted++
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	connection := Connection{Type: TypeAzureDevOps, APIURL: server.URL, AccessToken: "az-token", AllowLocal: true}
	spec := WebhookSpec{
		SourceURL:           server.URL + "/acme/project/_git/infra",
		CallbackURL:         "https://tb.example.com/webhook/v2/x",
		Secret:              "s3cr3t",
		Events:              []string{"PUSH", "PULL_REQUEST"},
		PullRequestWorkflow: true,
	}
	remote, err := SyncWebhook(context.Background(), connection, spec, "")
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if remote != "sub-1,sub-2,sub-3,sub-4" || created != 4 {
		t.Fatalf("remote = %q, created = %d", remote, created)
	}
	first := bodies[0]
	if first["eventType"] != "git.push" || first["resourceVersion"] != "1.0" ||
		first["publisherId"] != "tfs" || first["consumerActionId"] != "httpRequest" {
		t.Fatalf("body = %v", first)
	}
	publisher := first["publisherInputs"].(map[string]any)
	if publisher["repository"] != "repo-id" || publisher["projectId"] != "project-id" {
		t.Fatalf("publisher inputs = %v", publisher)
	}
	consumer := first["consumerInputs"].(map[string]any)
	if consumer["url"] != spec.CallbackURL || consumer["httpHeaders"] != "X-Terrakube-Token:s3cr3t" {
		t.Fatalf("consumer inputs = %v", consumer)
	}
	eventTypes := []string{}
	for _, body := range bodies {
		eventTypes = append(eventTypes, body["eventType"].(string))
	}
	want := []string{"git.push", "git.pullrequest.created", "git.pullrequest.updated",
		"ms.vss-code.git-pullrequest-comment-event"}
	for index, eventType := range want {
		if eventTypes[index] != eventType {
			t.Fatalf("event types = %v", eventTypes)
		}
	}

	// An update recreates every subscription before returning the new ids.
	if _, err := SyncWebhook(context.Background(), connection, spec, remote); err != nil {
		t.Fatalf("update: %v", err)
	}
	if deleted != 4 || created != 8 {
		t.Fatalf("deleted = %d, created = %d", deleted, created)
	}
}

func TestAzureRemoveWebhookIgnoresMissingSubscription(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)
	connection := Connection{Type: TypeAzureDevOps, APIURL: server.URL, AccessToken: "az-token", AllowLocal: true}
	if err := DeleteWebhook(context.Background(), connection,
		"https://dev.azure.com/acme/project/_git/infra", "gone-1, gone-2"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestAzurePullRequestRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/_apis/git/repositories/infra"):
			_, _ = io.WriteString(w, `{"id":"repo-id","project":{"id":"project-id"}}`)
		case strings.HasSuffix(r.URL.Path, "/pullRequests/7"):
			_, _ = io.WriteString(w, `{"sourceRefName":"refs/heads/feature",`+
				`"targetRefName":"refs/heads/main","lastMergeSourceCommit":{"commitId":"sha-feature"}}`)
		case strings.HasSuffix(r.URL.Path, "/pullRequests/7/iterations"):
			_, _ = io.WriteString(w, `{"value":[{"id":1},{"id":2}]}`)
		case strings.HasSuffix(r.URL.Path, "/pullRequests/7/iterations/2/changes"):
			if r.URL.Query().Get("$skip") != "0" {
				t.Errorf("skip = %q", r.URL.Query().Get("$skip"))
			}
			_, _ = io.WriteString(w, `{"changeEntries":[`+
				`{"item":{"path":"/modules/vpc/main.tf"}},{"item":{"path":"/docs","isFolder":true}}],`+
				`"nextTop":0,"nextSkip":0}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	connection := Connection{Type: TypeAzureDevOps, APIURL: server.URL, AccessToken: "az-token", AllowLocal: true}
	info, err := PullRequest(context.Background(), connection,
		server.URL+"/acme/project/_git/infra", 7)
	if err != nil {
		t.Fatalf("pull request: %v", err)
	}
	if info.Branch != "feature" || info.BaseBranch != "main" || info.Commit != "sha-feature" {
		t.Fatalf("info = %+v", info)
	}
	if len(info.Files) != 1 || info.Files[0] != "modules/vpc/main.tf" {
		t.Fatalf("files = %v", info.Files)
	}
	if _, err := PostPullRequestComment(context.Background(), connection,
		server.URL+"/acme/project/_git/infra", 7, "hi"); err == nil {
		t.Fatal("azure pull-request comments should be unsupported")
	}
}

func TestParseAzureSource(t *testing.T) {
	cases := map[string]azureRepo{
		"https://dev.azure.com/acme/project/_git/infra": {
			orgBaseURL: "https://dev.azure.com/acme", project: "project", repository: "infra",
		},
		"https://acme@dev.azure.com/acme/project/_git/infra.git": {
			orgBaseURL: "https://dev.azure.com/acme", project: "project", repository: "infra",
		},
		"https://acme.visualstudio.com/project/_git/infra": {
			orgBaseURL: "https://acme.visualstudio.com", project: "project", repository: "infra",
		},
	}
	for source, want := range cases {
		got, err := parseAzureSource(source)
		if err != nil {
			t.Fatalf("%s: %v", source, err)
		}
		if *got != want {
			t.Errorf("%s = %+v, want %+v", source, *got, want)
		}
	}
	if _, err := parseAzureSource("https://dev.azure.com/acme"); err == nil {
		t.Fatal("a two-segment URL should be rejected")
	}
	if _, _, _, err := azureRepositoryName("acme/infra"); err == nil {
		t.Fatal("a two-segment repository name should be rejected")
	}
}
