package webhook

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"
	"unicode/utf16"
)

// Delivery is a provider webhook payload reduced to the fields a trigger
// matches on. Event is the Terrakube trigger type, not the provider's name.
type Delivery struct {
	Event      string
	Repository string
	Branch     string
	// BaseBranch is a pull request's target branch, which the workspace
	// branch filter compares against the workspace's configured branch.
	BaseBranch string
	Commit     string
	Actor      string
	Files      []string
	ReleaseTag string

	// A pull-request run records the PR and the comment it was commanded by.
	PullRequestNumber int
	IsComment         bool
	CommentCommand    string
	CommentID         string
	CommentBody       string
	// CommentAuthorID is the provider id of the comment author, for the
	// providers whose permission API takes an id (GitLab, Bitbucket).
	CommentAuthorID string
	PrApplyEnabled  bool
	AutoApply       bool
	// DiffURL is a provider diff link a Bitbucket payload carries; the
	// receiver reads it for the changed-file list.
	DiffURL string
}

// terrakubeCommand recognizes the two pull-request comment commands. It is
// upstream's parseTerrakubeCommand: the command is the first words of the
// comment, case-insensitively.
func terrakubeCommand(body string) string {
	lower := strings.ToLower(strings.TrimSpace(body))
	switch {
	case lower == "terrakube plan" || strings.HasPrefix(lower, "terrakube plan "):
		return "plan"
	case lower == "terrakube apply" || strings.HasPrefix(lower, "terrakube apply "):
		return "apply"
	default:
		return ""
	}
}

const (
	eventPush        = "PUSH"
	eventPullRequest = "PULL_REQUEST"
	eventRelease     = "RELEASE"
	eventPing        = "PING"
)

// NormalizeRepository reduces an HTTPS, SSH or scp-style clone URL to
// host/owner/repo so a workspace source and a payload repository compare equal.
func NormalizeRepository(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	value = strings.TrimSuffix(value, "/")
	value = strings.TrimSuffix(value, ".git")
	if rest, found := strings.CutPrefix(value, "git@"); found {
		value = rest
	}
	if index := strings.Index(value, "://"); index >= 0 {
		value = value[index+3:]
	}
	// Drop credentials and the scp-style colon in one step.
	if index := strings.Index(value, "@"); index >= 0 {
		value = value[index+1:]
	}
	if index := strings.Index(value, ":"); index >= 0 {
		value = value[:index] + "/" + value[index+1:]
	}
	return strings.Trim(value, "/")
}

// branchFromRef turns refs/heads/main into main and refs/tags/v1 into v1,
// keeping any slashes in the name.
func branchFromRef(ref string) (branch, tag string) {
	switch {
	case strings.HasPrefix(ref, "refs/heads/"):
		return strings.TrimPrefix(ref, "refs/heads/"), ""
	case strings.HasPrefix(ref, "refs/tags/"):
		tag = strings.TrimPrefix(ref, "refs/tags/")
		return tag, tag
	default:
		return ref, ""
	}
}

func deliveryID(headerValue string, body []byte) string {
	if headerValue != "" && len(headerValue) <= 128 {
		return headerValue
	}
	sum := sha256.Sum256(append([]byte(headerValue), body...))
	return hex.EncodeToString(sum[:])
}

func nonEmptyPtr(actor string) *string {
	if strings.TrimSpace(actor) == "" {
		return nil
	}
	return &actor
}

// runActor normalizes the provider actor stored as a run's creator, matching
// upstream's AuditActorContext: control, format and separator characters are
// stripped, the value is trimmed and capped at 128 UTF-16 units without
// splitting a surrogate pair. An empty result keeps the column's own fallback
// by returning nil (#3704).
func runActor(actor string) *string {
	clean := strings.Map(func(r rune) rune {
		if unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp) {
			return -1
		}
		return r
	}, actor)
	clean = strings.TrimSpace(clean)
	var (
		out   strings.Builder
		units int
	)
	for _, r := range clean {
		width := utf16.RuneLen(r)
		if width < 0 {
			width = 1
		}
		if units+width > 128 {
			break
		}
		out.WriteRune(r)
		units += width
	}
	clean = strings.TrimSpace(out.String())
	if clean == "" {
		return nil
	}
	return stringPtr(clean)
}

// viaFor uses upstream's JobVia values, which the UI matches case-insensitively.
func viaFor(provider string) string {
	switch provider {
	case "GITHUB":
		return "Github"
	case "GITLAB":
		return "Gitlab"
	case "BITBUCKET":
		return "Bitbucket"
	case "AZURE_DEVOPS", "AZURE_SP_MI":
		return "AzureDevops"
	default:
		return provider
	}
}
