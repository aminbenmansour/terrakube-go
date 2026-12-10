package webhook

import (
	"strings"

	"github.com/aminbenmansour/terrakube-go/internal/jobflow"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// runSource is what started a run that a VCS event asked for.
type runSource int

const (
	// sourcePush is a push to a branch, seen through a webhook.
	sourcePush runSource = iota
	// sourcePullRequest is a pull request event or a comment command on one.
	sourcePullRequest
	// sourceRelease is a release or tag the workspace manager attached to a
	// release event.
	sourceRelease
)

func sourceOf(delivery Delivery) runSource {
	switch {
	case delivery.IsComment || delivery.Event == eventPullRequest:
		return sourcePullRequest
	case delivery.Event == eventRelease:
		return sourceRelease
	default:
		return sourcePush
	}
}

// planOnlyTemplate reports whether every step of a template's flow plans, as
// upstream's TclService.isTemplatePlanOnly does. A missing or unreadable
// template is not plan-only, so a run that could not be read is refused.
func planOnlyTemplate(tcl *string) bool {
	steps, err := jobflow.Parse(tcl)
	if err != nil || len(steps) == 0 {
		return false
	}
	for _, step := range steps {
		if step.Type != jobflow.TypeTerraformPlan && step.Type != jobflow.TypeTerraformPlanDestroy {
			return false
		}
	}
	return true
}

// branchRestrictionRefusal reports why a webhook-started run is refused by a
// workspace that restricts apply and destroy to its configured branch (#3821),
// or "" when the run may start. A plan-only template may always run; a push has
// to be on the configured branch, a pull request can only plan because a fork's
// branch can share its name, and a release is allowed here because the
// executor checks the released commit against the branch before it applies.
func branchRestrictionRefusal(workspace store.Workspace, source runSource, branch string, tcl *string) string {
	if !workspace.RestrictApplyToConfiguredBranch || source == sourceRelease || planOnlyTemplate(tcl) {
		return ""
	}
	configured := firstConfiguredBranch(strValue(workspace.Branch))
	if source == sourcePullRequest {
		return "Workspace " + workspace.Name + " restricts apply and destroy to its configured branch, " + configured +
			", so a pull request can only run a plan-only template. Merge the pull request to apply it."
	}
	pushed := shortBranch(branch)
	if pushed != configured {
		return "Workspace " + workspace.Name + " only allows plan runs on branches other than " + configured +
			". The webhook event for branch " + pushed + " uses a template that can change infrastructure, so no run was started."
	}
	return ""
}

// firstConfiguredBranch is the workspace's first configured branch without a
// refs/ prefix, the branch a webhook push must match.
func firstConfiguredBranch(workspaceBranch string) string {
	for _, entry := range strings.Split(workspaceBranch, ",") {
		if entry = shortBranch(entry); entry != "" {
			return entry
		}
	}
	return ""
}
