package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/go-chi/chi/v5"
)

// Upstream's TfCloudController strings.
const (
	importerInvalidURLMessage = "Invalid Importer URL, only approved URL are allowed please check with your Terrakube admin"
	importerRateLimitMessage  = "Terraform Cloud API rate limit exceeded. Please wait a moment and try again."
)

// NewImporter builds the /importer/tfcloud router upstream mounts for its
// Terraform Cloud workspace importer.
func NewImporter(deps Deps) http.Handler {
	return newImporterHandler(deps).router()
}

type importerHandler struct {
	a           *API
	allowedURLs string
	hostname    string
	// Test seams; nil uses the network/sleep defaults.
	resolve    func(context.Context, string) ([]net.IP, error)
	httpClient *http.Client
	sleep      func(context.Context, time.Duration) error
}

func newImporterHandler(deps Deps) *importerHandler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	hostname := strings.TrimSpace(deps.Hostname)
	if hostname == "" {
		if u, err := url.Parse(deps.PublicURL); err == nil && u.Host != "" {
			hostname = u.Host
		} else {
			hostname = "localhost:8080"
		}
	}
	return &importerHandler{
		a:           &API{deps: deps},
		allowedURLs: deps.ImporterAllowedURL,
		hostname:    hostname,
	}
}

func (h *importerHandler) router() http.Handler {
	r := chi.NewRouter()
	r.Use(httpapi.CORS(h.a.deps.CORSOrigins))
	r.Use(httpapi.LimitBody(jsonapi.MaxBodyBytes))
	r.Use(h.a.authenticate)
	r.Get("/workspaces", h.listImporterWorkspaces)
	r.Get("/workspaces/{workspaceID}/varsets", h.listImporterVarsets)
	r.Get("/workspaces/{workspaceID}/sensitive-variables", h.listImporterSensitiveVariables)
	r.Post("/workspaces", h.importImporterWorkspace)
	return r
}

func (h *importerHandler) lookupIPs(ctx context.Context, host string) ([]net.IP, error) {
	if h.resolve != nil {
		return h.resolve(ctx, host)
	}
	if ip := net.ParseIP(host); ip != nil {
		return []net.IP{ip}, nil
	}
	return net.DefaultResolver.LookupIP(ctx, "ip", host)
}

func importerBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		if v4[0] == 169 && v4[1] == 254 {
			return true
		}
		ip = v4
	}
	return ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() || ip.IsMulticast()
}

// validateImporterURL implements the upstream allowlist check (scheme, host,
// effective port, optional path prefix) and rejects hosts resolving to any
// address the importer must not reach.
func (h *importerHandler) validateImporterURL(ctx context.Context, raw string) error {
	if strings.TrimSpace(raw) == "" {
		return errors.New("blank importer URL")
	}
	apiURL, err := url.Parse(raw)
	if err != nil {
		return err
	}
	scheme := strings.ToLower(apiURL.Scheme)
	if scheme != "http" && scheme != "https" {
		return errors.New("unsupported importer URL scheme")
	}
	if apiURL.User != nil {
		return errors.New("userinfo is not allowed in the importer URL")
	}
	host := apiURL.Hostname()
	if strings.TrimSpace(host) == "" {
		return errors.New("importer URL has no host")
	}
	if strings.TrimSpace(h.allowedURLs) == "" {
		return errors.New("no importer URLs are allowed")
	}
	matched := false
	for _, entry := range strings.Split(h.allowedURLs, ",") {
		allowed := strings.TrimSpace(entry)
		if allowed == "" {
			continue
		}
		allowedURL, err := url.Parse(allowed)
		if err != nil {
			continue
		}
		allowedScheme := strings.ToLower(allowedURL.Scheme)
		if allowedScheme != scheme {
			continue
		}
		if !strings.EqualFold(allowedURL.Hostname(), host) {
			continue
		}
		if importerPort(apiURL, scheme) != importerPort(allowedURL, allowedScheme) {
			continue
		}
		allowedPath := allowedURL.Path
		if strings.TrimSpace(allowedPath) != "" && allowedPath != "/" {
			normalizedAllowed := allowedPath
			if !strings.HasSuffix(normalizedAllowed, "/") {
				normalizedAllowed += "/"
			}
			apiPath := apiURL.Path
			if apiPath == "" {
				apiPath = "/"
			}
			if !strings.HasSuffix(apiPath, "/") {
				apiPath += "/"
			}
			if !strings.HasPrefix(apiPath, normalizedAllowed) {
				continue
			}
		}
		matched = true
		break
	}
	if !matched {
		return errors.New("importer URL is not allowed")
	}
	ips, err := h.lookupIPs(ctx, host)
	if err != nil || len(ips) == 0 {
		return errors.New("importer URL host could not be resolved")
	}
	for _, ip := range ips {
		if importerBlockedIP(ip) {
			return errors.New("importer URL host resolves to a blocked address")
		}
	}
	return nil
}

func importerPort(u *url.URL, scheme string) string {
	if port := u.Port(); port != "" {
		return port
	}
	if scheme == "https" {
		return "443"
	}
	return "80"
}

// validateOutboundURL checks a URL whose destination came from a response (a
// hosted state download or a redirect) rather than from the allowlisted API
// header. It is not allowlisted, but it must still be a public HTTP(S) host.
func (h *importerHandler) validateOutboundURL(ctx context.Context, raw string) error {
	if strings.TrimSpace(raw) == "" {
		return errors.New("blank URL")
	}
	target, err := url.Parse(raw)
	if err != nil {
		return err
	}
	scheme := strings.ToLower(target.Scheme)
	if scheme != "http" && scheme != "https" {
		return errors.New("unsupported URL scheme")
	}
	if target.User != nil {
		return errors.New("userinfo is not allowed in the URL")
	}
	host := target.Hostname()
	if strings.TrimSpace(host) == "" {
		return errors.New("URL has no host")
	}
	ips, err := h.lookupIPs(ctx, host)
	if err != nil || len(ips) == 0 {
		return errors.New("URL host could not be resolved")
	}
	for _, ip := range ips {
		if importerBlockedIP(ip) {
			return errors.New("URL host resolves to a blocked address")
		}
	}
	return nil
}

func (h *importerHandler) outboundHTTPClient() *http.Client {
	base := h.httpClient
	if base == nil {
		base = &http.Client{Transport: &http.Transport{
			Proxy:                 nil,
			DialContext:           h.safeDialContext(),
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
			IdleConnTimeout:       30 * time.Second,
		}}
	}
	client := *base
	client.CheckRedirect = h.checkRedirect
	return &client
}

// safeDialContext resolves and checks every address before dialling one of
// them, so a name cannot answer with a public address during validation and an
// internal one at connect time.
func (h *importerHandler) safeDialContext() func(context.Context, string, string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips, err := h.lookupIPs(ctx, host)
		if err != nil || len(ips) == 0 {
			return nil, errors.New("host could not be resolved")
		}
		for _, ip := range ips {
			if importerBlockedIP(ip) {
				return nil, errors.New("host resolves to a blocked address")
			}
		}
		var lastErr error
		for _, ip := range ips {
			conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
			if err == nil {
				return conn, nil
			}
			lastErr = err
		}
		if lastErr == nil {
			lastErr = errors.New("host has no usable address")
		}
		return nil, lastErr
	}
}

func (h *importerHandler) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if err := h.validateOutboundURL(req.Context(), req.URL.String()); err != nil {
		return err
	}
	if len(via) > 0 && !sameOrigin(req.URL, via[0].URL) {
		req.Header.Del("Authorization")
	}
	return nil
}

func sameOrigin(a, b *url.URL) bool {
	if !strings.EqualFold(a.Scheme, b.Scheme) || !strings.EqualFold(a.Hostname(), b.Hostname()) {
		return false
	}
	return importerPort(a, strings.ToLower(a.Scheme)) == importerPort(b, strings.ToLower(b.Scheme))
}

func (h *importerHandler) sleepContext(ctx context.Context, d time.Duration) error {
	if h.sleep != nil {
		return h.sleep(ctx, d)
	}
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// requireTFCHeaders mirrors Spring's required @RequestHeader handling: an
// absent header is a 400, an empty one proceeds to URL validation.
func requireTFCHeaders(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	if len(r.Header.Values("X-TFC-Url")) == 0 || len(r.Header.Values("X-TFC-Token")) == 0 {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return "", "", false
	}
	return r.Header.Get("X-TFC-Url"), r.Header.Get("X-TFC-Token"), true
}

func writeImporterJSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func writeImporterPlain(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain;charset=UTF-8")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func writeImporterRateLimit(w http.ResponseWriter, err *importerRateLimitError) {
	if err.retryAfter != "" {
		w.Header().Set("Retry-After", err.retryAfter)
	}
	writeImporterPlain(w, http.StatusTooManyRequests, importerRateLimitMessage)
}

func (h *importerHandler) listImporterWorkspaces(w http.ResponseWriter, r *http.Request) {
	apiURL, token, ok := requireTFCHeaders(w, r)
	if !ok {
		return
	}
	if _, present := r.URL.Query()["organization"]; !present {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	if err := h.validateImporterURL(r.Context(), apiURL); err != nil {
		writeImporterJSON(w, http.StatusForbidden, []struct{}{})
		return
	}
	client := h.newTFCClient(apiURL, token)
	workspaces, err := client.listWorkspaces(r.Context(), r.URL.Query().Get("organization"))
	if err != nil {
		var rateErr *importerRateLimitError
		if errors.As(err, &rateErr) {
			writeImporterRateLimit(w, rateErr)
			return
		}
		h.a.deps.Logger.Warn("importer list workspaces failed", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	writeImporterJSON(w, http.StatusOK, workspaces)
}

func (h *importerHandler) listImporterVarsets(w http.ResponseWriter, r *http.Request) {
	apiURL, token, ok := requireTFCHeaders(w, r)
	if !ok {
		return
	}
	if err := h.validateImporterURL(r.Context(), apiURL); err != nil {
		writeImporterPlain(w, http.StatusForbidden, importerInvalidURLMessage)
		return
	}
	client := h.newTFCClient(apiURL, token)
	varsets, err := client.listWorkspaceVarsets(r.Context(), chi.URLParam(r, "workspaceID"))
	if err != nil {
		var rateErr *importerRateLimitError
		if errors.As(err, &rateErr) {
			writeImporterRateLimit(w, rateErr)
			return
		}
		h.a.deps.Logger.Warn("importer list varsets failed", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	writeImporterJSON(w, http.StatusOK, varsets)
}

func (h *importerHandler) listImporterSensitiveVariables(w http.ResponseWriter, r *http.Request) {
	apiURL, token, ok := requireTFCHeaders(w, r)
	if !ok {
		return
	}
	if err := h.validateImporterURL(r.Context(), apiURL); err != nil {
		writeImporterPlain(w, http.StatusForbidden, importerInvalidURLMessage)
		return
	}
	client := h.newTFCClient(apiURL, token)
	previews, err := client.listSensitiveVariables(r.Context(), chi.URLParam(r, "workspaceID"))
	if err != nil {
		var rateErr *importerRateLimitError
		if errors.As(err, &rateErr) {
			writeImporterRateLimit(w, rateErr)
			return
		}
		h.a.deps.Logger.Warn("importer list sensitive variables failed", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	writeImporterJSON(w, http.StatusOK, previews)
}

func (h *importerHandler) importImporterWorkspace(w http.ResponseWriter, r *http.Request) {
	apiURL, token, ok := requireTFCHeaders(w, r)
	if !ok {
		return
	}
	var req importerWorkspaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	if err := h.validateImporterURL(r.Context(), apiURL); err != nil {
		writeImporterPlain(w, http.StatusForbidden, importerInvalidURLMessage)
		return
	}
	client := h.newTFCClient(apiURL, token)
	result, err := h.runImport(r.Context(), client, req, callerEmail(r))
	if err != nil {
		var rateErr *importerRateLimitError
		if errors.As(err, &rateErr) {
			writeImporterRateLimit(w, rateErr)
			return
		}
		h.a.deps.Logger.Warn("importer import workspace failed", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	writeImporterPlain(w, http.StatusOK, result)
}

func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func importerEscapeHTML(value string) string {
	return strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&#39;",
	).Replace(value)
}
