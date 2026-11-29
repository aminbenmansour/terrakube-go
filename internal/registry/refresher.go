// Package registry keeps the private module registry data in sync with the
// modules' git repositories. The protocol handlers live here too.
package registry

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const (
	// defaultRefreshInterval mirrors upstream's active module refresh interval.
	defaultRefreshInterval = 15 * time.Minute
	// defaultRemoteTimeout bounds one `git ls-remote`, as upstream's 30 s JGit
	// timeout does.
	defaultRemoteTimeout = 30 * time.Second
)

// urlUserInfo matches scheme://user:secret@host so a git error can be logged
// without leaking credentials, like ModuleRefreshTransactions.withoutUserInfo.
var urlUserInfo = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://)[^/@\s]+@`)

// Refresher polls every module's git tags and records new versions. Upstream
// spreads this across a leased Quartz poller; this implementation refreshes
// the modules in sequence on every tick.
type Refresher struct {
	Store    store.Querier
	Logger   *slog.Logger
	Interval time.Duration
	Timeout  time.Duration
	// ListTags is overridden by tests. Nil uses `git ls-remote`.
	ListTags func(ctx context.Context, source string) (map[string]string, error)
}

// NewRefresher builds a refresher with the production clock and defaults.
func NewRefresher(st store.Querier, logger *slog.Logger) *Refresher {
	if logger == nil {
		logger = slog.Default()
	}
	return &Refresher{
		Store:    st,
		Logger:   logger,
		Interval: defaultRefreshInterval,
		Timeout:  defaultRemoteTimeout,
	}
}

// Run ticks until ctx is cancelled.
func (r *Refresher) Run(ctx context.Context) {
	interval := r.Interval
	if interval <= 0 {
		interval = defaultRefreshInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	r.RefreshAll(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.RefreshAll(ctx)
		}
	}
}

// RefreshAll refreshes every module. One unreachable repository does not stop
// the others, matching upstream's per-module failure handling.
func (r *Refresher) RefreshAll(ctx context.Context) error {
	modules, err := r.Store.ListModules(ctx)
	if err != nil {
		return fmt.Errorf("list modules: %w", err)
	}
	for _, module := range modules {
		if err := r.refreshModule(ctx, module); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			r.logger().Warn("module refresh failed",
				"module", module.ID, "source", redactURL(module.Source), "error", err)
		}
	}
	return nil
}

func (r *Refresher) refreshModule(ctx context.Context, module store.Module) error {
	tags, err := r.listTags(ctx, module.Source)
	if err != nil {
		return fmt.Errorf("list tags: %w", err)
	}
	versions := canonicalVersions(tags, module.TagPrefix)
	existing, err := r.Store.ListModuleVersions(ctx, module.ID)
	if err != nil {
		return fmt.Errorf("list versions: %w", err)
	}

	known := make(map[string]bool, len(existing))
	for _, version := range existing {
		known[version.Version] = true
	}
	all := existing
	for version, ref := range versions {
		if known[version] {
			continue
		}
		tag := ref.tag
		created, err := r.Store.CreateModuleVersion(ctx, store.CreateModuleVersionParams{
			ID:         uuid.NewString(),
			ModuleID:   module.ID,
			Version:    version,
			CommitInfo: ref.commit,
			GitTag:     &tag,
			Status:     "active",
		})
		if err != nil {
			// shortcut: a concurrent replica may have inserted the same
			// version; the next tick recomputes the latest version.
			if isUniqueViolation(err) {
				continue
			}
			return fmt.Errorf("create version %s: %w", version, err)
		}
		all = append(all, created)
	}

	latest := latestVersion(all)
	if module.LatestVersion != nil && *module.LatestVersion == latest {
		return nil
	}
	if _, err := r.Store.UpdateModule(ctx, store.UpdateModuleParams{
		ID:            module.ID,
		Name:          module.Name,
		Description:   module.Description,
		Provider:      module.Provider,
		Source:        module.Source,
		VcsID:         module.VcsID,
		SshID:         module.SshID,
		TagPrefix:     module.TagPrefix,
		Folder:        module.Folder,
		LatestVersion: &latest,
		UpdatedBy:     module.UpdatedBy,
	}); err != nil {
		return fmt.Errorf("update latest version: %w", err)
	}
	return nil
}

func (r *Refresher) listTags(ctx context.Context, source string) (map[string]string, error) {
	if r.ListTags != nil {
		return r.ListTags(ctx, source)
	}
	return r.remoteTags(ctx, source)
}

func (r *Refresher) remoteTags(ctx context.Context, source string) (map[string]string, error) {
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = defaultRemoteTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "ls-remote", "--tags", "--", source)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return nil, errors.New(redactURL(message))
	}
	return parseLsRemote(stdout.String()), nil
}

func (r *Refresher) logger() *slog.Logger {
	if r.Logger == nil {
		return slog.Default()
	}
	return r.Logger
}

func redactURL(message string) string {
	return urlUserInfo.ReplaceAllString(message, "$1")
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
