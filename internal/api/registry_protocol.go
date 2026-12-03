package api

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/rbac"
	"github.com/aminbenmansour/terrakube-go/internal/registry"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// NewRegistry builds the private module registry protocol router, mounted at
// /terraform/modules/v1. Paths, headers and payloads mirror upstream's
// ModuleWebServiceImpl; the archive itself is built from the module's git tag.
func NewRegistry(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	a := &API{deps: deps}

	r := chi.NewRouter()
	r.Use(httpapi.CORS(deps.CORSOrigins))
	r.With(a.authenticate).Get("/{organization}/{module}/{provider}/versions", a.registryModuleVersions)
	r.With(a.authenticate).Get("/{organization}/{module}/{provider}/{version}/download", a.registryModuleDownload)
	r.With(a.authenticate).Get("/{organization}/{module}/{provider}/{version}/details", a.registryModuleDetails)
	r.With(a.optionalTicketAuth).Get("/download/{organization}/{module}/{provider}/{version}/module.zip", a.registryModuleZip)
	r.With(a.optionalTicketAuth).Head("/download/{organization}/{module}/{provider}/{version}/module.zip", a.registryModuleZip)
	return r
}

// optionalTicketAuth lets the archive URL through without a bearer token when
// it carries a ticket, the way upstream validates the ticket before the
// security filter would require one.
func (a *API) optionalTicketAuth(next http.Handler) http.Handler {
	authenticated := a.authenticate(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("ticket") != "" {
			next.ServeHTTP(w, r)
			return
		}
		authenticated.ServeHTTP(w, r)
	})
}

type registryVersionsResponse struct {
	Modules []registryVersions `json:"modules"`
}

type registryVersions struct {
	Versions []registryVersion `json:"versions"`
}

type registryVersion struct {
	Version string `json:"version"`
}

func (a *API) registryModuleVersions(w http.ResponseWriter, r *http.Request) {
	organization, ok := a.registryOrganization(w, r)
	if !ok {
		return
	}

	versions := make([]registryVersion, 0)
	if validRegistryIdentifier(param(r, "module")) && validRegistryIdentifier(param(r, "provider")) {
		module, err := a.registryModule(r, organization)
		switch {
		case errors.Is(err, errRegistryNotFound):
		case err != nil:
			a.internalError(w, "get registry module", err)
			return
		default:
			stored, err := a.deps.Store.ListModuleVersions(r.Context(), module.ID)
			if err != nil {
				a.internalError(w, "list module versions", err)
				return
			}
			for _, version := range stored {
				if version.Status != "removed" {
					versions = append(versions, registryVersion{Version: version.Version})
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, private")
	w.Header().Set("Vary", "Authorization")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(registryVersionsResponse{Modules: []registryVersions{{Versions: versions}}})
}

func (a *API) registryModuleDownload(w http.ResponseWriter, r *http.Request) {
	organization, ok := a.registryOrganization(w, r)
	if !ok {
		return
	}
	module, version, err := a.registryModuleVersion(r, organization)
	if errors.Is(err, errRegistryNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.internalError(w, "get registry module version", err)
		return
	}

	path := strings.Join([]string{organization.Name, module.Name, module.Provider, version.Version}, "/")
	target := strings.TrimRight(a.deps.PublicURL, "/") + "/terraform/modules/v1/download/" + path + "/module.zip"
	if ticket := registry.SignTicket(a.deps.InternalTokenSecret, path, time.Now().Add(5*time.Minute)); ticket != "" {
		target += "?ticket=" + url.QueryEscape(ticket)
	}

	if err := a.deps.Store.IncrementModuleDownloadQuantity(r.Context(), module.ID); err != nil {
		a.deps.Logger.Warn("increment module download quantity", "module", module.ID, "error", err)
	}

	w.Header().Set("X-Terraform-Get", target)
	w.Header().Set("Access-Control-Expose-Headers", "X-Terraform-Get")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) registryModuleZip(w http.ResponseWriter, r *http.Request) {
	organization, err := a.deps.Store.GetOrganizationByName(r.Context(), param(r, "organization"))
	if errors.Is(err, pgx.ErrNoRows) || !validRegistryIdentifier(param(r, "organization")) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.internalError(w, "get registry organization", err)
		return
	}

	path := strings.Join([]string{
		organization.Name, param(r, "module"), param(r, "provider"), param(r, "version"),
	}, "/")
	if ticket := r.URL.Query().Get("ticket"); ticket != "" {
		if !registry.ValidateTicket(a.deps.InternalTokenSecret, path, ticket, time.Now()) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
	} else if !a.registryMember(w, r, organization) {
		return
	}

	module, version, err := a.registryModuleVersion(r, organization)
	if errors.Is(err, errRegistryNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.internalError(w, "get registry module version", err)
		return
	}
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		return
	}
	reader, size, err := a.moduleArchive(r.Context(), organization.Name, module, version)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		a.deps.Logger.Error("serve module archive", "module", module.ID, "version", version.Version, "error", err)
		http.Error(w, "The module archive could not be built.", http.StatusInternalServerError)
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")
	if size > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	}
	if _, err := io.Copy(w, reader); err != nil {
		a.deps.Logger.Warn("stream module archive", "module", module.ID, "version", version.Version, "error", err)
	}
}

// registryOrganization resolves the organization in the path and requires the
// caller to be the instance owner or a member of it.
func (a *API) registryOrganization(w http.ResponseWriter, r *http.Request) (store.Organization, bool) {
	name := param(r, "organization")
	if !validRegistryIdentifier(name) {
		w.WriteHeader(http.StatusForbidden)
		return store.Organization{}, false
	}
	organization, err := a.deps.Store.GetOrganizationByName(r.Context(), name)
	if errors.Is(err, pgx.ErrNoRows) {
		w.WriteHeader(http.StatusForbidden)
		return store.Organization{}, false
	}
	if err != nil {
		a.internalError(w, "get registry organization", err)
		return store.Organization{}, false
	}
	if !a.registryMember(w, r, organization) {
		return store.Organization{}, false
	}
	return organization, true
}

// registryMember is the membership half of registryOrganization, shared with
// the ticket path where the bearer token is absent.
func (a *API) registryMember(w http.ResponseWriter, r *http.Request, organization store.Organization) bool {
	if a.callerIsOwner(r) {
		return true
	}
	identity, _ := auth.IdentityFromContext(r.Context())
	access, err := rbac.ResolveOrganization(r.Context(), a.deps.Store, organization.ID, identity.Groups)
	if err != nil {
		a.internalError(w, "resolve registry organization access", err)
		return false
	}
	if !access.Member {
		w.WriteHeader(http.StatusForbidden)
		return false
	}
	return true
}

// errRegistryNotFound is a missing module or version, which the protocol
// answers with 404.
var errRegistryNotFound = errors.New("registry resource not found")

func (a *API) registryModule(r *http.Request, organization store.Organization) (store.Module, error) {
	module, err := a.deps.Store.GetModuleByOrganizationAndName(r.Context(), store.GetModuleByOrganizationAndNameParams{
		OrganizationID: organization.ID,
		Name:           param(r, "module"),
		Provider:       param(r, "provider"),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Module{}, errRegistryNotFound
	}
	if err != nil {
		return store.Module{}, err
	}
	return module, nil
}

func (a *API) registryModuleVersion(r *http.Request, organization store.Organization) (store.Module, store.ModuleVersion, error) {
	version := param(r, "version")
	if !validRegistryVersion(version) {
		return store.Module{}, store.ModuleVersion{}, errRegistryNotFound
	}
	module, err := a.registryModule(r, organization)
	if err != nil {
		return store.Module{}, store.ModuleVersion{}, err
	}
	versions, err := a.deps.Store.ListModuleVersions(r.Context(), module.ID)
	if err != nil {
		return store.Module{}, store.ModuleVersion{}, err
	}
	for _, candidate := range versions {
		if candidate.Version == version && candidate.Status != "removed" {
			return module, candidate, nil
		}
	}
	return store.Module{}, store.ModuleVersion{}, errRegistryNotFound
}

func (a *API) moduleArchive(ctx context.Context, organizationName string, module store.Module, version store.ModuleVersion) (io.ReadCloser, int64, error) {
	key := moduleArchiveKey(organizationName, module, version)
	if a.deps.Storage != nil {
		if object, err := a.deps.Storage.Stat(ctx, key); err == nil {
			reader, err := a.deps.Storage.Get(ctx, key)
			return reader, object.Size, err
		} else if !errors.Is(err, storage.ErrNotFound) {
			return nil, 0, err
		}
	}

	path, cleanup, err := buildModuleArchive(ctx, module, version)
	if err != nil {
		return nil, 0, err
	}
	if a.deps.Storage == nil {
		file, err := os.Open(path)
		if err != nil {
			cleanup()
			return nil, 0, err
		}
		info, err := file.Stat()
		if err != nil {
			file.Close()
			cleanup()
			return nil, 0, err
		}
		return &cleanupReadCloser{ReadCloser: file, cleanup: cleanup}, info.Size(), nil
	}

	file, err := os.Open(path)
	if err != nil {
		cleanup()
		return nil, 0, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		cleanup()
		return nil, 0, err
	}
	err = a.deps.Storage.Put(ctx, key, file, info.Size(), "application/zip")
	file.Close()
	if err != nil {
		cleanup()
		return nil, 0, err
	}
	reader, err := a.deps.Storage.Get(ctx, key)
	cleanup()
	if err != nil {
		return nil, 0, err
	}
	return reader, info.Size(), nil
}

type cleanupReadCloser struct {
	io.ReadCloser
	cleanup func()
}

func (c *cleanupReadCloser) Close() error {
	err := c.ReadCloser.Close()
	c.cleanup()
	return err
}

func moduleArchiveKey(organizationName string, module store.Module, version store.ModuleVersion) string {
	return "registry/modules/" + organizationName + "/" + module.Name + "/" + module.Provider + "/" + version.Version + "/module.zip"
}

// buildModuleArchive clones the module at its tag, drops .git and packs the
// configured folder, mirroring GitServiceImpl.withModuleZip.
func buildModuleArchive(ctx context.Context, module store.Module, version store.ModuleVersion) (string, func(), error) {
	root, err := os.MkdirTemp("", "terrakube-module-*")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(root) }

	tag := version.Version
	if version.GitTag != nil && *version.GitTag != "" {
		tag = *version.GitTag
	}
	if !validGitTag(tag) {
		cleanup()
		return "", nil, errors.New("invalid git tag")
	}

	repository := filepath.Join(root, "repository")
	command := exec.CommandContext(ctx, "git", "clone", "--quiet", "--depth", "1",
		"--branch", tag, "--", module.Source, repository)
	if output, err := command.CombinedOutput(); err != nil {
		cleanup()
		return "", nil, errors.New("clone " + tag + ": " + err.Error() + ": " + strings.TrimSpace(string(output)))
	}
	if err := os.RemoveAll(filepath.Join(repository, ".git")); err != nil {
		cleanup()
		return "", nil, err
	}

	pack := repository
	if module.Folder != nil && *module.Folder != "" {
		folder := filepath.Clean(strings.TrimPrefix(*module.Folder, "/"))
		if folder == "." || folder == ".." || strings.HasPrefix(folder, ".."+string(filepath.Separator)) {
			cleanup()
			return "", nil, errors.New("module folder escapes the repository")
		}
		pack = filepath.Join(repository, folder)
		if info, err := os.Stat(pack); err != nil || !info.IsDir() {
			cleanup()
			return "", nil, errors.New("module folder does not exist")
		}
	}

	archive := filepath.Join(root, "module.zip")
	if err := zipDirectory(pack, archive); err != nil {
		cleanup()
		return "", nil, err
	}
	return archive, cleanup, nil
}

func zipDirectory(root, destination string) error {
	file, err := os.Create(destination)
	if err != nil {
		return err
	}
	writer := zip.NewWriter(file)
	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(relative)
		header.Method = zip.Deflate
		entryWriter, err := writer.CreateHeader(header)
		if err != nil {
			return err
		}
		source, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(entryWriter, source)
		closeErr := source.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if walkErr != nil {
		writer.Close()
		file.Close()
		return walkErr
	}
	if err := writer.Close(); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

var (
	registryIdentifierPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
	registryVersionPattern    = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+_-]{0,127}$`)
	gitTagPattern             = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._+/-]{0,255}$`)
)

func validRegistryIdentifier(value string) bool {
	return registryIdentifierPattern.MatchString(value)
}

func validRegistryVersion(value string) bool {
	return registryVersionPattern.MatchString(value)
}

func validGitTag(value string) bool {
	return gitTagPattern.MatchString(value) && !strings.Contains(value, "..")
}
