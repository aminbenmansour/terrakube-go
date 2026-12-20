package vcs

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrUnsupported reports a provider that cannot publish commit statuses.
// Upstream publishes them for GitHub, GitLab and Azure DevOps only.
var ErrUnsupported = errors.New("commit statuses are not supported by this VCS provider")

// RunStatus is the terminal state of a run, phrased in this API's job statuses
// so each provider can map it to its own vocabulary.
type RunStatus struct {
	Commit      string
	State       string
	Context     string
	Description string
	TargetURL   string
}

// SendCommitStatus publishes a run status against a commit, as upstream's
// ScheduleJob.updateJobStatusOnVcs does when a webhook-triggered job finishes.
func SendCommitStatus(ctx context.Context, connection Connection, sourceURL string, status RunStatus) error {
	provider, err := providerFor(connection)
	if err != nil {
		return err
	}
	if strings.TrimSpace(status.Commit) == "" {
		return failed(http.StatusBadRequest, "A commit is required to publish a commit status")
	}
	return provider.commitStatus(ctx, sourceURL, status)
}

// StatusDescription is upstream's buildCommitStatusDescription: one sentence
// per terminal state, with the run summary appended when there is one.
func StatusDescription(state, summary string) string {
	var description string
	switch strings.ToLower(state) {
	case "completed", "nochanges":
		description = "Your task has been completed successfully."
	case "failed", "rejected", "cancelled", "canceled":
		description = "Your task has failed."
	case "unknown":
		description = "Your task ran into errors."
	default:
		description = "Your task is in Terrakube queue."
	}
	if summary = strings.TrimSpace(summary); summary != "" {
		description += " " + summary
	}
	return description
}

func (g *github) commitStatus(ctx context.Context, sourceURL string, status RunStatus) error {
	owner, repo, err := githubOwnerAndRepo(sourceURL)
	if err != nil {
		return err
	}
	state := "pending"
	switch strings.ToLower(status.State) {
	case "completed", "nochanges":
		state = "success"
	case "failed", "rejected", "cancelled", "canceled":
		state = "failure"
	case "unknown":
		state = "error"
	}
	description := status.Description
	if len(description) > 140 {
		description = description[:140]
	}
	rawURL := fmt.Sprintf("%s/repos/%s/%s/statuses/%s", g.base,
		url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(status.Commit))
	_, err = doJSON(ctx, http.MethodPost, rawURL, g.token, g.headers(), map[string]any{
		"state":       state,
		"description": description,
		"target_url":  status.TargetURL,
		"context":     status.Context,
	}, nil)
	return err
}

// GitLab answers a transient 5xx or drops the connection often enough that
// upstream retries the status three times, one second apart (#4099). A 4xx
// answers the same again, so it is final.
const commitStatusAttempts = 3

var commitStatusRetryDelay = time.Second

func (g *gitlab) commitStatus(ctx context.Context, sourceURL string, status RunStatus) error {
	var err error
	for attempt := 1; attempt <= commitStatusAttempts; attempt++ {
		err = g.postCommitStatus(ctx, sourceURL, status)
		if err == nil || !retryableCommitStatus(err) {
			return err
		}
		if attempt == commitStatusAttempts {
			break
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(commitStatusRetryDelay):
		}
	}
	return err
}

// retryableCommitStatus reports the failures our provider layer maps to 502:
// a 5xx from GitLab or a connection that never completed.
func retryableCommitStatus(err error) bool {
	var providerErr *Error
	return errors.As(err, &providerErr) && providerErr.Status == http.StatusBadGateway
}

func (g *gitlab) postCommitStatus(ctx context.Context, sourceURL string, status RunStatus) error {
	projectID, err := g.projectID(ctx, sourceURL)
	if err != nil {
		return err
	}
	state := "pending"
	switch strings.ToLower(status.State) {
	case "completed", "nochanges":
		state = "success"
	case "failed", "rejected", "cancelled", "canceled", "unknown":
		state = "failed"
	}
	rawURL := fmt.Sprintf("%s/projects/%s/statuses/%s", g.base,
		url.PathEscape(projectID), url.PathEscape(status.Commit))
	_, err = doJSON(ctx, http.MethodPost, rawURL, g.token, g.headers(), map[string]any{
		"state":       state,
		"name":        status.Context,
		"target_url":  status.TargetURL,
		"description": status.Description,
	}, nil)
	return err
}

func (a *azure) commitStatus(ctx context.Context, sourceURL string, status RunStatus) error {
	repo, err := parseAzureSource(sourceURL)
	if err != nil {
		return err
	}
	repositoryID, _, err := a.resolveRepository(ctx, repo)
	if err != nil {
		return err
	}
	token, err := a.bearer(ctx)
	if err != nil {
		return err
	}
	state := "pending"
	switch strings.ToLower(status.State) {
	case "completed", "nochanges":
		state = "succeeded"
	case "failed", "rejected", "cancelled", "canceled":
		state = "failed"
	case "unknown":
		state = "error"
	}
	rawURL := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/commits/%s/statuses?api-version=%s",
		repo.orgBaseURL, url.PathEscape(repo.project), url.PathEscape(repositoryID),
		url.PathEscape(status.Commit), azureAPIVersion)
	_, err = doJSON(ctx, http.MethodPost, rawURL, token, a.headers(), map[string]any{
		"state":       state,
		"description": status.Description,
		"targetUrl":   status.TargetURL,
		"context": map[string]any{
			"name":  status.Context,
			"genre": "Terrakube",
		},
	}, nil)
	return err
}

func (b *bitbucket) commitStatus(context.Context, string, RunStatus) error {
	return ErrUnsupported
}
