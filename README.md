# Terrakube Go

A from-scratch Go implementation of [Terrakube](https://github.com/terrakube-io/terrakube),
the open-source Terraform/OpenTofu automation and collaboration platform.

The goal is **drop-in compatibility**: the existing Terrakube React UI, the
Terraform/OpenTofu CLI (`cloud` block and remote backend), the Terrakube
Terraform provider and the API clients should keep working while the backend is
replaced.

> Status: `v1.4.1` validates CLI run variable HCL literals at run creation,
> decodes string and heredoc literals for `-var`, and passes numbers,
> booleans, lists and objects through `terrakube-run-variables.tfvars` so
> untyped variables keep their type. `v1.4.0` ships the new console as the
> default UI, embedded in the API image at `/ui`, and closes workspace import
> with `/importer/tfcloud`. It adds
> `/doc` for the OpenAPI document, `POST /policy/v1` workspace evaluation,
> archived-plan policy checks, workspace state history, cascading policy scope
> deletes, and 503 responses from token services that are not configured.
> `v1.3.0` closed the thirteen findings from the v1.2.0 audit. The
> scheduler stops dispatching when it loses its database session, the OIDC key
> cache refreshes outside its lock, GraphQL and the management API share one
> RSQL renderer, executor configuration downloads are bounded, an interrupted
> run is handed back to the queue on shutdown, the database pool honours
> `pool_max_conns`, v1 webhooks accept an operator-chosen secret, live logs no
> longer block the command behind Redis, cancellations arrive on the status bus,
> and the backup and rotatekeys commands ship as signed multi-arch images.
> `v1.2.0` closed the remaining accepted limits from the post-GA audit: the
> executor clones the extension repository the built-in Infracost, Snyk,
> Terrascan and Terratag templates import, organization resources expose the
> sixteen relationships the UI reads, a renamed GitLab project still resolves,
> the pull-request path filter reads every changed-file page, an Azure delivery
> without `targetRefName` still finds its base branch, a lost approval wake-up
> is republished, and the SSRF dialers dial the address they validated. `v1.1.0`
> added self-hosted agents, `terraform_version` resolution, OIDC signing
> algorithms and the UI journey in CI, and `v1.0.0` remains the compatibility
> baseline: the contract in
> `docs/compat.md` is complete and proven against the real clients — the
> upstream React UI, the Terraform provider and the Terraform/OpenTofu CLI on a
> version matrix. The upgrade from `v0.5.0` is tested, the images are multi-arch
> and signed, execution is safe across replicas, and every remaining divergence
> is listed as an accepted limit in `docs/limits.md`.

## Requirements

- Go 1.27+
- Podman (or Docker) for Postgres, Redis and MinIO
- `terraform` and/or `tofu` for the end-to-end tests (M3+)

## Quick start

```bash
export PATH=$PATH:/usr/local/go/bin

make services-up     # Postgres, Redis, MinIO via plain podman
make db-migrate      # apply SQL migrations

# The API and executor must share this secret: the executor mints
# workspace-scoped tokens for the /tfstate/v1 backend with it.
export TERRAKUBE_INTERNAL_TOKEN_SECRET="$(openssl rand -base64 64 | tr '+/' '-_' | tr -d '=')"
export TERRAKUBE_PUBLIC_URL=http://localhost:8080

make run-api         # http://localhost:8080/healthz
make run-executor    # http://localhost:8081/healthz
```

In another shell (with the same secret exported):

```bash
curl -s localhost:8080/healthz
curl -s localhost:8080/readyz
curl -s localhost:8080/version

TERRAKUBE_AUTH_TOKEN=dev-token ./scripts/smoke.sh
TERRAKUBE_AUTH_TOKEN=dev-token ./scripts/tfe-smoke.sh
TERRAKUBE_AUTH_TOKEN=dev-token ./scripts/executor-e2e.sh
TERRAKUBE_AUTH_TOKEN=dev-token ./scripts/provider-acceptance.sh
```

`scripts/executor-e2e.sh` uploads a small OpenTofu configuration and waits for
the executor to plan, apply and destroy it. It needs `tofu` (or a
`TERRAKUBE_EXECUTOR_BINARY` override) on `PATH`. A job whose workspace names
another `terraform_version` gets that release installed under
`TERRAKUBE_EXECUTOR_VERSION_DIR` (default: the user cache directory), so one
executor can serve several versions. An executor started with
`TERRAKUBE_EXECUTOR_AGENT_ID=<agent id>` is a self-hosted agent and takes only
the jobs whose workspace is linked to that agent. `TERRAKUBE_TOOLS_REPOSITORY`
(optionally with `TERRAKUBE_TOOLS_BRANCH`) clones the extension repository the
built-in Infracost, Snyk, Terrascan and Terratag templates import, and a
workspace's `PRIVATE_EXTENSION_VCS_ID_AUTH` variable authenticates a private
one. Policy evaluation needs the
`opa` binary (or a `TERRAKUBE_EXECUTOR_OPA` override); workspaces without an
attached policy set never invoke it.

The management API lives at `/api/v1` and is exercised by `scripts/smoke.sh`
(organizations, projects, workspaces and variables). The API accepts a static
bearer token from `TERRAKUBE_AUTH_TOKEN`; leave it empty to disable the check
during development. With `TERRAKUBE_PAT_SECRET` set it also issues personal
access tokens at `/pat/v1` (the UI's Settings > Tokens screen and
`terraform login`), and with `TERRAKUBE_DEX_ENABLED=true` it accepts the Dex JWT
the UI sends.

Configuration upload tickets and log-read URLs are signed with
`TERRAKUBE_UPLOAD_TICKET_SECRET`, falling back to
`TERRAKUBE_INTERNAL_TOKEN_SECRET` and then `TERRAKUBE_AUTH_TOKEN`. Set one of
them explicitly when running more than one API replica: without a shared
secret each process invents its own key and rejects URLs minted by another.

The API serves either the upstream React UI build or the new console build when
you point it at one:

```bash
TERRAKUBE_UI_DIR=/path/to/terrakube/ui/build make run-api     # upstream UI
TERRAKUBE_UI_DIR=/path/to/terrakube-ui/dist make run-api      # console
```

`index.html` is returned for deep links, `/env-config.js` is generated from
`TERRAKUBE_PUBLIC_URL`, `TERRAKUBE_DEX_CLIENT_ID` and `TERRAKUBE_DEX_ISSUER_URL`.
With `TERRAKUBE_DEX_ENABLED=true` the API validates the JWT Dex issues to the UI
against the issuer's JWKS and accepts it on the REST, GraphQL and subscription
endpoints. Audience validation is opt-in via
`TERRAKUBE_DEX_AUDIENCE_VALIDATION=true`, matching upstream. With an empty
`TERRAKUBE_AUTH_TOKEN` and Dex disabled the API accepts everything, which is the
current way to browse the UI locally.

The API image published by the release workflow embeds the console build from
`terrakube-ui` at `/ui` and sets `TERRAKUBE_UI_DIR=/ui`; the release workflow
builds it from the private repository's `main` with Bun. An explicit
`TERRAKUBE_UI_DIR` still selects another build, so the upstream build remains a
fallback.

The upstream build is unmodified, and it comes from
[terraform-ui-build](https://github.com/aminbenmansour/terraform-ui-build): a pinned pipeline
that clones `terrakube-io/terrakube` at a tag, builds it with upstream's own
Node/Yarn, and publishes an nginx image plus a tarball of the static build.
Nothing is forked, and never run `yarn build` against a patched checkout — a UI
that only works with our patches would hide exactly the API gaps this project is
about.

The upstream build remains a fallback: download a tarball from
[terraform-ui-build](https://github.com/aminbenmansour/terraform-ui-build) or
build upstream with its own `yarn build`, then point `TERRAKUBE_UI_DIR` at it.
There is no separate UI container in the compose stack; the API serves whichever
build is configured.

`TERRAKUBE_CORS_ORIGINS` (comma-separated) restricts browser access to
`/api/v1`, `/graphql/api/v1` and `/subscriptions`; leaving it empty keeps the
permissive `Access-Control-Allow-Origin: *` default, and a UI served by this API
needs no entry at all. Set it to the UI's origin in the split-origin deployment.
Check a running stack with `./scripts/ui-smoke.sh` (needs `TERRAKUBE_UI_DIR`).

`TERRAKUBE_RATE_LIMIT` (requests per second per caller) and
`TERRAKUBE_RATE_BURST` (the bucket size) default to 200 and 400; set the rate to
0 to disable the limiter. Callers are keyed by bearer token, or by address
without one, and an exceeded limit answers `429` with `Retry-After`. The
default sits below what one replica sustains for the UI fan-out and parallel
CLI paths (measured with `./scripts/load-test.sh`), so a page load and a batch
of runs stay untouched while one client cannot saturate a replica.

Build everything with `make build`; run the checks with `make check`, and scan
dependencies with `make vuln` (`govulncheck`; CI runs it too).

`TERRAKUBE_METRICS_TOKEN` exposes `/metrics` in Prometheus format to bearers of
that token; without it the endpoint does not exist. It reports request counts
and latency by method, route pattern and status, live `terrakube_jobs{status}`
counts, `terrakube_queue_depth{stream="jobs"}` and
`terrakube_notification_deliveries_total{status}`, plus the Go runtime and
process collectors. The job and queue gauges are refreshed every 30 seconds by a
sampler rather than computed per scrape.

`TERRAKUBE_OTLP_ENDPOINT` (or `OTEL_EXPORTER_OTLP_ENDPOINT`) sends OpenTelemetry
traces to an OTLP/HTTP collector; without it tracing is a no-op. A queued run is
one trace from the API request through Redis to the executor's `job.execute`
span. See [docs/observability.md](docs/observability.md).

Security: see [SECURITY.md](SECURITY.md) to report a problem, and
[docs/threat-model.md](docs/threat-model.md) for the assets, trust boundaries,
controls and accepted risks. CI publishes a CycloneDX SBOM for each build.

If you prefer compose, `deploy/compose/compose.yaml` mirrors the podman script.
The `app` profile starts the API too:

```bash
docker compose -f deploy/compose/compose.yaml --profile app up --build
```

For Kubernetes, `deploy/helm/terrakube` installs the API with the embedded
console, executor, registry and migrations, plus an optional backup CronJob and
manual rotatekeys Job, and optionally PostgreSQL, Redis and MinIO. See
[docs/helm.md](docs/helm.md) and the
[chart README](deploy/helm/terrakube/README.md).
for the Secret, values, migrations, upgrade and restore procedure.

## Repository layout

```
cmd/api         API server: JSON:API, TFE-compatible endpoints, state backend
cmd/executor    Runs Terraform/OpenTofu jobs
cmd/registry    Private module/provider registry
cmd/migrate     Applies SQL migrations and exits
cmd/backup      Exports and imports management resources

internal/config     Environment configuration
internal/db         pgx pool and migration runner
internal/storage    Local and S3 object storage
internal/queue      Redis Streams queue/log transport
internal/httpapi    Shared middleware and health endpoints
internal/jsonapi    JSON:API 1.0 codec
internal/api        /api/v1 management resources
internal/tfe        /remote/tfe/v2 Terraform/OpenTofu cloud API
internal/tfstate    /tfstate/v1 executor state backend
internal/tfoutput   /tfoutput/v1 step logs and SSE streaming
internal/executor   Job consumer: configuration, plan/apply, logs, history
internal/auth       Internal executor JWTs
internal/store      sqlc-generated queries (regenerate with `make generate`)
internal/backup     Versioned import/export archive

migrations/         Embedded SQL migrations
deploy/             Compose stack, Helm chart and container images
docs/compat.md      Compatibility contract and endpoint inventory
docs/limits.md      Accepted 1.x limits and why they are acceptable
docs/upgrading.md   Upgrade path, support matrix and versioning policy
docs/backup.md      Import/export archive, snapshots and procedure
docs/helm.md        Kubernetes install, upgrade and restore
docs/runbook.md     First steps for common failures
docs/observability.md  Metrics, traces and log correlation
test/conformance    Tests that drive the real Terraform CLI (M3+)
```

## Configuration

All settings are environment variables; see `.env.example`. Where upstream
Terrakube uses an environment variable, the Go services accept it as an alias
(for example `DATABASE_URL` and `REDIS_URL`).

Storage defaults to the local filesystem (`TERRAKUBE_STORAGE_LOCAL_PATH`).
Set `TERRAKUBE_STORAGE_TYPE=s3` for S3/MinIO.

The Terraform Cloud workspace importer at `/importer/tfcloud` only talks to
sites in `TERRAKUBE_IMPORTER_ALLOWED_URL` (comma-separated, default
`https://app.terraform.io`; upstream alias `ImporterAllowedUrl`). Imported state
history links use `TERRAKUBE_HOSTNAME` (upstream alias `TerrakubeHostname`),
which defaults to the host of `TERRAKUBE_PUBLIC_URL`.

`TERRAKUBE_ENCRYPTION_KEYS` is a comma-separated `id:base64key` keyring
(32-byte keys) used to encrypt variable values, VCS/SSH credentials and
notification signing secrets at rest. `TERRAKUBE_ENCRYPTION_ACTIVE_KEY`
selects the key for new writes (default: the first). `make db-migrate`
encrypts existing plaintext rows; running it twice is safe. Production
refuses to start without a keyring.

To rotate keys without downtime:

1. Add the new key to `TERRAKUBE_ENCRYPTION_KEYS` on every service and point
   `TERRAKUBE_ENCRYPTION_ACTIVE_KEY` at it; restart the API and executor.
2. `DRY_RUN=1 make rotate-keys` reports what is sealed under each key.
3. `make rotate-keys` re-encrypts everything under the active key and exits
   non-zero until nothing remains under an old key. Run one rotation at a time.
   The published `ghcr.io/aminbenmansour/terrakube-rotatekeys` image runs the
   same command for a deployment that does not carry the repository:
   `docker run --rm -e TERRAKUBE_DATABASE_URL -e TERRAKUBE_ENCRYPTION_KEYS -e TERRAKUBE_ENCRYPTION_ACTIVE_KEY ghcr.io/aminbenmansour/terrakube-rotatekeys -dry-run`.
4. Remove the old key from the ring and restart the services.

Back up the keyring, and never remove a key before step 3 finishes: a value
sealed with a key you removed cannot be recovered.

## Roadmap

| Milestone | Scope | Status |
| --- | --- | --- |
| M0 | Repo, config, migrations, storage, queue, health, CI | done |
| M1 | JSON:API management API: org, project, workspace, variable, tag | done |
| M2 | State backend `/tfstate/v1` (executor HTTP backend) | done — [v0.2.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v0.2.0) |
| M3 | TFE v2 remote CLI workflow (`terraform init/plan/apply`) | done — [v0.3.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v0.3.0) |
| M4 | Executor hardening: queue reliability, VCS clone, isolation, durable logs and artifacts | done — [v0.4.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v0.4.0) |
| M5 | Upstream UI compatibility, GraphQL + subscriptions | done — [v0.5.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v0.5.0) |
| M6 | RBAC, templates, VCS, policies, registry, parity | done — [v0.5.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v0.5.0) |
| v0.6.0 | Approvals and run rights: approval team, approve/destroy enforcement, approval scripts | done — [v0.6.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v0.6.0) |
| v0.7.0 | Flow complete: plan artifacts, imported commands, Groovy `customScripts`; registry service, multi-arch images and the OCI chart | done — [v0.7.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v0.7.0) |
| v0.8.0 | Deployment and conformance: provider/CLI acceptance matrix, multi-replica execution, load test and rate-limit defaults, image signing and a refreshed threat model | done — in [v1.0.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v1.0.0) |
| v0.9.0 | GA readiness: compatibility audit, upgrade guide and support matrix | done — in [v1.0.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v1.0.0) |
| v1.0.0 | General availability | done — [v1.0.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v1.0.0) |
| v1.1.0 | Self-hosted agents, CLI version resolution, OIDC signing algorithms, the UI journey in CI | done — [v1.1.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v1.1.0) |
| v1.2.0 | Tools repository for the built-in templates, organization relationships, GitLab rename fallback, paged changed files, Azure base ref, approval wake sweep, pinned SSRF dialers | done — [v1.2.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v1.2.0) |
| v1.3.0 | Audit fixes: scheduler lease, OIDC key cache, one RSQL renderer, bounded downloads, shutdown hand-back, pool size, v1 webhook secret, live log publishing, status-bus cancels, backup and rotatekeys images | done — [v1.3.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v1.3.0) |
| v1.4.0 | New console cutover: embedded console UI, workspace import, policy evaluation, `/doc` OpenAPI, workspace state history, policy scope cascades, token-service 503s (covers milestones v1.4.0–v1.6.0) | done — [v1.4.0](https://github.com/aminbenmansour/terrakube-go/releases/tag/v1.4.0) |
| v1.4.1 | CLI run variables: HCL literal validation at creation, decoded string `-var` arguments, typed values in `terrakube-run-variables.tfvars` | done — [v1.4.1](https://github.com/aminbenmansour/terrakube-go/releases/tag/v1.4.1) |

The template flow is complete: `artifacts` (#318), `importCommands` (#322),
Groovy `customScripts` (#311) and approval-step `commands`/`onReject` (#315)
are implemented and covered by executor tests.

## Developing

- `make generate` runs `sqlc generate`. Install the pinned tool once with
  `make tools`.
- `make check` formats, vets and tests.
- `scripts/smoke.sh` exercises the management API against a running server.
- `scripts/tfe-smoke.sh` (or `make tfe-smoke`) exercises discovery, TFE v2
  organizations, workspaces, tags, state versions, configuration versions,
  runs and locking.
- `scripts/executor-e2e.sh` (or `make executor-e2e`) runs a real OpenTofu
  plan/apply/destroy through the executor and checks logs, outputs and state.
- `scripts/provider-acceptance.sh` (or `make provider-acceptance`) creates an
  organization, project, CLI workspace and variable with the upstream
  `terrakube-io/terrakube` provider, reads them back through the API and checks
  that a second plan is empty. CI runs it on Terraform 1.5, 1.9 and 1.13 and
  on OpenTofu; it needs `terraform` (or `TERRAKUBE_ACCEPTANCE_BINARY`) on
  `PATH`.
- `scripts/state-smoke.sh` exercises the state backend against a dedicated
  workspace; see the script header for the required IDs and signing key.
- `scripts/tofu-state-conformance.sh` runs a real OpenTofu HTTP backend
  `init/apply/state pull/destroy` cycle and checks that no `LOCK`/`UNLOCK`
  requests are sent.
- The upstream reference checkout used to verify compatibility lives outside
  this repo; see `docs/compat.md` for the source paths.

## Compatibility notes

- API paths, payload shapes and table names are taken from the upstream
  implementation. See `docs/compat.md` for the verified inventory and
  `docs/limits.md` for the accepted 1.x limits.
- Upstream is Apache-2.0. Code here is written from scratch, but the API and
  schema are derived from upstream; keep attribution when distributing.
