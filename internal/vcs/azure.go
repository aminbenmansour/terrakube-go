package vcs

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// apiVersion is the Azure DevOps REST API version upstream pins.
const azureAPIVersion = "7.0"

// azure talks to Azure DevOps Services. OAuth/PAT connections use their stored
// token; AZURE_SP_MI connections mint one from Azure's default credential chain
// on every provider call, as upstream's AzDevOpsTokenService does. Service hooks
// replace repository webhooks, and one Terrakube webhook maps to one
// subscription per event type, so the remote id is the comma-separated list of
// their ids.
type azure struct {
	base            string
	token           string
	managedIdentity bool
}

func newAzure(base string, connection Connection) (*azure, error) {
	if connection.Type == TypeAzureSPMI {
		return &azure{base: base, managedIdentity: true}, nil
	}
	if strings.TrimSpace(connection.AccessToken) == "" {
		return nil, failed(http.StatusBadRequest,
			"This Azure DevOps connection has no access token; connect it with OAuth or store a token")
	}
	return &azure{base: base, token: connection.AccessToken}, nil
}

func (a *azure) bearer(ctx context.Context) (string, error) {
	if !a.managedIdentity {
		return a.token, nil
	}
	token, err := AzureManagedIdentityToken(ctx)
	if err != nil {
		return "", failed(http.StatusBadGateway, "Could not acquire an Azure managed identity token: %v", err)
	}
	return token, nil
}

func (a *azure) headers() http.Header { return http.Header{} }

// profileBase is the host that serves profile and account discovery. Only the
// public service has a separate host; a self-hosted base serves them itself.
func (a *azure) profileBase() string {
	if strings.Contains(strings.ToLower(a.base), "dev.azure.com") {
		return "https://app.vssps.visualstudio.com"
	}
	return a.base
}

func (a *azure) groups(ctx context.Context) ([]Group, error) {
	token, err := a.bearer(ctx)
	if err != nil {
		return nil, err
	}
	var profile struct {
		ID          string `json:"id"`
		DisplayName string `json:"displayName"`
	}
	if _, err := getJSON(ctx, a.profileBase()+"/_apis/profile/profiles/me?api-version=6.0",
		token, a.headers(), &profile); err != nil {
		return nil, err
	}
	if profile.ID == "" {
		return []Group{}, nil
	}
	var accounts struct {
		Value []struct {
			AccountName string `json:"accountName"`
		} `json:"value"`
	}
	if _, err := getJSON(ctx, a.profileBase()+"/_apis/accounts?memberId="+url.QueryEscape(profile.ID)+
		"&api-version=6.0", token, a.headers(), &accounts); err != nil {
		return nil, err
	}
	groups := make([]Group, 0, len(accounts.Value))
	for _, account := range accounts.Value {
		if account.AccountName != "" {
			groups = append(groups, Group{ID: account.AccountName, Name: account.AccountName})
		}
	}
	return groups, nil
}

func (a *azure) repositories(ctx context.Context, group, search string, page int) (RepositoryPage, error) {
	token, err := a.bearer(ctx)
	if err != nil {
		return RepositoryPage{Items: []Repository{}, Page: page}, err
	}
	var response struct {
		Value []struct {
			Name          string `json:"name"`
			RemoteURL     string `json:"remoteUrl"`
			DefaultBranch string `json:"defaultBranch"`
			Project       struct {
				Name string `json:"name"`
			} `json:"project"`
		} `json:"value"`
	}
	rawURL := fmt.Sprintf("%s/%s/_apis/git/repositories?api-version=%s",
		a.base, url.PathEscape(group), azureAPIVersion)
	if _, err := getJSON(ctx, rawURL, token, a.headers(), &response); err != nil {
		return RepositoryPage{Items: []Repository{}, Page: page}, err
	}
	// Azure has no server-side search or paging; both run over the full list,
	// which is also what upstream's discovery service does.
	needle := strings.ToLower(strings.TrimSpace(search))
	matches := make([]Repository, 0, len(response.Value))
	for _, repo := range response.Value {
		if needle != "" && !strings.Contains(strings.ToLower(repo.Name), needle) {
			continue
		}
		matches = append(matches, Repository{
			Name:          repo.Name,
			FullName:      group + "/" + repo.Project.Name + "/" + repo.Name,
			Group:         group,
			URL:           repo.RemoteURL,
			PrivateRepo:   true,
			DefaultBranch: optional(strings.TrimPrefix(repo.DefaultBranch, "refs/heads/")),
		})
	}
	from := (max(page, 1) - 1) * pageSize
	if from > len(matches) {
		from = len(matches)
	}
	to := from + pageSize
	if to > len(matches) {
		to = len(matches)
	}
	return RepositoryPage{Items: matches[from:to], HasMore: to < len(matches), Page: page}, nil
}

func (a *azure) branches(ctx context.Context, repository string, page int) (BranchPage, error) {
	org, project, name, err := azureRepositoryName(repository)
	if err != nil {
		return BranchPage{Items: []Branch{}, Page: page}, err
	}
	token, err := a.bearer(ctx)
	if err != nil {
		return BranchPage{Items: []Branch{}, Page: page}, err
	}
	var response struct {
		Value []struct {
			Name     string `json:"name"`
			ObjectID string `json:"objectId"`
		} `json:"value"`
	}
	rawURL := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/refs?filter=heads/&api-version=%s",
		a.base, strings.Join([]string{url.PathEscape(org), url.PathEscape(project)}, "/"),
		url.PathEscape(name), azureAPIVersion)
	if _, err := getJSON(ctx, rawURL, token, a.headers(), &response); err != nil {
		return BranchPage{Items: []Branch{}, Page: page}, err
	}
	branches := make([]Branch, 0, len(response.Value))
	for _, ref := range response.Value {
		name := strings.TrimPrefix(ref.Name, "refs/heads/")
		if name != "" {
			branches = append(branches, Branch{Name: name})
		}
	}
	from := (max(page, 1) - 1) * branchesPerPage
	if from > len(branches) {
		from = len(branches)
	}
	to := from + branchesPerPage
	if to > len(branches) {
		to = len(branches)
	}
	return BranchPage{Items: branches[from:to], HasMore: to < len(branches), Page: page}, nil
}

func (a *azure) test(ctx context.Context) (string, error) {
	token, err := a.bearer(ctx)
	if err != nil {
		return "", err
	}
	var profile struct {
		DisplayName string `json:"displayName"`
		Email       string `json:"emailAddress"`
	}
	if _, err := getJSON(ctx, a.profileBase()+"/_apis/profile/profiles/me?api-version=6.0",
		token, a.headers(), &profile); err != nil {
		return "", err
	}
	name := profile.DisplayName
	if name == "" {
		name = profile.Email
	}
	return "Connected as " + name, nil
}

func (a *azure) syncWebhook(ctx context.Context, spec WebhookSpec, remoteID string) (string, error) {
	repo, err := parseAzureSource(spec.SourceURL)
	if err != nil {
		return "", err
	}
	repositoryID, projectID, err := a.resolveRepository(ctx, repo)
	if err != nil {
		return "", err
	}
	// Azure cannot change a subscription's event set, so an update recreates
	// them, as upstream does.
	if remoteID != "" {
		if err := a.removeWebhook(ctx, spec.SourceURL, remoteID); err != nil {
			return "", err
		}
	}
	var ids []string
	for _, eventType := range azureEventTypes(spec) {
		id, err := a.createSubscription(ctx, repo, eventType, repositoryID, projectID,
			spec.CallbackURL, spec.Secret)
		if err != nil {
			return "", err
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return "", failed(http.StatusUnprocessableEntity,
			"The webhook has no trigger that Azure DevOps can subscribe to")
	}
	return strings.Join(ids, ","), nil
}

// azureEventTypes maps the configured triggers to service-hook event types.
// A tag push arrives through git.push, so RELEASE adds nothing new.
func azureEventTypes(spec WebhookSpec) []string {
	seen := map[string]bool{}
	var events []string
	add := func(name string) {
		if !seen[name] {
			seen[name] = true
			events = append(events, name)
		}
	}
	for _, event := range spec.Events {
		switch strings.ToUpper(event) {
		case "PUSH", "RELEASE":
			add("git.push")
		case "PULL_REQUEST":
			add("git.pullrequest.created")
			add("git.pullrequest.updated")
		}
	}
	if spec.PullRequestWorkflow {
		add("ms.vss-code.git-pullrequest-comment-event")
	}
	return events
}

func (a *azure) createSubscription(ctx context.Context, repo *azureRepo, eventType, repositoryID, projectID, callbackURL, secret string) (string, error) {
	token, err := a.bearer(ctx)
	if err != nil {
		return "", err
	}
	body := map[string]any{
		"publisherId":      "tfs",
		"eventType":        eventType,
		"resourceVersion":  "1.0",
		"consumerId":       "webHooks",
		"consumerActionId": "httpRequest",
		"publisherInputs": map[string]any{
			"projectId":  projectID,
			"repository": repositoryID,
		},
		"consumerInputs": map[string]any{
			"url":                    callbackURL,
			"resourceDetailsToSend":  "all",
			"detailedMessagesToSend": "all",
			"messagesToSend":         "all",
			"acceptUntrustedCerts":   "true",
			"httpHeaders":            "X-Terrakube-Token:" + secret,
		},
	}
	rawURL := repo.orgBaseURL + "/_apis/hooks/subscriptions?api-version=7.1"
	var response struct {
		ID string `json:"id"`
	}
	if _, err := doJSON(ctx, http.MethodPost, rawURL, token, a.headers(), body, &response); err != nil {
		return "", err
	}
	if response.ID == "" {
		return "", failed(http.StatusBadGateway, "The VCS provider did not return the new subscription id")
	}
	return response.ID, nil
}

func (a *azure) removeWebhook(ctx context.Context, sourceURL, remoteID string) error {
	repo, err := parseAzureSource(sourceURL)
	if err != nil {
		return err
	}
	token, err := a.bearer(ctx)
	if err != nil {
		return err
	}
	for _, id := range strings.Split(remoteID, ",") {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		rawURL := fmt.Sprintf("%s/_apis/hooks/subscriptions/%s?api-version=7.1",
			repo.orgBaseURL, url.PathEscape(id))
		if _, err := doJSON(ctx, http.MethodDelete, rawURL, token, a.headers(), nil, nil); err != nil {
			if providerErr, ok := err.(*Error); ok && providerErr.Status == http.StatusNotFound {
				continue
			}
			return err
		}
	}
	return nil
}

func (a *azure) pullRequest(ctx context.Context, sourceURL string, number int) (PullRequestInfo, error) {
	repo, err := parseAzureSource(sourceURL)
	if err != nil {
		return PullRequestInfo{}, err
	}
	repositoryID, _, err := a.resolveRepository(ctx, repo)
	if err != nil {
		return PullRequestInfo{}, err
	}
	token, err := a.bearer(ctx)
	if err != nil {
		return PullRequestInfo{}, err
	}
	rawURL := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/pullRequests/%d?api-version=%s",
		repo.orgBaseURL, url.PathEscape(repo.project), url.PathEscape(repositoryID), number, azureAPIVersion)
	var pull struct {
		SourceRefName         string `json:"sourceRefName"`
		TargetRefName         string `json:"targetRefName"`
		LastMergeSourceCommit struct {
			CommitID string `json:"commitId"`
		} `json:"lastMergeSourceCommit"`
	}
	if _, err := getJSON(ctx, rawURL, token, a.headers(), &pull); err != nil {
		return PullRequestInfo{}, err
	}
	// File changes are read from the latest iteration so path filters work on
	// pull-request triggers, whose payload omits them.
	info := PullRequestInfo{
		Branch:     azureBranch(pull.SourceRefName),
		BaseBranch: azureBranch(pull.TargetRefName),
		Commit:     pull.LastMergeSourceCommit.CommitID,
	}
	info.Files = a.pullRequestFiles(ctx, repo, repositoryID, number, token)
	return info, nil
}

// pullRequestFiles pages the latest iteration's changes. Azure echoes the next
// page in the body; both values are zero once there are no more pages.
func (a *azure) pullRequestFiles(ctx context.Context, repo *azureRepo, repositoryID string, number int, token string) []string {
	iterationsURL := fmt.Sprintf("%s/%s/_apis/git/repositories/%s/pullRequests/%d/iterations?api-version=%s",
		repo.orgBaseURL, url.PathEscape(repo.project), url.PathEscape(repositoryID), number, azureAPIVersion)
	var iterations struct {
		Value []struct {
			ID int `json:"id"`
		} `json:"value"`
	}
	if _, err := getJSON(ctx, iterationsURL, token, a.headers(), &iterations); err != nil {
		return nil
	}
	latest := -1
	for _, iteration := range iterations.Value {
		if iteration.ID > latest {
			latest = iteration.ID
		}
	}
	if latest < 0 {
		return nil
	}

	var files []string
	top, skip := 100, 0
	for page := 0; page < 100; page++ {
		changesURL := fmt.Sprintf(
			"%s/%s/_apis/git/repositories/%s/pullRequests/%d/iterations/%d/changes?$top=%d&$skip=%d&api-version=%s",
			repo.orgBaseURL, url.PathEscape(repo.project), url.PathEscape(repositoryID), number, latest,
			top, skip, azureAPIVersion)
		var changes struct {
			ChangeEntries []struct {
				Item struct {
					Path          string `json:"path"`
					IsFolder      bool   `json:"isFolder"`
					GitObjectType string `json:"gitObjectType"`
				} `json:"item"`
			} `json:"changeEntries"`
			NextTop  int `json:"nextTop"`
			NextSkip int `json:"nextSkip"`
		}
		if _, err := getJSON(ctx, changesURL, token, a.headers(), &changes); err != nil {
			break
		}
		for _, change := range changes.ChangeEntries {
			if change.Item.IsFolder || change.Item.GitObjectType == "tree" || change.Item.Path == "" {
				continue
			}
			files = append(files, strings.TrimPrefix(change.Item.Path, "/"))
		}
		if changes.NextTop == 0 && changes.NextSkip == 0 {
			break
		}
		top, skip = changes.NextTop, changes.NextSkip
	}
	return files
}

// postComment and updateComment stay unsupported, as upstream's Azure DevOps
// service never posts pull-request comments.
func (a *azure) postComment(context.Context, string, int, string) (string, error) {
	return "", failed(http.StatusUnprocessableEntity,
		"Azure DevOps pull-request comments are not supported")
}

func (a *azure) updateComment(context.Context, string, int, string, string) error {
	return failed(http.StatusUnprocessableEntity,
		"Azure DevOps pull-request comments are not supported")
}

// Upstream's acknowledgeReceipt/acknowledgeCompletion ignore Azure DevOps.
func (a *azure) reactComment(context.Context, string, int, string, string) error {
	return nil
}

func (a *azure) resolveRepository(ctx context.Context, repo *azureRepo) (string, string, error) {
	token, err := a.bearer(ctx)
	if err != nil {
		return "", "", err
	}
	rawURL := fmt.Sprintf("%s/%s/_apis/git/repositories/%s?api-version=%s",
		repo.orgBaseURL, url.PathEscape(repo.project), url.PathEscape(repo.repository), azureAPIVersion)
	var response struct {
		ID      string `json:"id"`
		Project struct {
			ID string `json:"id"`
		} `json:"project"`
	}
	if _, err := getJSON(ctx, rawURL, token, a.headers(), &response); err != nil {
		return "", "", err
	}
	if response.ID == "" {
		return "", "", failed(http.StatusBadGateway,
			"Azure DevOps did not return the repository id for %s", repo.orgBaseURL)
	}
	return response.ID, response.Project.ID, nil
}

// azureRepo is the org base URL, project and repository parsed from a clone
// URL, matching upstream's parseSource.
type azureRepo struct {
	orgBaseURL string
	project    string
	repository string
}

func parseAzureSource(source string) (*azureRepo, error) {
	parsed, err := url.Parse(strings.TrimSpace(source))
	if err != nil || parsed.Host == "" {
		return nil, failed(http.StatusUnprocessableEntity,
			"The workspace source URL is not an Azure DevOps repository")
	}
	var segments []string
	for _, segment := range strings.Split(strings.TrimSuffix(parsed.Path, ".git"), "/") {
		if segment != "" && segment != "_git" {
			segments = append(segments, segment)
		}
	}
	base := parsed.Scheme + "://" + parsed.Host
	if strings.HasSuffix(parsed.Hostname(), "visualstudio.com") {
		if len(segments) < 2 {
			return nil, failed(http.StatusUnprocessableEntity,
				"The workspace source URL does not name an Azure DevOps repository")
		}
		return &azureRepo{orgBaseURL: base, project: segments[0], repository: segments[len(segments)-1]}, nil
	}
	if len(segments) < 3 {
		return nil, failed(http.StatusUnprocessableEntity,
			"The workspace source URL does not name an Azure DevOps repository (expected https://dev.azure.com/organization/project/_git/repository)")
	}
	return &azureRepo{
		orgBaseURL: base + "/" + segments[0],
		project:    segments[1],
		repository: segments[len(segments)-1],
	}, nil
}

// azureRepositoryName splits the discovery full name org/project/repository.
func azureRepositoryName(fullName string) (string, string, string, error) {
	parts := strings.Split(strings.Trim(fullName, "/"), "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", failed(http.StatusUnprocessableEntity,
			"An Azure DevOps repository is named organization/project/repository")
	}
	return parts[0], parts[1], parts[2], nil
}

// azureBranch strips the full ref prefix Azure sends.
func azureBranch(ref string) string {
	return strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "refs/tags/")
}
