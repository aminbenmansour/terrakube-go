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
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// appKey returns a deterministic-per-test RSA key and its PKCS#8 PEM.
func appKey(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	encoded, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	return key, string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encoded}))
}

// requireAppJWT verifies the Authorization header is an RS256 JWT signed by the
// App key and issued for the App id.
func requireAppJWT(t *testing.T, r *http.Request, key *rsa.PrivateKey, appID string) {
	t.Helper()
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		t.Errorf("Authorization = %q, want a bearer JWT", r.Header.Get("Authorization"))
		return
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Errorf("token = %q, want three segments", token)
		return
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Errorf("decode signature: %v", err)
		return
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, digest[:], signature); err != nil {
		t.Errorf("signature: %v", err)
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Errorf("decode payload: %v", err)
		return
	}
	var claims struct {
		Issuer    string `json:"iss"`
		IssuedAt  int64  `json:"iat"`
		ExpiresAt int64  `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Errorf("decode claims: %v", err)
		return
	}
	if claims.Issuer != appID {
		t.Errorf("iss = %q, want %q", claims.Issuer, appID)
	}
	if claims.ExpiresAt-claims.IssuedAt > 600 {
		t.Errorf("token lifetime = %ds, want at most 10 minutes", claims.ExpiresAt-claims.IssuedAt)
	}
}

func appConnection(serverURL, keyPEM string) Connection {
	return Connection{
		AllowLocal: true, Type: TypeGitHub, APIURL: serverURL,
		ClientID: "42", PrivateKey: keyPEM, ConnectionType: "STANDALONE",
	}
}

func TestGitHubAppGroupsListsInstallations(t *testing.T) {
	key, keyPEM := appKey(t)
	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/app/installations": func(w http.ResponseWriter, r *http.Request) {
			requireAppJWT(t, r, key, "42")
			if got := r.URL.Query().Get("per_page"); got != "100" {
				t.Errorf("per_page = %q, want 100", got)
			}
			writeJSON(w, `[{"id":123,"account":{"login":"my-app-org"}},{"id":456,"account":{"login":"octocat"}}]`)
		},
	})
	groups, err := Groups(context.Background(), appConnection(server.URL, keyPEM))
	if err != nil {
		t.Fatalf("Groups: %v", err)
	}
	if len(groups) != 2 || groups[0] != (Group{ID: "123", Name: "my-app-org"}) ||
		groups[1] != (Group{ID: "456", Name: "octocat"}) {
		t.Fatalf("groups = %+v", groups)
	}
}

func TestGitHubAppRepositoriesExchangesTheInstallationToken(t *testing.T) {
	key, keyPEM := appKey(t)
	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/app/installations/123/access_tokens": func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			requireAppJWT(t, r, key, "42")
			w.WriteHeader(http.StatusCreated)
			writeJSON(w, `{"token":"installation-token-abc"}`)
		},
		"/installation/repositories": func(w http.ResponseWriter, r *http.Request) {
			requireBearer(t, r, "installation-token-abc")
			if got := r.URL.Query().Get("page"); got != "1" {
				t.Errorf("page = %q, want 1", got)
			}
			writeJSON(w, `{"repositories":[
				{"name":"repo1","full_name":"my-app-org/repo1",
				 "clone_url":"https://github.com/my-app-org/repo1.git",
				 "private":true,"default_branch":"main","owner":{"login":"my-app-org"}}]}`)
		},
	})
	page, err := Repositories(context.Background(), appConnection(server.URL, keyPEM), "123", "", 1)
	if err != nil {
		t.Fatalf("Repositories: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].FullName != "my-app-org/repo1" || page.HasMore {
		t.Fatalf("page = %+v", page)
	}
}

func TestGitHubAppRepositorySearchFiltersOneProviderPage(t *testing.T) {
	_, keyPEM := appKey(t)
	var page []byte
	page = append(page, `{"repositories":[`...)
	for i := 0; i < 50; i++ {
		if i > 0 {
			page = append(page, ',')
		}
		name := "other-repo-" + strconv.Itoa(i)
		if i == 25 {
			name = "target-repo"
		}
		page = append(page, `{"name":"`+name+`","full_name":"my-app-org/`+name+`","owner":{"login":"my-app-org"}}`...)
	}
	page = append(page, `]}`...)

	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/app/installations/123/access_tokens": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			writeJSON(w, `{"token":"installation-token-abc"}`)
		},
		"/installation/repositories": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(page)
		},
	})
	result, err := Repositories(context.Background(), appConnection(server.URL, keyPEM), "123", "TARGET", 1)
	if err != nil {
		t.Fatalf("Repositories: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].Name != "target-repo" {
		t.Fatalf("items = %+v", result.Items)
	}
	if !result.HasMore {
		t.Error("HasMore = false, want true for a full provider page")
	}
}

func TestGitHubAppBranchesResolveTheRepositoryInstallation(t *testing.T) {
	key, keyPEM := appKey(t)
	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/repos/acme/infra/installation": func(w http.ResponseWriter, r *http.Request) {
			requireAppJWT(t, r, key, "42")
			writeJSON(w, `{"id":123}`)
		},
		"/app/installations/123/access_tokens": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			writeJSON(w, `{"token":"installation-token-abc"}`)
		},
		"/repos/acme/infra/branches": func(w http.ResponseWriter, r *http.Request) {
			requireBearer(t, r, "installation-token-abc")
			writeJSON(w, `[{"name":"main"},{"name":"release"}]`)
		},
	})
	branches, err := Branches(context.Background(), appConnection(server.URL, keyPEM), "acme/infra", 1)
	if err != nil {
		t.Fatalf("Branches: %v", err)
	}
	if len(branches.Items) != 2 || branches.Items[0].Name != "main" {
		t.Fatalf("branches = %+v", branches.Items)
	}
}

func TestGitHubAppTestNamesTheApp(t *testing.T) {
	key, keyPEM := appKey(t)
	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/app": func(w http.ResponseWriter, r *http.Request) {
			requireAppJWT(t, r, key, "42")
			writeJSON(w, `{"slug":"my-app","name":"My App"}`)
		},
	})
	message, err := Test(context.Background(), appConnection(server.URL, keyPEM))
	if err != nil {
		t.Fatalf("Test: %v", err)
	}
	if message != "Connected as my-app (GitHub App)" {
		t.Fatalf("message = %q", message)
	}
}

func TestGitHubAppRejectsAnUnusableConnection(t *testing.T) {
	_, keyPEM := appKey(t)
	otherKey := "-----BEGIN PRIVATE KEY-----\nnot base64\n-----END PRIVATE KEY-----"
	cases := []struct {
		name       string
		connection Connection
	}{
		{"no app id", Connection{Type: TypeGitHub, PrivateKey: keyPEM}},
		{"not pem", Connection{Type: TypeGitHub, ClientID: "42", PrivateKey: "pem"}},
		{"bad key", Connection{Type: TypeGitHub, ClientID: "42", PrivateKey: otherKey}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := Groups(context.Background(), testCase.connection)
			var discoveryErr *Error
			if !errors.As(err, &discoveryErr) || discoveryErr.Status != http.StatusUnprocessableEntity {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}
