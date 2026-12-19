package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	vcsprovider "github.com/aminbenmansour/terrakube-go/internal/vcs"
)

// NewCallback builds the public /callback/v1 router. Providers redirect the
// browser here after OAuth authorization, so unlike the management API it
// carries no bearer authentication (upstream permits /callback/v1/**).
func NewCallback(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	a := &API{deps: deps}
	r := chi.NewRouter()
	r.Get("/vcs/{vcsID}", a.vcsOAuthCallback)
	return r
}

// vcsOAuthCallback mirrors upstream's CallbackController and TokenService: it
// looks the connection up by its custom callback id, falls back to the row id,
// exchanges the code and saves the token and status before redirecting.
func (a *API) vcsOAuthCallback(w http.ResponseWriter, r *http.Request) {
	codeValues, hasCode := r.URL.Query()["code"]
	if !hasCode {
		http.Error(w, "Missing required parameter: code", http.StatusBadRequest)
		return
	}
	code := ""
	if len(codeValues) > 0 {
		code = codeValues[0]
	}

	id := param(r, "vcsID")
	provider, found, err := a.findVCSForCallback(r.Context(), id)
	if err != nil {
		a.internalError(w, "find vcs for oauth callback", err)
		return
	}
	if !found {
		http.NotFound(w, r)
		return
	}

	updated := store.UpdateVCSTokenParams{
		ID:              provider.ID,
		AccessToken:     provider.AccessToken,
		RefreshToken:    provider.RefreshToken,
		TokenExpiration: provider.TokenExpiration,
		Status:          strPtr("COMPLETED"),
	}
	failed := false
	if vcsprovider.OAuthSupported(provider.VcsType) {
		token, exchangeErr := vcsprovider.ExchangeOAuthCode(r.Context(), vcsprovider.OAuthRequest{
			Type:         provider.VcsType,
			Endpoint:     strValue(provider.Endpoint),
			ClientID:     strValue(provider.ClientID),
			ClientSecret: strValue(provider.ClientSecret),
			CallbackURL:  oauthCallbackURL(a.deps.Hostname, provider),
			Code:         code,
			AllowLocal:   a.deps.VCSAllowLocal,
		})
		if exchangeErr != nil {
			// The exchange error carries no secret; log the connection and
			// type so the browser still lands on the generic page upstream
			// shows after a failed exchange.
			a.deps.Logger.Warn("VCS OAuth token exchange failed",
				"vcs_id", provider.ID, "vcs_type", provider.VcsType, "error", exchangeErr)
			updated.Status = strPtr("ERROR")
			failed = true
		} else {
			updated.AccessToken = strPtr(token.AccessToken)
			if provider.VcsType != vcsprovider.TypeGitHub {
				updated.RefreshToken = nil
				if token.RefreshToken != "" {
					updated.RefreshToken = strPtr(token.RefreshToken)
				}
				updated.TokenExpiration = pgtype.Timestamptz{
					Time:  time.Now().Add(time.Duration(token.ExpiresIn) * time.Second),
					Valid: true,
				}
			}
		}
	}

	if _, err := a.deps.Store.UpdateVCSToken(r.Context(), updated); err != nil {
		a.internalError(w, "save vcs oauth token", err)
		return
	}
	if failed {
		_, _ = w.Write([]byte("Connected"))
		return
	}
	if redirect := strValue(provider.RedirectUrl); redirect != "" {
		w.Header().Set("Location", redirect)
		w.WriteHeader(http.StatusFound)
		return
	}
	_, _ = w.Write([]byte("Connected"))
}

func (a *API) findVCSForCallback(ctx context.Context, id string) (store.Vc, bool, error) {
	provider, err := a.deps.Store.GetVCSByCallback(ctx, &id)
	if err == nil {
		return provider, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return store.Vc{}, false, err
	}
	if _, parseErr := uuid.Parse(id); parseErr != nil {
		return store.Vc{}, false, nil
	}
	provider, err = a.deps.Store.GetVCS(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Vc{}, false, nil
	}
	if err != nil {
		return store.Vc{}, false, err
	}
	return provider, true, nil
}

// oauthCallbackURL is the redirect_uri upstream sends to GitLab and Azure
// DevOps: https://<hostname>/callback/v1/vcs/<callback or id>.
func oauthCallbackURL(hostname string, provider store.Vc) string {
	callbackID := provider.ID
	if provider.Callback != nil && strings.TrimSpace(*provider.Callback) != "" {
		callbackID = *provider.Callback
	}
	return "https://" + strings.TrimRight(hostname, "/") + "/callback/v1/vcs/" + url.PathEscape(callbackID)
}
