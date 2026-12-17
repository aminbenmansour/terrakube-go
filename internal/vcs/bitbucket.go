package vcs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// bitbucket talks to Bitbucket Cloud's 2.0 API and, for discovery, to a
// Bitbucket Server / Data Center REST API through the configured apiUrl.
// Webhook registration and pull-request comments are Cloud-only, like
// upstream's BitBucketWebhookService.
type bitbucket struct {
	base       string
	token      string
	cloud      bool
	allowLocal bool
}

func newBitbucket(base string, connection Connection) (*bitbucket, error) {
	if strings.TrimSpace(connection.AccessToken) == "" {
		return nil, failed(http.StatusBadRequest,
			"This Bitbucket connection has no access token; connect it with OAuth or store a token")
	}
	// Both flavours are stored as BITBUCKET; upstream tells them apart by
	// api.bitbucket.org in apiUrl and treats everything else as Server.
	cloud := strings.Contains(base, "api.bitbucket.org")
	return &bitbucket{
		base: base, token: connection.AccessToken, cloud: cloud, allowLocal: connection.AllowLocal,
	}, nil
}

func (b *bitbucket) headers() http.Header { return http.Header{} }

func (b *bitbucket) groups(ctx context.Context) ([]Group, error) {
	if !b.cloud {
		var response struct {
			Values []struct {
				Key  string `json:"key"`
				Name string `json:"name"`
			} `json:"values"`
		}
		if _, err := getJSON(ctx, b.base+"/projects?limit=100", b.token, b.headers(), &response); err != nil {
			return nil, err
		}
		groups := make([]Group, 0, len(response.Values))
		for _, project := range response.Values {
			groups = append(groups, Group{ID: project.Key, Name: project.Name})
		}
		return groups, nil
	}
	var response struct {
		Values []struct {
			Slug string `json:"slug"`
			Name string `json:"name"`
		} `json:"values"`
	}
	if _, err := getJSON(ctx, b.base+"/workspaces?role=member&pagelen=100", b.token, b.headers(), &response); err != nil {
		return nil, err
	}
	groups := make([]Group, 0, len(response.Values))
	for _, workspace := range response.Values {
		groups = append(groups, Group{ID: workspace.Slug, Name: workspace.Name})
	}
	return groups, nil
}

func (b *bitbucket) repositories(ctx context.Context, group, search string, page int) (RepositoryPage, error) {
	if !b.cloud {
		query := url.Values{}
		query.Set("start", fmt.Sprint((max(page, 1)-1)*pageSize))
		query.Set("limit", fmt.Sprint(pageSize))
		if strings.TrimSpace(search) != "" {
			query.Set("name", search)
		}
		var response struct {
			Values []bitbucketServerRepo `json:"values"`
			Last   bool                  `json:"isLastPage"`
		}
		rawURL := fmt.Sprintf("%s/projects/%s/repos?%s", b.base, url.PathEscape(group), query.Encode())
		if _, err := getJSON(ctx, rawURL, b.token, b.headers(), &response); err != nil {
			return RepositoryPage{Items: []Repository{}, Page: page}, err
		}
		items := make([]Repository, 0, len(response.Values))
		for _, repo := range response.Values {
			items = append(items, repo.summary(group))
		}
		return RepositoryPage{Items: items, HasMore: !response.Last, Page: page}, nil
	}
	query := url.Values{}
	query.Set("pagelen", fmt.Sprint(pageSize))
	query.Set("page", fmt.Sprint(page))
	query.Set("sort", "name")
	if strings.TrimSpace(search) != "" {
		query.Set("q", `name~"`+strings.ReplaceAll(search, `"`, "")+`"`)
	}
	var response struct {
		Values []bitbucketCloudRepo `json:"values"`
		Next   string               `json:"next"`
	}
	rawURL := fmt.Sprintf("%s/repositories/%s?%s", b.base, url.PathEscape(group), query.Encode())
	if _, err := getJSON(ctx, rawURL, b.token, b.headers(), &response); err != nil {
		return RepositoryPage{Items: []Repository{}, Page: page}, err
	}
	items := make([]Repository, 0, len(response.Values))
	for _, repo := range response.Values {
		items = append(items, repo.summary(group))
	}
	return RepositoryPage{Items: items, HasMore: response.Next != "", Page: page}, nil
}

func (b *bitbucket) branches(ctx context.Context, repository string, page int) (BranchPage, error) {
	if !b.cloud {
		owner, repo, err := ownerAndRepo(repository, "Bitbucket")
		if err != nil {
			return BranchPage{Items: []Branch{}, Page: page}, err
		}
		rawURL := fmt.Sprintf("%s/projects/%s/repos/%s/branches?start=%d&limit=%d",
			b.base, url.PathEscape(owner), url.PathEscape(repo), (max(page, 1)-1)*branchesPerPage, branchesPerPage)
		var response struct {
			Values []struct {
				DisplayID string `json:"displayId"`
			} `json:"values"`
			Last bool `json:"isLastPage"`
		}
		if _, err := getJSON(ctx, rawURL, b.token, b.headers(), &response); err != nil {
			return BranchPage{Items: []Branch{}, Page: page}, err
		}
		items := make([]Branch, 0, len(response.Values))
		for _, branch := range response.Values {
			items = append(items, Branch{Name: branch.DisplayID})
		}
		return BranchPage{Items: items, HasMore: !response.Last, Page: page}, nil
	}
	rawURL := fmt.Sprintf("%s/repositories/%s/refs/branches?pagelen=%d&page=%d",
		b.base, url.PathEscape(strings.Trim(strings.TrimSpace(repository), "/")), branchesPerPage, page)
	var response struct {
		Values []struct {
			Name string `json:"name"`
		} `json:"values"`
		Next string `json:"next"`
	}
	if _, err := getJSON(ctx, rawURL, b.token, b.headers(), &response); err != nil {
		return BranchPage{Items: []Branch{}, Page: page}, err
	}
	items := make([]Branch, 0, len(response.Values))
	for _, branch := range response.Values {
		items = append(items, Branch{Name: branch.Name})
	}
	return BranchPage{Items: items, HasMore: response.Next != "", Page: page}, nil
}

func (b *bitbucket) test(ctx context.Context) (string, error) {
	if !b.cloud {
		if _, err := getJSON(ctx, b.base+"/projects?limit=1", b.token, b.headers(), nil); err != nil {
			return "", err
		}
		return "Connected to Bitbucket Server", nil
	}
	var me struct {
		DisplayName string `json:"display_name"`
		Username    string `json:"username"`
	}
	if _, err := getJSON(ctx, b.base+"/user", b.token, b.headers(), &me); err != nil {
		return "", err
	}
	name := me.DisplayName
	if name == "" {
		name = me.Username
	}
	return "Connected as " + name, nil
}

func (b *bitbucket) syncWebhook(ctx context.Context, spec WebhookSpec, remoteID string) (string, error) {
	if !b.cloud {
		return "", failed(http.StatusUnprocessableEntity,
			"Bitbucket Server webhook registration is not supported; register the hook by hand or use Bitbucket Cloud")
	}
	owner, repo, err := ownerAndRepo(spec.SourceURL, "Bitbucket")
	if err != nil {
		return "", err
	}
	rawURL := fmt.Sprintf("%s/repositories/%s/%s/hooks", b.base, url.PathEscape(owner), url.PathEscape(repo))
	method := http.MethodPost
	if remoteID != "" {
		method = http.MethodPut
		rawURL += "/" + url.PathEscape(remoteID)
	}
	body := map[string]any{
		"description": "Terrakube",
		"url":         spec.CallbackURL,
		"active":      true,
		"events":      bitbucketEvents(spec),
		"secret":      spec.Secret,
	}
	var response struct {
		UUID string `json:"uuid"`
	}
	if _, err := doJSON(ctx, method, rawURL, b.token, b.headers(), body, &response); err != nil {
		return "", err
	}
	if remoteID != "" {
		return remoteID, nil
	}
	if response.UUID == "" {
		return "", failed(http.StatusBadGateway, "The VCS provider did not return the new webhook id")
	}
	return response.UUID, nil
}

// bitbucketEvents maps the configured triggers to Bitbucket's event keys. Tag
// pushes arrive through repo:push, so a release trigger adds nothing new.
func bitbucketEvents(spec WebhookSpec) []string {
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
			add("repo:push")
		case "PULL_REQUEST":
			add("pullrequest:created")
			add("pullrequest:updated")
		}
	}
	if spec.PullRequestWorkflow {
		add("pullrequest:comment_created")
	}
	if len(events) == 0 {
		add("repo:push")
	}
	return events
}

func (b *bitbucket) removeWebhook(ctx context.Context, sourceURL, remoteID string) error {
	owner, repo, err := ownerAndRepo(sourceURL, "Bitbucket")
	if err != nil {
		return err
	}
	rawURL := fmt.Sprintf("%s/repositories/%s/%s/hooks/%s", b.base,
		url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(remoteID))
	if _, err := doJSON(ctx, http.MethodDelete, rawURL, b.token, b.headers(), nil, nil); err != nil {
		if providerErr, ok := err.(*Error); ok && providerErr.Status == http.StatusNotFound {
			return nil
		}
		return err
	}
	return nil
}

func (b *bitbucket) pullRequest(ctx context.Context, sourceURL string, number int) (PullRequestInfo, error) {
	owner, repo, err := ownerAndRepo(sourceURL, "Bitbucket")
	if err != nil {
		return PullRequestInfo{}, err
	}
	rawURL := fmt.Sprintf("%s/repositories/%s/%s/pullrequests/%d", b.base,
		url.PathEscape(owner), url.PathEscape(repo), number)
	var pull struct {
		Source struct {
			Branch struct {
				Name string `json:"name"`
			} `json:"branch"`
			Commit struct {
				Hash string `json:"hash"`
			} `json:"commit"`
		} `json:"source"`
		Destination struct {
			Branch struct {
				Name string `json:"name"`
			} `json:"branch"`
		} `json:"destination"`
		Links struct {
			Diff struct {
				Href string `json:"href"`
			} `json:"diff"`
		} `json:"links"`
	}
	if _, err := getJSON(ctx, rawURL, b.token, b.headers(), &pull); err != nil {
		return PullRequestInfo{}, err
	}
	info := PullRequestInfo{
		Branch:     pull.Source.Branch.Name,
		BaseBranch: pull.Destination.Branch.Name,
		Commit:     pull.Source.Commit.Hash,
	}
	if pull.Links.Diff.Href != "" {
		info.Files, _ = b.diffFiles(ctx, pull.Links.Diff.Href)
	}
	return info, nil
}

func (b *bitbucket) postComment(ctx context.Context, sourceURL string, number int, body string) (string, error) {
	owner, repo, err := ownerAndRepo(sourceURL, "Bitbucket")
	if err != nil {
		return "", err
	}
	rawURL := fmt.Sprintf("%s/repositories/%s/%s/pullrequests/%d/comments", b.base,
		url.PathEscape(owner), url.PathEscape(repo), number)
	var response struct {
		ID json.Number `json:"id"`
	}
	if _, err := doJSON(ctx, http.MethodPost, rawURL, b.token, b.headers(),
		map[string]any{"content": map[string]any{"raw": body}}, &response); err != nil {
		return "", err
	}
	if response.ID == "" {
		return "", failed(http.StatusBadGateway, "The VCS provider did not return the new comment id")
	}
	return response.ID.String(), nil
}

func (b *bitbucket) updateComment(ctx context.Context, sourceURL string, number int, commentID, body string) error {
	owner, repo, err := ownerAndRepo(sourceURL, "Bitbucket")
	if err != nil {
		return err
	}
	rawURL := fmt.Sprintf("%s/repositories/%s/%s/pullrequests/%d/comments/%s", b.base,
		url.PathEscape(owner), url.PathEscape(repo), number, url.PathEscape(commentID))
	_, err = doJSON(ctx, http.MethodPut, rawURL, b.token, b.headers(),
		map[string]any{"content": map[string]any{"raw": body}}, nil)
	return err
}

// Bitbucket Cloud has no comment-reaction API; upstream ignores reactions.
func (b *bitbucket) reactComment(context.Context, string, int, string, string) error {
	return nil
}

// DiffFiles reads the changed files of a Bitbucket diff URL carried by a
// webhook payload. Only a URL on the connection's own API host is followed, so
// a signed payload cannot make the API call an arbitrary address.
func DiffFiles(ctx context.Context, connection Connection, diffURL string) []string {
	provider, err := providerFor(connection)
	if err != nil {
		return nil
	}
	client, ok := provider.(*bitbucket)
	if !ok {
		return nil
	}
	files, _ := client.diffFiles(ctx, diffURL)
	return files
}

func (b *bitbucket) diffFiles(ctx context.Context, diffURL string) ([]string, error) {
	parsed, err := url.Parse(strings.TrimSpace(diffURL))
	if err != nil || parsed.Hostname() == "" {
		return nil, failed(http.StatusUnprocessableEntity, "The diff URL is not a valid URL")
	}
	base, err := url.Parse(b.base)
	if err != nil || !strings.EqualFold(parsed.Host, base.Host) {
		return nil, failed(http.StatusUnprocessableEntity, "The diff URL is not on the provider host")
	}
	if err := validateEndpoint(diffURL, b.allowLocal); err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, diffURL, nil)
	if err != nil {
		return nil, failed(http.StatusBadGateway, "The diff URL is invalid: %v", err)
	}
	request.Header.Set("Authorization", "Bearer "+b.token)
	response, err := providerClient.Do(request)
	if err != nil {
		return nil, failed(http.StatusBadGateway, "Could not reach the VCS provider: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, maxBody))
		return nil, providerError(response.StatusCode, body)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxBody))
	if err != nil {
		return nil, failed(http.StatusBadGateway, "Could not read the diff: %v", err)
	}
	return diffPaths(string(data)), nil
}

// diffPaths extracts the target path of every "diff --git a/x b/x" header,
// which is how upstream reads a Bitbucket diff.
func diffPaths(diff string) []string {
	var files []string
	for _, line := range strings.Split(diff, "\n") {
		if !strings.HasPrefix(line, "diff --git ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		path := strings.TrimPrefix(fields[3], "b/")
		if path != "" && path != "/dev/null" {
			files = append(files, path)
		}
	}
	return files
}

type bitbucketCloudRepo struct {
	Name       string `json:"name"`
	FullName   string `json:"full_name"`
	IsPrivate  bool   `json:"is_private"`
	MainBranch *struct {
		Name string `json:"name"`
	} `json:"mainbranch"`
	Links struct {
		Clone []struct {
			Name string `json:"name"`
			Href string `json:"href"`
		} `json:"clone"`
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
	} `json:"links"`
}

func (r bitbucketCloudRepo) summary(group string) Repository {
	cloneURL := r.Links.HTML.Href + ".git"
	for _, link := range r.Links.Clone {
		if link.Name == "https" && link.Href != "" {
			cloneURL = link.Href
			break
		}
	}
	var branch *string
	if r.MainBranch != nil {
		branch = optional(r.MainBranch.Name)
	}
	return Repository{
		Name: r.Name, FullName: r.FullName, Group: group, URL: cloneURL,
		PrivateRepo: r.IsPrivate, DefaultBranch: branch,
	}
}

type bitbucketServerRepo struct {
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Links struct {
		Clone []struct {
			Name string `json:"name"`
			Href string `json:"href"`
		} `json:"clone"`
	} `json:"links"`
}

func (r bitbucketServerRepo) summary(group string) Repository {
	cloneURL := ""
	for _, link := range r.Links.Clone {
		if strings.EqualFold(link.Name, "http") || strings.EqualFold(link.Name, "https") {
			cloneURL = link.Href
			break
		}
	}
	return Repository{
		Name: r.Name, FullName: group + "/" + r.Slug, Group: group, URL: cloneURL,
		PrivateRepo: true,
	}
}
