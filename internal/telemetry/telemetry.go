// Package telemetry installs OpenTelemetry tracing and carries a trace across
// the Redis queue, which is not instrumented by the HTTP middleware.
//
// An empty endpoint keeps the no-op provider, so a deployment without a
// collector pays nothing and needs no configuration.
package telemetry

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// TraceparentKey is the W3C trace context key stored on a queue message.
const TraceparentKey = "traceparent"

// Config selects the collector and how spans identify this service.
type Config struct {
	// Endpoint is an OTLP/HTTP URL such as http://collector:4318. Empty
	// disables tracing.
	Endpoint string
	// Service is the service.name resource attribute.
	Service string
	// Env is the deployment.environment resource attribute.
	Env string
}

// Setup installs the global tracer provider and propagator. The returned
// shutdown flushes pending spans and is safe to call more than once.
func Setup(ctx context.Context, cfg Config) (func(context.Context) error, error) {
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))

	noop := func(context.Context) error { return nil }
	if strings.TrimSpace(cfg.Endpoint) == "" {
		otel.SetTracerProvider(trace.NewNoopTracerProvider())
		return noop, nil
	}

	endpoint, err := collectorURL(cfg.Endpoint)
	if err != nil {
		return nil, err
	}
	exporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(endpoint))
	if err != nil {
		return nil, errors.New("telemetry: create OTLP exporter: " + err.Error())
	}

	service := cfg.Service
	if service == "" {
		service = "terrakube"
	}
	attributes := []attribute.KeyValue{attribute.String("service.name", service)}
	if cfg.Env != "" {
		attributes = append(attributes, attribute.String("deployment.environment", cfg.Env))
	}

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewSchemaless(attributes...)),
	)
	otel.SetTracerProvider(provider)

	var once sync.Once
	return func(ctx context.Context) error {
		var shutdownErr error
		once.Do(func() { shutdownErr = provider.Shutdown(ctx) })
		return shutdownErr
	}, nil
}

// collectorURL accepts a collector base URL and adds the OTLP/HTTP traces
// path, which WithEndpointURL expects to be part of the URL.
func collectorURL(endpoint string) (string, error) {
	endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
	parsed, err := url.Parse(endpoint)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("telemetry: OTLP endpoint %q must be an http(s) URL", endpoint)
	}
	if parsed.Path == "" {
		endpoint += "/v1/traces"
	}
	return endpoint, nil
}

// Inject stores the active trace context in a queue message.
func Inject(ctx context.Context, values map[string]any) {
	otel.GetTextMapPropagator().Inject(ctx, carrier(values))
}

// Extract reads the trace context a producer stored on a queue message.
func Extract(ctx context.Context, values map[string]any) context.Context {
	return otel.GetTextMapPropagator().Extract(ctx, carrier(values))
}

// TraceID returns the active trace id in hex, or "" when no span is recording.
func TraceID(ctx context.Context) string {
	span := trace.SpanContextFromContext(ctx)
	if !span.IsValid() {
		return ""
	}
	return span.TraceID().String()
}

// SpanID returns the active span id in hex, or "" when no span is recording.
func SpanID(ctx context.Context) string {
	span := trace.SpanContextFromContext(ctx)
	if !span.IsValid() {
		return ""
	}
	return span.SpanID().String()
}

// carrier adapts a Redis field map to the propagator's interface. Redis stream
// values are strings, and the propagator only ever writes strings.
type carrier map[string]any

func (c carrier) Get(key string) string {
	value, _ := c[key].(string)
	return value
}

func (c carrier) Set(key, value string) { c[key] = value }

func (c carrier) Keys() []string {
	keys := make([]string, 0, len(c))
	for key := range c {
		keys = append(keys, key)
	}
	return keys
}
