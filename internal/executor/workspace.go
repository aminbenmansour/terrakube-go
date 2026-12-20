package executor

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/vcs"
	"github.com/aminbenmansour/terrakube-go/internal/workloadidentity"
)

const (
	backendOverrideFile = "terrakube_override.tf"
	workspaceSSHDir     = ".ssh"
	moduleSSHDir        = ".sshModule"
)

// preparedWorkspace is a job's isolated working tree and the environment it
// should run with. secrets are the values that must never reach a log.
type preparedWorkspace struct {
	workDir string
	runDir  string
	env     []string
	secrets []string
	// tools are the cloned tools repository paths, resolved on first use so a
	// job without scripts never clones it.
	tools      toolsPaths
	toolsReady bool
	// cloneEnv is the git environment (with credentials) used for the workspace
	// clone and later fetches against its origin.
	cloneEnv []string
	// runVariablesFile holds the structured HCL literals of a CLI run when
	// there are any; it is passed with -var-file through TF_CLI_ARGS_*.
	runVariablesFile string
	// terraformOutput is `terraform output -json` captured after apply or
	// destroy, exposed to the step's scripts as upstream's terraformOutput.
	terraformOutput string
}

// prepareWorkspace downloads and extracts the run configuration, writes the
// HTTP backend override and builds the process environment.
func (e *Executor) prepareWorkspace(ctx context.Context, job store.Job, ws store.Workspace, step store.Step, flow jobflow.Step) (*preparedWorkspace, error) {
	workDir, err := os.MkdirTemp(e.deps.WorkDir, fmt.Sprintf("terrakube-job-%d-", job.ID))
	if err != nil {
		return nil, fmt.Errorf("create workspace: %w", err)
	}

	cfg, isGit := gitSource(job, ws)
	cloneEnv := gitEnv()
	workspaceKey := ""
	var workspacePrivateKey, tempSSHPath string
	if isGit {
		if strings.TrimSpace(stringValue(ws.VcsID)) == "" && ws.SshID != nil && strings.TrimSpace(*ws.SshID) != "" {
			var err error
			workspacePrivateKey, err = e.loadSSHKey(ctx, *ws.SshID)
			if err != nil {
				_ = os.RemoveAll(workDir)
				return nil, err
			}
			tempSSHPath, err = writeTempSSHKey(e.deps.WorkDir, workspacePrivateKey)
			if err != nil {
				_ = os.RemoveAll(workDir)
				return nil, err
			}
		}
		var err error
		cloneEnv, err = e.workspaceCloneEnv(ctx, ws, cloneEnv, tempSSHPath, cfg.URL)
		if err != nil {
			_ = os.Remove(tempSSHPath)
			_ = os.RemoveAll(workDir)
			return nil, err
		}
	}
	if err := e.acquireConfiguration(ctx, job, ws, workDir, cloneEnv); err != nil {
		_ = os.Remove(tempSSHPath)
		_ = os.RemoveAll(workDir)
		return nil, err
	}
	if tempSSHPath != "" {
		// Move the clone key into the workspace so Terraform can reuse it and
		// the job's directory cleanup removes it; the clone destination had to
		// stay empty until git finished.
		_ = os.Remove(tempSSHPath)
		var err error
		workspaceKey, err = writeSSHKeyContents(workspacePrivateKey, workDir, workspaceSSHDir)
		if err != nil {
			_ = os.RemoveAll(workDir)
			return nil, err
		}
		cloneEnv = setEnvironment(cloneEnv, "GIT_SSH_COMMAND", sshGitCommand(workspaceKey))
	} else if !isGit {
		var err error
		workspaceKey, err = e.prepareWorkspaceSSHKey(ctx, ws, workDir)
		if err != nil {
			_ = os.RemoveAll(workDir)
			return nil, err
		}
	}
	moduleKey, err := e.prepareModuleSSHKey(ctx, ws, workDir)
	if err != nil {
		_ = os.RemoveAll(workDir)
		return nil, err
	}

	runDir := workDir
	if folder := firstFolder(ws.Folder); folder != "" {
		candidate := filepath.Join(workDir, folder)
		if info, statErr := os.Stat(candidate); statErr == nil && info.IsDir() {
			runDir = candidate
		}
	}

	if err := e.writeBackendOverride(runDir, job, ws); err != nil {
		_ = os.RemoveAll(workDir)
		return nil, err
	}

	env, secrets, err := e.environment(ctx, job, ws, step, flow)
	if err != nil {
		_ = os.RemoveAll(workDir)
		return nil, err
	}
	env, credentialSecrets, err := e.dynamicCredentials(ctx, job, ws, env, workDir)
	if err != nil {
		_ = os.RemoveAll(workDir)
		return nil, err
	}
	secrets = append(secrets, credentialSecrets...)
	if key := terraformSSHKey(workspaceKey, moduleKey); key != "" {
		env = setEnvironment(env, "GIT_SSH_COMMAND", sshGitCommand(key))
	}
	prepared := &preparedWorkspace{workDir: workDir, runDir: runDir, env: env, secrets: secrets, cloneEnv: cloneEnv}
	if job.VariablesAsArguments {
		_, structured, err := jobRunVariables(job)
		if err != nil {
			_ = os.RemoveAll(workDir)
			return nil, err
		}
		if len(structured) > 0 {
			path, err := writeRunVariablesFile(workDir, structured)
			if err != nil {
				_ = os.RemoveAll(workDir)
				return nil, fmt.Errorf("write run variables file: %w", err)
			}
			prepared.runVariablesFile = path
		}
	}
	return prepared, nil
}

// gitConfig is a resolved Git source for a job.
type gitConfig struct {
	URL string
	Ref string
}

// acquireConfiguration populates dest from the job's Git source when it has
// one, and otherwise falls back to the uploaded configuration tarball.
func (e *Executor) acquireConfiguration(ctx context.Context, job store.Job, ws store.Workspace, dest string, cloneEnv []string) error {
	if cfg, ok := gitSource(job, ws); ok {
		return e.cloneConfiguration(ctx, cfg, dest, cloneEnv)
	}
	return e.downloadConfiguration(ctx, job, dest)
}

// prepareWorkspaceSSHKey writes the workspace's SSH private key into .ssh so
// the clone and Terraform's module downloads can use it. A workspace with a
// VCS connection uses that connection instead, as upstream does.
func (e *Executor) prepareWorkspaceSSHKey(ctx context.Context, ws store.Workspace, workDir string) (string, error) {
	if strings.TrimSpace(stringValue(ws.VcsID)) != "" || ws.SshID == nil || strings.TrimSpace(*ws.SshID) == "" {
		return "", nil
	}
	return e.writeSSHKeyFile(ctx, *ws.SshID, workDir, workspaceSSHDir)
}

// prepareModuleSSHKey writes the workspace's module_ssh_key into .sshModule
// for Terraform's module downloads.
func (e *Executor) prepareModuleSSHKey(ctx context.Context, ws store.Workspace, workDir string) (string, error) {
	if ws.ModuleSshKey == nil || strings.TrimSpace(*ws.ModuleSshKey) == "" {
		return "", nil
	}
	return e.writeSSHKeyFile(ctx, *ws.ModuleSshKey, workDir, moduleSSHDir)
}

func (e *Executor) loadSSHKey(ctx context.Context, id string) (string, error) {
	key, err := e.deps.Store.GetSSHKey(ctx, id)
	if err != nil {
		return "", transient(fmt.Errorf("load ssh key: %w", err))
	}
	privateKey := stringValue(key.PrivateKey)
	if strings.TrimSpace(privateKey) == "" {
		return "", errors.New("ssh key has no private key")
	}
	return privateKey, nil
}

func (e *Executor) writeSSHKeyFile(ctx context.Context, id, workDir, dir string) (string, error) {
	privateKey, err := e.loadSSHKey(ctx, id)
	if err != nil {
		return "", err
	}
	return writeSSHKeyContents(privateKey, workDir, dir)
}

func writeSSHKeyContents(privateKey, workDir, dir string) (string, error) {
	name := "id_ed25519"
	if strings.HasPrefix(privateKey, "-----BEGIN RSA PRIVATE KEY-----") {
		name = "id_rsa"
	}
	keyDir := filepath.Join(workDir, dir)
	if err := os.MkdirAll(keyDir, 0o700); err != nil {
		return "", fmt.Errorf("create ssh key directory: %w", err)
	}
	path := filepath.Join(keyDir, name)
	contents := privateKey
	if !strings.HasSuffix(contents, "\n") {
		contents += "\n"
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		return "", fmt.Errorf("write ssh key: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return "", fmt.Errorf("protect ssh key: %w", err)
	}
	return path, nil
}

func writeTempSSHKey(dir, privateKey string) (string, error) {
	if dir == "" {
		dir = os.TempDir()
	}
	file, err := os.CreateTemp(dir, "terrakube-workspace-key-*")
	if err != nil {
		return "", fmt.Errorf("create ssh key file: %w", err)
	}
	path := file.Name()
	cleanup := func() { _ = os.Remove(path) }
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		cleanup()
		return "", fmt.Errorf("protect ssh key file: %w", err)
	}
	contents := privateKey
	if !strings.HasSuffix(contents, "\n") {
		contents += "\n"
	}
	if _, err := file.WriteString(contents); err != nil {
		_ = file.Close()
		cleanup()
		return "", fmt.Errorf("write ssh key file: %w", err)
	}
	if err := file.Close(); err != nil {
		cleanup()
		return "", fmt.Errorf("close ssh key file: %w", err)
	}
	return path, nil
}

// terraformSSHKey picks the key Terraform uses for module downloads: the
// workspace's module SSH key when set, otherwise its workspace SSH key.
func terraformSSHKey(workspaceKey, moduleKey string) string {
	if moduleKey != "" {
		return moduleKey
	}
	return workspaceKey
}

// workspaceCloneEnv authenticates the workspace clone with its VCS connection
// or SSH key, and leaves a public repository anonymous.
func (e *Executor) workspaceCloneEnv(ctx context.Context, ws store.Workspace, base []string, sshKey, repository string) ([]string, error) {
	if vcsID := strings.TrimSpace(stringValue(ws.VcsID)); vcsID != "" {
		row, err := e.deps.Store.GetVCS(ctx, vcsID)
		if err != nil {
			return nil, transient(fmt.Errorf("load workspace VCS connection: %w", err))
		}
		return e.vcsGitEnv(ctx, base, row, repository)
	}
	if sshKey != "" {
		return setEnvironment(base, "GIT_SSH_COMMAND", sshGitCommand(sshKey)), nil
	}
	return base, nil
}

func (e *Executor) vcsGitEnv(ctx context.Context, base []string, row store.Vc, repository string) ([]string, error) {
	kind := strings.ToUpper(strings.TrimSpace(row.VcsType))
	token := stringValue(row.AccessToken)
	if kind == vcs.TypeAzureSPMI {
		minted, err := vcs.RepositoryToken(ctx, vcsConnection(row, e.deps.VCSAllowLocal), repository)
		if err != nil {
			return nil, transient(fmt.Errorf("fetch the Azure managed identity token: %w", err))
		}
		token = minted
	} else if token == "" && kind == vcs.TypeGitHub && strings.TrimSpace(stringValue(row.PrivateKey)) != "" {
		minted, err := vcs.RepositoryToken(ctx, vcsConnection(row, e.deps.VCSAllowLocal), repository)
		if err != nil {
			return nil, transient(fmt.Errorf("fetch the workspace repository token: %w", err))
		}
		token = minted
	}
	header := vcsAuthHeader(kind, stringValue(row.ConnectionType), token)
	if header == "" {
		return base, nil
	}
	return withGitConfig(base, "http.extraHeader", header), nil
}

func vcsAuthHeader(kind, connectionType, token string) string {
	if token == "" {
		return ""
	}
	var user, password string
	switch strings.ToUpper(strings.TrimSpace(kind)) {
	case vcs.TypeGitHub:
		if strings.EqualFold(strings.TrimSpace(connectionType), "OAUTH") {
			user, password = token, ""
		} else {
			user, password = "x-access-token", token
		}
	case vcs.TypeGitLab:
		user, password = "oauth2", token
	case vcs.TypeBitbucket:
		user, password = "x-token-auth", token
	case vcs.TypeAzureDevOps, vcs.TypeAzureSPMI:
		user, password = "dummy", token
	default:
		return ""
	}
	return "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+password))
}

// withGitConfig passes a credential through git's environment instead of the
// command line, where ps could read it.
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

func sshGitCommand(path string) string {
	return "ssh -i " + shellQuote(path) +
		" -o IdentitiesOnly=yes -o PreferredAuthentications=publickey -o BatchMode=yes" +
		" -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR"
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// gitSource resolves the repository and revision a job should build from.
// A run created by the CLI or a VCS webhook carries override_source, while a
// run created from the UI uses the workspace source. Uploaded configuration
// tarballs and object-storage keys are not Git sources.
func gitSource(job store.Job, ws store.Workspace) (gitConfig, bool) {
	source := ws.Source
	if job.OverrideSource != nil && *job.OverrideSource != "" && !isConfigurationTarball(*job.OverrideSource) {
		source = job.OverrideSource
	}
	// "empty" is the placeholder a CLI-driven workspace is created with; it
	// means the run's configuration comes from the uploaded tarball.
	if source == nil || strings.TrimSpace(*source) == "" || strings.TrimSpace(*source) == "empty" {
		return gitConfig{}, false
	}

	ref := ""
	if ws.Branch != nil {
		ref = strings.TrimSpace(*ws.Branch)
	}
	// "remote-content" is the synthetic branch written when a run uploads its
	// configuration; it is not a real revision.
	if job.OverrideBranch != nil {
		if branch := strings.TrimSpace(*job.OverrideBranch); branch != "" && branch != "remote-content" {
			ref = branch
		}
	}
	if job.CommitID != nil && strings.TrimSpace(*job.CommitID) != "" {
		ref = strings.TrimSpace(*job.CommitID)
	}

	return gitConfig{URL: normalizeGitURL(*source), Ref: ref}, true
}

// normalizeGitURL strips the Terraform module source prefix some clients send.
func normalizeGitURL(source string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(source), "git::"))
}

func isConfigurationTarball(source string) bool {
	if strings.Contains(source, "/configuration-versions/") {
		return true
	}
	// Object-storage key written by run creation.
	return strings.HasPrefix(source, "content/") && strings.HasSuffix(source, "/terraformContent.tar.gz")
}

// sanitizeGitURL removes embedded credentials so they cannot reach logs.
func sanitizeGitURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.User == nil {
		return raw
	}
	parsed.User = nil
	return parsed.String()
}

func (e *Executor) cloneConfiguration(ctx context.Context, cfg gitConfig, dest string, env []string) error {
	if env == nil {
		env = gitEnv()
	}
	clone := exec.CommandContext(ctx, "git", "clone", "--quiet", "--no-checkout", "--", cfg.URL, dest)
	clone.Env = env
	if out, err := clone.CombinedOutput(); err != nil {
		return transient(fmt.Errorf("clone %s: %w: %s", sanitizeGitURL(cfg.URL), err, strings.TrimSpace(string(out))))
	}

	ref := cfg.Ref
	if ref == "" || ref == "HEAD" {
		if out, err := runGit(ctx, dest, env, "checkout", "--quiet"); err != nil {
			return fmt.Errorf("checkout default branch: %w: %s", err, out)
		}
		return e.checkoutSubmodules(ctx, dest, env)
	}

	// A commit id is not a ref name, but Git accepts it as a fetch refspec
	// source. Shallow-fetch it first and fall back to a full fetch when the
	// server refuses.
	out, err := runGit(ctx, dest, env, "fetch", "--quiet", "--depth", "1", "origin", ref)
	if err != nil {
		fullOut, fullErr := runGit(ctx, dest, env, "fetch", "--quiet", "origin")
		if fullErr != nil {
			return transient(fmt.Errorf("fetch %s from %s: %w: %s", ref, sanitizeGitURL(cfg.URL), err, strings.TrimSpace(out+fullOut)))
		}
		if checkoutOut, checkoutErr := runGit(ctx, dest, env, "checkout", "--quiet", "--detach", ref); checkoutErr != nil {
			return fmt.Errorf("checkout %s: %w: %s", ref, checkoutErr, checkoutOut)
		}
		return e.checkoutSubmodules(ctx, dest, env)
	}
	if checkoutOut, checkoutErr := runGit(ctx, dest, env, "checkout", "--quiet", "--detach", "FETCH_HEAD"); checkoutErr != nil {
		return fmt.Errorf("checkout %s: %w: %s", ref, checkoutErr, checkoutOut)
	}
	return e.checkoutSubmodules(ctx, dest, env)
}

func (e *Executor) checkoutSubmodules(ctx context.Context, dir string, env []string) error {
	if _, err := os.Stat(filepath.Join(dir, ".gitmodules")); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if out, err := runGit(ctx, dir, env, "submodule", "update", "--init", "--recursive", "--quiet"); err != nil {
		return transient(fmt.Errorf("update submodules: %w: %s", err, out))
	}
	return nil
}

// runGit runs a git command in dir and returns its combined output.
func runGit(ctx context.Context, dir string, env []string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	if env == nil {
		env = gitEnv()
	}
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// gitEnv disables interactive credential prompts so a missing credential fails
// the job instead of hanging the executor.
func gitEnv() []string {
	return append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=true")
}

// configurationClient bounds the tarball download; the job timeout alone can be
// two hours, which a black-holed mirror would consume.
var configurationClient = &http.Client{Timeout: 5 * time.Minute}

func (e *Executor) downloadConfiguration(ctx context.Context, job store.Job, dest string) error {
	if contentID := contentIDFromSource(job.OverrideSource); contentID != "" && e.deps.Storage != nil {
		rc, err := e.deps.Storage.Get(ctx, e.deps.Layout.Content(contentID))
		if err == nil {
			defer rc.Close()
			return extractTarGz(rc, dest)
		}
		if !errors.Is(err, storage.ErrNotFound) {
			return transient(fmt.Errorf("read configuration tarball: %w", err))
		}
	}

	if job.OverrideSource == nil || *job.OverrideSource == "" {
		return errors.New("job has no configuration source")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, *job.OverrideSource, nil)
	if err != nil {
		return err
	}
	resp, err := configurationClient.Do(req)
	if err != nil {
		return transient(fmt.Errorf("download configuration: %w", err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return transient(fmt.Errorf("download configuration: unexpected status %s", resp.Status))
	}
	return extractTarGz(resp.Body, dest)
}

// archiveLimits bounds how much a configuration archive may write. The limits
// protect the executor host from malformed or hostile uploads.
type archiveLimits struct {
	MaxFileBytes  int64
	MaxTotalBytes int64
	MaxEntries    int
}

var defaultArchiveLimits = archiveLimits{
	MaxFileBytes:  128 << 20, // 128 MiB per file
	MaxTotalBytes: 1 << 30,   // 1 GiB per archive
	MaxEntries:    100000,
}

func extractTarGz(r io.Reader, dest string) error {
	return extractTarGzWithLimits(r, dest, defaultArchiveLimits)
}

func extractTarGzWithLimits(r io.Reader, dest string, limits archiveLimits) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("open configuration archive: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	entries := 0
	var total int64
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read configuration archive: %w", err)
		}

		entries++
		if limits.MaxEntries > 0 && entries > limits.MaxEntries {
			return fmt.Errorf("configuration archive has more than %d entries", limits.MaxEntries)
		}

		name := filepath.Clean(header.Name)
		if name == "." || filepath.IsAbs(name) || strings.HasPrefix(name, ".."+string(filepath.Separator)) || name == ".." {
			continue
		}
		target := filepath.Join(dest, name)
		if !strings.HasPrefix(target, filepath.Clean(dest)+string(filepath.Separator)) && target != filepath.Clean(dest) {
			continue
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o750); err != nil {
				return err
			}
		case tar.TypeReg:
			if limits.MaxFileBytes > 0 && header.Size > limits.MaxFileBytes {
				_ = os.Remove(target)
				return fmt.Errorf("configuration file %s exceeds %d bytes", name, limits.MaxFileBytes)
			}
			if limits.MaxTotalBytes > 0 {
				total += header.Size
				if total > limits.MaxTotalBytes {
					_ = os.Remove(target)
					return fmt.Errorf("configuration archive exceeds %d bytes", limits.MaxTotalBytes)
				}
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
				return err
			}
			mode := os.FileMode(header.Mode).Perm()
			if mode == 0 {
				mode = 0o640
			}
			file, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
			if err != nil {
				return err
			}
			if _, err := io.Copy(file, tr); err != nil {
				_ = file.Close()
				return err
			}
			if err := file.Close(); err != nil {
				return err
			}
		case tar.TypeSymlink, tar.TypeLink:
			// Symlinks and hardlinks could escape the workspace or point at
			// host files, so they are dropped rather than extracted.
			continue
		}
	}
}

func (e *Executor) writeBackendOverride(runDir string, job store.Job, ws store.Workspace) error {
	address := fmt.Sprintf("%s/tfstate/v1/organization/%s/workspace/%s/backend/terraform.tfstate",
		strings.TrimRight(e.deps.PublicURL, "/"), job.OrganizationID, job.WorkspaceID)
	content := fmt.Sprintf("terraform {\n  backend \"http\" {\n    address = %q\n  }\n}\n", address)
	return os.WriteFile(filepath.Join(runDir, backendOverrideFile), []byte(content), 0o640)
}

func (e *Executor) environment(ctx context.Context, job store.Job, ws store.Workspace, step store.Step, flow jobflow.Step) ([]string, []string, error) {
	env := []string{
		"TF_IN_AUTOMATION=true",
		"TF_INPUT=0",
		"CHECKPOINT_DISABLE=1",
	}
	var secrets []string

	if e.deps.InternalTokenSecret != "" {
		token, err := internalauth.Sign(e.deps.InternalTokenSecret, internalauth.Claims{
			OrganizationID: job.OrganizationID,
			WorkspaceID:    job.WorkspaceID,
			JobID:          fmt.Sprintf("%d", job.ID),
			StepID:         step.ID,
			ExpiresAt:      jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
		})
		if err != nil {
			return nil, nil, fmt.Errorf("mint workspace token: %w", err)
		}
		env = append(env,
			"TF_HTTP_USERNAME=terraform",
			"TF_HTTP_PASSWORD="+token,
		)
		secrets = append(secrets, token)
	}

	variables, err := e.deps.Store.ListVariablesByWorkspace(ctx, ws.ID)
	if err != nil {
		return nil, nil, transient(fmt.Errorf("load workspace variables: %w", err))
	}
	// A workspace variable shadows an organization global with the same key in
	// the same category; upstream's loadDefault uses putIfAbsent per category.
	defined := map[string]bool{}
	for _, variable := range variables {
		if variable.Incomplete {
			continue
		}
		defined[strings.ToUpper(variable.VariableCategory)+"\x00"+variable.VariableKey] = true
		if variable.Sensitive && variable.VariableValue != "" {
			secrets = append(secrets, variable.VariableValue)
		}
		switch strings.ToUpper(variable.VariableCategory) {
		case "ENV":
			env = append(env, variable.VariableKey+"="+variable.VariableValue)
		default:
			env = append(env, "TF_VAR_"+variable.VariableKey+"="+variable.VariableValue)
		}
	}

	globals, err := e.deps.Store.ListGlobalVariablesByOrganization(ctx, job.OrganizationID)
	if err != nil {
		return nil, nil, transient(fmt.Errorf("load global variables: %w", err))
	}
	byCategoryKey := make(map[string]store.Globalvar, len(globals))
	for _, variable := range globals {
		byCategoryKey[strings.ToUpper(variable.VariableCategory)+"\x00"+variable.VariableKey] = variable
	}
	// A step with inputs names the globals it wants instead of loading every
	// global of that category, as upstream's loadInputData does; the named
	// value is a global key, written with or without a leading $.
	env = append(env, flowInputs(flow.InputsEnv, "ENV", byCategoryKey, defined, &secrets)...)
	env = append(env, flowInputs(flow.InputsTerraform, "TERRAFORM", byCategoryKey, defined, &secrets)...)
	for _, variable := range globals {
		if (variable.VariableCategory == "ENV" && len(flow.InputsEnv) > 0) ||
			(variable.VariableCategory != "ENV" && len(flow.InputsTerraform) > 0) {
			continue
		}
		if defined[strings.ToUpper(variable.VariableCategory)+"\x00"+variable.VariableKey] {
			continue
		}
		if variable.Sensitive && variable.VariableValue != "" {
			secrets = append(secrets, variable.VariableValue)
		}
		switch variable.VariableCategory {
		case "ENV":
			env = append(env, variable.VariableKey+"="+variable.VariableValue)
		default:
			env = append(env, "TF_VAR_"+variable.VariableKey+"="+variable.VariableValue)
		}
	}

	env, err = applyJobVariables(job, env)
	if err != nil {
		return nil, nil, fmt.Errorf("load job variables: %w", err)
	}

	env, extensionSecrets, err := e.privateExtensionVariables(ctx, env)
	if err != nil {
		return nil, nil, err
	}
	secrets = append(secrets, extensionSecrets...)

	// The HTTP backend override knows only `address`, so -backend-config
	// arguments written for the workspace's own backend type are rejected by
	// terraform init. Name what was dropped, never the values (#3858).
	const cliArgsInit = "TF_CLI_ARGS_init="
	filtered := env[:0]
	for _, entry := range env {
		if strings.HasPrefix(entry, cliArgsInit) {
			stripped, removed := stripBackendConfigArguments(strings.TrimPrefix(entry, cliArgsInit))
			if len(removed) > 0 {
				e.deps.Logger.Warn("ignoring -backend-config arguments of TF_CLI_ARGS_init: state is kept by the Terrakube HTTP backend, which does not accept them",
					"job_id", job.ID, "arguments", strings.Join(removed, ", "))
				if stripped == "" {
					continue
				}
				entry = cliArgsInit + stripped
			}
		}
		filtered = append(filtered, entry)
	}
	return filtered, secrets, nil
}

// flowInputs resolves a step's inputsEnv or inputsTerraform entries: each value
// names an organization global (a leading $ is stripped) whose value becomes
// the entry's value. A key already defined by the workspace keeps its value.
func flowInputs(inputs map[string]string, category string, globals map[string]store.Globalvar, defined map[string]bool, secrets *[]string) []string {
	if len(inputs) == 0 {
		return nil
	}
	keys := make([]string, 0, len(inputs))
	for key := range inputs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var env []string
	for _, key := range keys {
		name := strings.ReplaceAll(strings.TrimSpace(inputs[key]), "$", "")
		global, ok := globals[category+"\x00"+name]
		if !ok || defined[category+"\x00"+key] {
			continue
		}
		defined[category+"\x00"+key] = true
		if global.Sensitive && global.VariableValue != "" {
			*secrets = append(*secrets, global.VariableValue)
		}
		if category == "ENV" {
			env = append(env, key+"="+global.VariableValue)
		} else {
			env = append(env, "TF_VAR_"+key+"="+global.VariableValue)
		}
	}
	return env
}

// dynamicCredentials mints workload identity tokens and provider credential
// files for the dynamic credential flags a run sets, as upstream's executor
// receives them from the API.
func (e *Executor) dynamicCredentials(ctx context.Context, job store.Job, ws store.Workspace, env []string, workDir string) ([]string, []string, error) {
	if e.deps.WorkloadIdentity == nil {
		return env, nil, nil
	}
	vars := make(map[string]string, len(env))
	enabled := false
	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		vars[key] = value
		switch key {
		case "ENABLE_DYNAMIC_CREDENTIALS_AZURE", "ENABLE_DYNAMIC_CREDENTIALS_AWS",
			"ENABLE_DYNAMIC_CREDENTIALS_GCP", "ENABLE_DYNAMIC_CREDENTIALS_VAULT":
			enabled = true
		}
	}
	if !enabled {
		return env, nil, nil
	}
	org, err := e.deps.Store.GetOrganization(ctx, job.OrganizationID)
	if err != nil {
		return nil, nil, fmt.Errorf("load organization for dynamic credentials: %w", err)
	}
	info := workloadidentity.Job{
		ID:               job.ID,
		OrganizationID:   job.OrganizationID,
		OrganizationName: org.Name,
		WorkspaceID:      ws.ID,
		WorkspaceName:    ws.Name,
	}
	if ws.ProjectID != nil && *ws.ProjectID != "" {
		project, err := e.deps.Store.GetProject(ctx, *ws.ProjectID)
		if err != nil {
			return nil, nil, fmt.Errorf("load project for dynamic credentials: %w", err)
		}
		info.ProjectName = project.Name
	}
	entries, secrets, err := e.deps.WorkloadIdentity.Credentials(ctx, info, vars, workDir)
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range entries {
		key, value, _ := strings.Cut(entry, "=")
		env = setEnvironment(env, key, value)
	}
	return env, secrets, nil
}

// cleanupStaleWorkspaces removes job directories left behind by a crashed or
// killed executor. Recent directories are kept because another executor may
// still be using them.
func cleanupStaleWorkspaces(root string, maxAge time.Duration) error {
	if root == "" || maxAge <= 0 {
		return nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	cutoff := time.Now().Add(-maxAge)
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "terrakube-job-") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(cutoff) {
			continue
		}
		if err := os.RemoveAll(filepath.Join(root, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func contentIDFromSource(source *string) string {
	if source == nil {
		return ""
	}
	const marker = "/configuration-versions/"
	idx := strings.Index(*source, marker)
	if idx < 0 {
		return ""
	}
	rest := (*source)[idx+len(marker):]
	end := strings.IndexByte(rest, '/')
	if end <= 0 {
		return ""
	}
	return rest[:end]
}

func firstFolder(folder *string) string {
	if folder == nil {
		return ""
	}
	first := strings.TrimSpace(strings.Split(*folder, ",")[0])
	first = strings.TrimPrefix(first, "/")
	first = strings.TrimSuffix(first, "/")
	if first == "." {
		return ""
	}
	return first
}
