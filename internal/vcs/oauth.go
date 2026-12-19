package vcs

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	defaultGitHubEndpoint    = "https://github.com"
	defaultGitLabEndpoint    = "https://gitlab.com"
	defaultBitbucketEndpoint = "https://bitbucket.org"
	defaultAzureEndpoint     = "https://app.vssps.visualstudio.com"
	azureJWTAssertionType    = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer"
	azureJWTGrantType        = "urn:ietf:params:oauth:grant-type:jwt-bearer"
	bitbucketOAuthAttempts   = 5
)

// OAuthRequest is the connection data an OAuth callback or token refresh
// needs. The callback endpoint is the VCS connection's endpoint column, not
// its REST API URL, matching upstream's TokenService.
type OAuthRequest struct {
	Type         string
	Endpoint     string
	ClientID     string
	ClientSecret string
	// CallbackURL is the full redirect_uri registered with the provider.
	CallbackURL  string
	Code         string
	RefreshToken string
	AllowLocal   bool
}

// OAuthToken is the part of a provider's token response this API stores.
type OAuthToken struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

// OAuthSupported reports whether upstream's OAuth callback exchanges a code
// for this connection type.
func OAuthSupported(vcsType string) bool {
	switch vcsType {
	case TypeGitHub, TypeGitLab, TypeBitbucket, TypeAzureDevOps:
		return true
	default:
		return false
	}
}

// ExchangeOAuthCode trades an authorization code for an access token, using
// each provider's token endpoint and parameters as upstream's *TokenService
// classes do.
func ExchangeOAuthCode(ctx context.Context, req OAuthRequest) (OAuthToken, error) {
	switch req.Type {
	case TypeGitHub:
		return githubOAuthToken(ctx, req)
	case TypeGitLab:
		return gitlabOAuthToken(ctx, req, url.Values{
			"client_id":     {req.ClientID},
			"client_secret": {req.ClientSecret},
			"code":          {req.Code},
			"grant_type":    {"authorization_code"},
			"redirect_uri":  {req.CallbackURL},
		})
	case TypeBitbucket:
		return bitbucketOAuthToken(ctx, req, url.Values{
			"grant_type": {"authorization_code"},
			"code":       {req.Code},
		})
	case TypeAzureDevOps:
		return azureOAuthToken(ctx, req, url.Values{
			"client_assertion_type": {azureJWTAssertionType},
			"client_assertion":      {req.ClientSecret},
			"grant_type":            {azureJWTGrantType},
			"assertion":             {req.Code},
			"redirect_uri":          {req.CallbackURL},
		})
	default:
		return OAuthToken{}, failed(http.StatusUnprocessableEntity,
			"OAuth is not supported for this VCS connection type")
	}
}

// RefreshOAuthToken renews an OAuth access token for the providers upstream
// schedules refreshes for (Bitbucket, GitLab and Azure DevOps).
func RefreshOAuthToken(ctx context.Context, req OAuthRequest) (OAuthToken, error) {
	switch req.Type {
	case TypeGitLab:
		return gitlabOAuthToken(ctx, req, url.Values{
			"client_id":     {req.ClientID},
			"client_secret": {req.ClientSecret},
			"refresh_token": {req.RefreshToken},
			"grant_type":    {"refresh_token"},
			"redirect_uri":  {req.CallbackURL},
		})
	case TypeBitbucket:
		return bitbucketOAuthToken(ctx, req, url.Values{
			"grant_type":    {"refresh_token"},
			"refresh_token": {req.RefreshToken},
		})
	case TypeAzureDevOps:
		return azureOAuthToken(ctx, req, url.Values{
			"client_assertion_type": {azureJWTAssertionType},
			"client_assertion":      {req.ClientSecret},
			"grant_type":            {"refresh_token"},
			"assertion":             {req.RefreshToken},
			"redirect_uri":          {req.CallbackURL},
		})
	default:
		return OAuthToken{}, failed(http.StatusUnprocessableEntity,
			"OAuth token refresh is not supported for this VCS connection type")
	}
}

// oauthBase returns the endpoint the token call targets, validating an
// explicit URL the same way repository discovery validates its API URL.
func oauthBase(req OAuthRequest) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(req.Endpoint), "/")
	if base != "" {
		if err := validateEndpoint(base, req.AllowLocal); err != nil {
			return "", err
		}
		return base, nil
	}
	switch req.Type {
	case TypeGitHub:
		return defaultGitHubEndpoint, nil
	case TypeGitLab:
		return defaultGitLabEndpoint, nil
	case TypeBitbucket:
		return defaultBitbucketEndpoint, nil
	case TypeAzureDevOps:
		return defaultAzureEndpoint, nil
	default:
		return "", failed(http.StatusUnprocessableEntity,
			"OAuth is not supported for this VCS connection type")
	}
}

// oauthDo runs one token request. Unwrapping url.Error keeps the request URL
// (which can carry the client secret and code) out of the error message.
func oauthDo(ctx context.Context, method, rawURL string, header http.Header, form url.Values) ([]byte, error) {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, failed(http.StatusBadGateway, "The VCS endpoint URL is not valid")
	}
	for key, values := range header {
		request.Header[key] = values
	}
	response, err := providerClient.Do(request)
	if err != nil {
		if urlErr, ok := err.(*url.Error); ok && urlErr.Err != nil {
			err = urlErr.Err
		}
		return nil, failed(http.StatusBadGateway, "Could not reach the VCS provider: %v", err)
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(response.Body, maxBody))
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, providerError(response.StatusCode, data)
	}
	return data, nil
}

func githubOAuthToken(ctx context.Context, req OAuthRequest) (OAuthToken, error) {
	base, err := oauthBase(req)
	if err != nil {
		return OAuthToken{}, err
	}
	query := url.Values{}
	query.Set("client_id", req.ClientID)
	query.Set("client_secret", req.ClientSecret)
	query.Set("code", req.Code)
	header := http.Header{}
	header.Set("Accept", "application/json")
	body, err := oauthDo(ctx, http.MethodPost,
		base+"/login/oauth/access_token?"+query.Encode(), header, nil)
	if err != nil {
		return OAuthToken{}, err
	}
	var payload struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return OAuthToken{}, failed(http.StatusBadGateway,
			"The VCS provider returned an unexpected response")
	}
	if payload.Error != "" {
		return OAuthToken{}, failed(http.StatusBadGateway,
			"The VCS provider rejected the OAuth code (%s)", payload.Error)
	}
	if strings.TrimSpace(payload.AccessToken) == "" {
		return OAuthToken{}, failed(http.StatusBadGateway,
			"The VCS provider did not return an access token")
	}
	return OAuthToken{AccessToken: payload.AccessToken}, nil
}

func gitlabOAuthToken(ctx context.Context, req OAuthRequest, query url.Values) (OAuthToken, error) {
	base, err := oauthBase(req)
	if err != nil {
		return OAuthToken{}, err
	}
	header := http.Header{}
	header.Set("Accept", "application/json")
	body, err := oauthDo(ctx, http.MethodPost, base+"/oauth/token?"+query.Encode(), header, nil)
	if err != nil {
		return OAuthToken{}, err
	}
	return decodeOAuthToken(body)
}

func bitbucketOAuthToken(ctx context.Context, req OAuthRequest, form url.Values) (OAuthToken, error) {
	base, err := oauthBase(req)
	if err != nil {
		return OAuthToken{}, err
	}
	header := http.Header{}
	header.Set("Accept", "application/json")
	header.Set("Content-Type", "application/x-www-form-urlencoded")
	header.Set("Authorization", "Basic "+
		base64.StdEncoding.EncodeToString([]byte(req.ClientID+":"+req.ClientSecret)))

	var lastErr error = failed(http.StatusBadGateway, "The VCS provider did not return an access token")
	for attempt := 0; attempt < bitbucketOAuthAttempts; attempt++ {
		body, err := oauthDo(ctx, http.MethodPost, base+"/site/oauth2/access_token", header, form)
		if err == nil {
			token, decodeErr := decodeOAuthToken(body)
			if decodeErr == nil {
				return token, nil
			}
			err = decodeErr
		}
		lastErr = err
	}
	return OAuthToken{}, lastErr
}

func azureOAuthToken(ctx context.Context, req OAuthRequest, form url.Values) (OAuthToken, error) {
	base, err := oauthBase(req)
	if err != nil {
		return OAuthToken{}, err
	}
	header := http.Header{}
	header.Set("Content-Type", "application/x-www-form-urlencoded")
	body, err := oauthDo(ctx, http.MethodPost, base+"/oauth2/token", header, form)
	if err != nil {
		return OAuthToken{}, err
	}
	return decodeOAuthToken(body)
}

func decodeOAuthToken(body []byte) (OAuthToken, error) {
	var payload struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return OAuthToken{}, failed(http.StatusBadGateway,
			"The VCS provider returned an unexpected response")
	}
	if strings.TrimSpace(payload.AccessToken) == "" {
		return OAuthToken{}, failed(http.StatusBadGateway,
			"The VCS provider did not return an access token")
	}
	return OAuthToken{
		AccessToken:  payload.AccessToken,
		RefreshToken: payload.RefreshToken,
		ExpiresIn:    payload.ExpiresIn,
	}, nil
}
