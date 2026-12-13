package executor

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/mod/semver"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// The executor runs the CLI the workspace asked for. When the binary on PATH
// does not satisfy the workspace's version, the release is installed under the
// version directory and run from there, and the concrete version is pinned on
// the job so later steps and the UI see what actually ran. Upstream resolves
// the same constraint with terraform-client.

const (
	// versionIndexTTL bounds how often a release index is refetched; the list
	// changes a few times a month.
	versionIndexTTL = 10 * time.Minute
	// versionProbeTimeout bounds `terraform version -json`.
	versionProbeTimeout = 5 * time.Second
	// maxCLIReleaseBytes caps one release archive; the Terraform one is ~30 MB.
	maxCLIReleaseBytes = 256 << 20
	// maxReleasePages is a safety net against a next link that never ends.
	maxReleasePages = 20
)

// cliRelease is one published CLI release and where its archive lives.
type cliRelease struct {
	version string
	builds  []cliBuild
	sumsURL string
}

type cliBuild struct {
	os     string
	arch   string
	url    string
	sha256 string
}

// versionIndex caches one kind's release list, so a job with several steps
// fetches it once.
type versionIndex struct {
	fetched  time.Time
	releases []cliRelease
}

// versionCache keeps the release indexes and the version each PATH binary
// reported, plus a lock that serialises archive extraction.
type versionCache struct {
	mu        sync.Mutex
	indexes   map[string]versionIndex
	installed map[string]string
	installMu sync.Mutex
}

func newVersionCache() *versionCache {
	return &versionCache{indexes: make(map[string]versionIndex), installed: make(map[string]string)}
}

// binaryFor selects the CLI for a job and pins the concrete version it will
// run. An explicitly configured binary wins and is never pinned; a versionless
// workspace keeps the historical PATH behaviour.
func (e *Executor) binaryFor(ctx context.Context, job store.Job, ws store.Workspace) (store.Job, string, error) {
	if e.deps.Binary != "" || e.cache == nil {
		return job, e.binary(ws), nil
	}
	kind := cliKind(ws)
	pathBinary := e.binary(ws)
	_, pathErr := exec.LookPath(pathBinary)
	pathAvailable := pathErr == nil

	requested := ""
	if job.ResolvedTerraformVersion != nil {
		requested = strings.TrimSpace(*job.ResolvedTerraformVersion)
	}
	if requested == "" && ws.TerraformVersion != nil {
		requested = strings.TrimSpace(*ws.TerraformVersion)
	}
	if requested == "" {
		return job, pathBinary, nil
	}

	reported, probed := e.pathVersion(ctx, pathBinary)
	if probed {
		if satisfies(requested, reported) {
			return e.pinVersion(ctx, job, reported), pathBinary, nil
		}
	} else if pathAvailable {
		// A wrapper or an odd build that cannot report its version is used as
		// before; downloading a second CLI would change what it runs.
		e.deps.Logger.Warn("the CLI on PATH does not report its version; running it as-is",
			"binary", pathBinary, "version", requested)
		return job, pathBinary, nil
	}

	releases, err := e.releases(ctx, kind)
	if err != nil {
		e.deps.Logger.Warn("could not read the release index; using the CLI on PATH",
			"kind", kind, "version", requested, "error", err)
		return job, pathBinary, nil
	}
	version, ok := resolveConstraint(requested, releases)
	if !ok {
		e.deps.Logger.Warn("no release satisfies the workspace version; using the CLI on PATH",
			"kind", kind, "version", requested)
		return job, pathBinary, nil
	}
	installed, err := e.installVersion(ctx, kind, version, releases)
	if err != nil {
		return job, "", fmt.Errorf("install %s %s: %w", kind, version, err)
	}
	return e.pinVersion(ctx, job, version), installed, nil
}

// pinVersion records the concrete version on the job so later steps reuse it
// and the UI shows what ran. A pin that loses the race leaves the stored value
// in place, the same "first wins" rule the API enforces.
func (e *Executor) pinVersion(ctx context.Context, job store.Job, version string) store.Job {
	if job.ResolvedTerraformVersion != nil && *job.ResolvedTerraformVersion == version {
		return job
	}
	_, err := e.deps.Store.PinJobResolvedVersion(ctx, store.PinJobResolvedVersionParams{
		ID: job.ID, OrganizationID: job.OrganizationID, ResolvedTerraformVersion: &version,
	})
	if err != nil {
		e.deps.Logger.Warn("could not pin the resolved version", "job_id", job.ID, "version", version, "error", err)
		return job
	}
	job.ResolvedTerraformVersion = &version
	return job
}

// cliKind maps a workspace to the CLI it runs, mirroring the binary selection
// in binary().
func cliKind(ws store.Workspace) string {
	if strings.Contains(strings.ToLower(ws.IacType), "tofu") {
		return "tofu"
	}
	return "terraform"
}

// pathVersion reports the version a CLI announces. A wrapper or a build
// without -json output reports nothing, and the caller keeps the old
// behaviour instead of failing the job.
func (e *Executor) pathVersion(ctx context.Context, binary string) (string, bool) {
	e.cache.mu.Lock()
	version, cached := e.cache.installed[binary]
	e.cache.mu.Unlock()
	if cached {
		return version, version != ""
	}

	probeCtx, cancel := context.WithTimeout(ctx, versionProbeTimeout)
	defer cancel()
	output, err := exec.CommandContext(probeCtx, binary, "version", "-json").Output()
	version = ""
	if err == nil {
		var document struct {
			TerraformVersion string `json:"terraform_version"`
		}
		if json.Unmarshal(output, &document) == nil {
			version = document.TerraformVersion
		}
	}
	e.cache.mu.Lock()
	e.cache.installed[binary] = version
	e.cache.mu.Unlock()
	return version, version != ""
}

// releases returns the cached release index for a CLI kind.
func (e *Executor) releases(ctx context.Context, kind string) ([]cliRelease, error) {
	e.cache.mu.Lock()
	cached := e.cache.indexes[kind]
	e.cache.mu.Unlock()
	if !cached.fetched.IsZero() && time.Since(cached.fetched) < versionIndexTTL {
		return cached.releases, nil
	}

	url := e.deps.TerraformReleasesURL
	if kind == "tofu" {
		url = e.deps.TofuReleasesURL
	}
	body, err := fetchIndex(ctx, url)
	if err != nil {
		return nil, err
	}
	releases, err := parseReleases(body)
	if err != nil {
		return nil, err
	}
	e.cache.mu.Lock()
	e.cache.indexes[kind] = versionIndex{fetched: time.Now(), releases: releases}
	e.cache.mu.Unlock()
	return releases, nil
}

// fetchIndex reads a release index, following GitHub's Link pages so the whole
// list is seen rather than its first 100 releases.
func fetchIndex(ctx context.Context, rawURL string) ([]byte, error) {
	if rawURL == "" {
		return nil, errors.New("no release index URL configured")
	}
	client := &http.Client{Timeout: 30 * time.Second}
	pageURL := withPerPage(rawURL)
	releases := []json.RawMessage{}
	for page := 0; page < maxReleasePages; page++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
		if err != nil {
			return nil, err
		}
		response, err := client.Do(request)
		if err != nil {
			return nil, err
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, maxCLIReleaseBytes))
		headers := response.Header
		response.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		if response.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("release index returned %s", response.Status)
		}
		if page == 0 && !strings.HasPrefix(strings.TrimSpace(string(body)), "[") {
			// The Terraform index is an object; only a GitHub-shaped list pages.
			return body, nil
		}
		var batch []json.RawMessage
		if err := json.Unmarshal(body, &batch); err != nil {
			return nil, fmt.Errorf("release index is not a JSON array: %w", err)
		}
		releases = append(releases, batch...)
		next := nextLink(headers.Values("Link"), pageURL)
		if next == "" {
			break
		}
		pageURL = next
	}
	return json.Marshal(releases)
}

func withPerPage(rawURL string) string {
	if !strings.Contains(rawURL, "api.github.com") || strings.Contains(rawURL, "per_page=") {
		return rawURL
	}
	separator := "?"
	if strings.Contains(rawURL, "?") {
		separator = "&"
	}
	return rawURL + separator + "per_page=100"
}

func nextLink(headers []string, current string) string {
	base, err := url.Parse(current)
	if err != nil {
		return ""
	}
	for _, header := range headers {
		for _, part := range strings.Split(header, ",") {
			fields := strings.SplitN(part, ";", 2)
			if len(fields) != 2 || !strings.Contains(fields[1], `rel="next"`) {
				continue
			}
			next, err := url.Parse(strings.Trim(strings.TrimSpace(fields[0]), "<>"))
			if err != nil {
				continue
			}
			return base.ResolveReference(next).String()
		}
	}
	return ""
}

// parseReleases accepts both indexes the API serves: the Terraform object with
// a versions map and the GitHub release list OpenTofu publishes.
func parseReleases(body []byte) ([]cliRelease, error) {
	var terraform struct {
		Versions map[string]struct {
			Builds []struct {
				OS     string `json:"os"`
				Arch   string `json:"arch"`
				URL    string `json:"url"`
				SHA256 string `json:"sha256"`
			} `json:"builds"`
		} `json:"versions"`
	}
	if err := json.Unmarshal(body, &terraform); err == nil && len(terraform.Versions) > 0 {
		releases := make([]cliRelease, 0, len(terraform.Versions))
		for name, entry := range terraform.Versions {
			release := cliRelease{version: strings.TrimPrefix(name, "v")}
			for _, build := range entry.Builds {
				release.builds = append(release.builds, cliBuild{
					os: build.OS, arch: build.Arch, url: build.URL, sha256: build.SHA256,
				})
			}
			releases = append(releases, release)
		}
		return releases, nil
	}

	var github []struct {
		TagName    string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &github); err != nil {
		return nil, fmt.Errorf("release index is neither a Terraform index nor a GitHub release list: %w", err)
	}
	releases := make([]cliRelease, 0, len(github))
	for _, entry := range github {
		if entry.Draft || entry.Prerelease {
			continue
		}
		release := cliRelease{version: strings.TrimPrefix(entry.TagName, "v")}
		for _, asset := range entry.Assets {
			if strings.HasSuffix(asset.Name, "_SHA256SUMS") {
				release.sumsURL = asset.URL
				continue
			}
			if build, ok := assetBuild(asset.Name, asset.URL); ok {
				release.builds = append(release.builds, build)
			}
		}
		if len(release.builds) > 0 {
			releases = append(releases, release)
		}
	}
	return releases, nil
}

// assetBuild reads os and arch from names like tofu_1.9.0_linux_amd64.zip.
func assetBuild(name, archiveURL string) (cliBuild, bool) {
	if !strings.HasSuffix(name, ".zip") {
		return cliBuild{}, false
	}
	parts := strings.Split(strings.TrimSuffix(name, ".zip"), "_")
	if len(parts) < 4 {
		return cliBuild{}, false
	}
	return cliBuild{os: parts[len(parts)-2], arch: parts[len(parts)-1], url: archiveURL}, true
}

// resolveConstraint returns the highest stable release the constraint allows.
func resolveConstraint(constraint string, releases []cliRelease) (string, bool) {
	terms := constraintTerms(constraint)
	if len(terms) == 0 {
		return "", false
	}
	versions := make([]string, 0, len(releases))
	for _, release := range releases {
		versions = append(versions, release.version)
	}
	sort.Slice(versions, func(i, j int) bool { return compareVersions(versions[i], versions[j]) < 0 })

	for index := len(versions) - 1; index >= 0; index-- {
		version := versions[index]
		if strings.Contains(version, "-") && !strings.Contains(constraint, version) {
			continue // a prerelease only when it is named exactly
		}
		if matchesAll(terms, version) {
			return version, true
		}
	}
	return "", false
}

// satisfies reports whether a concrete version meets a constraint.
func satisfies(constraint, version string) bool {
	terms := constraintTerms(constraint)
	return len(terms) > 0 && matchesAll(terms, version)
}

type constraintTerm struct {
	operator string
	version  string
}

func constraintTerms(constraint string) []constraintTerm {
	terms := []constraintTerm{}
	for _, raw := range strings.Split(constraint, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		operator := "="
		for _, candidate := range []string{"~>", ">=", "<=", "!=", "=", ">", "<"} {
			if strings.HasPrefix(raw, candidate) {
				operator = candidate
				raw = strings.TrimSpace(strings.TrimPrefix(raw, candidate))
				break
			}
		}
		if raw == "" || strings.EqualFold(raw, "latest") {
			return nil
		}
		terms = append(terms, constraintTerm{operator: operator, version: raw})
	}
	return terms
}

func matchesAll(terms []constraintTerm, version string) bool {
	for _, term := range terms {
		if !matches(term, version) {
			return false
		}
	}
	return true
}

func matches(term constraintTerm, version string) bool {
	comparison := compareVersions(version, term.version)
	switch term.operator {
	case "!=":
		return comparison != 0
	case ">":
		return comparison > 0
	case ">=":
		return comparison >= 0
	case "<":
		return comparison < 0
	case "<=":
		return comparison <= 0
	case "~>":
		// ~> 1.9 allows 1.9.x and above, ~> 1.9.3 stays inside 1.9.
		if comparison < 0 {
			return false
		}
		parts := strings.Split(strings.TrimPrefix(term.version, "v"), ".")
		if len(parts) >= 3 {
			return strings.HasPrefix(strings.TrimPrefix(version, "v"), parts[0]+"."+parts[1]+".")
		}
		return semver.Major("v"+version) == semver.Major("v"+padVersion(term.version))
	default:
		return comparison == 0
	}
}

// compareVersions compares two versions with a missing component read as zero,
// so a constraint written "1.9" matches the release "1.9.0".
func compareVersions(left, right string) int {
	return semver.Compare(normalizeVersion(left), normalizeVersion(right))
}

func normalizeVersion(version string) string {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if index := strings.IndexAny(version, "-+"); index >= 0 {
		return "v" + padVersion(version[:index]) + version[index:]
	}
	return "v" + padVersion(version)
}

func padVersion(version string) string {
	parts := strings.Split(version, ".")
	for len(parts) < 3 {
		parts = append(parts, "0")
	}
	return strings.Join(parts, ".")
}

// installVersion returns the path to a CLI release, downloading it once.
func (e *Executor) installVersion(ctx context.Context, kind, version string, releases []cliRelease) (string, error) {
	directory := filepath.Join(e.versionDir(), kind, version)
	target := filepath.Join(directory, kind)
	if info, err := os.Stat(target); err == nil && info.Mode().IsRegular() {
		return target, nil
	}

	e.cache.installMu.Lock()
	defer e.cache.installMu.Unlock()
	if info, err := os.Stat(target); err == nil && info.Mode().IsRegular() {
		return target, nil
	}

	release, ok := findRelease(releases, version)
	if !ok {
		return "", fmt.Errorf("the release index does not list %s %s", kind, version)
	}
	build, ok := release.platformBuild()
	if !ok {
		return "", fmt.Errorf("%s %s has no %s/%s build", kind, version, runtime.GOOS, runtime.GOARCH)
	}

	archive, err := download(ctx, build.url)
	if err != nil {
		return "", err
	}
	// The Terraform index carries no digest, so the standard SHA256SUMS next
	// to the archive is read; a GitHub release names its own sums asset.
	expected := build.sha256
	if expected == "" {
		sumsURL := release.sumsURL
		if sumsURL == "" {
			sumsURL = strings.Replace(build.url, filepath.Base(build.url),
				kind+"_"+version+"_SHA256SUMS", 1)
		}
		expected, err = checksum(ctx, sumsURL, filepath.Base(build.url))
		if err != nil {
			return "", err
		}
	}
	if expected != "" {
		sum := sha256.Sum256(archive)
		if !strings.EqualFold(hex.EncodeToString(sum[:]), expected) {
			return "", fmt.Errorf("%s checksum mismatch", filepath.Base(build.url))
		}
	}

	if err := os.MkdirAll(directory, 0o755); err != nil {
		return "", err
	}
	temporary := target + ".tmp"
	if err := extractZip(archive, kind, temporary); err != nil {
		_ = os.Remove(temporary)
		return "", err
	}
	if err := os.Rename(temporary, target); err != nil {
		_ = os.Remove(temporary)
		return "", err
	}
	e.deps.Logger.Info("installed a CLI release", "kind", kind, "version", version, "path", target)
	return target, nil
}

func (e *Executor) versionDir() string {
	if e.deps.VersionDir != "" {
		return e.deps.VersionDir
	}
	cache, err := os.UserCacheDir()
	if err != nil || cache == "" {
		return filepath.Join(os.TempDir(), "terrakube-versions")
	}
	return filepath.Join(cache, "terrakube", "versions")
}

func findRelease(releases []cliRelease, version string) (cliRelease, bool) {
	for _, release := range releases {
		if compareVersions(release.version, version) == 0 {
			return release, true
		}
	}
	return cliRelease{}, false
}

func (r cliRelease) platformBuild() (cliBuild, bool) {
	for _, build := range r.builds {
		if build.os == runtime.GOOS && build.arch == runtime.GOARCH {
			return build, true
		}
	}
	return cliBuild{}, false
}

func download(ctx context.Context, archiveURL string) ([]byte, error) {
	if archiveURL == "" {
		return nil, errors.New("release archive has no URL")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, archiveURL, nil)
	if err != nil {
		return nil, err
	}
	response, err := (&http.Client{Timeout: 5 * time.Minute}).Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", archiveURL, response.Status)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxCLIReleaseBytes))
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("download %s: empty archive", archiveURL)
	}
	return body, nil
}

// checksum finds one file's digest in a SHA256SUMS document.
func checksum(ctx context.Context, sumsURL, name string) (string, error) {
	body, err := download(ctx, sumsURL)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(body), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == name {
			return fields[0], nil
		}
	}
	return "", fmt.Errorf("%s is not listed in %s", name, sumsURL)
}

// extractZip writes the CLI entry of a release archive to path.
func extractZip(archive []byte, name, path string) error {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}
	for _, file := range reader.File {
		if file.FileInfo().IsDir() || filepath.Base(file.Name) != name {
			continue
		}
		source, err := file.Open()
		if err != nil {
			return err
		}
		target, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
		if err != nil {
			source.Close()
			return err
		}
		_, copyErr := io.Copy(target, source)
		closeErr := target.Close()
		source.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	}
	return fmt.Errorf("%s has no %s binary", filepath.Base(path), name)
}
