package tfstate

import (
	"fmt"

	"github.com/aminbenmansour/terrakube-go/internal/config"
)

// Layout builds object-store keys using the same paths as the upstream
// storage implementations. Local and S3 use different prefixes.
type Layout struct {
	s3 bool
}

// NewLayout returns the key layout for a configured storage backend.
func NewLayout(storageType string) Layout {
	return Layout{s3: storageType == config.StorageTypeS3}
}

// PrefixMove is one folder move a workspace migration applies to the configured
// backend.
type PrefixMove struct {
	Source string
	Target string
}

// MigrationPrefixes lists the object-store folders upstream moves when a
// workspace changes organization. Local storage keeps output, state and current
// backend folders; S3 uses the bucket's folder layout.
func (l Layout) MigrationPrefixes(sourceOrg, workspaceID, targetOrg string) []PrefixMove {
	if l.s3 {
		return []PrefixMove{
			{
				Source: fmt.Sprintf("tfstate/%s/%s/", sourceOrg, workspaceID),
				Target: fmt.Sprintf("tfstate/%s/%s/", targetOrg, workspaceID),
			},
			{
				Source: fmt.Sprintf("tfoutput/%s/%s/", sourceOrg, workspaceID),
				Target: fmt.Sprintf("tfoutput/%s/%s/", targetOrg, workspaceID),
			},
		}
	}
	return []PrefixMove{
		{
			Source: fmt.Sprintf("output/%s/%s", sourceOrg, workspaceID),
			Target: fmt.Sprintf("output/%s/%s", targetOrg, workspaceID),
		},
		{
			Source: fmt.Sprintf("state/%s/%s", sourceOrg, workspaceID),
			Target: fmt.Sprintf("state/%s/%s", targetOrg, workspaceID),
		},
		{
			Source: fmt.Sprintf("backend/%s/%s", sourceOrg, workspaceID),
			Target: fmt.Sprintf("backend/%s/%s", targetOrg, workspaceID),
		},
	}
}

// CurrentState is the object holding the latest Terraform state.
func (l Layout) CurrentState(organizationID, workspaceID string) string {
	prefix := "backend"
	if l.s3 {
		prefix = "tfstate"
	}
	return fmt.Sprintf("%s/%s/%s/terraform.tfstate", prefix, organizationID, workspaceID)
}

// RawState is the raw Terraform state archived for a history row.
func (l Layout) RawState(organizationID, workspaceID, historyID string) string {
	return fmt.Sprintf("%s/%s/%s/state/%s.raw.json", l.statePrefix(), organizationID, workspaceID, historyID)
}

// JSONState is the JSON state archived for a history row.
func (l Layout) JSONState(organizationID, workspaceID, historyID string) string {
	return fmt.Sprintf("%s/%s/%s/state/%s.json", l.statePrefix(), organizationID, workspaceID, historyID)
}

// Plan is the saved Terraform plan for a job step.
func (l Layout) Plan(organizationID, workspaceID, jobID, stepID string) string {
	return fmt.Sprintf("%s/%s/%s/%s/%s/terraformLibrary.tfPlan", l.statePrefix(), organizationID, workspaceID, jobID, stepID)
}

// PlanJSON is the JSON rendering of the saved plan, stored next to it as
// upstream does. Drift evaluation reads it without checking out the workspace.
func (l Layout) PlanJSON(organizationID, workspaceID, jobID, stepID string) string {
	return l.Plan(organizationID, workspaceID, jobID, stepID) + ".json"
}

// PlanArtifacts is the bundle of files a plan step hands to its apply step,
// at upstream's plan-artifacts/<org>/<workspace>/<job>/<step>/plan-artifacts.tar.gz.
func (l Layout) PlanArtifacts(organizationID, workspaceID, jobID, stepID string) string {
	return fmt.Sprintf("plan-artifacts/%s/%s/%s/%s/plan-artifacts.tar.gz",
		organizationID, workspaceID, jobID, stepID)
}

// Output is the archived console log for a job step. Upstream uses the same
// S3 key; its local backend writes to a home-directory path instead.
func (l Layout) Output(organizationID string, jobID int64, stepID string) string {
	return fmt.Sprintf("tfoutput/%s/%d/%s.tfoutput", organizationID, jobID, stepID)
}

// Context is the stored /context/v1 document for a job, upstream's
// tfoutput/context/<jobId>/context.json object.
func (l Layout) Context(jobID int64) string {
	return fmt.Sprintf("tfoutput/context/%d/context.json", jobID)
}

// Content is the uploaded Terraform configuration tarball for a
// configuration version. Upstream uses the same key for local and S3 storage.
func (l Layout) Content(contentID string) string {
	return fmt.Sprintf("content/%s/terraformContent.tar.gz", contentID)
}

func (l Layout) statePrefix() string {
	if l.s3 {
		return "tfstate"
	}
	return "state"
}
