// Package names validates organization, project and workspace names the way
// upstream's ResourceNameValidator does. Elide answers an invalid name with
// 400 before the row is written; the TFE endpoints apply the same rules.
package names

import (
	"regexp"
	"strconv"
	"strings"
)

const (
	OrganizationMaxLength = 32
	WorkspaceMaxLength    = 128
	ProjectMaxLength      = 256
)

var (
	slugPattern    = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	projectPattern = regexp.MustCompile(`^[A-Za-z0-9_-](?:[A-Za-z0-9 _-]*[A-Za-z0-9_-])?$`)
)

// ValidateOrganization returns the error detail for an invalid name, or "".
func ValidateOrganization(name string) string {
	return validateSlug("Organization", name, OrganizationMaxLength)
}

// ValidateWorkspace returns the error detail for an invalid name, or "".
func ValidateWorkspace(name string) string {
	return validateSlug("Workspace", name, WorkspaceMaxLength)
}

// ValidateProject returns the error detail for an invalid name, or "".
func ValidateProject(name string) string {
	if msg := validateRequiredAndLength("Project", name, ProjectMaxLength); msg != "" {
		return msg
	}
	if !projectPattern.MatchString(name) {
		return "Project name may only contain letters, numbers, spaces, hyphens, and underscores, and must not start or end with a space"
	}
	return ""
}

func validateSlug(label, name string, maxLength int) string {
	if msg := validateRequiredAndLength(label, name, maxLength); msg != "" {
		return msg
	}
	if !slugPattern.MatchString(name) {
		return label + " name may only contain letters, numbers, hyphens, and underscores"
	}
	return ""
}

func validateRequiredAndLength(label, name string, maxLength int) string {
	if strings.TrimSpace(name) == "" {
		return label + " name is required"
	}
	if len(name) > maxLength {
		return label + " name must be " + strconv.Itoa(maxLength) + " characters or fewer"
	}
	return ""
}
