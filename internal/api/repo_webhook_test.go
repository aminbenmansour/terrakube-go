package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	vcsprovider "github.com/aminbenmansour/terrakube-go/internal/vcs"
)

func (s *stubQuerier) GetRepoWebhookByURL(_ context.Context, url string) (store.RepoWebhook, error) {
	for _, hook := range s.repoWebhooks {
		if hook.RepositoryUrl == url {
			return hook, nil
		}
	}
	return store.RepoWebhook{}, pgx.ErrNoRows
}

func (s *stubQuerier) CreateRepoWebhook(_ context.Context, arg store.CreateRepoWebhookParams) (store.RepoWebhook, error) {
	hook := store.RepoWebhook{
		ID: arg.ID, RepositoryUrl: arg.RepositoryUrl, RemoteHookID: arg.RemoteHookID,
		WebhookSecret: arg.WebhookSecret, VcsID: arg.VcsID,
	}
	s.repoWebhooks = append(s.repoWebhooks, hook)
	return hook, nil
}

func (s *stubQuerier) UpdateRepoWebhookRemoteHook(_ context.Context, arg store.UpdateRepoWebhookRemoteHookParams) (store.RepoWebhook, error) {
	for i := range s.repoWebhooks {
		if s.repoWebhooks[i].ID == arg.ID {
			s.repoWebhooks[i].RemoteHookID = arg.RemoteHookID
			return s.repoWebhooks[i], nil
		}
	}
	return store.RepoWebhook{}, pgx.ErrNoRows
}

func (s *stubQuerier) DeleteRepoWebhook(_ context.Context, id string) error {
	kept := s.repoWebhooks[:0]
	for _, hook := range s.repoWebhooks {
		if hook.ID != id {
			kept = append(kept, hook)
		}
	}
	s.repoWebhooks = kept
	return nil
}

func (s *stubQuerier) ListRepoWebhooksByVCS(_ context.Context, id *string) ([]store.RepoWebhook, error) {
	var out []store.RepoWebhook
	for _, hook := range s.repoWebhooks {
		if hook.VcsID != nil && *hook.VcsID == *id {
			out = append(out, hook)
		}
	}
	return out, nil
}

func (s *stubQuerier) UpdateRepoWebhookVCS(_ context.Context, arg store.UpdateRepoWebhookVCSParams) (store.RepoWebhook, error) {
	for i, hook := range s.repoWebhooks {
		if hook.ID == arg.ID {
			s.repoWebhooks[i].VcsID = arg.VcsID
			return s.repoWebhooks[i], nil
		}
	}
	return store.RepoWebhook{}, pgx.ErrNoRows
}

func (s *stubQuerier) ListWorkspacesWithMigratedWebhook(context.Context) ([]store.Workspace, error) {
	var migrated []store.Workspace
	for _, workspace := range s.workspaces {
		for _, hook := range s.webhooks {
			if hook.WorkspaceID == workspace.ID && hook.MigratedV2 {
				migrated = append(migrated, workspace)
				break
			}
		}
	}
	return migrated, nil
}

func TestMigratedWebhookRegistersOneSharedHook(t *testing.T) {
	hooks := &fakeHooks{}
	server := hooks.server(t)
	stub := webhookWriteStub(server.URL)
	h := New(Deps{Store: stub, PublicURL: "https://terrakube.example.com", VCSAllowLocal: true})
	base := "/organization/" + vcsOrgID + "/workspace/" + vcsWSID + "/webhook"

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, base,
		strings.NewReader(`{"data":{"type":"webhook","id":"`+webhookID+`","attributes":{"migratedV2":true}}}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create webhook = %d; body = %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, base+"/"+webhookID+"/events",
		strings.NewReader(`{"data":{"type":"webhook_event","id":"`+webhookEventID+`","attributes":{`+
			`"event":"PUSH","branch":"main","path":"**","pathType":"PATTERN",`+
			`"templateId":"`+webhookTemplateID+`","priority":1,"prWorkflowEnabled":false,"prApplyEnabled":false}}}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create event = %d; body = %s", rec.Code, rec.Body.String())
	}
	if len(stub.repoWebhooks) != 1 {
		t.Fatalf("repo webhooks = %+v, want one", stub.repoWebhooks)
	}
	shared := stub.repoWebhooks[0]
	if shared.RemoteHookID == nil || *shared.RemoteHookID != "55" {
		t.Fatalf("shared remote hook = %v", shared.RemoteHookID)
	}
	if hooks.path != "/repos/acme/infra/hooks" {
		t.Fatalf("provider path = %s", hooks.path)
	}
	config, _ := hooks.body["config"].(map[string]any)
	if config["url"] != "https://terrakube.example.com/webhook/v2/"+shared.ID {
		t.Fatalf("callback = %v", config["url"])
	}
	if config["secret"] != shared.WebhookSecret {
		t.Fatalf("secret = %v", config["secret"])
	}
	// The workspace row stays migrated and holds no per-workspace remote id.
	for _, hook := range stub.webhooks {
		if hook.ID == webhookID {
			if hook.RemoteHookID != nil || !hook.MigratedV2 {
				t.Fatalf("workspace webhook = %+v", hook)
			}
		}
	}
}

func TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(t *testing.T) {
	hooks := &fakeHooks{}
	server := hooks.server(t)
	remote := "55"
	stub := webhookWriteStub(server.URL)
	stub.webhooks = []store.Webhook{{ID: webhookID, WorkspaceID: vcsWSID, MigratedV2: true}}
	stub.repoWebhooks = []store.RepoWebhook{{
		ID: "39393939-3939-4939-8939-393939393939", RepositoryUrl: "github.com/acme/infra",
		RemoteHookID: &remote, WebhookSecret: "secret", VcsID: strPtr(webhookVcsID),
	}}
	h := New(Deps{Store: stub, PublicURL: "https://terrakube.example.com", VCSAllowLocal: true})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, baseWebhookPath(), nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete webhook = %d; body = %s", rec.Code, rec.Body.String())
	}
	if hooks.method != http.MethodDelete || hooks.path != "/repos/acme/infra/hooks/55" {
		t.Fatalf("provider call = %s %s", hooks.method, hooks.path)
	}
	if len(stub.repoWebhooks) != 0 {
		t.Fatalf("repo webhooks after delete = %+v", stub.repoWebhooks)
	}
}

func baseWebhookPath() string {
	return "/organization/" + vcsOrgID + "/workspace/" + vcsWSID + "/webhook/" + webhookID
}

func TestDescribeWebhookSyncError(t *testing.T) {
	// The provider's own message can echo secrets, so only a fixed message is used.
	got := describeWebhookSyncError(&vcsprovider.Error{Status: http.StatusForbidden, Message: "token abc123"})
	if strings.Contains(got, "abc123") {
		t.Fatalf("message leaks the provider response: %q", got)
	}
}
