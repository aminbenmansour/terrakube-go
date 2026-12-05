package api

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	vcsprovider "github.com/aminbenmansour/terrakube-go/internal/vcs"
	webhookpkg "github.com/aminbenmansour/terrakube-go/internal/webhook"
)

// syncSharedWebhook registers the single provider hook shared by every migrated
// workspace on the same repository (upstream 2.31). The workspace row keeps
// migrated_v2 set and no remote id of its own.
func (a *API) syncSharedWebhook(ctx context.Context, webhook store.Webhook) (store.Webhook, error) {
	ws, err := a.deps.Store.GetWorkspace(ctx, webhook.WorkspaceID)
	if err != nil {
		return store.Webhook{}, err
	}
	repositoryURL := webhookpkg.NormalizeRepository(strValue(ws.Source))
	if repositoryURL == "" {
		return webhook, nil
	}
	connection, err := a.webhookConnection(ctx, ws)
	if err != nil {
		return store.Webhook{}, err
	}

	repoWebhook, err := a.deps.Store.GetRepoWebhookByURL(ctx, repositoryURL)
	if errors.Is(err, pgx.ErrNoRows) {
		repoWebhook, err = a.deps.Store.CreateRepoWebhook(ctx, store.CreateRepoWebhookParams{
			ID:            uuid.NewString(),
			RepositoryUrl: repositoryURL,
			WebhookSecret: uuid.NewString(),
			VcsID:         ws.VcsID,
		})
	}
	if err != nil {
		return store.Webhook{}, err
	}

	events, prWorkflow := a.sharedWebhookEvents(ctx, repositoryURL)
	if len(events) == 0 {
		// Nothing subscribes yet; leave the row for the next event change.
		return webhook, nil
	}
	spec := vcsprovider.WebhookSpec{
		SourceURL:           strValue(ws.Source),
		CallbackURL:         strings.TrimRight(a.deps.PublicURL, "/") + "/webhook/v2/" + repoWebhook.ID,
		Secret:              repoWebhook.WebhookSecret,
		Events:              events,
		PullRequestWorkflow: prWorkflow,
	}
	remote, err := vcsprovider.SyncWebhook(ctx, connection, spec, strValue(repoWebhook.RemoteHookID))
	if err != nil {
		return store.Webhook{}, err
	}
	if remote != strValue(repoWebhook.RemoteHookID) {
		if _, err := a.deps.Store.UpdateRepoWebhookRemoteHook(ctx, store.UpdateRepoWebhookRemoteHookParams{
			ID: repoWebhook.ID, RemoteHookID: &remote,
		}); err != nil {
			return store.Webhook{}, err
		}
	}
	return webhook, nil
}

// sharedWebhookEvents unions the trigger types of every migrated workspace on
// the repository, in a stable order, so one shared hook subscribes to them all.
func (a *API) sharedWebhookEvents(ctx context.Context, repositoryURL string) ([]string, bool) {
	workspaces, err := a.deps.Store.ListWorkspacesWithMigratedWebhook(ctx)
	if err != nil {
		return nil, false
	}
	seen := make(map[string]bool)
	var events []string
	prWorkflow := false
	for _, workspace := range workspaces {
		if webhookpkg.NormalizeRepository(strValue(workspace.Source)) != repositoryURL {
			continue
		}
		hook, err := a.deps.Store.GetWebhookByWorkspace(ctx, workspace.ID)
		if err != nil {
			continue
		}
		triggers, err := a.deps.Store.ListWebhookEvents(ctx, hook.ID)
		if err != nil {
			continue
		}
		for _, trigger := range triggers {
			prWorkflow = prWorkflow || trigger.PrWorkflowEnabled
			if !seen[trigger.Event] {
				seen[trigger.Event] = true
				events = append(events, trigger.Event)
			}
		}
	}
	return events, prWorkflow
}

// cleanupSharedWebhook recomputes the shared hook after a migrated workspace
// stops using it, and removes the provider hook and row once no workspace does.
func (a *API) cleanupSharedWebhook(ctx context.Context, repositoryURL string) {
	if repositoryURL == "" {
		return
	}
	repoWebhook, err := a.deps.Store.GetRepoWebhookByURL(ctx, repositoryURL)
	if err != nil {
		return
	}
	events, _ := a.sharedWebhookEvents(ctx, repositoryURL)
	if len(events) > 0 {
		// Re-registering through any remaining workspace picks up the new union.
		workspaces, err := a.deps.Store.ListWorkspacesWithMigratedWebhook(ctx)
		if err != nil {
			return
		}
		for _, workspace := range workspaces {
			if webhookpkg.NormalizeRepository(strValue(workspace.Source)) != repositoryURL {
				continue
			}
			hook, err := a.deps.Store.GetWebhookByWorkspace(ctx, workspace.ID)
			if err != nil {
				continue
			}
			_, _ = a.syncSharedWebhook(ctx, hook)
			return
		}
		return
	}
	if repoWebhook.VcsID != nil {
		if provider, err := a.deps.Store.GetVCS(ctx, *repoWebhook.VcsID); err == nil && strValue(repoWebhook.RemoteHookID) != "" {
			_ = vcsprovider.DeleteWebhook(ctx, vcsprovider.Connection{
				Type:           provider.VcsType,
				ClientID:       strValue(provider.ClientID),
				APIURL:         strValue(provider.ApiUrl),
				AccessToken:    strValue(provider.AccessToken),
				PrivateKey:     strValue(provider.PrivateKey),
				ConnectionType: strValue(provider.ConnectionType),
				AllowLocal:     a.deps.VCSAllowLocal,
			}, "https://"+repoWebhook.RepositoryUrl, strValue(repoWebhook.RemoteHookID))
		}
	}
	_ = a.deps.Store.DeleteRepoWebhook(ctx, repoWebhook.ID)
}

// repoURLForWebhook resolves the normalized repository a webhook belongs to
// before its row is deleted.
func (a *API) repoURLForWebhook(ctx context.Context, webhook store.Webhook) string {
	ws, err := a.deps.Store.GetWorkspace(ctx, webhook.WorkspaceID)
	if err != nil {
		return ""
	}
	return webhookpkg.NormalizeRepository(strValue(ws.Source))
}
