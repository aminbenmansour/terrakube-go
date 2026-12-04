package opabinary

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
)

type fakeStorage struct {
	storage.Backend
	objects map[string][]byte
	puts    map[string][]byte
}

func (s *fakeStorage) Get(_ context.Context, key string) (io.ReadCloser, error) {
	body, ok := s.objects[key]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(body)), nil
}

func (s *fakeStorage) Put(_ context.Context, key string, body io.Reader, _ int64, _ string) error {
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if s.puts == nil {
		s.puts = map[string][]byte{}
	}
	s.puts[key] = data
	return nil
}

func newResolver(t *testing.T) (*resolver, string) {
	t.Helper()
	home := t.TempDir()
	return &resolver{
		logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		client:   &http.Client{},
		home:     home,
		goos:     "linux",
		goarch:   "amd64",
		primary:  "https://invalid.example/downloads/v%s/%s",
		fallback: "https://invalid.example/releases/v%s/%s",
	}, home
}

func cachePath(home string) string {
	return filepath.Join(home, ".terrakube", "bin", "opa", DefaultVersion, "linux_amd64", "opa")
}

func TestNormalizeVersion(t *testing.T) {
	for input, want := range map[string]string{
		"":         DefaultVersion,
		"v1.20.2":  "1.20.2",
		" V1.20.2": "1.20.2",
		" 0.68.0 ": "0.68.0",
		"1.2.3-rc": "1.2.3-rc",
	} {
		got, err := normalizeVersion(input)
		if err != nil || got != want {
			t.Errorf("normalizeVersion(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
	for _, input := range []string{"v", "../1.2.3", "1.2.3; rm -rf /", "1.2.3/path", "latest"} {
		if _, err := normalizeVersion(input); err == nil {
			t.Errorf("normalizeVersion(%q) accepted an invalid version", input)
		}
	}
}

func TestResolveUsesTheLocalCache(t *testing.T) {
	r, home := newResolver(t)
	local := cachePath(home)
	if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(local, []byte("cached"), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := r.resolve(context.Background(), "")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if got != local {
		t.Fatalf("path = %q, want %q", got, local)
	}
}

func TestResolveRestoresFromObjectStorage(t *testing.T) {
	r, _ := newResolver(t)
	key := "opa/" + DefaultVersion + "/linux_amd64/opa"
	r.storage = &fakeStorage{objects: map[string][]byte{key: []byte("from storage")}}

	got, err := r.resolve(context.Background(), DefaultVersion)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if body, err := os.ReadFile(got); err != nil || string(body) != "from storage" {
		t.Fatalf("binary = %q, %v", body, err)
	}
	if info, err := os.Stat(got); err != nil || info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("restored binary is not executable: %v", err)
	}
}

func TestResolveDownloadsAndCachesTheBinary(t *testing.T) {
	r, home := newResolver(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/downloads/v1.20.2/opa_linux_amd64" {
			t.Errorf("downloaded %q", request.URL.Path)
		}
		_, _ = w.Write([]byte("downloaded"))
	}))
	defer server.Close()
	r.primary = server.URL + "/downloads/v%s/%s"
	r.storage = &fakeStorage{}

	got, err := r.resolve(context.Background(), "v1.20.2")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if filepath.Clean(got) != filepath.Clean(cachePath(home)) {
		t.Fatalf("path = %q, want the versioned cache", got)
	}
	if body, err := os.ReadFile(got); err != nil || string(body) != "downloaded" {
		t.Fatalf("binary = %q, %v", body, err)
	}
	cached, ok := r.storage.(*fakeStorage).puts["opa/1.20.2/linux_amd64/opa"]
	if !ok || string(cached) != "downloaded" {
		t.Fatalf("cached objects = %v", r.storage.(*fakeStorage).puts)
	}
}

func TestResolveFallsBackToGitHubReleases(t *testing.T) {
	r, _ := newResolver(t)
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer primary.Close()
	fallback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/releases/v1.20.2/opa_linux_amd64" {
			t.Errorf("fallback downloaded %q", request.URL.Path)
		}
		_, _ = w.Write([]byte("fallback"))
	}))
	defer fallback.Close()
	r.primary = primary.URL + "/downloads/v%s/%s"
	r.fallback = fallback.URL + "/releases/v%s/%s"

	got, err := r.resolve(context.Background(), DefaultVersion)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if body, err := os.ReadFile(got); err != nil || string(body) != "fallback" {
		t.Fatalf("binary = %q, %v", body, err)
	}
}

func TestResolveReportsBothDownloadFailures(t *testing.T) {
	r, _ := newResolver(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	r.primary = server.URL + "/downloads/v%s/%s"
	r.fallback = server.URL + "/releases/v%s/%s"

	if _, err := r.resolve(context.Background(), DefaultVersion); err == nil {
		t.Fatal("resolve succeeded with both downloads failing")
	}
}

func TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(t *testing.T) {
	r, home := newResolver(t)
	if _, err := r.resolve(context.Background(), "../escape"); err == nil {
		t.Fatal("resolve accepted a path traversal version")
	}
	if _, err := os.Stat(filepath.Join(home, ".terrakube")); !os.IsNotExist(err) {
		t.Fatalf("resolve created a cache path for an invalid version: %v", err)
	}
}
