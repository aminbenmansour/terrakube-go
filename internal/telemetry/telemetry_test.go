package telemetry

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"go.opentelemetry.io/otel"
	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"
)

func TestSetupExportsOneTraceAcrossAQueueHop(t *testing.T) {
	var (
		mu       sync.Mutex
		requests []*collectortrace.ExportTraceServiceRequest
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/traces" {
			t.Errorf("export path = %q, want /v1/traces", r.URL.Path)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read export: %v", err)
			return
		}
		var request collectortrace.ExportTraceServiceRequest
		if err := proto.Unmarshal(body, &request); err != nil {
			t.Errorf("decode export: %v", err)
			return
		}
		mu.Lock()
		requests = append(requests, &request)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	shutdown, err := Setup(context.Background(), Config{
		Endpoint: server.URL,
		Service:  "test-service",
		Env:      "test",
	})
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}

	ctx, span := otel.Tracer("test").Start(context.Background(), "api.request")
	values := map[string]any{}
	Inject(ctx, values)
	span.End()

	if values[TraceparentKey] == nil {
		t.Fatal("Inject wrote no traceparent")
	}

	// The executor receives only the map values, exactly like a Redis entry.
	consumer := Extract(context.Background(), values)
	_, child := otel.Tracer("test").Start(consumer, "job.execute")
	child.End()

	if got, want := TraceID(consumer), TraceID(ctx); got != want || got == "" {
		t.Fatalf("consumer trace id = %q, want %q", got, want)
	}

	if err := shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	spans := exportedSpans(requests)
	parent, childSpan := spans["api.request"], spans["job.execute"]
	if parent == nil || childSpan == nil {
		t.Fatalf("exported spans = %v, want api.request and job.execute", keys(spans))
	}
	if string(parent.TraceId) != string(childSpan.TraceId) {
		t.Fatalf("trace ids differ: parent %x child %x", parent.TraceId, childSpan.TraceId)
	}
	if string(childSpan.ParentSpanId) != string(parent.SpanId) {
		t.Fatalf("child parent span id = %x, want %x", childSpan.ParentSpanId, parent.SpanId)
	}
	if got := serviceName(requests); got != "test-service" {
		t.Fatalf("service.name = %q, want test-service", got)
	}
}

func TestSetupWithoutEndpointKeepsTheNoopProvider(t *testing.T) {
	shutdown, err := Setup(context.Background(), Config{Service: "test-service"})
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	_, span := otel.Tracer("test").Start(context.Background(), "noop")
	defer span.End()
	if span.SpanContext().IsValid() {
		t.Fatal("a disabled telemetry setup produced a recording span")
	}
	if err := shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

func exportedSpans(requests []*collectortrace.ExportTraceServiceRequest) map[string]*tracepb.Span {
	spans := make(map[string]*tracepb.Span)
	for _, request := range requests {
		for _, resource := range request.ResourceSpans {
			for _, scope := range resource.ScopeSpans {
				for _, span := range scope.Spans {
					spans[span.Name] = span
				}
			}
		}
	}
	return spans
}

func serviceName(requests []*collectortrace.ExportTraceServiceRequest) string {
	for _, request := range requests {
		for _, resource := range request.ResourceSpans {
			for _, attribute := range resource.Resource.Attributes {
				if attribute.Key == "service.name" {
					return attribute.Value.GetStringValue()
				}
			}
		}
	}
	return ""
}

func keys(spans map[string]*tracepb.Span) []string {
	names := make([]string, 0, len(spans))
	for name := range spans {
		names = append(names, name)
	}
	return names
}
