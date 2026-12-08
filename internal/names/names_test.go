package names

import (
	"strings"
	"testing"
)

func TestValidateOrganization(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
	}{
		{"simple", ""},
		{"org_1-a", ""},
		{strings.Repeat("x", 32), ""},
		{"bad org", "Organization name may only contain letters, numbers, hyphens, and underscores"},
		{"bad:org", "Organization name may only contain letters, numbers, hyphens, and underscores"},
		{strings.Repeat("x", 33), "Organization name must be 32 characters or fewer"},
		{"   ", "Organization name is required"},
	} {
		if got := ValidateOrganization(tc.name); got != tc.want {
			t.Errorf("ValidateOrganization(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestValidateWorkspace(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
	}{
		{"payments", ""},
		{strings.Repeat("x", 128), ""},
		{"bad.name", "Workspace name may only contain letters, numbers, hyphens, and underscores"},
		{strings.Repeat("x", 129), "Workspace name must be 128 characters or fewer"},
	} {
		if got := ValidateWorkspace(tc.name); got != tc.want {
			t.Errorf("ValidateWorkspace(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestValidateProject(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
	}{
		{"platform", ""},
		{"Platform Core", ""},
		{"a b", ""},
		{strings.Repeat("x", 256), ""},
		{" leading", "Project name may only contain letters, numbers, spaces, hyphens, and underscores, and must not start or end with a space"},
		{"trailing ", "Project name may only contain letters, numbers, spaces, hyphens, and underscores, and must not start or end with a space"},
		{"core:prod", "Project name may only contain letters, numbers, spaces, hyphens, and underscores, and must not start or end with a space"},
		{strings.Repeat("x", 257), "Project name must be 256 characters or fewer"},
	} {
		if got := ValidateProject(tc.name); got != tc.want {
			t.Errorf("ValidateProject(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}
