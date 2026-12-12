package db

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TERRAKUBE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TERRAKUBE_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestLockerExcludesASecondHolder(t *testing.T) {
	pool := testPool(t)
	locker := NewLocker(pool)
	ctx := context.Background()
	jobID := time.Now().UnixNano()

	release, ok, err := locker.TryLock(ctx, jobID)
	if err != nil {
		t.Fatalf("first lock: %v", err)
	}
	if !ok {
		t.Fatal("first lock was refused")
	}

	if _, ok, err := locker.TryLock(ctx, jobID); err != nil {
		t.Fatalf("second lock: %v", err)
	} else if ok {
		t.Fatal("second lock was granted while the first was held")
	}

	release()

	second, ok, err := locker.TryLock(ctx, jobID)
	if err != nil {
		t.Fatalf("reacquire: %v", err)
	}
	if !ok {
		t.Fatal("lock was not released")
	}
	second()
}

func TestLockerAllowsDifferentJobs(t *testing.T) {
	pool := testPool(t)
	locker := NewLocker(pool)
	ctx := context.Background()
	first, second := time.Now().UnixNano(), time.Now().UnixNano()+1

	releaseA, ok, err := locker.TryLock(ctx, first)
	if err != nil || !ok {
		t.Fatalf("lock first: ok=%v err=%v", ok, err)
	}
	defer releaseA()

	releaseB, ok, err := locker.TryLock(ctx, second)
	if err != nil || !ok {
		t.Fatalf("lock second: ok=%v err=%v", ok, err)
	}
	releaseB()
}

// Lock waits instead of failing, which is what a context write or a
// run-trigger edit needs when the other replica holds the key briefly.
func TestLockWaitsForTheKey(t *testing.T) {
	pool := testPool(t)
	locker := NewLocker(pool)
	key := ContextLockKey(time.Now().UnixNano())

	release, err := locker.Lock(context.Background(), key)
	if err != nil {
		t.Fatalf("lock: %v", err)
	}

	acquired := make(chan func(), 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if release, err := locker.Lock(ctx, key); err == nil {
			acquired <- release
		}
	}()

	select {
	case <-acquired:
		t.Fatal("Lock was granted while the key was held")
	case <-time.After(150 * time.Millisecond):
	}

	release()

	select {
	case second := <-acquired:
		second()
	case <-time.After(5 * time.Second):
		t.Fatal("Lock did not acquire the key after it was released")
	}
}

// The executor holds the raw job id as its claim lock for the whole run, so a
// context write in the same run must not wait on it.
func TestContextLockKeyDoesNotCollideWithTheJobKey(t *testing.T) {
	jobID := int64(7)
	key := ContextLockKey(jobID)
	if key == jobID {
		t.Fatal("context lock key equals the job id")
	}
	if key == MigrationLockKey || key == SchedulerLockKey {
		t.Fatal("context lock key collides with an application lock")
	}
	if RunTriggerLockKey("org-1") == key {
		t.Fatal("run trigger and context keys collide")
	}
}
