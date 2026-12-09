package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const testRepoHookID = "37373737-3737-4737-8737-373737373737"

type sharedStub struct {
	*stubStore
	repoWebhook    store.RepoWebhook
	workspaces     []store.Workspace
	deliveryStatus string
}

func newSharedStub(provider string) *sharedStub {
	stub := newStubStore(provider)
	vcsID := testVCSSID
	repoURL := NormalizeRepository(stub.source)
	return &sharedStub{
		stubStore: stub,
		repoWebhook: store.RepoWebhook{
			ID: testRepoHookID, RepositoryUrl: repoURL,
			WebhookSecret: "shared-secret", VcsID: &vcsID,
		},
		workspaces: []store.Workspace{stub.workspace},
	}
}

func (s *sharedStub) GetRepoWebhook(_ context.Context, id string) (store.RepoWebhook, error) {
	if id != s.repoWebhook.ID {
		return store.RepoWebhook{}, pgx.ErrNoRows
	}
	return s.repoWebhook, nil
}

func (s *sharedStub) ListWorkspacesWithMigratedWebhook(context.Context) ([]store.Workspace, error) {
	return s.workspaces, nil
}

func (s *sharedStub) GetWebhookByWorkspace(_ context.Context, workspaceID string) (store.Webhook, error) {
	if workspaceID != s.webhook.WorkspaceID {
		return store.Webhook{}, pgx.ErrNoRows
	}
	return s.webhook, nil
}

func (s *sharedStub) CreateRepoWebhookDelivery(_ context.Context, _ store.CreateRepoWebhookDeliveryParams) (store.RepoWebhookDelivery, error) {
	return store.RepoWebhookDelivery{ID: "delivery"}, nil
}

func (s *sharedStub) UpdateRepoWebhookDeliveryStatus(_ context.Context, arg store.UpdateRepoWebhookDeliveryStatusParams) error {
	s.deliveryStatus = arg.Status
	return nil
}

func sharedSignature(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func postShared(t *testing.T, handler http.Handler, body string, headers map[string]string) int {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/"+testRepoHookID, strings.NewReader(body))
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Code
}

func TestSharedGitHubPushStartsRunInMigratedWorkspace(t *testing.T) {
	stub := newSharedStub("GITHUB")
	queue := &stubQueue{}
	handler := NewShared(Deps{Store: stub, Queue: queue})

	status := postShared(t, handler, testPushBody, map[string]string{
		"X-GitHub-Event":      "push",
		"X-Hub-Signature-256": sharedSignature(stub.repoWebhook.WebhookSecret, testPushBody),
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if stub.job.Via != "Github" || stub.job.Status != "pending" {
		t.Fatalf("job = %+v", stub.job)
	}
	if len(queue.queued) != 1 || queue.queued[0] != 77 {
		t.Fatalf("queued = %v", queue.queued)
	}
	if stub.deliveryStatus != "DISPATCHED" {
		t.Errorf("delivery status = %q, want DISPATCHED", stub.deliveryStatus)
	}
}

func TestSharedGitHubBadSignatureIsRejected(t *testing.T) {
	stub := newSharedStub("GITHUB")
	queue := &stubQueue{}
	handler := NewShared(Deps{Store: stub, Queue: queue})

	status := postShared(t, handler, testPushBody, map[string]string{
		"X-GitHub-Event":      "push",
		"X-Hub-Signature-256": sharedSignature("wrong-secret", testPushBody),
	})
	if status != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", status)
	}
	if len(queue.queued) != 0 {
		t.Fatalf("queued = %v, want none", queue.queued)
	}
}

func TestSharedGitLabTokenStartsRun(t *testing.T) {
	stub := newSharedStub("GITLAB")
	queue := &stubQueue{}
	handler := NewShared(Deps{Store: stub, Queue: queue})

	body := `{"object_kind":"push","ref":"refs/heads/main","checkout_sha":"abc123",` +
		`"user_username":"octocat","commits":[],` +
		`"project":{"git_http_url":"https://gitlab.com/acme/infra.git"}}`
	status := postShared(t, handler, body, map[string]string{"X-Gitlab-Token": stub.repoWebhook.WebhookSecret})
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(queue.queued) != 1 {
		t.Fatalf("queued = %v, want one run", queue.queued)
	}
}

func TestSharedRepositoryMismatchIsIgnored(t *testing.T) {
	stub := newSharedStub("GITHUB")
	queue := &stubQueue{}
	handler := NewShared(Deps{Store: stub, Queue: queue})

	body := strings.Replace(testPushBody, "acme/infra", "other/repo", 1)
	status := postShared(t, handler, body, map[string]string{
		"X-GitHub-Event":      "push",
		"X-Hub-Signature-256": sharedSignature(stub.repoWebhook.WebhookSecret, body),
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(queue.queued) != 0 {
		t.Fatalf("queued = %v, want none", queue.queued)
	}
}

func TestSharedUnknownRepoWebhookIsAcknowledged(t *testing.T) {
	stub := newSharedStub("GITHUB")
	handler := NewShared(Deps{Store: stub, Queue: &stubQueue{}})

	request := httptest.NewRequest(http.MethodPost, "/38383838-3838-4838-8838-383838383838", strings.NewReader(testPushBody))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
}

func TestSharedBitbucketMultiChangePushStartsRunPerRef(t *testing.T) {
	stub := newSharedStub("BITBUCKET")
	stub.events[0].Branch = ".*"
	queue := &stubQueue{}
	handler := NewShared(Deps{Store: stub, Queue: queue})

	body := `{"repository":{"full_name":"acme/infra",` +
		`"links":{"html":{"href":"https://bitbucket.org/acme/infra"}}},` +
		`"push":{"changes":[` +
		`{"new":{"name":"main","type":"branch","target":{"hash":"abc123","author":{"raw":"Alice <alice@example.com>"}}}},` +
		`{"new":{"name":"feature","type":"branch","target":{"hash":"def456"}}}]},` +
		`"actor":{"display_name":"Alice"}}`
	status := postShared(t, handler, body, map[string]string{
		"X-Event-Key":     "repo:push",
		"X-Hub-Signature": sharedSignature(stub.repoWebhook.WebhookSecret, body),
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(queue.queued) != 2 {
		t.Fatalf("queued = %v, want one run per changed branch", queue.queued)
	}
	if stub.deliveryStatus != "DISPATCHED" {
		t.Errorf("delivery status = %q, want DISPATCHED", stub.deliveryStatus)
	}
}
