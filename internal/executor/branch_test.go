package executor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// TestRequireCommitOnBranch mirrors a release: the run checks out a tagged
// commit that a fork or another branch could have produced, and only a commit
// on the workspace's branch may be applied.
func TestRequireCommitOnBranch(t *testing.T) {
	requireGit(t)
	ctx := context.Background()

	origin := initGitRepo(t, "main.tf", "one")
	initial := gitOutput(t, origin, "rev-parse", "HEAD")
	gitOutput(t, origin, "checkout", "-b", "other")
	if err := os.WriteFile(filepath.Join(origin, "main.tf"), []byte("two"), 0o640); err != nil {
		t.Fatalf("write: %v", err)
	}
	gitOutput(t, origin, "add", "main.tf")
	gitOutput(t, origin, "commit", "-m", "on other")
	gitOutput(t, origin, "tag", "v1")
	gitOutput(t, origin, "checkout", "main")
	if err := os.WriteFile(filepath.Join(origin, "main.tf"), []byte("three"), 0o640); err != nil {
		t.Fatalf("write: %v", err)
	}
	gitOutput(t, origin, "add", "main.tf")
	gitOutput(t, origin, "commit", "-m", "on main")

	parent := t.TempDir()
	clone := filepath.Join(parent, "clone")
	gitOutput(t, parent, "clone", "--quiet", "--no-checkout", origin, clone)
	restricted := store.Workspace{Name: "infra", Branch: ptr("main"), RestrictApplyToConfiguredBranch: true}
	job := store.Job{Via: "Github"}

	// A tag on another branch is refused when it would apply or destroy.
	gitOutput(t, clone, "fetch", "--quiet", "--depth", "1", "origin", "v1")
	gitOutput(t, clone, "checkout", "--quiet", "--detach", "FETCH_HEAD")
	if err := requireCommitOnBranch(ctx, job, restricted, clone, nil); err == nil ||
		!strings.Contains(err.Error(), "not on branch main") {
		t.Errorf("tagged commit on another branch: error = %v, want a refusal", err)
	}

	// The tip of the branch is allowed.
	gitOutput(t, clone, "checkout", "--quiet", "main")
	if err := requireCommitOnBranch(ctx, job, restricted, clone, nil); err != nil {
		t.Errorf("branch tip: error = %v, want allowed", err)
	}

	// An earlier commit of the branch is allowed too, which needs the history
	// a shallow fetch does not carry.
	gitOutput(t, clone, "fetch", "--quiet", "--depth", "1", "origin", initial)
	gitOutput(t, clone, "checkout", "--quiet", "--detach", "FETCH_HEAD")
	if err := requireCommitOnBranch(ctx, job, restricted, clone, nil); err != nil {
		t.Errorf("earlier commit on the branch: error = %v, want allowed", err)
	}

	// Only webhook runs and restricted workspaces are checked.
	gitOutput(t, clone, "fetch", "--quiet", "--depth", "1", "origin", "v1")
	gitOutput(t, clone, "checkout", "--quiet", "--detach", "FETCH_HEAD")
	if err := requireCommitOnBranch(ctx, store.Job{Via: "CLI"}, restricted, clone, nil); err != nil {
		t.Errorf("CLI run: error = %v, want skipped", err)
	}
	if err := requireCommitOnBranch(ctx, job, store.Workspace{Branch: ptr("main")}, clone, nil); err != nil {
		t.Errorf("unrestricted workspace: error = %v, want skipped", err)
	}

	// A branch that cannot be fetched is a refusal, not a pass.
	missing := store.Workspace{Name: "infra", Branch: ptr("release"), RestrictApplyToConfiguredBranch: true}
	if err := requireCommitOnBranch(ctx, job, missing, clone, nil); err == nil ||
		!strings.Contains(err.Error(), "was not fetched") {
		t.Errorf("missing branch: error = %v, want a refusal", err)
	}
}
