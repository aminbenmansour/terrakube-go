package retention

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
)

type sweepStore struct {
	storageURIs   []*string
	listErr       error
	pruneErrs     map[string]error
	outboxCutoffs []time.Time
	runCutoffs    []time.Time
	evalCutoffs   []time.Time
}

func (s *sweepStore) PruneNotificationOutbox(_ context.Context, cutoff pgtype.Timestamptz) (int64, error) {
	s.outboxCutoffs = append(s.outboxCutoffs, cutoff.Time)
	return 1, s.pruneErrs["outbox"]
}

func (s *sweepStore) PruneRunTriggerEvents(_ context.Context, cutoff pgtype.Timestamptz) (int64, error) {
	s.runCutoffs = append(s.runCutoffs, cutoff.Time)
	return 2, s.pruneErrs["run"]
}

func (s *sweepStore) ListPolicyEvaluationStorageURIs(_ context.Context, cutoff pgtype.Timestamptz) ([]*string, error) {
	s.evalCutoffs = append(s.evalCutoffs, cutoff.Time)
	return s.storageURIs, s.listErr
}

func (s *sweepStore) PrunePolicyEvaluations(_ context.Context, cutoff pgtype.Timestamptz) (int64, error) {
	s.evalCutoffs = append(s.evalCutoffs, cutoff.Time)
	return 3, s.pruneErrs["eval"]
}

type sweepStorage struct {
	storage.Backend
	deleted []string
	err     error
}

func (s *sweepStorage) Delete(_ context.Context, key string) error {
	s.deleted = append(s.deleted, key)
	return s.err
}

func strPtr(value string) *string { return &value }

func TestSweepUsesTheUpstreamRetentionWindows(t *testing.T) {
	now := time.Date(2026, 12, 4, 3, 0, 0, 0, time.UTC)
	st := &sweepStore{pruneErrs: map[string]error{}}
	store := &sweepStorage{}
	sweeper := &Sweeper{Store: st, Storage: store, Logger: testLogger(), Now: func() time.Time { return now }}

	sweeper.Sweep(context.Background())

	want := now.Add(-90 * 24 * time.Hour)
	for name, got := range map[string]time.Time{
		"outbox": st.outboxCutoffs[0],
		"run":    st.runCutoffs[0],
		"eval":   st.evalCutoffs[0],
	} {
		if !got.Equal(want) {
			t.Errorf("%s cutoff = %s, want %s", name, got, want)
		}
	}
	if len(st.evalCutoffs) != 2 {
		t.Fatalf("policy evaluation cutoffs = %d, want the list and the delete", len(st.evalCutoffs))
	}
}

func TestSweepDeletesPolicyArchivesBeforeTheirRows(t *testing.T) {
	st := &sweepStore{
		pruneErrs:   map[string]error{},
		storageURIs: []*string{strPtr("policy-evaluations/7/violations.json"), nil, strPtr("")},
	}
	store := &sweepStorage{}
	sweeper := &Sweeper{Store: st, Storage: store, Logger: testLogger()}

	sweeper.Sweep(context.Background())

	if len(store.deleted) != 1 || store.deleted[0] != "policy-evaluations/7/violations.json" {
		t.Fatalf("deleted = %v, want only the archived object", store.deleted)
	}
}

func TestSweepKeepsGoingAfterOneTableFails(t *testing.T) {
	st := &sweepStore{pruneErrs: map[string]error{
		"outbox": errors.New("boom"),
		"eval":   errors.New("boom"),
	}}
	store := &sweepStorage{err: errors.New("object store down")}
	sweeper := &Sweeper{Store: st, Storage: store, Logger: testLogger()}

	sweeper.Sweep(context.Background())

	if len(st.runCutoffs) != 1 {
		t.Fatalf("run trigger sweep did not run after other failures")
	}
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
