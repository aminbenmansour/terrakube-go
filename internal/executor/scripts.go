package executor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// runCustomScripts executes a customScripts step, or the commands of an
// approval step whose run was approved: each command runs in priority order in
// the workspace, with the run's environment, and the step fails when a script
// exits non-zero. Upstream's ScriptEngineService/BashEngine and GroovyEngine are
// the reference.
func (e *Executor) runCustomScripts(ctx context.Context, job store.Job, ws store.Workspace, step store.Step, flow jobflow.Step) error {
	jobCtx, stopWatching := e.watchJob(ctx, job.ID)
	defer stopWatching()
	jobCtx, stopTimeout := e.jobContext(jobCtx)
	defer stopTimeout()

	prepared, err := e.prepareWorkspace(jobCtx, job, ws, step, flow)
	if err != nil {
		if e.timedOut(jobCtx) {
			return e.timeoutError(err)
		}
		if jobCtx.Err() != nil && ctx.Err() == nil {
			return errJobCancelled
		}
		return err
	}
	defer func() { _ = os.RemoveAll(prepared.workDir) }()

	sink := newLogSink(ctx, e.deps.Queue, e.deps.Logger, job.ID, step.ID, newRedactor(prepared.secrets))
	if !e.startStep(ctx, job, step) {
		return errJobCancelled
	}

	if err := e.runScriptList(ctx, jobCtx, job, ws, step, prepared, sink, flow.Commands); err != nil {
		return e.handleCommandError(ctx, jobCtx, job, step, sink, "custom script", err)
	}
	return e.completeStep(ctx, job, step, sink, "completed")
}

// runScriptList runs a flow's scripts in priority order in the prepared
// workspace and returns the first failure. Upstream keeps them in a TreeMap
// keyed by priority, so a later command with the same priority replaces the
// earlier one and the order is by that number.
func (e *Executor) runScriptList(ctx, jobCtx context.Context, job store.Job, ws store.Workspace, step store.Step, prepared *preparedWorkspace, sink *logSink, commands []jobflow.Command) error {
	byPriority := make(map[int]jobflow.Command, len(commands))
	for _, command := range commands {
		byPriority[command.Priority] = command
	}
	priorities := make([]int, 0, len(byPriority))
	for priority := range byPriority {
		priorities = append(priorities, priority)
	}
	sort.Ints(priorities)

	for _, priority := range priorities {
		// Reload the temp env file for each script, so a script can hand
		// variables to the next one through terrakubeEnv, as upstream does.
		scriptEnv, scriptSecrets := e.scriptEnvironment(ctx, prepared, job, ws, step)
		if len(scriptSecrets) > 0 {
			secrets := append(append([]string{}, prepared.secrets...), scriptSecrets...)
			sink.redactor = newRedactor(secrets)
		}
		command := byPriority[priority]
		if command.Verbose {
			sink.WriteString(fmt.Sprintf("***************************************\nCommand Priority %d\nRunning %s\nScript Information:\n%s\n***************************************\nBegin Execution:\n",
				command.Priority, command.Runtime, command.Script))
		}
		switch command.Runtime {
		case "BASH":
			script := filepath.Join(prepared.workDir, fmt.Sprintf("custom-script-%d.sh", priority))
			if err := os.WriteFile(script, []byte(command.Script), 0o700); err != nil {
				return err
			}
			if err := e.runCommand(jobCtx, prepared.runDir, scriptEnv, sink, "bash", script); err != nil {
				sink.WriteString(fmt.Sprintf("Script exit code != 0: %v\n", err))
				return err
			}
		case "GROOVY":
			script := filepath.Join(prepared.workDir, fmt.Sprintf("custom-script-%d.groovy", priority))
			if err := os.WriteFile(script, []byte(groovyPrelude+command.Script), 0o700); err != nil {
				return err
			}
			groovyEnv := append([]string{}, scriptEnv...)
			groovyEnv = setEnvironment(groovyEnv, "terraformOutputJson", prepared.terraformOutput)
			args := []string{script}
			if prepared.tools.classpath != "" {
				args = []string{"-cp", prepared.tools.classpath, script}
			}
			if err := e.runCommand(jobCtx, prepared.runDir, groovyEnv, sink, e.groovyBinary(), args...); err != nil {
				sink.WriteString(fmt.Sprintf("Script exit code != 0: %v\n", err))
				return err
			}
		case "":
			// Upstream's switch has no default: a command without a runtime
			// does nothing.
			e.deps.Logger.Warn("ignoring a custom script without a runtime",
				"job_id", job.ID, "step_id", step.ID, "priority", priority)
		default:
			e.deps.Logger.Warn("ignoring a custom script with an unknown runtime",
				"job_id", job.ID, "step_id", step.ID, "runtime", command.Runtime)
		}
		if command.Verbose {
			sink.WriteString("End Execution...\n")
		}
	}
	return nil
}

// groovyPrelude exposes the run's environment as script variables and
// terrakubeOutput as stdout, the binding upstream's GroovyProcessRunner
// installs before it runs the user script.
const groovyPrelude = "System.getenv().each { key, value -> getBinding().setVariable(key, value) }\n" +
	"getBinding().setVariable(\"terrakubeOutput\", System.out)\n"

// groovyBinary is the configured Groovy launcher, or the one the executor image
// installs on PATH.
func (e *Executor) groovyBinary() string {
	if e.deps.Groovy != "" {
		return e.deps.Groovy
	}
	return "groovy"
}

// runRejectedApproval runs the onReject scripts of a rejected run's pending
// approval step. The run stays rejected: upstream dispatches the scripts and
// the executor skips its status callbacks, then the scheduler fails the steps
// that will not run.
func (e *Executor) runRejectedApproval(ctx context.Context, job store.Job, ws store.Workspace) error {
	step, flow, found, err := e.rejectedApprovalStep(ctx, job)
	if err != nil {
		return err
	}
	if found {
		if err := e.runRejectedScripts(ctx, job, ws, step, flow); err != nil {
			// The run is already rejected, so a failure here is logged rather
			// than retried: upstream's dispatch is fire and forget.
			e.deps.Logger.Warn("could not run the approval step's onReject scripts",
				"job_id", job.ID, "step_id", step.ID, "error", err)
		}
	}

	steps, err := e.deps.Store.ListStepsByJob(ctx, job.ID)
	if err != nil {
		return transient(err)
	}
	for _, step := range steps {
		if step.Status == nil || (*step.Status != "pending" && *step.Status != "running") {
			continue
		}
		if err := e.markStep(ctx, step, "failed", ""); err != nil {
			e.deps.Logger.Warn("could not fail a step of a rejected run",
				"job_id", job.ID, "step_id", step.ID, "error", err)
		}
	}
	return nil
}

// rejectedApprovalStep is the pending step waiting for an approval that carries
// onReject scripts, if the run stopped at one.
func (e *Executor) rejectedApprovalStep(ctx context.Context, job store.Job) (store.Step, jobflow.Step, bool, error) {
	step, err := e.deps.Store.GetPendingStepByJob(ctx, job.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Step{}, jobflow.Step{}, false, nil
	}
	if err != nil {
		return store.Step{}, jobflow.Step{}, false, transient(err)
	}
	flow, found, err := jobflow.TypeForStep(job.Tcl, step.StepNumber)
	if err != nil {
		return store.Step{}, jobflow.Step{}, false, nil
	}
	if !found || flow.Type != jobflow.TypeApproval || len(flow.OnReject) == 0 {
		return store.Step{}, jobflow.Step{}, false, nil
	}
	return step, flow, true, nil
}

// runRejectedScripts runs the onReject list like a customScripts step and
// records the output on the approval step, which stays failed.
func (e *Executor) runRejectedScripts(ctx context.Context, job store.Job, ws store.Workspace, step store.Step, flow jobflow.Step) error {
	jobCtx, stopWatching := e.watchJob(ctx, job.ID)
	defer stopWatching()
	jobCtx, stopTimeout := e.jobContext(jobCtx)
	defer stopTimeout()

	prepared, err := e.prepareWorkspace(jobCtx, job, ws, step, flow)
	if err != nil {
		if e.timedOut(jobCtx) {
			return e.timeoutError(err)
		}
		if jobCtx.Err() != nil && ctx.Err() == nil {
			return errJobCancelled
		}
		return err
	}
	defer func() { _ = os.RemoveAll(prepared.workDir) }()

	sink := newLogSink(ctx, e.deps.Queue, e.deps.Logger, job.ID, step.ID, newRedactor(prepared.secrets))
	_ = e.runScriptList(ctx, jobCtx, job, ws, step, prepared, sink, flow.OnReject)
	return e.completeStep(ctx, job, step, sink, "failed")
}

// scriptEnvironment is the run's environment plus the variables upstream's
// ScriptEngineService installs for a custom script: the workspace and run ids,
// the API URL, the run's token, its source, branch, resolved Terraform version,
// VCS type and access token, the temp env file path and the apply/destroy
// terraform output. The VCS token is returned separately so it can be redacted
// from the logs.
func (e *Executor) scriptEnvironment(ctx context.Context, prepared *preparedWorkspace, job store.Job, ws store.Workspace, step store.Step) ([]string, []string) {
	env := append([]string{}, prepared.env...)
	tempEnv := filepath.Join(prepared.runDir, ".terrakube_temp_env")
	env = append(env,
		"workingDirectory="+prepared.runDir,
		"organizationId="+job.OrganizationID,
		"workspaceId="+ws.ID,
		"jobId="+strconv.FormatInt(job.ID, 10),
		"stepId="+step.ID,
		"terrakubeApi="+strings.TrimRight(e.deps.PublicURL, "/"),
		"terrakubeEnv="+tempEnv,
		"terraformOutput="+prepared.terraformOutput,
		"source="+scriptSource(job, ws),
		"branch="+scriptBranch(job, ws),
	)
	if token := environmentValue(prepared.env, "TF_HTTP_PASSWORD"); token != "" {
		env = append(env, "terrakubeToken="+token)
	}
	if job.ResolvedTerraformVersion != nil && *job.ResolvedTerraformVersion != "" {
		env = append(env, "terraformVersion="+*job.ResolvedTerraformVersion)
	} else if ws.TerraformVersion != nil && *ws.TerraformVersion != "" {
		env = append(env, "terraformVersion="+*ws.TerraformVersion)
	}
	var secrets []string
	if ws.VcsID != nil {
		vcs, err := e.deps.Store.GetVCS(ctx, *ws.VcsID)
		if err != nil {
			e.deps.Logger.Warn("could not load the workspace VCS connection for the script environment",
				"workspace_id", ws.ID, "error", err)
		} else {
			env = append(env, "vcsType="+strings.ToUpper(vcs.VcsType))
			if vcs.AccessToken != nil && *vcs.AccessToken != "" {
				env = append(env, "accessToken="+*vcs.AccessToken)
				secrets = append(secrets, *vcs.AccessToken)
			}
		}
	}
	tools := e.scriptTools(ctx, prepared)
	env = setEnvironment(env, "terrakubeToolsRepository", tools.repository)
	env = setEnvironment(env, "bashToolsDirectory", filepath.Join(prepared.runDir, toolsDirectory))
	if tools.bashPath != "" {
		path := tools.bashPath
		if host := os.Getenv("PATH"); host != "" {
			path += string(os.PathListSeparator) + host
		}
		env = setEnvironment(env, "PATH", path)
	}
	// The temp env file lets one script pass variables to the next. Its
	// entries sit beneath the run's variables and script variables, as
	// upstream's engines load them before setting those.
	if data, err := os.ReadFile(tempEnv); err == nil {
		var fileEnv []string
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSuffix(line, "\r")
			if key, value, ok := strings.Cut(line, "="); ok && key != "" {
				fileEnv = append(fileEnv, key+"="+value)
			}
		}
		env = mergeEnvironment(fileEnv, env)
	}
	return env, secrets
}

// scriptSource is the repository a script sees, without embedded credentials.
func scriptSource(job store.Job, ws store.Workspace) string {
	if job.OverrideSource != nil && strings.TrimSpace(*job.OverrideSource) != "" {
		return sanitizeGitURL(strings.TrimSpace(*job.OverrideSource))
	}
	if ws.Source != nil {
		return sanitizeGitURL(strings.TrimSpace(*ws.Source))
	}
	return ""
}

// scriptBranch is the branch a script sees: the run's override, else the
// workspace's configured branch.
func scriptBranch(job store.Job, ws store.Workspace) string {
	if job.OverrideBranch != nil && strings.TrimSpace(*job.OverrideBranch) != "" {
		return strings.TrimSpace(*job.OverrideBranch)
	}
	if ws.Branch != nil {
		return strings.TrimSpace(*ws.Branch)
	}
	return ""
}

// environmentValue reads one variable from a KEY=value list.
func environmentValue(env []string, key string) string {
	prefix := key + "="
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			return strings.TrimPrefix(entry, prefix)
		}
	}
	return ""
}

// runStepScripts runs the scripts a terraform step attaches to one phase
// (beforeInit, before or after). The first failure fails the step, as upstream
// skips the terraform command when a before script fails.
func (e *Executor) runStepScripts(ctx, jobCtx context.Context, job store.Job, ws store.Workspace, step store.Step, prepared *preparedWorkspace, sink *logSink, phase string, commands []jobflow.Command) error {
	var selected []jobflow.Command
	for _, command := range commands {
		if (phase == "beforeInit" && command.BeforeInit) ||
			(phase == "before" && command.Before && !command.BeforeInit) ||
			(phase == "after" && command.After) {
			selected = append(selected, command)
		}
	}
	if len(selected) == 0 {
		return nil
	}
	if err := e.runScriptList(ctx, jobCtx, job, ws, step, prepared, sink, selected); err != nil {
		return e.handleCommandError(ctx, jobCtx, job, step, sink, phase+" script", err)
	}
	return nil
}

// runOnFailureScripts runs a step's onFailure scripts after a terraform command
// failed. Their own failures are logged: the terraform failure is the cause the
// run reports.
func (e *Executor) runOnFailureScripts(ctx, jobCtx context.Context, job store.Job, ws store.Workspace, step store.Step, prepared *preparedWorkspace, sink *logSink, commands []jobflow.Command) {
	if len(commands) == 0 {
		return
	}
	sink.WriteString("Terraform operation failed, running onFailure scripts\n")
	if err := e.runScriptList(ctx, jobCtx, job, ws, step, prepared, sink, commands); err != nil {
		e.deps.Logger.Warn("onFailure script failed", "job_id", job.ID, "step_id", step.ID, "error", err)
	}
}
