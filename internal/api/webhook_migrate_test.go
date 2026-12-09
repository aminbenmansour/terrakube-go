package api

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func (s *stubQuerier) webhookVcsType(workspaceID string) string {
	for _, workspace := range s.workspaces {
		if workspace.ID != workspaceID || workspace.VcsID == nil {
			continue
		}
		for _, provider := range s.vcs {
			if provider.ID == *workspace.VcsID {
				return provider.VcsType
			}
		}
	}
	return ""
}

func (s *stubQuerier) ListUnmigratedV1Webhooks(context.Context) ([]store.Webhook, error) {
	var hooks []store.Webhook
	for _, hook := range s.webhooks {
		if !hook.MigratedV2 && sharedWebhookProvider(s.webhookVcsType(hook.WorkspaceID)) {
			hooks = append(hooks, hook)
		}
	}
	return hooks, nil
}

func (s *stubQuerier) ListMigratedWebhooksNeedingRetry(context.Context) ([]store.Webhook, error) {
	var hooks []store.Webhook
	for _, hook := range s.webhooks {
		if !hook.MigratedV2 || !sharedWebhookProvider(s.webhookVcsType(hook.WorkspaceID)) {
			continue
		}
		if hook.SyncError != nil || strValue(hook.RemoteHookID) != "" {
			hooks = append(hooks, hook)
		}
	}
	return hooks, nil
}

func TestMigrateWebhooksV1ToV2MarksAndCleansUp(t *testing.T) {
	hooks := &fakeHooks{}
	server := hooks.server(t)
	stub := webhookWriteStub(server.URL)
	remote := "77"
	stub.webhooks = []store.Webhook{{ID: webhookID, WorkspaceID: vcsWSID, RemoteHookID: &remote}}
	stub.webhookEvents = []store.WebhookEvent{{
		ID: webhookEventID, WebhookID: webhookID, Event: "PUSH", Branch: "main",
		TemplateID: webhookTemplateID, Priority: 1,
	}}

	var logs strings.Builder
	MigrateWebhooksV1ToV2(context.Background(), Deps{
		Store: stub, PublicURL: "https://terrakube.example.com", VCSAllowLocal: true,
		Logger: slog.New(slog.NewTextHandler(&logs, nil)),
	})

	if len(stub.webhooks) != 1 || !stub.webhooks[0].MigratedV2 {
		t.Fatalf("webhook = %+v, want migrated", stub.webhooks)
	}
	if stub.webhooks[0].SyncError != nil {
		t.Errorf("syncError = %q, want cleared after a successful sync", strValue(stub.webhooks[0].SyncError))
	}
	if strValue(stub.webhooks[0].RemoteHookID) != "" {
		t.Errorf("remoteHookId = %q, want cleared after the legacy hook is deleted", strValue(stub.webhooks[0].RemoteHookID))
	}
	if len(stub.repoWebhooks) != 1 || strValue(stub.repoWebhooks[0].RemoteHookID) != "55" {
		t.Fatalf("repo webhooks = %+v, want one shared hook", stub.repoWebhooks)
	}
	// One shared registration, then the legacy per-workspace hook is deleted.
	if hooks.calls != 2 || hooks.method != http.MethodDelete {
		t.Fatalf("provider calls = %d (last %s), want register then delete", hooks.calls, hooks.method)
	}
	if !strings.Contains(logs.String(), "migrated=1") {
		t.Errorf("log = %q, want the migration summary", logs.String())
	}
}

func TestMigrateWebhooksV1ToV2RecordsSyncFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	stub := webhookWriteStub(server.URL)
	remote := "77"
	stub.webhooks = []store.Webhook{{ID: webhookID, WorkspaceID: vcsWSID, RemoteHookID: &remote}}
	stub.webhookEvents = []store.WebhookEvent{{
		ID: webhookEventID, WebhookID: webhookID, Event: "PUSH", Branch: "main",
		TemplateID: webhookTemplateID, Priority: 1,
	}}

	MigrateWebhooksV1ToV2(context.Background(), Deps{
		Store: stub, PublicURL: "https://terrakube.example.com", VCSAllowLocal: true,
	})

	if !stub.webhooks[0].MigratedV2 {
		t.Fatal("webhook was not marked migrated")
	}
	if got := strValue(stub.webhooks[0].SyncError); !strings.Contains(got, "HTTP 502") {
		t.Fatalf("syncError = %q, want the provider status", got)
	}
	// The legacy hook could not be deleted either, so its id stays for a retry.
	if strValue(stub.webhooks[0].RemoteHookID) != remote {
		t.Errorf("remoteHookId = %q, want %q kept", strValue(stub.webhooks[0].RemoteHookID), remote)
	}
}

func TestMigrateWebhooksV1ToV2RetriesFailedSync(t *testing.T) {
	hooks := &fakeHooks{}
	server := hooks.server(t)
	stub := webhookWriteStub(server.URL)
	remote := "88"
	message := "The VCS provider refused the webhook update (HTTP 500)."
	stub.webhooks = []store.Webhook{{
		ID: webhookID, WorkspaceID: vcsWSID, MigratedV2: true,
		RemoteHookID: &remote, SyncError: &message,
	}}
	stub.webhookEvents = []store.WebhookEvent{{
		ID: webhookEventID, WebhookID: webhookID, Event: "PUSH", Branch: "main",
		TemplateID: webhookTemplateID, Priority: 1,
	}}

	MigrateWebhooksV1ToV2(context.Background(), Deps{
		Store: stub, PublicURL: "https://terrakube.example.com", VCSAllowLocal: true,
	})

	if stub.webhooks[0].SyncError != nil {
		t.Errorf("syncError = %q, want cleared", strValue(stub.webhooks[0].SyncError))
	}
	if strValue(stub.webhooks[0].RemoteHookID) != "" {
		t.Errorf("remoteHookId = %q, want cleared", strValue(stub.webhooks[0].RemoteHookID))
	}
	if hooks.calls != 2 {
		t.Fatalf("provider calls = %d, want resync then legacy delete", hooks.calls)
	}
}
