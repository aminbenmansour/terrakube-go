package registry

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// semverPattern is the SemVer 2.0.0 grammar, matching what semver4j accepts
// upstream in ModuleVersionNormalizer.
var semverPattern = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
	`(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?` +
	`(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)

func isSemver(value string) bool {
	return semverPattern.MatchString(value)
}

// normalizeTag strips the configured tag prefix and a leading "v", then
// requires a full SemVer version. It mirrors ModuleVersionNormalizer.
func normalizeTag(tag string, prefix *string) (string, bool) {
	if tag == "" {
		return "", false
	}
	remainder := tag
	if prefix != nil && *prefix != "" {
		if !strings.HasPrefix(remainder, *prefix) {
			return "", false
		}
		remainder = strings.TrimPrefix(remainder, *prefix)
	}
	remainder = strings.TrimPrefix(remainder, "v")
	if !isSemver(remainder) {
		return "", false
	}
	return remainder, true
}

// parseLsRemote reads `git ls-remote --tags` output. An annotated tag appears
// twice; the peeled "^{}" line names the commit, so it wins.
func parseLsRemote(output string) map[string]string {
	tags := map[string]string{}
	peeled := map[string]bool{}
	for _, line := range strings.Split(output, "\n") {
		sha, ref, ok := strings.Cut(line, "\t")
		if !ok || sha == "" || !strings.HasPrefix(ref, "refs/tags/") {
			continue
		}
		tag := strings.TrimPrefix(ref, "refs/tags/")
		if base, isPeeled := strings.CutSuffix(tag, "^{}"); isPeeled {
			tags[base] = sha
			peeled[base] = true
			continue
		}
		if !peeled[tag] {
			tags[tag] = sha
		}
	}
	return tags
}

type versionRef struct {
	tag    string
	commit string
}

// canonicalVersions maps each SemVer version to the tag that produced it.
// Two tags that normalize to the same version are a collision, and upstream
// skips the version rather than guessing which tag is meant.
func canonicalVersions(tags map[string]string, prefix *string) map[string]versionRef {
	versions := map[string]versionRef{}
	collisions := map[string]bool{}
	for tag, commit := range tags {
		version, ok := normalizeTag(tag, prefix)
		if !ok {
			continue
		}
		if _, exists := versions[version]; exists {
			collisions[version] = true
			continue
		}
		versions[version] = versionRef{tag: tag, commit: commit}
	}
	for version := range collisions {
		delete(versions, version)
	}
	return versions
}

// latestVersion is the highest non-removed SemVer version, or upstream's
// "Version pending" placeholder when none is usable.
func latestVersion(versions []store.ModuleVersion) string {
	latest := ""
	for _, version := range versions {
		if version.Status == "removed" || !isSemver(version.Version) {
			continue
		}
		if latest == "" || compareSemver(version.Version, latest) > 0 {
			latest = version.Version
		}
	}
	if latest == "" {
		return "Version pending"
	}
	return latest
}

// compareSemver orders two valid versions by precedence. Build metadata is
// ignored, as SemVer requires.
func compareSemver(a, b string) int {
	am := semverPattern.FindStringSubmatch(a)
	bm := semverPattern.FindStringSubmatch(b)
	if am == nil || bm == nil {
		return strings.Compare(a, b)
	}
	for i := 1; i <= 3; i++ {
		if cmp := compareNumeric(am[i], bm[i]); cmp != 0 {
			return cmp
		}
	}
	switch {
	case am[4] == "" && bm[4] == "":
		return 0
	case am[4] == "":
		return 1
	case bm[4] == "":
		return -1
	}
	return comparePrerelease(am[4], bm[4])
}

func compareNumeric(a, b string) int {
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

func comparePrerelease(a, b string) int {
	aIDs := strings.Split(a, ".")
	bIDs := strings.Split(b, ".")
	for i := 0; i < len(aIDs) && i < len(bIDs); i++ {
		aID, bID := aIDs[i], bIDs[i]
		aNumber, aErr := strconv.Atoi(aID)
		bNumber, bErr := strconv.Atoi(bID)
		switch {
		case aErr == nil && bErr == nil:
			if aNumber != bNumber {
				if aNumber < bNumber {
					return -1
				}
				return 1
			}
		case aErr == nil:
			return -1 // numeric identifiers sort before alphanumeric ones
		case bErr == nil:
			return 1
		default:
			if cmp := strings.Compare(aID, bID); cmp != 0 {
				return cmp
			}
		}
	}
	switch {
	case len(aIDs) < len(bIDs):
		return -1
	case len(aIDs) > len(bIDs):
		return 1
	}
	return 0
}
