package api

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const vcsDiscoveryID = "31313131-3131-4131-8131-313131313131"

// discoveryStub adds the team lookup the non-owner path needs; with no
// organization in the list the caller is not a member.
type discoveryStub struct {
	*stubQuerier
	organizationIDs []string
}

func (s *discoveryStub) ListOrganizationIDsByGroupNames(context.Context, []string) ([]string, error) {
	return s.organizationIDs, nil
}

// fakeGitHub serves the endpoints the discovery handlers call.
func fakeGitHub(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/user":
			_, _ = w.Write([]byte(`{"login":"octocat"}`))
		case "/user/orgs":
			_, _ = w.Write([]byte(`[{"login":"acme"}]`))
		case "/orgs/acme/repos":
			_, _ = w.Write([]byte(`[{"name":"infra","full_name":"acme/infra",
				"clone_url":"https://github.com/acme/infra.git","private":true,
				"default_branch":"main","owner":{"login":"acme"}}]`))
		case "/search/repositories":
			_, _ = w.Write([]byte(`{"total_count":51,"items":[{"name":"infra","full_name":"acme/infra",
				"clone_url":"https://github.com/acme/infra.git","private":true,
				"default_branch":"main","owner":{"login":"acme"}}]}`))
		case "/repos/acme/infra/branches":
			_, _ = w.Write([]byte(`[{"name":"main"},{"name":"release"}]`))
		default:
			t.Errorf("unexpected request %s", r.URL.String())
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

// vcsDiscoveryAPI serves the root /vcs/v1 router against a fake provider.
func vcsDiscoveryAPI(t *testing.T, providerURL string) http.Handler {
	t.Helper()
	q := &discoveryStub{stubQuerier: &stubQuerier{
		org: store.Organization{ID: vcsOrgID},
		vcs: []store.Vc{{
			ID: vcsDiscoveryID, OrganizationID: vcsOrgID, Name: "github", VcsType: "GITHUB",
			ApiUrl: strPtr(providerURL), AccessToken: strPtr("gh-token"),
			ConnectionType: strPtr("OAUTH"),
		}},
	}}
	return NewVCS(Deps{Store: q, VCSAllowLocal: true})
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(rec.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode: %v; body = %s", err, rec.Body.String())
	}
	return value
}

type discoveryGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type discoveryRepositoryPage struct {
	Items   []map[string]any `json:"items"`
	HasMore bool             `json:"hasMore"`
	Page    int              `json:"page"`
}

func TestVCSDiscoveryGroups(t *testing.T) {
	server := fakeGitHub(t)
	h := vcsDiscoveryAPI(t, server.URL)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+vcsDiscoveryID+"/groups", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body = %s", rec.Code, rec.Body.String())
	}
	groups := decodeBody[[]discoveryGroup](t, rec)
	if len(groups) != 2 || groups[0].ID != "@me" || groups[1].Name != "acme" {
		t.Fatalf("groups = %+v", groups)
	}
}

func TestVCSDiscoveryRepositoriesAndBranches(t *testing.T) {
	server := fakeGitHub(t)
	h := vcsDiscoveryAPI(t, server.URL)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet,
		"/"+vcsDiscoveryID+"/repositories?group=acme&search=infra&page=1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body = %s", rec.Code, rec.Body.String())
	}
	page := decodeBody[discoveryRepositoryPage](t, rec)
	if len(page.Items) != 1 || page.Items[0]["fullName"] != "acme/infra" || !page.HasMore || page.Page != 1 {
		t.Fatalf("page = %+v", page)
	}
	if page.Items[0]["privateRepo"] != true {
		t.Fatalf("privateRepo = %v", page.Items[0]["privateRepo"])
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet,
		"/"+vcsDiscoveryID+"/branches?repository=acme/infra", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("branches status = %d; body = %s", rec.Code, rec.Body.String())
	}
	branches := decodeBody[struct {
		Items []struct {
			Name string `json:"name"`
		} `json:"items"`
	}](t, rec)
	if len(branches.Items) != 2 || branches.Items[1].Name != "release" {
		t.Fatalf("branches = %+v", branches.Items)
	}
}

func TestVCSDiscoveryTestConnection(t *testing.T) {
	server := fakeGitHub(t)
	h := vcsDiscoveryAPI(t, server.URL)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/"+vcsDiscoveryID+"/test", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body = %s", rec.Code, rec.Body.String())
	}
	connection := decodeBody[struct {
		OK      bool   `json:"ok"`
		Message string `json:"message"`
	}](t, rec)
	if !connection.OK || connection.Message != "Connected as octocat" {
		t.Fatalf("test = %+v", connection)
	}
}

// TestVCSDiscoveryGitHubAppUsesTheStoredAppID proves the client id column
// reaches the provider, which signs the app JWT with it.
func TestVCSDiscoveryGitHubAppUsesTheStoredAppID(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	encoded, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	keyPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encoded}))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app/installations" {
			http.NotFound(w, r)
			return
		}
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		parts := strings.Split(token, ".")
		if len(parts) != 3 {
			t.Errorf("authorization is not a JWT: %q", token)
			http.Error(w, "bad token", http.StatusUnauthorized)
			return
		}
		payload, _ := base64.RawURLEncoding.DecodeString(parts[1])
		var claims struct {
			Issuer string `json:"iss"`
		}
		_ = json.Unmarshal(payload, &claims)
		if claims.Issuer != "42" {
			t.Errorf("iss = %q, want the stored client id", claims.Issuer)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":123,"account":{"login":"my-app-org"}}]`))
	}))
	t.Cleanup(server.Close)

	q := &discoveryStub{stubQuerier: &stubQuerier{
		org: store.Organization{ID: vcsOrgID},
		vcs: []store.Vc{{
			ID: vcsDiscoveryID, OrganizationID: vcsOrgID, Name: "app", VcsType: "GITHUB",
			ApiUrl: strPtr(server.URL), PrivateKey: strPtr(keyPEM), ClientID: strPtr("42"),
			ConnectionType: strPtr("STANDALONE"),
		}},
	}}
	h := NewVCS(Deps{Store: q, VCSAllowLocal: true})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+vcsDiscoveryID+"/groups", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body = %s", rec.Code, rec.Body.String())
	}
	groups := decodeBody[[]discoveryGroup](t, rec)
	if len(groups) != 1 || groups[0].ID != "123" || groups[0].Name != "my-app-org" {
		t.Fatalf("groups = %+v", groups)
	}
}

func TestVCSDiscoveryRejectsBadRequests(t *testing.T) {
	server := fakeGitHub(t)
	h := vcsDiscoveryAPI(t, server.URL)

	cases := []struct {
		name   string
		method string
		target string
		status int
	}{
		{"malformed id", http.MethodGet, "/not-a-uuid/groups", http.StatusBadRequest},
		{"unknown connection", http.MethodGet, "/99999999-9999-4999-8999-999999999999/groups", http.StatusNotFound},
		{"missing group", http.MethodGet, "/" + vcsDiscoveryID + "/repositories", http.StatusBadRequest},
		{"bad page", http.MethodGet, "/" + vcsDiscoveryID + "/repositories?group=acme&page=zero", http.StatusBadRequest},
		{"missing repository", http.MethodGet, "/" + vcsDiscoveryID + "/branches", http.StatusBadRequest},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(testCase.method, testCase.target, nil))
			if rec.Code != testCase.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, testCase.status, rec.Body.String())
			}
		})
	}
}

func TestVCSDiscoveryDeniedWithoutPermission(t *testing.T) {
	server := fakeGitHub(t)
	h := vcsDiscoveryAPI(t, server.URL)

	// An authenticated caller whose group maps to no team in the connection's
	// organization gets the 403 upstream's @PreAuthorize answers.
	rec := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/"+vcsDiscoveryID+"/groups", nil)
	request = request.WithContext(auth.WithIdentity(request.Context(),
		&auth.Identity{Issuer: "dex", Groups: []string{"other-team"}}))
	h.ServeHTTP(rec, request)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body = %s", rec.Code, rec.Body.String())
	}
}
