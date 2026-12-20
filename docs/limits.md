# Accepted limits in 1.x

This is the audit behind the 1.0.0 compatibility claim, updated as later 1.x
releases close limits. Every `shortcut:` in
the code and every divergence recorded in `docs/compat.md` is either closed or
listed here with why it is acceptable and what would reopen it. Anything not
here is expected to match upstream for a supported client.

## API shape

- **RSQL support is per collection, not the full grammar.** The organization,
  project, tag and workspace lists filter and sort in SQL over the attributes
  named in `docs/compat.md`; other collections keep their own in-memory list.
  A filter naming an attribute or operator we do not model is dropped whole, so
  it widens the result rather than hiding rows.
- **`include=` covers the relationships the UI reads** (workspace, run trigger,
  provider, module, job, policy, VCS and organization examples in
  `docs/compat.md`); other relationship names are ignored rather than failing.
  Relationship writes exist only for the workspace's `project`, `vcs`, `ssh`
  and `agent`.
- **`POST /operations`** supports atomic `add`/`update`/`remove` for workspaces
  and workspace webhooks/events; other resource hrefs answer `400 Unsupported
  href` inside upstream's per-operation failure array where upstream would
  apply them to any Elide resource. A failed multi-operation batch rolls back
  webhooks it created; workspace rows written before the failing operation are
  not rolled back.
- **An unknown attribute in a create or PATCH is ignored on resources other
  than workspace/project access, templates, notification configurations and
  triggers, organizations, projects, tags, workspace tags, workspaces,
  variables, global variables, schedules, teams, actions, collections, items,
  references, run triggers, SSH keys, agents, VCS providers, webhooks, webhook
  events, jobs, policy sets, attachments, parameters and exemptions, modules
  and module versions, providers, versions and implementations, and federated
  credentials and claims**; upstream answers `404 Unknown attribute`.
- **Error objects carry `status` and `title`** in addition to upstream's
  `detail`, and `organization` accepts paging where upstream answers `400
  Cannot paginate organization`. Both are additive.
- **`/proxy/v1` request bodies are capped at the shared 8 MiB API body limit**
  and permission denials use the JSON:API error body. Upstream has no
  proxy-specific body cap and its Spring Security denial body differs. Reopen
  if callers need larger proxied payloads.
- **`/migrate/v1` permission denials use the JSON:API error body**, where
  upstream's Spring Security body differs. A null history output is skipped
  instead of raising upstream's null-pointer failure, and S3 migration copies
  every listed page while upstream copies only the first. The successful and
  failed migration responses use upstream's exact plain JSON bodies.

## Resource fields

- **Duplicate `access.name` in one workspace answers `409`**; upstream's unique
  constraint surfaces as `500`.

## Authentication

- **`TERRAKUBE_AUTH_TOKEN` bypasses per-user permissions.** It is a development
  convenience; PATs, team tokens and Dex drive the same permission checks as
  upstream.

## Executor and VCS

- **Azure DevOps managed identity (`AZURE_SP_MI`) is not implemented.** VCS
  discovery answers `422` and the executor uses a stored access token when
  present for workspace clones and module refresh; configure `AZURE_DEVOPS`
  with a PAT or OAuth token instead.
- **Dynamic credentials are minted by the executor, not the API dispatcher.**
  Upstream mints the workload identity JWT during job scheduling and ships the
  credential files' contents to the executor; here the executor mints it from
  `TERRAKUBE_DYNAMIC_CREDENTIAL_PRIVATE_KEY_PATH` after environment
  resolution. The variables, files, claims and Vault login behaviour match;
  the executor needs the private key, the API only the public key, and a
  Vault rejection fails the run during preparation instead of at dispatch.
  Reopen if credentials must never reach the executor host.
- **A self-hosted agent pulls jobs from Redis; its `url` is not dialled.**
  Upstream POSTs the job to `agent.url`. Here the agent runs the executor with
  `TERRAKUBE_EXECUTOR_AGENT_ID` and consumes `terrakube:jobs:agent:<id>`, so
  `url` is stored and served but unused. The agent ID is the only credential:
  treat access to Redis as access to every agent's jobs. Reopen if agents must
  live outside the queue's network.
- **The executor prefers the CLI on `PATH` when it satisfies the workspace's
  `terraform_version`**, and only installs the requested release when it does
  not. A binary that cannot answer `version -json` (a wrapper) is used as-is
  rather than replaced, so such a workspace keeps whatever the wrapper runs.
  The download needs the release index and archive URLs to be reachable from
  the executor.
- **GitLab project lookup does not follow a rename.** The API resolves the
  workspace's path directly, then pages the membership list and matches
  `path_with_namespace`, as upstream does; a renamed project is found again
  once the workspace source URL names the new path.

## Operations

- **Single-writer background work.** One API replica runs schedules, run-trigger
  dispatch, the retention sweep and the VCS OAuth refresh sweep (Postgres
  advisory lock; the others retry). Execution scales horizontally; these do
  not. Context writes and run-trigger graph edits are serialized across
  replicas.
- **Run-trigger events are pruned after 90 days**, matching upstream's default
  and not configurable here. The lookback is the database, not Quartz's job
  store.
- **Quartz calendar extensions (`L`, `W`, `#`) and month/weekday names are not
  supported**; such a schedule is skipped rather than guessed.
- **Module archives are built in the API process** and the inspector reads them
  from object storage per request rather than through upstream's Redis cache.

## Upgrade

- Supported upgrade path for 1.0.0 is **v0.5.0 → v1.0.0**; migrations are
  append-only and the chart carries the data across. See `docs/helm.md`.
