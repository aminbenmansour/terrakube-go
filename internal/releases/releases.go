// Package releases serves the Terraform and OpenTofu release indexes the UI
// reads when it creates a workspace. Upstream downloads each index and caches
// it in Redis; this keeps the bytes in process memory and serves the last good
// copy when the upstream is unavailable.
package releases

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// Deps configures one release index.
type Deps struct {
	// URL is the upstream index to fetch.
	URL string
	// Client fetches URL. A client with a 30 s timeout is used when nil.
	Client *http.Client
	// TTL is how long a fetched index is reused. Thirty minutes when zero.
	TTL time.Duration
	// Logger reports fetch failures. slog.Default when nil.
	Logger *slog.Logger

	now func() time.Time
}

type source struct {
	deps Deps

	mu      sync.Mutex
	body    []byte
	stale   []byte
	fetched time.Time
}

// Handler answers one release index. It is mounted directly at the index path,
// so it never shadows the registry routes that share the parent prefix.
func Handler(deps Deps) http.HandlerFunc {
	if deps.Client == nil {
		deps.Client = &http.Client{Timeout: 30 * time.Second}
	}
	if deps.TTL <= 0 {
		deps.TTL = 30 * time.Minute
	}
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	if deps.now == nil {
		deps.now = time.Now
	}
	return (&source{deps: deps}).ServeHTTP
}

func (s *source) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.body) > 0 && s.deps.now().Sub(s.fetched) < s.deps.TTL {
		writeIndex(w, s.body)
		return
	}

	body, err := s.fetch(r.Context())
	if err != nil {
		if len(s.stale) > 0 {
			s.deps.Logger.Warn("release index unavailable, serving the last copy", "url", s.deps.URL, "error", err)
			writeIndex(w, s.stale)
			return
		}
		s.deps.Logger.Error("release index unavailable", "url", s.deps.URL, "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, `{"error":"release index temporarily unavailable"}`)
		return
	}

	s.body = body
	s.stale = body
	s.fetched = s.deps.now()
	writeIndex(w, body)
}

func (s *source) fetch(ctx context.Context) ([]byte, error) {
	if s.deps.URL == "" {
		return nil, fmt.Errorf("no release index URL configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.deps.URL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.deps.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("empty release index")
	}
	return body, nil
}

func writeIndex(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
