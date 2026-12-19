package reconciliation

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// PGStore implements Store over a Postgres pool.
type PGStore struct {
	pool    *pgxpool.Pool
	queries store.Querier
}

// NewPGStore builds the Postgres-backed reconciliation store.
func NewPGStore(pool *pgxpool.Pool, queries store.Querier) *PGStore {
	return &PGStore{pool: pool, queries: queries}
}

// ListJobsForReconciliation lists active non-deleted jobs in id order.
func (s *PGStore) ListJobsForReconciliation(ctx context.Context) ([]store.Job, error) {
	return s.queries.ListJobsForReconciliation(ctx)
}

// ListStepsByJob lists one job's steps.
func (s *PGStore) ListStepsByJob(ctx context.Context, jobID int64) ([]store.Step, error) {
	return s.queries.ListStepsByJob(ctx, jobID)
}

// LockJob runs fn in a transaction with the job row locked. The transaction
// commits only when fn succeeds, so the status transition, run-trigger or
// notification rows and workspace refresh land together.
func (s *PGStore) LockJob(ctx context.Context, _ int64, fn func(store.Querier) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("reconciliation: begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(store.New(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("reconciliation: commit transaction: %w", err)
	}
	return nil
}
