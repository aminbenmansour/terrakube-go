# Kubernetes

`deploy/helm/terrakube` installs the API, executor, registry, and optionally
PostgreSQL, Redis and MinIO. It never creates the application Secret.

## Images

The chart deploys four images: `api`, `executor`, `registry` and `migrate`.
Build them from this repository:

```bash
make docker-build SERVICE=api
make docker-build SERVICE=executor
make docker-build SERVICE=registry
make docker-build SERVICE=migrate
```

The executor image differs from the others: it is Alpine-based and includes
`git`, OpenSSH, Terraform, OpenTofu, a headless JRE and the pinned Apache
Groovy distribution, because it clones configurations, runs them and executes
`GROOVY` custom scripts. The API, registry and migrate images are distroless and
contain only their binary. `TERRAKUBE_EXECUTOR_GROOVY` points the executor at a
different Groovy launcher. Set `TERRAKUBE_TOOLS_REPOSITORY` (and, when it is not
the default branch, `TERRAKUBE_TOOLS_BRANCH`) to clone the extension repository
the built-in Infracost, Snyk, Terrascan and Terratag templates import; without it
their `GROOVY` steps cannot resolve those classes.

The registry service is optional for a single-origin install, where the API
serves `/terraform/modules/v1`, `/terraform/providers/v1` and `/registry/v1`. A
split deployment that routes the upstream `terrakube-registry` host to this
service gets the same protocols plus that host's
`/.well-known/terraform.json` (modules, providers and the CLI login stanza).
Point the module and provider registry hosts at it, and keep
`TERRAKUBE_INTERNAL_TOKEN_SECRET` identical to the API's so archive tickets
validate across both.

Set every repository and tag in your values file. Tagged releases (`v*`) publish
`ghcr.io/aminbenmansour/terrakube-{api,executor,registry,migrate}:<tag>` and
`:latest` for `linux/amd64` and `linux/arm64`, and the chart's `appVersion`
matches the release tag. Override the tag to pin a different build or to use
your own registry.

Published images are signed keyless with cosign and carry SBOM and provenance
attestations, so a deployment can verify what it pulls:

```bash
cosign verify ghcr.io/aminbenmansour/terrakube-api:<version> \
  --certificate-identity-regexp 'https://github.com/aminbenmansour/terrakube-go/.github/workflows/release.yml@refs/tags/v.*' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## Secret

Create the Secret first and reference it with `existingSecret`. It needs at
least:

| Key | Used by |
| --- | --- |
| `TERRAKUBE_DATABASE_URL` | api, executor, registry, migrate |
| `TERRAKUBE_INTERNAL_TOKEN_SECRET` | api, executor (base64url, 32+ bytes) |
| `TERRAKUBE_PAT_SECRET` | api (base64url, 32 bytes) |
| `TERRAKUBE_ENCRYPTION_KEYS`, `TERRAKUBE_ENCRYPTION_ACTIVE_KEY` | secret columns at rest |
| `POSTGRES_PASSWORD` | bundled PostgreSQL |
| `MINIO_ROOT_USER`, `MINIO_ROOT_PASSWORD` | bundled MinIO |
| `TERRAKUBE_STORAGE_S3_ACCESS_KEY_ID`, `TERRAKUBE_STORAGE_S3_SECRET_ACCESS_KEY` | S3 storage |
| `TERRAKUBE_METRICS_TOKEN` | optional `/metrics` |
| `TERRAKUBE_AUTH_TOKEN` | optional development token; omit in production |

`TERRAKUBE_PAT_SECRET` and `TERRAKUBE_INTERNAL_TOKEN_SECRET` are base64url. A
standard-base64 secret can contain `+` or `/` and the API refuses to start.

With the bundled database the URL points at the release's PostgreSQL service:

```
postgres://terrakube:<POSTGRES_PASSWORD>@<fullname>-postgres:5432/terrakube?sslmode=disable
```

`<fullname>` is the release name unless it already contains `terrakube`.

## Install

A tagged release publishes the chart as an OCI artifact, so it installs
without this checkout:

```bash
helm install terrakube oci://ghcr.io/aminbenmansour/charts/terrakube \
  --version 1.1.0 \
  --namespace terrakube --create-namespace \
  -f my-values.yaml
```

Or from the repository:

```bash
helm install terrakube deploy/helm/terrakube \
  --namespace terrakube --create-namespace \
  -f my-values.yaml
```

A minimal values file for a bundled stack with S3 storage:

```yaml
existingSecret: terrakube-secrets
env:
  TERRAKUBE_PUBLIC_URL: https://terrakube.example.com
image:
  api: {repository: registry.example.com/terrakube-api, tag: "1.2.3"}
  executor: {repository: registry.example.com/terrakube-executor, tag: "1.2.3"}
  registry: {repository: registry.example.com/terrakube-registry, tag: "1.2.3"}
  migrate: {repository: registry.example.com/terrakube-migrate, tag: "1.2.3"}
storage:
  type: s3
ingress:
  enabled: true
  hosts:
    - host: terrakube.example.com
      paths:
        - path: /
          pathType: Prefix
```

`TERRAKUBE_PUBLIC_URL` must be reachable from the executor pods: it is the API
address the executor writes into the state backend configuration. Do not use
`localhost` unless the API shares the pod.

`env.TERRAKUBE_IMPORTER_ALLOWED_URL` is the comma-separated allowlist for the
Terraform Cloud workspace importer (default `https://app.terraform.io`).
`env.TERRAKUBE_HOSTNAME` overrides the host used in imported state history
URLs; leaving it empty uses the host of `TERRAKUBE_PUBLIC_URL`.

Set `storage.type: local` only for a single API replica: the volume is
ReadWriteOnce and shared by the API, executor and registry.

`postgres.enabled`, `redis.enabled` and `minio.enabled` can each be turned off
to use an external service. Then `TERRAKUBE_DATABASE_URL`, `TERRAKUBE_REDIS_URL`
and `storage.s3.endpoint` must point at it. The chart never creates those
Services.

Dex is external. Set `dex.enabled`, `dex.issuerURL`, `dex.clientID` and
`dex.audienceValidation`; the chart only passes them to the API.

## Migrations

Every workload runs `terrakube-migrate` in an init container before its main
container starts, after waiting for a bundled PostgreSQL. The migrator is
idempotent and takes a PostgreSQL advisory lock, so the three pods may start at
once.

This replaces a separate migration Job on purpose. A `post-install` hook runs
only after the Deployments are ready, but those Deployments need the schema, so
`helm install --wait` would deadlock. A pre-install hook cannot reach a bundled
PostgreSQL that does not exist yet. The init container also re-runs on every
upgrade, including rollouts triggered by a values change.

## Upgrade

```bash
helm upgrade terrakube deploy/helm/terrakube -n terrakube -f my-values.yaml
```

The new pods migrate before serving. Migrations are append-only and additive;
the `v0.5.0` → current path is covered by `TestUpgradeFromV050`, which replays
the old set, seeds a populated database and applies the current set. Keep
`api.replicaCount` at 1 while using local storage; S3 allows more replicas.
With S3, multiple API and executor replicas are safe: job claims, context
writes and run-trigger graph edits are serialized with Postgres advisory locks.
See [upgrading.md](upgrading.md) for the supported client versions, the
v0.5.0 → 1.0.0 path and what 1.x compatibility promises.

## Backup and restore

`scripts/backup.sh` writes a custom-format `pg_dump`, syncs object storage and
records row and object counts plus checksums. `scripts/restore.sh` restores
both and fails when the counts do not match the backup.

```bash
export TERRAKUBE_DATABASE_URL='postgres://...'
export TERRAKUBE_STORAGE_TYPE=s3
export TERRAKUBE_STORAGE_S3_BUCKET=terrakube
export TERRAKUBE_STORAGE_S3_ENDPOINT=http://minio:9000
export AWS_ACCESS_KEY_ID=... AWS_SECRET_ACCESS_KEY=...

./scripts/backup.sh /backups/$(date -u +%Y%m%dT%H%M%SZ)
./scripts/restore.sh /backups/2026-01-01T00:00:00Z --force
```

The scripts need `pg_dump`/`pg_restore`/`psql` and, for S3, the `aws` CLI. Run
them from an image or host that has those tools. `scripts/backup.sh` verifies
the dump is readable and the checksums match before it reports success.
`restore.sh` refuses to run without `--force`.

`terrakube-backup` (see [backup.md](backup.md)) is the portable alternative:
a versioned JSON archive of the management tables and objects, which can be
imported into a fresh instance with a different keyring when secrets are
redacted.

The chart does not schedule backups; run the scripts from a CronJob or your
backup system.

## Uninstall

```bash
helm uninstall terrakube -n terrakube
```

PersistentVolumeClaims are kept. Delete them explicitly when the data is no
longer needed.

## Verified

The chart was installed on kind (Kubernetes 1.37) with the bundled PostgreSQL,
Redis and MinIO, and passed `scripts/smoke.sh` and `scripts/executor-e2e.sh`
(a real OpenTofu plan, apply, output, destroy) through a port-forward. The
backup drill created a marker organization, backed up, deleted it, restored,
and read the organization and its encrypted variable back through the API.
