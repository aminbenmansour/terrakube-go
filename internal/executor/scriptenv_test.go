package executor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func TestScriptEnvironmentLoadsTempEnvAndTerraformOutput(t *testing.T) {
	workDir := t.TempDir()
	runDir := filepath.Join(workDir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	tempEnv := filepath.Join(runDir, ".terrakube_temp_env")
	if err := os.WriteFile(tempEnv, []byte("FROM_FILE=one\nOVERRIDE=file\nworkingDirectory=/wrong\n"), 0o644); err != nil {
		t.Fatalf("write temp env: %v", err)
	}
	prepared := &preparedWorkspace{
		workDir:         workDir,
		runDir:          runDir,
		env:             []string{"OVERRIDE=run"},
		terraformOutput: `{"endpoint":{"value":"https://example.test"}}`,
	}
	e := New(Deps{Logger: testLogger()})
	env, _ := e.scriptEnvironment(context.Background(), prepared,
		store.Job{OrganizationID: "org-1"}, store.Workspace{ID: "ws-1"}, store.Step{ID: "step-1"})

	if got := environmentValue(env, "terrakubeEnv"); got != tempEnv {
		t.Errorf("terrakubeEnv = %q, want %q", got, tempEnv)
	}
	if got := environmentValue(env, "FROM_FILE"); got != "one" {
		t.Errorf("FROM_FILE = %q, want one", got)
	}
	if got := environmentValue(env, "OVERRIDE"); got != "run" {
		t.Errorf("OVERRIDE = %q, want the run variable to win over the file", got)
	}
	if got := environmentValue(env, "workingDirectory"); got != runDir {
		t.Errorf("workingDirectory = %q, want the script variable to win over the file", got)
	}
	if got := environmentValue(env, "terraformOutput"); got != prepared.terraformOutput {
		t.Errorf("terraformOutput = %q, want %q", got, prepared.terraformOutput)
	}
}

func TestCaptureTerraformOutput(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "terraform")
	script := "#!/bin/sh\nif [ \"$1\" != output ] || [ \"$2\" != -json ]; then exit 2; fi\nprintf '{\"endpoint\":{\"value\":\"https://example.test\"}}'\n"
	if err := os.WriteFile(binary, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake terraform: %v", err)
	}
	e := New(Deps{Logger: testLogger()})
	prepared := &preparedWorkspace{runDir: t.TempDir(), env: []string{"PATH=" + os.Getenv("PATH")}}
	if got := e.captureTerraformOutput(context.Background(), binary, prepared); got != `{"endpoint":{"value":"https://example.test"}}` {
		t.Errorf("captureTerraformOutput() = %q", got)
	}

	failing := filepath.Join(t.TempDir(), "terraform-fail")
	if err := os.WriteFile(failing, []byte("#!/bin/sh\necho broken >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatalf("write failing terraform: %v", err)
	}
	if got := e.captureTerraformOutput(context.Background(), failing, prepared); got != "" {
		t.Errorf("failed capture = %q, want empty", got)
	}
}

func TestScriptListReloadsTempEnvBetweenScripts(t *testing.T) {
	workDir := t.TempDir()
	runDir := filepath.Join(workDir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	prepared := &preparedWorkspace{
		workDir:         workDir,
		runDir:          runDir,
		env:             []string{"PATH=" + os.Getenv("PATH")},
		terraformOutput: `{"endpoint":{"value":"https://example.test"}}`,
	}
	e := New(Deps{Logger: testLogger()})
	sink := newLogSink(context.Background(), nil, testLogger(), 1, "step-1", newRedactor(nil))
	commands := []jobflow.Command{
		{Runtime: "BASH", Priority: 1, Script: "printf 'PASSED=yes\\n' >> \"$terrakubeEnv\"\n"},
		{Runtime: "BASH", Priority: 2, Script: "printf 'out=%s passed=%s\\n' \"$terraformOutput\" \"$PASSED\"\n"},
	}
	if err := e.runScriptList(context.Background(), context.Background(),
		store.Job{OrganizationID: "org-1"}, store.Workspace{ID: "ws-1"}, store.Step{ID: "step-1"},
		prepared, sink, commands); err != nil {
		t.Fatalf("runScriptList() = %v", err)
	}
	output := sink.String()
	if !strings.Contains(output, `out={"endpoint":{"value":"https://example.test"}} passed=yes`) {
		t.Errorf("output = %q, want the captured output and the temp env variable", output)
	}

	launcher := filepath.Join(t.TempDir(), "groovy")
	if err := os.WriteFile(launcher, []byte("#!/bin/sh\nprintf 'json=%s\\n' \"$terraformOutputJson\"\n"), 0o755); err != nil {
		t.Fatalf("write fake groovy: %v", err)
	}
	e.deps.Groovy = launcher
	groovySink := newLogSink(context.Background(), nil, testLogger(), 1, "step-2", newRedactor(nil))
	if err := e.runScriptList(context.Background(), context.Background(),
		store.Job{OrganizationID: "org-1"}, store.Workspace{ID: "ws-1"}, store.Step{ID: "step-2"},
		prepared, groovySink, []jobflow.Command{{Runtime: "GROOVY", Priority: 1, Script: "println 'hi'"}}); err != nil {
		t.Fatalf("run groovy script: %v", err)
	}
	if !strings.Contains(groovySink.String(), `json={"endpoint":{"value":"https://example.test"}}`) {
		t.Errorf("groovy output = %q, want terraformOutputJson", groovySink.String())
	}
}
