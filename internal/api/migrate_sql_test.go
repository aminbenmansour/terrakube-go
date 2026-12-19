package api

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/dbtest"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func TestMigrateWorkspaceSQL(t *testing.T) {
	pool := dbtest.Pool(t)
	q := store.New(pool)
	ctx := t.Context()
	source := createListOrganization(t, q, "migrate-source")
	target := createListOrganization(t, q, "migrate-target")

	moved, err := q.CreateWorkspace(ctx, store.CreateWorkspaceParams{
		ID: uuid.NewString(), Name: "moved", IacType: "terraform", OrganizationID: source.ID,
	})
	if err != nil {
		t.Fatalf("create workspace: %v", err)
	}
	other, err := q.CreateWorkspace(ctx, store.CreateWorkspaceParams{
		ID: uuid.NewString(), Name: "other", IacType: "terraform", OrganizationID: source.ID,
	})
	if err != nil {
		t.Fatalf("create other workspace: %v", err)
	}

	liveJob, err := q.CreateJob(ctx, store.CreateJobParams{
		OrganizationID: source.ID, WorkspaceID: moved.ID, Status: "completed",
		Via: "UI", Refresh: true, PlanChanges: true,
	})
	if err != nil {
		t.Fatalf("create live job: %v", err)
	}
	deletedJob, err := q.CreateJob(ctx, store.CreateJobParams{
		OrganizationID: source.ID, WorkspaceID: moved.ID, Status: "completed",
		Via: "UI", Refresh: true, PlanChanges: true,
	})
	if err != nil {
		t.Fatalf("create deleted job: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE job SET deleted = true WHERE id = $1", deletedJob.ID); err != nil {
		t.Fatalf("soft-delete job: %v", err)
	}
	otherJob, err := q.CreateJob(ctx, store.CreateJobParams{
		OrganizationID: source.ID, WorkspaceID: other.ID, Status: "completed",
		Via: "UI", Refresh: true, PlanChanges: true,
	})
	if err != nil {
		t.Fatalf("create other job: %v", err)
	}

	output := func(wsID, historyID string) string {
		return "https://api.example/tfstate/v1/organization/" + source.ID +
			"/workspace/" + wsID + "/state/" + historyID + ".json"
	}
	first := uuid.NewString()
	second := uuid.NewString()
	outputOne := output(moved.ID, first) + "?org=" + source.ID
	outputTwo := output(moved.ID, second)
	otherOutput := output(other.ID, uuid.NewString())
	for _, arg := range []store.CreateHistoryParams{
		{ID: first, WorkspaceID: moved.ID, Output: &outputOne, Serial: 1, Md5: "0", Lineage: "0"},
		{ID: second, WorkspaceID: moved.ID, Output: &outputTwo, Serial: 2, Md5: "0", Lineage: "0"},
		{ID: uuid.NewString(), WorkspaceID: other.ID, Output: &otherOutput, Serial: 1, Md5: "0", Lineage: "0"},
	} {
		if _, err := q.CreateHistory(ctx, arg); err != nil {
			t.Fatalf("create history: %v", err)
		}
	}

	if _, err := q.MigrateWorkspace(ctx, store.MigrateWorkspaceParams{
		WorkspaceID: moved.ID, SourceOrganizationID: source.ID,
		TargetOrganizationID: target.ID, UpdatedBy: strPtr("alice@example.com"),
	}); err != nil {
		t.Fatalf("MigrateWorkspace() error = %v", err)
	}

	movedRow, err := q.GetWorkspace(ctx, moved.ID)
	if err != nil {
		t.Fatalf("get moved workspace: %v", err)
	}
	if movedRow.OrganizationID != target.ID {
		t.Errorf("moved organization = %q, want %q", movedRow.OrganizationID, target.ID)
	}
	if movedRow.UpdatedBy == nil || *movedRow.UpdatedBy != "alice@example.com" {
		t.Errorf("moved updated_by = %v, want alice@example.com", movedRow.UpdatedBy)
	}
	otherRow, err := q.GetWorkspace(ctx, other.ID)
	if err != nil {
		t.Fatalf("get other workspace: %v", err)
	}
	if otherRow.OrganizationID != source.ID {
		t.Errorf("other organization = %q, want %q", otherRow.OrganizationID, source.ID)
	}

	var liveOrg string
	if err := pool.QueryRow(ctx, "SELECT organization_id FROM job WHERE id = $1", liveJob.ID).Scan(&liveOrg); err != nil {
		t.Fatalf("read live job: %v", err)
	}
	if liveOrg != target.ID {
		t.Errorf("live job organization = %q, want %q", liveOrg, target.ID)
	}
	var deletedOrg string
	if err := pool.QueryRow(ctx, "SELECT organization_id FROM job WHERE id = $1", deletedJob.ID).Scan(&deletedOrg); err != nil {
		t.Fatalf("read deleted job: %v", err)
	}
	if deletedOrg != source.ID {
		t.Errorf("deleted job organization = %q, want untouched %q", deletedOrg, source.ID)
	}
	var otherOrg string
	if err := pool.QueryRow(ctx, "SELECT organization_id FROM job WHERE id = $1", otherJob.ID).Scan(&otherOrg); err != nil {
		t.Fatalf("read other job: %v", err)
	}
	if otherOrg != source.ID {
		t.Errorf("other job organization = %q, want %q", otherOrg, source.ID)
	}

	histories, err := q.ListHistoryByWorkspace(ctx, moved.ID)
	if err != nil {
		t.Fatalf("list histories: %v", err)
	}
	if len(histories) != 2 {
		t.Fatalf("histories = %d, want 2", len(histories))
	}
	for _, history := range histories {
		if history.Output == nil {
			t.Fatalf("history %s output is nil", history.ID)
		}
		if strings.Contains(*history.Output, source.ID) {
			t.Errorf("history %s output still has source org: %q", history.ID, *history.Output)
		}
		if !strings.Contains(*history.Output, target.ID) {
			t.Errorf("history %s output lacks target org: %q", history.ID, *history.Output)
		}
	}
	otherHistories, err := q.ListHistoryByWorkspace(ctx, other.ID)
	if err != nil {
		t.Fatalf("list other histories: %v", err)
	}
	if len(otherHistories) != 1 || otherHistories[0].Output == nil || *otherHistories[0].Output != otherOutput {
		t.Errorf("other histories changed: %+v", otherHistories)
	}

	// A second move from the old source org matches no workspace row.
	if _, err := q.MigrateWorkspace(ctx, store.MigrateWorkspaceParams{
		WorkspaceID: moved.ID, SourceOrganizationID: source.ID,
		TargetOrganizationID: source.ID,
	}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("repeat migration error = %v, want pgx.ErrNoRows", err)
	}
}
