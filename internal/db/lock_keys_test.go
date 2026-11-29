package db

import "testing"

// The scheduler holds its lock for the life of the elected replica, so sharing
// the migration key would block every rollout.
func TestSchedulerAndMigrationLocksDiffer(t *testing.T) {
	if SchedulerLockKey == MigrationLockKey {
		t.Fatalf("scheduler and migration share advisory lock %#x", SchedulerLockKey)
	}
	if SchedulerLockKey == 0 || MigrationLockKey == 0 {
		t.Fatal("advisory lock keys must be non-zero")
	}
}
