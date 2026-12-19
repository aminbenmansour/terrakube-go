package api

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/dbtest"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func TestListVCSForRefreshMatchesUpstreamSchedule(t *testing.T) {
	pool := dbtest.Pool(t)
	q := store.New(pool)
	org := createListOrganization(t, q, "vcs-refresh")

	insert := func(vcsType, status string, age time.Duration, hasRefresh bool) string {
		t.Helper()
		id := uuid.NewString()
		access := "token"
		var refresh *string
		if hasRefresh {
			value := "refresh"
			refresh = &value
		}
		if _, err := q.CreateVCS(t.Context(), store.CreateVCSParams{
			ID: id, Name: vcsType + "-" + id[:8], Description: "", VcsType: vcsType,
			AccessToken: &access, Status: &status, OrganizationID: org.ID,
		}); err != nil {
			t.Fatalf("create vcs %s: %v", id, err)
		}
		if _, err := pool.Exec(t.Context(),
			`UPDATE vcs SET refresh_token = $2, updated_date = now() - make_interval(mins => $3::int) WHERE id = $1`,
			id, refresh, int(age/time.Minute)); err != nil {
			t.Fatalf("age vcs %s: %v", id, err)
		}
		return id
	}

	due := []string{
		insert("GITLAB", "COMPLETED", 61*time.Minute, true),
		insert("BITBUCKET", "COMPLETED", 61*time.Minute, true),
		insert("AZURE_DEVOPS", "COMPLETED", 31*time.Minute, true),
	}
	insert("GITLAB", "COMPLETED", 59*time.Minute, true)
	insert("BITBUCKET", "COMPLETED", 59*time.Minute, true)
	insert("AZURE_DEVOPS", "COMPLETED", 29*time.Minute, true)
	insert("GITLAB", "ERROR", 61*time.Minute, true)
	insert("GITHUB", "COMPLETED", 61*time.Minute, true)
	insert("GITLAB", "COMPLETED", 61*time.Minute, false)

	rows, err := q.ListVCSForRefresh(t.Context())
	if err != nil {
		t.Fatalf("ListVCSForRefresh() = %v", err)
	}
	got := make(map[string]bool, len(rows))
	for _, row := range rows {
		got[row.ID] = true
	}
	if len(rows) != len(due) {
		t.Fatalf("rows = %d (%v), want %d (%v)", len(rows), got, len(due), due)
	}
	for _, id := range due {
		if !got[id] {
			t.Errorf("missing due VCS %s", id)
		}
	}
}
