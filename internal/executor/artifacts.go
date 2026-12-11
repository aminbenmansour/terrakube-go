package executor

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Plan artifacts: a plan step's `artifacts:` globs name the files it built for
// the apply step, which runs in a fresh clone. Upstream's
// ArtifactPatternResolver, ArtifactGlobMatcher and ArtifactPackagingService are
// the reference.
const (
	artifactOptionalPrefix = "optional:"
	// planArtifactsVariable lets a workspace variable replace the template's
	// globs; an empty value turns the feature off for that workspace.
	planArtifactsVariable = "TERRAKUBE_PLAN_ARTIFACTS"
	artifactMaxBytes      = 512 << 20
	artifactMaxFiles      = 10_000
)

type artifactPattern struct {
	glob     string
	optional bool
}

// artifactExcludedNames are the directories and files Terrakube itself creates
// in the clone: Terraform's working data and credentials, and the plan itself.
var artifactExcludedNames = map[string]bool{
	".git": true, ".terraform": true, ".ssh": true, ".sshModule": true,
	"terrakube_config_dynamic_credentials_aws.txt": true,
	"terrakube_dynamic_credentials.json":           true,
	"terrakube_config_dynamic_credentials.json":    true,
	".terrakube_temp_env":                          true,
	"commitHash.info":                              true,
	"terrakube-run-variables.tfvars":               true,
	"terraformLibrary.tfPlan":                      true,
	"plan.json":                                    true,
	".terrakube-policies":                          true,
	"terraformContent.tar.gz":                      true,
}

type artifactBundle struct {
	path     string
	sha256   string
	bytes    int64
	files    []string
	skipped  []string
	patterns []string
}

type artifactMatcher struct {
	pattern artifactPattern
	matched bool
}

// resolveArtifactPatterns turns the template's or workspace's globs into the
// globs to match: each entry splits on new lines and on commas outside braces,
// and ${VAR} references are replaced from the run's environment. A pattern
// whose variable is unset is dropped, as upstream does, rather than widened.
func resolveArtifactPatterns(entries []string, env map[string]string) []artifactPattern {
	if value, ok := env[planArtifactsVariable]; ok {
		if strings.TrimSpace(value) == "" {
			return nil
		}
		entries = []string{value}
	}
	var patterns []artifactPattern
	for _, entry := range entries {
		for _, piece := range splitArtifactPatterns(entry) {
			substituted, ok := substituteArtifactEnvironment(piece, env)
			if !ok {
				continue
			}
			for _, pattern := range splitArtifactPatterns(substituted) {
				optional := strings.HasPrefix(pattern, artifactOptionalPrefix)
				if optional {
					pattern = strings.TrimSpace(strings.TrimPrefix(pattern, artifactOptionalPrefix))
				}
				if pattern != "" {
					patterns = append(patterns, artifactPattern{glob: pattern, optional: optional})
				}
			}
		}
	}
	return patterns
}

// splitArtifactPatterns splits on new lines and on commas that are not inside
// `{...}`, so `*.{zip,tar}` stays one pattern.
func splitArtifactPatterns(value string) []string {
	var pieces []string
	var current strings.Builder
	depth := 0
	flush := func() {
		if trimmed := strings.TrimSpace(current.String()); trimmed != "" {
			pieces = append(pieces, trimmed)
		}
		current.Reset()
	}
	for _, r := range value {
		switch r {
		case '{':
			depth++
		case '}':
			if depth > 0 {
				depth--
			}
		}
		if (r == ',' && depth == 0) || r == '\n' || r == '\r' {
			flush()
			continue
		}
		current.WriteRune(r)
	}
	flush()
	return pieces
}

// substituteArtifactEnvironment replaces ${VAR} from the environment. It reports
// false when one of them is unset or blank: substituting an empty string would
// turn "${DIR}/**" into "/**", an absolute, overly broad pattern.
func substituteArtifactEnvironment(pattern string, env map[string]string) (string, bool) {
	var result strings.Builder
	for {
		start := strings.Index(pattern, "${")
		if start < 0 {
			result.WriteString(pattern)
			return result.String(), true
		}
		end := strings.Index(pattern[start:], "}")
		if end < 0 {
			result.WriteString(pattern)
			return result.String(), true
		}
		end += start
		value := env[pattern[start+2:end]]
		if strings.TrimSpace(value) == "" {
			return "", false
		}
		result.WriteString(pattern[:start])
		result.WriteString(value)
		pattern = pattern[end+1:]
	}
}

// packagePlanArtifacts matches the configured globs and packs the files into
// bundlePath. Every non-optional pattern must match a file, so a plan never
// succeeds without the files its apply was promised.
func packagePlanArtifacts(workDir string, patterns []artifactPattern, bundlePath string) (artifactBundle, error) {
	bundle := artifactBundle{path: bundlePath}
	for _, pattern := range patterns {
		bundle.patterns = append(bundle.patterns, pattern.glob)
	}
	if len(patterns) == 0 {
		return bundle, nil
	}
	files, skipped, unmatched, err := matchArtifactFiles(workDir, patterns)
	if err != nil {
		return bundle, err
	}
	bundle.skipped = skipped
	var required []artifactPattern
	for _, pattern := range unmatched {
		if !pattern.optional {
			required = append(required, pattern)
		}
	}
	if len(required) > 0 {
		quoted := make([]string, 0, len(required))
		for _, pattern := range required {
			quoted = append(quoted, `"`+pattern.glob+`"`)
		}
		message := fmt.Sprintf("plan artifacts pattern %s matched no file in the working directory; "+
			"fix the pattern, or prefix it with %q if it may match nothing",
			strings.Join(quoted, ", "), artifactOptionalPrefix)
		if reason := neverPackagedReason(required[0].glob); reason != "" {
			message += "; " + reason
		}
		if len(skipped) > 0 {
			message += "; symbolic links are never packaged, and these matched: " + strings.Join(skipped, ", ")
		}
		return bundle, errors.New(message)
	}
	if len(files) == 0 {
		return bundle, nil
	}
	var total int64
	for _, file := range files {
		info, err := os.Stat(filepath.Join(workDir, filepath.FromSlash(file)))
		if err != nil {
			return bundle, err
		}
		total += info.Size()
	}
	if len(files) > artifactMaxFiles {
		return bundle, fmt.Errorf("plan artifacts match %d files, more than the limit of %d", len(files), artifactMaxFiles)
	}
	if total > artifactMaxBytes {
		return bundle, fmt.Errorf("plan artifacts are %d bytes, more than the limit of %d", total, artifactMaxBytes)
	}
	if err := writeArtifactBundle(workDir, files, bundlePath); err != nil {
		return bundle, err
	}
	file, err := os.Open(bundlePath)
	if err != nil {
		return bundle, err
	}
	defer file.Close()
	hash := sha256.New()
	size, err := io.Copy(hash, file)
	if err != nil {
		return bundle, err
	}
	bundle.sha256 = hex.EncodeToString(hash.Sum(nil))
	bundle.bytes = size
	bundle.files = files
	return bundle, nil
}

// matchArtifactFiles walks the clone and returns the regular files matching the
// patterns, the symbolic links that matched, and the patterns matching nothing.
// Symbolic links are never followed or packaged.
func matchArtifactFiles(workDir string, patterns []artifactPattern) ([]string, []string, []artifactPattern, error) {
	type compiled struct {
		pattern artifactPattern
		matched bool
	}
	matchers := make([]artifactMatcher, 0, len(patterns))
	for _, pattern := range patterns {
		if err := validateArtifactPattern(pattern.glob); err != nil {
			return nil, nil, nil, err
		}
		matchers = append(matchers, artifactMatcher{pattern: pattern})
	}

	var files, skipped []string
	root := filepath.Clean(workDir)
	err := filepath.WalkDir(root, func(current string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, current)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if relative == "." {
			return nil
		}
		if entry.IsDir() {
			if artifactExcluded(relative) {
				return filepath.SkipDir
			}
			return nil
		}
		if artifactExcluded(relative) {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if artifactMatches(matchers, relative) {
				skipped = append(skipped, relative)
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if artifactMatches(matchers, relative) {
			files = append(files, relative)
		}
		return nil
	})
	if err != nil {
		return nil, nil, nil, err
	}
	sort.Strings(files)
	sort.Strings(skipped)
	var unmatched []artifactPattern
	for _, matcher := range matchers {
		if !matcher.matched {
			unmatched = append(unmatched, matcher.pattern)
		}
	}
	return files, skipped, unmatched, nil
}

func artifactMatches(matchers []artifactMatcher, relative string) bool {
	matched := false
	for i := range matchers {
		if artifactGlobMatch(matchers[i].pattern.glob, relative) {
			matchers[i].matched = true
			matched = true
		}
	}
	return matched
}

func validateArtifactPattern(glob string) error {
	if strings.HasPrefix(glob, "/") || hasParentSegment(glob) {
		return fmt.Errorf("artifact pattern %q must be relative to the working directory and must not contain \"..\"", glob)
	}
	if _, err := path.Match(strings.ReplaceAll(glob, "**", "*"), "x"); err != nil {
		return fmt.Errorf("artifact pattern %q is not a valid glob: %v", glob, err)
	}
	return nil
}

func hasParentSegment(glob string) bool {
	for _, segment := range strings.FieldsFunc(glob, func(r rune) bool { return r == '/' || r == '\\' }) {
		if segment == ".." {
			return true
		}
	}
	return false
}

// artifactGlobMatch follows Java's glob rules: * and ? stay inside a path
// segment, ** crosses them, and {...} lists alternatives.
func artifactGlobMatch(glob, name string) bool {
	for _, expanded := range expandArtifactBraces(glob) {
		if matchArtifactSegments(strings.Split(expanded, "/"), strings.Split(name, "/")) {
			return true
		}
	}
	return false
}

func expandArtifactBraces(glob string) []string {
	start := strings.IndexByte(glob, '{')
	if start < 0 {
		return []string{glob}
	}
	depth := 0
	for i := start; i < len(glob); i++ {
		switch glob[i] {
		case '{':
			depth++
		case '}':
			depth--
		}
		if depth != 0 {
			continue
		}
		var expanded []string
		for _, alternative := range strings.Split(glob[start+1:i], ",") {
			expanded = append(expanded, expandArtifactBraces(glob[:start]+alternative+glob[i+1:])...)
		}
		return expanded
	}
	return []string{glob}
}

func matchArtifactSegments(pattern, name []string) bool {
	if len(pattern) == 0 {
		return len(name) == 0
	}
	if pattern[0] == "**" {
		if matchArtifactSegments(pattern[1:], name) {
			return true
		}
		for i := 0; i < len(name); i++ {
			if matchArtifactSegments(pattern[1:], name[i+1:]) {
				return true
			}
		}
		return false
	}
	if len(name) == 0 {
		return false
	}
	ok, _ := path.Match(pattern[0], name[0])
	return ok && matchArtifactSegments(pattern[1:], name[1:])
}

func artifactExcluded(relative string) bool {
	for _, segment := range strings.Split(relative, "/") {
		if artifactExcludedNames[segment] || strings.HasSuffix(segment, "_override.tf") {
			return true
		}
	}
	return false
}

// neverPackagedReason explains why a pattern can never match, when it names a
// place Terrakube does not package; it is empty when the pattern is simply
// unmatched.
func neverPackagedReason(glob string) string {
	for _, segment := range strings.Split(glob, "/") {
		if artifactExcludedNames[segment] {
			return fmt.Sprintf("%q is never packaged (it holds Terraform's own working data or credentials); "+
				"write the file somewhere else, for example under build/", segment)
		}
	}
	return ""
}

func writeArtifactBundle(workDir string, files []string, bundlePath string) error {
	file, err := os.Create(bundlePath)
	if err != nil {
		return err
	}
	gzipWriter := gzip.NewWriter(file)
	tarWriter := tar.NewWriter(gzipWriter)
	for _, name := range files {
		info, err := os.Stat(filepath.Join(workDir, filepath.FromSlash(name)))
		if err != nil {
			return err
		}
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = name
		if err := tarWriter.WriteHeader(header); err != nil {
			return err
		}
		source, err := os.Open(filepath.Join(workDir, filepath.FromSlash(name)))
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tarWriter, source)
		closeErr := source.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	if err := tarWriter.Close(); err != nil {
		return err
	}
	if err := gzipWriter.Close(); err != nil {
		return err
	}
	return file.Close()
}

// extractArtifactBundle unpacks a verified bundle into the working directory,
// bounded by the same file and byte limits as packing.
func extractArtifactBundle(bundlePath, workDir string) (int, error) {
	file, err := os.Open(bundlePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		return 0, err
	}
	defer gzipReader.Close()
	tarReader := tar.NewReader(gzipReader)
	root := filepath.Clean(workDir)
	var files int
	var total int64
	for {
		header, err := tarReader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return files, err
		}
		name := filepath.Clean(filepath.FromSlash(header.Name))
		target := filepath.Join(root, name)
		if !strings.HasPrefix(target, root+string(filepath.Separator)) || header.Typeflag != tar.TypeReg {
			return files, fmt.Errorf("artifact bundle entry %q is not a file inside the working directory", header.Name)
		}
		files++
		if files > artifactMaxFiles {
			return files, fmt.Errorf("artifact bundle has more than %d files", artifactMaxFiles)
		}
		total += header.Size
		if total > artifactMaxBytes {
			return files, fmt.Errorf("artifact bundle is larger than %d bytes", artifactMaxBytes)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return files, err
		}
		output, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(header.Mode))
		if err != nil {
			return files, err
		}
		_, copyErr := io.CopyN(output, tarReader, header.Size)
		closeErr := output.Close()
		if copyErr != nil {
			return files, copyErr
		}
		if closeErr != nil {
			return files, closeErr
		}
	}
	return files, nil
}
