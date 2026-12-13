package executor

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func TestSatisfies(t *testing.T) {
	cases := []struct {
		constraint string
		version    string
		want       bool
	}{
		{"1.9.0", "1.9.0", true},
		{"1.9.0", "1.9.1", false},
		{"1.9", "1.9.0", true},
		{"1.9", "1.9.4", false},
		{">= 1.3.0", "1.9.0", true},
		{">= 1.3.0", "1.2.9", false},
		{"~> 1.9", "1.9.5", true},
		{"~> 1.9", "1.10.0", true},
		{"~> 1.9", "2.0.0", false},
		{"~> 1.9.3", "1.9.9", true},
		{"~> 1.9.3", "1.10.0", false},
		{">= 1.5, < 1.7", "1.6.6", true},
		{">= 1.5, < 1.7", "1.7.0", false},
		{"!= 1.9.0", "1.9.0", false},
		{"latest", "1.9.0", false},
	}
	for _, tc := range cases {
		if got := satisfies(tc.constraint, tc.version); got != tc.want {
			t.Errorf("satisfies(%q, %q) = %v, want %v", tc.constraint, tc.version, got, tc.want)
		}
	}
}

func TestResolveConstraintPicksTheHighestStableRelease(t *testing.T) {
	releases := []cliRelease{
		{version: "1.8.5"}, {version: "1.9.0"}, {version: "1.9.8"},
		{version: "1.10.0"}, {version: "1.10.1-rc1"}, {version: "2.0.0"},
	}
	cases := []struct {
		constraint string
		want       string
		ok         bool
	}{
		{">= 1.9.0, < 2.0.0", "1.10.0", true},
		{"~> 1.9.0", "1.9.8", true},
		{"1.8.5", "1.8.5", true},
		{"1.10.1-rc1", "1.10.1-rc1", true},
		{">= 3.0.0", "", false},
	}
	for _, tc := range cases {
		version, ok := resolveConstraint(tc.constraint, releases)
		if ok != tc.ok || version != tc.want {
			t.Errorf("resolveConstraint(%q) = %q, %v; want %q, %v", tc.constraint, version, ok, tc.want, tc.ok)
		}
	}
}

func TestParseReleasesReadsBothIndexes(t *testing.T) {
	terraform := []byte(`{"versions":{
		"1.9.8":{"builds":[{"os":"linux","arch":"amd64","url":"https://example.test/t.zip","sha256":"abc"}]}}}`)
	releases, err := parseReleases(terraform)
	if err != nil {
		t.Fatalf("parse the Terraform index: %v", err)
	}
	if len(releases) != 1 || releases[0].version != "1.9.8" ||
		releases[0].builds[0].sha256 != "abc" {
		t.Fatalf("terraform releases = %+v", releases)
	}

	github := []byte(`[
		{"tag_name":"v1.9.0","assets":[
			{"name":"tofu_1.9.0_linux_amd64.zip","browser_download_url":"https://example.test/t.zip"},
			{"name":"tofu_1.9.0_SHA256SUMS","browser_download_url":"https://example.test/sums"}]},
		{"tag_name":"v1.10.0-rc1","prerelease":true,"assets":[]},
		{"tag_name":"v1.8.0","draft":true,"assets":[]}]`)
	releases, err = parseReleases(github)
	if err != nil {
		t.Fatalf("parse the GitHub index: %v", err)
	}
	if len(releases) != 1 || releases[0].version != "1.9.0" ||
		releases[0].sumsURL != "https://example.test/sums" ||
		releases[0].builds[0].os != "linux" || releases[0].builds[0].arch != "amd64" {
		t.Fatalf("github releases = %+v", releases)
	}
}

func TestInstallVersionDownloadsVerifiesAndCaches(t *testing.T) {
	archive := zipWith(t, "terraform", []byte("#!/bin/sh\necho 1.9.8\n"))
	sum := sha256.Sum256(archive)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The Terraform index publishes no digest, so the release's
		// SHA256SUMS is fetched from beside the archive.
		if strings.HasSuffix(r.URL.Path, "_SHA256SUMS") {
			fmt.Fprintf(w, "%s  terraform_1.9.8_linux_amd64.zip\n", hex.EncodeToString(sum[:]))
			return
		}
		_, _ = w.Write(archive)
	}))
	t.Cleanup(server.Close)

	executor := &Executor{deps: Deps{Logger: testLogger(), VersionDir: t.TempDir()}, cache: newVersionCache()}
	release := cliRelease{version: "1.9.8", builds: []cliBuild{{
		os: runtime.GOOS, arch: runtime.GOARCH,
		url: server.URL + "/terraform/1.9.8/terraform_1.9.8_linux_amd64.zip",
	}}}

	path, err := executor.installVersion(context.Background(), "terraform", "1.9.8", []cliRelease{release})
	if err != nil {
		t.Fatalf("installVersion() = %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil || string(content) != string(zipEntry(t, archive, "terraform")) {
		t.Fatalf("installed binary = %q, %v", content, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("installed binary is not executable: %v, %v", info, err)
	}

	// A second call reuses the file rather than downloading again.
	server.Close()
	if again, err := executor.installVersion(context.Background(), "terraform", "1.9.8", []cliRelease{release}); err != nil || again != path {
		t.Fatalf("second installVersion() = %q, %v", again, err)
	}
}

func TestInstallVersionRejectsABadChecksum(t *testing.T) {
	archive := zipWith(t, "terraform", []byte("binary"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archive)
	}))
	t.Cleanup(server.Close)

	executor := &Executor{deps: Deps{Logger: testLogger(), VersionDir: t.TempDir()}, cache: newVersionCache()}
	release := cliRelease{version: "1.9.8", builds: []cliBuild{{
		os: runtime.GOOS, arch: runtime.GOARCH, url: server.URL, sha256: "deadbeef",
	}}}
	if _, err := executor.installVersion(context.Background(), "terraform", "1.9.8", []cliRelease{release}); err == nil {
		t.Fatal("installVersion accepted a bad checksum")
	}
}

func TestBinaryForUsesAPathBinaryThatSatisfiesTheConstraint(t *testing.T) {
	directory := t.TempDir()
	script := filepath.Join(directory, "terraform")
	writeExecutable(t, script, "#!/bin/sh\necho '{\"terraform_version\":\"1.9.5\"}'\n")
	t.Setenv("PATH", directory)

	querier := &versionQuerier{}
	executor := &Executor{deps: Deps{Store: querier, Logger: testLogger()}, cache: newVersionCache()}
	version := ">= 1.9.0"
	job, binary, err := executor.binaryFor(context.Background(), store.Job{ID: 7, OrganizationID: "org"},
		store.Workspace{IacType: "terraform", TerraformVersion: &version})
	if err != nil {
		t.Fatalf("binaryFor() = %v", err)
	}
	if binary != script {
		t.Errorf("binary = %q, want the PATH binary %q", binary, script)
	}
	if job.ResolvedTerraformVersion == nil || *job.ResolvedTerraformVersion != "1.9.5" {
		t.Errorf("resolved version = %v, want 1.9.5", job.ResolvedTerraformVersion)
	}
	if querier.pinned == nil || *querier.pinned != "1.9.5" {
		t.Errorf("pinned = %v, want 1.9.5", querier.pinned)
	}
}

func TestBinaryForInstallsAVersionPathDoesNotSatisfy(t *testing.T) {
	archive := zipWith(t, "terraform", []byte("binary"))
	sum := sha256.Sum256(archive)
	mux := http.NewServeMux()
	var server *httptest.Server
	mux.HandleFunc("/index.json", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"versions": map[string]any{
			"1.9.8": map[string]any{"builds": []map[string]string{{
				"os": runtime.GOOS, "arch": runtime.GOARCH,
				"url": server.URL + "/terraform.zip", "sha256": hex.EncodeToString(sum[:]),
			}}},
		}})
	})
	mux.HandleFunc("/terraform.zip", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archive)
	})
	server = httptest.NewServer(mux)
	t.Cleanup(server.Close)

	t.Setenv("PATH", t.TempDir()) // no CLI on PATH, so the release is installed
	querier := &versionQuerier{}
	executor := &Executor{deps: Deps{
		Store: querier, Logger: testLogger(), VersionDir: t.TempDir(),
		TerraformReleasesURL: server.URL + "/index.json",
	}, cache: newVersionCache()}
	version := ">= 1.9.0"
	job, binary, err := executor.binaryFor(context.Background(), store.Job{ID: 8, OrganizationID: "org"},
		store.Workspace{IacType: "terraform", TerraformVersion: &version})
	if err != nil {
		t.Fatalf("binaryFor() = %v", err)
	}
	if want := filepath.Join(executor.deps.VersionDir, "terraform", "1.9.8", "terraform"); binary != want {
		t.Errorf("binary = %q, want %q", binary, want)
	}
	if job.ResolvedTerraformVersion == nil || *job.ResolvedTerraformVersion != "1.9.8" {
		t.Errorf("resolved version = %v, want 1.9.8", job.ResolvedTerraformVersion)
	}
}

// versionQuerier records the pinned version.
type versionQuerier struct {
	store.Querier
	pinned *string
}

func (q *versionQuerier) PinJobResolvedVersion(_ context.Context, arg store.PinJobResolvedVersionParams) (int64, error) {
	q.pinned = arg.ResolvedTerraformVersion
	return 1, nil
}

func zipWith(t *testing.T, name string, content []byte) []byte {
	t.Helper()
	buffer := &bytes.Buffer{}
	writer := zip.NewWriter(buffer)
	entry, err := writer.Create(name)
	if err != nil {
		t.Fatalf("create zip entry: %v", err)
	}
	if _, err := entry.Write(content); err != nil {
		t.Fatalf("write zip entry: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buffer.Bytes()
}

func zipEntry(t *testing.T, archive []byte, name string) []byte {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	for _, file := range reader.File {
		if file.Name != name {
			continue
		}
		source, err := file.Open()
		if err != nil {
			t.Fatalf("open zip entry: %v", err)
		}
		defer source.Close()
		buffer := &bytes.Buffer{}
		if _, err := buffer.ReadFrom(source); err != nil {
			t.Fatalf("read zip entry: %v", err)
		}
		return buffer.Bytes()
	}
	t.Fatalf("zip has no %q", name)
	return nil
}

func writeExecutable(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
