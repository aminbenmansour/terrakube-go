package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

const (
	impOrgID    = "11111111-1111-4111-8111-111111111111"
	impOtherID  = "22222222-2222-4222-8222-222222222222"
	impVcsID    = "33333333-3333-4333-8333-333333333333"
	impColID    = "44444444-4444-4444-8444-444444444444"
	impOtherCol = "55555555-5555-4555-8555-555555555555"
	impCol2ID   = "66666666-6666-4666-8666-666666666666"
	impHost     = "terrakube.example"
)

type importerStubStore struct {
	store.Querier
	mu sync.Mutex

	orgs             map[string]store.Organization
	vcs              map[string]store.Vc
	collections      map[string]store.Collection
	refs             []store.Reference
	workspaces       []store.CreateWorkspaceParams
	variables        []store.CreateVariableParams
	tags             []store.CreateTagParams
	workspaceTags    []store.CreateWorkspaceTagParams
	histories        []store.History
	updatedOutputs   []string
	tagByName        map[string]store.Tag
	failUpdateOutput error
}

func newImporterStubStore() *importerStubStore {
	return &importerStubStore{
		orgs: map[string]store.Organization{
			impOrgID:   {ID: impOrgID, Name: "dest-org"},
			impOtherID: {ID: impOtherID, Name: "other-org"},
		},
		vcs: map[string]store.Vc{
			impVcsID: {ID: impVcsID, Name: "github", OrganizationID: impOrgID},
		},
		collections: map[string]store.Collection{
			impColID:    {ID: impColID, Name: "shared", OrganizationID: impOrgID},
			impCol2ID:   {ID: impCol2ID, Name: "other", OrganizationID: impOrgID},
			impOtherCol: {ID: impOtherCol, Name: "foreign", OrganizationID: impOtherID},
		},
		tagByName: map[string]store.Tag{},
	}
}

func (s *importerStubStore) GetOrganization(_ context.Context, id string) (store.Organization, error) {
	o, ok := s.orgs[id]
	if !ok {
		return store.Organization{}, pgx.ErrNoRows
	}
	return o, nil
}

func (s *importerStubStore) GetVCS(_ context.Context, id string) (store.Vc, error) {
	v, ok := s.vcs[id]
	if !ok {
		return store.Vc{}, pgx.ErrNoRows
	}
	return v, nil
}

func (s *importerStubStore) CreateWorkspace(_ context.Context, arg store.CreateWorkspaceParams) (store.Workspace, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.workspaces = append(s.workspaces, arg)
	return store.Workspace{
		ID: arg.ID, Name: arg.Name, Description: arg.Description, Source: arg.Source,
		Branch: arg.Branch, Folder: arg.Folder, TerraformVersion: arg.TerraformVersion,
		IacType: arg.IacType, ExecutionMode: arg.ExecutionMode,
		OrganizationID: arg.OrganizationID, ProjectID: arg.ProjectID,
		AllowRemoteApply: arg.AllowRemoteApply, GlobalRemoteState: arg.GlobalRemoteState,
		ProjectRemoteState: arg.ProjectRemoteState, DefaultTemplate: arg.DefaultTemplate,
		RestrictApplyToConfiguredBranch: arg.RestrictApplyToConfiguredBranch,
		RequireApproveToApply:           arg.RequireApproveToApply,
		ModuleSshKey:                    arg.ModuleSshKey, SharedIds: arg.SharedIds,
		VcsID: arg.VcsID, SshID: arg.SshID, AgentID: arg.AgentID,
	}, nil
}

func (s *importerStubStore) GetCollection(_ context.Context, id string) (store.Collection, error) {
	c, ok := s.collections[id]
	if !ok {
		return store.Collection{}, pgx.ErrNoRows
	}
	return c, nil
}

func (s *importerStubStore) ListReferencesByWorkspace(_ context.Context, workspaceID string) ([]store.Reference, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []store.Reference
	for _, ref := range s.refs {
		if ref.WorkspaceID == workspaceID {
			out = append(out, ref)
		}
	}
	return out, nil
}

func (s *importerStubStore) CreateReference(_ context.Context, arg store.CreateReferenceParams) (store.Reference, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refs = append(s.refs, store.Reference{
		ID: arg.ID, Description: arg.Description, WorkspaceID: arg.WorkspaceID, CollectionID: arg.CollectionID,
	})
	return store.Reference{ID: arg.ID, Description: arg.Description, WorkspaceID: arg.WorkspaceID, CollectionID: arg.CollectionID}, nil
}

func (s *importerStubStore) CreateVariable(_ context.Context, arg store.CreateVariableParams) (store.Variable, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.variables = append(s.variables, arg)
	return store.Variable{
		ID: arg.ID, VariableKey: arg.VariableKey, VariableValue: arg.VariableValue,
		VariableDescription: arg.VariableDescription, VariableCategory: arg.VariableCategory,
		Sensitive: arg.Sensitive, Hcl: arg.Hcl, Incomplete: arg.Incomplete, WorkspaceID: arg.WorkspaceID,
	}, nil
}

func (s *importerStubStore) GetTagByName(_ context.Context, arg store.GetTagByNameParams) (store.Tag, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := arg.OrganizationID + "/"
	if arg.Name != nil {
		key += *arg.Name
	}
	tag, ok := s.tagByName[key]
	if !ok {
		return store.Tag{}, pgx.ErrNoRows
	}
	return tag, nil
}

func (s *importerStubStore) CreateTag(_ context.Context, arg store.CreateTagParams) (store.Tag, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tags = append(s.tags, arg)
	tag := store.Tag{ID: arg.ID, Name: arg.Name, OrganizationID: arg.OrganizationID}
	key := arg.OrganizationID + "/"
	if arg.Name != nil {
		key += *arg.Name
	}
	s.tagByName[key] = tag
	return tag, nil
}

func (s *importerStubStore) CreateWorkspaceTag(_ context.Context, arg store.CreateWorkspaceTagParams) (store.Workspacetag, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.workspaceTags = append(s.workspaceTags, arg)
	return store.Workspacetag{ID: arg.ID, TagID: arg.TagID, WorkspaceID: arg.WorkspaceID, TagValue: arg.TagValue}, nil
}

func (s *importerStubStore) CreateHistory(_ context.Context, arg store.CreateHistoryParams) (store.History, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := store.History{
		ID: arg.ID, WorkspaceID: arg.WorkspaceID, JobReference: arg.JobReference,
		Output: arg.Output, Serial: arg.Serial, Md5: arg.Md5, Lineage: arg.Lineage,
	}
	s.histories = append(s.histories, h)
	return h, nil
}

func (s *importerStubStore) UpdateHistoryOutput(_ context.Context, arg store.UpdateHistoryOutputParams) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failUpdateOutput != nil {
		return s.failUpdateOutput
	}
	if arg.Output != nil {
		s.updatedOutputs = append(s.updatedOutputs, *arg.Output)
	}
	for i := range s.histories {
		if s.histories[i].ID == arg.ID {
			s.histories[i].Output = arg.Output
		}
	}
	return nil
}

type importerStubStorage struct {
	mu      sync.Mutex
	objects map[string][]byte
	types   map[string]string
}

func newImporterStubStorage() *importerStubStorage {
	return &importerStubStorage{objects: map[string][]byte{}, types: map[string]string{}}
}

func (s *importerStubStorage) Put(_ context.Context, key string, r io.Reader, _ int64, contentType string) error {
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = b
	s.types[key] = contentType
	return nil
}

func (s *importerStubStorage) Get(context.Context, string) (io.ReadCloser, error) {
	return nil, storage.ErrNotFound
}

func (s *importerStubStorage) Delete(context.Context, string) error { return nil }
func (s *importerStubStorage) Stat(context.Context, string) (storage.Object, error) {
	return storage.Object{}, storage.ErrNotFound
}
func (s *importerStubStorage) Health(context.Context) error { return nil }

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func newImporterTestServer(t *testing.T, fn http.HandlerFunc) (*importerHandler, *httptest.Server, *importerStubStore, *importerStubStorage) {
	t.Helper()
	srv := httptest.NewServer(fn)
	t.Cleanup(srv.Close)

	st := newImporterStubStore()
	fs := newImporterStubStorage()
	h := newImporterHandler(Deps{
		Store:              st,
		Storage:            fs,
		Layout:             tfstate.NewLayout("local"),
		Logger:             slog.New(slog.NewTextHandler(io.Discard, nil)),
		Hostname:           impHost,
		ImporterAllowedURL: "https://app.terraform.io,https://custom.tfe.company.com/api/v2",
	})
	// Tests use fake hostnames; resolve them to a public address so the SSRF
	// guard passes, then dial the test server through the injected transport.
	h.resolve = func(context.Context, string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("93.184.216.34")}, nil
	}
	h.httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		clone := req.Clone(req.Context())
		clone.URL.Scheme = "http"
		clone.URL.Host = srv.Listener.Addr().String()
		clone.Host = srv.Listener.Addr().String()
		return srv.Client().Transport.RoundTrip(clone)
	})}
	h.sleep = func(context.Context, time.Duration) error { return nil }
	return h, srv, st, fs
}

func doImporterRequest(t *testing.T, h *importerHandler, method, target string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rdr = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, target, rdr)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.router().ServeHTTP(rec, req)
	return rec
}

func tfcHeaders(apiURL, token string) map[string]string {
	return map[string]string{
		"X-TFC-Url":    apiURL,
		"X-TFC-Token":  token,
		"Content-Type": "application/json",
	}
}

func TestImporterURLValidation(t *testing.T) {
	h := newImporterHandler(Deps{
		Logger:             slog.New(slog.NewTextHandler(io.Discard, nil)),
		ImporterAllowedURL: "https://app.terraform.io,https://custom.tfe.company.com/api/v2",
	})
	public := func(context.Context, string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("93.184.216.34")}, nil
	}
	h.resolve = public

	allowed := []string{
		"https://app.terraform.io",
		"https://app.terraform.io/api/v2",
		"https://custom.tfe.company.com/api/v2/workspaces/ws-1",
		"https://custom.tfe.company.com/api/v2",
	}
	for _, raw := range allowed {
		if err := h.validateImporterURL(t.Context(), raw); err != nil {
			t.Errorf("validateImporterURL(%q) = %v, want allowed", raw, err)
		}
	}

	rejected := []string{
		"",
		"   ",
		"not-a-valid-url",
		"ftp://app.terraform.io",
		"https://app.terraform.io@10.75.10.108:9097",
		"https://app.terraform.io.attacker.com",
		"https://evil.example.com",
		"https://app.terraform.io:8443",
		"https://custom.tfe.company.com/internal/admin",
		"https://custom.tfe.company.com/api/v20/workspaces",
	}
	for _, raw := range rejected {
		if err := h.validateImporterURL(t.Context(), raw); err == nil {
			t.Errorf("validateImporterURL(%q) = nil, want rejected", raw)
		}
	}

	resolvers := map[string][]net.IP{
		"http://127.0.0.1:8080":         {net.ParseIP("127.0.0.1")},
		"http://169.254.169.254/latest": {net.ParseIP("169.254.169.254")},
		"http://192.0.2.1":              {net.ParseIP("::1")},
		"http://198.51.100.1":           {net.ParseIP("0.0.0.0")},
		"http://203.0.113.1":            {net.ParseIP("224.0.0.1")},
	}
	for raw, ips := range resolvers {
		h.resolve = func(context.Context, string) ([]net.IP, error) { return ips, nil }
		h.allowedURLs = raw
		if err := h.validateImporterURL(t.Context(), raw); err == nil {
			t.Errorf("validateImporterURL(%q) with resolved %v = nil, want rejected", raw, ips)
		}
	}
	h.resolve = func(context.Context, string) ([]net.IP, error) { return nil, fmt.Errorf("no such host") }
	h.allowedURLs = "https://unresolved.example.com"
	if err := h.validateImporterURL(t.Context(), "https://unresolved.example.com"); err == nil {
		t.Error("unresolved host accepted, want rejected")
	}

	h.resolve = public
	h.allowedURLs = ""
	if err := h.validateImporterURL(t.Context(), "https://app.terraform.io"); err == nil {
		t.Error("blank allowlist accepted, want rejected")
	}
}

func TestImporterForbiddenMessages(t *testing.T) {
	h := newImporterHandler(Deps{
		Logger:             slog.New(slog.NewTextHandler(io.Discard, nil)),
		ImporterAllowedURL: "https://app.terraform.io",
	})
	h.resolve = func(context.Context, string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("93.184.216.34")}, nil
	}

	rec := doImporterRequest(t, h, http.MethodGet, "/workspaces?organization=org", nil, tfcHeaders("https://evil.example.com", "tok"))
	if rec.Code != http.StatusForbidden || rec.Body.String() != "[]" {
		t.Fatalf("GET workspaces disallowed = %d %q, want 403 []", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("GET workspaces 403 content-type = %q, want application/json", ct)
	}

	for _, tc := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/workspaces/ws-1/varsets", nil},
		{http.MethodGet, "/workspaces/ws-1/sensitive-variables", nil},
		{http.MethodPost, "/workspaces", map[string]any{}},
	} {
		rec := doImporterRequest(t, h, tc.method, tc.path, tc.body, tfcHeaders("https://evil.example.com", "tok"))
		if rec.Code != http.StatusForbidden || rec.Body.String() != importerInvalidURLMessage {
			t.Errorf("%s %s = %d %q, want 403 %q", tc.method, tc.path, rec.Code, rec.Body.String(), importerInvalidURLMessage)
		}
	}

	// Missing headers are a 400, as Spring's required @RequestHeader.
	rec = doImporterRequest(t, h, http.MethodGet, "/workspaces?organization=org", nil, nil)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("missing headers = %d, want 400", rec.Code)
	}
}

func TestImporterListWorkspacesPaginatesAndForwardsHeaders(t *testing.T) {
	var mu sync.Mutex
	var urls []string
	var authHeaders, contentTypes []string
	h, _, _, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		urls = append(urls, r.URL.String())
		authHeaders = append(authHeaders, r.Header.Get("Authorization"))
		contentTypes = append(contentTypes, r.Header.Get("Content-Type"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("page[number]") {
		case "1":
			_, _ = io.WriteString(w, `{"data":[{"id":"ws-1","type":"workspaces","attributes":{"name":"one","description":"d1","working-directory":"dir","terraform-version":"1.8.0","execution-mode":"remote","vcs-repo":{"identifier":"org/repo","service-provider":"github","repository-http-url":"https://github.com/org/repo","branch":"main"}}}],"meta":{"pagination":{"current-page":1,"next-page":2,"prev-page":null,"total-pages":2,"total-count":2}}}`)
		case "2":
			_, _ = io.WriteString(w, `{"data":[{"id":"ws-2","type":"workspaces","attributes":{"name":"two","description":null,"terraform-version":"1.9.0","execution-mode":"local"}}],"meta":{"pagination":{"current-page":2,"next-page":null,"prev-page":1,"total-pages":2,"total-count":2}}}`)
		default:
			http.Error(w, "bad page", http.StatusBadRequest)
		}
	})

	rec := doImporterRequest(t, h, http.MethodGet, "/workspaces?organization=my-org", nil, tfcHeaders("https://app.terraform.io/api/v2", "tok-123"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var got []struct {
		ID         string `json:"id"`
		Type       string `json:"type"`
		Attributes struct {
			Name             string `json:"name"`
			WorkingDirectory string `json:"working-directory"`
			TerraformVersion string `json:"terraform-version"`
			ExecutionMode    string `json:"execution-mode"`
		} `json:"attributes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v body=%s", err, rec.Body.String())
	}
	if len(got) != 2 || got[0].ID != "ws-1" || got[1].ID != "ws-2" || got[0].Attributes.WorkingDirectory != "dir" {
		t.Fatalf("workspaces = %+v", got)
	}
	if len(urls) != 2 || urls[0] != "/api/v2/organizations/my-org/workspaces?page%5Bsize%5D=50&page%5Bnumber%5D=1" || urls[1] != "/api/v2/organizations/my-org/workspaces?page%5Bsize%5D=50&page%5Bnumber%5D=2" {
		t.Fatalf("urls = %v", urls)
	}
	for i := range authHeaders {
		if authHeaders[i] != "Bearer tok-123" || contentTypes[i] != "application/vnd.api+json" {
			t.Errorf("request %d headers auth=%q ct=%q", i, authHeaders[i], contentTypes[i])
		}
	}
}

func TestImporterListWorkspacesEmptyBodyIsEmptyList(t *testing.T) {
	h, _, _, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	rec := doImporterRequest(t, h, http.MethodGet, "/workspaces?organization=my-org", nil, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK || rec.Body.String() != "[]" {
		t.Fatalf("status=%d body=%q, want 200 []", rec.Code, rec.Body.String())
	}
}

func TestImporterVarsetsPaginationAndFallbacks(t *testing.T) {
	h, _, _, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("page[number]") {
		case "1":
			_, _ = io.WriteString(w, `{"data":[null,{"id":"no-attrs","type":"varsets","attributes":null},{"id":"ws-varset","type":"varsets","attributes":{"name":"shared-prod"}},{"id":"blank-id","type":"varsets","attributes":{"name":"  "}}],"meta":{"pagination":{"next-page":2}}}`)
		case "2":
			_, _ = io.WriteString(w, `{"data":[{"id":"","type":"varsets","attributes":{}},{"id":"var-2","type":"varsets","attributes":{"name":"second"}}],"meta":{"pagination":{"next-page":null}}}`)
		default:
			http.Error(w, "unexpected", http.StatusBadRequest)
		}
	})
	rec := doImporterRequest(t, h, http.MethodGet, "/workspaces/ws-1/varsets", nil, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var got []map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := []map[string]string{
		{"id": "ws-varset", "name": "shared-prod"},
		{"id": "blank-id", "name": "Unnamed variable collection (blank-id)"},
		{"id": "", "name": "Unnamed variable collection"},
		{"id": "var-2", "name": "second"},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("varsets = %v, want %v", got, want)
	}
}

func TestImporterSensitiveVariablesPreview(t *testing.T) {
	h, _, _, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/workspaces/ws-1/vars" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[null,{"id":"plain","attributes":{"key":"PLAIN","value":"x","sensitive":false}},{"id":"nullattrs","attributes":null},{"id":"sec","attributes":{"key":"SECRET","value":"hidden","description":null,"category":"env","sensitive":true,"hcl":true}}]}`)
	})
	rec := doImporterRequest(t, h, http.MethodGet, "/workspaces/ws-1/sensitive-variables", nil, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0]["id"] != "sec" || got[0]["key"] != "SECRET" || got[0]["description"] != nil || got[0]["category"] != "env" || got[0]["hcl"] != true {
		t.Fatalf("sensitive preview = %#v", got)
	}
}

func TestImporterRetriesRateLimit(t *testing.T) {
	var mu sync.Mutex
	attempts := 0
	var slept []time.Duration
	h, _, _, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		attempts++
		n := attempts
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch n {
		case 1:
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
		case 2:
			w.WriteHeader(http.StatusTooManyRequests)
		case 3:
			_, _ = io.WriteString(w, `{"data":[]}`)
		}
	})
	h.sleep = func(_ context.Context, d time.Duration) error {
		mu.Lock()
		slept = append(slept, d)
		mu.Unlock()
		return nil
	}
	rec := doImporterRequest(t, h, http.MethodGet, "/workspaces?organization=org", nil, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if fmt.Sprint(slept) != fmt.Sprint([]time.Duration{7 * time.Second, 2 * time.Second}) {
		t.Fatalf("slept = %v, want [7s 2s]", slept)
	}
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}
}

func TestImporterFinalRateLimitPropagates(t *testing.T) {
	attempts := 0
	h, _, _, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.Header().Set("Retry-After", "bogus")
		} else {
			w.Header().Set("Retry-After", "5")
		}
		w.WriteHeader(http.StatusTooManyRequests)
	})
	var slept []time.Duration
	h.sleep = func(_ context.Context, d time.Duration) error { slept = append(slept, d); return nil }

	rec := doImporterRequest(t, h, http.MethodGet, "/workspaces/ws-1/varsets", nil, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusTooManyRequests || rec.Body.String() != importerRateLimitMessage {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Retry-After") != "5" {
		t.Errorf("Retry-After = %q, want 5", rec.Header().Get("Retry-After"))
	}
	if fmt.Sprint(slept) != fmt.Sprint([]time.Duration{time.Second, 2 * time.Second}) {
		t.Errorf("slept = %v, want [1s 2s]", slept)
	}
	if attempts != 3 {
		t.Errorf("attempts = %d, want 3", attempts)
	}
}

func TestImporterImportWorkspaceEndToEnd(t *testing.T) {
	missingID := "99999999-9999-4999-8999-999999999999"
	var stateCalls int
	h, _, st, fs := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/v2/workspaces/ws-source/vars":
			_, _ = io.WriteString(w, `{"data":[null,{"id":"n1","attributes":{"key":"A","value":"1","description":"desc","category":"env","sensitive":false,"hcl":true}},{"id":"s1","attributes":{"key":"SECRET","value":"remote-secret","sensitive":true,"category":"terraform"}},{"id":"s2","attributes":{"key":"BLANK","value":"remote-blank","sensitive":true,"category":"env"}},{"id":"s3","attributes":{"key":"SKIP","value":"remote-skip","sensitive":true,"category":"env"}}]}`)
		case r.URL.Path == "/api/v2/workspaces/ws-source/relationships/tags":
			_, _ = io.WriteString(w, `{"data":[{"id":"t1","attributes":{"name":"prod"}},{"id":"t2","attributes":{"name":"existing"}}]}`)
		case r.URL.Path == "/api/v2/workspaces/ws-source/current-state-version":
			_, _ = io.WriteString(w, `{"data":{"id":"sv","attributes":{"hosted-state-download-url":"https://state.example.test/raw","hosted-json-state-download-url":"https://state.example.test/json"}}}`)
		case r.URL.Path == "/raw":
			stateCalls++
			_, _ = io.WriteString(w, "{\"version\":4}\n")
		case r.URL.Path == "/json":
			stateCalls++
			_, _ = io.WriteString(w, "{\"format_version\":\"1.0\"}\n")
		default:
			http.Error(w, "not found "+r.URL.Path, http.StatusNotFound)
		}
	})
	// Pre-existing tag.
	st.tagByName[impOrgID+"/existing"] = store.Tag{ID: "tag-existing", OrganizationID: impOrgID, Name: strPtr("existing")}

	body := map[string]any{
		"id":                    "ws-source",
		"organizationId":        impOrgID,
		"organization":          "source-org",
		"vcsId":                 impVcsID,
		"branch":                nil,
		"folder":                "envs/prod",
		"terraformVersion":      "1.8.5",
		"name":                  "imported",
		"source":                "org/repo",
		"description":           "from TFC",
		"executionMode":         "local",
		"variableCollectionIds": []string{impColID, impColID, "not-a-uuid", missingID, impOtherCol},
		"sensitiveVariables":    []map[string]any{{"sourceVariableId": "s1", "value": "chosen"}, {"sourceVariableId": "s1", "value": "second"}, {"sourceVariableId": "s2", "value": ""}},
	}
	rec := doImporterRequest(t, h, http.MethodPost, "/workspaces", body, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if stores := st.workspaces; len(stores) != 1 {
		t.Fatalf("workspaces created = %d, want 1", len(stores))
	}
	ws := st.workspaces[0]
	if ws.Name != "imported" || ws.Description == nil || *ws.Description != "from TFC" ||
		ws.TerraformVersion == nil || *ws.TerraformVersion != "1.8.5" ||
		ws.ExecutionMode == nil || *ws.ExecutionMode != "local" || ws.IacType != "terraform" ||
		ws.Branch == nil || *ws.Branch != "main" || ws.Folder == nil || *ws.Folder != "envs/prod" ||
		ws.Source == nil || *ws.Source != "org/repo" || ws.VcsID == nil || *ws.VcsID != impVcsID ||
		ws.OrganizationID != impOrgID || !ws.GlobalRemoteState || ws.ProjectID != nil {
		t.Fatalf("workspace = %+v", ws)
	}
	if len(st.refs) != 1 || st.refs[0].CollectionID != impColID || st.refs[0].WorkspaceID != ws.ID ||
		st.refs[0].Description == nil || *st.refs[0].Description != "Reference created during Terraform Cloud import for collection shared" {
		t.Fatalf("refs = %+v", st.refs)
	}
	if len(st.variables) != 3 {
		t.Fatalf("variables = %d: %+v", len(st.variables), st.variables)
	}
	varsByKey := map[string]store.CreateVariableParams{}
	for _, v := range st.variables {
		varsByKey[v.VariableKey] = v
	}
	if v := varsByKey["A"]; v.VariableValue != "1" || v.VariableCategory != "ENV" || !v.Hcl || v.Sensitive || v.Incomplete {
		t.Errorf("A = %+v", v)
	}
	if v := varsByKey["SECRET"]; v.VariableValue != "chosen" || !v.Sensitive || v.Incomplete || v.VariableCategory != "TERRAFORM" {
		t.Errorf("SECRET = %+v", v)
	}
	if v := varsByKey["BLANK"]; v.VariableValue != "" || !v.Sensitive || !v.Incomplete {
		t.Errorf("BLANK = %+v", v)
	}
	if _, ok := varsByKey["SKIP"]; ok {
		t.Error("unselected sensitive variable was imported")
	}
	if len(st.tags) != 1 || st.tags[0].Name == nil || *st.tags[0].Name != "prod" {
		t.Fatalf("tags = %+v", st.tags)
	}
	if len(st.workspaceTags) != 2 {
		t.Fatalf("workspace tags = %+v", st.workspaceTags)
	}
	if len(st.histories) != 1 {
		t.Fatalf("histories = %+v", st.histories)
	}
	hist := st.histories[0]
	if hist.Serial != 1 || hist.Md5 != "0" || hist.Lineage != "0" || hist.JobReference != nil || hist.WorkspaceID != ws.ID {
		t.Fatalf("history = %+v", hist)
	}
	wantOutput := "https://" + impHost + "/tfstate/v1/organization/" + impOrgID + "/workspace/" + ws.ID + "/state/" + hist.ID + ".json"
	if len(st.updatedOutputs) != 1 || st.updatedOutputs[0] != wantOutput {
		t.Fatalf("updated outputs = %v, want %q", st.updatedOutputs, wantOutput)
	}
	if stateCalls != 2 {
		t.Fatalf("state downloads = %d, want 2", stateCalls)
	}
	files := fs.objects
	if string(files["backend/"+impOrgID+"/"+ws.ID+"/terraform.tfstate"]) != `{"version":4}` {
		t.Errorf("current state = %q", files["backend/"+impOrgID+"/"+ws.ID+"/terraform.tfstate"])
	}
	if string(files["state/"+impOrgID+"/"+ws.ID+"/state/"+hist.ID+".raw.json"]) != `{"version":4}` {
		t.Errorf("raw state = %q", files["state/"+impOrgID+"/"+ws.ID+"/state/"+hist.ID+".raw.json"])
	}
	if string(files["state/"+impOrgID+"/"+ws.ID+"/state/"+hist.ID+".json"]) != `{"format_version":"1.0"}` {
		t.Errorf("json state = %q", files["state/"+impOrgID+"/"+ws.ID+"/state/"+hist.ID+".json"])
	}
	wantPrefix := "<li>Workspace created successfully.</li>" +
		"<li>Variable collections linked successfully: 1</li>" +
		"<li><b>Warning:</b> Skipped invalid variable collection ID: not-a-uuid</li>" +
		"<li><b>Warning:</b> Variable collection was not found: " + missingID + "</li>" +
		"<li><b>Warning:</b> Skipped variable collection outside the destination organization: " + impOtherCol + "</li>" +
		"<li>Variables imported successfully.</li>" +
		"<li><b>Warning:</b> Imported 1 sensitive variable(s) without a value. They were marked incomplete and must be completed before a run can start.</li>" +
		"<li>Discarded 1 sensitive variable(s) during import.</li>" +
		"<li>Tags imported successfully.</li>" +
		"<li>State imported successfully.</li>"
	if rec.Body.String() != wantPrefix {
		t.Fatalf("result body =\n%q\nwant\n%q", rec.Body.String(), wantPrefix)
	}
}

func TestImporterImportNoStateAndNoCollections(t *testing.T) {
	h, _, st, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/workspaces/ws-source/vars":
			_, _ = io.WriteString(w, `{"data":[]}`)
		case "/api/v2/workspaces/ws-source/relationships/tags":
			_, _ = io.WriteString(w, `{"data":[]}`)
		case "/api/v2/workspaces/ws-source/current-state-version":
			w.WriteHeader(http.StatusNotFound)
		default:
			http.Error(w, "unexpected", http.StatusNotFound)
		}
	})
	body := map[string]any{
		"id": "ws-source", "organizationId": impOrgID, "name": "remote-only",
		"executionMode": "remote", "variableCollectionIds": []string{},
	}
	rec := doImporterRequest(t, h, http.MethodPost, "/workspaces", body, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	ws := st.workspaces[0]
	if ws.Branch == nil || *ws.Branch != "remote-content" || ws.Source == nil || *ws.Source != "empty" || ws.Folder != nil || ws.VcsID != nil {
		t.Fatalf("workspace = %+v", ws)
	}
	if ws.ExecutionMode == nil || *ws.ExecutionMode != "remote" {
		t.Fatalf("execution mode = %v", ws.ExecutionMode)
	}
	want := "<li>Workspace created successfully.</li>" +
		"<li>No variable collections selected.</li>" +
		"<li>No variables to import.</li>" +
		"<li>No tags to import.</li>" +
		"<li>No state to import.</li>"
	if rec.Body.String() != want {
		t.Fatalf("body = %q, want %q", rec.Body.String(), want)
	}
	if len(st.histories) != 0 {
		t.Fatalf("histories = %v, want none", st.histories)
	}
}

func TestImporterJSONStateFailureIsWarning(t *testing.T) {
	h, _, st, fs := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/workspaces/ws-source/vars":
			_, _ = io.WriteString(w, `{"data":[]}`)
		case "/api/v2/workspaces/ws-source/relationships/tags":
			_, _ = io.WriteString(w, `{"data":[]}`)
		case "/api/v2/workspaces/ws-source/current-state-version":
			_, _ = io.WriteString(w, `{"data":{"attributes":{"hosted-state-download-url":"https://state.example.test/raw","hosted-json-state-download-url":"https://state.example.test/json"}}}`)
		case "/raw":
			_, _ = io.WriteString(w, `{"version":4}`)
		case "/json":
			http.Error(w, "broken <json>", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	})
	body := map[string]any{"id": "ws-source", "organizationId": impOrgID, "name": "json-warn"}
	rec := doImporterRequest(t, h, http.MethodPost, "/workspaces", body, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	bodyText := rec.Body.String()
	if !strings.HasPrefix(bodyText, "<li>Workspace created successfully.</li><li>No variable collections selected.</li><li>No variables to import.</li><li>No tags to import.</li><li>State imported successfully.</li>") {
		t.Fatalf("body prefix = %q", bodyText)
	}
	if !strings.Contains(bodyText, "<li><b>Warning:</b> The JSON state file was not available.") ||
		!strings.Contains(bodyText, "<a href='https://developer.hashicorp.com/terraform/cloud-docs/api-docs/state-versions' >This feature is accessible for workspaces utilizing Terraform v1.3.0 or later.</a> Error:") ||
		!strings.Contains(bodyText, "broken &lt;json&gt;") {
		t.Fatalf("missing JSON warning: %q", bodyText)
	}
	hist := st.histories[0]
	if string(fs.objects["state/"+impOrgID+"/"+st.workspaces[0].ID+"/state/"+hist.ID+".raw.json"]) != `{"version":4}` {
		t.Errorf("raw state not uploaded")
	}
}

func TestImporterRawStateFailureReturnsEarly(t *testing.T) {
	h, _, st, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/workspaces/ws-source/vars":
			_, _ = io.WriteString(w, `{"data":[]}`)
		case "/api/v2/workspaces/ws-source/relationships/tags":
			_, _ = io.WriteString(w, `{"data":[]}`)
		case "/api/v2/workspaces/ws-source/current-state-version":
			_, _ = io.WriteString(w, `{"data":{"attributes":{"hosted-state-download-url":"https://state.example.test/raw","hosted-json-state-download-url":"https://state.example.test/json"}}}`)
		case "/raw":
			http.Error(w, "state gone", http.StatusBadGateway)
		default:
			http.Error(w, "unexpected", http.StatusNotFound)
		}
	})
	body := map[string]any{"id": "ws-source", "organizationId": impOrgID, "name": "raw-fail"}
	rec := doImporterRequest(t, h, http.MethodPost, "/workspaces", body, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	bodyText := rec.Body.String()
	if !strings.HasPrefix(bodyText, "<li>Workspace created successfully.</li><li>No variable collections selected.</li><li>No variables to import.</li><li>No tags to import.</li><li>There was an error importing the state:") || strings.Contains(bodyText, "State imported successfully") {
		t.Fatalf("body = %q", bodyText)
	}
	if len(st.histories) != 1 {
		t.Fatalf("histories = %d, want 1", len(st.histories))
	}
}

func TestImporterStateDownloadRedirectToInternalIsBlocked(t *testing.T) {
	h, _, _, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/workspaces/ws-source/vars":
			_, _ = io.WriteString(w, `{"data":[]}`)
		case "/api/v2/workspaces/ws-source/relationships/tags":
			_, _ = io.WriteString(w, `{"data":[]}`)
		case "/api/v2/workspaces/ws-source/current-state-version":
			_, _ = io.WriteString(w, `{"data":{"attributes":{"hosted-state-download-url":"https://state.example.test/raw","hosted-json-state-download-url":"https://state.example.test/json"}}}`)
		case "/raw":
			http.Redirect(w, r, "http://169.254.169.254/latest/meta-data", http.StatusFound)
		default:
			http.Error(w, "unexpected", http.StatusNotFound)
		}
	})
	base := h.resolve
	h.resolve = func(ctx context.Context, host string) ([]net.IP, error) {
		if host == "169.254.169.254" {
			return []net.IP{net.ParseIP("169.254.169.254")}, nil
		}
		if host == "state.example.test" {
			return []net.IP{net.ParseIP("93.184.216.34")}, nil
		}
		return base(ctx, host)
	}
	body := map[string]any{"id": "ws-source", "organizationId": impOrgID, "name": "redirect-block"}
	rec := doImporterRequest(t, h, http.MethodPost, "/workspaces", body, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "There was an error importing the state:") ||
		strings.Contains(rec.Body.String(), "State imported successfully") {
		t.Fatalf("redirect to metadata was not blocked: %q", rec.Body.String())
	}
}

func TestImporterMissingOrganizationReturnsHTMLWorkspaceError(t *testing.T) {
	h, _, st, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "should not be called", http.StatusInternalServerError)
	})
	body := map[string]any{"id": "ws-source", "organizationId": uuid.NewString(), "name": "x"}
	rec := doImporterRequest(t, h, http.MethodPost, "/workspaces", body, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(st.workspaces) != 0 || !strings.HasPrefix(rec.Body.String(), "<li>There was an error creating the workspace:") {
		t.Fatalf("body=%q workspaces=%d", rec.Body.String(), len(st.workspaces))
	}
}

// Ensure the fake storage implements the interface at compile time.
var _ storage.Backend = (*importerStubStorage)(nil)

var _ = url.Parse

func TestImporterRawStateRateLimitPropagatesWithoutRetry(t *testing.T) {
	rawAttempts := 0
	h, _, _, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/workspaces/ws-source/vars":
			_, _ = io.WriteString(w, `{"data":[]}`)
		case "/api/v2/workspaces/ws-source/relationships/tags":
			_, _ = io.WriteString(w, `{"data":[]}`)
		case "/api/v2/workspaces/ws-source/current-state-version":
			_, _ = io.WriteString(w, `{"data":{"attributes":{"hosted-state-download-url":"https://state.example.test/raw","hosted-json-state-download-url":"https://state.example.test/json"}}}`)
		case "/raw":
			rawAttempts++
			w.Header().Set("Retry-After", "4")
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			http.NotFound(w, r)
		}
	})
	var slept []time.Duration
	h.sleep = func(_ context.Context, d time.Duration) error { slept = append(slept, d); return nil }
	body := map[string]any{"id": "ws-source", "organizationId": impOrgID, "name": "state-429"}
	rec := doImporterRequest(t, h, http.MethodPost, "/workspaces", body, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusTooManyRequests || rec.Body.String() != importerRateLimitMessage {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Retry-After") != "4" {
		t.Errorf("Retry-After = %q, want 4", rec.Header().Get("Retry-After"))
	}
	if rawAttempts != 1 || len(slept) != 0 {
		t.Errorf("attempts = %d, slept = %v; want one attempt and no retry", rawAttempts, slept)
	}
}

func TestImporterListWorkspacesPreservesNullEntries(t *testing.T) {
	h, _, _, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[null,{"id":"ws-1","type":"workspaces","attributes":{"name":"one"}}]}`)
	})
	rec := doImporterRequest(t, h, http.MethodGet, "/workspaces?organization=org", nil, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var entries []json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || string(entries[0]) != "null" || !strings.Contains(string(entries[1]), `"id":"ws-1"`) {
		t.Fatalf("entries = %s", rec.Body.String())
	}
}

func TestImporterRequiresAuthentication(t *testing.T) {
	h := newImporterHandler(Deps{
		Logger:             slog.New(slog.NewTextHandler(io.Discard, nil)),
		AuthToken:          "secret-token",
		ImporterAllowedURL: "https://app.terraform.io",
	})
	rec := doImporterRequest(t, h, http.MethodGet, "/workspaces?organization=org", nil, map[string]string{
		"X-TFC-Url":   "https://evil.example.com",
		"X-TFC-Token": "tok",
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no auth status = %d, body=%s", rec.Code, rec.Body.String())
	}
	rec = doImporterRequest(t, h, http.MethodGet, "/workspaces?organization=org", nil, map[string]string{
		"Authorization": "Bearer secret-token",
		"X-TFC-Url":     "https://evil.example.com",
		"X-TFC-Token":   "tok",
	})
	if rec.Code != http.StatusForbidden || rec.Body.String() != "[]" {
		t.Fatalf("with auth status=%d body=%q, want 403 []", rec.Code, rec.Body.String())
	}
}

func TestImporterCrossOriginRedirectDropsAuthorization(t *testing.T) {
	var gotAuth string
	h, _, _, _ := newImporterTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/raw":
			http.Redirect(w, r, "https://other.example.test/raw2", http.StatusFound)
		case "/raw2":
			gotAuth = r.Header.Get("Authorization")
			_, _ = io.WriteString(w, `{"version":4}`)
		default:
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/api/v2/workspaces/ws-source/vars":
				_, _ = io.WriteString(w, `{"data":[]}`)
			case "/api/v2/workspaces/ws-source/relationships/tags":
				_, _ = io.WriteString(w, `{"data":[]}`)
			case "/api/v2/workspaces/ws-source/current-state-version":
				_, _ = io.WriteString(w, `{"data":{"attributes":{"hosted-state-download-url":"https://state.example.test/raw","hosted-json-state-download-url":"https://state.example.test/json"}}}`)
			case "/json":
				_, _ = io.WriteString(w, `{"format_version":"1.0"}`)
			default:
				http.NotFound(w, r)
			}
		}
	})
	body := map[string]any{"id": "ws-source", "organizationId": impOrgID, "name": "redirect-auth"}
	rec := doImporterRequest(t, h, http.MethodPost, "/workspaces", body, tfcHeaders("https://app.terraform.io/api/v2", "tok"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotAuth != "" {
		t.Fatalf("cross-origin redirect kept Authorization=%q", gotAuth)
	}
}
