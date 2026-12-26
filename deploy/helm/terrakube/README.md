# Terrakube Go Helm chart

Deploys Terrakube Go: the Terrakube-compatible API with the embedded web
console, optional executor and private module/provider registry, plus optional
PostgreSQL, Redis and MinIO dependencies. The chart never creates the
application Secret; reference an existing one with `existingSecret`.

## Requirements

- Kubernetes 1.27 or newer (tested templates target 1.32)
- Helm 3.22 or newer
- An existing Secret with the application configuration and encryption keys
  (see [Secret](#secret) and [docs/helm.md](../../../docs/helm.md))

## Install

Tagged releases publish the chart as an OCI artifact:

```bash
helm install terrakube oci://ghcr.io/aminbenmansour/charts/terrakube \
  --version 1.4.3 \
  --namespace terrakube --create-namespace \
  -f my-values.yaml
```

Or from a checkout:

```bash
helm install terrakube deploy/helm/terrakube \
  --namespace terrakube --create-namespace \
  -f my-values.yaml
```

Minimal `my-values.yaml` for the bundled stack:

```yaml
existingSecret: terrakube-secrets
env:
  TERRAKUBE_PUBLIC_URL: https://terrakube.example.com
ingress:
  enabled: true
  hosts:
    - host: terrakube.example.com
      paths:
        - path: /
          pathType: Prefix
```

The API serves the console at the same origin. `TERRAKUBE_PUBLIC_URL` must be
reachable from executor pods; it is written into workspace state backend
configuration. Do not set it to `localhost` unless the executor shares the API
pod.

## Components

| Component | Default | Workload | Image value |
| --- | --- | --- | --- |
| API (and embedded console) | always on | Service + Deployment | `image.api.repository` / `image.api.tag` |
| Executor | on | Service + Deployment | `image.executor.*` |
| Registry | on | Service + Deployment | `image.registry.*` |
| Migrate | always on | Init container of every Terrakube workload | `image.migrate.*` |
| Backup | off | Optional CronJob | `image.backup.*` |
| Rotate keys | off | Manual one-shot Job | `image.rotatekeys.*` |

All six binaries share the release `appVersion` as their default image tag.
Override any component's repository or tag independently. Dependency images
are pinned in `values.yaml` (`postgres.image`, `redis.image`, `minio.image`,
`minio.bucketInitImage`).

### Environment configuration

`env` holds the non-secret environment shared by the API, executor and
registry containers. Every key in the map is rendered, so chart updates do not
need a new hard-coded field for each setting; for example
`env.TERRAKUBE_MODULE_REFRESH_INTERVAL` is honoured. `api.env`, `executor.env`
and `registry.env` add variables for one workload or override a shared key in
that workload's main container. Values are rendered as strings.

Secrets and any value you do not want stored in Helm values belong in
`existingSecret`, which every workload and the migrate init container load with
`envFrom`.

```yaml
env:
  TERRAKUBE_LOG_LEVEL: info
api:
  env:
    TERRAKUBE_RATE_LIMIT: "100"
    TERRAKUBE_RATE_BURST: "200"
    TERRAKUBE_STATE_MAX_SIZE_BYTES: "524288000"
executor:
  env:
    TERRAKUBE_EXECUTOR_JOB_TIMEOUT: 1h
```

The API binary reads environment variables only (it has no CLI flags). Common
API-specific settings for `api.env` include:

| Variable | Purpose |
| --- | --- |
| `TERRAKUBE_RATE_LIMIT`, `TERRAKUBE_RATE_BURST` | Per-caller request rate and burst; `0` disables the limit |
| `TERRAKUBE_STATE_MAX_SIZE_BYTES` | Maximum state size in bytes |
| `TERRAKUBE_ADMIN_GROUP` | Identity group or email granted instance-owner access |
| `TERRAKUBE_LOGS_REDIS_MAX_LEN` | Cap on a job's live log Redis stream |
| `TERRAKUBE_LOGS_APPEND_MAX_BYTES`, `TERRAKUBE_LOGS_APPEND_LINE_MAX_BYTES` | Log batch and line limits |
| `TERRAKUBE_VCS_ALLOW_LOCAL` | Permit loopback/link-local VCS URLs |
| `TERRAKUBE_RUN_TRIGGER_DISPATCH_ENABLED` | Enable downstream run dispatch |
| `TERRAKUBE_WEBHOOK_PR_BASE_BRANCH_FILTER`, `TERRAKUBE_WEBHOOK_V1_DISABLED` | Webhook routing and v1 cutover controls |
| `TERRAKUBE_TERRAFORM_LOGIN_DEFAULT_DAYS`, `TERRAKUBE_TERRAFORM_LOGIN_MAX_DAYS` | CLI login token lifetime bounds |
| `TERRAKUBE_TERRAFORM_RELEASES_URL`, `TERRAKUBE_TOFU_RELEASES_URL`, `TERRAKUBE_RELEASES_CACHE_TTL` | Release index sources and cache lifetime |
| `TERRAKUBE_OTLP_ENDPOINT`, `TERRAKUBE_CORS_ORIGINS`, `TERRAKUBE_HOSTNAME`, `TERRAKUBE_IMPORTER_ALLOWED_URL` | Telemetry, browser, importer and state-history host settings (also available in shared `env`) |

The full environment list lives in
[`internal/config/config.go`](../../../internal/config/config.go); values
drawn from the Secret (encryption keys, PAT and internal token secrets, metrics
token, webhook v1 secret) stay out of Helm values.

### API and console

The API is always deployed and is the ingress backend. The console build is
baked into the API image at `/ui` and served on the same origin: no separate UI
Deployment or cross-origin session setup exists.

### Executor and registry toggles

`executor.enabled=false` removes the executor Service and Deployment when jobs
run outside the cluster. `registry.enabled=false` removes the standalone
registry when module and provider traffic uses the API's single-origin
`/terraform/modules/v1`, `/terraform/providers/v1` and `/registry/v1` routes.
Keep both enabled by default for split module/provider hostnames.

### Migrations

Every API, executor and registry pod runs `terrakube-migrate` as an init
container after waiting for a bundled PostgreSQL. The migrator is idempotent
and takes a PostgreSQL advisory lock, so concurrent pods and rolling upgrades
are safe. Backup and rotatekeys Jobs wait for PostgreSQL but do not migrate; run
them against an already migrated installation. Migrations are append-only, see
[docs/helm.md](../../../docs/helm.md#migrations).

### Backup CronJob

Set `backup.enabled=true` to run `terrakube-backup export` on a schedule. The
archive is written to `/backup/terrakube-backup.json` in a retained volume:

```yaml
backup:
  enabled: true
  schedule: "0 2 * * *"
  redactSecrets: false
  persistence:
    size: 10Gi
    storageClass: ""
```

When `backup.existingClaim` is set, that claim is mounted instead and no chart
PVC is created. The chart-managed PVC carries
`helm.sh/resource-policy: keep`, so `helm uninstall` does not delete it.

The JSON archive moves management resources (organizations, projects,
workspaces, variables, teams, templates, VCS connections, keys and access
rules). It is not a full disaster-recovery snapshot: states and other object
storage objects, runs, history, modules, providers and policies are not
exported. Use `scripts/backup.sh` from an external job or backup system for
physical PostgreSQL and object-storage snapshots.

The CronJob writes the fixed path above and every run overwrites the previous
archive. Copy it off the volume between runs (or use a snapshot/backup agent on
the PVC). With `backup.redactSecrets=true`, secret columns are blanked, making
the archive portable to another keyring; variable values are blanked too.
See [docs/backup.md](../../../docs/backup.md) for the archive format and
import rules.

### Manual key rotation

`rotatekeys.enabled` renders a one-shot Job (`<fullname>-rotatekeys`, with no
Helm hook annotations). Leave it disabled for normal installs. Rotation is
deliberate: add the new key to `TERRAKUBE_ENCRYPTION_KEYS` and point
`TERRAKUBE_ENCRYPTION_ACTIVE_KEY` at it in the application Secret first, while
keeping all old keys available. Then run the dry-run:

```bash
helm upgrade terrakube oci://ghcr.io/aminbenmansour/charts/terrakube \
  --version 1.4.3 -n terrakube -f my-values.yaml \
  --set rotatekeys.enabled=true --set rotatekeys.dryRun=true
kubectl -n terrakube wait --for=condition=complete job/terrakube-rotatekeys --timeout=10m
kubectl -n terrakube logs job/terrakube-rotatekeys
```

The dry-run reports `current`, `old_keys` and `plaintext` counts per secret
column without writing. When the report is understood, delete the dry-run Job
(its spec is immutable) and run the writer:

```bash
kubectl -n terrakube delete job terrakube-rotatekeys
helm upgrade terrakube oci://ghcr.io/aminbenmansour/charts/terrakube \
  --version 1.4.3 -n terrakube -f my-values.yaml \
  --set rotatekeys.enabled=true --set rotatekeys.dryRun=false
kubectl -n terrakube wait --for=condition=complete job/terrakube-rotatekeys --timeout=30m
kubectl -n terrakube logs job/terrakube-rotatekeys
```

The writer verifies that no values remain under old keys or in plaintext
before succeeding. Keep old keys in the Secret until verification passes, then
remove the Job and disable the template:

```bash
kubectl -n terrakube delete job terrakube-rotatekeys
helm upgrade terrakube oci://ghcr.io/aminbenmansour/charts/terrakube \
  --version 1.4.3 -n terrakube -f my-values.yaml \
  --set rotatekeys.enabled=false
```

`<fullname>` is the release name unless it already contains `terrakube`.

## Secret

Create the Secret before installing and set `existingSecret`. It must contain
at least:

| Key | Used by |
| --- | --- |
| `TERRAKUBE_DATABASE_URL` | api, executor, registry, migrate, backup, rotatekeys |
| `TERRAKUBE_INTERNAL_TOKEN_SECRET` | api, executor |
| `TERRAKUBE_PAT_SECRET` | api |
| `TERRAKUBE_ENCRYPTION_KEYS`, `TERRAKUBE_ENCRYPTION_ACTIVE_KEY` | secret columns at rest |
| `POSTGRES_PASSWORD` | bundled PostgreSQL |
| `MINIO_ROOT_USER`, `MINIO_ROOT_PASSWORD` | bundled MinIO |
| `TERRAKUBE_STORAGE_S3_ACCESS_KEY_ID`, `TERRAKUBE_STORAGE_S3_SECRET_ACCESS_KEY` | S3 storage |
| `TERRAKUBE_METRICS_TOKEN` | optional `/metrics` |

`TERRAKUBE_PAT_SECRET` and `TERRAKUBE_INTERNAL_TOKEN_SECRET` are base64url
(32+ bytes). Do not put `TERRAKUBE_AUTH_TOKEN` in production. See
[docs/helm.md](../../../docs/helm.md#secret) for the bundled database URL,
Dex settings and `TERRAKUBE_LOG_LEVEL` options.

## Key values

| Value | Default | Description |
| --- | --- | --- |
| `existingSecret` | `""` (required) | Secret with application config and keys |
| `env.TERRAKUBE_PUBLIC_URL` | `http://terrakube.example.com` | Externally reachable API URL |
| `env`, `api.env`, `executor.env`, `registry.env` | `{}` | Shared and per-component non-secret environment overrides |
| `executor.enabled` | `true` | Deploy the executor Service and Deployment |
| `registry.enabled` | `true` | Deploy the standalone registry |
| `storage.type` | `s3` | `s3` (default, supports replica scaling) or `local` |
| `postgres.enabled` / `redis.enabled` / `minio.enabled` | `true` | Deploy bundled dependencies |
| `dex.enabled` | `false` | Configure external Dex token validation |
| `ingress.enabled` | `false` | Create an Ingress for the API (and console) |
| `backup.enabled` | `false` | Render the backup CronJob and managed PVC |
| `rotatekeys.enabled` | `false` | Render the manual rotatekeys Job |

Per-component `replicaCount`, `resources`, `nodeSelector`, `tolerations`,
`affinity` and Service settings are in [values.yaml](values.yaml). With
`storage.type=local`, the API, executor and registry share a ReadWriteOnce PVC;
keep API at one replica and use S3 for multi-replica installs. With
`postgres.enabled=false`, `redis.enabled=false` or `minio.enabled=false`, point
`TERRAKUBE_DATABASE_URL`, `TERRAKUBE_REDIS_URL` and
`storage.s3.endpoint` at externally managed services.

## Verification and signing

Published images and the chart are signed keyless with cosign:

```bash
cosign verify ghcr.io/aminbenmansour/terrakube-api:1.4.3 \
  --certificate-identity-regexp 'https://github.com/aminbenmansour/terrakube-go/.github/workflows/release.yml@refs/tags/v.*' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com

cosign verify ghcr.io/aminbenmansour/charts/terrakube:1.4.3 \
  --certificate-identity-regexp 'https://github.com/aminbenmansour/terrakube-go/.github/workflows/release.yml@refs/tags/v.*' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

Each GitHub release attaches the packaged `terrakube-<version>.tgz` and its
`.sha256` checksum alongside the SBOM.

## Development checks

The chart has helm-unittest suites under [tests](tests). With the plugin and
kubeconform installed:

```bash
./scripts/helm-check.sh deploy/helm/terrakube
```

CI runs lint, unit tests and schema validation on every push.

## License

Apache-2.0. The API and schema are derived from upstream Terrakube; see
[LICENSE](LICENSE) and [docs/helm.md](../../../docs/helm.md).
