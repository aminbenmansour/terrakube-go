package registry

import (
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func TestNormalizeTag(t *testing.T) {
	prefix := "mod-"
	cases := []struct {
		name   string
		tag    string
		prefix *string
		want   string
		ok     bool
	}{
		{name: "plain semver", tag: "1.2.3", want: "1.2.3", ok: true},
		{name: "v prefix", tag: "v1.2.3", want: "1.2.3", ok: true},
		{name: "tag prefix", tag: "mod-1.2.3", prefix: &prefix, want: "1.2.3", ok: true},
		{name: "tag prefix and v", tag: "mod-v1.2.3", prefix: &prefix, want: "1.2.3", ok: true},
		{name: "prerelease", tag: "v1.2.3-rc.1", want: "1.2.3-rc.1", ok: true},
		{name: "build metadata", tag: "1.2.3+build.5", want: "1.2.3+build.5", ok: true},
		{name: "two components", tag: "1.2", ok: false},
		{name: "four components", tag: "1.2.3.4", ok: false},
		{name: "missing tag prefix", tag: "release-1.2.3", prefix: &prefix, ok: false},
		{name: "empty tag", tag: "", ok: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := normalizeTag(tc.tag, tc.prefix)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("normalizeTag(%q) = %q, %v; want %q, %v", tc.tag, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestParseLsRemotePinsPeeledTags(t *testing.T) {
	output := "" +
		"1111111111111111111111111111111111111111\trefs/tags/v1.0.0\n" +
		"2222222222222222222222222222222222222222\trefs/tags/v1.0.0^{}\n" +
		"3333333333333333333333333333333333333333\trefs/tags/v1.1.0\n"

	tags := parseLsRemote(output)
	if got := tags["v1.0.0"]; got != "2222222222222222222222222222222222222222" {
		t.Errorf("v1.0.0 commit = %q, want the peeled commit", got)
	}
	if got := tags["v1.1.0"]; got != "3333333333333333333333333333333333333333" {
		t.Errorf("v1.1.0 commit = %q, want the tag object", got)
	}
	if len(tags) != 2 {
		t.Errorf("tags = %v, want two entries", tags)
	}
}

func TestCanonicalVersionsSkipsCollisions(t *testing.T) {
	tags := map[string]string{
		"v1.0.0": "a",
		"1.0.0":  "b",
		"v1.1.0": "c",
	}
	versions := canonicalVersions(tags, nil)
	if _, ok := versions["1.0.0"]; ok {
		t.Error("1.0.0 has two tags; want it skipped")
	}
	if got := versions["1.1.0"]; got.tag != "v1.1.0" || got.commit != "c" {
		t.Errorf("1.1.0 = %+v, want tag v1.1.0 commit c", got)
	}
}

func TestLatestVersion(t *testing.T) {
	cases := []struct {
		name     string
		versions []string
		statuses []string
		want     string
	}{
		{name: "empty", want: "Version pending"},
		{name: "highest patch", versions: []string{"1.0.0", "1.10.0", "1.2.0"}, want: "1.10.0"},
		{name: "release beats prerelease", versions: []string{"2.0.0-rc.1", "2.0.0"}, want: "2.0.0"},
		{name: "prerelease order", versions: []string{"1.0.0-alpha", "1.0.0-beta.2", "1.0.0-beta.10"}, want: "1.0.0-beta.10"},
		{name: "removed ignored", versions: []string{"1.0.0", "2.0.0"}, statuses: []string{"active", "removed"}, want: "1.0.0"},
		{name: "invalid ignored", versions: []string{"1.0.0", "not-a-version"}, want: "1.0.0"},
		{name: "all removed", versions: []string{"1.0.0"}, statuses: []string{"removed"}, want: "Version pending"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			versions := make([]store.ModuleVersion, 0, len(tc.versions))
			for i, version := range tc.versions {
				status := "active"
				if i < len(tc.statuses) {
					status = tc.statuses[i]
				}
				versions = append(versions, store.ModuleVersion{Version: version, Status: status})
			}
			if got := latestVersion(versions); got != tc.want {
				t.Fatalf("latestVersion(%v) = %q, want %q", tc.versions, got, tc.want)
			}
		})
	}
}
