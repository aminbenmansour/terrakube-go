package prcomment

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
	vcsprovider "github.com/aminbenmansour/terrakube-go/internal/vcs"
)

// StatusDispatcher publishes a finished webhook-triggered run's state to the
// VCS, which upstream does from its scheduler on every terminal transition.
// Runs started from the UI, the CLI or a schedule are skipped.
type StatusDispatcher struct {
	Store         store.Querier
	Storage       storage.Backend
	Layout        tfstate.Layout
	PublicURL     string
	VCSAllowLocal bool
	Logger        *slog.Logger
	Interval      time.Duration
}

// NewStatus builds a dispatcher with the production tick interval.
func NewStatus(st store.Querier, backend storage.Backend, layout tfstate.Layout, publicURL string, allowLocal bool, logger *slog.Logger) *StatusDispatcher {
	return &StatusDispatcher{
		Store: st, Storage: backend, Layout: layout,
		PublicURL: strings.TrimRight(publicURL, "/"), VCSAllowLocal: allowLocal,
		Logger: logger, Interval: 15 * time.Second,
	}
}

// Run ticks until ctx is cancelled.
func (d *StatusDispatcher) Run(ctx context.Context) {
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
func (d *StatusDispatcher) Tick(ctx context.Context) {
	for range pollerBatch {
		job, err := d.Store.ClaimJobCommitStatus(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return
		}
		if err != nil {
			if ctx.Err() == nil {
				d.logger().Warn("claim job for commit status", "error", err)
			}
			return
		}
		d.publishStatus(ctx, job)
	}
}

func (d *StatusDispatcher) publishStatus(ctx context.Context, job store.Job) {
	if job.CommitID == nil || *job.CommitID == "" {
		return
	}
	workspace, err := d.Store.GetWorkspace(ctx, job.WorkspaceID)
	if err != nil {
		d.logger().Warn("load workspace for commit status", "job_id", job.ID, "error", err)
		return
	}
	if workspace.VcsID == nil || *workspace.VcsID == "" || strValue(workspace.Source) == "" {
		return
	}
	vcsRow, err := d.Store.GetVCS(ctx, *workspace.VcsID)
	if err != nil {
		d.logger().Warn("load VCS connection for commit status", "job_id", job.ID, "error", err)
		return
	}
	organization, err := d.Store.GetOrganization(ctx, workspace.OrganizationID)
	if err != nil {
		d.logger().Warn("load organization for commit status", "job_id", job.ID, "error", err)
		return
	}
	steps, err := d.Store.ListStepsByJob(ctx, job.ID)
	if err != nil {
		d.logger().Warn("list steps for commit status", "job_id", job.ID, "error", err)
	}
	runSummary := ""
	if len(steps) > 0 {
		runSummary = summary(stepOutput(ctx, d.Storage, d.Layout, d.logger(), job, steps))
	}
	contextName := "Terrakube - " + organization.Name + " - " + workspace.Name
	if strings.EqualFold(vcsRow.VcsType, vcsprovider.TypeAzureDevOps) ||
		strings.EqualFold(vcsRow.VcsType, vcsprovider.TypeAzureSPMI) {
		// Upstream gives Azure's context a genre and this shorter name.
		contextName = organization.Name + "-" + workspace.Name
	}
	status := vcsprovider.RunStatus{
		Commit:      *job.CommitID,
		State:       job.Status,
		Context:     contextName,
		Description: vcsprovider.StatusDescription(job.Status, runSummary),
		TargetURL:   jobURL(d.PublicURL, job),
	}
	err = vcsprovider.SendCommitStatus(ctx, connectionFor(vcsRow, d.VCSAllowLocal),
		strValue(workspace.Source), status)
	if errors.Is(err, vcsprovider.ErrUnsupported) {
		return
	}
	if err != nil {
		d.logger().Warn("publish commit status", "job_id", job.ID, "error", err)
	}
}

func (d *StatusDispatcher) logger() *slog.Logger {
	if d.Logger != nil {
		return d.Logger
	}
	return slog.Default()
}
