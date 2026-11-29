# Runbook

First steps for the failures seen most often. Every service logs structured
JSON; the API request log carries `request_id` and, with tracing on, `trace_id`,
and executor job logs carry `job_id`.

## Readiness fails

`/readyz` answers `503` and names the failing check:

| Check | Meaning | What to do |
| --- | --- | --- |
| `database` | `Ping` failed | Check the database URL and that PostgreSQL accepts connections. |
| `redis` | Queue or status bus unreachable | Check `TERRAKUBE_REDIS_URL`; runs cannot be queued or streamed without it. |
| `storage` | Object storage unreachable | Check the bucket, endpoint, credentials and region. |

The process is up when `/healthz` answers `200`; `/readyz` is what load
balancers should use.

## Pods stuck in an init container

The chart waits for PostgreSQL and then runs `terrakube-migrate` before the
main container. Inspect the stage:

```bash
kubectl -n terrakube logs deploy/terrakube-api -c wait-for-postgres
kubectl -n terrakube logs deploy/terrakube-api -c migrate
```

A migrate container that prints nothing is waiting on the migration advisory
lock. Find the holder:

```sql
select pid, state, left(query, 60) from pg_stat_activity where datname = 'terrakube';
select * from pg_locks where locktype = 'advisory';
```

A replica that keeps the lock while idle is the elected scheduler; it must use
`db.SchedulerLockKey`, not `db.MigrationLockKey`. If an old binary holds the
migration key, roll it out so the lock is released.

Check what has been applied:

```sql
select version from schema_migrations order by version desc limit 5;
```

## Every request is 401

- The development token works only when `TERRAKUBE_AUTH_TOKEN` is set.
- `TERRAKUBE_PAT_SECRET` and `TERRAKUBE_INTERNAL_TOKEN_SECRET` are base64url.
  A standard-base64 secret containing `+` or `/` makes the API exit at startup.
- With Dex, check `TERRAKUBE_DEX_ISSUER_URL`, the client id and that the API can
  reach the discovery document. A token signed by a different issuer is
  rejected.

## Runs stay queued

1. `terrakube_queue_depth{stream="jobs"}` in `/metrics` keeps growing: the API
   is publishing but no executor consumes. Check that the executor is ready and
   can reach Redis.
2. The stream is `terrakube:jobs`:

   ```bash
   redis-cli XLEN terrakube:jobs
   redis-cli XINFO GROUPS terrakube:jobs
   ```

   Pending entries with no active consumer usually mean the executor restarted
   mid-job; the entry is reclaimed after its idle timeout.
3. A queued run also needs a step row and configuration. Check the job row and
   its status in `job`.

## A run fails

Open the run's steps in the UI or fetch the job; the step log is the Terraform
or OpenTofu output. Frequent causes:

- `exec: "tofu": executable file not found` or `"terraform"`: the executor
  image lacks the binary. Use `deploy/docker/executor.Dockerfile` (Terraform,
  OpenTofu and git).
- `git` errors during acquisition: the repository is unreachable, the branch
  does not exist, or the VCS token/SSH key cannot read it. Tokens are decrypted
  only for the clone and redacted from output.
- Plan output mentions credentials: variable values are injected into the run
  environment; rotate anything that leaked into a plan or log.

The job's status and the failing step are in the `job` and `step` tables, and
the executor logs the same error with `job_id`.

## Notifications are not delivered

The outbox row records the outcome:

```sql
select id, status, attempt_count, last_error, next_attempt_at
from notification_outbox order by created_date desc limit 20;
```

- `4xx` (except `429`) is permanent and is not retried; fix the endpoint or its
  configuration.
- `5xx`, network errors and `429` retry with the lease and `Retry-After`.
- A destination that resolves to a private, loopback, link-local or cloud
  metadata address is refused by the SSRF guard on every attempt. Use a public
  endpoint.
- `terrakube_notification_deliveries_total{status}` counts final outcomes.

## Webhooks do not start a run

- `401` means the GitHub HMAC signature or the GitLab token does not match the
  VCS record's secret.
- `202` with no run is normal for a ping, an unmatched repository, a replayed
  delivery id, or a branch/path that does not match the run trigger.
- The trigger's template must belong to the same organization; a foreign one is
  rejected when the trigger is written.

## Metrics or traces are missing

- `/metrics` does not exist without `TERRAKUBE_METRICS_TOKEN`, and scrapes must
  send `Authorization: Bearer <token>`.
- Traces are a no-op unless `TERRAKUBE_OTLP_ENDPOINT` (or
  `OTEL_EXPORTER_OTLP_ENDPOINT`) is set. A run is one trace from the API request
  through Redis to the executor's `job.execute` span; join logs by `trace_id`.

## Restoring

- Same instance, same keyring: `scripts/restore.sh BACKUP --force` (PostgreSQL
  and object storage, verified against the backup manifest).
- Different instance or keyring: `terrakube-backup import` with an archive made
  by `terrakube-backup export` (redact secrets when the keyring differs).

Both procedures and the Kubernetes specifics are in [backup.md](backup.md) and
[helm.md](helm.md).
