// Package retention prunes terminal bookkeeping rows that would otherwise grow
// forever: the notification outbox, run trigger events and policy evaluations.
// It mirrors upstream's daily notification, run trigger and policy retention
// jobs, which keep 90 days by default.
package retention

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
)

// Upstream's default retention windows.
const (
	NotificationRetention     = 90 * 24 * time.Hour
	RunTriggerRetention       = 90 * 24 * time.Hour
	PolicyEvaluationRetention = 90 * 24 * time.Hour
)

// Store is the slice of the generated queries the sweeper needs.
type Store interface {
	PruneNotificationOutbox(ctx context.Context, createdDate pgtype.Timestamptz) (int64, error)
	PruneRunTriggerEvents(ctx context.Context, createdDate pgtype.Timestamptz) (int64, error)
	ListPolicyEvaluationStorageURIs(ctx context.Context, createdDate pgtype.Timestamptz) ([]*string, error)
	PrunePolicyEvaluations(ctx context.Context, createdDate pgtype.Timestamptz) (int64, error)
}

// Sweeper runs the retention sweeps on the leader replica.
type Sweeper struct {
	Store    Store
	Storage  storage.Backend
	Logger   *slog.Logger
	Now      func() time.Time
	Interval time.Duration
}

// Run sweeps once and then daily until ctx is cancelled. The caller must hold
// the leader lease. A sweep is idempotent, so a restart during the window only
// repeats a delete that matches nothing.
func (s *Sweeper) Run(ctx context.Context) {
	interval := s.Interval
	if interval <= 0 {
		interval = 24 * time.Hour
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

// Sweep deletes terminal rows older than each upstream retention window. The
// policy archive objects go first: a failed object delete is logged and the row
// is still pruned, as upstream does.
func (s *Sweeper) Sweep(ctx context.Context) {
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	at := now()

	s.prunePolicyEvaluations(ctx, at.Add(-PolicyEvaluationRetention))
	s.prune(ctx, "notification outbox", at.Add(-NotificationRetention),
		func(cutoff pgtype.Timestamptz) (int64, error) { return s.Store.PruneNotificationOutbox(ctx, cutoff) })
	s.prune(ctx, "run trigger events", at.Add(-RunTriggerRetention),
		func(cutoff pgtype.Timestamptz) (int64, error) { return s.Store.PruneRunTriggerEvents(ctx, cutoff) })
}

func (s *Sweeper) prunePolicyEvaluations(ctx context.Context, before time.Time) {
	cutoff := pgtype.Timestamptz{Time: before, Valid: true}
	if s.Storage != nil {
		keys, err := s.Store.ListPolicyEvaluationStorageURIs(ctx, cutoff)
		if err != nil {
			s.logger().Warn("could not list policy evaluation archives", "error", err)
		}
		for _, key := range keys {
			if key == nil || *key == "" {
				continue
			}
			if err := s.Storage.Delete(ctx, *key); err != nil && !errors.Is(err, storage.ErrNotFound) {
				s.logger().Warn("could not delete policy evaluation archive", "key", *key, "error", err)
			}
		}
	}
	s.prune(ctx, "policy evaluations", before,
		func(cutoff pgtype.Timestamptz) (int64, error) { return s.Store.PrunePolicyEvaluations(ctx, cutoff) })
}

func (s *Sweeper) prune(ctx context.Context, name string, before time.Time,
	delete func(pgtype.Timestamptz) (int64, error)) {
	rows, err := delete(pgtype.Timestamptz{Time: before, Valid: true})
	if err != nil {
		if ctx.Err() == nil {
			s.logger().Warn("retention sweep failed", "table", name, "error", err)
		}
		return
	}
	if rows > 0 {
		s.logger().Info("retention sweep pruned rows", "table", name, "rows", rows, "before", before)
	}
}

func (s *Sweeper) logger() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.Default()
}
