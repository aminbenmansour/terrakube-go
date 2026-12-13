// Package wake republishes decided runs whose wake-up message was lost. An
// approval or rejection records the decision and then hands the run back to the
// executor through the queue; when that publish fails (Redis unreachable, a
// restart in between), nothing else revisits the run and it stays decided with
// its approval step pending forever.
package wake

import (
	"context"
	"log/slog"
	"time"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// Store is the slice of the generated queries the sweeper needs.
type Store interface {
	ListDecidedJobsToWake(ctx context.Context) ([]store.Job, error)
	GetWorkspace(ctx context.Context, id string) (store.Workspace, error)
}

// Queue is the publish path the approval handler uses.
type Queue interface {
	EnqueueJob(ctx context.Context, jobID int64, agentID *string) (string, error)
}

// Sweeper retries the wake-up publish of decided runs on the leader replica.
type Sweeper struct {
	Store    Store
	Queue    Queue
	Logger   *slog.Logger
	Interval time.Duration
}

// Run sweeps once and then on every interval until ctx is cancelled.
func (s *Sweeper) Run(ctx context.Context) {
	interval := s.Interval
	if interval <= 0 {
		interval = 30 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	s.Sweep(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.Sweep(ctx)
		}
	}
}

// Sweep republishes every run the query selects. A run already handed to an
// executor is deduplicated by the executor's job lock, so a repeat is safe.
func (s *Sweeper) Sweep(ctx context.Context) {
	jobs, err := s.Store.ListDecidedJobsToWake(ctx)
	if err != nil {
		s.logger().Warn("could not list decided runs to wake", "error", err)
		return
	}
	for _, job := range jobs {
		// The workspace decides the stream; without it an agent-bound run
		// would go to the shared stream, so leave it for the next sweep.
		ws, err := s.Store.GetWorkspace(ctx, job.WorkspaceID)
		if err != nil {
			s.logger().Warn("could not load the workspace of a decided run",
				"job_id", job.ID, "error", err)
			continue
		}
		if _, err := s.Queue.EnqueueJob(ctx, job.ID, ws.AgentID); err != nil {
			s.logger().Warn("could not wake a decided run", "job_id", job.ID, "status", job.Status, "error", err)
			continue
		}
		s.logger().Info("woke a decided run", "job_id", job.ID, "status", job.Status)
	}
}

func (s *Sweeper) logger() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.Default()
}
