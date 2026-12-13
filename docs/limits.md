# Accepted limits in 1.x

This is the audit behind the 1.0.0 compatibility claim, updated as later 1.x
releases close limits. Every `shortcut:` in
the code and every divergence recorded in `docs/compat.md` is either closed or
listed here with why it is acceptable and what would reopen it. Anything not
here is expected to match upstream for a supported client.

## API shape

- **The organization resource carries no `relationships` member.** Elide emits
  sixteen (projects, modules, teams, …); every other resource here emits the
  relationships it models. No shipped client reads the organization's: the UI
  reads the organization list from attributes and its screens from GraphQL,
  and `include=` covers the workspace graph. Reopen if a REST client needs
  organization includes.
- **RSQL support is per collection, not the full grammar.** The organization,
  project, tag and workspace lists filter and sort in SQL over the attributes
  named in `docs/compat.md`; other collections keep their own in-memory list.
  A filter naming an attribute or operator we do not model is dropped whole, so
  it widens the result rather than hiding rows.
- **`include=` and relationship writes cover the workspace graph only**
  (`variable`, `job`, `schedule`, `organization`, `project`, `reference`,
  `vcs`, `ssh`, `agent`).
- **`POST /operations`** supports atomic `add` and `update` for workspaces. An
  unsupported `op` answers `400` where upstream silently no-ops it, and a
  failure returns one JSON:API error object where upstream returns per-op
  results.
- **An unknown attribute in a `PATCH` is ignored** on the resources where Elide
  answers `404 Unknown attribute`; the rest of the update still applies.
- **Error objects carry `status` and `title`** in addition to upstream's
  `detail`, and `organization` accepts paging where upstream answers `400
  Cannot paginate organization`. Both are additive.
- **A run variable's HCL literal is not parsed at creation.** It is forwarded
  to Terraform, whose error fails the run; upstream rejects it with `400`.

## Resource fields

- **`module.github_app_token_id` is omitted.** There is no GitHub App credential
  table; nothing in the UI or the registry reads the column.
- **A notification configuration's `workspace` relationship is `null`**, where
  upstream emits `data:null` plus empty `triggers`/`templates`/`policySet`
  arrays.
- **Duplicate `access.name` in one workspace answers `409`**; upstream's unique
  constraint surfaces as `500`.

## Authentication

- **`TERRAKUBE_AUTH_TOKEN` bypasses per-user permissions.** It is a development
  convenience; PATs, team tokens and Dex drive the same permission checks as
  upstream.

## Executor and VCS

- **A failed approval wake-up leaves the run waiting** until it is requeued.
  There is no reconciler to requeue it; the approval itself is durable.
- **Cost estimation is not implemented.**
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
- **The pull-request comment path filter reads the first 100 changed files**, so
  a path filter over a very large pull request can miss a match.
- **Azure DevOps webhooks use `targetRefName`** and do not fall back to a REST
  read when a delivery omits it, so the base-branch filter may skip such a
  delivery.
- **GitLab project lookup does not follow a rename.** The API resolves the
  workspace's path directly, then pages the membership list and matches
  `path_with_namespace`, as upstream does; a renamed project is found again
  once the workspace source URL names the new path.

## Security

- **SSRF checks resolve the host and then connect**, rather than pinning the
  resolved address in the dialer. A same-millisecond DNS-rebinding race is
  therefore open on VCS endpoints and notification destinations; pin the IP in
  the dialer if that becomes a requirement.
- **Bitbucket Server is told apart from Cloud by `/rest/api/1.0` in `apiUrl`**;
  a Server URL without that path is read as Cloud. Webhook registration is
  Cloud-only.

## Operations

- **Single-writer background work.** One API replica runs schedules, run-trigger
  dispatch and the retention sweep (Postgres advisory lock; the others retry).
  Execution scales horizontally; these three do not. Context writes and
  run-trigger graph edits are serialized across replicas.
- **Run-trigger events are pruned after 90 days**, matching upstream's default
  and not configurable here. The lookback is the database, not Quartz's job
  store.
- **Quartz calendar extensions (`L`, `W`, `#`) and month/weekday names are not
  supported**; such a schedule is skipped rather than guessed.
- **The module refresher uses the local `git` client with no credentials**, so
  private module repositories need a credential helper until VCS provider
  support lands.
- **Module archives are built in the API process** and the inspector reads them
  from object storage per request rather than through upstream's Redis cache.
  A concurrent replica may insert the same module version; the next tick
  recomputes the latest version.

## Upgrade

- Supported upgrade path for 1.0.0 is **v0.5.0 → v1.0.0**; migrations are
  append-only and the chart carries the data across. See `docs/helm.md`.
