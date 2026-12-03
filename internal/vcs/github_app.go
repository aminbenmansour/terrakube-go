package vcs

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// githubApp discovers repositories for a GitHub App connection: the stored
// private key signs a short-lived app JWT, and each installation is exchanged
// for its own installation token. Mirrors upstream's
// GitHubRepositoryDiscoveryService app path.
type githubApp struct {
	base  string
	appID string
	key   *rsa.PrivateKey
}

func newGitHubApp(base string, connection Connection) (*githubApp, error) {
	appID := strings.TrimSpace(connection.ClientID)
	if appID == "" {
		return nil, failed(http.StatusUnprocessableEntity,
			"This GitHub App connection has no App ID; store it as the connection's client id")
	}
	key, err := parseGitHubAppKey(connection.PrivateKey)
	if err != nil {
		return nil, failed(http.StatusUnprocessableEntity, "The GitHub App private key is not usable: %v", err)
	}
	return &githubApp{base: base, appID: appID, key: key}, nil
}

// appJWT builds the RS256 JWT GitHub App endpoints authenticate with. iat is
// backdated a minute and exp kept under ten minutes, as GitHub requires.
func (a *githubApp) appJWT(now time.Time) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	payload, err := json.Marshal(map[string]any{
		"iat": now.Add(-time.Minute).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
		"iss": a.appID,
	})
	if err != nil {
		return "", failed(http.StatusInternalServerError, "Could not encode the GitHub App token: %v", err)
	}
	signingInput := header + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(signingInput))
	signature, err := rsa.SignPKCS1v15(rand.Reader, a.key, crypto.SHA256, digest[:])
	if err != nil {
		return "", failed(http.StatusInternalServerError, "Could not sign the GitHub App token: %v", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// appRequest calls one GitHub App endpoint authenticated with a fresh JWT.
func (a *githubApp) appRequest(ctx context.Context, method, path string, payload, target any) error {
	jws, err := a.appJWT(time.Now())
	if err != nil {
		return err
	}
	_, err = doJSON(ctx, method, a.base+path, jws, githubHeaders(), payload, target)
	return err
}

func (a *githubApp) groups(ctx context.Context) ([]Group, error) {
	var installations []struct {
		ID      json.Number `json:"id"`
		Account struct {
			Login string `json:"login"`
		} `json:"account"`
	}
	if err := a.appRequest(ctx, http.MethodGet, "/app/installations?per_page=100", nil, &installations); err != nil {
		return nil, err
	}
	groups := make([]Group, 0, len(installations))
	for _, installation := range installations {
		groups = append(groups, Group{ID: installation.ID.String(), Name: installation.Account.Login})
	}
	return groups, nil
}

func (a *githubApp) repositories(ctx context.Context, group, search string, page int) (RepositoryPage, error) {
	token, err := a.installationToken(ctx, group)
	if err != nil {
		return RepositoryPage{Items: []Repository{}, Page: page}, err
	}
	rawURL := fmt.Sprintf("%s/installation/repositories?per_page=%d&page=%d", a.base, pageSize, page)
	var response struct {
		Repositories []githubRepositoryJSON `json:"repositories"`
	}
	if _, err := getJSON(ctx, rawURL, token, githubHeaders(), &response); err != nil {
		return RepositoryPage{Items: []Repository{}, Page: page}, err
	}
	// The installation endpoint has no server-side search, so one provider page
	// is filtered here and hasMore follows whether that page was full, which
	// lets "Load more" keep scanning, as upstream does.
	needle := strings.ToLower(strings.TrimSpace(search))
	items := make([]Repository, 0, len(response.Repositories))
	for _, repo := range response.Repositories {
		if needle != "" && !strings.Contains(strings.ToLower(repo.Name), needle) {
			continue
		}
		items = append(items, repo.summary())
	}
	return RepositoryPage{Items: items, HasMore: len(response.Repositories) == pageSize, Page: page}, nil
}

func (a *githubApp) branches(ctx context.Context, repository string, page int) (BranchPage, error) {
	token, err := a.repositoryToken(ctx, repository)
	if err != nil {
		return BranchPage{Items: []Branch{}, Page: page}, err
	}
	return (&github{base: a.base, token: token}).branches(ctx, repository, page)
}

func (a *githubApp) test(ctx context.Context) (string, error) {
	var app struct {
		Slug string `json:"slug"`
		Name string `json:"name"`
	}
	if err := a.appRequest(ctx, http.MethodGet, "/app", nil, &app); err != nil {
		return "", err
	}
	name := app.Slug
	if name == "" {
		name = app.Name
	}
	return "Connected as " + name + " (GitHub App)", nil
}

func (a *githubApp) syncWebhook(ctx context.Context, spec WebhookSpec, remoteID string) (string, error) {
	token, err := a.repositoryToken(ctx, spec.SourceURL)
	if err != nil {
		return "", err
	}
	return (&github{base: a.base, token: token}).syncWebhook(ctx, spec, remoteID)
}

func (a *githubApp) removeWebhook(ctx context.Context, sourceURL, remoteID string) error {
	token, err := a.repositoryToken(ctx, sourceURL)
	if err != nil {
		return err
	}
	return (&github{base: a.base, token: token}).removeWebhook(ctx, sourceURL, remoteID)
}

// installationToken exchanges the app JWT for one installation's token.
func (a *githubApp) installationToken(ctx context.Context, installationID string) (string, error) {
	installationID = strings.TrimSpace(installationID)
	if installationID == "" {
		return "", failed(http.StatusBadRequest, "A GitHub App installation id is required")
	}
	var response struct {
		Token string `json:"token"`
	}
	path := "/app/installations/" + url.PathEscape(installationID) + "/access_tokens"
	if err := a.appRequest(ctx, http.MethodPost, path, map[string]any{}, &response); err != nil {
		return "", err
	}
	if response.Token == "" {
		return "", failed(http.StatusBadGateway, "GitHub did not return an installation token")
	}
	return response.Token, nil
}

// repositoryToken resolves the installation that can read a repository from
// either an owner/name or a clone URL, then exchanges it for its token.
func (a *githubApp) repositoryToken(ctx context.Context, repository string) (string, error) {
	if strings.Contains(repository, "://") {
		owner, name, err := githubOwnerAndRepo(repository)
		if err != nil {
			return "", err
		}
		repository = owner + "/" + name
	}
	owner, name, err := splitGitHubRepository(repository)
	if err != nil {
		return "", err
	}
	var installation struct {
		ID json.Number `json:"id"`
	}
	path := "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name) + "/installation"
	if err := a.appRequest(ctx, http.MethodGet, path, nil, &installation); err != nil {
		return "", err
	}
	if installation.ID == "" {
		return "", failed(http.StatusBadGateway, "GitHub did not name the App installation for that repository")
	}
	return a.installationToken(ctx, installation.ID.String())
}

func splitGitHubRepository(repository string) (string, string, error) {
	parts := strings.Split(strings.Trim(strings.TrimSpace(repository), "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", failed(http.StatusBadRequest, "A repository must be named owner/name")
	}
	return parts[0], parts[1], nil
}

// parseGitHubAppKey accepts the PKCS#8 PEM GitHub hands out and the PKCS#1 PEM
// some tools produce.
func parseGitHubAppKey(pemText string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(strings.TrimSpace(pemText)))
	if block == nil {
		return nil, errors.New("no PEM block found")
	}
	switch block.Type {
	case "RSA PRIVATE KEY":
		return x509.ParsePKCS1PrivateKey(block.Bytes)
	case "PRIVATE KEY":
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("the private key is not an RSA key")
		}
		return rsaKey, nil
	default:
		return nil, fmt.Errorf("unsupported PEM block %q", block.Type)
	}
}
