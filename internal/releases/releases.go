// Package releases serves the Terraform and OpenTofu release indexes the UI
// reads when it creates a workspace. Upstream downloads each index and caches
// it in Redis; this keeps the bytes in process memory and serves the last good
// copy when the upstream is unavailable.
package releases

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	// GitHub returns 30 releases per page unless asked for more. Without
	// paging the OpenTofu index listed only the newest 30 releases.
	githubPerPage = 100
	// Safety net against a next link that never ends.
	maxReleasePages = 20
	// A page of 100 OpenTofu releases is about 7 MB.
	maxReleasePageBytes = 64 << 20
	// A partial list is retried soon instead of being cached for the full TTL.
	partialTTL = time.Minute
	// One deadline covers every page.
	overallFetchTimeout = 60 * time.Second
)

var (
	// One link-value of a Link header: the URL, then its parameters.
	linkValue = regexp.MustCompile(`<([^>]*)>([^<]*)`)
	linkRel   = regexp.MustCompile(`(?i)(?:^|;)\s*rel\s*=\s*(?:"([^"]*)"|([^\s;,]+))`)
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
	expires time.Time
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

	if len(s.body) > 0 && s.deps.now().Before(s.expires) {
		writeIndex(w, s.body)
		return
	}

	body, partial, err := s.fetch(r.Context())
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

	ttl := s.deps.TTL
	if partial {
		ttl = partialTTL
	}
	s.body = body
	s.stale = body
	s.expires = s.deps.now().Add(ttl)
	writeIndex(w, body)
}

// fetch reads the index, following Link rel="next" so a paged GitHub releases
// list is served whole. A response without a next link, such as a static
// mirror, is returned as-is. The partial flag marks a list that stopped before
// its last page; a first-page failure is an error.
func (s *source) fetch(ctx context.Context) ([]byte, bool, error) {
	if s.deps.URL == "" {
		return nil, false, fmt.Errorf("no release index URL configured")
	}
	ctx, cancel := context.WithTimeout(ctx, overallFetchTimeout)
	defer cancel()

	first, err := url.Parse(withGithubPerPage(s.deps.URL))
	if err != nil {
		return nil, false, err
	}
	pageURL := first
	visited := map[string]bool{pageURL.String(): true}
	releases := []json.RawMessage{}
	for page := 1; ; page++ {
		body, header, err := s.fetchPage(ctx, pageURL.String())
		if err != nil {
			if page == 1 {
				return nil, false, err
			}
			s.deps.Logger.Warn("release index page unavailable, serving the pages read",
				"url", s.deps.URL, "page", page, "error", err)
			return marshalReleases(releases, true)
		}

		next := nextPageURL(pageURL, header.Values("Link"))
		if page == 1 && next == nil {
			return body, false, nil
		}

		var pageReleases []json.RawMessage
		if err := json.Unmarshal(body, &pageReleases); err != nil {
			if page == 1 {
				return nil, false, fmt.Errorf("release index is not a JSON array: %w", err)
			}
			s.deps.Logger.Warn("release index page is not a JSON array, serving the pages read",
				"url", s.deps.URL, "page", page, "error", err)
			return marshalReleases(releases, true)
		}
		releases = append(releases, pageReleases...)
		if next == nil {
			return marshalReleases(releases, false)
		}
		if !sameOrigin(first, next) {
			s.deps.Logger.Warn("release index next page is on another origin, serving the pages read",
				"url", s.deps.URL, "next", next.String())
			return marshalReleases(releases, true)
		}
		if visited[next.String()] {
			s.deps.Logger.Warn("release index next page links back, serving the pages read",
				"url", s.deps.URL, "next", next.String())
			return marshalReleases(releases, true)
		}
		if page == maxReleasePages {
			s.deps.Logger.Warn("release index stopped at the page cap, older releases are not listed",
				"url", s.deps.URL, "pages", maxReleasePages)
			return marshalReleases(releases, true)
		}
		visited[next.String()] = true
		pageURL = next
	}
}

func (s *source) fetchPage(ctx context.Context, rawURL string) ([]byte, http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, nil, err
	}
	resp, err := s.deps.Client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("unexpected status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxReleasePageBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(body) == 0 {
		return nil, nil, fmt.Errorf("empty release index")
	}
	if len(body) > maxReleasePageBytes {
		return nil, nil, fmt.Errorf("release index page is larger than %d bytes", maxReleasePageBytes)
	}
	return body, resp.Header, nil
}

func marshalReleases(releases []json.RawMessage, partial bool) ([]byte, bool, error) {
	body, err := json.Marshal(releases)
	if err != nil {
		return nil, false, err
	}
	return body, partial, nil
}

// withGithubPerPage asks GitHub for its largest page unless the URL already
// chose a page size. Any other URL is returned unchanged.
func withGithubPerPage(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	github := strings.EqualFold(u.Hostname(), "api.github.com") || strings.HasPrefix(u.Path, "/api/v3/")
	if !github {
		return raw
	}
	for _, param := range strings.Split(u.RawQuery, "&") {
		if param == "per_page" || strings.HasPrefix(param, "per_page=") {
			return raw
		}
	}
	beforeFragment, fragment, hasFragment := strings.Cut(raw, "#")
	separator := "&"
	if u.RawQuery == "" {
		if u.ForceQuery {
			separator = ""
		} else {
			separator = "?"
		}
	}
	if hasFragment {
		fragment = "#" + fragment
	}
	return beforeFragment + separator + "per_page=100" + fragment
}

// nextPageURL finds the link whose rel has the "next" token across all Link
// headers. A relative link is resolved against the page it came from.
func nextPageURL(page *url.URL, headers []string) *url.URL {
	for _, match := range linkValue.FindAllStringSubmatch(strings.Join(headers, ","), -1) {
		rel := linkRel.FindStringSubmatch(match[2])
		if rel == nil {
			continue
		}
		value := rel[1]
		if value == "" {
			value = rel[2]
		}
		for _, token := range strings.Fields(value) {
			if strings.EqualFold(token, "next") {
				next, err := page.Parse(strings.TrimSpace(match[1]))
				if err != nil {
					return nil
				}
				return next
			}
		}
	}
	return nil
}

func sameOrigin(a, b *url.URL) bool {
	return strings.EqualFold(a.Scheme, b.Scheme) &&
		strings.EqualFold(a.Hostname(), b.Hostname()) &&
		effectivePort(a) == effectivePort(b)
}

func effectivePort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return "443"
	case "http":
		return "80"
	}
	return ""
}

func writeIndex(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
