package executor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// runCustomScripts executes a customScripts step: each command runs in
// priority order in the workspace, with the run's environment, and the step
// fails when a script exits non-zero. Upstream's ScriptEngineService/BashEngine
// is the reference; Groovy needs a JVM and is reported as unsupported.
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

	scriptEnv := scriptEnvironment(prepared, job, ws, step)
	for _, priority := range priorities {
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
			reason := errors.New("the template's customScripts step uses the GROOVY runtime, which the executor does not support")
			sink.WriteString(reason.Error() + "\n")
			return reason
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

// scriptEnvironment is the run's environment plus the variables upstream's
// script engine exposes to every script.
func scriptEnvironment(prepared *preparedWorkspace, job store.Job, ws store.Workspace, step store.Step) []string {
	env := append([]string{}, prepared.env...)
	return append(env,
		"workingDirectory="+prepared.runDir,
		"organizationId="+job.OrganizationID,
		"workspaceId="+ws.ID,
		"jobId="+strconv.FormatInt(job.ID, 10),
		"stepId="+step.ID,
	)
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
