package vcs

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// Permission is the comment author's effective permission on the workspace
// repository, as the provider reports it: "admin", "write", "read" or "none".
// An error means the provider could not be asked, so a caller that gates on it
// must refuse rather than let the action through.
func Permission(ctx context.Context, connection Connection, sourceURL, author, authorID string) (string, error) {
	provider, err := providerFor(connection)
	if err != nil {
		return "", err
	}
	return provider.repositoryPermission(ctx, sourceURL, author, authorID)
}

// GitHub logins: alphanumerics and hyphens, the underscore and enterprise
// shortcode of Enterprise Managed Users ("alice_acme"), and the "[bot]" suffix.
// None of these characters can change the API path.
var githubLogin = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,99}(\[bot\])?$`)

// A Bitbucket Cloud user UUID as webhooks send it, braces included.
var bitbucketUserUUID = regexp.MustCompile(`^\{[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}\}$`)

// gitlabDeveloperAccessLevel is GitLab's Developer role; Maintainer and Owner
// are higher.
const gitlabDeveloperAccessLevel = 30

func (g *github) repositoryPermission(ctx context.Context, sourceURL, author, _ string) (string, error) {
	owner, repo, err := githubOwnerAndRepo(sourceURL)
	if err != nil {
		return "", err
	}
	if !githubLogin.MatchString(author) {
		return "", failed(http.StatusUnprocessableEntity, "Not a GitHub login: %q", author)
	}
	rawURL := fmt.Sprintf("%s/repos/%s/%s/collaborators/%s/permission", g.base,
		url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(author))
	var response struct {
		Permission string `json:"permission"`
	}
	if _, err := getJSON(ctx, rawURL, g.token, g.headers(), &response); err != nil {
		return "", err
	}
	if response.Permission == "" {
		return "", failed(http.StatusBadGateway, "The VCS provider did not return a permission")
	}
	return response.Permission, nil
}

func (a *githubApp) repositoryPermission(ctx context.Context, sourceURL, author, authorID string) (string, error) {
	token, err := a.repositoryToken(ctx, sourceURL)
	if err != nil {
		return "", err
	}
	return (&github{base: a.base, token: token}).repositoryPermission(ctx, sourceURL, author, authorID)
}

func (g *gitlab) repositoryPermission(ctx context.Context, sourceURL, _, authorID string) (string, error) {
	if !isDigits(authorID) {
		return "", failed(http.StatusUnprocessableEntity, "Not a GitLab user id: %q", authorID)
	}
	projectID, err := g.projectID(ctx, sourceURL)
	if err != nil {
		return "", err
	}
	var member struct {
		AccessLevel int `json:"access_level"`
	}
	rawURL := fmt.Sprintf("%s/projects/%s/members/all/%s", g.base, url.PathEscape(projectID), authorID)
	if _, err := getJSON(ctx, rawURL, g.token, g.headers(), &member); err != nil {
		return "", err
	}
	switch {
	case member.AccessLevel >= gitlabDeveloperAccessLevel+10:
		return "admin", nil
	case member.AccessLevel >= gitlabDeveloperAccessLevel:
		return "write", nil
	case member.AccessLevel > 0:
		return "read", nil
	default:
		return "none", nil
	}
}

func (b *bitbucket) repositoryPermission(ctx context.Context, sourceURL, _, authorID string) (string, error) {
	if !b.cloud {
		return "", failed(http.StatusUnprocessableEntity,
			"Repository permissions are not checked for a Bitbucket Server connection")
	}
	if !bitbucketUserUUID.MatchString(authorID) {
		return "", failed(http.StatusUnprocessableEntity, "Not a Bitbucket user uuid: %q", authorID)
	}
	owner, repo, err := ownerAndRepo(sourceURL, "Bitbucket")
	if err != nil {
		return "", err
	}
	query := url.Values{}
	query.Set("q", `user.uuid="`+authorID+`"`)
	// 100 is the largest page: should Bitbucket ignore the filter, the user is
	// still on the first page of a repository with up to 100 members.
	query.Set("pagelen", "100")
	rawURL := fmt.Sprintf("%s/workspaces/%s/permissions/repositories/%s?%s", b.base,
		url.PathEscape(owner), url.PathEscape(repo), query.Encode())
	var page struct {
		Values []struct {
			User struct {
				UUID string `json:"uuid"`
			} `json:"user"`
			Permission string `json:"permission"`
		} `json:"values"`
		Next string `json:"next"`
	}
	if _, err := getJSON(ctx, rawURL, b.token, b.headers(), &page); err != nil {
		return "", err
	}
	if page.Values == nil {
		return "", failed(http.StatusBadGateway, "The VCS provider did not return a permission list")
	}
	for _, entry := range page.Values {
		if strings.EqualFold(entry.User.UUID, authorID) {
			if entry.Permission == "" {
				return "", failed(http.StatusBadGateway, "The VCS provider did not return a permission")
			}
			return entry.Permission, nil
		}
	}
	if page.Next != "" {
		// The filter was not applied and the user may be on a later page, so
		// "none" could be wrong.
		return "", failed(http.StatusBadGateway, "The VCS provider did not filter the permission list by user")
	}
	return "none", nil
}

func (a *azure) repositoryPermission(context.Context, string, string, string) (string, error) {
	return "", failed(http.StatusUnprocessableEntity,
		"Repository permissions are not checked for an Azure DevOps connection")
}

func isDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
