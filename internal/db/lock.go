package db

import (
	"context"
	"fmt"
	"hash/fnv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Locker takes a Postgres advisory lock on a key. The lock belongs to the
// connection, so a crashed process releases it automatically.
type Locker struct {
	pool *pgxpool.Pool
}

// NewLocker builds a locker over an existing pool.
func NewLocker(pool *pgxpool.Pool) *Locker {
	return &Locker{pool: pool}
}

// The executor's job claim uses the raw job id as its advisory lock key, so
// the other namespaces start above any realistic id.
const (
	contextLockBase    int64 = 1 << 40
	runTriggerLockBase int64 = 2 << 40
)

// VCSRefreshLockKey serializes the OAuth token refresh sweep across API
// replicas so one rotating refresh token is not redeemed twice.
const VCSRefreshLockKey int64 = 3 << 40

// ContextLockKey serializes one job's context document. It must differ from
// the job id: the executor holds that lock for the whole run.
func ContextLockKey(jobID int64) int64 { return contextLockBase + jobID }

// RunTriggerLockKey serializes an organization's run-trigger graph edits. Two
// organizations colliding only serialize unrelated edits, never corrupt one.
func RunTriggerLockKey(organizationID string) int64 {
	digest := fnv.New64a()
	_, _ = digest.Write([]byte(organizationID))
	return runTriggerLockBase + int64(digest.Sum64()&(1<<40-1))
}

// TryLock reports whether the caller now owns the job. When it returns ok, the
// release function must be called to free the lock and its connection.
func (l *Locker) TryLock(ctx context.Context, jobID int64) (release func(), ok bool, err error) {
	return l.TryLockKey(ctx, jobID)
}

// TryLockKey is TryLock for any advisory lock key.
func (l *Locker) TryLockKey(ctx context.Context, key int64) (release func(), ok bool, err error) {
	conn, err := l.pool.Acquire(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("db: acquire lock connection: %w", err)
	}

	var locked bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, key).Scan(&locked); err != nil {
		conn.Release()
		return nil, false, fmt.Errorf("db: try lock %d: %w", key, err)
	}
	if !locked {
		conn.Release()
		return nil, false, nil
	}

	return func() {
		// The lock is released when the connection closes anyway; unlocking
		// first keeps the connection reusable without a round trip to the pool.
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, key)
		conn.Release()
	}, true, nil
}

// Lock waits for the advisory lock on key, retrying until ctx ends. The caller
// must call the returned release function.
func (l *Locker) Lock(ctx context.Context, key int64) (release func(), err error) {
	for {
		release, ok, err := l.TryLockKey(ctx, key)
		if err != nil {
			return nil, err
		}
		if ok {
			return release, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(25 * time.Millisecond):
		}
	}
}
