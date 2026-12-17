package vcs

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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

// Comment reaction names passed to ReactToPullRequestComment.
const (
	CommentReactionEyes    = "eyes"
	CommentReactionSuccess = "success"
	CommentReactionFailure = "failure"
)

// ReactToPullRequestComment reacts to a pull request comment. GitHub and GitLab
// support reactions; Bitbucket Cloud and Azure DevOps ignore them, as upstream
// does.
func ReactToPullRequestComment(ctx context.Context, connection Connection, sourceURL string, number int, commentID, reaction string) error {
	provider, err := providerFor(connection)
	if err != nil {
		return err
	}
	return provider.reactComment(ctx, sourceURL, number, commentID, reaction)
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
	info := PullRequestInfo{Branch: pull.Head.Ref, BaseBranch: pull.Base.Ref, Commit: pull.Head.SHA}
	// Page the changed files; the first page stops at 100.
	filesURL := base + "/files?per_page=100"
	for page := 0; filesURL != "" && page < maxFilePages; page++ {
		var files []struct {
			Filename         string `json:"filename"`
			PreviousFilename string `json:"previous_filename"`
		}
		header, err := getJSON(ctx, filesURL, g.token, g.headers(), &files)
		if err != nil {
			return PullRequestInfo{}, err
		}
		for _, file := range files {
			if file.Filename != "" {
				info.Files = append(info.Files, file.Filename)
			}
			// A rename is a change at both paths, as upstream records it.
			if file.PreviousFilename != "" && file.PreviousFilename != file.Filename {
				info.Files = append(info.Files, file.PreviousFilename)
			}
		}
		filesURL = nextLink(header.Get("Link"))
	}
	return info, nil
}

// maxFilePages bounds the changed-file paging at 10 000 files; upstream does
// not bound it.
const maxFilePages = 100

// nextLink is the rel="next" target of an RFC 5988 Link header, or "".
func nextLink(header string) string {
	for _, link := range strings.Split(header, ",") {
		segments := strings.Split(link, ";")
		if len(segments) < 2 || !strings.Contains(segments[1], `rel="next"`) {
			continue
		}
		target := strings.TrimSpace(segments[0])
		if strings.HasPrefix(target, "<") && strings.HasSuffix(target, ">") {
			return target[1 : len(target)-1]
		}
	}
	return ""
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

func (g *github) reactComment(ctx context.Context, sourceURL string, _ int, commentID, reaction string) error {
	owner, repo, err := githubOwnerAndRepo(sourceURL)
	if err != nil {
		return err
	}
	var content string
	switch reaction {
	case CommentReactionEyes:
		content = "eyes"
	case CommentReactionSuccess:
		content = "+1"
	case CommentReactionFailure:
		content = "-1"
	default:
		return failed(http.StatusBadRequest, "Unsupported comment reaction %q", reaction)
	}
	rawURL := fmt.Sprintf("%s/repos/%s/%s/issues/comments/%s/reactions", g.base,
		url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(commentID))
	_, err = doJSON(ctx, http.MethodPost, rawURL, g.token, g.headers(), map[string]any{"content": content}, nil)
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
	info := PullRequestInfo{Branch: merge.SourceBranch, BaseBranch: merge.TargetBranch, Commit: merge.SHA}
	// Diffs are paged 100 at a time, as upstream reads them.
	for page := 1; page <= maxFilePages; page++ {
		var diffs []struct {
			OldPath string `json:"old_path"`
			NewPath string `json:"new_path"`
		}
		rawURL := fmt.Sprintf("%s/diffs?per_page=100&page=%d", base, page)
		header, err := getJSON(ctx, rawURL, g.token, g.headers(), &diffs)
		if err != nil {
			return PullRequestInfo{}, err
		}
		for _, diff := range diffs {
			if diff.NewPath != "" {
				info.Files = append(info.Files, diff.NewPath)
			}
			if diff.OldPath != "" && diff.OldPath != diff.NewPath {
				info.Files = append(info.Files, diff.OldPath)
			}
		}
		if header.Get("X-Next-Page") == "" {
			break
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

func (g *gitlab) reactComment(ctx context.Context, sourceURL string, number int, commentID, reaction string) error {
	projectID, err := g.projectID(ctx, sourceURL)
	if err != nil {
		return err
	}
	var name string
	switch reaction {
	case CommentReactionEyes:
		name = "eyes"
	case CommentReactionSuccess:
		name = "white_check_mark"
	case CommentReactionFailure:
		name = "x"
	default:
		return failed(http.StatusBadRequest, "Unsupported comment reaction %q", reaction)
	}
	rawURL := fmt.Sprintf("%s/projects/%s/merge_requests/%d/notes/%s/award_emoji", g.base,
		url.PathEscape(projectID), number, url.PathEscape(commentID))
	_, err = doJSON(ctx, http.MethodPost, rawURL, g.token, g.headers(), map[string]any{"name": name}, nil)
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

func (a *githubApp) reactComment(ctx context.Context, sourceURL string, number int, commentID, reaction string) error {
	token, err := a.repositoryToken(ctx, sourceURL)
	if err != nil {
		return err
	}
	return (&github{base: a.base, token: token}).reactComment(ctx, sourceURL, number, commentID, reaction)
}

func (a *githubApp) commitStatus(ctx context.Context, sourceURL string, status RunStatus) error {
	token, err := a.repositoryToken(ctx, sourceURL)
	if err != nil {
		return err
	}
	return (&github{base: a.base, token: token}).commitStatus(ctx, sourceURL, status)
}
