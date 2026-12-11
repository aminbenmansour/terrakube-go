package executor

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// newCommandsRepository creates a local git repository holding folder/commands.yaml
// and returns its path and current branch, so the clone needs no network.
func newCommandsRepository(t *testing.T, folder, contents string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, folder), 0o755); err != nil {
		t.Fatalf("create commands folder: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, folder, "commands.yaml"), []byte(contents), 0o644); err != nil {
		t.Fatalf("write commands.yaml: %v", err)
	}
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"add", "."},
		{"-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "--quiet", "-m", "commands"},
	} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		t.Fatalf("read branch: %v", err)
	}
	return dir, strings.TrimSpace(string(out))
}

func TestResolveImportCommands(t *testing.T) {
	repository, branch := newCommandsRepository(t, "shared", "commands:\n"+
		"  - runtime: bash\n"+
		"    script: echo imported\n"+
		"    after: true\n")
	flow := jobflow.Step{
		Number: 100,
		Type:   jobflow.TypeTerraformPlan,
		ImportCommands: &jobflow.ImportCommands{
			Repository: repository,
			// Upstream takes the first of a comma-separated folder list.
			Folder:          "shared,ignored",
			Branch:          branch,
			InputsEnv:       map[string]string{"TOKEN": "imported-token"},
			InputsTerraform: map[string]string{"REGION": "region"},
		},
		InputsEnv: map[string]string{"TOKEN": "inline-token", "OWN": "own"},
	}
	resolved, err := New(Deps{WorkDir: t.TempDir()}).resolveImportCommands(context.Background(), store.Job{ID: 5}, flow)
	if err != nil {
		t.Fatalf("resolveImportCommands() = %v", err)
	}
	want := []jobflow.Command{{Runtime: "BASH", Script: "echo imported", After: true}}
	if !reflect.DeepEqual(resolved.Commands, want) {
		t.Errorf("commands = %+v, want %+v", resolved.Commands, want)
	}
	// Upstream loads the imported inputs first with putIfAbsent, so an imported
	// key wins over the step's own and the step keeps its other keys.
	if got := resolved.InputsEnv; !reflect.DeepEqual(got, map[string]string{"TOKEN": "imported-token", "OWN": "own"}) {
		t.Errorf("inputsEnv = %v, want the imported TOKEN and the step's OWN", got)
	}
	if got := resolved.InputsTerraform; !reflect.DeepEqual(got, map[string]string{"REGION": "region"}) {
		t.Errorf("inputsTerraform = %v, want the imported REGION", got)
	}
}

func TestResolveImportCommandsFailsWhenTheFileIsMissing(t *testing.T) {
	repository, branch := newCommandsRepository(t, "shared", "commands: []\n")
	flow := jobflow.Step{
		Number:         100,
		ImportCommands: &jobflow.ImportCommands{Repository: repository, Folder: "missing", Branch: branch},
	}
	_, err := New(Deps{WorkDir: t.TempDir()}).resolveImportCommands(context.Background(), store.Job{ID: 5}, flow)
	if err == nil || !strings.Contains(err.Error(), "commands.yaml is missing") {
		t.Fatalf("error = %v, want the missing commands file", err)
	}
}

func TestMergeStepInputsKeepsTheImportedKey(t *testing.T) {
	own := map[string]string{"A": "own", "B": "own"}
	imported := map[string]string{"A": "imported"}
	got := mergeStepInputs(own, imported)
	if !reflect.DeepEqual(got, map[string]string{"A": "imported", "B": "own"}) {
		t.Errorf("merged = %v, want the imported A and the own B", got)
	}
	if own["A"] != "own" {
		t.Errorf("mergeStepInputs mutated its argument: %v", own)
	}
}
