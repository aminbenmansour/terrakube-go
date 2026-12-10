package webhook

import "strings"

// remoteContentBranch is the branch a CLI-driven workspace uses; upstream does
// not filter it.
const remoteContentBranch = "remote-content"

// prBranchAllowed reports whether a pull-request delivery may run in the
// workspace when the base-branch filter is on: it must target one of the
// workspace's configured branches, and one that reports no target branch is
// refused (#3847).
func prBranchAllowed(workspaceBranch string, delivery Delivery) bool {
	if delivery.Event != eventPullRequest && !delivery.IsComment {
		return true
	}
	return matchesConfiguredBranch(workspaceBranch, delivery.BaseBranch)
}

// matchesConfiguredBranch compares a pull request's target branch with the
// comma-separated branches a workspace runs from. A workspace without a branch,
// or one configured for remote-content, is not filtered; a blank target fails
// closed.
func matchesConfiguredBranch(workspaceBranch, target string) bool {
	workspaceBranch = strings.TrimSpace(workspaceBranch)
	if workspaceBranch == "" || workspaceBranch == remoteContentBranch {
		return true
	}
	target = shortBranch(target)
	if target == "" {
		return false
	}
	configured := false
	for _, entry := range strings.Split(workspaceBranch, ",") {
		entry = shortBranch(entry)
		if entry == "" {
			continue
		}
		configured = true
		if entry == target {
			return true
		}
	}
	return !configured
}

func shortBranch(ref string) string {
	ref = strings.TrimSpace(ref)
	ref = strings.TrimPrefix(ref, "refs/heads/")
	return strings.TrimPrefix(ref, "refs/tags/")
}
