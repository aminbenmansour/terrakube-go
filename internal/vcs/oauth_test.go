package vcs

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func readForm(t *testing.T, r *http.Request) url.Values {
	t.Helper()
	if got := r.Header.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
		t.Errorf("Content-Type = %q, want form encoding", got)
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read form: %v", err)
	}
	form, err := url.ParseQuery(string(body))
	if err != nil {
		t.Fatalf("parse form: %v", err)
	}
	return form
}

func TestExchangeOAuthCodeGitHub(t *testing.T) {
	var gotQuery url.Values
	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/login/oauth/access_token": func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			if got := r.Header.Get("Accept"); got != "application/json" {
				t.Errorf("Accept = %q, want application/json", got)
			}
			gotQuery = r.URL.Query()
			writeJSON(w, `{"access_token":"gho-1","token_type":"bearer","scope":"repo"}`)
		},
	})
	token, err := ExchangeOAuthCode(context.Background(), OAuthRequest{
		Type: TypeGitHub, Endpoint: server.URL, AllowLocal: true,
		ClientID: "gh-client", ClientSecret: "gh-secret", Code: "gh-code",
	})
	if err != nil {
		t.Fatalf("ExchangeOAuthCode() = %v", err)
	}
	if token.AccessToken != "gho-1" {
		t.Fatalf("access token = %q, want gho-1", token.AccessToken)
	}
	if gotQuery.Get("client_id") != "gh-client" || gotQuery.Get("client_secret") != "gh-secret" ||
		gotQuery.Get("code") != "gh-code" {
		t.Fatalf("query = %v", gotQuery)
	}
}

func TestExchangeOAuthCodeGitHubRejectsErrorPayload(t *testing.T) {
	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/login/oauth/access_token": func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, `{"error":"bad_verification_code","error_description":"The code passed is incorrect or expired."}`)
		},
	})
	_, err := ExchangeOAuthCode(context.Background(), OAuthRequest{
		Type: TypeGitHub, Endpoint: server.URL, AllowLocal: true,
		ClientID: "gh-client", ClientSecret: "gh-secret", Code: "gh-code",
	})
	if err == nil {
		t.Fatal("ExchangeOAuthCode() = nil, want an error")
	}
	if !strings.Contains(err.Error(), "bad_verification_code") {
		t.Fatalf("error = %v, want the provider error code", err)
	}
	for _, secret := range []string{"gh-secret", "gh-code"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("error leaks %q: %v", secret, err)
		}
	}
}

func TestOAuthCodeGitLabExchangeAndRefresh(t *testing.T) {
	var calls []url.Values
	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/oauth/token": func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			calls = append(calls, r.URL.Query())
			writeJSON(w, `{"access_token":"gl-access","refresh_token":"gl-refresh","expires_in":7200,"token_type":"Bearer"}`)
		},
	})
	request := OAuthRequest{
		Type: TypeGitLab, Endpoint: server.URL, AllowLocal: true,
		ClientID: "gl-client", ClientSecret: "gl-secret",
		CallbackURL: "https://terrakube.example.com/callback/v1/vcs/cb-1",
		Code:        "gl-code",
	}
	token, err := ExchangeOAuthCode(context.Background(), request)
	if err != nil {
		t.Fatalf("ExchangeOAuthCode() = %v", err)
	}
	if token.AccessToken != "gl-access" || token.RefreshToken != "gl-refresh" || token.ExpiresIn != 7200 {
		t.Fatalf("token = %+v", token)
	}
	exchange := calls[0]
	for key, want := range map[string]string{
		"client_id": "gl-client", "client_secret": "gl-secret", "code": "gl-code",
		"grant_type":   "authorization_code",
		"redirect_uri": "https://terrakube.example.com/callback/v1/vcs/cb-1",
	} {
		if got := exchange.Get(key); got != want {
			t.Errorf("exchange %s = %q, want %q", key, got, want)
		}
	}

	request.RefreshToken = "gl-refresh"
	refreshed, err := RefreshOAuthToken(context.Background(), request)
	if err != nil {
		t.Fatalf("RefreshOAuthToken() = %v", err)
	}
	if refreshed.AccessToken != "gl-access" || refreshed.RefreshToken != "gl-refresh" || refreshed.ExpiresIn != 7200 {
		t.Fatalf("refreshed token = %+v", refreshed)
	}
	refresh := calls[1]
	for key, want := range map[string]string{
		"client_id": "gl-client", "client_secret": "gl-secret",
		"refresh_token": "gl-refresh", "grant_type": "refresh_token",
		"redirect_uri": "https://terrakube.example.com/callback/v1/vcs/cb-1",
	} {
		if got := refresh.Get(key); got != want {
			t.Errorf("refresh %s = %q, want %q", key, got, want)
		}
	}
	if refresh.Has("code") {
		t.Errorf("refresh sent code: %v", refresh)
	}
}

func TestExchangeOAuthCodeBitbucket(t *testing.T) {
	attempts := 0
	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/site/oauth2/access_token": func(w http.ResponseWriter, r *http.Request) {
			attempts++
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			if got := r.Header.Get("Accept"); got != "application/json" {
				t.Errorf("Accept = %q", got)
			}
			wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("bb-key:bb-secret"))
			if got := r.Header.Get("Authorization"); got != wantAuth {
				t.Errorf("Authorization = %q, want basic auth", got)
			}
			form := readForm(t, r)
			if form.Get("grant_type") != "authorization_code" || form.Get("code") != "bb-code" {
				t.Errorf("form = %v", form)
			}
			if attempts < 3 {
				http.Error(w, "temporary", http.StatusInternalServerError)
				return
			}
			writeJSON(w, `{"access_token":"bb-access","refresh_token":"bb-refresh","expires_in":7200}`)
		},
	})
	token, err := ExchangeOAuthCode(context.Background(), OAuthRequest{
		Type: TypeBitbucket, Endpoint: server.URL, AllowLocal: true,
		ClientID: "bb-key", ClientSecret: "bb-secret", Code: "bb-code",
	})
	if err != nil {
		t.Fatalf("ExchangeOAuthCode() = %v", err)
	}
	if attempts != 3 {
		t.Errorf("attempts = %d, want 3 (upstream retries up to 5)", attempts)
	}
	if token.AccessToken != "bb-access" || token.RefreshToken != "bb-refresh" || token.ExpiresIn != 7200 {
		t.Fatalf("token = %+v", token)
	}

	server2 := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/site/oauth2/access_token": func(w http.ResponseWriter, r *http.Request) {
			form := readForm(t, r)
			if form.Get("grant_type") != "refresh_token" || form.Get("refresh_token") != "bb-refresh" {
				t.Errorf("refresh form = %v", form)
			}
			writeJSON(w, `{"access_token":"bb-access2","refresh_token":"bb-refresh2","expires_in":7200}`)
		},
	})
	refreshed, err := RefreshOAuthToken(context.Background(), OAuthRequest{
		Type: TypeBitbucket, Endpoint: server2.URL, AllowLocal: true,
		ClientID: "bb-key", ClientSecret: "bb-secret", RefreshToken: "bb-refresh",
	})
	if err != nil || refreshed.AccessToken != "bb-access2" || refreshed.RefreshToken != "bb-refresh2" {
		t.Fatalf("RefreshOAuthToken() = %+v, %v", refreshed, err)
	}
}

func TestExchangeOAuthCodeAzureDevOps(t *testing.T) {
	calls := 0
	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/oauth2/token": func(w http.ResponseWriter, r *http.Request) {
			calls++
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			form := readForm(t, r)
			want := map[string]string{
				"client_assertion_type": "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
				"client_assertion":      "az-secret",
				"redirect_uri":          "https://terrakube.example.com/callback/v1/vcs/cb-1",
			}
			if calls == 1 {
				want["grant_type"] = "urn:ietf:params:oauth:grant-type:jwt-bearer"
				want["assertion"] = "az-code"
			} else {
				want["grant_type"] = "refresh_token"
				want["assertion"] = "az-refresh"
			}
			for key, value := range want {
				if got := form.Get(key); got != value {
					t.Errorf("call %d %s = %q, want %q", calls, key, got, value)
				}
			}
			writeJSON(w, `{"access_token":"az-access","refresh_token":"az-refresh-new","expires_in":3599}`)
		},
	})
	request := OAuthRequest{
		Type: TypeAzureDevOps, Endpoint: server.URL, AllowLocal: true,
		ClientID: "az-client", ClientSecret: "az-secret",
		CallbackURL: "https://terrakube.example.com/callback/v1/vcs/cb-1",
		Code:        "az-code",
	}
	token, err := ExchangeOAuthCode(context.Background(), request)
	if err != nil {
		t.Fatalf("ExchangeOAuthCode() = %v", err)
	}
	if token.AccessToken != "az-access" || token.RefreshToken != "az-refresh-new" || token.ExpiresIn != 3599 {
		t.Fatalf("token = %+v", token)
	}
	request.RefreshToken = "az-refresh"
	refreshed, err := RefreshOAuthToken(context.Background(), request)
	if err != nil || refreshed.AccessToken != "az-access" || refreshed.RefreshToken != "az-refresh-new" {
		t.Fatalf("RefreshOAuthToken() = %+v, %v", refreshed, err)
	}
}

func TestOAuthRejectsPrivateEndpointWithoutAllowLocal(t *testing.T) {
	called := false
	server := newFakeProvider(t, map[string]func(http.ResponseWriter, *http.Request){
		"/login/oauth/access_token": func(w http.ResponseWriter, _ *http.Request) {
			called = true
			writeJSON(w, `{"access_token":"nope"}`)
		},
	})
	_, err := ExchangeOAuthCode(context.Background(), OAuthRequest{
		Type: TypeGitHub, Endpoint: server.URL,
		ClientID: "id", ClientSecret: "secret", Code: "code",
	})
	var vendorErr *Error
	if !errors.As(err, &vendorErr) || vendorErr.Status != http.StatusUnprocessableEntity {
		t.Fatalf("error = %v, want 422", err)
	}
	if called {
		t.Fatal("provider was called despite an unvalidated endpoint")
	}
}

func TestOAuthNetworkErrorDoesNotLeakSecrets(t *testing.T) {
	// A URL that parses and validates (127.0.0.1 is allowed) but refuses the
	// connection, so the failure comes from the transport.
	_, err := ExchangeOAuthCode(context.Background(), OAuthRequest{
		Type: TypeGitHub, Endpoint: "http://127.0.0.1:1", AllowLocal: true,
		ClientID: "client-id", ClientSecret: "super-secret", Code: "auth-code",
	})
	if err == nil {
		t.Fatal("ExchangeOAuthCode() = nil, want a connection error")
	}
	for _, secret := range []string{"super-secret", "auth-code"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("error leaks %q: %v", secret, err)
		}
	}
}

func TestOAuthUnsupportedType(t *testing.T) {
	if OAuthSupported("AZURE_SP_MI") || !OAuthSupported(TypeGitHub) {
		t.Fatal("OAuthSupported disagrees with upstream's switch")
	}
	if _, err := ExchangeOAuthCode(context.Background(), OAuthRequest{Type: "AZURE_SP_MI"}); err == nil {
		t.Fatal("ExchangeOAuthCode() accepted an unsupported type")
	}
	if _, err := RefreshOAuthToken(context.Background(), OAuthRequest{Type: TypeGitHub}); err == nil {
		t.Fatal("RefreshOAuthToken() accepted GitHub")
	}
}
