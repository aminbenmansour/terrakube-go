package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// NewProviderRegistry builds the private provider registry protocol router,
// mounted at /terraform/providers/v1. Paths, headers and payloads mirror
// upstream's ProviderWebServiceImpl; downloads point at the URLs stored on
// each implementation row.
func NewProviderRegistry(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	a := &API{deps: deps}

	r := chi.NewRouter()
	r.Use(httpapi.CORS(deps.CORSOrigins))
	r.With(a.authenticate).Get("/{organization}/{provider}/versions", a.providerVersions)
	r.With(a.authenticate).Get("/{organization}/{provider}/{version}/download/{os}/{arch}", a.providerDownload)
	return r
}

type providerVersionsResponse struct {
	Versions []providerVersion `json:"versions"`
	Warnings []string          `json:"warnings,omitempty"`
}

type providerVersion struct {
	Version   string             `json:"version"`
	Protocols []string           `json:"protocols"`
	Platforms []providerPlatform `json:"platforms"`
}

type providerPlatform struct {
	Os   string `json:"os"`
	Arch string `json:"arch"`
}

func (a *API) providerVersions(w http.ResponseWriter, r *http.Request) {
	organization, ok := a.registryOrganization(w, r)
	if !ok {
		return
	}

	response := providerVersionsResponse{Versions: []providerVersion{}}
	if validRegistryIdentifier(param(r, "provider")) {
		provider, err := a.provider(r, organization)
		switch {
		case errors.Is(err, errRegistryNotFound):
		case err != nil:
			a.internalError(w, "get registry provider", err)
			return
		default:
			versions, err := a.deps.Store.ListProviderVersions(r.Context(), provider.ID)
			if err != nil {
				a.internalError(w, "list provider versions", err)
				return
			}
			deprecated := make([]string, 0)
			for _, version := range versions {
				if version.Status == "removed" {
					continue
				}
				if version.Status == "deprecated" {
					deprecated = append(deprecated, version.VersionNumber)
				}
				implementations, err := a.deps.Store.ListImplementations(r.Context(), version.ID)
				if err != nil {
					a.internalError(w, "list provider implementations", err)
					return
				}
				platforms := make([]providerPlatform, 0, len(implementations))
				for _, implementation := range implementations {
					platforms = append(platforms, providerPlatform{
						Os:   implementation.Os,
						Arch: stringValue(implementation.Arch),
					})
				}
				response.Versions = append(response.Versions, providerVersion{
					Version:   version.VersionNumber,
					Protocols: strings.Split(version.Protocols, ","),
					Platforms: platforms,
				})
			}
			response.Warnings = providerWarnings(deprecated, organization.Name, provider.Name)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, private")
	w.Header().Set("Vary", "Authorization")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

// providerWarnings is upstream's one-line deprecation summary. The protocol has
// no per-version deprecation, so every lookup repeats it.
func providerWarnings(deprecated []string, organization, provider string) []string {
	if len(deprecated) == 0 {
		return nil
	}
	listed := strings.Join(deprecated[:min(len(deprecated), 5)], ", ")
	if len(deprecated) > 5 {
		listed += " and " + strconv.Itoa(len(deprecated)-5) + " more"
	}
	if len(deprecated) == 1 {
		return []string{"Version " + listed + " of " + organization + "/" + provider +
			" is deprecated. See the private registry for details."}
	}
	return []string{"Versions " + listed + " of " + organization + "/" + provider +
		" are deprecated. See the private registry for details."}
}

type providerFileResponse struct {
	Protocols           []string            `json:"protocols"`
	Os                  string              `json:"os"`
	Arch                string              `json:"arch"`
	Filename            string              `json:"filename"`
	DownloadURL         string              `json:"download_url"`
	ShasumsURL          string              `json:"shasums_url"`
	ShasumsSignatureURL string              `json:"shasums_signature_url"`
	Shasum              string              `json:"shasum"`
	SigningKeys         providerSigningKeys `json:"signing_keys"`
}

type providerSigningKeys struct {
	GPGPublicKeys []providerGPGPublicKey `json:"gpg_public_keys"`
}

type providerGPGPublicKey struct {
	KeyID          string `json:"key_id"`
	AsciiArmor     string `json:"ascii_armor"`
	TrustSignature string `json:"trust_signature"`
	Source         string `json:"source"`
	SourceURL      string `json:"source_url"`
}

func (a *API) providerDownload(w http.ResponseWriter, r *http.Request) {
	organization, ok := a.registryOrganization(w, r)
	if !ok {
		return
	}

	version, implementation, err := a.providerImplementation(r, organization)
	if errors.Is(err, errRegistryNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.internalError(w, "get registry provider implementation", err)
		return
	}

	response := providerFileResponse{
		Protocols:           strings.Split(version.Protocols, ","),
		Os:                  implementation.Os,
		Arch:                stringValue(implementation.Arch),
		Filename:            implementation.Filename,
		DownloadURL:         implementation.DownloadUrl,
		ShasumsURL:          implementation.ShasumsUrl,
		ShasumsSignatureURL: implementation.ShasumsSignatureUrl,
		Shasum:              implementation.Shasum,
		SigningKeys: providerSigningKeys{GPGPublicKeys: []providerGPGPublicKey{{
			KeyID:          implementation.KeyID,
			AsciiArmor:     stringValue(implementation.AsciiArmor),
			TrustSignature: implementation.TrustSignature,
			Source:         implementation.Source,
			SourceURL:      implementation.SourceUrl,
		}}},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, private")
	w.Header().Set("Vary", "Authorization")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

func (a *API) provider(r *http.Request, organization store.Organization) (store.Provider, error) {
	provider, err := a.deps.Store.GetProviderByOrganizationAndName(r.Context(), store.GetProviderByOrganizationAndNameParams{
		OrganizationID: organization.ID,
		Name:           param(r, "provider"),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Provider{}, errRegistryNotFound
	}
	if err != nil {
		return store.Provider{}, err
	}
	return provider, nil
}

func (a *API) providerImplementation(r *http.Request, organization store.Organization) (store.Version, store.Implementation, error) {
	versionNumber := param(r, "version")
	osName := param(r, "os")
	arch := param(r, "arch")
	if !validRegistryVersion(versionNumber) || !validRegistryIdentifier(osName) || !validRegistryIdentifier(arch) {
		return store.Version{}, store.Implementation{}, errRegistryNotFound
	}
	provider, err := a.provider(r, organization)
	if err != nil {
		return store.Version{}, store.Implementation{}, err
	}
	version, err := a.deps.Store.GetProviderVersionByNumber(r.Context(), store.GetProviderVersionByNumberParams{
		ProviderID:    provider.ID,
		VersionNumber: versionNumber,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Version{}, store.Implementation{}, errRegistryNotFound
	}
	if err != nil {
		return store.Version{}, store.Implementation{}, err
	}
	if version.Status == "removed" {
		return store.Version{}, store.Implementation{}, errRegistryNotFound
	}
	implementations, err := a.deps.Store.ListImplementations(r.Context(), version.ID)
	if err != nil {
		return store.Version{}, store.Implementation{}, err
	}
	for _, implementation := range implementations {
		if implementation.Os == osName && stringValue(implementation.Arch) == arch {
			return version, implementation, nil
		}
	}
	return store.Version{}, store.Implementation{}, errRegistryNotFound
}
