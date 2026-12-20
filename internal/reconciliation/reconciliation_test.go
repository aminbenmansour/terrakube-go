package reconciliation

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/jobstatus"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func strPtr(value string) *string { return &value }

func TestDeriveTerminalStatePrecedence(t *testing.T) {
	step := func(status string) store.Step { return store.Step{Status: strPtr(status)} }
	job := func(status string) store.Job { return store.Job{Status: status} }

	tests := []struct {
		name  string
		job   store.Job
		steps []store.Step
		want  DerivedOutcome
	}{
		{
			name:  "approved with every step completed derives completed",
			job:   job("approved"),
			steps: []store.Step{step("completed"), step("completed")},
			want:  OutcomeCompleted,
		},
		{
			name:  "completed plan with no changes derives completed",
			job:   store.Job{Status: "approved", PlanChanges: false},
			steps: []store.Step{step("completed")},
			want:  OutcomeCompleted,
		},
		{
			name:  "failed step wins over later completed steps",
			job:   job("approved"),
			steps: []store.Step{step("completed"), step("failed")},
			want:  OutcomeFailed,
		},
		{
			name:  "cancelled step derives cancelled",
			job:   job("approved"),
			steps: []store.Step{step("completed"), step("cancelled")},
			want:  OutcomeCancelled,
		},
		{
			name:  "rejected step derives rejected",
			job:   job("approved"),
			steps: []store.Step{step("rejected")},
			want:  OutcomeRejected,
		},
		{
			name:  "rejected job is already terminal",
			job:   job("rejected"),
			steps: []store.Step{step("completed")},
			want:  OutcomeAlreadyTerminal,
		},
		{
			name:  "every terminal job status is left alone",
			job:   job("completed"),
			steps: []store.Step{step("completed")},
			want:  OutcomeAlreadyTerminal,
		},
		{
			name:  "failed terminal job is left alone",
			job:   job("failed"),
			steps: []store.Step{step("failed")},
			want:  OutcomeAlreadyTerminal,
		},
		{
			name:  "noChanges terminal job is left alone",
			job:   job("noChanges"),
			steps: []store.Step{step("completed")},
			want:  OutcomeAlreadyTerminal,
		},
		{
			name:  "cancelled terminal job is left alone",
			job:   job("cancelled"),
			steps: []store.Step{step("cancelled")},
			want:  OutcomeAlreadyTerminal,
		},
		{
			name:  "waiting approval with no pending steps is retained",
			job:   job("waitingApproval"),
			steps: []store.Step{step("completed")},
			want:  OutcomeRetainWaitingApproval,
		},
		{
			name:  "no steps at all is an anomaly",
			job:   job("approved"),
			steps: nil,
			want:  OutcomeAnomaly,
		},
		{
			name:  "notExecuted steps count as done for completion",
			job:   job("approved"),
			steps: []store.Step{step("completed"), step("notExecuted")},
			want:  OutcomeCompleted,
		},
		{
			name:  "unexpected step mix is an anomaly",
			job:   job("approved"),
			steps: []store.Step{step("completed"), step("queue")},
			want:  OutcomeAnomaly,
		},
		{
			name:  "step without status is an anomaly",
			job:   job("approved"),
			steps: []store.Step{{}},
			want:  OutcomeAnomaly,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Derive(test.job, test.steps); got != test.want {
				t.Fatalf("Derive() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDerivedOutcomeTargetStatuses(t *testing.T) {
	tests := []struct {
		outcome DerivedOutcome
		target  string
	}{
		{OutcomeFailed, "failed"},
		{OutcomeCancelled, "cancelled"},
		{OutcomeRejected, "rejected"},
		{OutcomeCompleted, "completed"},
	}
	for _, test := range tests {
		got := test.outcome.TargetStatus()
		if got == nil || *got != test.target {
			t.Errorf("%s.TargetStatus() = %v, want %q", test.outcome, got, test.target)
		}
		if !test.outcome.IsTerminalTransition() {
			t.Errorf("%s.IsTerminalTransition() = false, want true", test.outcome)
		}
	}
	for _, outcome := range []DerivedOutcome{
		OutcomeAlreadyTerminal, OutcomeRetainWaitingApproval, OutcomeAnomaly,
	} {
		if outcome.TargetStatus() != nil {
			t.Errorf("%s.TargetStatus() = %v, want nil", outcome, *outcome.TargetStatus())
		}
		if outcome.IsTerminalTransition() {
			t.Errorf("%s.IsTerminalTransition() = true, want false", outcome)
		}
	}
}

func TestReconciliationResultJSONShape(t *testing.T) {
	completed := "completed"
	outcome := OutcomeCompleted
	applied := ReconciliationResult{
		JobID:          755,
		CurrentStatus:  "completed",
		DerivedOutcome: &outcome,
		TargetStatus:   &completed,
		Disposition:    DispositionApplied,
		Evidence:       []StepEvidence{{StepNumber: 100, Status: &completed}},
	}
	raw, err := json.Marshal(applied)
	if err != nil {
		t.Fatalf("marshal applied: %v", err)
	}
	want := `{"jobId":755,"currentStatus":"completed","derivedOutcome":"COMPLETED","targetStatus":"completed","disposition":"APPLIED","evidence":[{"stepNumber":100,"status":"completed"}]}`
	if string(raw) != want {
		t.Fatalf("applied JSON = %s, want %s", raw, want)
	}

	skipped := ReconciliationResult{
		JobID:          756,
		CurrentStatus:  "running",
		DerivedOutcome: nil,
		TargetStatus:   nil,
		Disposition:    DispositionSkippedHasWork,
		Evidence:       []StepEvidence{},
	}
	raw, err = json.Marshal(skipped)
	if err != nil {
		t.Fatalf("marshal skipped: %v", err)
	}
	want = `{"jobId":756,"currentStatus":"running","derivedOutcome":null,"targetStatus":null,"disposition":"SKIPPED_HAS_WORK","evidence":[]}`
	if string(raw) != want {
		t.Fatalf("skipped JSON = %s, want %s", raw, want)
	}
}

// memStore is an in-memory Store for service tests. LockJob applies changes to
// the same job map report reads, so a test can reconcile and then report.
type memStore struct {
	jobs            map[int64]*store.Job
	steps           map[int64][]store.Step
	updates         []store.UpdateJobStatusParams
	workspaceUpdate []store.SetWorkspaceLastJobParams
	listErr         error
	stepsErr        error
	lockErr         error
	updateErr       error
	workspaceErr    error
}

func newMemStore(jobs ...store.Job) *memStore {
	s := &memStore{jobs: make(map[int64]*store.Job, len(jobs)), steps: make(map[int64][]store.Step)}
	for i := range jobs {
		job := jobs[i]
		s.jobs[job.ID] = &job
	}
	return s
}

func (s *memStore) ListJobsForReconciliation(context.Context) ([]store.Job, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	jobs := make([]store.Job, 0, len(s.jobs))
	for _, job := range s.jobs {
		jobs = append(jobs, *job)
	}
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].ID < jobs[j].ID })
	return jobs, nil
}

func (s *memStore) ListStepsByJob(_ context.Context, jobID int64) ([]store.Step, error) {
	if s.stepsErr != nil {
		return nil, s.stepsErr
	}
	return append([]store.Step(nil), s.steps[jobID]...), nil
}

func (s *memStore) LockJob(_ context.Context, jobID int64, fn func(store.Querier) error) error {
	if s.lockErr != nil {
		return s.lockErr
	}
	job, ok := s.jobs[jobID]
	if !ok {
		return pgx.ErrNoRows
	}
	tx := &memTx{store: s, job: job}
	return fn(tx)
}

type memTx struct {
	store.Querier
	store *memStore
	job   *store.Job
}

func (tx *memTx) LockJobForUpdate(context.Context, int64) (store.Job, error) {
	return *tx.job, nil
}

func (tx *memTx) ListStepsByJob(context.Context, int64) ([]store.Step, error) {
	return append([]store.Step(nil), tx.store.steps[tx.job.ID]...), nil
}

func (tx *memTx) UpdateJobStatus(_ context.Context, arg store.UpdateJobStatusParams) (store.Job, error) {
	tx.store.updates = append(tx.store.updates, arg)
	if tx.store.updateErr != nil {
		return store.Job{}, tx.store.updateErr
	}
	tx.job.Status = arg.Status
	return *tx.job, nil
}

func (tx *memTx) SetWorkspaceLastJob(_ context.Context, arg store.SetWorkspaceLastJobParams) error {
	tx.store.workspaceUpdate = append(tx.store.workspaceUpdate, arg)
	return tx.store.workspaceErr
}

func TestReportSelectsStuckJobsAndSkipsActiveOrSteplessRuns(t *testing.T) {
	mem := newMemStore(
		store.Job{ID: 10, Status: "approved"},
		store.Job{ID: 11, Status: "approved"},
		store.Job{ID: 12, Status: "approved"},
		store.Job{ID: 13, Status: "pending", WorkspaceID: "ws-13"},
		store.Job{ID: 14, Status: "running"},
		store.Job{ID: 15, Status: "waitingApproval"},
	)
	// 10: deterministic, evidence arrives out of order.
	mem.steps[10] = []store.Step{
		{StepNumber: 200, Status: strPtr("completed")},
		{StepNumber: 100, Status: strPtr("notExecuted")},
	}
	// 11: has a running step; skipped.
	mem.steps[11] = []store.Step{
		{StepNumber: 100, Status: strPtr("completed")},
		{StepNumber: 200, Status: strPtr("running")},
	}
	// 12: zero steps; skipped.
	// 13: deterministic failed, sorted before 14/15 by id.
	mem.steps[13] = []store.Step{
		{StepNumber: 100, Status: strPtr("completed")},
		{StepNumber: 200, Status: strPtr("failed")},
	}
	// 14: zero steps; skipped.
	// 15: anomaly held.
	mem.steps[15] = []store.Step{{StepNumber: 100, Status: strPtr("completed")}, {StepNumber: 200, Status: strPtr("queue")}}

	service := NewService(mem, nil)
	results, err := service.Report(t.Context())
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("Report() returned %d results, want 2: %+v", len(results), results)
	}
	first := results[0]
	if first.JobID != 10 || first.CurrentStatus != "approved" ||
		first.DerivedOutcome == nil || *first.DerivedOutcome != OutcomeCompleted ||
		first.TargetStatus == nil || *first.TargetStatus != "completed" ||
		first.Disposition != DispositionDryRun {
		t.Fatalf("first result = %+v, want dry-run completed job 10", first)
	}
	if len(first.Evidence) != 2 || first.Evidence[0].StepNumber != 100 || first.Evidence[1].StepNumber != 200 {
		t.Fatalf("evidence = %+v, want sorted 100 then 200", first.Evidence)
	}
	second := results[1]
	if second.JobID != 13 || second.DerivedOutcome == nil || *second.DerivedOutcome != OutcomeFailed ||
		second.TargetStatus == nil || *second.TargetStatus != "failed" ||
		second.Disposition != DispositionDryRun {
		t.Fatalf("second result = %+v, want dry-run failed job 13", second)
	}
}

func TestReportReturnsEmptyArrayNotNil(t *testing.T) {
	mem := newMemStore(store.Job{ID: 1, Status: "approved"})
	service := NewService(mem, nil)
	results, err := service.Report(t.Context())
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if results == nil || len(results) != 0 {
		t.Fatalf("Report() = %#v, want non-nil empty slice", results)
	}
	raw, err := json.Marshal(results)
	if err != nil {
		t.Fatalf("marshal results: %v", err)
	}
	if string(raw) != "[]" {
		t.Fatalf("empty report JSON = %s, want []", raw)
	}
}

func TestReportHoldsAnomaliesAndWaitingApproval(t *testing.T) {
	mem := newMemStore(
		store.Job{ID: 20, Status: "approved"},
		store.Job{ID: 21, Status: "waitingApproval"},
	)
	mem.steps[20] = []store.Step{{StepNumber: 100, Status: strPtr("completed")}, {StepNumber: 200, Status: strPtr("unknown")}}
	mem.steps[21] = []store.Step{{StepNumber: 100, Status: strPtr("completed")}}

	results, err := NewService(mem, nil).Report(t.Context())
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("Report() returned %d results, want 2", len(results))
	}
	if results[0].DerivedOutcome == nil || *results[0].DerivedOutcome != OutcomeAnomaly ||
		results[0].TargetStatus != nil || results[0].Disposition != DispositionHeldAnomaly {
		t.Errorf("job 20 result = %+v, want held anomaly", results[0])
	}
	if results[1].DerivedOutcome == nil || *results[1].DerivedOutcome != OutcomeRetainWaitingApproval ||
		results[1].TargetStatus != nil || results[1].Disposition != DispositionHeldAnomaly {
		t.Errorf("job 21 result = %+v, want held waiting approval", results[1])
	}
}

func TestReconcileTransitionsAndRefreshesWorkspace(t *testing.T) {
	mem := newMemStore(store.Job{
		ID: 755, OrganizationID: "org-1", WorkspaceID: "ws-1", Status: "approved",
	})
	mem.steps[755] = []store.Step{
		{StepNumber: 200, Status: strPtr("completed")},
		{StepNumber: 100, Status: strPtr("completed")},
	}
	var published []jobstatus.Event
	service := NewService(mem, func(_ context.Context, event jobstatus.Event) error {
		published = append(published, event)
		return nil
	})

	result, err := service.Reconcile(t.Context(), 755, false)
	if err != nil {
		t.Fatalf("Reconcile() error = %v", err)
	}
	if result.Disposition != DispositionApplied || result.CurrentStatus != "completed" ||
		result.DerivedOutcome == nil || *result.DerivedOutcome != OutcomeCompleted ||
		result.TargetStatus == nil || *result.TargetStatus != "completed" {
		t.Fatalf("result = %+v, want applied completed", result)
	}
	if len(result.Evidence) != 2 || result.Evidence[0].StepNumber != 100 || result.Evidence[1].StepNumber != 200 {
		t.Errorf("evidence = %+v, want sorted by step number", result.Evidence)
	}
	if len(mem.updates) != 1 || mem.updates[0] != (store.UpdateJobStatusParams{ID: 755, Status: "completed"}) {
		t.Errorf("status updates = %+v, want completed once", mem.updates)
	}
	if len(mem.workspaceUpdate) != 1 || mem.workspaceUpdate[0] != (store.SetWorkspaceLastJobParams{ID: "ws-1", LastJobStatus: "completed"}) {
		t.Errorf("workspace updates = %+v, want ws-1 completed once", mem.workspaceUpdate)
	}
	if len(published) != 1 || published[0].JobID != 755 || published[0].WorkspaceID != "ws-1" ||
		published[0].OrganizationID != "org-1" || published[0].Status != "completed" {
		t.Errorf("published events = %+v, want one completed event", published)
	}
	if got := mem.jobs[755].Status; got != "completed" {
		t.Errorf("stored job status = %q, want completed", got)
	}
}

func TestReconcileDoesNotTransitionOnHoldOrRace(t *testing.T) {
	tests := []struct {
		name            string
		job             store.Job
		steps           []store.Step
		dryRun          bool
		wantDisposition Disposition
		wantOutcome     *DerivedOutcome
		wantTarget      string
	}{
		{
			name:            "already terminal",
			job:             store.Job{ID: 1, Status: "completed"},
			steps:           []store.Step{{StepNumber: 100, Status: strPtr("completed")}},
			wantDisposition: DispositionAlreadyTerminal,
			wantOutcome:     outcomePtr(OutcomeAlreadyTerminal),
		},
		{
			name:            "dry run",
			job:             store.Job{ID: 1, WorkspaceID: "ws-1", Status: "approved"},
			steps:           []store.Step{{StepNumber: 100, Status: strPtr("completed")}},
			dryRun:          true,
			wantDisposition: DispositionDryRun,
			wantOutcome:     outcomePtr(OutcomeCompleted),
			wantTarget:      "completed",
		},
		{
			name:            "pending step",
			job:             store.Job{ID: 1, WorkspaceID: "ws-1", Status: "approved"},
			steps:           []store.Step{{StepNumber: 100, Status: strPtr("pending")}},
			wantDisposition: DispositionSkippedHasWork,
		},
		{
			name:            "running step",
			job:             store.Job{ID: 1, WorkspaceID: "ws-1", Status: "running"},
			steps:           []store.Step{{StepNumber: 100, Status: strPtr("running")}},
			wantDisposition: DispositionSkippedHasWork,
		},
		{
			name:            "queue step",
			job:             store.Job{ID: 1, WorkspaceID: "ws-1", Status: "approved"},
			steps:           []store.Step{{StepNumber: 100, Status: strPtr("queue")}},
			wantDisposition: DispositionSkippedHasWork,
		},
		{
			name:            "anomaly is held",
			job:             store.Job{ID: 1, WorkspaceID: "ws-1", Status: "approved"},
			steps:           nil,
			wantDisposition: DispositionHeldAnomaly,
			wantOutcome:     outcomePtr(OutcomeAnomaly),
		},
		{
			name:            "waiting approval is retained",
			job:             store.Job{ID: 1, WorkspaceID: "ws-1", Status: "waitingApproval"},
			steps:           []store.Step{{StepNumber: 100, Status: strPtr("completed")}},
			wantDisposition: DispositionHeldAnomaly,
			wantOutcome:     outcomePtr(OutcomeRetainWaitingApproval),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mem := newMemStore(test.job)
			mem.steps[test.job.ID] = test.steps
			published := 0
			service := NewService(mem, func(context.Context, jobstatus.Event) error {
				published++
				return nil
			})

			result, err := service.Reconcile(t.Context(), test.job.ID, test.dryRun)
			if err != nil {
				t.Fatalf("Reconcile() error = %v", err)
			}
			if result.Disposition != test.wantDisposition {
				t.Fatalf("disposition = %q, want %q", result.Disposition, test.wantDisposition)
			}
			if test.wantOutcome == nil {
				if result.DerivedOutcome != nil {
					t.Errorf("derived outcome = %q, want nil", *result.DerivedOutcome)
				}
			} else if result.DerivedOutcome == nil || *result.DerivedOutcome != *test.wantOutcome {
				t.Errorf("derived outcome = %v, want %q", result.DerivedOutcome, *test.wantOutcome)
			}
			if test.wantTarget == "" {
				if result.TargetStatus != nil {
					t.Errorf("target status = %q, want nil", *result.TargetStatus)
				}
			} else if result.TargetStatus == nil || *result.TargetStatus != test.wantTarget {
				t.Errorf("target status = %v, want %q", result.TargetStatus, test.wantTarget)
			}
			if len(mem.updates) != 0 || len(mem.workspaceUpdate) != 0 || published != 0 {
				t.Errorf("unexpected writes: updates=%+v workspaces=%+v published=%d",
					mem.updates, mem.workspaceUpdate, published)
			}
			if dominant := mem.jobs[test.job.ID].Status; dominant != test.job.Status {
				t.Errorf("job status changed to %q, want %q", dominant, test.job.Status)
			}
		})
	}
}

func TestReconcileMapsEveryDeterministicOutcome(t *testing.T) {
	tests := []struct {
		name       string
		jobStatus  string
		steps      []store.Step
		wantTarget string
	}{
		{
			name:       "failed step targets failed",
			jobStatus:  "running",
			steps:      []store.Step{{Status: strPtr("completed")}, {Status: strPtr("failed")}},
			wantTarget: "failed",
		},
		{
			name:       "cancelled step targets cancelled",
			jobStatus:  "approved",
			steps:      []store.Step{{Status: strPtr("cancelled")}},
			wantTarget: "cancelled",
		},
		{
			name:       "rejected step targets rejected",
			jobStatus:  "approved",
			steps:      []store.Step{{Status: strPtr("rejected")}},
			wantTarget: "rejected",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mem := newMemStore(store.Job{ID: 7, WorkspaceID: "ws-7", Status: test.jobStatus})
			mem.steps[7] = test.steps
			result, err := NewService(mem, nil).Reconcile(t.Context(), 7, false)
			if err != nil {
				t.Fatalf("Reconcile() error = %v", err)
			}
			if result.Disposition != DispositionApplied || result.TargetStatus == nil ||
				*result.TargetStatus != test.wantTarget {
				t.Fatalf("result = %+v, want applied target %q", result, test.wantTarget)
			}
			if len(mem.updates) != 1 || mem.updates[0].Status != test.wantTarget {
				t.Errorf("updates = %+v, want target %q", mem.updates, test.wantTarget)
			}
			if len(mem.workspaceUpdate) != 1 || mem.workspaceUpdate[0].LastJobStatus != test.wantTarget {
				t.Errorf("workspace updates = %+v, want %q", mem.workspaceUpdate, test.wantTarget)
			}
		})
	}
}

func TestReconcilePropagatesStoreErrors(t *testing.T) {
	sentinel := errors.New("boom")
	t.Run("report list error", func(t *testing.T) {
		mem := newMemStore()
		mem.listErr = sentinel
		if _, err := NewService(mem, nil).Report(t.Context()); !errors.Is(err, sentinel) {
			t.Fatalf("Report() error = %v, want %v", err, sentinel)
		}
	})
	t.Run("report steps error", func(t *testing.T) {
		mem := newMemStore(store.Job{ID: 1, Status: "approved"})
		mem.steps[1] = []store.Step{{Status: strPtr("completed")}}
		mem.stepsErr = sentinel
		if _, err := NewService(mem, nil).Report(t.Context()); !errors.Is(err, sentinel) {
			t.Fatalf("Report() error = %v, want %v", err, sentinel)
		}
	})
	t.Run("lock error", func(t *testing.T) {
		mem := newMemStore()
		mem.lockErr = sentinel
		if _, err := NewService(mem, nil).Reconcile(t.Context(), 1, false); !errors.Is(err, sentinel) {
			t.Fatalf("Reconcile() error = %v, want %v", err, sentinel)
		}
	})
	t.Run("status update error", func(t *testing.T) {
		mem := newMemStore(store.Job{ID: 1, WorkspaceID: "ws-1", Status: "approved"})
		mem.steps[1] = []store.Step{{Status: strPtr("completed")}}
		mem.updateErr = sentinel
		if _, err := NewService(mem, nil).Reconcile(t.Context(), 1, false); !errors.Is(err, sentinel) {
			t.Fatalf("Reconcile() error = %v, want %v", err, sentinel)
		}
	})
	t.Run("workspace error", func(t *testing.T) {
		mem := newMemStore(store.Job{ID: 1, WorkspaceID: "ws-1", Status: "approved"})
		mem.steps[1] = []store.Step{{Status: strPtr("completed")}}
		mem.workspaceErr = sentinel
		if _, err := NewService(mem, nil).Reconcile(t.Context(), 1, false); !errors.Is(err, sentinel) {
			t.Fatalf("Reconcile() error = %v, want %v", err, sentinel)
		}
	})
}

func outcomePtr(outcome DerivedOutcome) *DerivedOutcome { return &outcome }

// recordingPublisher is safe for the concurrent reconcile test.
type recordingPublisher struct {
	mu     sync.Mutex
	events []jobstatus.Event
}

func (p *recordingPublisher) publish(_ context.Context, event jobstatus.Event) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, event)
	return nil
}

func (p *recordingPublisher) snapshot() []jobstatus.Event {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]jobstatus.Event(nil), p.events...)
}
