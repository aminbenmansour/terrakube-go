package queue

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"go.opentelemetry.io/otel/trace"

	"github.com/aminbenmansour/terrakube-go/internal/telemetry"
)

func testQueue(t *testing.T) *Queue {
	t.Helper()
	url := os.Getenv("TERRAKUBE_TEST_REDIS_URL")
	if url == "" {
		t.Skip("TERRAKUBE_TEST_REDIS_URL is not set")
	}
	q, err := New(url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = q.Close() })
	return q
}

func TestHeadStreamReturnsTheOldestEntries(t *testing.T) {
	q := testQueue(t)
	ctx := context.Background()
	stream := fmt.Sprintf("test-head-%d", time.Now().UnixNano())
	defer func() { _ = q.DeleteStream(ctx, stream) }()

	for i := 0; i < 3; i++ {
		if _, err := q.Publish(ctx, stream, map[string]any{"n": i}); err != nil {
			t.Fatalf("publish %d: %v", i, err)
		}
	}

	messages, err := q.HeadStream(ctx, stream, 2)
	if err != nil {
		t.Fatalf("head: %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(messages))
	}
	if got := fmt.Sprint(messages[0].Values["n"]); got != "0" {
		t.Fatalf("first message = %s, want the oldest (0)", got)
	}
}

func TestDepthCountsStreamEntries(t *testing.T) {
	q := testQueue(t)
	ctx := context.Background()
	stream := fmt.Sprintf("test-depth-%d", time.Now().UnixNano())
	defer func() { _ = q.DeleteStream(ctx, stream) }()

	if depth, err := q.Depth(ctx, stream); err != nil || depth != 0 {
		t.Fatalf("depth of an absent stream = %d, %v; want 0", depth, err)
	}
	for i := 0; i < 3; i++ {
		if _, err := q.Publish(ctx, stream, map[string]any{"n": i}); err != nil {
			t.Fatalf("publish %d: %v", i, err)
		}
	}
	if depth, err := q.Depth(ctx, stream); err != nil || depth != 3 {
		t.Fatalf("depth = %d, %v; want 3", depth, err)
	}
}

func TestDeleteRemovesAMessage(t *testing.T) {
	q := testQueue(t)
	ctx := context.Background()
	stream := fmt.Sprintf("test-del-%d", time.Now().UnixNano())
	defer func() { _ = q.DeleteStream(ctx, stream) }()

	id, err := q.Publish(ctx, stream, map[string]any{"n": 1})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if err := q.Delete(ctx, stream, id); err != nil {
		t.Fatalf("delete: %v", err)
	}

	messages, err := q.HeadStream(ctx, stream, 10)
	if err != nil {
		t.Fatalf("head: %v", err)
	}
	if len(messages) != 0 {
		t.Fatalf("messages = %d, want 0 after delete", len(messages))
	}
}

func TestEnqueueJobCarriesTheActiveTrace(t *testing.T) {
	q := testQueue(t)
	ctx := context.Background()
	shutdown, err := telemetry.Setup(ctx, telemetry.Config{})
	if err != nil {
		t.Fatalf("setup telemetry: %v", err)
	}
	defer shutdown(ctx)

	parent := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    trace.TraceID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
		SpanID:     trace.SpanID{1, 2, 3, 4, 5, 6, 7, 8},
		TraceFlags: trace.FlagsSampled,
	})
	id, err := q.EnqueueJob(trace.ContextWithSpanContext(ctx, parent), 7, nil)
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	defer func() { _ = q.Delete(ctx, JobsStream, id) }()

	messages, err := q.ReadStream(ctx, JobsStream, "0-0", 100, time.Second)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	for _, message := range messages {
		if message.ID != id {
			continue
		}
		got, _ := message.Values[telemetry.TraceparentKey].(string)
		want := "00-" + parent.TraceID().String() + "-" + parent.SpanID().String() + "-01"
		if got != want {
			t.Fatalf("traceparent = %q, want %q", got, want)
		}
		return
	}
	t.Fatalf("queued message %s was not found", id)
}

func TestEnqueueJobForAnAgentUsesItsStream(t *testing.T) {
	q := testQueue(t)
	ctx := context.Background()
	agent := fmt.Sprintf("agent-%d", time.Now().UnixNano())
	stream := AgentJobsStream(agent)
	defer func() { _ = q.DeleteStream(ctx, stream) }()

	id, err := q.EnqueueJob(ctx, 9, &agent)
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	messages, err := q.ReadStream(ctx, stream, "0-0", 10, time.Second)
	if err != nil {
		t.Fatalf("read agent stream: %v", err)
	}
	for _, message := range messages {
		if message.ID == id {
			return
		}
	}
	t.Fatalf("agent job %s was not published to %s", id, stream)
}
