package reconciliation

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/dbtest"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func TestPGStoreReconcileConcurrentCallsApplyOnce(t *testing.T) {
	pool := dbtest.Pool(t)
	q := store.New(pool)
	ctx := t.Context()

	org, err := q.CreateOrganization(ctx, store.CreateOrganizationParams{
		ID: uuid.NewString(), Name: "reconcile-concurrency", ExecutionMode: "remote",
	})
	if err != nil {
		t.Fatalf("create organization: %v", err)
	}
	ws, err := q.CreateWorkspace(ctx, store.CreateWorkspaceParams{
		ID: uuid.NewString(), Name: "reconcile-ws", IacType: "terraform", OrganizationID: org.ID,
	})
	if err != nil {
		t.Fatalf("create workspace: %v", err)
	}
	job, err := q.CreateJob(ctx, store.CreateJobParams{
		OrganizationID: org.ID, WorkspaceID: ws.ID, Status: "approved",
		Via: "UI", Refresh: true, PlanChanges: true,
	})
	if err != nil {
		t.Fatalf("create job: %v", err)
	}
	if _, err := q.CreateStep(ctx, store.CreateStepParams{
		ID: uuid.NewString(), JobID: job.ID, StepNumber: 100,
		Status: strPtr("completed"),
	}); err != nil {
		t.Fatalf("create step: %v", err)
	}

	publisher := &recordingPublisher{}
	service := NewService(NewPGStore(pool, q), publisher.publish)

	start := make(chan struct{})
	results := make([]ReconciliationResult, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			results[index], errs[index] = service.Reconcile(ctx, job.ID, false)
		}(i)
	}
	close(start)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("concurrent reconciles timed out")
	}
	for i, err := range errs {
		if err != nil {
			t.Fatalf("reconcile %d error = %v", i, err)
		}
	}

	applied, alreadyTerminal := 0, 0
	for _, result := range results {
		switch result.Disposition {
		case DispositionApplied:
			applied++
		case DispositionAlreadyTerminal:
			alreadyTerminal++
		default:
			t.Errorf("unexpected disposition %q in result %+v", result.Disposition, result)
		}
	}
	if applied != 1 || alreadyTerminal != 1 {
		t.Fatalf("dispositions = %+v, want one APPLIED and one ALREADY_TERMINAL", results)
	}

	stored, err := q.GetJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("get job: %v", err)
	}
	if stored.Status != "completed" {
		t.Errorf("stored status = %q, want completed", stored.Status)
	}
	storedWS, err := q.GetWorkspace(ctx, ws.ID)
	if err != nil {
		t.Fatalf("get workspace: %v", err)
	}
	if storedWS.LastJobStatus != "completed" {
		t.Errorf("workspace last_job_status = %q, want completed", storedWS.LastJobStatus)
	}
	events := publisher.snapshot()
	if len(events) != 1 || events[0].JobID != job.ID || events[0].Status != "completed" {
		t.Errorf("published events = %+v, want one completed event", events)
	}
}

func TestPGStoreReportAndReconcileUseDatabase(t *testing.T) {
	pool := dbtest.Pool(t)
	q := store.New(pool)
	ctx := t.Context()

	org, err := q.CreateOrganization(ctx, store.CreateOrganizationParams{
		ID: uuid.NewString(), Name: "reconcile-report", ExecutionMode: "remote",
	})
	if err != nil {
		t.Fatalf("create organization: %v", err)
	}
	ws, err := q.CreateWorkspace(ctx, store.CreateWorkspaceParams{
		ID: uuid.NewString(), Name: "report-ws", IacType: "terraform", OrganizationID: org.ID,
	})
	if err != nil {
		t.Fatalf("create workspace: %v", err)
	}
	stuck, err := q.CreateJob(ctx, store.CreateJobParams{
		OrganizationID: org.ID, WorkspaceID: ws.ID, Status: "approved",
		Via: "UI", Refresh: true, PlanChanges: true,
	})
	if err != nil {
		t.Fatalf("create stuck job: %v", err)
	}
	if _, err := q.CreateStep(ctx, store.CreateStepParams{
		ID: uuid.NewString(), JobID: stuck.ID, StepNumber: 100, Status: strPtr("completed"),
	}); err != nil {
		t.Fatalf("create stuck step: %v", err)
	}
	working, err := q.CreateJob(ctx, store.CreateJobParams{
		OrganizationID: org.ID, WorkspaceID: ws.ID, Status: "running",
		Via: "UI", Refresh: true, PlanChanges: true,
	})
	if err != nil {
		t.Fatalf("create working job: %v", err)
	}
	if _, err := q.CreateStep(ctx, store.CreateStepParams{
		ID: uuid.NewString(), JobID: working.ID, StepNumber: 100, Status: strPtr("running"),
	}); err != nil {
		t.Fatalf("create working step: %v", err)
	}
	if _, err := q.CreateJob(ctx, store.CreateJobParams{
		OrganizationID: org.ID, WorkspaceID: ws.ID, Status: "pending",
		Via: "UI", Refresh: true, PlanChanges: true,
	}); err != nil {
		t.Fatalf("create stepless job: %v", err)
	}

	service := NewService(NewPGStore(pool, q), nil)
	results, err := service.Report(ctx)
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if len(results) != 1 || results[0].JobID != stuck.ID ||
		results[0].Disposition != DispositionDryRun ||
		results[0].TargetStatus == nil || *results[0].TargetStatus != "completed" {
		t.Fatalf("Report() = %+v, want only stuck job %d dry-run completed", results, stuck.ID)
	}

	applied, err := service.Reconcile(ctx, stuck.ID, false)
	if err != nil {
		t.Fatalf("Reconcile() error = %v", err)
	}
	if applied.Disposition != DispositionApplied {
		t.Fatalf("Reconcile() disposition = %q, want APPLIED", applied.Disposition)
	}
	after, err := service.Report(ctx)
	if err != nil {
		t.Fatalf("Report() after reconcile error = %v", err)
	}
	if len(after) != 0 {
		t.Fatalf("Report() after reconcile = %+v, want none", after)
	}
	if _, err := service.Reconcile(ctx, 999999, false); err == nil {
		t.Fatal("Reconcile() missing job error = nil, want error")
	}
}
