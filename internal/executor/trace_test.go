package executor

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/aminbenmansour/terrakube-go/internal/queue"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func TestHandleContinuesTheTraceFromTheQueueMessage(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	propagator := otel.GetTextMapPropagator()
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() { otel.SetTextMapPropagator(propagator) })

	parent := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    trace.TraceID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
		SpanID:     trace.SpanID{1, 2, 3, 4, 5, 6, 7, 8},
		TraceFlags: trace.FlagsSampled,
	})
	traceparent := "00-" + parent.TraceID().String() + "-" + parent.SpanID().String() + "-01"

	e := newTestExecutor(&reliabilityStore{job: store.Job{ID: 7, Status: "completed"}}, &fakeQueue{})
	e.handle(context.Background(), queue.Message{ID: "1-1", Values: map[string]any{
		"job_id":      "7",
		"attempt":     0,
		"traceparent": traceparent,
	}})

	var jobSpan sdktrace.ReadOnlySpan
	for _, span := range recorder.Ended() {
		if span.Name() == "job.execute" {
			jobSpan = span
		}
	}
	if jobSpan == nil {
		t.Fatalf("ended spans = %v, want job.execute", spanNames(recorder.Ended()))
	}
	if got := jobSpan.SpanContext().TraceID().String(); got != parent.TraceID().String() {
		t.Fatalf("job span trace id = %s, want %s", got, parent.TraceID())
	}
	if got := jobSpan.Parent().SpanID().String(); got != parent.SpanID().String() {
		t.Fatalf("job span parent = %s, want %s", got, parent.SpanID())
	}
}

func spanNames(spans []sdktrace.ReadOnlySpan) []string {
	names := make([]string, 0, len(spans))
	for _, span := range spans {
		names = append(names, span.Name())
	}
	return names
}
