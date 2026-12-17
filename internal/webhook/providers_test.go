package webhook

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const azurePushBody = `{"eventType":"git.push","resource":{` +
	`"refUpdates":[{"name":"refs/heads/main","newObjectId":"abc123"}],` +
	`"repository":{"webUrl":"https://dev.azure.com/acme/infra/_git/infra"},` +
	`"pushedBy":{"displayName":"Alice"},` +
	`"commits":[{"commitId":"abc123","changes":[{"item":{"path":"/modules/vpc/main.tf"}}]}]}}`

const testBitbucketPushBody = `{"repository":{"full_name":"acme/infra",` +
	`"links":{"html":{"href":"https://bitbucket.org/acme/infra"}}},` +
	`"push":{"changes":[{"new":{"name":"main","type":"branch",` +
	`"target":{"hash":"abc123","author":{"raw":"Alice <alice@example.com>"}}}}]},` +
	`"actor":{"display_name":"Alice"}}`

func TestBitbucketPushStartsRun(t *testing.T) {
	stub := newStubStore("BITBUCKET")
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue})

	status := post(t, handler, testBitbucketPushBody, map[string]string{
		"X-Event-Key":     "repo:push",
		"X-Hub-Signature": githubSignature(testWSID, testBitbucketPushBody),
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if stub.job.Via != "Bitbucket" || stub.job.Status != "pending" || len(queue.queued) != 1 {
		t.Fatalf("job = %+v, queued = %v", stub.job, queue.queued)
	}
	if stub.job.OverrideBranch == nil || *stub.job.OverrideBranch != "main" {
		t.Fatalf("override branch = %v", stub.job.OverrideBranch)
	}
	if stub.job.CommitID == nil || *stub.job.CommitID != "abc123" {
		t.Fatalf("commit = %v", stub.job.CommitID)
	}
	// The commit author's email wins over the actor's display name.
	if stub.job.CreatedBy == nil || *stub.job.CreatedBy != "alice@example.com" {
		t.Fatalf("created by = %v", stub.job.CreatedBy)
	}
}

func TestBitbucketBadSignatureIsRejected(t *testing.T) {
	stub := newStubStore("BITBUCKET")
	handler := New(Deps{Store: stub, Queue: &stubQueue{}})
	status := post(t, handler, testBitbucketPushBody, map[string]string{
		"X-Event-Key":     "repo:push",
		"X-Hub-Signature": githubSignature("someone-else", testBitbucketPushBody),
	})
	if status != http.StatusUnauthorized || stub.job.WorkspaceID != "" {
		t.Fatalf("status = %d, job = %+v", status, stub.job)
	}
}

func TestBitbucketCommentStartsPlan(t *testing.T) {
	body := `{"repository":{"full_name":"acme/infra",` +
		`"links":{"html":{"href":"https://bitbucket.org/acme/infra"}}},` +
		`"pullrequest":{"id":42,"source":{"branch":{"name":"feature"},"commit":{"hash":"def456"}},` +
		`"destination":{"branch":{"name":"main"}}},` +
		`"comment":{"id":1,"content":{"raw":"terrakube plan"},` +
		`"user":{"display_name":"Alice"}}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/pullrequests/42") {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, `{"source":{"branch":{"name":"feature"},"commit":{"hash":"def456"}},`+
			`"destination":{"branch":{"name":"main"}},"links":{"diff":{"href":""}}}`)
	}))
	t.Cleanup(server.Close)

	stub := newStubStore("BITBUCKET")
	stub.apiURL = server.URL + "/api.bitbucket.org/2.0"
	stub.events = []store.WebhookEvent{prTrigger(true, true)}
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue})

	status := post(t, handler, body, map[string]string{
		"X-Event-Key":     "pullrequest:comment_created",
		"X-Hub-Signature": githubSignature(testWSID, body),
	})
	if status != http.StatusOK || len(queue.queued) != 1 {
		t.Fatalf("status = %d, queued = %v", status, queue.queued)
	}
	if stub.prDetails == nil || stub.prDetails.PrNumber == nil || *stub.prDetails.PrNumber != 42 {
		t.Fatalf("pr details = %+v", stub.prDetails)
	}
	if stub.job.OverrideBranch == nil || *stub.job.OverrideBranch != "feature" {
		t.Fatalf("override branch = %v", stub.job.OverrideBranch)
	}
}

func TestAzurePushStartsRun(t *testing.T) {
	stub := newStubStore("AZURE_DEVOPS")
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue})

	status := post(t, handler, azurePushBody, map[string]string{
		"X-Terrakube-Token": base64.StdEncoding.EncodeToString([]byte(testWSID)),
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if stub.job.Via != "AzureDevops" || len(queue.queued) != 1 {
		t.Fatalf("job = %+v, queued = %v", stub.job, queue.queued)
	}
	if stub.job.OverrideBranch == nil || *stub.job.OverrideBranch != "main" {
		t.Fatalf("override branch = %v", stub.job.OverrideBranch)
	}
	if stub.job.CreatedBy == nil || *stub.job.CreatedBy != "Alice" {
		t.Fatalf("created by = %v", stub.job.CreatedBy)
	}
}

func TestAzureWrongTokenIsRejected(t *testing.T) {
	stub := newStubStore("AZURE_DEVOPS")
	handler := New(Deps{Store: stub, Queue: &stubQueue{}})
	status := post(t, handler, `{"eventType":"git.push","resource":{}}`,
		map[string]string{"X-Terrakube-Token": "wrong"})
	if status != http.StatusUnauthorized || stub.job.WorkspaceID != "" {
		t.Fatalf("status = %d, job = %+v", status, stub.job)
	}
}

func TestSharedBitbucketPushStartsRun(t *testing.T) {
	stub := newSharedStub("BITBUCKET")
	queue := &stubQueue{}
	handler := NewShared(Deps{Store: stub, Queue: queue})

	status := postShared(t, handler, testBitbucketPushBody, map[string]string{
		"X-Event-Key":     "repo:push",
		"X-Hub-Signature": sharedSignature(stub.repoWebhook.WebhookSecret, testBitbucketPushBody),
	})
	if status != http.StatusOK || len(queue.queued) != 1 {
		t.Fatalf("status = %d, queued = %v", status, queue.queued)
	}
	if stub.job.Via != "Bitbucket" {
		t.Fatalf("via = %q", stub.job.Via)
	}
}

func TestSharedAzurePushStartsRun(t *testing.T) {
	stub := newSharedStub("AZURE_DEVOPS")
	queue := &stubQueue{}
	handler := NewShared(Deps{Store: stub, Queue: queue})

	status := postShared(t, handler, azurePushBody, map[string]string{
		"X-Terrakube-Token": stub.repoWebhook.WebhookSecret,
	})
	if status != http.StatusOK || len(queue.queued) != 1 {
		t.Fatalf("status = %d, queued = %v", status, queue.queued)
	}
	if stub.job.Via != "AzureDevops" {
		t.Fatalf("via = %q", stub.job.Via)
	}
}

const bitbucketApplyCommentBody = `{"repository":{"full_name":"acme/infra",` +
	`"links":{"html":{"href":"https://bitbucket.org/acme/infra"}}},` +
	`"pullrequest":{"id":42,"source":{"branch":{"name":"feature"},"commit":{"hash":"def456"}},` +
	`"destination":{"branch":{"name":"main"}}},` +
	`"comment":{"id":1,"content":{"raw":"terrakube apply"},` +
	`"user":{"display_name":"Alice","uuid":"{11111111-2222-3333-4444-555555555555}"}}}`

func TestBitbucketApplyCommentChecksTheAuthorPermission(t *testing.T) {
	for _, tc := range []struct {
		name       string
		permission string
		wantRun    bool
	}{
		{name: "write", permission: "write", wantRun: true},
		{name: "read", permission: "read", wantRun: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case strings.Contains(r.URL.Path, "/permissions/repositories/"):
					if got := r.URL.Query().Get("q"); !strings.Contains(got, "{11111111-2222-3333-4444-555555555555}") {
						t.Errorf("permission query = %q, want the author uuid", got)
					}
					_, _ = io.WriteString(w, `{"values":[{"user":{"uuid":"{11111111-2222-3333-4444-555555555555}"},`+
						`"permission":"`+tc.permission+`"}]}`)
				case strings.HasSuffix(r.URL.Path, "/pullrequests/42"):
					_, _ = io.WriteString(w, `{"source":{"branch":{"name":"feature"},"commit":{"hash":"def456"}},`+
						`"destination":{"branch":{"name":"main"}},"links":{"diff":{"href":""}}}`)
				default:
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(server.Close)

			stub := newStubStore("BITBUCKET")
			stub.apiURL = server.URL + "/api.bitbucket.org/2.0"
			stub.events = []store.WebhookEvent{prTrigger(true, true)}
			stub.workspace.DefaultTemplate = stringPtr(testTplID)
			queue := &stubQueue{}
			handler := New(Deps{Store: stub, Queue: queue, VCSAllowLocal: true})

			status := post(t, handler, bitbucketApplyCommentBody, map[string]string{
				"X-Event-Key":     "pullrequest:comment_created",
				"X-Hub-Signature": githubSignature(testWSID, bitbucketApplyCommentBody),
			})
			if status != http.StatusOK {
				t.Fatalf("status = %d", status)
			}
			if got := len(queue.queued) == 1; got != tc.wantRun {
				t.Fatalf("queued = %v, want run = %v", queue.queued, tc.wantRun)
			}
			if !tc.wantRun && stub.lock != nil {
				t.Errorf("lock = %+v, want none", stub.lock)
			}
		})
	}
}

func TestBitbucketApplyCommentWithoutAUserUUIDIsRefused(t *testing.T) {
	body := strings.Replace(bitbucketApplyCommentBody,
		`,"uuid":"{11111111-2222-3333-4444-555555555555}"`, "", 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/pullrequests/42") {
			_, _ = io.WriteString(w, `{"source":{"branch":{"name":"feature"},"commit":{"hash":"def456"}},`+
				`"destination":{"branch":{"name":"main"}},"links":{"diff":{"href":""}}}`)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	stub := newStubStore("BITBUCKET")
	stub.apiURL = server.URL + "/api.bitbucket.org/2.0"
	stub.events = []store.WebhookEvent{prTrigger(true, true)}
	stub.workspace.DefaultTemplate = stringPtr(testTplID)
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue, VCSAllowLocal: true})

	status := post(t, handler, body, map[string]string{
		"X-Event-Key":     "pullrequest:comment_created",
		"X-Hub-Signature": githubSignature(testWSID, body),
	})
	if status != http.StatusOK || len(queue.queued) != 0 {
		t.Fatalf("status = %d, queued = %v, want no run", status, queue.queued)
	}
}

func TestBitbucketMultiChangePushFansOut(t *testing.T) {
	body := `{"repository":{"full_name":"acme/infra",` +
		`"links":{"html":{"href":"https://bitbucket.org/acme/infra"},` +
		`"self":{"href":"https://api.bitbucket.org/2.0/repositories/acme/infra/"}}},` +
		`"push":{"changes":[` +
		`{"new":{"name":"main","type":"branch","target":{"hash":"abc123","author":{"raw":"Alice <alice@example.com>"}}}},` +
		`{"new":{"name":"v1.0.0","type":"tag","target":{"hash":"def456"}}},` +
		`{"new":{"name":"feature","type":"branch","target":{"hash":"fed789"}}}]},` +
		`"actor":{"display_name":"Alice"}}`

	deliveries, handled := parseBitbucketDeliveries("repo:push", []byte(body))
	if !handled || len(deliveries) != 3 {
		t.Fatalf("deliveries = %d (handled %v), want 3", len(deliveries), handled)
	}
	if deliveries[0].Event != eventPush || deliveries[0].Branch != "main" || deliveries[0].Commit != "abc123" {
		t.Errorf("first delivery = %+v, want main push abc123", deliveries[0])
	}
	if want := "https://api.bitbucket.org/2.0/repositories/acme/infra/diff/abc123"; deliveries[0].DiffURL != want {
		t.Errorf("new-branch diff url = %q, want %q", deliveries[0].DiffURL, want)
	}
	if deliveries[1].Event != eventRelease || deliveries[1].ReleaseTag != "v1.0.0" {
		t.Errorf("tag delivery = %+v, want release v1.0.0", deliveries[1])
	}
	if deliveries[2].Event != eventPush || deliveries[2].Branch != "feature" {
		t.Errorf("third delivery = %+v, want feature push", deliveries[2])
	}

	// v1 starts one run per delivery and prefers a branch push.
	single, handled := parseBitbucket("repo:push", []byte(body))
	if !handled || single.Event != eventPush || single.Branch != "main" {
		t.Fatalf("v1 delivery = %+v, want the main push", single)
	}
}

func TestPullRequestDeliveriesCarryTheTargetBranch(t *testing.T) {
	github := `{"action":"opened","number":42,` +
		`"pull_request":{"head":{"ref":"feature","sha":"def"},"base":{"ref":"develop"}},` +
		`"repository":{"clone_url":"https://github.com/acme/infra.git"}}`
	gitlab := `{"object_kind":"merge_request","object_attributes":{"iid":9,"action":"open",` +
		`"source_branch":"feature","target_branch":"develop","last_commit":{"id":"def"}},` +
		`"project":{"git_http_url":"https://gitlab.com/acme/infra.git"}}`
	bitbucket := `{"repository":{"full_name":"acme/infra",` +
		`"links":{"html":{"href":"https://bitbucket.org/acme/infra"}}},` +
		`"pullrequest":{"id":7,"source":{"branch":{"name":"feature"},"commit":{"hash":"def"}},` +
		`"destination":{"branch":{"name":"develop"}},"links":{"diff":{"href":""}}}}`
	azure := `{"eventType":"git.pullrequest.created","resource":{"pullRequestId":5,` +
		`"sourceRefName":"refs/heads/feature","targetRefName":"refs/heads/develop",` +
		`"lastMergeSourceCommit":{"commitId":"def"},` +
		`"repository":{"webUrl":"https://dev.azure.com/acme/infra/_git/infra"}}}`

	cases := []struct {
		name string
		got  Delivery
	}{
		{"github", func() Delivery { d, _ := parseGitHub("pull_request", []byte(github)); return d }()},
		{"gitlab", func() Delivery { d, _ := parseGitLab([]byte(gitlab)); return d }()},
		{"bitbucket", func() Delivery { d, _ := parseBitbucket("pullrequest:created", []byte(bitbucket)); return d }()},
		{"azure", func() Delivery { d, _ := parseAzure([]byte(azure)); return d }()},
	}
	for _, tc := range cases {
		if tc.got.BaseBranch != "develop" {
			t.Errorf("%s: base branch = %q, want develop", tc.name, tc.got.BaseBranch)
		}
		if tc.got.Branch != "feature" {
			t.Errorf("%s: branch = %q, want the head branch feature", tc.name, tc.got.Branch)
		}
	}
}
