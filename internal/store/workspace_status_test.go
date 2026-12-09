package store

import (
	"testing"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/dbtest"
)

// TestSetWorkspaceLastJobShowsTheRunHoldingTheQueue covers upstream #3746: the
// status shown is the oldest unfinished run, not whichever job changed last.
func TestSetWorkspaceLastJobShowsTheRunHoldingTheQueue(t *testing.T) {
	q := New(dbtest.Pool(t))
	ctx := t.Context()

	org, err := q.CreateOrganization(ctx, CreateOrganizationParams{
		ID: uuid.NewString(), Name: "workspace-status", ExecutionMode: "remote",
	})
	if err != nil {
		t.Fatalf("create organization: %v", err)
	}
	workspace, err := q.CreateWorkspace(ctx, CreateWorkspaceParams{
		ID: uuid.NewString(), Name: "status", IacType: "terraform", OrganizationID: org.ID,
	})
	if err != nil {
		t.Fatalf("create workspace: %v", err)
	}

	newJob := func(status string) Job {
		t.Helper()
		job, err := q.CreateJob(ctx, CreateJobParams{
			OrganizationID: org.ID,
			WorkspaceID:    workspace.ID,
			Status:         status,
			Via:            "ui",
		})
		if err != nil {
			t.Fatalf("create %s job: %v", status, err)
		}
		return job
	}
	lastJob := func() Workspace {
		t.Helper()
		current, err := q.GetWorkspace(ctx, workspace.ID)
		if err != nil {
			t.Fatalf("get workspace: %v", err)
		}
		return current
	}
	setLast := func(status string) {
		t.Helper()
		if err := q.SetWorkspaceLastJob(ctx, SetWorkspaceLastJobParams{
			ID: workspace.ID, LastJobStatus: status,
		}); err != nil {
			t.Fatalf("set last job: %v", err)
		}
	}

	// A workspace with no jobs keeps the caller's fallback.
	setLast("notExecuted")
	if got := lastJob(); got.LastJobStatus != "notExecuted" {
		t.Fatalf("status without jobs = %q, want the fallback", got.LastJobStatus)
	}

	// A run waiting for approval stays the shown status when a newer run is
	// queued behind it.
	waiting := newJob("waitingApproval")
	newJob("pending")
	setLast("pending")
	got := lastJob()
	if got.LastJobStatus != "waitingApproval" {
		t.Fatalf("status = %q, want waitingApproval", got.LastJobStatus)
	}
	if got.LastJobDate.Time != waiting.CreatedDate.Time {
		t.Fatalf("date = %v, want the waiting run's %v", got.LastJobDate.Time, waiting.CreatedDate.Time)
	}

	// Approving it hands the queue to the same run.
	if _, err := q.UpdateJobStatus(ctx, UpdateJobStatusParams{ID: waiting.ID, Status: "approved"}); err != nil {
		t.Fatalf("approve: %v", err)
	}
	setLast("approved")
	if got := lastJob(); got.LastJobStatus != "approved" {
		t.Fatalf("status = %q, want approved", got.LastJobStatus)
	}

	// With every job finished the latest run decides, even when an older one is
	// the one that changed.
	for _, job := range []Job{waiting} {
		if _, err := q.UpdateJobStatus(ctx, UpdateJobStatusParams{ID: job.ID, Status: "completed"}); err != nil {
			t.Fatalf("complete: %v", err)
		}
	}
	latest, err := q.ListJobsByWorkspace(ctx, workspace.ID)
	if err != nil {
		t.Fatalf("list jobs: %v", err)
	}
	if _, err := q.UpdateJobStatus(ctx, UpdateJobStatusParams{ID: latest[0].ID, Status: "noChanges"}); err != nil {
		t.Fatalf("finish latest: %v", err)
	}
	if _, err := q.UpdateJobStatus(ctx, UpdateJobStatusParams{ID: waiting.ID, Status: "failed"}); err != nil {
		t.Fatalf("late update: %v", err)
	}
	setLast("failed")
	if got := lastJob(); got.LastJobStatus != "noChanges" {
		t.Fatalf("status = %q, want the latest run's noChanges", got.LastJobStatus)
	}
}
