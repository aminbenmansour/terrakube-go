package drift

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

type fakeStore struct {
	candidates []store.ListPolicyDriftCandidatesRow
	active     int64
	sets       []store.PolicySet
	created    []store.CreateJobParams
	steps      []store.CreateStepParams
	lastJob    []store.SetWorkspaceLastJobParams
	failed     []int64
}

func (f *fakeStore) ListPolicyDriftCandidates(context.Context, int32) ([]store.ListPolicyDriftCandidatesRow, error) {
	return f.candidates, nil
}

func (f *fakeStore) CountActiveDriftJobs(context.Context) (int64, error) {
	return f.active, nil
}

func (f *fakeStore) ListPolicySetsForWorkspace(context.Context, store.ListPolicySetsForWorkspaceParams) ([]store.PolicySet, error) {
	return f.sets, nil
}

func (f *fakeStore) CreateJob(_ context.Context, arg store.CreateJobParams) (store.Job, error) {
	f.created = append(f.created, arg)
	return store.Job{ID: int64(len(f.created)), OrganizationID: arg.OrganizationID, WorkspaceID: arg.WorkspaceID, Via: arg.Via}, nil
}

func (f *fakeStore) CreateStep(_ context.Context, arg store.CreateStepParams) (store.Step, error) {
	f.steps = append(f.steps, arg)
	return store.Step{ID: arg.ID, JobID: arg.JobID}, nil
}

func (f *fakeStore) SetWorkspaceLastJob(_ context.Context, arg store.SetWorkspaceLastJobParams) error {
	f.lastJob = append(f.lastJob, arg)
	return nil
}

func (f *fakeStore) UpdateJobStatus(_ context.Context, arg store.UpdateJobStatusParams) (store.Job, error) {
	f.failed = append(f.failed, arg.ID)
	return store.Job{ID: arg.ID, Status: arg.Status}, nil
}

type fakeQueue struct {
	enqueued []int64
	err      error
}

func (f *fakeQueue) EnqueueJob(_ context.Context, jobID int64, _ *string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	f.enqueued = append(f.enqueued, jobID)
	return "message", nil
}

func newCandidate() store.ListPolicyDriftCandidatesRow {
	return store.ListPolicyDriftCandidatesRow{
		ID:             "ws-1",
		OrganizationID: "org-1",
		ProjectID:      strptr("project-1"),
		JobID:          42,
		StepID:         "step-42",
	}
}

func newDispatcher(t *testing.T, st *fakeStore, q *fakeQueue, seedPlan bool) *Dispatcher {
	t.Helper()
	backend, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	layout := tfstate.NewLayout("local")
	if st.sets == nil {
		st.sets = []store.PolicySet{{ID: "set-1"}}
	}
	if seedPlan {
		document := `{"format_version":"1.2"}`
		if err := backend.Put(context.Background(),
			layout.PlanJSON("org-1", "ws-1", "42", "step-42"),
			strings.NewReader(document), int64(len(document)), "application/json"); err != nil {
			t.Fatalf("seed plan JSON: %v", err)
		}
	}
	return &Dispatcher{Store: st, Storage: backend, Layout: layout, Queue: q}
}

func TestSweepDispatchesAnEligibleWorkspace(t *testing.T) {
	st := &fakeStore{candidates: []store.ListPolicyDriftCandidatesRow{newCandidate()}}
	q := &fakeQueue{}
	d := newDispatcher(t, st, q, true)

	d.Sweep(context.Background())

	if len(st.created) != 1 {
		t.Fatalf("created %d jobs, want 1", len(st.created))
	}
	job := st.created[0]
	if job.Via != "DRIFT" || job.Status != "pending" || job.TriggeredByJobID == nil || *job.TriggeredByJobID != 42 {
		t.Fatalf("job = %+v", job)
	}
	if job.Tcl == nil || *job.Tcl == "" {
		t.Error("drift job has no flow")
	}
	if len(st.steps) != 1 || st.steps[0].StepNumber != planStepNumber {
		t.Fatalf("steps = %+v", st.steps)
	}
	if len(q.enqueued) != 1 || q.enqueued[0] != 1 {
		t.Fatalf("enqueued = %v", q.enqueued)
	}
	if len(st.lastJob) != 1 || st.lastJob[0].LastJobStatus != "pending" {
		t.Fatalf("workspace last job = %+v", st.lastJob)
	}
}

func TestSweepSkipsWithoutPolicies(t *testing.T) {
	st := &fakeStore{candidates: []store.ListPolicyDriftCandidatesRow{newCandidate()}, sets: []store.PolicySet{}}
	q := &fakeQueue{}
	d := newDispatcher(t, st, q, true)

	d.Sweep(context.Background())

	if len(st.created) != 0 || len(q.enqueued) != 0 {
		t.Fatalf("dispatched without policies: jobs=%d enqueued=%d", len(st.created), len(q.enqueued))
	}
}

func TestSweepSkipsWithoutArchivedPlanJSON(t *testing.T) {
	st := &fakeStore{candidates: []store.ListPolicyDriftCandidatesRow{newCandidate()}}
	q := &fakeQueue{}
	d := newDispatcher(t, st, q, false)

	d.Sweep(context.Background())

	if len(st.created) != 0 {
		t.Fatalf("dispatched without a plan: %+v", st.created)
	}
}

func TestSweepStopsAtTheActiveCeiling(t *testing.T) {
	st := &fakeStore{
		candidates: []store.ListPolicyDriftCandidatesRow{newCandidate()},
		active:     maxActiveDriftJobs,
	}
	q := &fakeQueue{}
	d := newDispatcher(t, st, q, true)

	d.Sweep(context.Background())

	if len(st.created) != 0 {
		t.Fatalf("dispatched above the ceiling: %+v", st.created)
	}
}

func TestDispatchFailureMarksTheJobFailed(t *testing.T) {
	st := &fakeStore{candidates: []store.ListPolicyDriftCandidatesRow{newCandidate()}}
	q := &fakeQueue{err: errors.New("redis down")}
	d := newDispatcher(t, st, q, true)

	d.Sweep(context.Background())

	if len(st.failed) != 1 || st.failed[0] != 1 {
		t.Fatalf("failed jobs = %v, want the created job", st.failed)
	}
	if len(q.enqueued) != 0 {
		t.Fatalf("enqueued = %v", q.enqueued)
	}
}
