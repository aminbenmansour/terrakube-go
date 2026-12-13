package wake

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type stubStore struct {
	jobs         []store.Job
	workspace    store.Workspace
	workspaceErr error
}

func (s *stubStore) ListDecidedJobsToWake(context.Context) ([]store.Job, error) {
	return s.jobs, nil
}

func (s *stubStore) GetWorkspace(context.Context, string) (store.Workspace, error) {
	return s.workspace, s.workspaceErr
}

type stubQueue struct {
	enqueued []int64
	agents   []*string
}

func (q *stubQueue) EnqueueJob(_ context.Context, jobID int64, agentID *string) (string, error) {
	q.enqueued = append(q.enqueued, jobID)
	q.agents = append(q.agents, agentID)
	return "1-1", nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestSweepWakesADecidedRunOnItsAgentStream(t *testing.T) {
	agent := "agent-1"
	st := &stubStore{
		jobs:      []store.Job{{ID: 7, WorkspaceID: "ws-1", Status: "approved"}},
		workspace: store.Workspace{ID: "ws-1", AgentID: &agent},
	}
	q := &stubQueue{}

	sweeper := &Sweeper{Store: st, Queue: q, Logger: testLogger()}
	sweeper.Sweep(context.Background())

	if len(q.enqueued) != 1 || q.enqueued[0] != 7 {
		t.Fatalf("enqueued = %v, want [7]", q.enqueued)
	}
	if q.agents[0] == nil || *q.agents[0] != agent {
		t.Fatalf("agent = %v, want %s", q.agents[0], agent)
	}
}

func TestSweepSkipsARunItCannotRoute(t *testing.T) {
	st := &stubStore{
		jobs:         []store.Job{{ID: 7, WorkspaceID: "ws-1", Status: "approved"}},
		workspaceErr: errors.New("database is down"),
	}
	q := &stubQueue{}

	sweeper := &Sweeper{Store: st, Queue: q, Logger: testLogger()}
	sweeper.Sweep(context.Background())

	if len(q.enqueued) != 0 {
		t.Fatalf("enqueued = %v, want none", q.enqueued)
	}
}
