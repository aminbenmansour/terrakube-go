package webhook

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	vcsprovider "github.com/aminbenmansour/terrakube-go/internal/vcs"
)

// NewShared builds the public /webhook/v2 router. One delivery is fanned out to
// every workspace whose webhook row is migrated to the shared repository hook.
func NewShared(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	receiver := &Receiver{deps: deps}
	r := chi.NewRouter()
	r.Use(httpapi.LimitBody(jsonapi.MaxBodyBytes))
	r.Post("/{repoWebhookID}", receiver.serveShared)
	return r
}

func (r *Receiver) serveShared(w http.ResponseWriter, request *http.Request) {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		r.deps.Logger.Warn("read shared webhook body", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	status, err := r.acceptShared(request.Context(), chi.URLParam(request, "repoWebhookID"), request.Header, body)
	if err != nil {
		r.deps.Logger.Error("process shared webhook delivery", "status", status, "error", err)
	}
	w.WriteHeader(status)
}

// acceptShared verifies a delivery against the shared hook's own secret and
// starts a run in every migrated workspace on that repository that matches.
func (r *Receiver) acceptShared(ctx context.Context, repoWebhookID string, headers http.Header, body []byte) (int, error) {
	if _, err := uuid.Parse(repoWebhookID); err != nil {
		return http.StatusOK, nil
	}
	repoWebhook, err := r.deps.Store.GetRepoWebhook(ctx, repoWebhookID)
	if errors.Is(err, pgx.ErrNoRows) {
		return http.StatusOK, nil
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if repoWebhook.VcsID == nil || *repoWebhook.VcsID == "" {
		return http.StatusOK, nil
	}
	connection, err := r.deps.Store.GetVCS(ctx, *repoWebhook.VcsID)
	if errors.Is(err, pgx.ErrNoRows) {
		return http.StatusOK, nil
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}

	var (
		delivery   Delivery
		deliveries []Delivery
		handled    bool
	)
	switch connection.VcsType {
	case vcsprovider.TypeGitHub:
		if !verifyHubSignature(repoWebhook.WebhookSecret, body, headers.Get("X-Hub-Signature-256")) {
			return http.StatusUnauthorized, nil
		}
		delivery, handled = parseGitHub(strings.ToLower(headers.Get("X-GitHub-Event")), body)
	case vcsprovider.TypeGitLab:
		if !constantTimeEqual(headers.Get("X-Gitlab-Token"), repoWebhook.WebhookSecret) {
			return http.StatusUnauthorized, nil
		}
		delivery, handled = parseGitLab(body)
	case "AZURE_DEVOPS", "AZURE_SP_MI":
		if !constantTimeEqual(headers.Get("X-Terrakube-Token"), repoWebhook.WebhookSecret) {
			return http.StatusUnauthorized, nil
		}
		delivery, handled = parseAzure(body)
	case vcsprovider.TypeBitbucket:
		if !verifyHubSignature(repoWebhook.WebhookSecret, body, headers.Get("X-Hub-Signature")) {
			return http.StatusUnauthorized, nil
		}
		deliveries, handled = parseBitbucketDeliveries(strings.ToLower(headers.Get("X-Event-Key")), body)
	default:
		// A provider this receiver does not model cannot be registered, so no
		// delivery for it can be genuine.
		return http.StatusOK, nil
	}
	if len(deliveries) == 0 {
		deliveries = []Delivery{delivery}
	}
	actionable := deliveries[:0]
	for _, candidate := range deliveries {
		if candidate.Event != eventPing && candidate.Event != "" {
			actionable = append(actionable, candidate)
		}
	}
	if !handled || len(actionable) == 0 {
		return http.StatusOK, nil
	}

	headersJSON, _ := json.Marshal(headers)
	record, err := r.deps.Store.CreateRepoWebhookDelivery(ctx, store.CreateRepoWebhookDeliveryParams{
		ID:            uuid.NewString(),
		RepoWebhookID: repoWebhook.ID,
		Payload:       stringPtr(string(body)),
		Headers:       stringPtr(string(headersJSON)),
		Status:        "PROCESSING",
	})
	if err != nil {
		return http.StatusInternalServerError, err
	}

	started := 0
	var dispatchErr error
	for _, delivery := range actionable {
		ran, err := r.acceptSharedDelivery(ctx, repoWebhook, connection, delivery)
		started += ran
		if err != nil {
			dispatchErr = err
			break
		}
	}
	status := "DISPATCHED"
	lastError := ""
	if dispatchErr != nil {
		status = "FAILED"
		lastError = dispatchErr.Error()
	}
	_ = r.deps.Store.UpdateRepoWebhookDeliveryStatus(ctx, store.UpdateRepoWebhookDeliveryStatusParams{
		ID: record.ID, Status: status, AttemptCount: 1, LastError: nonEmptyPtr(lastError),
	})
	if dispatchErr != nil {
		return http.StatusInternalServerError, dispatchErr
	}
	if started == 0 {
		r.deps.Logger.Info("no migrated workspace matches the shared delivery",
			"repo_webhook_id", repoWebhook.ID, "events", len(actionable))
	}
	return http.StatusOK, nil
}

// acceptSharedDelivery stages one parsed delivery and fans it out to the
// migrated workspaces that match it.
func (r *Receiver) acceptSharedDelivery(ctx context.Context, repoWebhook store.RepoWebhook, connection store.Vc, delivery Delivery) (int, error) {
	if !r.resolveCommentPullRequest(ctx, connectionFor(connection, r.deps.VCSAllowLocal),
		"https://"+repoWebhook.RepositoryUrl, &delivery) {
		return 0, nil
	}
	resolveDiffFiles(ctx, connectionFor(connection, r.deps.VCSAllowLocal), &delivery)
	if NormalizeRepository(delivery.Repository) == "" ||
		NormalizeRepository(delivery.Repository) != NormalizeRepository(repoWebhook.RepositoryUrl) {
		r.deps.Logger.Info("shared webhook repository does not match the delivery",
			"repo_webhook_id", repoWebhook.ID, "repository", delivery.Repository)
		return 0, nil
	}
	delivery.Files = trimDedupe(delivery.Files)
	return r.dispatchToWorkspaces(ctx, repoWebhook, connection, delivery)
}

// dispatchToWorkspaces starts the matching run in each migrated workspace on
// the repository. A workspace without a trigger for the delivery is skipped.
func (r *Receiver) dispatchToWorkspaces(ctx context.Context, repoWebhook store.RepoWebhook, connection store.Vc, delivery Delivery) (int, error) {
	workspaces, err := r.deps.Store.ListWorkspacesWithMigratedWebhook(ctx)
	if err != nil {
		return 0, err
	}
	providerConnection := connectionFor(connection, r.deps.VCSAllowLocal)
	started := 0
	for _, workspace := range workspaces {
		if NormalizeRepository(strValue(workspace.Source)) != NormalizeRepository(repoWebhook.RepositoryUrl) {
			continue
		}
		hook, err := r.deps.Store.GetWebhookByWorkspace(ctx, workspace.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return started, err
		}
		events, err := r.deps.Store.ListWebhookEvents(ctx, hook.ID)
		if err != nil {
			return started, err
		}
		r.resolvePullRequestFiles(ctx, providerConnection, "https://"+repoWebhook.RepositoryUrl, events, &delivery)
		trigger, ok := matchTrigger(events, delivery)
		if !ok {
			continue
		}
		if r.deps.PRBaseBranchFilter && !prBranchAllowed(strValue(workspace.Branch), delivery) {
			r.deps.Logger.Debug("pull request targets another branch than the workspace's",
				"workspace_id", workspace.ID,
				"target_branch", delivery.BaseBranch, "workspace_branch", strValue(workspace.Branch))
			continue
		}
		ran, err := r.dispatch(ctx, workspace, connection.VcsType, trigger, applyPRWorkflow(delivery, trigger), providerConnection)
		if err != nil {
			return started, err
		}
		if ran {
			started++
		}
	}
	return started, nil
}

func constantTimeEqual(got, want string) bool {
	if got == "" || want == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
