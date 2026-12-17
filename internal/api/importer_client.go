package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	importerMaxRateLimitAttempts = 3
	importerMaxMetadataBytes     = 16 << 20
	importerMaxStateBytes        = 512 << 20
)

type importerRateLimitError struct {
	retryAfter string
}

func (e *importerRateLimitError) Error() string { return importerRateLimitMessage }

type importerHTTPError struct {
	StatusCode int
	Status     string
	URL        string
	Body       string
}

func (e *importerHTTPError) Error() string {
	if e.Body != "" {
		return fmt.Sprintf("%s from %s: %s", e.Status, e.URL, e.Body)
	}
	return fmt.Sprintf("%s from %s", e.Status, e.URL)
}

type tfcClient struct {
	handler    *importerHandler
	apiURL     string
	token      string
	httpClient *http.Client
}

func (h *importerHandler) newTFCClient(apiURL, token string) *tfcClient {
	return &tfcClient{handler: h, apiURL: apiURL, token: token, httpClient: h.outboundHTTPClient()}
}

func (c *tfcClient) endpoint(segments []string, page int) (string, error) {
	base, err := url.Parse(c.apiURL)
	if err != nil {
		return "", err
	}
	escaped := strings.TrimRight(base.EscapedPath(), "/")
	var b strings.Builder
	b.WriteString(escaped)
	for _, segment := range segments {
		b.WriteByte('/')
		b.WriteString(url.PathEscape(segment))
	}
	base.RawPath = b.String()
	decoded, err := url.PathUnescape(b.String())
	if err != nil {
		return "", err
	}
	base.Path = decoded
	if page > 0 {
		base.RawQuery = "page%5Bsize%5D=50&page%5Bnumber%5D=" + strconv.Itoa(page)
	} else {
		base.RawQuery = ""
	}
	return base.String(), nil
}

func (c *tfcClient) request(ctx context.Context, method, target string, withContentType bool) (*http.Response, error) {
	for attempt := 1; attempt <= importerMaxRateLimitAttempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, target, nil)
		if err != nil {
			return nil, err
		}
		if c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}
		if withContentType {
			req.Header.Set("Content-Type", "application/vnd.api+json")
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			retryAfter := resp.Header.Get("Retry-After")
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			if attempt == importerMaxRateLimitAttempts {
				return nil, &importerRateLimitError{retryAfter: retryAfter}
			}
			if err := c.handler.sleepContext(ctx, importerRetryDelay(retryAfter, attempt)); err != nil {
				return nil, err
			}
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			return nil, &importerHTTPError{
				StatusCode: resp.StatusCode,
				Status:     resp.Status,
				URL:        target,
				Body:       strings.TrimSpace(string(body)),
			}
		}
		return resp, nil
	}
	return nil, errors.New("Terraform Cloud request retry loop completed without a response")
}

func importerRetryDelay(retryAfter string, attempt int) time.Duration {
	if trimmed := strings.TrimSpace(retryAfter); trimmed != "" {
		if seconds, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
			if seconds < 0 {
				seconds = 0
			}
			return time.Duration(seconds) * time.Second
		}
	}
	delay := time.Second * time.Duration(1<<(attempt-1))
	if delay > 5*time.Second {
		delay = 5 * time.Second
	}
	return delay
}

func (c *tfcClient) getJSON(ctx context.Context, segments []string, page int, out any) error {
	target, err := c.endpoint(segments, page)
	if err != nil {
		return err
	}
	resp, err := c.request(ctx, http.MethodGet, target, true)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, importerMaxMetadataBytes+1))
	if err != nil {
		return err
	}
	if len(body) > importerMaxMetadataBytes {
		return errors.New("Terraform Cloud response is too large")
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return err
	}
	return nil
}

func (c *tfcClient) downloadState(ctx context.Context, rawURL string) (string, error) {
	if err := c.handler.validateOutboundURL(ctx, rawURL); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return "", &importerRateLimitError{retryAfter: resp.Header.Get("Retry-After")}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", &importerHTTPError{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			URL:        rawURL,
			Body:       strings.TrimSpace(string(body)),
		}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, importerMaxStateBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > importerMaxStateBytes {
		return "", errors.New("state file is too large")
	}
	return normalizeStateText(string(data)), nil
}

// normalizeStateText matches upstream's BufferedReader line joining: line
// endings become \n and a single trailing newline is dropped.
func normalizeStateText(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	value = strings.TrimSuffix(value, "\n")
	return value
}

type tfcPagination struct {
	CurrentPage int  `json:"current-page"`
	PrevPage    *int `json:"prev-page"`
	NextPage    *int `json:"next-page"`
	TotalPages  int  `json:"total-pages"`
	TotalCount  int  `json:"total-count"`
}

type tfcMeta struct {
	Pagination *tfcPagination `json:"pagination"`
}

type tfcVcsRepo struct {
	Identifier        *string `json:"identifier"`
	ServiceProvider   *string `json:"service-provider"`
	RepositoryHTTPURL *string `json:"repository-http-url"`
	Branch            *string `json:"branch"`
}

type tfcWorkspaceAttributes struct {
	Name             *string     `json:"name"`
	Description      *string     `json:"description"`
	WorkingDirectory *string     `json:"working-directory"`
	VcsRepo          *tfcVcsRepo `json:"vcs-repo"`
	TerraformVersion *string     `json:"terraform-version"`
	ExecutionMode    *string     `json:"execution-mode"`
}

type tfcWorkspaceData struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`
	Attributes tfcWorkspaceAttributes `json:"attributes"`
}

type tfcWorkspaceListResponse struct {
	Data []*tfcWorkspaceData `json:"data"`
	Meta *tfcMeta            `json:"meta"`
}

func (c *tfcClient) listWorkspaces(ctx context.Context, organization string) ([]*tfcWorkspaceData, error) {
	all := make([]*tfcWorkspaceData, 0)
	page := 1
	for {
		var response tfcWorkspaceListResponse
		if err := c.getJSON(ctx, []string{"organizations", organization, "workspaces"}, page, &response); err != nil {
			return nil, err
		}
		if response.Data == nil {
			break
		}
		all = append(all, response.Data...)
		if response.Meta == nil || response.Meta.Pagination == nil || response.Meta.Pagination.NextPage == nil {
			break
		}
		page = *response.Meta.Pagination.NextPage
	}
	return all, nil
}

type tfcVarsetData struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Attributes *struct {
		Name *string `json:"name"`
	} `json:"attributes"`
}

type tfcVarsetListResponse struct {
	Data []*tfcVarsetData `json:"data"`
	Meta *tfcMeta         `json:"meta"`
}

type importerVarsetSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (c *tfcClient) listWorkspaceVarsets(ctx context.Context, workspaceID string) ([]importerVarsetSummary, error) {
	all := make([]importerVarsetSummary, 0)
	page := 1
	for {
		var response tfcVarsetListResponse
		if err := c.getJSON(ctx, []string{"workspaces", workspaceID, "varsets"}, page, &response); err != nil {
			return nil, err
		}
		if response.Data == nil {
			break
		}
		for _, varset := range response.Data {
			if varset == nil || varset.Attributes == nil {
				continue
			}
			name := derefString(varset.Attributes.Name)
			if strings.TrimSpace(name) == "" {
				if strings.TrimSpace(varset.ID) != "" {
					name = "Unnamed variable collection (" + varset.ID + ")"
				} else {
					name = "Unnamed variable collection"
				}
			}
			all = append(all, importerVarsetSummary{ID: varset.ID, Name: name})
		}
		if response.Meta == nil || response.Meta.Pagination == nil || response.Meta.Pagination.NextPage == nil {
			break
		}
		page = *response.Meta.Pagination.NextPage
	}
	return all, nil
}

type tfcVariableAttributes struct {
	Key         *string `json:"key"`
	Value       *string `json:"value"`
	Description *string `json:"description"`
	Sensitive   bool    `json:"sensitive"`
	Category    *string `json:"category"`
	Hcl         bool    `json:"hcl"`
}

type tfcVariableData struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`
	Attributes *tfcVariableAttributes `json:"attributes"`
}

type tfcVariableResponse struct {
	Data []*tfcVariableData `json:"data"`
}

type importerSensitiveVariablePreview struct {
	ID          string  `json:"id"`
	Key         *string `json:"key"`
	Description *string `json:"description"`
	Category    *string `json:"category"`
	Hcl         bool    `json:"hcl"`
}

func (c *tfcClient) getVariables(ctx context.Context, workspaceID string) ([]*tfcVariableData, error) {
	var response tfcVariableResponse
	if err := c.getJSON(ctx, []string{"workspaces", workspaceID, "vars"}, 0, &response); err != nil {
		return nil, err
	}
	return response.Data, nil
}

func (c *tfcClient) listSensitiveVariables(ctx context.Context, workspaceID string) ([]importerSensitiveVariablePreview, error) {
	variables, err := c.getVariables(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	previews := make([]importerSensitiveVariablePreview, 0)
	for _, variable := range variables {
		if variable == nil || variable.Attributes == nil || !variable.Attributes.Sensitive {
			continue
		}
		attrs := variable.Attributes
		previews = append(previews, importerSensitiveVariablePreview{
			ID:          variable.ID,
			Key:         attrs.Key,
			Description: attrs.Description,
			Category:    attrs.Category,
			Hcl:         attrs.Hcl,
		})
	}
	return previews, nil
}

type tfcTagResponse struct {
	Data []*struct {
		ID         string `json:"id"`
		Type       string `json:"type"`
		Attributes *struct {
			Name *string `json:"name"`
		} `json:"attributes"`
	} `json:"data"`
}

func (c *tfcClient) getTags(ctx context.Context, workspaceID string) ([]string, error) {
	var response tfcTagResponse
	if err := c.getJSON(ctx, []string{"workspaces", workspaceID, "relationships", "tags"}, 0, &response); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(response.Data))
	for _, tag := range response.Data {
		if tag == nil || tag.Attributes == nil {
			continue
		}
		names = append(names, derefString(tag.Attributes.Name))
	}
	return names, nil
}

type tfcStateAttributes struct {
	HostedStateDownloadURL     string `json:"hosted-state-download-url"`
	HostedJSONStateDownloadURL string `json:"hosted-json-state-download-url"`
}

type tfcStateVersion struct {
	Data *struct {
		ID         string              `json:"id"`
		Type       string              `json:"type"`
		Attributes *tfcStateAttributes `json:"attributes"`
	} `json:"data"`
}

func (c *tfcClient) getCurrentState(ctx context.Context, workspaceID string) (*tfcStateAttributes, error) {
	target, err := c.endpoint([]string{"workspaces", workspaceID, "current-state-version"}, 0)
	if err != nil {
		return nil, err
	}
	resp, err := c.request(ctx, http.MethodGet, target, true)
	if err != nil {
		var httpErr *importerHTTPError
		if errors.As(err, &httpErr) && httpErr.StatusCode == http.StatusNotFound {
			return nil, nil
		}
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, importerMaxMetadataBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > importerMaxMetadataBytes {
		return nil, errors.New("Terraform Cloud response is too large")
	}
	var response tfcStateVersion
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	if response.Data == nil {
		return nil, errors.New("Error: Response from State is null")
	}
	return response.Data.Attributes, nil
}
