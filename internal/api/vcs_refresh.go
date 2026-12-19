package api

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aminbenmansour/terrakube-go/internal/db"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	vcsprovider "github.com/aminbenmansour/terrakube-go/internal/vcs"
)

// VCSRefresher renews OAuth tokens for connections whose refresh token exists
// and whose token_expiration has passed. Upstream schedules one Quartz job per
// connection (hourly for Bitbucket/GitLab, every 30 minutes for Azure DevOps);
// here one sweep refreshes every due connection, matching the token update and
// status-ERROR behaviour.
type VCSRefresher struct {
	Store      store.Querier
	Logger     *slog.Logger
	AllowLocal bool
	Hostname   string
	Now        func() time.Time
	Interval   time.Duration
	// Locker serializes sweeps across replicas; nil skips the lock in tests.
	Locker *db.Locker
}

// NewVCSRefresher builds a refresher with the production clock and interval.
func NewVCSRefresher(st store.Querier, logger *slog.Logger, allowLocal bool, hostname string) *VCSRefresher {
	return &VCSRefresher{
		Store:      st,
		Logger:     logger,
		AllowLocal: allowLocal,
		Hostname:   hostname,
		Now:        time.Now,
		Interval:   time.Minute,
	}
}

// Run ticks until ctx is cancelled.
func (r *VCSRefresher) Run(ctx context.Context) {
	interval := r.Interval
	if interval <= 0 {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	r.Tick(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.Tick(ctx)
		}
	}
}

// Tick refreshes every due connection.
func (r *VCSRefresher) Tick(ctx context.Context) {
	if r.Locker != nil {
		release, ok, err := r.Locker.TryLockKey(ctx, db.VCSRefreshLockKey)
		if err != nil {
			if ctx.Err() == nil {
				r.logger().Warn("acquire VCS refresh lock", "error", err)
			}
			return
		}
		if !ok {
			return
		}
		defer release()
	}
	rows, err := r.Store.ListVCSForRefresh(ctx)
	if err != nil {
		if ctx.Err() == nil {
			r.logger().Warn("list VCS connections due for refresh", "error", err)
		}
		return
	}
	for _, provider := range rows {
		r.refresh(ctx, provider)
	}
}

func (r *VCSRefresher) refresh(ctx context.Context, provider store.Vc) {
	token, err := vcsprovider.RefreshOAuthToken(ctx, vcsprovider.OAuthRequest{
		Type:         provider.VcsType,
		Endpoint:     strValue(provider.Endpoint),
		ClientID:     strValue(provider.ClientID),
		ClientSecret: strValue(provider.ClientSecret),
		CallbackURL:  oauthCallbackURL(r.Hostname, provider),
		RefreshToken: strValue(provider.RefreshToken),
		AllowLocal:   r.AllowLocal,
	})
	if err != nil {
		r.logger().Warn("VCS OAuth token refresh failed",
			"vcs_id", provider.ID, "vcs_type", provider.VcsType, "error", err)
		if _, updateErr := r.Store.UpdateVCSToken(ctx, store.UpdateVCSTokenParams{
			ID:              provider.ID,
			AccessToken:     provider.AccessToken,
			RefreshToken:    provider.RefreshToken,
			TokenExpiration: provider.TokenExpiration,
			Status:          strPtr("ERROR"),
		}); updateErr != nil && ctx.Err() == nil {
			r.logger().Warn("mark VCS refresh error", "vcs_id", provider.ID, "error", updateErr)
		}
		return
	}

	refreshToken := provider.RefreshToken
	if token.RefreshToken != "" {
		refreshToken = strPtr(token.RefreshToken)
	}
	expiration := pgtype.Timestamptz{
		Time:  r.now().Add(time.Duration(token.ExpiresIn) * time.Second),
		Valid: true,
	}
	if _, err := r.Store.UpdateVCSToken(ctx, store.UpdateVCSTokenParams{
		ID:              provider.ID,
		AccessToken:     strPtr(token.AccessToken),
		RefreshToken:    refreshToken,
		TokenExpiration: expiration,
		Status:          strPtr("COMPLETED"),
	}); err != nil && ctx.Err() == nil {
		r.logger().Warn("save refreshed VCS token", "vcs_id", provider.ID, "error", err)
	}
}

func (r *VCSRefresher) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

func (r *VCSRefresher) logger() *slog.Logger {
	if r.Logger != nil {
		return r.Logger
	}
	return slog.Default()
}
