package executor

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

func jobWithVariables(value string, asArguments bool) store.Job {
	return store.Job{EncryptedVariables: &value, VariablesAsArguments: asArguments}
}

func TestApplyJobVariablesReplacesTheWorkspaceValue(t *testing.T) {
	job := jobWithVariables(`{"region":"eu"}`, false)
	env, err := applyJobVariables(job, []string{"TF_VAR_region=workspace", "TF_VAR_keep=1"})
	if err != nil {
		t.Fatalf("applyJobVariables() = %v", err)
	}
	want := []string{"TF_VAR_keep=1", "TF_VAR_region=eu"}
	if !reflect.DeepEqual(env, want) {
		t.Errorf("env = %v, want %v", env, want)
	}
}

func TestApplyJobVariablesAsArgumentsLeavesTheEnvAlone(t *testing.T) {
	job := jobWithVariables(`{"region":"\"eu\""}`, true)
	env, err := applyJobVariables(job, []string{"TF_VAR_region=workspace", "TF_VAR_keep=1"})
	if err != nil {
		t.Fatalf("applyJobVariables() = %v", err)
	}
	want := []string{"TF_VAR_keep=1"}
	if !reflect.DeepEqual(env, want) {
		t.Errorf("env = %v, want %v", env, want)
	}
	args, err := jobVariableArguments(job)
	if err != nil {
		t.Fatalf("jobVariableArguments() = %v", err)
	}
	if want := []string{"-var", "region=eu"}; !reflect.DeepEqual(args, want) {
		t.Errorf("args = %v, want %v", args, want)
	}
}

func TestJobVariableArgumentsKeepStructuredValuesOutOfVar(t *testing.T) {
	job := jobWithVariables(`{"names":"[\"a\", \"b\"]","count":"5","enabled":"true","region":"\"eu\""}`, true)
	args, err := jobVariableArguments(job)
	if err != nil {
		t.Fatalf("jobVariableArguments() = %v", err)
	}
	if want := []string{"-var", "region=eu"}; !reflect.DeepEqual(args, want) {
		t.Errorf("args = %v, want %v", args, want)
	}
	_, structured, err := jobRunVariables(job)
	if err != nil {
		t.Fatalf("jobRunVariables() = %v", err)
	}
	want := map[string]string{
		"names":   `["a", "b"]`,
		"count":   "5",
		"enabled": "true",
	}
	if !reflect.DeepEqual(structured, want) {
		t.Errorf("structured = %v, want %v", structured, want)
	}
}

func TestWriteRunVariablesFileIsSortedPrivateAndReplaced(t *testing.T) {
	dir := t.TempDir()
	path, err := writeRunVariablesFile(dir, map[string]string{
		"names": `["a", "b"]`,
		"count": "5",
		"tags":  "{\n  env = \"prod\"\n}",
	})
	if err != nil {
		t.Fatalf("writeRunVariablesFile() = %v", err)
	}
	if path != filepath.Join(dir, runVariablesFileName) {
		t.Fatalf("path = %q, want file in %q", path, dir)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read variable file: %v", err)
	}
	want := "count = 5\nnames = [\"a\", \"b\"]\ntags = {\n  env = \"prod\"\n}\n"
	if string(data) != want {
		t.Errorf("variable file = %q, want %q", data, want)
	}
	if info, err := os.Stat(path); err != nil {
		t.Fatalf("stat variable file: %v", err)
	} else if info.Mode().Perm() != 0o600 {
		t.Errorf("variable file mode = %o, want 600", info.Mode().Perm())
	}

	if _, err := writeRunVariablesFile(dir, map[string]string{"other": "1"}); err != nil {
		t.Fatalf("rewrite variable file: %v", err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "other = 1\n" {
		t.Errorf("rewritten variable file = %q", data)
	}

	for _, bad := range []map[string]string{
		{"bad name": "1"}, {"a=b": "1"}, {"a": ""}, {"1a": "1"}, {"": "1"},
	} {
		if _, err := writeRunVariablesFile(dir, bad); err == nil {
			t.Errorf("writeRunVariablesFile(%v) succeeded, want error", bad)
		}
	}
}

func TestRunVariablesFileArgumentQuotesThePath(t *testing.T) {
	if got, want := addRunVariablesArgument("", "/tmp/exec dir/terrakube-run-variables.tfvars"),
		"'-var-file=/tmp/exec dir/terrakube-run-variables.tfvars'"; got != want {
		t.Errorf("addRunVariablesArgument(blank) = %q, want %q", got, want)
	}
	if got, want := addRunVariablesArgument("  ", "/tmp/x.tfvars"),
		"'-var-file=/tmp/x.tfvars'"; got != want {
		t.Errorf("addRunVariablesArgument(spaces) = %q, want %q", got, want)
	}
	if got, want := addRunVariablesArgument("-target=a.b", "/tmp/exec dir/x.tfvars"),
		"-target=a.b '-var-file=/tmp/exec dir/x.tfvars'"; got != want {
		t.Errorf("addRunVariablesArgument(existing) = %q, want %q", got, want)
	}
	if got, want := addRunVariablesArgument("", "/tmp/it's/x.tfvars"),
		`'-var-file=/tmp/it'\''s/x.tfvars'`; got != want {
		t.Errorf("addRunVariablesArgument(quote) = %q, want %q", got, want)
	}
}

func TestWithRunVariablesFileAppendsToExistingCommandArguments(t *testing.T) {
	env := withRunVariablesFile([]string{"TF_CLI_ARGS_plan=-upgrade", "KEEP=1"}, "/tmp/run variables.tfvars", "plan", "destroy")
	if got, want := envValue(env, "TF_CLI_ARGS_plan"),
		"-upgrade '-var-file=/tmp/run variables.tfvars'"; got != want {
		t.Errorf("TF_CLI_ARGS_plan = %q, want %q", got, want)
	}
	if got, want := envValue(env, "TF_CLI_ARGS_destroy"),
		"'-var-file=/tmp/run variables.tfvars'"; got != want {
		t.Errorf("TF_CLI_ARGS_destroy = %q, want %q", got, want)
	}
	if got := envValue(env, "KEEP"); got != "1" {
		t.Errorf("KEEP = %q, want 1", got)
	}
	if got := envValue(env, "TF_CLI_ARGS_apply"); got != "" {
		t.Errorf("TF_CLI_ARGS_apply = %q, want unset", got)
	}
}

func TestPrepareWorkspaceWritesStructuredRunVariables(t *testing.T) {
	ctx := context.Background()
	backend := newMemoryBackend()
	layout := tfstate.NewLayout("local")
	archive := tarGz(t, map[string]string{"main.tf": `resource "terraform_data" "x" {}`})
	if err := backend.Put(ctx, layout.Content("cv-1"), strings.NewReader(string(archive)), int64(len(archive)), "application/gzip"); err != nil {
		t.Fatalf("seed configuration: %v", err)
	}
	value := `{"count":"5","region":"\"eu\""}`
	st := &cancelRunStore{
		job: store.Job{
			ID:                   17,
			OrganizationID:       "org-1",
			WorkspaceID:          "ws-1",
			OverrideSource:       ptr("https://host/remote/tfe/v2/configuration-versions/cv-1/terraformContent.tar.gz"),
			EncryptedVariables:   &value,
			VariablesAsArguments: true,
		},
		workspace: store.Workspace{ID: "ws-1"},
	}
	e := New(Deps{
		Store: st, Storage: backend, Layout: layout, Logger: testLogger(),
		PublicURL: "https://example.invalid", WorkDir: t.TempDir(),
	})
	prepared, err := e.prepareWorkspace(ctx, st.job, st.workspace, store.Step{ID: "step-1"}, jobflow.Step{})
	if err != nil {
		t.Fatalf("prepareWorkspace() = %v", err)
	}
	defer func() { _ = os.RemoveAll(prepared.workDir) }()

	if want := filepath.Join(prepared.workDir, runVariablesFileName); prepared.runVariablesFile != want {
		t.Fatalf("runVariablesFile = %q, want %q", prepared.runVariablesFile, want)
	}
	data, err := os.ReadFile(prepared.runVariablesFile)
	if err != nil {
		t.Fatalf("read variable file: %v", err)
	}
	if string(data) != "count = 5\n" {
		t.Errorf("variable file = %q, want only structured values", data)
	}
	if got := environmentValue(prepared.env, "TF_VAR_region"); got != "" {
		t.Errorf("TF_VAR_region = %q, want the string variable left out of the env", got)
	}
}

func TestJobVariablesIgnorePlainJobsAndBrokenValues(t *testing.T) {
	args, err := jobVariableArguments(store.Job{})
	if err != nil || args != nil {
		t.Errorf("plain job = %v, %v; want no arguments", args, err)
	}
	if _, err := applyJobVariables(jobWithVariables("not json", false), nil); err == nil {
		t.Error("broken variables were accepted")
	}
	if _, err := jobVariableArguments(jobWithVariables(`{"a":"\"bad \q escape\""}`, true)); err == nil {
		t.Error("malformed stored run variable was accepted")
	} else if strings.Contains(err.Error(), "bad") {
		t.Errorf("error echoes the value: %v", err)
	}
}
