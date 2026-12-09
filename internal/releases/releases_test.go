package releases

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newTestHandler(t *testing.T, url string, ttl time.Duration, clock *time.Time) http.Handler {
	t.Helper()
	return Handler(Deps{
		URL:    url,
		TTL:    ttl,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		now:    func() time.Time { return *clock },
	})
}

func get(t *testing.T, handler http.Handler) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/terraform/index.json", nil))
	return rec
}

func TestServesAndCachesTheIndex(t *testing.T) {
	var hits atomic.Int64
	body := `{"versions":{"1.9.0":{}}}`
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		_, _ = io.WriteString(w, body)
	}))
	defer upstream.Close()

	clock := time.Unix(1_700_000_000, 0)
	handler := newTestHandler(t, upstream.URL, time.Hour, &clock)

	for i := 0; i < 3; i++ {
		rec := get(t, handler)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if rec.Body.String() != body {
			t.Fatalf("body = %q, want %q", rec.Body.String(), body)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Fatalf("content type = %q", got)
		}
	}
	if hits.Load() != 1 {
		t.Fatalf("upstream hits = %d, want 1", hits.Load())
	}
}

func TestRefetchesAfterTheTTL(t *testing.T) {
	var body atomic.Value
	body.Store(`{"versions":{"1.9.0":{}}}`)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, body.Load().(string))
	}))
	defer upstream.Close()

	clock := time.Unix(1_700_000_000, 0)
	handler := newTestHandler(t, upstream.URL, time.Minute, &clock)
	if rec := get(t, handler); rec.Body.String() != `{"versions":{"1.9.0":{}}}` {
		t.Fatalf("first body = %q", rec.Body.String())
	}

	body.Store(`{"versions":{"1.10.0":{}}}`)
	clock = clock.Add(2 * time.Minute)
	if rec := get(t, handler); rec.Body.String() != `{"versions":{"1.10.0":{}}}` {
		t.Fatalf("body after TTL = %q", rec.Body.String())
	}
}

func TestServesTheLastCopyWhenTheUpstreamFails(t *testing.T) {
	var fail atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if fail.Load() {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		_, _ = io.WriteString(w, `{"versions":{"1.9.0":{}}}`)
	}))
	defer upstream.Close()

	clock := time.Unix(1_700_000_000, 0)
	handler := newTestHandler(t, upstream.URL, time.Minute, &clock)
	if rec := get(t, handler); rec.Code != http.StatusOK {
		t.Fatalf("first status = %d", rec.Code)
	}

	fail.Store(true)
	clock = clock.Add(2 * time.Minute)
	rec := get(t, handler)
	if rec.Code != http.StatusOK {
		t.Fatalf("stale status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != `{"versions":{"1.9.0":{}}}` {
		t.Fatalf("stale body = %q", rec.Body.String())
	}
}

func TestReportsUnavailableWithoutACachedCopy(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusBadGateway)
	}))
	defer upstream.Close()

	clock := time.Unix(1_700_000_000, 0)
	rec := get(t, newTestHandler(t, upstream.URL, time.Minute, &clock))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "temporarily unavailable") {
		t.Fatalf("body = %q", rec.Body.String())
	}
}

func TestRejectsNonGet(t *testing.T) {
	clock := time.Unix(1_700_000_000, 0)
	handler := newTestHandler(t, "http://example.invalid", time.Minute, &clock)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/terraform/index.json", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestServesEveryPageOfAPagedIndex(t *testing.T) {
	var hits atomic.Int64
	var upstream *httptest.Server
	upstream = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Query().Get("page") == "2" {
			_, _ = io.WriteString(w, `[{"id":2}]`)
			return
		}
		w.Header().Set("Link", `<`+upstream.URL+`?page=2>; rel="next"`)
		_, _ = io.WriteString(w, `[{"id":1}]`)
	}))
	defer upstream.Close()

	clock := time.Unix(1_700_000_000, 0)
	handler := newTestHandler(t, upstream.URL, time.Hour, &clock)
	rec := get(t, handler)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got []struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) != 2 || got[0].ID != 1 || got[1].ID != 2 {
		t.Fatalf("releases = %+v, want ids 1 and 2", got)
	}

	// A complete multi-page list is cached for the full TTL, not the partial one.
	clock = clock.Add(30 * time.Minute)
	get(t, handler)
	if got := hits.Load(); got != 2 {
		t.Fatalf("upstream hits after half the TTL = %d, want 2", got)
	}
}

func TestServesThePagesReadWhenALaterPageFails(t *testing.T) {
	var secondPageHits atomic.Int64
	var upstream *httptest.Server
	upstream = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			secondPageHits.Add(1)
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Link", `<`+upstream.URL+`?page=2>; rel="next"`)
		_, _ = io.WriteString(w, `[{"id":1}]`)
	}))
	defer upstream.Close()

	clock := time.Unix(1_700_000_000, 0)
	handler := newTestHandler(t, upstream.URL, time.Hour, &clock)
	if rec := get(t, handler); rec.Code != http.StatusOK || rec.Body.String() != `[{"id":1}]` {
		t.Fatalf("partial index = %d %q, want 200 [{\"id\":1}]", rec.Code, rec.Body.String())
	}

	// A partial list is retried after a minute, not cached for the full hour.
	clock = clock.Add(30 * time.Second)
	get(t, handler)
	if hits := secondPageHits.Load(); hits != 1 {
		t.Fatalf("second page hits within the partial TTL = %d, want 1", hits)
	}
	clock = clock.Add(2 * time.Minute)
	get(t, handler)
	if hits := secondPageHits.Load(); hits != 2 {
		t.Fatalf("second page hits after the partial TTL = %d, want 2", hits)
	}
}

func TestWithGithubPerPage(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"https://api.github.com/repos/opentofu/opentofu/releases", "https://api.github.com/repos/opentofu/opentofu/releases?per_page=100"},
		{"https://api.github.com/repos/opentofu/opentofu/releases?per_page=50", "https://api.github.com/repos/opentofu/opentofu/releases?per_page=50"},
		{"https://api.github.com/repos/opentofu/opentofu/releases?page=2", "https://api.github.com/repos/opentofu/opentofu/releases?page=2&per_page=100"},
		{"https://ghe.example/api/v3/repos/opentofu/opentofu/releases", "https://ghe.example/api/v3/repos/opentofu/opentofu/releases?per_page=100"},
		{"https://releases.hashicorp.com/terraform/index.json", "https://releases.hashicorp.com/terraform/index.json"},
	} {
		if got := withGithubPerPage(tc.in); got != tc.want {
			t.Errorf("withGithubPerPage(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
