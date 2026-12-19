package storage

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestLocalLifecycle(t *testing.T) {
	ctx := context.Background()
	store, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocal() error = %v", err)
	}

	if err := store.Put(ctx, "org/ws/terraform.tfstate", strings.NewReader(`{"version":4}`), 13, "application/json"); err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	obj, err := store.Stat(ctx, "org/ws/terraform.tfstate")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if obj.Size != 13 {
		t.Errorf("Stat().Size = %d, want 13", obj.Size)
	}

	rc, err := store.Get(ctx, "org/ws/terraform.tfstate")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	body, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	_ = rc.Close()
	if string(body) != `{"version":4}` {
		t.Errorf("body = %q", body)
	}

	if err := store.Delete(ctx, "org/ws/terraform.tfstate"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := store.Get(ctx, "org/ws/terraform.tfstate"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get() after delete error = %v, want ErrNotFound", err)
	}
	if err := store.Delete(ctx, "org/ws/terraform.tfstate"); err != nil {
		t.Errorf("Delete() missing object error = %v, want nil", err)
	}
}

func TestLocalRejectsPathTraversal(t *testing.T) {
	store, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocal() error = %v", err)
	}
	ctx := context.Background()

	keys := []string{"", "..", "../etc/passwd", "a/../../b", "/", "a/.."}
	for _, key := range keys {
		if err := store.Put(ctx, key, strings.NewReader("x"), 1, ""); err == nil {
			t.Errorf("Put(%q) error = nil, want rejection", key)
		}
	}
}

func TestLocalHealth(t *testing.T) {
	store, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocal() error = %v", err)
	}
	if err := store.Health(context.Background()); err != nil {
		t.Errorf("Health() error = %v", err)
	}
}

func TestCleanKey(t *testing.T) {
	cases := map[string]string{
		"/org/ws/state":       "org/ws/state",
		"org//ws/./state":     "org/ws/state",
		"org/ws/../ws2/state": "org/ws2/state",
	}
	for input, want := range cases {
		got, err := cleanKey(input)
		if err != nil {
			t.Fatalf("cleanKey(%q) error = %v", input, err)
		}
		if got != want {
			t.Errorf("cleanKey(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestLocalMovePrefix(t *testing.T) {
	ctx := context.Background()
	store, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocal() error = %v", err)
	}
	for key, body := range map[string]string{
		"state/org1/ws1/state/h1.json": "history",
		"state/org1/ws1/job/plan":      "plan",
		"state/org1/ws2/state/h2.json": "sibling",
	} {
		if err := store.Put(ctx, key, strings.NewReader(body), int64(len(body)), ""); err != nil {
			t.Fatalf("seed %s: %v", key, err)
		}
	}

	if err := store.MovePrefix(ctx, "state/org1/ws1", "state/org2/ws1"); err != nil {
		t.Fatalf("MovePrefix() error = %v", err)
	}
	for key, want := range map[string]string{
		"state/org2/ws1/state/h1.json": "history",
		"state/org2/ws1/job/plan":      "plan",
		"state/org1/ws2/state/h2.json": "sibling",
	} {
		rc, err := store.Get(ctx, key)
		if err != nil {
			t.Fatalf("Get(%q) error = %v", key, err)
		}
		body, _ := io.ReadAll(rc)
		_ = rc.Close()
		if string(body) != want {
			t.Errorf("Get(%q) = %q, want %q", key, body, want)
		}
	}
	if _, err := store.Get(ctx, "state/org1/ws1/state/h1.json"); !errors.Is(err, ErrNotFound) {
		t.Errorf("source after move error = %v, want ErrNotFound", err)
	}

	// A missing source folder is an empty migration, like upstream's caught
	// move error.
	if err := store.MovePrefix(ctx, "state/org9/missing", "state/org2/missing"); err != nil {
		t.Errorf("MovePrefix(missing) error = %v", err)
	}

	// Moving onto an existing folder leaves both copies alone.
	if err := store.Put(ctx, "state/org3/ws/keep", strings.NewReader("target"), 6, ""); err != nil {
		t.Fatalf("seed target: %v", err)
	}
	if err := store.MovePrefix(ctx, "state/org2/ws1", "state/org3/ws"); err == nil {
		t.Error("MovePrefix(onto existing) error = nil, want failure")
	}
	if _, err := store.Get(ctx, "state/org2/ws1/state/h1.json"); err != nil {
		t.Errorf("source removed on failed move: %v", err)
	}
	if _, err := store.Get(ctx, "state/org3/ws/keep"); err != nil {
		t.Errorf("existing target changed: %v", err)
	}
}
