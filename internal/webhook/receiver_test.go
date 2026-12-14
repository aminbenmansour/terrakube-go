package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const (
	testHookID   = "31313131-3131-4131-8131-313131313131"
	testWSID     = "32323232-3232-4232-8232-323232323232"
	testVCSSID   = "33333333-3333-4333-8333-333333333333"
	testOrgID    = "34343434-3434-4434-8434-343434343434"
	testTplID    = "35353535-3535-4535-8535-353535353535"
	testPushBody = `{"ref":"refs/heads/main","after":"abc123",` +
		`"head_commit":{"id":"abc123"},` +
		`"commits":[{"id":"abc123","added":["modules/vpc/main.tf"],"removed":[],"modified":[]}],` +
		`"sender":{"login":"octocat"},` +
		`"repository":{"clone_url":"https://github.com/acme/infra.git","html_url":"https://github.com/acme/infra"}}`
)

type stubStore struct {
	store.Querier
	provider   string
	source     string
	webhook    store.Webhook
	workspace  store.Workspace
	events     []store.WebhookEvent
	template   store.Template
	deliveries map[string]bool
	job        store.CreateJobParams
	prDetails  *store.SetJobPRDetailsParams
	lock       *store.SetWorkspaceLockParams
	apiURL     string
	steps      int
	queued     []int64
	failed     bool
}

func writeJSONBody(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}

func newStubStore(provider string) *stubStore {
	source := "https://github.com/acme/infra.git"
	switch provider {
	case "GITLAB":
		source = "https://gitlab.com/acme/infra.git"
	case "BITBUCKET":
		source = "https://bitbucket.org/acme/infra.git"
	case "AZURE_DEVOPS":
		source = "https://dev.azure.com/acme/infra/_git/infra"
	}
	vcsID := testVCSSID
	return &stubStore{
		provider: provider,
		source:   source,
		webhook:  store.Webhook{ID: testHookID, WorkspaceID: testWSID},
		workspace: store.Workspace{
			ID: testWSID, OrganizationID: testOrgID, VcsID: &vcsID, Source: &source,
		},
		template: store.Template{ID: testTplID, OrganizationID: testOrgID},
		events: []store.WebhookEvent{{
			ID: "36363636-3636-4636-8636-363636363636", WebhookID: testHookID,
			Branch: "main", Path: "modules/**", PathType: "PATTERN", Event: "PUSH",
			TemplateID: testTplID, Priority: 1,
		}},
		deliveries: map[string]bool{},
	}
}

func (s *stubStore) GetWebhook(_ context.Context, id string) (store.Webhook, error) {
	if id != s.webhook.ID {
		return store.Webhook{}, pgx.ErrNoRows
	}
	return s.webhook, nil
}

func (s *stubStore) GetWorkspace(_ context.Context, id string) (store.Workspace, error) {
	if id != s.workspace.ID {
		return store.Workspace{}, pgx.ErrNoRows
	}
	return s.workspace, nil
}

func (s *stubStore) GetVCS(_ context.Context, id string) (store.Vc, error) {
	if id != testVCSSID {
		return store.Vc{}, pgx.ErrNoRows
	}
	token := "test-token"
	vcsRow := store.Vc{ID: testVCSSID, OrganizationID: testOrgID, VcsType: s.provider, AccessToken: &token}
	if s.apiURL != "" {
		vcsRow.ApiUrl = &s.apiURL
	}
	return vcsRow, nil
}

func (s *stubStore) SetJobPRDetails(_ context.Context, arg store.SetJobPRDetailsParams) (store.Job, error) {
	s.prDetails = &arg
	return store.Job{ID: arg.ID}, nil
}

func (s *stubStore) SetWorkspaceLock(_ context.Context, arg store.SetWorkspaceLockParams) (store.Workspace, error) {
	s.lock = &arg
	return store.Workspace{ID: arg.ID, Locked: arg.Locked, LockDescription: arg.LockDescription}, nil
}

func (s *stubStore) ListWebhookEvents(_ context.Context, id string) ([]store.WebhookEvent, error) {
	if id != s.webhook.ID {
		return nil, nil
	}
	return s.events, nil
}

func (s *stubStore) GetTemplate(_ context.Context, id string) (store.Template, error) {
	if id != s.template.ID {
		return store.Template{}, pgx.ErrNoRows
	}
	return s.template, nil
}

func (s *stubStore) CreateJob(_ context.Context, arg store.CreateJobParams) (store.Job, error) {
	s.job = arg
	return store.Job{ID: 77, WorkspaceID: arg.WorkspaceID, Tcl: arg.Tcl}, nil
}

func (s *stubStore) CreateStep(_ context.Context, _ store.CreateStepParams) (store.Step, error) {
	s.steps++
	return store.Step{}, nil
}

func (s *stubStore) SetWorkspaceLastJob(_ context.Context, _ store.SetWorkspaceLastJobParams) error {
	return nil
}

func (s *stubStore) UpdateJobStatus(_ context.Context, arg store.UpdateJobStatusParams) (store.Job, error) {
	s.failed = arg.Status == "failed"
	return store.Job{ID: arg.ID, Status: arg.Status}, nil
}

func (s *stubStore) RecordWebhookDelivery(_ context.Context, arg store.RecordWebhookDeliveryParams) (int64, error) {
	key := arg.WebhookID + "/" + arg.DeliveryID
	if s.deliveries[key] {
		return 0, nil
	}
	s.deliveries[key] = true
	return 1, nil
}

func (s *stubStore) DeleteWebhookDelivery(_ context.Context, arg store.DeleteWebhookDeliveryParams) error {
	delete(s.deliveries, arg.WebhookID+"/"+arg.DeliveryID)
	return nil
}

func (s *stubStore) PruneWebhookDeliveries(context.Context) error { return nil }

type stubQueue struct {
	queued []int64
}

func (q *stubQueue) EnqueueJob(_ context.Context, jobID int64, _ *string) (string, error) {
	q.queued = append(q.queued, jobID)
	return "1-0", nil
}

func githubSignature(workspaceID string, body string) string {
	secret := base64.StdEncoding.EncodeToString([]byte(workspaceID))
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func post(t *testing.T, handler http.Handler, body string, headers map[string]string) int {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/"+testHookID, strings.NewReader(body))
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Code
}

func TestGitHubPushStartsRun(t *testing.T) {
	stub := newStubStore("GITHUB")
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue})

	status := post(t, handler, testPushBody, map[string]string{
		"X-GitHub-Event":      "push",
		"X-GitHub-Delivery":   "delivery-1",
		"X-Hub-Signature-256": githubSignature(testWSID, testPushBody),
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if stub.job.Via != "Github" || stub.job.Status != "pending" || !stub.job.Refresh || !stub.job.PlanChanges {
		t.Fatalf("job = %+v", stub.job)
	}
	if stub.job.OverrideBranch == nil || *stub.job.OverrideBranch != "main" {
		t.Fatalf("override branch = %v", stub.job.OverrideBranch)
	}
	if stub.job.CommitID == nil || *stub.job.CommitID != "abc123" {
		t.Fatalf("commit = %v", stub.job.CommitID)
	}
	if stub.job.TemplateReference == nil || *stub.job.TemplateReference != testTplID {
		t.Fatalf("template = %v", stub.job.TemplateReference)
	}
	if stub.job.CreatedBy == nil || *stub.job.CreatedBy != "octocat" {
		t.Fatalf("created by = %v", stub.job.CreatedBy)
	}
	if stub.steps != 3 || len(queue.queued) != 1 || queue.queued[0] != 77 {
		t.Fatalf("steps = %d, queued = %v", stub.steps, queue.queued)
	}
}

func TestGitHubWebhookNormalizesTheRunCreator(t *testing.T) {
	stub := newStubStore("GITHUB")
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue})
	body := strings.Replace(testPushBody, `"octocat"`, `"  octocat  "`, 1)

	status := post(t, handler, body, map[string]string{
		"X-GitHub-Event":      "push",
		"X-GitHub-Delivery":   "delivery-2",
		"X-Hub-Signature-256": githubSignature(testWSID, body),
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if stub.job.CreatedBy == nil || *stub.job.CreatedBy != "octocat" {
		t.Fatalf("created by = %v, want the trimmed actor", stub.job.CreatedBy)
	}
}

func TestGitHubBadOrMissingSignatureIsRejected(t *testing.T) {
	for name, headers := range map[string]map[string]string{
		"missing": {"X-GitHub-Event": "push"},
		"wrong": {
			"X-GitHub-Event":      "push",
			"X-Hub-Signature-256": githubSignature("someone-else", testPushBody),
		},
	} {
		t.Run(name, func(t *testing.T) {
			stub := newStubStore("GITHUB")
			handler := New(Deps{Store: stub, Queue: &stubQueue{}})
			if status := post(t, handler, testPushBody, headers); status != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", status)
			}
			if stub.job.WorkspaceID != "" || len(stub.deliveries) != 0 {
				t.Fatalf("created job or delivery for an unsigned request: %+v / %+v", stub.job, stub.deliveries)
			}
		})
	}
}

// TestGitHubUsesTheConfiguredV1Secret proves the workspace id stops being the
// v1 credential once a secret is configured.
func TestGitHubUsesTheConfiguredV1Secret(t *testing.T) {
	sign := func(secret, body string) string {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(body))
		return "sha256=" + hex.EncodeToString(mac.Sum(nil))
	}
	stub := newStubStore("GITHUB")
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue, V1Secret: "operator-secret"})

	workspaceID := base64.StdEncoding.EncodeToString([]byte(testWSID))
	if status := post(t, handler, testPushBody, map[string]string{
		"X-GitHub-Event":      "push",
		"X-Hub-Signature-256": sign(workspaceID, testPushBody),
	}); status != http.StatusUnauthorized {
		t.Fatalf("workspace-id signature status = %d, want 401", status)
	}
	if status := post(t, handler, testPushBody, map[string]string{
		"X-GitHub-Event":      "push",
		"X-Hub-Signature-256": sign("operator-secret", testPushBody),
	}); status != http.StatusOK {
		t.Fatalf("configured-secret status = %d, want 200", status)
	}
	if len(queue.queued) != 1 {
		t.Fatalf("queued = %v, want one run", queue.queued)
	}
}

func TestGitLabPushRequiresTheToken(t *testing.T) {
	body := `{"object_kind":"push","ref":"refs/heads/main","checkout_sha":"def456",` +
		`"user_username":"alice","commits":[{"id":"def456","added":["modules/vpc/main.tf"]}],` +
		`"project":{"git_http_url":"https://gitlab.com/acme/infra.git"}}`
	secret := base64.StdEncoding.EncodeToString([]byte(testWSID))

	stub := newStubStore("GITLAB")
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue})
	status := post(t, handler, body, map[string]string{
		"X-Gitlab-Token":      secret,
		"X-Gitlab-Event-UUID": "event-1",
	})
	if status != http.StatusOK || stub.job.Via != "Gitlab" || len(queue.queued) != 1 {
		t.Fatalf("status = %d, job = %+v, queued = %v", status, stub.job, queue.queued)
	}

	rejected := newStubStore("GITLAB")
	if status := post(t, New(Deps{Store: rejected, Queue: &stubQueue{}}), body,
		map[string]string{"X-Gitlab-Token": "wrong"}); status != http.StatusUnauthorized {
		t.Fatalf("wrong token status = %d, want 401", status)
	}
	if rejected.job.WorkspaceID != "" || len(rejected.deliveries) != 0 {
		t.Fatalf("wrong token created a job or delivery")
	}
}

func TestReplayedDeliveryStartsOneRun(t *testing.T) {
	stub := newStubStore("GITHUB")
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue})
	headers := map[string]string{
		"X-GitHub-Event":      "push",
		"X-GitHub-Delivery":   "delivery-1",
		"X-Hub-Signature-256": githubSignature(testWSID, testPushBody),
	}
	if status := post(t, handler, testPushBody, headers); status != http.StatusOK {
		t.Fatalf("first status = %d", status)
	}
	if status := post(t, handler, testPushBody, headers); status != http.StatusOK {
		t.Fatalf("replay status = %d", status)
	}
	if len(queue.queued) != 1 {
		t.Fatalf("queued = %v, want one run", queue.queued)
	}
}

func TestUnmatchedRepositoryIsAcknowledgedWithoutARun(t *testing.T) {
	stub := newStubStore("GITHUB")
	stub.source = "https://github.com/acme/other.git"
	stub.workspace.Source = &stub.source
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue})

	status := post(t, handler, testPushBody, map[string]string{
		"X-GitHub-Event":      "push",
		"X-GitHub-Delivery":   "delivery-2",
		"X-Hub-Signature-256": githubSignature(testWSID, testPushBody),
	})
	if status != http.StatusOK || len(queue.queued) != 0 {
		t.Fatalf("status = %d, queued = %v", status, queue.queued)
	}
}

func TestBranchAndPathMustMatchTheTrigger(t *testing.T) {
	for name, configure := range map[string]func(*stubStore){
		"branch": func(s *stubStore) { s.events[0].Branch = "release/.*" },
		"path":   func(s *stubStore) { s.events[0].Path = "*.md" },
		"event":  func(s *stubStore) { s.events[0].Event = "PULL_REQUEST" },
	} {
		t.Run(name, func(t *testing.T) {
			stub := newStubStore("GITHUB")
			configure(stub)
			queue := &stubQueue{}
			handler := New(Deps{Store: stub, Queue: queue})
			status := post(t, handler, testPushBody, map[string]string{
				"X-GitHub-Event":      "push",
				"X-GitHub-Delivery":   "delivery-3",
				"X-Hub-Signature-256": githubSignature(testWSID, testPushBody),
			})
			if status != http.StatusOK || len(queue.queued) != 0 {
				t.Fatalf("status = %d, queued = %v", status, queue.queued)
			}
		})
	}
}

func TestPingIsAcknowledgedWithoutARun(t *testing.T) {
	stub := newStubStore("GITHUB")
	body := `{"zen":"Keep it logically awesome."}`
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue})
	status := post(t, handler, body, map[string]string{
		"X-GitHub-Event":      "ping",
		"X-Hub-Signature-256": githubSignature(testWSID, body),
	})
	if status != http.StatusOK || len(queue.queued) != 0 {
		t.Fatalf("status = %d, queued = %v", status, queue.queued)
	}
}

const testPullRequestBody = `{"action":"opened","number":42,` +
	`"pull_request":{"head":{"ref":"feature","sha":"def456"},"base":{"ref":"develop"}},` +
	`"sender":{"login":"octocat"},` +
	`"repository":{"clone_url":"https://github.com/acme/infra.git","html_url":"https://github.com/acme/infra"}}`

func TestPullRequestBaseBranchFilter(t *testing.T) {
	cases := []struct {
		name    string
		filter  bool
		wantRun bool
	}{
		{"filter off runs the pull request", false, true},
		{"filter on skips another target", true, false},
	}
	for _, tc := range cases {
		stub := newStubStore("GITHUB")
		queue := &stubQueue{}
		stub.workspace.Branch = stringPtr("main")
		stub.events[0] = store.WebhookEvent{
			ID: "37373737-3737-4737-8737-373737373737", WebhookID: testHookID,
			Branch: "feature", Path: "*", PathType: "PATTERN", Event: "PULL_REQUEST",
			TemplateID: testTplID, Priority: 1,
		}
		handler := New(Deps{Store: stub, Queue: queue, PRBaseBranchFilter: tc.filter})

		status := post(t, handler, testPullRequestBody, map[string]string{
			"X-GitHub-Event":      "pull_request",
			"X-GitHub-Delivery":   "delivery-pr-" + tc.name,
			"X-Hub-Signature-256": githubSignature(testWSID, testPullRequestBody),
		})
		if status != http.StatusOK {
			t.Fatalf("%s: status = %d", tc.name, status)
		}
		if got := stub.job.Via != ""; got != tc.wantRun {
			t.Errorf("%s: started run = %v, want %v", tc.name, got, tc.wantRun)
		}
		if tc.wantRun && len(queue.queued) != 1 {
			t.Errorf("%s: queued = %v, want one job", tc.name, queue.queued)
		}
	}
}

func TestAzurePullRequestReadsTheTargetBranchWhenTheDeliveryOmitsIt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/_apis/git/repositories/infra"):
			writeJSONBody(w, `{"id":"repo-1","project":{"id":"project-1"}}`)
		case strings.HasSuffix(r.URL.Path, "/pullRequests/5"):
			writeJSONBody(w, `{"sourceRefName":"refs/heads/feature",
				"targetRefName":"refs/heads/main","lastMergeSourceCommit":{"commitId":"def"}}`)
		case strings.HasSuffix(r.URL.Path, "/pullRequests/5/iterations"):
			writeJSONBody(w, `{"value":[]}`)
		default:
			t.Errorf("unexpected request %s", r.URL.String())
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	stub := newStubStore("AZURE_DEVOPS")
	source := server.URL + "/acme/infra/_git/infra"
	stub.workspace.Source = &source
	stub.workspace.Branch = stringPtr("main")
	stub.events[0] = store.WebhookEvent{
		ID: "38383838-3838-4838-8838-383838383838", WebhookID: testHookID,
		Branch: "feature", Path: "*", PathType: "PATTERN", Event: "PULL_REQUEST",
		TemplateID: testTplID, Priority: 1,
	}
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue, VCSAllowLocal: true, PRBaseBranchFilter: true})
	body := `{"eventType":"git.pullrequest.updated","resource":{"pullRequestId":5,` +
		`"sourceRefName":"refs/heads/feature",` +
		`"lastMergeSourceCommit":{"commitId":"def"},` +
		`"repository":{"id":"repo-1","webUrl":"` + source + `"}}}`

	status := post(t, handler, body, map[string]string{
		"X-Terrakube-Token": base64.StdEncoding.EncodeToString([]byte(testWSID)),
	})
	if status != http.StatusOK || stub.job.Via == "" || len(queue.queued) != 1 {
		t.Fatalf("status = %d, job = %+v, queued = %v", status, stub.job, queue.queued)
	}
}
