package webhook

import (
	"strings"
	"testing"
	"unicode/utf16"
)

func TestRunActorNormalizesTheProviderActor(t *testing.T) {
	cases := []struct {
		name  string
		actor string
		want  string
	}{
		{"plain", "octocat", "octocat"},
		{"trimmed", "  octocat\n", "octocat"},
		{"control and bidi", "oc\u0000to\u202ecat", "octocat"},
		{"empty stays unset", "", ""},
		{"only stripped stays unset", "\u202e\u0000  ", ""},
		{"capped at 128 units", strings.Repeat("a", 200), strings.Repeat("a", 128)},
		{"stops before a split surrogate", strings.Repeat("😀", 70), strings.Repeat("😀", 64)},
	}
	for _, tc := range cases {
		got := runActor(tc.actor)
		if tc.want == "" {
			if got != nil {
				t.Errorf("%s: runActor(%q) = %q, want no actor", tc.name, tc.actor, *got)
			}
			continue
		}
		if got == nil || *got != tc.want {
			t.Errorf("%s: runActor(%q) = %v, want %q", tc.name, tc.actor, got, tc.want)
		}
	}
	if got := utf16.RuneLen([]rune(*runActor(strings.Repeat("😀", 70)))[0]); got != 2 {
		t.Errorf("first rune width = %d, want 2", got)
	}
}
