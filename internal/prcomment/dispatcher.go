// Package prcomment posts the plan and apply result back to the pull request
// that commanded a run. Upstream's PrCommentService does this from its
// scheduler; here a claim-based dispatcher drains terminal runs that carry a
// PR number, so every API replica can run it without a leader lock.
package prcomment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
	vcsprovider "github.com/aminbenmansour/terrakube-go/internal/vcs"
)

const (
	// maxCommentLength keeps a comment under GitHub's 65536-byte limit.
	maxCommentLength = 60000
	// maxTableRows caps the structured changes table, as upstream does.
	maxTableRows = 50
	// pollerBatch bounds how many runs one tick posts.
	pollerBatch = 10
	// maxStepOutput bounds the archived log read into a comment.
	maxStepOutput = 4 << 20
)

// runSummaryPattern is the summary line Terraform prints for a plan or apply,
// matching upstream's PrCommentService.
var runSummaryPattern = regexp.MustCompile(
	`(Plan: [0-9]+ to import, [0-9]+ to add, [0-9]+ to change, [0-9]+ to destroy\.` +
		`|Plan: [0-9]+ to add, [0-9]+ to change, [0-9]+ to destroy\.` +
		`|No changes\. Your infrastructure matches the configuration\.` +
		`|Apply complete! Resources: [0-9]+ added, [0-9]+ changed, [0-9]+ destroyed\.)`)

// Dispatcher posts result comments for terminal pull-request runs.
type Dispatcher struct {
	Store         store.Querier
	Storage       storage.Backend
	Layout        tfstate.Layout
	PublicURL     string
	VCSAllowLocal bool
	Logger        *slog.Logger
	Interval      time.Duration
}

// New builds a dispatcher with the production tick interval.
func New(st store.Querier, backend storage.Backend, layout tfstate.Layout, publicURL string, allowLocal bool, logger *slog.Logger) *Dispatcher {
	return &Dispatcher{
		Store: st, Storage: backend, Layout: layout,
		PublicURL: strings.TrimRight(publicURL, "/"), VCSAllowLocal: allowLocal,
		Logger: logger, Interval: 15 * time.Second,
	}
}

// Run ticks until ctx is cancelled.
func (d *Dispatcher) Run(ctx context.Context) {
	interval := d.Interval
	if interval <= 0 {
		interval = 15 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	d.Tick(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			d.Tick(ctx)
		}
	}
}

// Tick claims and publishes every due run.
func (d *Dispatcher) Tick(ctx context.Context) {
	for range pollerBatch {
		job, err := d.Store.ClaimJobPRComment(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return
		}
		if err != nil {
			if ctx.Err() == nil {
				d.logger().Warn("claim job for PR comment", "error", err)
			}
			return
		}
		d.publish(ctx, job)
	}
}

func (d *Dispatcher) publish(ctx context.Context, job store.Job) {
	if job.PrNumber == nil || *job.PrNumber <= 0 {
		d.record(ctx, job.ID, nil, "pull request number is missing")
		return
	}
	workspace, err := d.Store.GetWorkspace(ctx, job.WorkspaceID)
	if err != nil {
		d.record(ctx, job.ID, nil, err.Error())
		return
	}
	if workspace.VcsID == nil || *workspace.VcsID == "" {
		d.record(ctx, job.ID, nil, "workspace has no VCS connection")
		return
	}
	vcsRow, err := d.Store.GetVCS(ctx, *workspace.VcsID)
	if err != nil {
		d.record(ctx, job.ID, nil, err.Error())
		return
	}
	connection := connectionFor(vcsRow, d.VCSAllowLocal)
	sourceURL := strValue(workspace.Source)
	if job.CommandCommentID != nil && *job.CommandCommentID != "" {
		reaction := vcsprovider.CommentReactionFailure
		if strings.EqualFold(job.Status, "completed") {
			reaction = vcsprovider.CommentReactionSuccess
		}
		if err := vcsprovider.ReactToPullRequestComment(ctx, connection, sourceURL,
			int(*job.PrNumber), *job.CommandCommentID, reaction); err != nil {
			d.logger().Warn("acknowledge PR comment completion",
				"job_id", job.ID, "comment_id", *job.CommandCommentID, "error", err)
		}
	}
	body, err := d.render(ctx, job, workspace)
	if err != nil {
		d.record(ctx, job.ID, nil, err.Error())
		return
	}

	commentID := ""
	// A replan updates the previous plan comment on the same pull request
	// instead of stacking a new one; apply comments are never reused.
	if !job.AutoApply {
		existing, err := d.Store.FindReusablePlanPRComment(ctx, store.FindReusablePlanPRCommentParams{
			WorkspaceID: job.WorkspaceID, PrNumber: job.PrNumber, ID: job.ID,
		})
		if err == nil && existing != nil && *existing != "" {
			if err := vcsprovider.UpdatePullRequestComment(ctx, connection, sourceURL,
				int(*job.PrNumber), *existing, body); err == nil {
				commentID = *existing
			}
		} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			d.logger().Warn("find reusable PR comment", "job_id", job.ID, "error", err)
		}
	}
	if commentID == "" {
		commentID, err = vcsprovider.PostPullRequestComment(ctx, connection, sourceURL,
			int(*job.PrNumber), body)
		if err != nil {
			d.logger().Warn("post PR comment", "job_id", job.ID, "error", err)
			d.record(ctx, job.ID, nil, err.Error())
			return
		}
	}
	d.record(ctx, job.ID, &commentID, "")
	if job.AutoApply {
		// Upstream clears the PR apply lock once the result is posted; a manual
		// lock with a different description is left in place.
		if workspace.LockDescription != nil &&
			*workspace.LockDescription == vcsprovider.PRApplyLockDescription(int(*job.PrNumber)) {
			if _, err := d.Store.SetWorkspaceLock(ctx, store.SetWorkspaceLockParams{
				ID: workspace.ID, Locked: false,
			}); err != nil {
				d.logger().Warn("unlock workspace after PR apply", "workspace_id", workspace.ID, "error", err)
			}
		}
	}
}

func (d *Dispatcher) record(ctx context.Context, jobID int64, commentID *string, failure string) {
	params := store.RecordJobPRCommentParams{ID: jobID, PrCommentID: commentID}
	if failure != "" {
		if len(failure) > 1024 {
			failure = failure[:1024]
		}
		params.PrCommentError = &failure
	}
	if err := d.Store.RecordJobPRComment(ctx, params); err != nil {
		d.logger().Warn("record PR comment outcome", "job_id", jobID, "error", err)
	}
}

func (d *Dispatcher) render(ctx context.Context, job store.Job, workspace store.Workspace) (string, error) {
	steps, err := d.Store.ListStepsByJob(ctx, job.ID)
	if err != nil {
		return "", fmt.Errorf("list steps: %w", err)
	}
	output := stepOutput(ctx, d.Storage, d.Layout, d.logger(), job, steps)
	table := d.changesTable(ctx, job, steps)
	policy := d.policySummary(ctx, job.ID)
	link := d.jobLink(job)
	if job.AutoApply {
		return formatApply(job, workspace, output, table, link), nil
	}
	return formatPlan(job, workspace, output, table, policy, link), nil
}

// changesTable renders the plan's resource changes as upstream's compact
// markdown table, read from the plan JSON the executor archives beside the
// saved plan. A run without a readable plan JSON renders no table.
func (d *Dispatcher) changesTable(ctx context.Context, job store.Job, steps []store.Step) string {
	if d.Storage == nil {
		return ""
	}
	for _, step := range steps {
		key := d.Layout.PlanJSON(job.OrganizationID, job.WorkspaceID, strconv.FormatInt(job.ID, 10), step.ID)
		reader, err := d.Storage.Get(ctx, key)
		if err != nil {
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(reader, maxStepOutput))
		reader.Close()
		if readErr != nil {
			continue
		}
		var plan struct {
			ResourceChanges []planResourceChange `json:"resource_changes"`
		}
		if json.Unmarshal(data, &plan) != nil {
			continue
		}
		if table := renderChangesTable(plan.ResourceChanges); table != "" {
			return table
		}
	}
	return ""
}

// planResourceChange is the slice of Terraform's plan JSON the table needs.
type planResourceChange struct {
	Address string `json:"address"`
	Change  struct {
		Actions   []string `json:"actions"`
		Importing any      `json:"importing"`
	} `json:"change"`
}

// changeAction mirrors the structured plan's action names.
func changeAction(actions []string, importing bool) string {
	switch {
	case slices.Contains(actions, "delete") && slices.Contains(actions, "create"):
		return "replace"
	case slices.Contains(actions, "create"):
		return "create"
	case slices.Contains(actions, "delete"):
		return "delete"
	case slices.Contains(actions, "update"):
		return "update"
	case slices.Contains(actions, "read"):
		return "read"
	case slices.Contains(actions, "no-op"):
		if importing {
			return "import"
		}
		return "no-op"
	}
	if len(actions) > 0 {
		return actions[0]
	}
	return "unknown"
}

func renderChangesTable(changes []planResourceChange) string {
	type row struct{ icon, address, action string }
	rows := make([]row, 0, len(changes))
	for _, change := range changes {
		action := changeAction(change.Change.Actions, change.Change.Importing != nil)
		if action == "no-op" {
			continue
		}
		address := change.Address
		if address == "" {
			address = "?"
		}
		rows = append(rows, row{actionIcon(action), address, action})
	}
	if len(rows) == 0 {
		return ""
	}
	var builder strings.Builder
	builder.WriteString("| | Resource | Action |\n|---|---|---|\n")
	for index, row := range rows {
		if index >= maxTableRows {
			builder.WriteString(fmt.Sprintf("| | _%d more resources - see full output below_ | |\n", len(rows)-index))
			break
		}
		builder.WriteString(fmt.Sprintf("| %s | `%s` | %s |\n", row.icon, escapeTableCell(row.address), row.action))
	}
	return builder.String()
}

// escapeTableCell keeps a "|" in a resource address, such as a for_each key
// like grants["WH|ROLE"], from splitting the markdown row. GitHub and GitLab
// split cells on "|" even inside a code span.
func escapeTableCell(value string) string {
	return strings.ReplaceAll(value, "|", "\\|")
}

func actionIcon(action string) string {
	switch action {
	case "create":
		return "🟢"
	case "delete":
		return "🔴"
	case "update":
		return "🔵"
	case "replace":
		return "🟠"
	case "import":
		return "⬇️"
	default:
		return "⚪"
	}
}

// stepOutput prefers the newest step whose console text carries a recognizable
// plan/apply summary, so a custom template's later notification or cost step is
// not mistaken for the Terraform step.
func stepOutput(ctx context.Context, backend storage.Backend, layout tfstate.Layout, logger *slog.Logger, job store.Job, steps []store.Step) string {
	last := ""
	for index := len(steps) - 1; index >= 0; index-- {
		text := readStep(ctx, backend, layout, logger, job, steps[index])
		if last == "" {
			last = text
		}
		if summary(text) != "" {
			return text
		}
	}
	return last
}

func readStep(ctx context.Context, backend storage.Backend, layout tfstate.Layout, logger *slog.Logger, job store.Job, step store.Step) string {
	if backend != nil {
		key := layout.Output(job.OrganizationID, job.ID, step.ID)
		if reader, err := backend.Get(ctx, key); err == nil {
			defer reader.Close()
			if data, err := io.ReadAll(io.LimitReader(reader, maxStepOutput)); err == nil {
				return string(data)
			}
		} else if !errors.Is(err, storage.ErrNotFound) {
			logger.Warn("read archived step log", "job_id", job.ID, "step_id", step.ID, "error", err)
		}
	}
	if step.Output != nil {
		return *step.Output
	}
	return ""
}

func (d *Dispatcher) policySummary(ctx context.Context, jobID int64) string {
	evaluations, err := d.Store.ListPolicyEvaluationsByJob(ctx, jobID)
	if err != nil || len(evaluations) == 0 {
		return ""
	}
	evaluation := evaluations[len(evaluations)-1]
	status := policyStatus(evaluation)
	return fmt.Sprintf("### 🛡️ Terrakube Policy Guardrails: %s\n\n"+
		"| Hard violations | Soft violations | Warnings |\n| --- | --- | --- |\n| %d | %d | %d |\n",
		status, evaluation.HardMandatoryViolations, evaluation.SoftMandatoryViolations, evaluation.WarningRules)
}

func policyStatus(evaluation store.ListPolicyEvaluationsByJobRow) string {
	switch strings.ToUpper(strings.TrimSpace(evaluation.Status)) {
	case "PASSED", "EXEMPTED":
		return "PASSED"
	case "WARNING":
		return "PASSED (WITH WARNINGS)"
	case "WAITING_APPROVAL":
		return "FAILED (SOFT-MANDATORY)"
	case "FAILED":
		return "FAILED"
	default:
		if evaluation.HardMandatoryViolations > 0 {
			return "FAILED"
		}
		if evaluation.SoftMandatoryViolations > 0 {
			return "FAILED (SOFT-MANDATORY)"
		}
		return "PASSED"
	}
}

func (d *Dispatcher) jobLink(job store.Job) string {
	url := jobURL(d.PublicURL, job)
	if url == "" {
		return fmt.Sprintf("#%d", job.ID)
	}
	return fmt.Sprintf("[#%d](%s)", job.ID, url)
}

// jobURL is the UI page of a run, or empty when no public URL is configured.
func jobURL(publicURL string, job store.Job) string {
	if publicURL == "" {
		return ""
	}
	return fmt.Sprintf("%s/organizations/%s/workspaces/%s/runs/%d",
		publicURL, job.OrganizationID, job.WorkspaceID, job.ID)
}

func formatPlan(job store.Job, workspace store.Workspace, output, table, policy, link string) string {
	var builder strings.Builder
	builder.WriteString("## Terrakube Plan Output\n\n")
	builder.WriteString("**Workspace:** " + workspace.Name + "\n")
	builder.WriteString("**Status:** " + job.Status + "\n")
	builder.WriteString("**Job:** " + link + "\n\n")

	icon := statusIcon(job.Status)
	switch {
	case summary(output) != "":
		builder.WriteString(icon + " " + summary(output) + "\n\n")
	case output != "":
		builder.WriteString(icon + " Plan finished.\n\n")
	case strings.EqualFold(job.Status, "completed") || strings.EqualFold(job.Status, "nochanges"):
		builder.WriteString(icon + " No changes detected.\n\n")
	default:
		builder.WriteString(icon + " Plan failed. Check the Terrakube UI for details.\n\n")
	}
	if table != "" {
		builder.WriteString(table + "\n")
	}
	if policy != "" {
		builder.WriteString(policy + "\n")
	}
	if output != "" {
		builder.WriteString("<details><summary>Show Plan</summary>\n\n```diff\n")
		builder.WriteString(truncate(output))
		builder.WriteString("\n```\n\n</details>\n\n")
	}
	builder.WriteString("---\n")
	if job.PrApplyEnabled {
		builder.WriteString("To apply this plan, comment: `terrakube apply`\n")
	} else {
		builder.WriteString("Apply via PR comment is disabled for this workspace. Apply this plan from the Terrakube UI, " +
			"or ask a workspace admin to enable **Allow Apply via PR Comment**.\n")
	}
	builder.WriteString("To re-plan, comment: `terrakube plan`\n")
	return builder.String()
}

func formatApply(job store.Job, workspace store.Workspace, output, table, link string) string {
	var builder strings.Builder
	builder.WriteString("## Terrakube Apply Output\n\n")
	builder.WriteString("**Workspace:** " + workspace.Name + "\n")
	builder.WriteString("**Status:** " + job.Status + "\n")
	builder.WriteString("**Job:** " + link + "\n\n")
	if strings.EqualFold(job.Status, "completed") {
		builder.WriteString("✅ Apply complete\n\n")
	} else {
		builder.WriteString("❌ Apply failed\n\n")
	}
	if table != "" {
		builder.WriteString(table + "\n")
	}
	if output != "" {
		builder.WriteString("<details><summary>Show Apply Output</summary>\n\n```\n")
		builder.WriteString(truncate(output))
		builder.WriteString("\n```\n\n</details>\n")
	}
	return builder.String()
}

func statusIcon(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "completed", "nochanges":
		return "✅"
	case "failed", "cancelled", "canceled", "rejected":
		return "❌"
	default:
		return "⚠️"
	}
}

func summary(output string) string {
	match := runSummaryPattern.FindStringSubmatch(output)
	if match == nil {
		return ""
	}
	return match[1]
}

func truncate(output string) string {
	if len(output) <= maxCommentLength {
		return output
	}
	return output[:maxCommentLength] + "\n\n... (output truncated, see full output in Terrakube UI)"
}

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

func strValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func (d *Dispatcher) logger() *slog.Logger {
	if d.Logger == nil {
		return slog.Default()
	}
	return d.Logger
}
