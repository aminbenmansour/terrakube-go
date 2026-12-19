package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const proxyWS = "71000000-0000-0000-0000-000000000001"

type proxyStub struct {
	*stubQuerier
	variables []store.Variable
}

func (s *proxyStub) ListVariablesByWorkspace(_ context.Context, workspaceID string) ([]store.Variable, error) {
	var out []store.Variable
	for _, variable := range s.variables {
		if variable.WorkspaceID == workspaceID {
			out = append(out, variable)
		}
	}
	return out, nil
}

type rewriteTransport struct {
	target *url.URL
	calls  *atomic.Int32
}

func (rt rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme = rt.target.Scheme
	clone.URL.Host = rt.target.Host
	clone.Host = ""
	rt.calls.Add(1)
	return http.DefaultTransport.RoundTrip(clone)
}

func proxyTestAPI(q store.Querier, target *url.URL, calls *atomic.Int32) http.Handler {
	var client *http.Client
	if target != nil {
		client = &http.Client{Transport: rewriteTransport{target: target, calls: calls}}
	}
	return NewProxy(Deps{
		Store:       q,
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		Verifiers:   []auth.Verifier{groupVerifier{}},
		AdminGroup:  "TERRAKUBE_ADMIN",
		ProxyClient: client,
	})
}

func proxyStubQuerier() *proxyStub {
	return &proxyStub{stubQuerier: &stubQuerier{
		org: store.Organization{ID: authzOrg, Name: "acme"},
		workspaces: []store.Workspace{{
			ID: proxyWS, OrganizationID: authzOrg, Name: "app",
		}},
		globals: []store.Globalvar{
			{ID: "glob-region", OrganizationID: authzOrg, VariableKey: "REGION", VariableValue: "global-us"},
			{ID: "glob-tag", OrganizationID: authzOrg, VariableKey: "TAG", VariableValue: "v1"},
			{ID: "glob-only", OrganizationID: authzOrg, VariableKey: "GLOBAL_ONLY", VariableValue: "from-global"},
		},
		teams: []store.Team{
			{Name: "admins", OrganizationID: authzOrg, Role: strPtr("admin")},
			{Name: "readers", OrganizationID: authzOrg, Role: strPtr("read")},
		},
	}, variables: []store.Variable{
		{ID: "var-region", WorkspaceID: proxyWS, VariableKey: "REGION", VariableValue: "ws-us", Sensitive: false},
		{ID: "var-secret", WorkspaceID: proxyWS, VariableKey: "SECRET", VariableValue: "s3cr3t", Sensitive: true},
	}}
}

func proxyRequest(h http.Handler, method, path, groups string, params url.Values, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path+"?"+params.Encode(), strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	if groups != "" {
		request.Header.Set("Authorization", "Bearer groups:"+groups)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, request)
	return rec
}

func TestProxyForwardsWithInterpolatedURLHeadersAndBody(t *testing.T) {
	type captured struct {
		method, path, rawQuery, body, token, static string
	}
	got := make(chan captured, 2)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got <- captured{
			method: r.Method, path: r.URL.Path, rawQuery: r.URL.RawQuery,
			body: string(body), token: r.Header.Get("X-Token"), static: r.Header.Get("X-Static"),
		}
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("accepted"))
	}))
	t.Cleanup(upstream.Close)
	target, _ := url.Parse(upstream.URL)
	var calls atomic.Int32
	q := proxyStubQuerier()
	h := proxyTestAPI(q, target, &calls)

	params := url.Values{
		"workspaceId":  {proxyWS},
		"targetUrl":    {"http://192.0.2.10:8080/echo/{{var.REGION}}?tag={{var.TAG}}&same={{var.GLOBAL_ONLY}}"},
		"proxyheaders": {`{"X-Token":"{{var.SECRET}}","X-Static":"plain"}`},
	}
	rec := proxyRequest(h, http.MethodPost, "/echo", "admins", params,
		`{"proxyBody":"secret={{var.SECRET}}&region={{var.REGION}}"}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202; body = %s", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != "accepted" {
		t.Fatalf("body = %q, want accepted", rec.Body.String())
	}
	if calls.Load() != 1 {
		t.Fatalf("upstream calls = %d, want 1", calls.Load())
	}
	c := <-got
	if c.method != http.MethodPost || c.path != "/echo/ws-us" || c.rawQuery != "tag=v1&same=from-global" {
		t.Errorf("request = %+v", c)
	}
	if c.token != "s3cr3t" || c.static != "plain" {
		t.Errorf("headers = token %q static %q", c.token, c.static)
	}
	if c.body != "secret=s3cr3t&region=ws-us" {
		t.Errorf("body = %q", c.body)
	}

	// Without a proxyBody field the original body is forwarded unchanged.
	raw := `{"token":"{{var.SECRET}}"}`
	rec = proxyRequest(h, http.MethodPut, "/other", "admins", params, raw)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202; body = %s", rec.Code, rec.Body.String())
	}
	c = <-got
	if c.method != http.MethodPut || c.path != "/echo/ws-us" || c.body != raw {
		t.Errorf("second request = %+v, want raw body preserved", c)
	}
}

func TestProxyBlocksSensitiveVariableInURL(t *testing.T) {
	var calls atomic.Int32
	q := proxyStubQuerier()
	h := proxyTestAPI(q, &url.URL{Scheme: "http", Host: "127.0.0.1:1"}, &calls)
	params := url.Values{
		"workspaceId": {proxyWS},
		"targetUrl":   {"http://192.0.2.10:8080/echo?token={{var.SECRET}}"},
	}
	rec := proxyRequest(h, http.MethodGet, "/echo", "admins", params, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
	}
	want := "Interpolation of sensitive variable 'SECRET' into URL is strictly forbidden"
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body.String(), want)
	}
	if calls.Load() != 0 {
		t.Fatalf("upstream calls = %d, want none", calls.Load())
	}
}

func TestProxyBlocksSSRFDestination(t *testing.T) {
	var calls atomic.Int32
	q := proxyStubQuerier()
	h := proxyTestAPI(q, &url.URL{Scheme: "http", Host: "127.0.0.1:1"}, &calls)
	for _, targetURL := range []string{
		"http://169.254.169.254/latest/meta-data",
		"http://127.0.0.1:8080/internal",
		"file:///etc/passwd",
	} {
		params := url.Values{"workspaceId": {proxyWS}, "targetUrl": {targetURL}}
		rec := proxyRequest(h, http.MethodGet, "/echo", "admins", params, "")
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s: status = %d, want 403; body = %s", targetURL, rec.Code, rec.Body.String())
		}
		if rec.Body.String() != "Target URL destination is not allowed" {
			t.Errorf("%s: body = %q", targetURL, rec.Body.String())
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("upstream calls = %d, want none", calls.Load())
	}
}

func TestProxyRejectsMalformedHeadersAndParameters(t *testing.T) {
	q := proxyStubQuerier()
	var calls atomic.Int32
	h := proxyTestAPI(q, &url.URL{Scheme: "http", Host: "127.0.0.1:1"}, &calls)
	base := func() url.Values {
		return url.Values{"workspaceId": {proxyWS}, "targetUrl": {"http://192.0.2.10:8080/echo"}}
	}

	params := base()
	params.Set("proxyheaders", "not-json")
	rec := proxyRequest(h, http.MethodGet, "/echo", "admins", params, "")
	if rec.Code != http.StatusBadRequest || rec.Body.String() != "Invalid proxyheaders format" {
		t.Errorf("bad headers: status = %d body = %q", rec.Code, rec.Body.String())
	}

	rec = proxyRequest(h, http.MethodGet, "/echo", "admins", url.Values{"workspaceId": {proxyWS}}, "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("missing targetUrl: status = %d, want 400", rec.Code)
	}
	rec = proxyRequest(h, http.MethodGet, "/echo", "admins", url.Values{"targetUrl": {"http://192.0.2.10/"}}, "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("missing workspaceId: status = %d, want 400", rec.Code)
	}
	rec = proxyRequest(h, http.MethodGet, "/echo", "admins",
		url.Values{"workspaceId": {"not-a-uuid"}, "targetUrl": {"http://192.0.2.10/"}}, "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("bad workspaceId: status = %d, want 400", rec.Code)
	}

	// POST consumes JSON and form bodies only, like upstream's consumes clause.
	postParams := base()
	for _, contentType := range []string{"", "text/plain"} {
		postReq := httptest.NewRequest(http.MethodPost, "/echo?"+postParams.Encode(), strings.NewReader(`{}`))
		postReq.Header.Set("Authorization", "Bearer groups:admins")
		if contentType != "" {
			postReq.Header.Set("Content-Type", contentType)
		}
		postRec := httptest.NewRecorder()
		h.ServeHTTP(postRec, postReq)
		if postRec.Code != http.StatusUnsupportedMediaType {
			t.Errorf("POST content type %q: status = %d, want 415", contentType, postRec.Code)
		}
	}
	for _, contentType := range []string{"application/json; charset=utf-8", "application/x-www-form-urlencoded"} {
		postReq := httptest.NewRequest(http.MethodPost, "/echo?"+postParams.Encode(), strings.NewReader(`{}`))
		postReq.Header.Set("Authorization", "Bearer groups:admins")
		postReq.Header.Set("Content-Type", contentType)
		postRec := httptest.NewRecorder()
		h.ServeHTTP(postRec, postReq)
		if postRec.Code != http.StatusInternalServerError {
			t.Errorf("POST content type %q: status = %d, want it past media-type check (500); body = %q",
				contentType, postRec.Code, postRec.Body.String())
		}
	}
}

func TestProxyPermissionChecks(t *testing.T) {
	q := proxyStubQuerier()
	q.access = []store.Access{{ID: "acc-1", Name: "workspace-team", WorkspaceID: proxyWS, Role: strPtr("admin")}}
	h := proxyTestAPI(q, &url.URL{Scheme: "http", Host: "127.0.0.1:1"}, nil)
	params := url.Values{"workspaceId": {proxyWS}, "targetUrl": {"http://169.254.169.254/latest/meta-data"}}

	tests := []struct {
		name   string
		groups string
		want   int
	}{
		{"organization admin is allowed", "admins", http.StatusForbidden}, // reaches SSRF check, not permission
		{"workspace access admin is allowed", "workspace-team", http.StatusForbidden},
		{"instance owner is allowed", "TERRAKUBE_ADMIN", http.StatusForbidden},
		{"read role is denied", "readers", http.StatusForbidden},
		{"non-member is denied", "strangers", http.StatusForbidden},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rec := proxyRequest(h, http.MethodGet, "/echo", test.groups, params, "")
			if rec.Code != test.want {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, test.want, rec.Body.String())
			}
			if test.name == "read role is denied" || test.name == "non-member is denied" {
				if !strings.Contains(rec.Body.String(), "Permission Denied") {
					t.Fatalf("body = %s, want permission denial", rec.Body.String())
				}
			} else if rec.Body.String() != "Target URL destination is not allowed" {
				t.Fatalf("body = %q, want it to pass permission and reach the SSRF check", rec.Body.String())
			}
		})
	}
}

func TestProxyRequiresAuthentication(t *testing.T) {
	h := proxyTestAPI(proxyStubQuerier(), &url.URL{Scheme: "http", Host: "127.0.0.1:1"}, nil)
	params := url.Values{"workspaceId": {proxyWS}, "targetUrl": {"http://192.0.2.10/"}}
	rec := proxyRequest(h, http.MethodGet, "/echo", "", params, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body = %s", rec.Code, rec.Body.String())
	}
	if !json.Valid(rec.Body.Bytes()) {
		t.Errorf("body is not JSON: %s", rec.Body.String())
	}
}

func TestProxyMountedRouterForwardsSubpaths(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("mounted-" + r.URL.Path))
	}))
	t.Cleanup(upstream.Close)
	target, _ := url.Parse(upstream.URL)
	var calls atomic.Int32
	q := proxyStubQuerier()
	root := chi.NewRouter()
	root.Mount("/proxy/v1", proxyTestAPI(q, target, &calls))

	params := url.Values{"workspaceId": {proxyWS}, "targetUrl": {"http://192.0.2.10:8080/any/deep/path"}}
	rec := proxyRequest(root, http.MethodGet, "/proxy/v1/any/deep/path", "admins", params, "")
	if rec.Code != http.StatusOK || rec.Body.String() != "mounted-/any/deep/path" {
		t.Fatalf("status = %d body = %q", rec.Code, rec.Body.String())
	}
	if calls.Load() != 1 {
		t.Fatalf("upstream calls = %d, want 1", calls.Load())
	}
}

func TestProxyAllowsProjectAccessAndRejectsMissingWorkspace(t *testing.T) {
	q := proxyStubQuerier()
	const projectID = "71000000-0000-0000-0000-000000000002"
	q.workspaces[0].ProjectID = strPtr(projectID)
	q.projects = []store.Project{{ID: projectID, OrganizationID: authzOrg}}
	q.projectAccess = []store.ProjectAccess{
		{ID: "pa-1", Name: strPtr("project-admins"), ProjectID: projectID, Role: strPtr("admin")},
		{ID: "pa-2", Name: strPtr("project-readers"), ProjectID: projectID, Role: strPtr("read")},
	}
	h := proxyTestAPI(q, &url.URL{Scheme: "http", Host: "127.0.0.1:1"}, nil)
	params := url.Values{"workspaceId": {proxyWS}, "targetUrl": {"http://169.254.169.254/latest/meta-data"}}

	rec := proxyRequest(h, http.MethodGet, "/echo", "project-admins", params, "")
	if rec.Code != http.StatusForbidden || rec.Body.String() != "Target URL destination is not allowed" {
		t.Fatalf("project admin: status = %d body = %q, want it to pass permission", rec.Code, rec.Body.String())
	}
	rec = proxyRequest(h, http.MethodGet, "/echo", "project-readers", params, "")
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "Permission Denied") {
		t.Fatalf("project reader: status = %d body = %q, want permission denial", rec.Code, rec.Body.String())
	}

	missing := url.Values{
		"workspaceId": {"71000000-0000-0000-0000-000000000099"},
		"targetUrl":   {"http://192.0.2.10/"},
	}
	rec = proxyRequest(h, http.MethodGet, "/echo", "admins", missing, "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("missing workspace: status = %d, want 403", rec.Code)
	}
}

func TestProxyForwardsUpstreamStatusAndNetworkFailure(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("missing upstream"))
	}))
	t.Cleanup(upstream.Close)
	target, _ := url.Parse(upstream.URL)
	var calls atomic.Int32
	q := proxyStubQuerier()
	h := proxyTestAPI(q, target, &calls)
	params := url.Values{"workspaceId": {proxyWS}, "targetUrl": {"http://192.0.2.10:8080/missing"}}
	rec := proxyRequest(h, http.MethodGet, "/missing", "admins", params, "")
	if rec.Code != http.StatusNotFound || rec.Body.String() != "missing upstream" {
		t.Fatalf("status = %d body = %q, want upstream 404 passed through", rec.Code, rec.Body.String())
	}

	var logs bytes.Buffer
	failing := NewProxy(Deps{
		Store:      q,
		Logger:     slog.New(slog.NewTextHandler(&logs, nil)),
		Verifiers:  []auth.Verifier{groupVerifier{}},
		AdminGroup: "TERRAKUBE_ADMIN",
		ProxyClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("dial refused")
		})},
	})
	failParams := url.Values{"workspaceId": {proxyWS}, "targetUrl": {"http://192.0.2.10:8080/secret-path?token=hidden"}}
	rec = proxyRequest(failing, http.MethodGet, "/echo", "admins", failParams, "")
	if rec.Code != http.StatusInternalServerError || rec.Body.String() != "Error forwarding request" {
		t.Fatalf("network failure: status = %d body = %q", rec.Code, rec.Body.String())
	}
	if strings.Contains(logs.String(), "hidden") || strings.Contains(logs.String(), "secret-path") {
		t.Fatalf("failure log leaks target URL: %s", logs.String())
	}
}

func TestProxyDoesNotFollowRedirects(t *testing.T) {
	var followed atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/followed" {
			followed.Add(1)
			_, _ = w.Write([]byte("followed"))
			return
		}
		http.Redirect(w, r, "/followed", http.StatusFound)
	}))
	t.Cleanup(upstream.Close)
	target, _ := url.Parse(upstream.URL)
	var calls atomic.Int32
	q := proxyStubQuerier()
	h := proxyTestAPI(q, target, &calls)
	params := url.Values{"workspaceId": {proxyWS}, "targetUrl": {"http://192.0.2.10:8080/redirect"}}
	rec := proxyRequest(h, http.MethodGet, "/redirect", "admins", params, "")
	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302 passthrough; body = %q", rec.Code, rec.Body.String())
	}
	if followed.Load() != 0 {
		t.Fatalf("redirect was followed %d times", followed.Load())
	}
}

func TestInterpolateProxyBody(t *testing.T) {
	vars := map[string]proxyVar{
		"REGION": {value: "us-east-1"},
		"SECRET": {value: "s3cr3t", sensitive: true},
	}
	cases := []struct {
		name, raw string
		want      string
		ok        bool
	}{
		{"string proxyBody", `{"proxyBody":"token={{var.SECRET}}&unknown={{var.NOPE}}"}`, "token=s3cr3t&unknown={{var.NOPE}}", true},
		{"numeric proxyBody", `{"proxyBody":42}`, "42", true},
		{"boolean proxyBody", `{"proxyBody":true}`, "true", true},
		{"object proxyBody", `{"proxyBody":{"nested":1}}`, "", true},
		{"null proxyBody", `{"proxyBody":null}`, "null", true},
		{"no proxyBody", `{"other":"{{var.REGION}}"}`, `{"other":"{{var.REGION}}"}`, false},
		{"invalid json", `not-json`, "not-json", false},
		{"invalid percent escape", `{"proxyBody":"100%"}`, `{"proxyBody":"100%"}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := interpolateProxyBody(tc.raw, vars)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("interpolateProxyBody(%q) = (%q, %v), want (%q, %v)", tc.raw, got, ok, tc.want, tc.ok)
			}
		})
	}
}
