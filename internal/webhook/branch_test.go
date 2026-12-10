package webhook

import "testing"

func TestMatchesConfiguredBranch(t *testing.T) {
	cases := []struct {
		name      string
		workspace string
		target    string
		want      bool
	}{
		{"no configured branch", "", "anything", true},
		{"remote content", "remote-content", "anything", true},
		{"same branch", "main", "main", true},
		{"ref prefixed target", "main", "refs/heads/main", true},
		{"ref prefixed workspace", "refs/heads/main", "main", true},
		{"another branch", "main", "develop", false},
		{"one of a list", "main, release", "release", true},
		{"no target fails closed", "main", "", false},
		{"blank list entry only", " , ", "main", true},
	}
	for _, tc := range cases {
		if got := matchesConfiguredBranch(tc.workspace, tc.target); got != tc.want {
			t.Errorf("%s: matchesConfiguredBranch(%q, %q) = %v, want %v",
				tc.name, tc.workspace, tc.target, got, tc.want)
		}
	}
}

func TestPullRequestBranchAllowed(t *testing.T) {
	cases := []struct {
		name      string
		delivery  Delivery
		workspace string
		want      bool
	}{
		{"push is not filtered", Delivery{Event: eventPush, BaseBranch: "develop"}, "main", true},
		{"release is not filtered", Delivery{Event: eventRelease, BaseBranch: "develop"}, "main", true},
		{"pull request targets it", Delivery{Event: eventPullRequest, BaseBranch: "main"}, "main", true},
		{"pull request targets another", Delivery{Event: eventPullRequest, BaseBranch: "develop"}, "main", false},
		{"comment targets another", Delivery{Event: eventPullRequest, IsComment: true, BaseBranch: "develop"}, "main", false},
	}
	for _, tc := range cases {
		if got := prBranchAllowed(tc.workspace, tc.delivery); got != tc.want {
			t.Errorf("%s: prBranchAllowed = %v, want %v", tc.name, got, tc.want)
		}
	}
}
