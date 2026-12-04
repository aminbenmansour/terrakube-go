package store

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aminbenmansour/terrakube-go/internal/dbtest"
)

// TestRetentionPrunesOnlyTerminalRowsOutsideTheWindow covers the three sweeps:
// a terminal row older than the cutoff is deleted, a pending/processing row or
// a recent row is kept, and the policy override cascades with its evaluation.
func TestRetentionPrunesOnlyTerminalRowsOutsideTheWindow(t *testing.T) {
	q := New(dbtest.Pool(t))
	ctx := t.Context()

	org, err := q.CreateOrganization(ctx, CreateOrganizationParams{
		ID: uuid.NewString(), Name: "retention", ExecutionMode: "remote",
	})
	if err != nil {
		t.Fatalf("create organization: %v", err)
	}
	workspace, err := q.CreateWorkspace(ctx, CreateWorkspaceParams{
		ID: uuid.NewString(), Name: "retention", IacType: "terraform", OrganizationID: org.ID,
	})
	if err != nil {
		t.Fatalf("create workspace: %v", err)
	}
	config, err := q.CreateNotificationConfiguration(ctx, CreateNotificationConfigurationParams{
		ID: uuid.NewString(), Name: "alerts", OrganizationID: org.ID, ChannelType: "WEBHOOK",
		DestinationUrl: "https://example.com/hook", MessageStyle: "DETAILED",
	})
	if err != nil {
		t.Fatalf("create configuration: %v", err)
	}
	newJob := func() Job {
		t.Helper()
		job, err := q.CreateJob(ctx, CreateJobParams{
			OrganizationID: org.ID, WorkspaceID: workspace.ID, Status: "completed", Via: "UI",
			Refresh: true, PlanChanges: true,
		})
		if err != nil {
			t.Fatalf("create job: %v", err)
		}
		return job
	}

	old := time.Now().Add(-91 * 24 * time.Hour)
	recent := time.Now().Add(-24 * time.Hour)
	cutoff := pgtype.Timestamptz{Time: time.Now().Add(-90 * 24 * time.Hour), Valid: true}

	outboxJob := newJob()
	for _, row := range []struct {
		status  string
		created time.Time
	}{
		{"SENT", old}, {"FAILED", old}, {"SKIPPED", old},
		{"PENDING", old}, {"SENT", recent},
	} {
		if _, err := q.db.Exec(ctx,
			`INSERT INTO notification_outbox (id, job_id, configuration_id, status, created_date)
			 VALUES ($1, $2, $3, $4, $5)`,
			uuid.NewString(), outboxJob.ID, config.ID, row.status, row.created); err != nil {
			t.Fatalf("insert outbox row: %v", err)
		}
	}

	for _, row := range []struct {
		status  string
		created time.Time
	}{
		{"PROCESSED", old}, {"FAILED", old}, {"PENDING", old},
		{"PROCESSING", old}, {"PROCESSED", recent},
	} {
		job := newJob()
		if _, err := q.db.Exec(ctx,
			`INSERT INTO run_trigger_event (id, job_id, status, created_date)
			 VALUES ($1, $2, $3, $4)`,
			uuid.NewString(), job.ID, row.status, row.created); err != nil {
			t.Fatalf("insert run trigger event: %v", err)
		}
	}

	evalJob := newJob()
	newEvaluation := func(stepNumber int32, created time.Time, storageURI *string) string {
		t.Helper()
		step, err := q.CreateStep(ctx, CreateStepParams{
			ID: uuid.NewString(), JobID: evalJob.ID, StepNumber: stepNumber,
		})
		if err != nil {
			t.Fatalf("create step: %v", err)
		}
		id := uuid.NewString()
		if _, err := q.db.Exec(ctx,
			`INSERT INTO policy_evaluation (id, job_id, step_id, status, storage_uri, created_date)
			 VALUES ($1, $2, $3, 'PASSED', $4, $5)`,
			id, evalJob.ID, step.ID, storageURI, created); err != nil {
			t.Fatalf("insert policy evaluation: %v", err)
		}
		return id
	}
	archive := "policy-evaluations/7/violations.json"
	expiredEvaluation := newEvaluation(100, old, &archive)
	newEvaluation(200, recent, nil)
	if _, err := q.db.Exec(ctx,
		`INSERT INTO policy_override (id, evaluation_id, overridden_by, overridden_at, justification, created_date)
		 VALUES ($1, $2, 'ada', $3, 'accepted risk', $3)`,
		uuid.NewString(), expiredEvaluation, old); err != nil {
		t.Fatalf("insert policy override: %v", err)
	}

	uris, err := q.ListPolicyEvaluationStorageURIs(ctx, cutoff)
	if err != nil {
		t.Fatalf("list archives: %v", err)
	}
	if len(uris) != 1 || uris[0] == nil || *uris[0] != archive {
		t.Fatalf("archives = %v, want the expired evaluation's object", uris)
	}

	if deleted, err := q.PruneNotificationOutbox(ctx, cutoff); err != nil || deleted != 3 {
		t.Fatalf("pruned outbox = %d, %v; want 3", deleted, err)
	}
	if deleted, err := q.PruneRunTriggerEvents(ctx, cutoff); err != nil || deleted != 2 {
		t.Fatalf("pruned run trigger events = %d, %v; want 2", deleted, err)
	}
	if deleted, err := q.PrunePolicyEvaluations(ctx, cutoff); err != nil || deleted != 1 {
		t.Fatalf("pruned policy evaluations = %d, %v; want 1", deleted, err)
	}

	count := func(query string, args ...any) int {
		t.Helper()
		var rows int
		if err := q.db.QueryRow(ctx, query, args...).Scan(&rows); err != nil {
			t.Fatalf("count rows: %v", err)
		}
		return rows
	}
	if rows := count(`SELECT count(*) FROM notification_outbox WHERE job_id = $1`, outboxJob.ID); rows != 2 {
		t.Errorf("outbox rows left = %d, want the pending and the recent one", rows)
	}
	if rows := count(`SELECT count(*) FROM run_trigger_event`); rows != 3 {
		t.Errorf("run trigger events left = %d, want pending, processing and recent", rows)
	}
	if rows := count(`SELECT count(*) FROM policy_evaluation`); rows != 1 {
		t.Errorf("policy evaluations left = %d, want the recent one", rows)
	}
	if rows := count(`SELECT count(*) FROM policy_override`); rows != 0 {
		t.Errorf("policy overrides left = %d, want the expired one cascaded", rows)
	}
}
