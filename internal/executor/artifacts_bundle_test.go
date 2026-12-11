package executor

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestResolveArtifactPatterns(t *testing.T) {
	env := map[string]string{"DIR": "build", "MANY": "a.zip\nb.tar"}
	got := resolveArtifactPatterns([]string{"build/**", "${DIR}/*.{zip,tar}", "optional:out/**", "${MISSING}/*.zip"}, env)
	want := []artifactPattern{
		{glob: "build/**"},
		{glob: "build/*.{zip,tar}"},
		{glob: "out/**", optional: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("patterns = %+v, want %+v", got, want)
	}

	// A variable's value can list several patterns; an empty workspace override
	// switches the feature off entirely.
	got = resolveArtifactPatterns([]string{"${MANY}"}, env)
	want = []artifactPattern{{glob: "a.zip"}, {glob: "b.tar"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("patterns = %+v, want %+v", got, want)
	}
	if got := resolveArtifactPatterns([]string{"build/**"}, map[string]string{planArtifactsVariable: "  "}); len(got) != 0 {
		t.Errorf("patterns = %+v, want none", got)
	}
	got = resolveArtifactPatterns([]string{"build/**"}, map[string]string{planArtifactsVariable: "out/*.zip"})
	if !reflect.DeepEqual(got, []artifactPattern{{glob: "out/*.zip"}}) {
		t.Errorf("patterns = %+v, want the workspace override", got)
	}
}

func TestArtifactGlobMatch(t *testing.T) {
	cases := []struct {
		glob, name string
		want       bool
	}{
		{"build/**", "build/a.zip", true},
		{"build/**", "build/nested/b.zip", true},
		{"build/**", "other/a.zip", false},
		{"*.zip", "a.zip", true},
		{"*.zip", "build/a.zip", false},
		{"**/*.zip", "a.zip", true},
		{"**/*.zip", "build/nested/a.zip", true},
		{"*.{zip,tar}", "a.tar", true},
		{"*.{zip,tar}", "a.txt", false},
	}
	for _, tc := range cases {
		if got := artifactGlobMatch(tc.glob, tc.name); got != tc.want {
			t.Errorf("artifactGlobMatch(%q, %q) = %v, want %v", tc.glob, tc.name, got, tc.want)
		}
	}
}

func TestPackagePlanArtifacts(t *testing.T) {
	workDir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		full := filepath.Join(workDir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	write("build/a.zip", "a")
	write("build/nested/b.zip", "b")
	write(".terraform/cache/x.zip", "not packaged")
	write("build/terraformLibrary.tfPlan", "plan")

	bundlePath := filepath.Join(t.TempDir(), "artifacts.tar.gz")
	bundle, err := packagePlanArtifacts(workDir, []artifactPattern{{glob: "build/**"}}, bundlePath)
	if err != nil {
		t.Fatalf("packagePlanArtifacts() = %v", err)
	}
	if !reflect.DeepEqual(bundle.files, []string{"build/a.zip", "build/nested/b.zip"}) {
		t.Errorf("files = %v, want the two zip files", bundle.files)
	}
	if bundle.sha256 == "" || bundle.bytes == 0 {
		t.Errorf("bundle = %+v, want a checksum and size", bundle)
	}

	restore := t.TempDir()
	files, err := extractArtifactBundle(bundlePath, restore)
	if err != nil {
		t.Fatalf("extractArtifactBundle() = %v", err)
	}
	if files != 2 {
		t.Errorf("extracted = %d files, want 2", files)
	}
	got, err := os.ReadFile(filepath.Join(restore, "build", "nested", "b.zip"))
	if err != nil || string(got) != "b" {
		t.Errorf("restored file = %q, %v, want b", got, err)
	}
}

func TestPackagePlanArtifactsRequiredPatternMustMatch(t *testing.T) {
	workDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workDir, "a.zip"), []byte("a"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	bundlePath := filepath.Join(t.TempDir(), "artifacts.tar.gz")
	_, err := packagePlanArtifacts(workDir, []artifactPattern{{glob: "missing/**"}}, bundlePath)
	if err == nil || !strings.Contains(err.Error(), `"missing/**" matched no file`) {
		t.Fatalf("error = %v, want the unmatched pattern", err)
	}
	if _, err := packagePlanArtifacts(workDir, []artifactPattern{{glob: "missing/**", optional: true}}, bundlePath); err != nil {
		t.Fatalf("optional pattern should not fail: %v", err)
	}
}

func TestArtifactPatternsStayInsideTheWorkspace(t *testing.T) {
	workDir := t.TempDir()
	for _, glob := range []string{"/etc/passwd", "../secret", "a/../../b"} {
		_, _, _, err := matchArtifactFiles(workDir, []artifactPattern{{glob: glob}})
		if err == nil || !strings.Contains(err.Error(), "relative to the working directory") {
			t.Errorf("pattern %q: error = %v, want the relative-path refusal", glob, err)
		}
	}
}

func TestExtractArtifactBundleRejectsTraversal(t *testing.T) {
	bundlePath := filepath.Join(t.TempDir(), "bundle.tar.gz")
	file, err := os.Create(bundlePath)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	gzipWriter := gzip.NewWriter(file)
	tarWriter := tar.NewWriter(gzipWriter)
	if err := tarWriter.WriteHeader(&tar.Header{Name: "../evil", Mode: 0o644, Size: 1, Typeflag: tar.TypeReg}); err != nil {
		t.Fatalf("write header: %v", err)
	}
	if _, err := tarWriter.Write([]byte("x")); err != nil {
		t.Fatalf("write body: %v", err)
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close file: %v", err)
	}
	if _, err := extractArtifactBundle(bundlePath, t.TempDir()); err == nil {
		t.Fatal("extractArtifactBundle() = nil, want the traversal refusal")
	}
}

func TestArtifactExcludedNames(t *testing.T) {
	if !artifactExcluded(".terraform/modules/x") || !artifactExcluded("aws_override.tf") {
		t.Errorf("excluded paths must not be packaged")
	}
	if artifactExcluded("build/a.zip") {
		t.Errorf("build output must be packaged")
	}
	if got := neverPackagedReason(".terraform/x"); !strings.Contains(got, ".terraform") {
		t.Errorf("reason = %q", got)
	}
}
