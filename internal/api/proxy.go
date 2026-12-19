package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/netguard"
	"github.com/aminbenmansour/terrakube-go/internal/notification"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

var proxyVarPattern = regexp.MustCompile(`\{\{var\.(\w+)\}\}`)

type proxyVar struct {
	value     string
	sensitive bool
}

// NewProxy builds the root /proxy/v1 router upstream mounts for its
// workspace-variable proxy.
func NewProxy(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	h := &proxyHandler{a: &API{deps: deps}, client: proxyHTTPClient(deps.ProxyClient)}
	r := chi.NewRouter()
	r.Use(httpapi.CORS(deps.CORSOrigins))
	r.Use(httpapi.LimitBody(jsonapi.MaxBodyBytes))
	r.Use(h.a.authenticate)
	r.HandleFunc("/*", h.serve)
	r.HandleFunc("/", h.serve)
	return r
}

type proxyHandler struct {
	a      *API
	client *http.Client
}

// proxyHTTPClient mirrors upstream's RestTemplateFactory: 10s to connect, 30s
// overall, no redirects (the SSRF check only sees the original host) and a
// pinned dialer so DNS cannot rebind after validation.
func proxyHTTPClient(custom *http.Client) *http.Client {
	if custom != nil {
		client := *custom
		client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		return &client
	}
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			Proxy:                 nil,
			DialContext:           netguard.Dial(notification.DisallowedDestination),
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
			IdleConnTimeout:       30 * time.Second,
			DisableCompression:    true,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func (h *proxyHandler) serve(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch:
	default:
		writeProxyText(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	// Upstream's POST mapping consumes only JSON and form bodies; a body of
	// another media type is refused during handler mapping, before authz.
	if r.Method == http.MethodPost && !proxyPostMediaType(r.Header.Get("Content-Type")) {
		writeProxyText(w, http.StatusUnsupportedMediaType, "Unsupported Media Type")
		return
	}

	query := r.URL.Query()
	if !query.Has("workspaceId") {
		writeProxyText(w, http.StatusBadRequest, "Missing required parameter: workspaceId")
		return
	}
	workspaceID, err := uuid.Parse(query.Get("workspaceId"))
	if err != nil {
		writeProxyText(w, http.StatusBadRequest, "Invalid workspaceId")
		return
	}
	if !query.Has("targetUrl") {
		writeProxyText(w, http.StatusBadRequest, "Missing required parameter: targetUrl")
		return
	}

	ws, err := h.a.deps.Store.GetWorkspace(r.Context(), workspaceID.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Upstream's ProxyAccessService returns false for a missing
			// workspace, so the caller sees 403 rather than 404.
			writePermissionDenied(w, r.Method)
			return
		}
		h.a.internalError(w, "load proxy workspace", err)
		return
	}
	access, err := h.a.resolveWorkspaceAuthorization(r, ws)
	if err != nil {
		h.a.internalError(w, "resolve proxy access", err)
		return
	}
	if !access.Owner && (!access.Member || !access.Permissions.ManageWorkspace) {
		writePermissionDenied(w, r.Method)
		return
	}

	vars, err := h.fetchVariables(r.Context(), ws)
	if err != nil {
		h.a.internalError(w, "load proxy variables", err)
		return
	}
	targetURL, err := replaceVarsInURL(query.Get("targetUrl"), vars)
	if err != nil {
		writeProxyText(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := notification.ValidateDestination("proxy", targetURL, true); err != nil {
		h.a.deps.Logger.Warn("blocked proxy request to disallowed destination",
			"workspace_id", ws.ID)
		writeProxyText(w, http.StatusForbidden, "Target URL destination is not allowed")
		return
	}

	headers := http.Header{}
	if query.Has("proxyheaders") {
		var custom map[string]string
		if err := json.Unmarshal([]byte(query.Get("proxyheaders")), &custom); err != nil || custom == nil {
			writeProxyText(w, http.StatusBadRequest, "Invalid proxyheaders format")
			return
		}
		for key, value := range custom {
			headers.Set(key, replaceVars(value, vars))
		}
	}

	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		h.a.internalError(w, "read proxy body", err)
		return
	}
	body := string(rawBody)
	if body != "" {
		if interpolated, ok := interpolateProxyBody(body, vars); ok {
			body = interpolated
		}
	}

	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}
	request, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, bodyReader)
	if err != nil {
		writeProxyText(w, http.StatusInternalServerError, "Error forwarding request")
		return
	}
	request.Header = headers

	response, err := h.client.Do(request)
	if err != nil {
		// Do not log the error text: it can carry the target URL and any
		// interpolated non-sensitive query values.
		h.a.deps.Logger.Warn("proxy request failed", "method", r.Method, "workspace_id", ws.ID)
		writeProxyText(w, http.StatusInternalServerError, "Error forwarding request")
		return
	}
	defer response.Body.Close()

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(response.StatusCode)
	_, _ = io.Copy(w, response.Body)
}

func (h *proxyHandler) fetchVariables(ctx context.Context, ws store.Workspace) (map[string]proxyVar, error) {
	vars := make(map[string]proxyVar)
	globals, err := h.a.deps.Store.ListGlobalVariablesByOrganization(ctx, ws.OrganizationID)
	if err != nil {
		return nil, err
	}
	for _, variable := range globals {
		vars[variable.VariableKey] = proxyVar{value: variable.VariableValue, sensitive: variable.Sensitive}
	}
	locals, err := h.a.deps.Store.ListVariablesByWorkspace(ctx, ws.ID)
	if err != nil {
		return nil, err
	}
	for _, variable := range locals {
		vars[variable.VariableKey] = proxyVar{value: variable.VariableValue, sensitive: variable.Sensitive}
	}
	return vars, nil
}

// interpolateProxyBody mirrors ProxyService's body step: URL-decode the body,
// read a JSON "proxyBody" node and interpolate it. Any parse failure leaves the
// original body untouched.
func interpolateProxyBody(raw string, vars map[string]proxyVar) (string, bool) {
	decoded, err := url.QueryUnescape(raw)
	if err != nil {
		return raw, false
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal([]byte(decoded), &document); err != nil {
		return raw, false
	}
	node, ok := document["proxyBody"]
	if !ok {
		return raw, false
	}
	trimmed := strings.TrimSpace(string(node))
	switch {
	case strings.HasPrefix(trimmed, `"`):
		var value string
		if err := json.Unmarshal(node, &value); err != nil {
			return raw, false
		}
		return replaceVars(value, vars), true
	case strings.HasPrefix(trimmed, "{"), strings.HasPrefix(trimmed, "["):
		return replaceVars("", vars), true
	case trimmed == "":
		return raw, false
	default:
		return replaceVars(trimmed, vars), true
	}
}

func replaceVars(input string, vars map[string]proxyVar) string {
	return proxyVarPattern.ReplaceAllStringFunc(input, func(token string) string {
		key := token[len("{{var.") : len(token)-len("}}")]
		if variable, ok := vars[key]; ok {
			return variable.value
		}
		return token
	})
}

func replaceVarsInURL(input string, vars map[string]proxyVar) (string, error) {
	var firstErr error
	replaced := proxyVarPattern.ReplaceAllStringFunc(input, func(token string) string {
		if firstErr != nil {
			return token
		}
		key := token[len("{{var.") : len(token)-len("}}")]
		variable, ok := vars[key]
		if !ok {
			return token
		}
		if variable.sensitive {
			firstErr = fmt.Errorf("Interpolation of sensitive variable '%s' into URL is strictly forbidden", key)
			return token
		}
		return variable.value
	})
	if firstErr != nil {
		return "", firstErr
	}
	return replaced, nil
}

func proxyPostMediaType(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	return mediaType == "application/json" || mediaType == "application/x-www-form-urlencoded"
}

func writeProxyText(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}
