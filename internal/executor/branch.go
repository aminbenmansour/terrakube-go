package executor

import (
	"context"
	"fmt"
	"strings"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// remoteContentBranch is the synthetic branch run creation writes for a
// CLI-uploaded configuration; a workspace never restricts it.
const remoteContentBranch = "remote-content"

// isWebhookVia reports whether a job was started by a VCS webhook, the runs the
// branch restriction covers. Schedules and run triggers always use the
// workspace's branch, and a CLI run executes its local configuration, so both
// are exempt.
func isWebhookVia(via string) bool {
	switch via {
	case "Github", "Gitlab", "Bitbucket", "AzureDevops":
		return true
	}
	return false
}

// requireCommitOnBranch refuses an apply or destroy of a webhook-started run on
// a workspace that restricts apply to its configured branch unless the checked
// out commit is on that branch (#3821). A release may point its tag at any
// commit, so the API lets it start and the executor checks the commit here.
func requireCommitOnBranch(ctx context.Context, job store.Job, ws store.Workspace, runDir string, env []string) error {
	if !ws.RestrictApplyToConfiguredBranch || !isWebhookVia(job.Via) {
		return nil
	}
	branch := configuredBranchName(derefString(ws.Branch))
	if branch == "" || branch == remoteContentBranch {
		return nil
	}
	head, err := runGit(ctx, runDir, env, "rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("resolve the checked-out commit: %w: %s", err, head)
	}
	tip, found := branchTip(ctx, runDir, branch, env)
	if !found {
		// The run is on another ref, such as a release tag, so the branch and
		// its history have to be fetched before the check can walk them.
		if _, err := runGit(ctx, runDir, env, "fetch", "--quiet", "origin",
			"+refs/heads/"+branch+":refs/remotes/origin/"+branch); err != nil {
			if _, tagErr := runGit(ctx, runDir, env, "fetch", "--quiet", "origin",
				"+refs/tags/"+branch+":refs/tags/"+branch); tagErr != nil {
				return fmt.Errorf("cannot check that commit %s is on branch %s because it was not fetched", head, branch)
			}
		}
		if tip, found = branchTip(ctx, runDir, branch, env); !found {
			return fmt.Errorf("cannot check that commit %s is on branch %s because it was not fetched", head, branch)
		}
	}
	if head == tip {
		return nil
	}
	// The configuration is fetched by ref with a depth of one, so the history
	// between the commit and the tip is not there yet.
	_, _ = runGit(ctx, runDir, env, "fetch", "--quiet", "--unshallow", "origin")
	if _, err := runGit(ctx, runDir, env, "merge-base", "--is-ancestor", head, tip); err != nil {
		return fmt.Errorf("commit %s is not on branch %s; this workspace only runs apply and destroy from commits on that branch", head, branch)
	}
	return nil
}

// branchTip resolves a branch or tag to its commit.
func branchTip(ctx context.Context, runDir, branch string, env []string) (string, bool) {
	for _, ref := range []string{"refs/remotes/origin/" + branch, "refs/tags/" + branch} {
		if tip, err := runGit(ctx, runDir, env, "rev-parse", "--verify", ref+"^{commit}"); err == nil && tip != "" {
			return tip, true
		}
	}
	return "", false
}

// configuredBranchName is the first branch of a workspace's comma-separated
// list, without a refs/ prefix.
func configuredBranchName(workspaceBranch string) string {
	for _, entry := range strings.Split(workspaceBranch, ",") {
		entry = strings.TrimSpace(entry)
		entry = strings.TrimPrefix(entry, "refs/heads/")
		entry = strings.TrimPrefix(entry, "refs/tags/")
		if entry != "" {
			return entry
		}
	}
	return ""
}
