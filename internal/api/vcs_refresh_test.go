package api

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type refreshStub struct {
	store.Querier
	due     []store.Vc
	updated []store.UpdateVCSTokenParams
}

func (s *refreshStub) ListVCSForRefresh(context.Context) ([]store.Vc, error) {
	return s.due, nil
}

func (s *refreshStub) UpdateVCSToken(_ context.Context, arg store.UpdateVCSTokenParams) (store.Vc, error) {
	s.updated = append(s.updated, arg)
	return store.Vc{ID: arg.ID}, nil
}

func TestVCSRefresherRenewsDueToken(t *testing.T) {
	var gotQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			t.Errorf("path = %s", r.URL.Path)
		}
		gotQuery = r.URL.RawQuery
		writeJSON(w, `{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600}`)
	}))
	t.Cleanup(server.Close)

	q := &refreshStub{due: []store.Vc{{
		ID: vcsID, VcsType: "GITLAB", ClientID: strPtr("gl-client"),
		ClientSecret: strPtr("gl-secret"), Endpoint: strPtr(server.URL),
		Callback: strPtr("cb-gitlab"), AccessToken: strPtr("old-access"),
		RefreshToken: strPtr("old-refresh"), Status: strPtr("COMPLETED"),
	}}}
	now := time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC)
	refresher := NewVCSRefresher(q, slog.New(slog.NewTextHandler(io.Discard, nil)), true, "terrakube.example.com")
	refresher.Now = func() time.Time { return now }
	refresher.Tick(context.Background())

	if len(q.updated) != 1 {
		t.Fatalf("updates = %d, want 1", len(q.updated))
	}
	updated := q.updated[0]
	if updated.ID != vcsID || updated.Status == nil || *updated.Status != "COMPLETED" {
		t.Fatalf("updated = %+v", updated)
	}
	if updated.AccessToken == nil || *updated.AccessToken != "new-access" ||
		updated.RefreshToken == nil || *updated.RefreshToken != "new-refresh" {
		t.Fatalf("tokens = %v / %v", updated.AccessToken, updated.RefreshToken)
	}
	if !updated.TokenExpiration.Valid || !updated.TokenExpiration.Time.Equal(now.Add(time.Hour)) {
		t.Fatalf("expiration = %v, want %v", updated.TokenExpiration, now.Add(time.Hour))
	}
	for _, want := range []string{
		"client_id=gl-client", "client_secret=gl-secret", "refresh_token=old-refresh",
		"grant_type=refresh_token",
		"redirect_uri=https%3A%2F%2Fterrakube.example.com%2Fcallback%2Fv1%2Fvcs%2Fcb-gitlab",
	} {
		if !strings.Contains(gotQuery, want) {
			t.Errorf("refresh query = %q, missing %q", gotQuery, want)
		}
	}
}

func TestVCSRefresherMarksErrorWithoutLeakingSecrets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"message":"invalid_grant"}`, http.StatusUnauthorized)
	}))
	t.Cleanup(server.Close)

	expiration := pgtype.Timestamptz{Time: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC), Valid: true}
	q := &refreshStub{due: []store.Vc{{
		ID: vcsID, VcsType: "GITLAB", ClientID: strPtr("gl-client"),
		ClientSecret: strPtr("super-secret"), Endpoint: strPtr(server.URL),
		Callback: strPtr("cb-gitlab"), AccessToken: strPtr("old-access"),
		RefreshToken: strPtr("old-refresh"), TokenExpiration: expiration,
		Status: strPtr("COMPLETED"),
	}}}
	var logs bytes.Buffer
	refresher := NewVCSRefresher(q, slog.New(slog.NewTextHandler(&logs, nil)), true, "terrakube.example.com")
	refresher.Tick(context.Background())

	if len(q.updated) != 1 {
		t.Fatalf("updates = %d, want 1", len(q.updated))
	}
	updated := q.updated[0]
	if updated.Status == nil || *updated.Status != "ERROR" {
		t.Fatalf("status = %v, want ERROR", updated.Status)
	}
	if updated.AccessToken == nil || *updated.AccessToken != "old-access" ||
		updated.RefreshToken == nil || *updated.RefreshToken != "old-refresh" {
		t.Fatalf("failed refresh changed tokens: %+v", updated)
	}
	if !updated.TokenExpiration.Valid || !updated.TokenExpiration.Time.Equal(expiration.Time) {
		t.Fatalf("expiration = %v, want unchanged", updated.TokenExpiration)
	}
	for _, secret := range []string{"super-secret", "old-refresh", "old-access"} {
		if strings.Contains(logs.String(), secret) {
			t.Fatalf("logs leak %q: %s", secret, logs.String())
		}
	}
}
