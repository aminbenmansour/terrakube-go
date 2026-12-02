package releases

import (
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
