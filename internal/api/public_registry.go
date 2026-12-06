package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
)

// defaultPublicRegistry is the registry the UI's module and provider browser
// searches, matching upstream's PublicRegistryProxyService.
const defaultPublicRegistry = "https://registry.terraform.io"

// registryBodyLimit caps one upstream response, as upstream's 16 MB codec does.
const registryBodyLimit = 16 << 20

// NewPublicRegistry builds /registry/v1, upstream's proxy in front of the public
// Terraform registry. The UI calls it on the API origin, with the user's token.
func NewPublicRegistry(deps Deps) http.Handler {
	a := &API{deps: deps}
	if a.deps.RegistryURL == "" {
		a.deps.RegistryURL = defaultPublicRegistry
	}
	r := chi.NewRouter()
	r.Use(httpapi.CORS(deps.CORSOrigins))
	r.Use(a.authenticate)
	r.Get("/providers", a.searchPublicProviders)
	r.Get("/modules", a.searchPublicModules)
	r.Get("/providers/{namespace}/{name}/versions", a.publicProviderVersions)
	r.Get("/providers/{namespace}/{name}", a.publicProvider)
	r.Get("/providers/{namespace}/{name}/{version}", a.publicProviderVersion)
	r.Get("/providers/{namespace}/{name}/{version}/download/{os}/{arch}", a.publicProviderDownload)
	return r
}

// registryGet fetches base+path and returns the upstream status and body. A
// transport failure or a 5xx becomes a 502 with upstream's fixed body, which
// the UI shows as a retry, not its global outage screen. A 4xx is passed
// through so the page can explain an unknown provider.
func (a *API) registryGet(w http.ResponseWriter, path string, query url.Values) (int, []byte, bool) {
	target := strings.TrimRight(a.deps.RegistryURL, "/") + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	request, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		a.registryUnavailable(w)
		return 0, nil, false
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "Terrakube/1.0 (https://terrakube.io)")

	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		a.registryUnavailable(w)
		return 0, nil, false
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, registryBodyLimit))
	if err != nil {
		a.registryUnavailable(w)
		return 0, nil, false
	}
	if response.StatusCode >= 500 {
		a.registryUnavailable(w)
		return 0, nil, false
	}
	if response.StatusCode >= 400 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(response.StatusCode)
		_, _ = w.Write(body)
		return 0, nil, false
	}
	return response.StatusCode, body, true
}

func (a *API) registryUnavailable(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	_, _ = w.Write([]byte(`{"error":"The public registry is unavailable. Try again later."}`))
}

func (a *API) registryPassThrough(w http.ResponseWriter, path string) {
	status, body, ok := a.registryGet(w, path, nil)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// searchPublicProviders asks the v2 API, which filters by name reliably, and
// answers the v1 shape the UI expects, as upstream does.
func (a *API) searchPublicProviders(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	limit := registryLimit(r)
	status, body, ok := a.registryGet(w, "/v2/providers", url.Values{
		"filter[name]": {query},
		"page[size]":   {strconv.Itoa(limit)},
	})
	if !ok {
		return
	}

	var upstream struct {
		Data []struct {
			Attributes struct {
				Namespace   string `json:"namespace"`
				Name        string `json:"name"`
				Description string `json:"description"`
				Source      string `json:"source"`
				Downloads   int64  `json:"downloads"`
				Tier        string `json:"tier"`
				LogoURL     string `json:"logo-url"`
			} `json:"attributes"`
		} `json:"data"`
		Meta struct {
			Pagination struct {
				PageSize    int  `json:"page-size"`
				CurrentPage int  `json:"current-page"`
				NextPage    *int `json:"next-page"`
			} `json:"pagination"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(body, &upstream); err != nil {
		a.registryUnavailable(w)
		return
	}

	type provider struct {
		ID          string `json:"id"`
		Namespace   string `json:"namespace"`
		Name        string `json:"name"`
		Alias       any    `json:"alias"`
		Version     string `json:"version"`
		Tag         string `json:"tag"`
		Description string `json:"description"`
		Source      string `json:"source"`
		PublishedAt string `json:"published_at"`
		Downloads   int64  `json:"downloads"`
		Tier        string `json:"tier"`
		LogoURL     string `json:"logo_url"`
	}
	providers := make([]provider, 0, len(upstream.Data))
	for _, item := range upstream.Data {
		attrs := item.Attributes
		logoURL := attrs.LogoURL
		if strings.HasPrefix(logoURL, "/") {
			logoURL = strings.TrimRight(a.deps.RegistryURL, "/") + logoURL
		}
		tier := attrs.Tier
		if tier == "" {
			tier = "community"
		}
		providers = append(providers, provider{
			ID:          attrs.Namespace + "/" + attrs.Name,
			Namespace:   attrs.Namespace,
			Name:        attrs.Name,
			Version:     "",
			Tag:         "",
			Description: attrs.Description,
			Source:      attrs.Source,
			PublishedAt: "",
			Downloads:   attrs.Downloads,
			Tier:        tier,
			LogoURL:     logoURL,
		})
	}

	pageSize := upstream.Meta.Pagination.PageSize
	if pageSize == 0 {
		pageSize = limit
	}
	currentPage := upstream.Meta.Pagination.CurrentPage
	if currentPage == 0 {
		currentPage = 1
	}
	meta := map[string]any{
		"limit":          pageSize,
		"current_offset": (currentPage - 1) * pageSize,
		"next_offset":    nil,
		"next_url":       nil,
	}
	if upstream.Meta.Pagination.NextPage != nil {
		meta["next_offset"] = (*upstream.Meta.Pagination.NextPage - 1) * pageSize
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"providers": providers, "meta": meta})
}

func (a *API) searchPublicModules(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	status, body, ok := a.registryGet(w, "/v1/modules/search", url.Values{
		"q":     {query},
		"limit": {strconv.Itoa(registryLimit(r))},
	})
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func (a *API) publicProviderVersions(w http.ResponseWriter, r *http.Request) {
	a.registryPassThrough(w, "/v1/providers/"+url.PathEscape(chi.URLParam(r, "namespace"))+
		"/"+url.PathEscape(chi.URLParam(r, "name"))+"/versions")
}

func (a *API) publicProvider(w http.ResponseWriter, r *http.Request) {
	a.registryPassThrough(w, "/v1/providers/"+url.PathEscape(chi.URLParam(r, "namespace"))+
		"/"+url.PathEscape(chi.URLParam(r, "name")))
}

func (a *API) publicProviderVersion(w http.ResponseWriter, r *http.Request) {
	a.registryPassThrough(w, "/v1/providers/"+url.PathEscape(chi.URLParam(r, "namespace"))+
		"/"+url.PathEscape(chi.URLParam(r, "name"))+"/"+url.PathEscape(chi.URLParam(r, "version")))
}

func (a *API) publicProviderDownload(w http.ResponseWriter, r *http.Request) {
	a.registryPassThrough(w, "/v1/providers/"+url.PathEscape(chi.URLParam(r, "namespace"))+
		"/"+url.PathEscape(chi.URLParam(r, "name"))+"/"+url.PathEscape(chi.URLParam(r, "version"))+
		"/download/"+url.PathEscape(chi.URLParam(r, "os"))+"/"+url.PathEscape(chi.URLParam(r, "arch")))
}

func registryLimit(r *http.Request) int {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 {
		return 20
	}
	return limit
}
