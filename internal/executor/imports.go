package executor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const (
	importedCommandsFile     = "commands.yaml"
	importedCommandsMaxBytes = 1 << 20
)

// resolveImportCommands replaces a step's inline commands with the ones its
// importCommands repository holds, and folds the imported inputs into the
// step's so its environment resolves the named globals. Upstream's
// TclService.getNextFlow does the same before dispatching a step. A clone or
// read failure fails the step: running it without the scripts it was built on
// would be worse than stopping.
func (e *Executor) resolveImportCommands(ctx context.Context, job store.Job, flow jobflow.Step) (jobflow.Step, error) {
	imports := flow.ImportCommands
	if imports == nil {
		return flow, nil
	}
	if imports.Repository == "" {
		return flow, errors.New("the step's importCommands has no repository")
	}
	// Upstream takes the first entry of a comma-separated folder list.
	folder := strings.TrimSpace(strings.Split(imports.Folder, ",")[0])
	if folder == "" || folder == "/" {
		folder = "."
	}
	cloneDir, err := os.MkdirTemp(e.deps.WorkDir, fmt.Sprintf("terrakube-commands-%d-", job.ID))
	if err != nil {
		return flow, err
	}
	defer func() { _ = os.RemoveAll(cloneDir) }()

	repository := imports.Repository
	if imports.VcsID != "" {
		repository = e.authenticatedRepository(ctx, &imports.VcsID, repository)
	}
	args := []string{"clone", "--quiet", "--depth", "1"}
	if imports.Branch != "" {
		args = append(args, "--branch", imports.Branch, "--single-branch")
	}
	args = append(args, "--", repository, cloneDir)
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Env = gitEnv()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return flow, fmt.Errorf("clone the imported commands repository %s: %w: %s",
			sanitizeGitURL(imports.Repository), err, strings.TrimSpace(stderr.String()))
	}

	commandsPath, err := confinedDir(cloneDir, filepath.Join(folder, importedCommandsFile))
	if err != nil {
		return flow, fmt.Errorf("the imported commands folder %q is not usable: %w", folder, err)
	}
	info, err := os.Stat(commandsPath)
	if err != nil {
		return flow, fmt.Errorf("the imported commands file %s/%s is missing: %w", folder, importedCommandsFile, err)
	}
	if info.Size() > importedCommandsMaxBytes {
		return flow, fmt.Errorf("the imported commands file is %d bytes, more than the limit of %d", info.Size(), importedCommandsMaxBytes)
	}
	document, err := os.ReadFile(commandsPath)
	if err != nil {
		return flow, err
	}
	commands, err := jobflow.ParseCommands(document)
	if err != nil {
		return flow, fmt.Errorf("read the imported commands: %w", err)
	}
	flow.Commands = commands
	flow.InputsEnv = mergeStepInputs(flow.InputsEnv, imports.InputsEnv)
	flow.InputsTerraform = mergeStepInputs(flow.InputsTerraform, imports.InputsTerraform)
	return flow, nil
}

// mergeStepInputs combines a step's own inputs with its imported ones. Upstream
// loads the imported inputs first and the step's second with putIfAbsent, so an
// imported key wins.
func mergeStepInputs(own, imported map[string]string) map[string]string {
	if len(imported) == 0 {
		return own
	}
	merged := make(map[string]string, len(own)+len(imported))
	for key, value := range own {
		merged[key] = value
	}
	for key, value := range imported {
		merged[key] = value
	}
	return merged
}
