package executor

import (
	"context"
	"encoding/base64"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/vcs"
)

const (
	toolsRepositoryDir = ".terrakube/toolsRepository"
	toolsDirectory     = ".terrakube/tools"
)

// toolsPaths are the directories a custom script sees: the cloned tools
// repository, the Groovy classpath made from its source directories, and the
// Bash PATH entries of its executable scripts.
type toolsPaths struct {
	repository string
	classpath  string
	bashPath   string
}

// scriptTools clones the configured tools repository once per prepared
// workspace and returns the paths upstream's BashEngine and GroovyEngine add.
// A clone failure leaves an empty directory and the scripts still run, as
// upstream's createToolsDirectory does.
func (e *Executor) scriptTools(ctx context.Context, prepared *preparedWorkspace) toolsPaths {
	if prepared.toolsReady {
		return prepared.tools
	}
	prepared.toolsReady = true

	prepared.tools.repository = filepath.Join(prepared.runDir, toolsRepositoryDir)
	_ = os.RemoveAll(prepared.tools.repository)
	if err := os.MkdirAll(prepared.tools.repository, 0o755); err != nil {
		e.deps.Logger.Warn("could not create the tools repository directory",
			"directory", prepared.tools.repository, "error", err)
		return prepared.tools
	}
	if e.deps.ToolsRepository != "" {
		if err := e.cloneToolsRepository(ctx, prepared); err != nil {
			e.deps.Logger.Warn("could not clone the tools repository",
				"repository", sanitizeGitURL(e.deps.ToolsRepository), "error", err)
		}
	}

	prepared.tools.classpath = groovyClasspath(prepared.tools.repository)
	prepared.tools.bashPath = bashToolsPath(prepared.runDir, prepared.tools.repository)
	return prepared.tools
}

func (e *Executor) cloneToolsRepository(ctx context.Context, prepared *preparedWorkspace) error {
	args := []string{"clone", "--quiet", "--depth", "1"}
	if branch := strings.TrimSpace(e.deps.ToolsBranch); branch != "" {
		args = append(args, "--branch", branch)
	}
	args = append(args, "--", e.deps.ToolsRepository, prepared.tools.repository)
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Env = toolsGitEnv(prepared.env)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// toolsGitEnv authenticates the tools clone through the private-extension
// variables the workspace set, without putting the token in the command line.
func toolsGitEnv(env []string) []string {
	token := environmentValue(env, "TERRAKUBE_PRIVATE_EXTENSION_REPO_TOKEN")
	base := gitEnv()
	if token == "" {
		return base
	}
	user := "x-access-token"
	password := token
	switch strings.ToUpper(environmentValue(env, "TERRAKUBE_PRIVATE_EXTENSION_REPO_TYPE")) {
	case vcs.TypeGitLab:
		user = "oauth2"
	case vcs.TypeBitbucket:
		user = "x-token-auth"
	case vcs.TypeAzureDevOps, "AZURE_SP_MI":
		user = "dummy"
	case vcs.TypeGitHub:
		if strings.EqualFold(environmentValue(env, "TERRAKUBE_PRIVATE_EXTENSION_REPO_TOKEN_TYPE"), "OAUTH") {
			user, password = token, ""
		}
	}
	header := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+password))
	trimmed := make([]string, 0, len(base)+3)
	for _, entry := range base {
		if !strings.HasPrefix(entry, "GIT_CONFIG_") {
			trimmed = append(trimmed, entry)
		}
	}
	return append(trimmed,
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=http.extraHeader",
		"GIT_CONFIG_VALUE_0="+header,
	)
}

// groovyClasspath makes the repository and every directory under it holding a
// Groovy source file resolvable by the Groovy launcher, as
// GroovyProcessRunner's script roots do. An empty repository adds nothing.
func groovyClasspath(repository string) string {
	dirs := sourceDirectories(repository, ".groovy")
	if len(dirs) == 0 {
		return ""
	}
	if info, err := os.Stat(repository); err == nil && info.IsDir() {
		dirs = append([]string{repository}, dirs...)
	}
	return strings.Join(uniqueStrings(dirs), string(os.PathListSeparator))
}

// bashToolsPath marks the repository's and workspace's shell scripts executable
// and returns the directories to prepend to PATH.
func bashToolsPath(runDir, repository string) string {
	dirs := []string{}
	for _, file := range sourceFiles(repository, ".sh") {
		_ = os.Chmod(file, 0o755)
		dirs = append(dirs, filepath.Dir(file))
	}
	for _, file := range sourceFiles(runDir, ".sh") {
		_ = os.Chmod(file, 0o755)
		dirs = append(dirs, filepath.Dir(file))
	}
	// The workspace's own .terrakube/tools tree holds provider downloads and
	// other executables scripts invoke by name.
	toolsDir := filepath.Join(runDir, toolsDirectory)
	_ = filepath.WalkDir(toolsDir, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() {
			dirs = append(dirs, path)
		}
		return nil
	})
	return strings.Join(uniqueStrings(dirs), string(os.PathListSeparator))
}

func sourceFiles(root, extension string) []string {
	var files []string
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(entry.Name(), extension) {
			files = append(files, path)
		}
		return nil
	})
	return files
}

func sourceDirectories(root, extension string) []string {
	dirs := make([]string, 0)
	for _, file := range sourceFiles(root, extension) {
		dirs = append(dirs, filepath.Dir(file))
	}
	return uniqueStrings(dirs)
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	unique := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		unique = append(unique, value)
	}
	return unique
}

// setEnvironment sets key in a KEY=value list, replacing an earlier value.
func setEnvironment(env []string, key, value string) []string {
	prefix := key + "="
	set := false
	for i, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			env[i] = prefix + value
			set = true
		}
	}
	if set {
		return env
	}
	return append(env, prefix+value)
}

// privateExtensionVariables turns the workspace's PRIVATE_EXTENSION_VCS_ID_AUTH
// into the variables ScriptEngineService authenticates the tools clone with. A
// missing connection or repository is logged and skipped, as upstream does; a
// failed installation-token exchange fails the job.
func (e *Executor) privateExtensionVariables(ctx context.Context, env []string) ([]string, []string, error) {
	id := environmentValue(env, "PRIVATE_EXTENSION_VCS_ID_AUTH")
	if id == "" {
		return env, nil, nil
	}
	row, err := e.deps.Store.GetVCS(ctx, id)
	if err != nil {
		e.deps.Logger.Warn("VCS for the private extension repository not found",
			"vcs_id", id, "error", err)
		return env, nil, nil
	}
	connectionType := stringValue(row.ConnectionType)
	env = setEnvironment(env, "TERRAKUBE_PRIVATE_EXTENSION_REPO_TYPE", row.VcsType)
	env = setEnvironment(env, "TERRAKUBE_PRIVATE_EXTENSION_REPO_TOKEN_TYPE", connectionType)
	token := stringValue(row.AccessToken)
	// Upstream's TokenService returns an empty token for AZURE_SP_MI here
	// instead of minting one; workspace clone and module refresh mint instead.
	if !strings.EqualFold(connectionType, "OAUTH") && !strings.EqualFold(row.VcsType, vcs.TypeAzureSPMI) {
		if e.deps.ToolsRepository == "" {
			e.deps.Logger.Error("missing tools repository configuration while configuring private extensions")
			return env, nil, nil
		}
		token, err = vcs.RepositoryToken(ctx, vcsConnection(row, e.deps.VCSAllowLocal), e.deps.ToolsRepository)
		if err != nil {
			return env, nil, transient(fmt.Errorf("fetch the private extension repository token: %w", err))
		}
	}
	if token == "" {
		return env, nil, nil
	}
	env = setEnvironment(env, "TERRAKUBE_PRIVATE_EXTENSION_REPO_TOKEN", token)
	return env, []string{token}, nil
}

// vcsConnection is what the vcs package needs from a stored connection.
func vcsConnection(row store.Vc, allowLocal bool) vcs.Connection {
	return vcs.Connection{
		Type:           row.VcsType,
		ClientID:       stringValue(row.ClientID),
		APIURL:         stringValue(row.ApiUrl),
		AccessToken:    stringValue(row.AccessToken),
		PrivateKey:     stringValue(row.PrivateKey),
		ConnectionType: stringValue(row.ConnectionType),
		AllowLocal:     allowLocal,
	}
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
