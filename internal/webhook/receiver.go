// Package webhook receives provider webhook deliveries for a workspace's
// registered hook and starts a run for the matching trigger.
//
// The endpoint is public: the caller is authenticated by the provider's
// signature. The v1 secret is base64(workspace id) by default, upstream's
// derivation, and is replaced by one configured secret when that is set; v2
// uses a random per-repository secret. An unknown webhook, a mismatched
// repository or an event no trigger matches is acknowledged without starting a
// run.
package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	vcsprovider "github.com/aminbenmansour/terrakube-go/internal/vcs"
)

// JobQueue publishes a created run to the executor.
type JobQueue interface {
	EnqueueJob(ctx context.Context, jobID int64, agentID *string) (string, error)
}

// Deps are the collaborators the receiver needs.
type Deps struct {
	Store  store.Querier
	Queue  JobQueue
	Logger *slog.Logger
	// VCSAllowLocal permits a VCS API URL on loopback, as the API's own
	// discovery setting does.
	VCSAllowLocal bool
	// V1Secret replaces base64(workspace id) as the /webhook/v1 secret. Empty
	// keeps upstream's derivation.
	V1Secret string
	// PRBaseBranchFilter routes a pull request only to workspaces whose
	// configured branch it targets. Off by default, as upstream's
	// io.terrakube.webhook.pr-base-branch-filter is.
	PRBaseBranchFilter bool
}

// V1Secret is the secret a /webhook/v1 delivery is signed with, and the one
// the provider hook is registered with. Upstream derives base64(workspace id);
// a configured secret replaces it, so a public workspace id is not a credential.
func V1Secret(configured, workspaceID string) string {
	if configured != "" {
		return configured
	}
	return base64.StdEncoding.EncodeToString([]byte(workspaceID))
}

// Receiver turns a verified delivery into a run.
type Receiver struct {
	deps Deps
}

// New builds the public /webhook/v1 router. The mount prefix is supplied by
// cmd/api, so the route here is the webhook id.
func New(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	receiver := &Receiver{deps: deps}
	r := chi.NewRouter()
	r.Use(httpapi.LimitBody(jsonapi.MaxBodyBytes))
	r.Post("/{webhookID}", receiver.serveHTTP)
	return r
}

func (r *Receiver) serveHTTP(w http.ResponseWriter, request *http.Request) {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		r.deps.Logger.Warn("read webhook body", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	status, err := r.accept(request.Context(), chi.URLParam(request, "webhookID"), request.Header, body)
	if err != nil {
		r.deps.Logger.Error("process webhook delivery", "status", status, "error", err)
	}
	w.WriteHeader(status)
}

// accept verifies and handles one delivery. The returned status is what the
// provider sees; an error is only for logging.
func (r *Receiver) accept(ctx context.Context, webhookID string, headers http.Header, body []byte) (int, error) {
	if _, err := uuid.Parse(webhookID); err != nil {
		return http.StatusOK, nil
	}
	hook, err := r.deps.Store.GetWebhook(ctx, webhookID)
	if errors.Is(err, pgx.ErrNoRows) {
		return http.StatusOK, nil
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	workspace, err := r.deps.Store.GetWorkspace(ctx, hook.WorkspaceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return http.StatusOK, nil
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if workspace.VcsID == nil || *workspace.VcsID == "" {
		return http.StatusOK, nil
	}
	vcsRow, err := r.deps.Store.GetVCS(ctx, *workspace.VcsID)
	if errors.Is(err, pgx.ErrNoRows) {
		return http.StatusOK, nil
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	connection := connectionFor(vcsRow, r.deps.VCSAllowLocal)

	secret := V1Secret(r.deps.V1Secret, workspace.ID)
	var (
		delivery Delivery
		handled  bool
	)
	switch vcsRow.VcsType {
	case vcsprovider.TypeGitHub:
		if !verifyHubSignature(secret, body, headers.Get("X-Hub-Signature-256")) {
			return http.StatusUnauthorized, nil
		}
		delivery, handled = parseGitHub(strings.ToLower(headers.Get("X-GitHub-Event")), body)
	case vcsprovider.TypeGitLab:
		if subtle.ConstantTimeCompare([]byte(headers.Get("X-Gitlab-Token")), []byte(secret)) != 1 {
			return http.StatusUnauthorized, nil
		}
		delivery, handled = parseGitLab(body)
	case vcsprovider.TypeBitbucket:
		if !verifyHubSignature(secret, body, headers.Get("X-Hub-Signature")) {
			return http.StatusUnauthorized, nil
		}
		delivery, handled = parseBitbucket(strings.ToLower(headers.Get("X-Event-Key")), body)
	case "AZURE_DEVOPS", "AZURE_SP_MI":
		if subtle.ConstantTimeCompare([]byte(headers.Get("X-Terrakube-Token")), []byte(secret)) != 1 {
			return http.StatusUnauthorized, nil
		}
		delivery, handled = parseAzure(body)
	default:
		// Subversion and any provider this receiver does not model cannot be
		// registered, so no delivery for them can be genuine.
		return http.StatusOK, nil
	}
	if !handled || delivery.Event == eventPing || delivery.Event == "" {
		return http.StatusOK, nil
	}
	if !r.resolveCommentPullRequest(ctx, connection, strValue(workspace.Source), &delivery) {
		return http.StatusOK, nil
	}
	resolveDiffFiles(ctx, connection, &delivery)
	if NormalizeRepository(delivery.Repository) == "" ||
		NormalizeRepository(delivery.Repository) != NormalizeRepository(strValue(workspace.Source)) {
		r.deps.Logger.Info("webhook repository does not match the workspace source",
			"webhook_id", hook.ID, "workspace_id", workspace.ID)
		return http.StatusOK, nil
	}
	delivery.Files = trimDedupe(delivery.Files)

	events, err := r.deps.Store.ListWebhookEvents(ctx, hook.ID)
	if err != nil {
		return http.StatusInternalServerError, err
	}
	r.resolvePullRequest(ctx, connection, strValue(workspace.Source), events, &delivery)
	trigger, ok := matchTrigger(events, delivery)
	if !ok {
		r.deps.Logger.Info("no webhook trigger matches the delivery",
			"webhook_id", hook.ID, "event", delivery.Event, "branch", delivery.Branch)
		return http.StatusOK, nil
	}
	delivery = applyPRWorkflow(delivery, trigger)
	if r.deps.PRBaseBranchFilter && !prBranchAllowed(strValue(workspace.Branch), delivery) {
		r.deps.Logger.Debug("pull request targets another branch than the workspace's",
			"webhook_id", hook.ID, "workspace_id", workspace.ID,
			"target_branch", delivery.BaseBranch, "workspace_branch", strValue(workspace.Branch))
		return http.StatusOK, nil
	}

	deliveryID := deliveryID(headerValue(headers, "X-GitHub-Delivery", "X-Gitlab-Event-UUID", "Idempotency-Key"), body)
	rows, err := r.deps.Store.RecordWebhookDelivery(ctx, store.RecordWebhookDeliveryParams{
		WebhookID: hook.ID, DeliveryID: deliveryID,
	})
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if rows == 0 {
		r.deps.Logger.Info("ignoring replayed webhook delivery", "webhook_id", hook.ID, "delivery_id", deliveryID)
		return http.StatusOK, nil
	}
	_ = r.deps.Store.PruneWebhookDeliveries(ctx)

	if _, err := r.dispatch(ctx, workspace, vcsRow.VcsType, trigger, delivery, connection); err != nil {
		// The run is missing, so let the provider's retry be processed.
		_ = r.deps.Store.DeleteWebhookDelivery(ctx, store.DeleteWebhookDeliveryParams{
			WebhookID: hook.ID, DeliveryID: deliveryID,
		})
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}

// resolveCommentPullRequest fills a GitHub comment delivery's branch, commit
// and files from the pull request API; the issue_comment payload lacks them.
// GitLab notes already carry them. A failure acknowledges the delivery without
// a run, because a command that cannot be placed on a branch must not run.
func (r *Receiver) resolveCommentPullRequest(ctx context.Context, connection vcsprovider.Connection, sourceURL string, delivery *Delivery) bool {
	if !delivery.IsComment || connection.Type != vcsprovider.TypeGitHub {
		return true
	}
	info, err := vcsprovider.PullRequest(ctx, connection, sourceURL, delivery.PullRequestNumber)
	if err != nil {
		r.deps.Logger.Warn("resolve pull request for comment command",
			"pr", delivery.PullRequestNumber, "error", err)
		return false
	}
	delivery.Branch = info.Branch
	delivery.BaseBranch = info.BaseBranch
	delivery.Commit = info.Commit
	delivery.Files = info.Files
	return true
}

// resolveDiffFiles appends the changed-file list a provider diff link names.
// A failed read leaves the list empty, so the branch alone decides.
func resolveDiffFiles(ctx context.Context, connection vcsprovider.Connection, delivery *Delivery) {
	if delivery.DiffURL == "" {
		return
	}
	delivery.Files = append(delivery.Files, vcsprovider.DiffFiles(ctx, connection, delivery.DiffURL)...)
}

// resolvePullRequest fills what a pull-request delivery's payload may omit:
// the changed-file list when a candidate trigger filters on paths, and the
// target branch when the base-branch filter is on and the provider left it out
// (Azure DevOps does on some deliveries). Both need the workspace credential.
func (r *Receiver) resolvePullRequest(ctx context.Context, connection vcsprovider.Connection, sourceURL string, events []store.WebhookEvent, delivery *Delivery) {
	needFiles := len(delivery.Files) == 0 && filtersOnPaths(events, *delivery)
	needBase := delivery.BaseBranch == "" && r.deps.PRBaseBranchFilter
	if delivery.PullRequestNumber <= 0 || (!needFiles && !needBase) {
		return
	}
	info, err := vcsprovider.PullRequest(ctx, connection, sourceURL, delivery.PullRequestNumber)
	if err != nil {
		r.deps.Logger.Warn("resolve pull request details",
			"pr", delivery.PullRequestNumber, "error", err)
		return
	}
	if delivery.Branch == "" {
		delivery.Branch = info.Branch
	}
	if delivery.Commit == "" {
		delivery.Commit = info.Commit
	}
	if delivery.BaseBranch == "" {
		delivery.BaseBranch = info.BaseBranch
	}
	if needFiles {
		delivery.Files = info.Files
	}
}

// filtersOnPaths reports whether any trigger that could match the delivery has
// a path pattern, making the API call worthwhile.
func filtersOnPaths(events []store.WebhookEvent, delivery Delivery) bool {
	for _, event := range events {
		if event.Event == delivery.Event && strings.TrimSpace(event.Path) != "" {
			return true
		}
	}
	return false
}

// applyPRWorkflow records the PR on the delivery only when the trigger opted
// into the workflow, as upstream does.
func applyPRWorkflow(delivery Delivery, trigger store.WebhookEvent) Delivery {
	if delivery.IsComment {
		delivery.PrApplyEnabled = trigger.PrApplyEnabled
		return delivery
	}
	if delivery.Event == eventPullRequest && !trigger.PrWorkflowEnabled {
		delivery.PullRequestNumber = 0
	}
	if delivery.PullRequestNumber > 0 {
		delivery.PrApplyEnabled = trigger.PrApplyEnabled
	}
	return delivery
}

// dispatch starts the run a delivery asks for. A comment command reuses the
// pull-request trigger's template for a plan and the workspace's default
// template for an apply, as upstream's handlePrCommentCommand does.
func (r *Receiver) dispatch(ctx context.Context, workspace store.Workspace, provider string, trigger store.WebhookEvent, delivery Delivery, connection vcsprovider.Connection) (bool, error) {
	if delivery.IsComment && delivery.CommentID != "" {
		if err := vcsprovider.ReactToPullRequestComment(ctx, connection, strValue(workspace.Source),
			delivery.PullRequestNumber, delivery.CommentID, vcsprovider.CommentReactionEyes); err != nil {
			r.deps.Logger.Warn("acknowledge PR comment command",
				"workspace_id", workspace.ID, "comment_id", delivery.CommentID, "error", err)
		}
	}
	if !delivery.IsComment {
		if refused, err := r.refuseBranchRestriction(ctx, workspace, connection, delivery, trigger.TemplateID); err != nil || refused {
			return false, err
		}
		return true, r.startRun(ctx, workspace, provider, trigger, delivery)
	}
	switch delivery.CommentCommand {
	case "plan":
		if !trigger.PrWorkflowEnabled {
			r.deps.Logger.Info("ignoring PR plan comment: PR workflow is disabled",
				"workspace_id", workspace.ID)
			return false, nil
		}
		if refused, err := r.refuseBranchRestriction(ctx, workspace, connection, delivery, trigger.TemplateID); err != nil || refused {
			return false, err
		}
		return true, r.startRun(ctx, workspace, provider, trigger, delivery)
	case "apply":
		if !trigger.PrWorkflowEnabled || !trigger.PrApplyEnabled {
			r.postPRNotice(ctx, connection, workspace, delivery,
				"## Terrakube Apply\n\n⚠️ Apply via PR comment is not enabled for this workspace. "+
					"Ask a workspace admin to enable **Allow Apply via PR Comment** in the webhook settings, "+
					"or apply this plan from the Terrakube UI.")
			return false, nil
		}
		if workspace.DefaultTemplate == nil || strings.TrimSpace(*workspace.DefaultTemplate) == "" {
			r.deps.Logger.Warn("PR apply comment has no default template",
				"workspace_id", workspace.ID)
			return false, nil
		}
		applyTrigger := trigger
		applyTrigger.TemplateID = strings.TrimSpace(*workspace.DefaultTemplate)
		// Before the lock below, so a refused command does not leave the
		// workspace locked.
		if refused, err := r.refuseBranchRestriction(ctx, workspace, connection, delivery, applyTrigger.TemplateID); err != nil || refused {
			return false, err
		}
		if refusal := r.prApplyRefusal(ctx, workspace, provider, connection, delivery); refusal != "" {
			r.postPRNotice(ctx, connection, workspace, delivery, refusal)
			return false, nil
		}
		delivery.AutoApply = true
		delivery.PrApplyEnabled = false
		// Upstream locks before creating the run; the result dispatcher clears
		// the lock once the apply result is posted.
		lock := vcsprovider.PRApplyLockDescription(delivery.PullRequestNumber)
		if _, err := r.deps.Store.SetWorkspaceLock(ctx, store.SetWorkspaceLockParams{
			ID: workspace.ID, Locked: true,
			LockDescription: &lock, UpdatedBy: runActor(delivery.Actor),
		}); err != nil {
			return false, err
		}
		return true, r.startRun(ctx, workspace, provider, applyTrigger, delivery)
	default:
		return false, nil
	}
}

// refuseBranchRestriction applies the workspace's branch restriction before a
// webhook run is created. It reads the template only when the workspace
// restricts apply, and tells the pull request why a comment command did not run.
func (r *Receiver) refuseBranchRestriction(ctx context.Context, workspace store.Workspace, connection vcsprovider.Connection, delivery Delivery, templateID string) (bool, error) {
	if !workspace.RestrictApplyToConfiguredBranch || sourceOf(delivery) == sourceRelease {
		return false, nil
	}
	template, err := r.deps.Store.GetTemplate(ctx, templateID)
	if errors.Is(err, pgx.ErrNoRows) {
		// startRun reports the missing template, without a run either way.
		return false, nil
	}
	if err != nil {
		return false, err
	}
	reason := branchRestrictionRefusal(workspace, sourceOf(delivery), delivery.Branch, template.Tcl)
	if reason == "" {
		return false, nil
	}
	r.deps.Logger.Info("webhook run refused by the branch restriction",
		"workspace_id", workspace.ID, "event", delivery.Event, "branch", delivery.Branch, "reason", reason)
	if delivery.IsComment {
		r.postPRNotice(ctx, connection, workspace, delivery, "## Terrakube\n\n⚠️ "+reason)
	}
	return true, nil
}

// prApplyRefusal decides whether the author of a "terrakube apply" comment may
// apply. The job that comment creates auto-approves, so it skips the template's
// approval step and its team: the author is checked against the repository.
// GitHub and Bitbucket Cloud need write access or more, GitLab the Developer
// role or more. When the provider cannot be asked the apply is refused.
// Azure DevOps has no check yet, so its comments keep working and are logged.
func (r *Receiver) prApplyRefusal(ctx context.Context, workspace store.Workspace, provider string, connection vcsprovider.Connection, delivery Delivery) string {
	switch provider {
	case vcsprovider.TypeGitHub, vcsprovider.TypeGitLab, vcsprovider.TypeBitbucket:
	default:
		r.deps.Logger.Warn("PR apply comment is not checked: no permission check for this VCS",
			"workspace_id", workspace.ID, "vcs", provider)
		return ""
	}

	who := inlineCode(delivery.Actor)
	requirement := "write access to the repository"
	if provider == vcsprovider.TypeGitLab {
		requirement = "the Developer role or higher in the project"
	}
	permission, err := vcsprovider.Permission(ctx, connection, strValue(workspace.Source), delivery.Actor, delivery.CommentAuthorID)
	if err != nil {
		r.deps.Logger.Warn("could not check the PR apply comment author",
			"workspace_id", workspace.ID, "author", singleLineName(delivery.Actor), "error", err)
		return "Could not check whether " + who + " may apply from a comment, so the apply was not started. " +
			"If this was a temporary error, comment again; otherwise apply this plan from the Terrakube UI."
	}
	if permission != "admin" && permission != "write" {
		r.deps.Logger.Info("refusing PR apply comment",
			"workspace_id", workspace.ID, "author", singleLineName(delivery.Actor), "permission", permission)
		return who + " cannot apply from a comment: it needs " + requirement +
			". Apply this plan from the Terrakube UI, or ask someone who has it."
	}
	return ""
}

// inlineCode is the author as an inline code span in the notice posted on the
// pull request.
func inlineCode(author string) string {
	return "`" + singleLineName(author) + "`"
}

// singleLineName strips backticks and line breaks from a provider display name,
// which is free text: cleaned, it cannot close the code span and add markdown to
// a comment Terrakube posts, nor start a new line in the log.
func singleLineName(author string) string {
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case '`', '\n', '\r':
			return -1
		}
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, author)
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return "unknown user"
	}
	return cleaned
}

// postPRNotice tells the pull request why a command was not run. A failed
// notice must not fail the delivery.
func (r *Receiver) postPRNotice(ctx context.Context, connection vcsprovider.Connection, workspace store.Workspace, delivery Delivery, markdown string) {
	if delivery.PullRequestNumber <= 0 {
		return
	}
	if _, err := vcsprovider.PostPullRequestComment(ctx, connection, strValue(workspace.Source),
		delivery.PullRequestNumber, markdown); err != nil {
		r.deps.Logger.Warn("post pull request notice", "workspace_id", workspace.ID, "error", err)
	}
}

// connectionFor builds the provider client the comment API calls need from a
// stored connection.
func connectionFor(row store.Vc, allowLocal bool) vcsprovider.Connection {
	return vcsprovider.Connection{
		Type:           row.VcsType,
		ClientID:       strValue(row.ClientID),
		APIURL:         strValue(row.ApiUrl),
		AccessToken:    strValue(row.AccessToken),
		PrivateKey:     strValue(row.PrivateKey),
		ConnectionType: strValue(row.ConnectionType),
		AllowLocal:     allowLocal,
	}
}

// startRun creates and queues the normal plan, approval and apply for the
// matching trigger. A template that has left the workspace's organization is
// treated as no configuration, not an error, as upstream does.
func (r *Receiver) startRun(ctx context.Context, workspace store.Workspace, provider string, trigger store.WebhookEvent, delivery Delivery) error {
	template, err := r.deps.Store.GetTemplate(ctx, trigger.TemplateID)
	if errors.Is(err, pgx.ErrNoRows) {
		r.deps.Logger.Info("webhook trigger template is gone", "webhook_id", trigger.WebhookID, "template_id", trigger.TemplateID)
		return nil
	}
	if err != nil {
		return err
	}
	if template.OrganizationID != workspace.OrganizationID {
		r.deps.Logger.Warn("webhook trigger template belongs to another organization",
			"webhook_id", trigger.WebhookID, "template_id", trigger.TemplateID)
		return nil
	}

	branch := delivery.Branch
	if delivery.Event == eventRelease && delivery.ReleaseTag != "" {
		branch = "refs/tags/" + delivery.ReleaseTag
	}
	if branch == "" {
		return nil
	}
	job, err := r.deps.Store.CreateJob(ctx, store.CreateJobParams{
		OrganizationID:    workspace.OrganizationID,
		WorkspaceID:       workspace.ID,
		Status:            "pending",
		Via:               viaFor(provider),
		AutoApply:         delivery.AutoApply,
		Refresh:           true,
		PlanChanges:       true,
		CreatedBy:         runActor(delivery.Actor),
		Tcl:               template.Tcl,
		TemplateReference: stringPtr(template.ID),
		CommitID:          nonEmptyPtr(delivery.Commit),
		OverrideBranch:    stringPtr(branch),
	})
	if err != nil {
		return err
	}
	if delivery.PullRequestNumber > 0 {
		prNumber := int32(delivery.PullRequestNumber)
		var commandCommentID *string
		if delivery.CommentID != "" {
			commandCommentID = &delivery.CommentID
		}
		if _, err := r.deps.Store.SetJobPRDetails(ctx, store.SetJobPRDetailsParams{
			ID:               job.ID,
			PrNumber:         &prNumber,
			PrApplyEnabled:   delivery.PrApplyEnabled,
			CommandCommentID: commandCommentID,
		}); err != nil {
			_, _ = r.deps.Store.UpdateJobStatus(ctx, store.UpdateJobStatusParams{ID: job.ID, Status: "failed"})
			return err
		}
	}
	if err := jobflow.CreateSteps(ctx, r.deps.Store, job.ID, jobflow.Seed(job.Tcl)); err != nil {
		_, _ = r.deps.Store.UpdateJobStatus(ctx, store.UpdateJobStatusParams{ID: job.ID, Status: "failed"})
		return err
	}
	_ = r.deps.Store.SetWorkspaceLastJob(ctx, store.SetWorkspaceLastJobParams{
		ID: workspace.ID, LastJobStatus: "pending",
	})
	if r.deps.Queue == nil {
		_, _ = r.deps.Store.UpdateJobStatus(ctx, store.UpdateJobStatusParams{ID: job.ID, Status: "failed"})
		return errors.New("run queue is not configured")
	}
	if _, err := r.deps.Queue.EnqueueJob(ctx, job.ID, workspace.AgentID); err != nil {
		_, _ = r.deps.Store.UpdateJobStatus(ctx, store.UpdateJobStatusParams{ID: job.ID, Status: "failed"})
		return err
	}
	r.deps.Logger.Info("webhook run queued", "workspace_id", workspace.ID, "job_id", job.ID,
		"event", delivery.Event, "branch", delivery.Branch)
	return nil
}

func verifyHubSignature(secret string, body []byte, signature string) bool {
	if signature == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expected))
}

func headerValue(headers http.Header, names ...string) string {
	for _, name := range names {
		if value := headers.Get(name); value != "" {
			return value
		}
	}
	return ""
}

func strValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func stringPtr(value string) *string {
	return &value
}
