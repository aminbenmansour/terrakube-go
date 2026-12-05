package vcs

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// PullRequestInfo is what a pull-request run needs: the source branch and head
// commit, plus the changed files for path filters.
type PullRequestInfo struct {
	Branch     string
	BaseBranch string
	Commit     string
	Files      []string
}

// PullRequest reads a pull request's head branch, commit and changed files.
func PullRequest(ctx context.Context, connection Connection, sourceURL string, number int) (PullRequestInfo, error) {
	provider, err := providerFor(connection)
	if err != nil {
		return PullRequestInfo{}, err
	}
	if number <= 0 {
		return PullRequestInfo{}, failed(http.StatusBadRequest, "A pull request number is required")
	}
	return provider.pullRequest(ctx, sourceURL, number)
}

// PRApplyLockDescription is the workspace lock description a "terrakube apply"
// command sets, matching upstream's buildPrApplyLockDescription. The result
// dispatcher clears only a lock with this exact text, so a manual lock set
// meanwhile is left alone.
func PRApplyLockDescription(number int) string {
	return "Locked by PR #" + strconv.Itoa(number) + " apply"
}

// PostPullRequestComment posts a markdown comment and returns its provider id.
func PostPullRequestComment(ctx context.Context, connection Connection, sourceURL string, number int, body string) (string, error) {
	provider, err := providerFor(connection)
	if err != nil {
		return "", err
	}
	return provider.postComment(ctx, sourceURL, number, body)
}

// UpdatePullRequestComment edits an existing comment in place.
func UpdatePullRequestComment(ctx context.Context, connection Connection, sourceURL string, number int, commentID, body string) error {
	provider, err := providerFor(connection)
	if err != nil {
		return err
	}
	return provider.updateComment(ctx, sourceURL, number, commentID, body)
}

func (g *github) pullRequest(ctx context.Context, sourceURL string, number int) (PullRequestInfo, error) {
	owner, repo, err := githubOwnerAndRepo(sourceURL)
	if err != nil {
		return PullRequestInfo{}, err
	}
	base := fmt.Sprintf("%s/repos/%s/%s/pulls/%d", g.base, url.PathEscape(owner), url.PathEscape(repo), number)
	var pull struct {
		Head struct {
			Ref string `json:"ref"`
			SHA string `json:"sha"`
		} `json:"head"`
		Base struct {
			Ref string `json:"ref"`
		} `json:"base"`
	}
	if _, err := getJSON(ctx, base, g.token, g.headers(), &pull); err != nil {
		return PullRequestInfo{}, err
	}
	// shortcut: only the first 100 changed files are read, so a path filter
	// over a very large pull request can miss a match; paginate if needed.
	var files []struct {
		Filename string `json:"filename"`
	}
	_, err = getJSON(ctx, base+"/files?per_page=100", g.token, g.headers(), &files)
	if err != nil {
		return PullRequestInfo{}, err
	}
	info := PullRequestInfo{Branch: pull.Head.Ref, BaseBranch: pull.Base.Ref, Commit: pull.Head.SHA}
	for _, file := range files {
		if file.Filename != "" {
			info.Files = append(info.Files, file.Filename)
		}
	}
	return info, nil
}

func (g *github) postComment(ctx context.Context, sourceURL string, number int, body string) (string, error) {
	owner, repo, err := githubOwnerAndRepo(sourceURL)
	if err != nil {
		return "", err
	}
	rawURL := fmt.Sprintf("%s/repos/%s/%s/issues/%d/comments", g.base,
		url.PathEscape(owner), url.PathEscape(repo), number)
	var response struct {
		ID json.Number `json:"id"`
	}
	if _, err := doJSON(ctx, http.MethodPost, rawURL, g.token, g.headers(), map[string]any{"body": body}, &response); err != nil {
		return "", err
	}
	if response.ID == "" {
		return "", failed(http.StatusBadGateway, "The VCS provider did not return the new comment id")
	}
	return response.ID.String(), nil
}

func (g *github) updateComment(ctx context.Context, sourceURL string, number int, commentID, body string) error {
	owner, repo, err := githubOwnerAndRepo(sourceURL)
	if err != nil {
		return err
	}
	rawURL := fmt.Sprintf("%s/repos/%s/%s/issues/comments/%s", g.base,
		url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(commentID))
	_, err = doJSON(ctx, http.MethodPatch, rawURL, g.token, g.headers(), map[string]any{"body": body}, nil)
	return err
}

func (g *gitlab) pullRequest(ctx context.Context, sourceURL string, number int) (PullRequestInfo, error) {
	projectID, err := g.projectID(ctx, sourceURL)
	if err != nil {
		return PullRequestInfo{}, err
	}
	base := fmt.Sprintf("%s/projects/%s/merge_requests/%d", g.base, url.PathEscape(projectID), number)
	var merge struct {
		SourceBranch string `json:"source_branch"`
		TargetBranch string `json:"target_branch"`
		SHA          string `json:"sha"`
	}
	if _, err := getJSON(ctx, base, g.token, g.headers(), &merge); err != nil {
		return PullRequestInfo{}, err
	}
	var changes struct {
		Changes []struct {
			OldPath string `json:"old_path"`
			NewPath string `json:"new_path"`
		} `json:"changes"`
	}
	_, err = getJSON(ctx, base+"/changes", g.token, g.headers(), &changes)
	if err != nil {
		return PullRequestInfo{}, err
	}
	info := PullRequestInfo{Branch: merge.SourceBranch, BaseBranch: merge.TargetBranch, Commit: merge.SHA}
	for _, change := range changes.Changes {
		if change.NewPath != "" {
			info.Files = append(info.Files, change.NewPath)
		}
		if change.OldPath != "" && change.OldPath != change.NewPath {
			info.Files = append(info.Files, change.OldPath)
		}
	}
	return info, nil
}

func (g *gitlab) postComment(ctx context.Context, sourceURL string, number int, body string) (string, error) {
	projectID, err := g.projectID(ctx, sourceURL)
	if err != nil {
		return "", err
	}
	rawURL := fmt.Sprintf("%s/projects/%s/merge_requests/%d/notes", g.base, url.PathEscape(projectID), number)
	var response struct {
		ID json.Number `json:"id"`
	}
	if _, err := doJSON(ctx, http.MethodPost, rawURL, g.token, g.headers(), map[string]any{"body": body}, &response); err != nil {
		return "", err
	}
	if response.ID == "" {
		return "", failed(http.StatusBadGateway, "The VCS provider did not return the new note id")
	}
	return response.ID.String(), nil
}

func (g *gitlab) updateComment(ctx context.Context, sourceURL string, number int, commentID, body string) error {
	projectID, err := g.projectID(ctx, sourceURL)
	if err != nil {
		return err
	}
	rawURL := fmt.Sprintf("%s/projects/%s/merge_requests/%d/notes/%s", g.base,
		url.PathEscape(projectID), number, url.PathEscape(commentID))
	_, err = doJSON(ctx, http.MethodPut, rawURL, g.token, g.headers(), map[string]any{"body": body}, nil)
	return err
}

func (a *githubApp) pullRequest(ctx context.Context, sourceURL string, number int) (PullRequestInfo, error) {
	token, err := a.repositoryToken(ctx, sourceURL)
	if err != nil {
		return PullRequestInfo{}, err
	}
	return (&github{base: a.base, token: token}).pullRequest(ctx, sourceURL, number)
}

func (a *githubApp) postComment(ctx context.Context, sourceURL string, number int, body string) (string, error) {
	token, err := a.repositoryToken(ctx, sourceURL)
	if err != nil {
		return "", err
	}
	return (&github{base: a.base, token: token}).postComment(ctx, sourceURL, number, body)
}

func (a *githubApp) updateComment(ctx context.Context, sourceURL string, number int, commentID, body string) error {
	token, err := a.repositoryToken(ctx, sourceURL)
	if err != nil {
		return err
	}
	return (&github{base: a.base, token: token}).updateComment(ctx, sourceURL, number, commentID, body)
}

func (a *githubApp) commitStatus(ctx context.Context, sourceURL string, status RunStatus) error {
	token, err := a.repositoryToken(ctx, sourceURL)
	if err != nil {
		return err
	}
	return (&github{base: a.base, token: token}).commitStatus(ctx, sourceURL, status)
}
