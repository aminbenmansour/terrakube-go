package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	vcsprovider "github.com/aminbenmansour/terrakube-go/internal/vcs"
	webhookpkg "github.com/aminbenmansour/terrakube-go/internal/webhook"
)

// syncSharedWebhook registers the single provider hook shared by every migrated
// workspace on the same repository (upstream 2.31) and records the result on
// the migrated webhooks, as upstream's RepoWebhookSyncStatus does. The
// workspace row keeps migrated_v2 set and no remote id of its own.
func (a *API) syncSharedWebhook(ctx context.Context, webhook store.Webhook) (store.Webhook, error) {
	ws, err := a.deps.Store.GetWorkspace(ctx, webhook.WorkspaceID)
	if err != nil {
		return store.Webhook{}, err
	}
	repositoryURL := webhookpkg.NormalizeRepository(strValue(ws.Source))
	if repositoryURL == "" {
		return webhook, nil
	}
	updated, err := a.registerSharedWebhook(ctx, ws, repositoryURL, webhook)
	a.recordWebhookSyncStatus(ctx, repositoryURL, err)
	return updated, err
}

// registerSharedWebhook creates or updates the provider hook shared by the
// migrated workspaces on one repository.
func (a *API) registerSharedWebhook(ctx context.Context, ws store.Workspace, repositoryURL string, webhook store.Webhook) (store.Webhook, error) {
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
	a.deleteSharedWebhook(ctx, repoWebhook)
}

// deleteSharedWebhook removes a repository hook from the provider and forgets
// its row. A provider failure is logged: the row must go either way or it keeps
// the VCS connection from being deleted (#4108).
func (a *API) deleteSharedWebhook(ctx context.Context, repoWebhook store.RepoWebhook) {
	if repoWebhook.VcsID != nil && strValue(repoWebhook.RemoteHookID) != "" {
		if provider, err := a.deps.Store.GetVCS(ctx, *repoWebhook.VcsID); err == nil {
			if err := vcsprovider.DeleteWebhook(ctx, vcsConnection(provider, a.deps.VCSAllowLocal),
				"https://"+repoWebhook.RepositoryUrl, strValue(repoWebhook.RemoteHookID)); err != nil {
				a.deps.Logger.Warn("delete shared repository webhook", "repository_url", repoWebhook.RepositoryUrl, "error", err)
			}
		}
	}
	_ = a.deps.Store.DeleteRepoWebhook(ctx, repoWebhook.ID)
}

// releaseSharedWebhooks frees the shared repository hooks tied to a VCS
// connection before it is deleted (#4108). A hook no live migrated workspace
// uses any more is removed from the provider and its row deleted; one another
// organization's workspaces still use moves to their connection, so the delete
// cannot hit the repo_webhook foreign key.
func (a *API) releaseSharedWebhooks(ctx context.Context, vcsID string) error {
	rows, err := a.deps.Store.ListRepoWebhooksByVCS(ctx, &vcsID)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	workspaces, err := a.deps.Store.ListWorkspacesWithMigratedWebhook(ctx)
	if err != nil {
		return err
	}
	for _, repoWebhook := range rows {
		var successor *string
		for _, ws := range workspaces {
			if webhookpkg.NormalizeRepository(strValue(ws.Source)) != repoWebhook.RepositoryUrl {
				continue
			}
			if ws.VcsID != nil && *ws.VcsID != vcsID {
				successor = ws.VcsID
				break
			}
		}
		if successor == nil {
			a.deleteSharedWebhook(ctx, repoWebhook)
			continue
		}
		if _, err := a.deps.Store.UpdateRepoWebhookVCS(ctx, store.UpdateRepoWebhookVCSParams{
			ID: repoWebhook.ID, VcsID: successor,
		}); err != nil {
			return err
		}
	}
	return nil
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

// sharedWebhookProvider reports whether the provider takes part in the shared
// repository-level hook, as upstream's WebhookManageHook.isSharedWebhookProvider
// does. A workspace without a VCS connection is not a shared-provider one.
func sharedWebhookProvider(vcsType string) bool {
	switch vcsType {
	case vcsprovider.TypeGitHub, vcsprovider.TypeGitLab, vcsprovider.TypeBitbucket,
		vcsprovider.TypeAzureDevOps, "AZURE_SP_MI":
		return true
	}
	return false
}

// recordWebhookSyncStatus mirrors upstream's RepoWebhookSyncStatus: the result
// of the last shared-hook sync lands on every migrated webhook of the
// repository, because the sync runs after the save and nothing else would tell
// the person who saved it. A nil error clears the message.
func (a *API) recordWebhookSyncStatus(ctx context.Context, repositoryURL string, syncErr error) {
	message := ""
	if syncErr != nil {
		message = describeWebhookSyncError(syncErr)
	}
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
		if hook.SyncError != nil && *hook.SyncError == message {
			continue
		}
		if hook.SyncError == nil && message == "" {
			continue
		}
		var syncError *string
		if message != "" {
			syncError = &message
		}
		_, _ = a.deps.Store.UpdateWebhook(ctx, store.UpdateWebhookParams{
			ID: hook.ID, RemoteHookID: hook.RemoteHookID, MigratedV2: hook.MigratedV2, SyncError: syncError,
		})
	}
}

// describeWebhookSyncError turns a sync failure into a message a person can act
// on. It never carries the provider's response, which can echo secrets.
func describeWebhookSyncError(err error) string {
	var providerErr *vcsprovider.Error
	if errors.As(err, &providerErr) {
		switch providerErr.Status {
		case http.StatusUnauthorized, http.StatusForbidden:
			return "The VCS connection does not have permission to create or update the webhook on this repository. " +
				"Check that it is allowed to manage webhooks."
		case http.StatusNotFound:
			return "The webhook could not be created or updated: the repository was not found, or the VCS connection " +
				"cannot access it. Check the repository URL and the permissions of the VCS connection."
		}
		if providerErr.Status >= 400 {
			return fmt.Sprintf("The VCS provider refused the webhook update (HTTP %d).", providerErr.Status)
		}
	}
	var netErr net.Error
	if errors.As(err, &netErr) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return "The VCS provider could not be reached to update the webhook. It will be tried again on the next change."
	}
	return "The webhook could not be synced. See the Terrakube API log for details."
}
