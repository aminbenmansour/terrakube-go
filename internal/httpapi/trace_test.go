package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestRequestsAreTracedAndLoggedWithTheTraceID(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previousProvider := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() { otel.SetTracerProvider(previousProvider) })

	previousPropagator := otel.GetTextMapPropagator()
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() { otel.SetTextMapPropagator(previousPropagator) })

	const traceID = "0102030405060708090a0b0c0d0e0f10"
	var logs bytes.Buffer
	handler := New(Deps{Logger: slog.New(slog.NewTextHandler(&logs, nil)), Service: "api"})

	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	request.Header.Set("traceparent", "00-"+traceID+"-0102030405060708-01")
	handler.ServeHTTP(httptest.NewRecorder(), request)

	if !strings.Contains(logs.String(), "trace_id="+traceID) {
		t.Fatalf("request log = %q, want trace_id=%s", logs.String(), traceID)
	}
	spans := recorder.Ended()
	if len(spans) == 0 {
		t.Fatal("no server span was recorded")
	}
	if got := spans[0].SpanContext().TraceID().String(); got != traceID {
		t.Fatalf("server span trace id = %s, want %s", got, traceID)
	}
}
