# Upgrading and version support

## Support matrix

| Client | What is tested | Notes |
| --- | --- | --- |
| Terraform CLI | 1.5.7, 1.9.8, 1.13.5 | `cloud` block, remote backend, `terraform login`. The API speaks the TFE v2 contract those releases use; older releases are untested, not blocked. |
| OpenTofu CLI | 1.13.9 | Same protocol as Terraform and the same provider via its explicit `registry.terraform.io` address; `scripts/tofu-state-conformance.sh` and `scripts/executor-e2e.sh` drive it. |
| Upstream UI | a build of `terrakube/ui`; REST/GraphQL surface audited at `c460c84` (2026-11-19) | Built with `yarn build` and served from `TERRAKUBE_UI_DIR`; the GraphQL operations are captured in `docs/upstream/ui-operations.md`. |
| Console | `terrakube-ui`, embedded in published API images at `/ui` | Built with `bun run build`; falls back to an upstream build when `TERRAKUBE_UI_DIR` points at one. |
| Terrakube provider | `terrakube-io/terrakube` 0.35.1 | `scripts/provider-acceptance.sh` creates an organization, project, CLI workspace and variable with it, and CI runs the script on the three Terraform releases above. |
| PostgreSQL | 16 | What CI runs and what the Helm chart deploys. |
| Redis | 7 | The queue and live log fan-out. |

Container images are published for `linux/amd64` and `linux/arm64`. The
executor image bundles Terraform and OpenTofu at build time. A workspace's
`terraform_version` is resolved against the release index and the matching
release is installed under `TERRAKUBE_EXECUTOR_VERSION_DIR`, so one executor
image serves several versions; a CLI already on `PATH` that satisfies the
constraint is used without downloading. Set `TERRAKUBE_TERRAFORM_RELEASES_URL`
and `TERRAKUBE_TOFU_RELEASES_URL` when the executor cannot reach the public
indexes.

## Versioning

Releases are semantic versions tagged `vX.Y.Z`.

- **Major**: may break the HTTP surface, the database layout or the chart's
  values. 1.0.0 is the first release with this promise.
- **Minor**: additive. New endpoints, attributes, relationships, configuration
  and chart options. No endpoint, attribute, status code, media type or
  environment variable is removed, renamed or given a different meaning.
- **Patch**: fixes only.

Within 1.x, the following are stable and may only gain additive changes:
`/api/v1` (JSON:API), `/remote/tfe/v2`, `/tfstate/v1`, `/tfoutput/v1`,
`/graphql/api/v1` and `/subscriptions`, `/terraform/modules/v1`,
`/terraform/providers/v1`, `/registry/v1`, `/webhook/v1` and `/webhook/v2`,
`/pat/v1`, `/access-token/v1`, `/oauth` and discovery at
`/.well-known/terraform.json`. Additive fields are expected: clients must
ignore attributes they do not know, as the upstream UI does.

A deprecation is announced in the release notes one minor release before its
removal, and removal happens only in a major release. Migrations are
append-only: an upgrade never rewrites an applied migration, and a downgrade
is not supported (restore the backup taken before the upgrade instead).

A security default may tighten within a minor release (the 1.0 default rate
limit is an example); it is called out in the release notes with the setting
that restores the previous behavior.

## Upgrade from v1.4.0

v1.4.0 → v1.4.1 adds no migration, configuration or endpoint. CLI runs now
reject malformed run variable HCL literals with `400` at creation, string
literals are decoded for the executor's `-var` arguments, and structured
values are written to `terrakube-run-variables.tfvars` (`0600`, excluded from
artifacts) and passed with `-var-file` on plan, destroy and fresh apply.

## Upgrade from v1.3.0

v1.3.0 → v1.4.0 adds one migration (`0031_policy_scope_cascade.sql`) and ships
the console UI inside the API image at `/ui` (`TERRAKUBE_UI_DIR=/ui` is set in
the image). The migration runs automatically and adds `ON DELETE CASCADE` to
policy attachment and exemption scope foreign keys without rewriting data.

- The API image is larger because it embeds the console build. A deployment
  that wants the upstream UI can build it and point `TERRAKUBE_UI_DIR` at that
  directory; the compose `ui` profile was removed.
- `TERRAKUBE_HOSTNAME` (alias `TerrakubeHostname`) overrides the host used in
  imported state history URLs; empty keeps the host of
  `TERRAKUBE_PUBLIC_URL`.
- `TERRAKUBE_IMPORTER_ALLOWED_URL` (alias `ImporterAllowedUrl`) is the
  comma-separated allowlist for `/importer/tfcloud` (default
  `https://app.terraform.io`).
- New endpoints `/doc`, `/policy/v1` and `/importer/tfcloud` use the normal API
  authentication; PAT and team-token endpoints answer 503 when
  `TERRAKUBE_PAT_SECRET` is not configured.

## Upgrade from v1.0.0

v1.0.0 → v1.1.0 adds no migration, endpoint or attribute. Both are optional:

- Set `TERRAKUBE_EXECUTOR_AGENT_ID` when running an executor as a self-hosted
  agent; it then takes only the jobs of the workspace's linked agent. The
  agent's `url` is stored but not dialled, and access to Redis is access to
  every agent's jobs (see `docs/limits.md`).
- Set `TERRAKUBE_TERRAFORM_RELEASES_URL` / `TERRAKUBE_TOFU_RELEASES_URL` to
  mirror the release indexes when the executor has no internet access; without
  them the public indexes are used and an unreachable index falls back to the
  CLI on `PATH`.

## Upgrade from v0.5.0

v0.5.0 → v1.0.0 adds two migrations (`0043_job_approval_team`,
`0044_job_plan_artifacts`) and one service (`registry`). The same steps upgrade
v0.6.0 and v0.7.0.

1. **Back up.** Take a database dump and object-storage snapshot and check they
   are readable:

   ```bash
   ./scripts/backup.sh /backups/$(date -u +%Y%m%dT%H%M%SZ)
   ```

   `terrakube-backup` (see [backup.md](backup.md)) is the portable alternative.

2. **Pull the images.** The executor image grew: it now carries a headless JRE
   and the pinned Apache Groovy distribution, so plan for the larger pull. All
   four images are multi-arch:

   ```bash
   docker pull ghcr.io/aminbenmansour/terrakube-api:v1.0.0
   docker pull ghcr.io/aminbenmansour/terrakube-executor:v1.0.0
   docker pull ghcr.io/aminbenmansour/terrakube-registry:v1.0.0
   docker pull ghcr.io/aminbenmansour/terrakube-migrate:v1.0.0
   ```

3. **Upgrade the chart.** The migrate job applies `0043` and `0044` before the
   new pods serve. If the release adds the `registry` deployment, give it the
   same `TERRAKUBE_INTERNAL_TOKEN_SECRET` as the API so archive tickets validate
   across both; a single-origin install can leave it disabled and keep serving
   the registry protocols from the API.

   ```bash
   helm upgrade terrakube oci://ghcr.io/aminbenmansour/charts/terrakube \
     --version 1.0.0 --namespace terrakube -f my-values.yaml
   ```

4. **Expect the new default rate limit.** 1.0 turns on 200 requests per second
   per caller with a burst of 400, keyed by bearer token (or host). A large
   automation fan-out may now see `429` with `Retry-After`; raise
   `TERRAKUBE_RATE_LIMIT`/`TERRAKUBE_RATE_BURST` for that install, or set the
   rate to `0` to disable it.

5. **Verify.** `curl -fsS https://<host>/healthz`, then
   `./scripts/smoke.sh`, `./scripts/tfe-smoke.sh` and
   `./scripts/state-smoke.sh` against the upgraded host.

Keep `api.replicaCount` at 1 with local storage; with S3, multiple API and
executor replicas are safe because job claims, context writes and run-trigger
graph edits are serialized with Postgres advisory locks. See
[helm.md](helm.md) for the rest of the chart, backup and restore.
