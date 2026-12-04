// Package opabinary resolves the Open Policy Agent binary a policy set asks
// for, mirroring upstream's OpaBinaryService: a versioned local cache under
// ~/.terrakube/bin/opa, then the object-storage cache, then a download from
// openpolicyagent.org with a GitHub releases fallback. The downloaded binary is
// cached locally and, best effort, in object storage.
package opabinary

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
)

const (
	// DefaultVersion is upstream's io.terrakube.executor.opa.default-version.
	DefaultVersion = "1.20.2"

	// maxBinarySize bounds a download so a malformed response cannot fill the
	// disk. The real OPA binary is well under this.
	maxBinarySize = 256 << 20
)

// A semantic version, optionally with a pre-release suffix. This is what
// upstream accepts and what keeps the version out of a path traversal.
var semanticVersion = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)*(?:-[a-zA-Z0-9.]+)?$`)

type resolver struct {
	storage  storage.Backend
	logger   *slog.Logger
	client   *http.Client
	home     string
	goos     string
	goarch   string
	primary  string
	fallback string
}

// Resolve returns the path of the OPA binary for version: the cached copy, a
// copy restored from object storage, or a fresh download. An empty version
// means DefaultVersion.
func Resolve(ctx context.Context, store storage.Backend, logger *slog.Logger, version string) (string, error) {
	r := &resolver{
		storage:  store,
		logger:   logger,
		client:   &http.Client{Timeout: 60 * time.Second},
		goos:     runtime.GOOS,
		goarch:   runtime.GOARCH,
		primary:  "https://openpolicyagent.org/downloads/v%s/%s",
		fallback: "https://github.com/open-policy-agent/opa/releases/download/v%s/%s",
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("opa binary: find home directory: %w", err)
	}
	r.home = home
	return r.resolve(ctx, version)
}

func (r *resolver) resolve(ctx context.Context, version string) (string, error) {
	normalized, err := normalizeVersion(version)
	if err != nil {
		return "", err
	}
	arch := normalizeArch(r.goarch)
	osName := normalizeOS(r.goos)
	fileName := "opa"
	if osName == "windows" {
		fileName = "opa.exe"
	}
	key := fmt.Sprintf("opa/%s/%s_%s/%s", normalized, osName, arch, fileName)
	local := filepath.Join(r.home, ".terrakube", "bin", key)

	if executable(local) {
		return local, nil
	}
	if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		return "", fmt.Errorf("opa binary: create cache directory: %w", err)
	}

	if r.storage != nil && r.restore(ctx, key, local) {
		return local, nil
	}

	asset := fmt.Sprintf("opa_%s_%s", osName, arch)
	if osName == "windows" {
		asset += ".exe"
	}
	if err := r.download(ctx, normalized, asset, local); err != nil {
		return "", err
	}
	r.save(ctx, key, local)
	return local, nil
}

// restore copies the object-storage cache into the local cache. A miss is not
// an error; the caller downloads instead.
func (r *resolver) restore(ctx context.Context, key, local string) bool {
	body, err := r.storage.Get(ctx, key)
	if err != nil {
		if !errors.Is(err, storage.ErrNotFound) {
			r.warn("could not read cached OPA binary", "key", key, "error", err)
		}
		return false
	}
	defer body.Close()

	file, err := os.OpenFile(local+".tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		r.warn("could not create local OPA binary", "path", local, "error", err)
		return false
	}
	written, copyErr := io.Copy(file, body)
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil || written == 0 {
		_ = os.Remove(local + ".tmp")
		r.warn("could not restore cached OPA binary", "key", key, "error", errors.Join(copyErr, closeErr))
		return false
	}
	if err := os.Rename(local+".tmp", local); err != nil {
		_ = os.Remove(local + ".tmp")
		r.warn("could not install cached OPA binary", "path", local, "error", err)
		return false
	}
	if err := os.Chmod(local, 0o755); err != nil {
		r.warn("could not mark OPA binary executable", "path", local, "error", err)
		return false
	}
	r.info("restored OPA binary from object storage", "version", key, "path", local)
	return true
}

// download tries the upstream mirror, then GitHub releases, and installs the
// binary atomically.
func (r *resolver) download(ctx context.Context, version, asset, local string) error {
	var lastErr error
	for _, template := range []string{r.primary, r.fallback} {
		url := fmt.Sprintf(template, version, asset)
		if err := r.fetch(ctx, url, local); err != nil {
			lastErr = err
			r.warn("could not download OPA binary", "url", url, "error", err)
			continue
		}
		return nil
	}
	return fmt.Errorf("opa binary: download version %s (%s): %w", version, asset, lastErr)
}

func (r *resolver) fetch(ctx context.Context, url, local string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	response, err := r.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", response.StatusCode)
	}

	file, err := os.OpenFile(local+".tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	written, copyErr := io.Copy(file, io.LimitReader(response.Body, maxBinarySize+1))
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(local + ".tmp")
		return errors.Join(copyErr, closeErr)
	}
	if written == 0 || written > maxBinarySize {
		_ = os.Remove(local + ".tmp")
		return fmt.Errorf("unexpected binary size %d", written)
	}
	if err := os.Rename(local+".tmp", local); err != nil {
		_ = os.Remove(local + ".tmp")
		return err
	}
	return os.Chmod(local, 0o755)
}

// save caches the downloaded binary for other executors. Failure only costs a
// later download, so it is reported and ignored.
func (r *resolver) save(ctx context.Context, key, local string) {
	if r.storage == nil {
		return
	}
	file, err := os.Open(local)
	if err != nil {
		r.warn("could not read downloaded OPA binary for caching", "path", local, "error", err)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		r.warn("could not stat downloaded OPA binary", "path", local, "error", err)
		return
	}
	if err := r.storage.Put(ctx, key, file, info.Size(), "application/octet-stream"); err != nil {
		r.warn("could not cache OPA binary", "key", key, "error", err)
		return
	}
	r.info("cached the downloaded OPA binary", "key", key)
}

// normalizeVersion trims the optional v prefix and rejects anything that is not
// a semantic version, as upstream does.
func normalizeVersion(version string) (string, error) {
	effective := strings.TrimSpace(version)
	if effective == "" {
		effective = DefaultVersion
	}
	effective = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(effective, "v"), "V"))
	if !semanticVersion.MatchString(effective) {
		return "", fmt.Errorf("opa binary: invalid version %q: expected a semantic version such as %s", version, DefaultVersion)
	}
	return effective, nil
}

func normalizeArch(arch string) string {
	switch strings.ToLower(arch) {
	case "aarch64", "arm64", "armv8":
		return "arm64"
	default:
		return "amd64"
	}
}

func normalizeOS(name string) string {
	switch {
	case strings.Contains(name, "win"):
		return "windows"
	case strings.Contains(name, "darwin") || strings.Contains(name, "mac"):
		return "darwin"
	default:
		return "linux"
	}
}

func executable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}

func (r *resolver) loggerOrDefault() *slog.Logger {
	if r.logger != nil {
		return r.logger
	}
	return slog.Default()
}

func (r *resolver) warn(message string, args ...any) {
	r.loggerOrDefault().Warn(message, args...)
}

func (r *resolver) info(message string, args ...any) {
	r.loggerOrDefault().Info(message, args...)
}
