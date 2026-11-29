package api

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/registry"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func registryProtocolHandler(q store.Querier, secret string) http.Handler {
	return NewRegistry(Deps{
		Store:               q,
		Logger:              slog.New(slog.NewTextHandler(io.Discard, nil)),
		PublicURL:           "http://registry.test",
		InternalTokenSecret: secret,
	})
}

func TestModuleRegistryListsVersions(t *testing.T) {
	q := newRegistryStub()
	q.moduleVersions = append(q.moduleVersions, store.ModuleVersion{
		ID: "removed", ModuleID: registryModuleID, Version: "2.0.0", Status: "removed",
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/simple-governance/capture/aws/versions", nil)
	registryProtocolHandler(q, "").ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Modules []struct {
			Versions []struct {
				Version string `json:"version"`
			} `json:"versions"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v; body = %s", err, rec.Body.String())
	}
	if len(body.Modules) != 1 || len(body.Modules[0].Versions) != 1 || body.Modules[0].Versions[0].Version != "1.0.0" {
		t.Fatalf("body = %+v, want one active version 1.0.0", body)
	}
	if cache := rec.Header().Get("Cache-Control"); !strings.Contains(cache, "no-cache") {
		t.Errorf("Cache-Control = %q, want no-cache", cache)
	}
	if vary := rec.Header().Get("Vary"); vary != "Authorization" {
		t.Errorf("Vary = %q, want Authorization", vary)
	}
}

func TestModuleRegistryDownloadPointsAtTicket(t *testing.T) {
	q := newRegistryStub()
	secret := base64.RawURLEncoding.EncodeToString([]byte("registry-secret"))
	handler := registryProtocolHandler(q, secret)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/simple-governance/capture/aws/1.0.0/download", nil)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	target, err := url.Parse(rec.Header().Get("X-Terraform-Get"))
	if err != nil || !target.IsAbs() {
		t.Fatalf("X-Terraform-Get = %q, want an absolute URL", rec.Header().Get("X-Terraform-Get"))
	}
	if target.Path != "/terraform/modules/v1/download/simple-governance/capture/aws/1.0.0/module.zip" {
		t.Errorf("download path = %q", target.Path)
	}
	ticket := target.Query().Get("ticket")
	if !registry.ValidateTicket(secret, "simple-governance/capture/aws/1.0.0", ticket, time.Now()) {
		t.Errorf("ticket %q does not validate for the module path", ticket)
	}
	if len(q.incremented) != 1 || q.incremented[0] != registryModuleID {
		t.Errorf("download count increments = %v, want [%s]", q.incremented, registryModuleID)
	}
	if expose := rec.Header().Get("Access-Control-Expose-Headers"); expose != "X-Terraform-Get" {
		t.Errorf("Access-Control-Expose-Headers = %q", expose)
	}
}

func TestModuleRegistryServesZipFromGitTag(t *testing.T) {
	repository := initModuleRepository(t, "main.tf", "resource \"null_resource\" \"example\" {}\n")
	q := newRegistryStub()
	q.modules[0].Source = repository
	q.moduleVersions[0].GitTag = strPtr("v1.0.0")

	backend, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	handler := NewRegistry(Deps{
		Store: q, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		PublicURL: "http://registry.test", Storage: backend,
	})

	path := "/download/simple-governance/capture/aws/1.0.0/module.zip"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := readZipEntry(t, rec.Body.Bytes(), "main.tf"); got != "resource \"null_resource\" \"example\" {}\n" {
		t.Errorf("main.tf = %q", got)
	}

	// The second request is served from the object store, not the repository.
	if err := os.RemoveAll(repository); err != nil {
		t.Fatalf("remove repository: %v", err)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("cached status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := readZipEntry(t, rec.Body.Bytes(), "main.tf"); got == "" {
		t.Error("cached archive is missing main.tf")
	}
}

func TestModuleRegistryTicketAllowsDownloadWithoutBearer(t *testing.T) {
	repository := initModuleRepository(t, "main.tf", "# module\n")
	q := newRegistryStub()
	q.modules[0].Source = repository
	q.moduleVersions[0].GitTag = strPtr("v1.0.0")
	secret := base64.RawURLEncoding.EncodeToString([]byte("registry-secret"))

	handler := NewRegistry(Deps{
		Store: q, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		PublicURL: "http://registry.test", InternalTokenSecret: secret,
		Verifiers: []auth.Verifier{groupVerifier{}},
	})

	ticket := registry.SignTicket(secret, "simple-governance/capture/aws/1.0.0", time.Now().Add(time.Minute))
	rec := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet,
		"/download/simple-governance/capture/aws/1.0.0/module.zip?ticket="+url.QueryEscape(ticket), nil)
	handler.ServeHTTP(rec, request)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestModuleRegistryAnswersHeadForArchive(t *testing.T) {
	repository := initModuleRepository(t, "main.tf", "# module\n")
	q := newRegistryStub()
	q.modules[0].Source = repository
	q.moduleVersions[0].GitTag = strPtr("v1.0.0")

	handler := NewRegistry(Deps{
		Store: q, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		PublicURL: "http://registry.test",
	})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodHead,
		"/download/simple-governance/capture/aws/1.0.0/module.zip", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Errorf("HEAD body = %d bytes, want none", rec.Body.Len())
	}
}

func TestModuleRegistryDeniesANonMember(t *testing.T) {
	q := newRegistryStub()
	handler := NewRegistry(Deps{
		Store: q, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Verifiers: []auth.Verifier{groupVerifier{}},
	})

	for _, tc := range []struct {
		name   string
		token  string
		status int
	}{
		{name: "no token", status: http.StatusUnauthorized},
		{name: "outsider", token: "groups:outsider", status: http.StatusForbidden},
		{name: "member", token: "groups:members", status: http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/simple-governance/capture/aws/versions", nil)
			if tc.token != "" {
				request.Header.Set("Authorization", "Bearer "+tc.token)
			}
			handler.ServeHTTP(rec, request)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.status, rec.Body.String())
			}
		})
	}
}

func initModuleRepository(t *testing.T, name, content string) string {
	t.Helper()
	directory := t.TempDir()
	runGit(t, directory, "init", "--quiet")
	if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o600); err != nil {
		t.Fatalf("write module file: %v", err)
	}
	runGit(t, directory, "add", ".")
	runGit(t, directory, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--quiet", "-m", "init")
	runGit(t, directory, "tag", "v1.0.0")
	return directory
}

func runGit(t *testing.T, directory string, args ...string) {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = directory
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, output)
	}
}

func readZipEntry(t *testing.T, data []byte, name string) string {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("read zip: %v", err)
	}
	for _, file := range reader.File {
		if file.Name != name {
			continue
		}
		body, err := file.Open()
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		defer body.Close()
		content, err := io.ReadAll(body)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return string(content)
	}
	t.Fatalf("zip has no %s: %v", name, zipNames(reader.File))
	return ""
}

func zipNames(files []*zip.File) []string {
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, file.Name)
	}
	return names
}
