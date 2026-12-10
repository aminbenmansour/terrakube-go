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

	prepared, err := e.prepareWorkspace(jobCtx, job, ws, step)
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

	// Upstream keeps the commands in a TreeMap keyed by priority, so a later
	// command with the same priority replaces the earlier one and the order is
	// by that number.
	byPriority := make(map[int]jobflow.Command, len(flow.Commands))
	for _, command := range flow.Commands {
		byPriority[command.Priority] = command
	}
	priorities := make([]int, 0, len(byPriority))
	for priority := range byPriority {
		priorities = append(priorities, priority)
	}
	sort.Ints(priorities)

	scriptEnv := append([]string{}, prepared.env...)
	scriptEnv = append(scriptEnv,
		"workingDirectory="+prepared.runDir,
		"organizationId="+job.OrganizationID,
		"workspaceId="+ws.ID,
		"jobId="+strconv.FormatInt(job.ID, 10),
		"stepId="+step.ID,
	)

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
				return e.handleCommandError(ctx, jobCtx, job, step, sink, "write custom script", err)
			}
			if err := e.runCommand(jobCtx, prepared.runDir, scriptEnv, sink, "bash", script); err != nil {
				sink.WriteString(fmt.Sprintf("Script exit code != 0: %v\n", err))
				return e.handleCommandError(ctx, jobCtx, job, step, sink, "custom script", err)
			}
		case "GROOVY":
			reason := errors.New("the template's customScripts step uses the GROOVY runtime, which the executor does not support")
			sink.WriteString(reason.Error() + "\n")
			_ = e.completeStep(ctx, job, step, sink, "failed")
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
	return e.completeStep(ctx, job, step, sink, "completed")
}
