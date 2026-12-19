package api

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type callbackStub struct {
	store.Querier
	providers []store.Vc
	updated   []store.UpdateVCSTokenParams
}

func (s *callbackStub) GetVCSByCallback(_ context.Context, callback *string) (store.Vc, error) {
	for _, provider := range s.providers {
		if callback != nil && provider.Callback != nil && *provider.Callback == *callback {
			return provider, nil
		}
	}
	return store.Vc{}, pgx.ErrNoRows
}

func (s *callbackStub) GetVCS(_ context.Context, id string) (store.Vc, error) {
	for _, provider := range s.providers {
		if provider.ID == id {
			return provider, nil
		}
	}
	return store.Vc{}, pgx.ErrNoRows
}

func (s *callbackStub) UpdateVCSToken(_ context.Context, arg store.UpdateVCSTokenParams) (store.Vc, error) {
	s.updated = append(s.updated, arg)
	for i := range s.providers {
		if s.providers[i].ID == arg.ID {
			s.providers[i].AccessToken = arg.AccessToken
			s.providers[i].RefreshToken = arg.RefreshToken
			s.providers[i].TokenExpiration = arg.TokenExpiration
			s.providers[i].Status = arg.Status
			return s.providers[i], nil
		}
	}
	return store.Vc{}, pgx.ErrNoRows
}

func callbackServer(t *testing.T, path string, handler func(http.ResponseWriter, *http.Request)) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.String())
			http.NotFound(w, r)
			return
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	return server
}

func callbackAPI(q store.Querier) http.Handler {
	return NewCallback(Deps{
		Store:         q,
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		Hostname:      "terrakube.example.com",
		VCSAllowLocal: true,
	})
}

func TestVCSOAuthCallbackGitHubRedirectsAndStoresToken(t *testing.T) {
	server := callbackServer(t, "/login/oauth/access_token", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		query := r.URL.Query()
		if query.Get("client_id") != "gh-client" || query.Get("client_secret") != "gh-secret" ||
			query.Get("code") != "gh-code" {
			t.Errorf("query = %v", query)
		}
		writeJSON(w, `{"access_token":"gho-new","token_type":"bearer","scope":"repo"}`)
	})
	expiration := pgtype.Timestamptz{Time: time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC), Valid: true}
	q := &callbackStub{providers: []store.Vc{{
		ID: vcsID, OrganizationID: vcsOrgID, Name: "github", VcsType: "GITHUB",
		ClientID: strPtr("gh-client"), ClientSecret: strPtr("gh-secret"),
		Endpoint: strPtr(server.URL), Callback: strPtr("cb-github"),
		RedirectUrl: strPtr("https://ui.example.com/organizations/org/settings/vcs"),
		AccessToken: strPtr("old-token"), RefreshToken: strPtr("old-refresh"),
		TokenExpiration: expiration, Status: strPtr("PENDING"),
	}}}

	rec := httptest.NewRecorder()
	callbackAPI(q).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/vcs/cb-github?code=gh-code", nil))
	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302; body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "https://ui.example.com/organizations/org/settings/vcs" {
		t.Fatalf("Location = %q", got)
	}
	if len(q.updated) != 1 {
		t.Fatalf("updates = %d, want 1", len(q.updated))
	}
	updated := q.updated[0]
	if updated.ID != vcsID || updated.Status == nil || *updated.Status != "COMPLETED" {
		t.Fatalf("updated = %+v", updated)
	}
	if updated.AccessToken == nil || *updated.AccessToken != "gho-new" {
		t.Fatalf("access token = %v, want gho-new", updated.AccessToken)
	}
	if updated.RefreshToken == nil || *updated.RefreshToken != "old-refresh" {
		t.Fatalf("refresh token = %v, want preserved", updated.RefreshToken)
	}
	if !updated.TokenExpiration.Valid || !updated.TokenExpiration.Time.Equal(expiration.Time) {
		t.Fatalf("token expiration = %v, want preserved", updated.TokenExpiration)
	}
}

func TestVCSOAuthCallbackFallsBackToVCSIDAndStoresGitLabRefresh(t *testing.T) {
	var redirectURI string
	server := callbackServer(t, "/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		redirectURI = r.URL.Query().Get("redirect_uri")
		writeJSON(w, `{"access_token":"gl-access","refresh_token":"gl-refresh","expires_in":7200}`)
	})
	q := &callbackStub{providers: []store.Vc{{
		ID: vcsID, OrganizationID: vcsOrgID, Name: "gitlab", VcsType: "GITLAB",
		ClientID: strPtr("gl-client"), ClientSecret: strPtr("gl-secret"),
		Endpoint: strPtr(server.URL), Status: strPtr("PENDING"),
	}}}
	before := time.Now()
	rec := httptest.NewRecorder()
	callbackAPI(q).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/vcs/"+vcsID+"?code=gl-code", nil))
	after := time.Now()
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "Connected" {
		t.Fatalf("status = %d; body = %q", rec.Code, rec.Body.String())
	}
	wantRedirect := "https://terrakube.example.com/callback/v1/vcs/" + vcsID
	if redirectURI != wantRedirect {
		t.Fatalf("redirect_uri = %q, want %q", redirectURI, wantRedirect)
	}
	if len(q.updated) != 1 {
		t.Fatalf("updates = %d, want 1", len(q.updated))
	}
	updated := q.updated[0]
	if updated.AccessToken == nil || *updated.AccessToken != "gl-access" ||
		updated.RefreshToken == nil || *updated.RefreshToken != "gl-refresh" {
		t.Fatalf("tokens = %v / %v", updated.AccessToken, updated.RefreshToken)
	}
	if !updated.TokenExpiration.Valid ||
		updated.TokenExpiration.Time.Before(before.Add(7199*time.Second)) ||
		updated.TokenExpiration.Time.After(after.Add(7201*time.Second)) {
		t.Fatalf("expiration = %v, want about now + 7200s", updated.TokenExpiration)
	}
}

func TestVCSOAuthCallbackMissingCode(t *testing.T) {
	called := false
	server := callbackServer(t, "/login/oauth/access_token", func(w http.ResponseWriter, _ *http.Request) {
		called = true
		writeJSON(w, `{"access_token":"never"}`)
	})
	q := &callbackStub{providers: []store.Vc{{
		ID: vcsID, VcsType: "GITHUB", ClientID: strPtr("id"), ClientSecret: strPtr("secret"),
		Endpoint: strPtr(server.URL), Callback: strPtr("cb-github"),
	}}}
	rec := httptest.NewRecorder()
	callbackAPI(q).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/vcs/cb-github", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if called || len(q.updated) != 0 {
		t.Fatalf("called = %v, updates = %d, want no exchange", called, len(q.updated))
	}

	// Spring accepts an empty code value, so the request reaches the provider.
	rec = httptest.NewRecorder()
	callbackAPI(q).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/vcs/cb-github?code=", nil))
	if rec.Code != http.StatusOK || !called {
		t.Fatalf("empty code status = %d, called = %v", rec.Code, called)
	}
}

func TestVCSOAuthCallbackProviderFailureMarksError(t *testing.T) {
	server := callbackServer(t, "/oauth/token", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"message":"invalid_client"}`, http.StatusUnauthorized)
	})
	q := &callbackStub{providers: []store.Vc{{
		ID: vcsID, VcsType: "GITLAB", ClientID: strPtr("gl-client"),
		ClientSecret: strPtr("gl-secret"), Endpoint: strPtr(server.URL),
		Callback:    strPtr("cb-gitlab"),
		RedirectUrl: strPtr("https://ui.example.com/settings/vcs"),
		AccessToken: strPtr("old-token"), RefreshToken: strPtr("old-refresh"),
		Status: strPtr("COMPLETED"),
	}}}
	rec := httptest.NewRecorder()
	callbackAPI(q).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/vcs/cb-gitlab?code=gl-code", nil))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "Connected" {
		t.Fatalf("status = %d; body = %q", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Location") != "" {
		t.Fatalf("failed exchange redirected to %q", rec.Header().Get("Location"))
	}
	for _, secret := range []string{"gl-secret", "gl-code"} {
		if strings.Contains(rec.Body.String(), secret) {
			t.Fatalf("body leaks %q: %s", secret, rec.Body.String())
		}
	}
	if len(q.updated) != 1 {
		t.Fatalf("updates = %d, want 1", len(q.updated))
	}
	updated := q.updated[0]
	if updated.Status == nil || *updated.Status != "ERROR" {
		t.Fatalf("status = %v, want ERROR", updated.Status)
	}
	if updated.AccessToken == nil || *updated.AccessToken != "old-token" ||
		updated.RefreshToken == nil || *updated.RefreshToken != "old-refresh" {
		t.Fatalf("failed exchange changed tokens: %+v", updated)
	}
}

func TestVCSOAuthCallbackUnknownConnection(t *testing.T) {
	q := &callbackStub{}
	for _, path := range []string{"/vcs/not-a-uuid?code=x", "/vcs/" + vcsID + "?code=x"} {
		rec := httptest.NewRecorder()
		callbackAPI(q).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s status = %d, want 404", path, rec.Code)
		}
	}
}

func TestVCSOAuthCallbackUnsupportedTypeCompletes(t *testing.T) {
	q := &callbackStub{providers: []store.Vc{{
		ID: vcsID, VcsType: "AZURE_SP_MI", Callback: strPtr("cb-azure"),
		RedirectUrl: strPtr("https://ui.example.com/settings/vcs"),
		AccessToken: strPtr("stored-token"), Status: strPtr("PENDING"),
	}}}
	rec := httptest.NewRecorder()
	callbackAPI(q).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/vcs/cb-azure?code=az-code", nil))
	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rec.Code)
	}
	if len(q.updated) != 1 {
		t.Fatalf("updates = %d, want 1", len(q.updated))
	}
	updated := q.updated[0]
	if updated.Status == nil || *updated.Status != "COMPLETED" {
		t.Fatalf("status = %v, want COMPLETED", updated.Status)
	}
	if updated.AccessToken == nil || *updated.AccessToken != "stored-token" {
		t.Fatalf("access token = %v, want unchanged", updated.AccessToken)
	}
}

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}
