package api

import (
	"context"
	"log/slog"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	webhookpkg "github.com/aminbenmansour/terrakube-go/internal/webhook"
)

const pendingSharedWebhookSync = "Pending shared repository webhook sync."

// MigrateWebhooksV1ToV2 runs upstream's startup migration (#4066): every
// remaining v1 webhook on a shared-provider workspace is marked migrated, one
// shared hook is synced per repository, and the legacy per-workspace hook is
// deleted once the provider confirms. Previously migrated webhooks with a
// failed sync or an unconfirmed legacy hook are retried.
func MigrateWebhooksV1ToV2(ctx context.Context, deps Deps) {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	(&API{deps: deps}).migrateWebhooksV1ToV2(ctx)
}

func (a *API) migrateWebhooksV1ToV2(ctx context.Context) {
	unmigrated, err := a.deps.Store.ListUnmigratedV1Webhooks(ctx)
	if err != nil {
		a.deps.Logger.Error("list unmigrated v1 webhooks", "error", err)
		return
	}
	retries, err := a.deps.Store.ListMigratedWebhooksNeedingRetry(ctx)
	if err != nil {
		a.deps.Logger.Error("list migrated webhooks needing retry", "error", err)
		return
	}

	groups := map[string][]store.Webhook{}
	var order []string
	skipped := 0
	for _, hook := range unmigrated {
		ws, err := a.deps.Store.GetWorkspace(ctx, hook.WorkspaceID)
		if err != nil {
			a.deps.Logger.Warn("skip v1 webhook migration: workspace unreadable", "webhook_id", hook.ID, "error", err)
			skipped++
			continue
		}
		repositoryURL := webhookpkg.NormalizeRepository(strValue(ws.Source))
		if ws.VcsID == nil || *ws.VcsID == "" || repositoryURL == "" {
			a.deps.Logger.Warn("skip v1 webhook migration: missing VCS connection or source URL", "webhook_id", hook.ID)
			skipped++
			continue
		}
		if _, ok := groups[repositoryURL]; !ok {
			order = append(order, repositoryURL)
		}
		groups[repositoryURL] = append(groups[repositoryURL], hook)
	}

	migrated, failed := 0, 0
	for _, repositoryURL := range order {
		var marked []store.Webhook
		for _, hook := range groups[repositoryURL] {
			marker := pendingSharedWebhookSync
			updated, err := a.deps.Store.UpdateWebhook(ctx, store.UpdateWebhookParams{
				ID: hook.ID, RemoteHookID: hook.RemoteHookID, MigratedV2: true, SyncError: &marker,
			})
			if err != nil {
				a.deps.Logger.Error("mark v1 webhook as migrated", "webhook_id", hook.ID, "error", err)
				failed++
				continue
			}
			marked = append(marked, updated)
			migrated++
		}
		if len(marked) == 0 {
			continue
		}
		if _, err := a.syncSharedWebhook(ctx, marked[0]); err != nil {
			a.deps.Logger.Error("sync shared webhook during migration", "repository", repositoryURL, "error", err)
			failed += len(marked)
		}
		for _, hook := range marked {
			a.cleanupLegacyWebhook(ctx, hook.ID)
		}
	}

	// The retry list was read before this run, so a sync that just failed is
	// retried on the next startup, as upstream does.
	resynced := map[string]bool{}
	for _, hook := range retries {
		ws, err := a.deps.Store.GetWorkspace(ctx, hook.WorkspaceID)
		if err != nil || ws.VcsID == nil || *ws.VcsID == "" {
			continue
		}
		repositoryURL := webhookpkg.NormalizeRepository(strValue(ws.Source))
		if repositoryURL == "" {
			continue
		}
		if strValue(hook.SyncError) != "" && !resynced[repositoryURL] {
			resynced[repositoryURL] = true
			if _, err := a.syncSharedWebhook(ctx, hook); err != nil {
				a.deps.Logger.Error("retry shared webhook sync", "repository", repositoryURL, "error", err)
				failed++
			}
		}
		a.cleanupLegacyWebhook(ctx, hook.ID)
	}

	a.deps.Logger.Info("webhook v1 to v2 migration finished",
		"migrated", migrated, "skipped", skipped, "failed", failed)
}

// cleanupLegacyWebhook deletes the old per-workspace hook once the shared hook
// is in place. A failed delete keeps remote_hook_id so the next startup retries.
func (a *API) cleanupLegacyWebhook(ctx context.Context, webhookID string) {
	hook, err := a.deps.Store.GetWebhook(ctx, webhookID)
	if err != nil || strValue(hook.RemoteHookID) == "" {
		return
	}
	if _, err := a.dropWorkspaceHookContext(ctx, hook); err != nil {
		a.deps.Logger.Warn("legacy v1 webhook was not confirmed deleted; keeping it for retry",
			"webhook_id", hook.ID, "error", err)
	}
}
