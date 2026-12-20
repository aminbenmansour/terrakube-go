// Package registry keeps the private module registry data in sync with the
// modules' git repositories. The protocol handlers live here too.
package registry

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/vcs"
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
	// VCSAllowLocal permits loopback VCS API URLs, as the API's discovery
	// setting does. GitHub App tokens are minted over this API.
	VCSAllowLocal bool
	// runGit is overridden by tests. Nil runs the local git client.
	runGit func(ctx context.Context, env []string, args ...string) (stdout []byte, stderr string, err error)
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
	tags, err := r.listTags(ctx, module)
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

func (r *Refresher) listTags(ctx context.Context, module store.Module) (map[string]string, error) {
	if r.ListTags != nil {
		return r.ListTags(ctx, module.Source)
	}
	return r.remoteTags(ctx, module)
}

func (r *Refresher) remoteTags(ctx context.Context, module store.Module) (map[string]string, error) {
	env, cleanup, err := r.gitAuth(ctx, module)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	timeout := r.Timeout
	if timeout <= 0 {
		timeout = defaultRemoteTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	stdout, stderr, err := r.runGitCommand(ctx, env, "ls-remote", "--tags", "--", module.Source)
	if err != nil {
		message := strings.TrimSpace(stderr)
		if message == "" {
			message = err.Error()
		}
		return nil, errors.New(redactURL(message))
	}
	return parseLsRemote(string(stdout)), nil
}

func (r *Refresher) runGitCommand(ctx context.Context, env []string, args ...string) ([]byte, string, error) {
	if r.runGit != nil {
		return r.runGit(ctx, env, args...)
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.String(), err
}

// gitAuth builds the environment for one module's git command. SSH wins when
// both relationships are set, as upstream's ModuleRefreshJob does.
func (r *Refresher) gitAuth(ctx context.Context, module store.Module) ([]string, func(), error) {
	base := gitEnv()
	if module.SshID != nil && *module.SshID != "" {
		key, err := r.Store.GetSSHKey(ctx, *module.SshID)
		if err != nil {
			return nil, nil, fmt.Errorf("get ssh key: %w", err)
		}
		return sshGitEnv(base, key)
	}
	if module.VcsID != nil && *module.VcsID != "" {
		row, err := r.Store.GetVCS(ctx, *module.VcsID)
		if err != nil {
			return nil, nil, fmt.Errorf("get vcs connection: %w", err)
		}
		env, err := r.vcsGitEnv(ctx, base, row, module.Source)
		if err != nil {
			return nil, nil, err
		}
		return env, func() {}, nil
	}
	return base, func() {}, nil
}

// gitEnv disables interactive credential prompts so a missing credential fails
// the refresh instead of hanging the poller.
func gitEnv() []string {
	return append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=true")
}

func (r *Refresher) vcsGitEnv(ctx context.Context, base []string, row store.Vc, source string) ([]string, error) {
	kind := strings.ToUpper(strings.TrimSpace(row.VcsType))
	switch kind {
	case vcs.TypeGitHub, vcs.TypeGitLab, vcs.TypeBitbucket, vcs.TypeAzureDevOps, vcs.TypeAzureSPMI:
	default:
		return base, nil
	}

	connection := vcs.Connection{
		Type:           row.VcsType,
		ClientID:       stringOrEmpty(row.ClientID),
		APIURL:         stringOrEmpty(row.ApiUrl),
		AccessToken:    stringOrEmpty(row.AccessToken),
		PrivateKey:     stringOrEmpty(row.PrivateKey),
		ConnectionType: stringOrEmpty(row.ConnectionType),
		AllowLocal:     r.VCSAllowLocal,
	}
	token := connection.AccessToken
	if kind == vcs.TypeAzureSPMI {
		minted, err := vcs.RepositoryToken(ctx, connection, source)
		if err != nil {
			return nil, fmt.Errorf("get Azure managed identity token: %w", err)
		}
		token = minted
	} else if token == "" && kind == vcs.TypeGitHub && strings.TrimSpace(connection.PrivateKey) != "" {
		minted, err := vcs.RepositoryToken(ctx, connection, source)
		if err != nil {
			return nil, fmt.Errorf("get GitHub App token: %w", err)
		}
		token = minted
	}
	if token == "" {
		return base, nil
	}
	user, password := vcsGitUsername(row, kind, token)
	if user == "" {
		return base, nil
	}
	header := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+password))
	return withGitConfig(base, "http.extraHeader", header), nil
}

func vcsGitUsername(row store.Vc, kind, token string) (string, string) {
	switch kind {
	case vcs.TypeGitHub:
		if strings.EqualFold(strings.TrimSpace(stringOrEmpty(row.ConnectionType)), "OAUTH") {
			return token, ""
		}
		return "x-access-token", token
	case vcs.TypeGitLab:
		return "oauth2", token
	case vcs.TypeBitbucket:
		return "x-token-auth", token
	case vcs.TypeAzureDevOps, vcs.TypeAzureSPMI:
		return "dummy", token
	default:
		return "", ""
	}
}

// withGitConfig passes the credential as git configuration in the environment
// instead of the command line, where ps could read it.
func withGitConfig(base []string, key, value string) []string {
	trimmed := make([]string, 0, len(base)+3)
	for _, entry := range base {
		if !strings.HasPrefix(entry, "GIT_CONFIG_") {
			trimmed = append(trimmed, entry)
		}
	}
	return append(trimmed,
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0="+key,
		"GIT_CONFIG_VALUE_0="+value,
	)
}

func sshGitEnv(base []string, key store.Ssh) ([]string, func(), error) {
	if key.PrivateKey == nil || strings.TrimSpace(*key.PrivateKey) == "" {
		return nil, nil, errors.New("ssh key has no private key")
	}
	file, err := os.CreateTemp("", "terrakube-module-key-*")
	if err != nil {
		return nil, nil, fmt.Errorf("create ssh key file: %w", err)
	}
	path := file.Name()
	cleanup := func() { _ = os.Remove(path) }
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		cleanup()
		return nil, nil, fmt.Errorf("protect ssh key file: %w", err)
	}
	contents := *key.PrivateKey
	if !strings.HasSuffix(contents, "\n") {
		contents += "\n"
	}
	if _, err := file.WriteString(contents); err != nil {
		_ = file.Close()
		cleanup()
		return nil, nil, fmt.Errorf("write ssh key file: %w", err)
	}
	if err := file.Close(); err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("close ssh key file: %w", err)
	}
	command := "ssh -i " + shellQuote(path) +
		" -o IdentitiesOnly=yes -o PreferredAuthentications=publickey -o BatchMode=yes" +
		" -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR"
	return setEnv(base, "GIT_SSH_COMMAND", command), cleanup, nil
}

// shellQuote single-quotes a value for GIT_SSH_COMMAND, which git runs through
// a shell.
func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func setEnv(env []string, key, value string) []string {
	prefix := key + "="
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, prefix) {
			out = append(out, entry)
		}
	}
	return append(out, prefix+value)
}

func stringOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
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
