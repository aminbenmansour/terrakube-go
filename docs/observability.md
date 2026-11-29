# Observability

Each service logs structured JSON in production and exposes health endpoints.
The API and executor additionally expose Prometheus metrics and export
OpenTelemetry traces when a collector is configured.

## Metrics

Set `TERRAKUBE_METRICS_TOKEN` to enable `/metrics`; without it the endpoint does
not exist. Scrapes must send `Authorization: Bearer <token>`.

| Metric | Labels | Meaning |
| --- | --- | --- |
| `terrakube_http_requests_total` | `method`, `route`, `status` | Requests handled. `route` is the router pattern, so path parameters do not create series. |
| `terrakube_http_request_duration_seconds` | `method`, `route` | Request latency. |
| `terrakube_jobs` | `status` | Live jobs by status, sampled every 30 seconds. |
| `terrakube_queue_depth` | `stream` | Entries waiting on the jobs stream, sampled every 30 seconds. |
| `terrakube_notification_deliveries_total` | `status` | Notification attempts by final outcome (`SENT`, `FAILED`, `SKIPPED`, `PENDING`). |

The Go runtime and process collectors are included.

## Traces

Set `TERRAKUBE_OTLP_ENDPOINT` to an OTLP/HTTP collector URL such as
`http://collector:4318`. The standard `OTEL_EXPORTER_OTLP_ENDPOINT` works as an
alias. An empty value installs the no-op provider, so tracing costs nothing and
needs no configuration.

The API and executor identify themselves as `terrakube-api` and
`terrakube-executor` in `service.name`, with `deployment.environment` set from
`TERRAKUBE_ENV`. Spans use the W3C trace context:

1. the HTTP middleware starts a server span for the API request;
2. the run trigger enqueues the job and writes `traceparent` into the Redis
   stream entry;
3. the executor extracts it and starts a `job.execute` span with `job.id` as a
   child of the API request.

A retry republishes the job with the executor's span as the new parent, so the
whole run stays one trace. A message without a `traceparent`, such as one left
by a producer with tracing disabled, starts a new trace in the executor.

## Log correlation

Every HTTP request log line carries `request_id` from chi and, when tracing is
on, `trace_id`. Executor job logs carry `job_id`. Join a slow request to its
trace with `trace_id`, and the trace to the run with `job.id`.

## Health

`/healthz` reports the process is up. `/readyz` checks the database, Redis and
object storage and answers `503` with the failing check until they recover.
