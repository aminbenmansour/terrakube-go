# Compatibility contract

Terrakube Go is a rewrite, but not a redesign. Every surface below was verified
against the upstream Java implementation (`terrakube-io/terrakube`, `main` on
2026-11-14). When in doubt, upstream behaviour wins.

## Discovery

`GET /.well-known/terraform.json` — implemented by
`api/.../plugin/state/WellKnownWebServiceImpl.java`.

```json
{
  "login.v1": { "client": "...", "grant_types": ["authz_code"], "authz": "...", "token": "...", "ports": [10000, 10001] },
  "state.v2": "/remote/state/v2/",
  "tfe.v2": "/remote/tfe/v2/",
  "tfe.v2.1": "/remote/tfe/v2/"
}
```

Notes:

- `login.v1` comes from Dex unless the optional OAuth broker is enabled.
- Upstream advertises `state.v2` at `/remote/state/v2/` but the state handler is
  mounted at `/tfstate/v1` (`TerraformStateController`). The executor generates
  a `backend "http"` override pointing at
  `/tfstate/v1/organization/{orgId}/workspace/{wsId}/backend/terraform.tfstate`;
  the discovery `state.v2` entry is not the path the CLI uses. We mirror the
  discovery document byte-for-byte and serve state under `/tfstate/v1`.
- The separate registry service (`cmd/registry`) serves upstream's registry
  discovery document instead: only `modules.v1`, `providers.v1` and `login.v1`.

## TFE API — `/remote/tfe/v2/`

Source: `api/.../plugin/state/RemoteTfeController.java`. All responses use
`application/vnd.api+json`.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/ping` | Health probe used by the CLI |
| GET | `/organizations/{org}` | Organization lookup by name |
| GET | `/organizations/{org}/entitlement-set` | Feature entitlement stub |
| GET | `/organizations/{org}/capacity` | Organization capacity |
| GET | `/organizations/{org}/workspaces` | List workspaces (filters, tags) |
| POST | `/organizations/{org}/workspaces` | Create a workspace (implicit creation) |
| GET | `/organizations/{org}/workspaces/{ws}` | Workspace by name |
| PATCH | `/workspaces/{id}` | Update workspace |
| POST | `/organizations/{org}/projects` | Search projects by name (needed on create) |
| GET | `/workspaces/{id}/tag-bindings` | List tag bindings |
| PATCH | `/workspaces/{id}/tag-bindings` | Set tag bindings |
| GET | `/workspaces/{id}/relationships/remote-state-consumers` | Workspaces allowed to read this state |
| POST | `/workspaces/{id}/relationships/tags` | Replace workspace tags |
| POST | `/workspaces/{id}/actions/lock` | Lock workspace |
| POST | `/workspaces/{id}/actions/unlock` | Unlock workspace |
| POST | `/workspaces/{id}/state-versions` | Create state version |
| GET | `/state-versions/{id}` | Read state version |
| GET | `/workspaces/{id}/current-state-version` | Current state version |
| GET | `/workspaces/{id}/current-state-version-outputs` | Outputs |
| GET | `/state-version-outputs/{id}` | One output, by the listed id |
| POST | `/workspaces/{id}/configuration-versions` | Create configuration upload |
| GET | `/configuration-versions/{id}` | Configuration status |
| PUT | `/configuration-versions/{id}` | Upload configuration tarball |
| GET | `/configuration-versions/{id}/terraformContent.tar.gz` | Download configuration |
| POST | `/runs` | Create run |
| GET | `/workspaces/{id}/runs` | List workspace runs |
| GET | `/organizations/{org}/runs/queue` | Organization run queue |
| GET | `/runs/{id}` | Read run |
| GET | `/runs/{id}/run-events` | Run event stream |
| POST | `/runs/{id}/actions/apply` | Approve/apply |
| POST | `/runs/{id}/actions/discard` | Discard |
| GET | `/runs/{id}/policy-checks` | Policy checks |
| GET | `/policy-checks/{id}` | Policy check |
| GET | `/policy-checks/{id}/output` | Policy output |
| POST | `/policy-checks/{id}/actions/override` | Override policy |
| GET | `/plans/{id}` | Plan status/log reference |
| GET | `/applies/{id}` | Apply status/log reference |
| GET | `/plans/logs/{a}/{b}` | Plan log |
| GET | `/applies/logs/{a}/{b}` | Apply log |

Implemented in M3: `ping`, organization lookup, entitlement-set, capacity,
workspace list/get/create/update, workspace lock/unlock, project list/create,
workspace tag bindings, state versions, configuration versions, the run
lifecycle (including step creation, apply/discard and plan/apply log
capabilities), executor-driven plan/apply, policy-check reads and output, and
the policy override action; `run-events` stays an empty list as upstream does,
and live logs are served by `/tfoutput/v1`.

Tag bindings use `GET`/`PATCH /workspaces/{id}/tag-bindings` for key/value tags
and `POST /workspaces/{id}/relationships/tags` for legacy key-only tags. Keys
are at most 128 characters, values at most 256, and a workspace has at most 10
tags. `PATCH` keeps bindings that are absent from the request, matching upstream.
Workspace creation accepts both `relationships.tags` and
`relationships.tag-bindings`.

`GET /workspaces/{id}/relationships/remote-state-consumers` answers a plain
`{"data":[...]}` list of the workspace resources that may read this
workspace's remote state. With `globalRemoteState` on (the default), that is
every other workspace in the same organization; with it off, it is the
workspaces named in the comma-separated `sharedIds`, in order, skipping blank,
unknown or stale ids as upstream's lookup does. A workspace only carries the
`remote-state-consumers` relationship link in its workspace resource when
`globalRemoteState` is off, matching upstream. The list reads tags for each
returned workspace and is scoped by the bearer token like the other TFE
reads.

Workspace locking uses `POST /workspaces/{id}/actions/lock` and
`/actions/unlock`. Locking preserves any existing `lock_description` (used by
PR apply locks); unlocking clears it. A locked workspace still accepts run
creation, matching upstream: the lock blocks dispatch, not the API call. The
executor holds the run before its first step and looks again every 30 seconds,
without spending the run's retry budget; a PR-apply run whose own
`terrakube apply` comment set `Locked by PR #N apply` is dispatched so it can
finish and clear the lock (#3730). There
is no `LOCK`/`UNLOCK` method on `/tfstate/v1`.

State versions are served at `POST /workspaces/{id}/state-versions`,
`GET /state-versions/{id}` and `GET /workspaces/{id}/current-state-version`.
A supplied `state`/`json-state` is base64 decoded and stored under the M2
`state/...` layout, with a dummy completed job and step matching upstream.
Omitting `state` returns a `pending` version with hosted upload URLs backed by
`temp_archive`, as upstream does. Supplying `state` also overwrites the current
backend state, matching upstream `uploadState`. Either way the upload leaves the
workspace showing the dummy completed job, because it is the latest one and the
dummy job is created already finished so it never passes the status hooks
(#3920); an older run that still holds the queue keeps the workspace status
(#3746), and a failed storage write leaves the workspace untouched. `current-state-version` reads the
current backend state and returns its serial, Terraform version and `finalized`
status. `GET /workspaces/{id}/current-state-version-outputs` exposes the root
module outputs as `state-version-outputs` resources, and
`GET /state-version-outputs/{id}` serves one of them by the id the list gave it.
Ids are `wsout-` plus unpadded URL-safe base64 of `workspace:name`, so they
encode the answer and stay stable while the output exists. The CLI refetches
every sensitive output through this endpoint; before it existed, `terraform
output`, `tofu output -show-sensitive` and `terraform_remote_state` failed with
`could not read state version output ...: resource not found`. `detailed-type`
carries the type recorded in the state unchanged, so `number` and `bool`
outputs are not decoded as strings.

Configuration versions are served at
`POST /workspaces/{id}/configuration-versions` and
`GET /configuration-versions/{id}`. Creation returns `pending` with an absolute
`upload-url` carrying an HMAC-signed, one-hour ticket. The tarball is uploaded
with `PUT /configuration-versions/{id}?ticket=...`, stored at
`content/{id}/terraformContent.tar.gz`, and the version moves to `uploaded`.
`GET /configuration-versions/{id}/terraformContent.tar.gz` returns the stored
tarball. The upload and download endpoints do not require a bearer token,
matching the upstream controller.

Runs are served at `POST /runs`, `GET /runs/{id}`,
`GET /workspaces/{id}/runs`, `GET /organizations/{name}/runs/queue`,
`POST /runs/{id}/actions/apply` and `POST /runs/{id}/actions/discard`. Creation
validates the workspace and uploaded configuration version, writes the
configuration tarball URL to `job.override_source` with
`job.override_branch = remote-content`, creates the CLI steps `100` (plan), `150`
(approval) and `200` (apply), publishes the job ID to the Redis Stream
`terrakube:jobs`, and returns the upstream run shape (`run-<job id>`). The TFE
route authenticates as the shared token or an internal token (see
Authentication below), which the permission model treats like upstream's
executor service or the development token, so it does not apply the per-user
`destroyJob`/`approveJob` checks upstream's `RemoteTfeService.createRun` makes
for a JWT; those checks run where a user identity exists, on the management
API's run create.

A run may carry the variables the CLI collected from `-var`, `-var-file` and
`TF_VAR_` inputs as `data.attributes.variables`, a list of
`{"key","value"}` pairs whose values are HCL literals (#3767). Up to 100 valid
Terraform names are accepted, `TF_VAR_`-prefixed names and duplicates are
rejected (`400`), a blank value is rejected and the literal `null` leaves the
workspace value in place. A malformed HCL literal or one decoding to a NUL is
rejected (`400`) without echoing its value. The values are stored as one
encrypted JSON map on the job (`job.encrypted_variables`) with the names in
`job.variable_names` and `job.variables_as_arguments=true`; the job resource
lists `variableNames` and `variablesAsArguments` without the values. At
dispatch they outrank the workspace variable of the same name: a string or
heredoc literal is decoded and passed as a `-var` argument on plan/destroy (and
on a fresh apply, never over a saved plan, where Terraform refuses variables),
while numbers, booleans, lists and objects are written to
`terrakube-run-variables.tfvars` and passed with `-var-file` through
`TF_CLI_ARGS_plan`/`TF_CLI_ARGS_destroy` (and `TF_CLI_ARGS_apply` for a fresh
apply), so untyped variables keep their type. Other runs replace the `TF_VAR_`
entry. Divergence: the TFE layer relies on token scoping rather than upstream's
workspace-manage check.

A CLI run may also name `data.attributes.target-addrs` and
`data.attributes.replace-addrs`, lists of resource addresses (#3433, #3700).
Each becomes an `address` row (`TARGET`/`REPLACE`, the executor's source of
truth) and the requested lists are kept in `job.target_addrs` /
`job.replace_addrs` for the run details. At dispatch they become `-target` and
`-replace` flags on the plan, and on a fresh apply when the saved plan is
missing; a saved plan already carries them. The addresses are passed as
separate argv entries rather than through `TF_CLI_ARGS_plan`, so quotes in an
address need no shell escaping.

`GET /runs/{id}?include=plan,apply` adds the related plan/apply resources under
`included`, and `run-events` is exposed as an empty to-many relationship.

Plan and apply status come from the matching step status, as upstream does:
`pending` → `pending`, `queue`/`running` → `running`, `completed` → `finished`,
`failed` → `errored`. While the plan step is finished but the approval step is
still open and the plan has changes, the plan stays `running` so the CLI keeps
polling until the executor reaches the approval gate. The run's own status maps
`completed` → `finished`, `pending` → `pending`, `running`/`queue`/
`waitingApproval` → `running`, `failed` → `errored`, default → `unknown`.
Workspace and organization run listings only include `pending`, `running`,
`queue` and `waitingApproval`, matching upstream.

Apply (`POST /runs/{id}/actions/apply`) is accepted only for `waitingApproval`
or `completed` jobs. It completes the approval step, records `approved_by` and
`approved_at`, sets the job back to `pending` and re-queues it so the executor
can apply the saved plan. Discard is accepted only while the job still holds the
queue (`pending`, `approved`, `waitingApproval`, `queue`, `running`); it sets
`cancelled`, which the CLI renders as `unknown`. A cancelled run is terminal:
upstream refuses to move it to another status with **409**, and so does this
API, both for the REST `PATCH /job/{id}` and for an executor that was handed the
run just before the cancel. Cancelling also marks every `pending` or `running`
step `cancelled`, as upstream's `deleteJobContext` does.

Plan and apply `log-read-url` values embed an HMAC capability token instead of
an `Authorization` header, mirroring upstream's encrypted plan-id token. The CLI
fetches those URLs directly; a missing or invalid token returns `403`. Logs are
read from the step output, falling back to `job.output` for older rows, and
honor `offset`/`limit` query parameters.

Authentication for the remaining surface is a bearer token. During local development the
`TERRAKUBE_AUTH_TOKEN` value is accepted; internal executor JWTs are also
accepted. A workspace-scoped JWT (one carrying a `workspaceId` claim) is
confined to its `organizationId`/`workspaceId`: a route naming another
organization or workspace, or one resolving a run, state version or
configuration version that belongs to another workspace, answers `403`.
Executor and registry service tokens are unscoped. A workspace-scoped JWT is
only accepted while its step is active, so it expires when the job ends. `GET /ping` is intentionally
unauthenticated and returns `404` with
`TFP-API-Version: 2.5` and `TFP-AppName: Terrakube`, matching upstream.

`/.well-known/terraform.json` is served with `login.v1`, `state.v2`,
`tfe.v2`, `tfe.v2.1`, `modules.v1` (`/terraform/modules/v1/`, the private
module registry) and `providers.v1` (`/terraform/providers/v1/`, the private
provider registry). The `login.v1` block points at Dex by default
(`TERRAKUBE_DEX_CLIENT_ID`, `TERRAKUBE_DEX_ISSUER_URL`); setting
`TERRAKUBE_TERRAFORM_LOGIN_ENABLED=true` switches it to the optional OAuth
broker URLs under `TERRAKUBE_PUBLIC_URL`, with client `terraform-cli` and the
loopback port range `[10000, 10010]`. See “Terraform login — `/oauth`”.

## State backend — `/tfstate/v1`

Source: `api/.../plugin/storage/controller/TerraformStateController.java`,
`api/.../plugin/security/state/StateService.java` and
`executor/.../plugin/tfstate/http/HttpTerraformStateImpl.java`.

| Method | Path | Notes |
| --- | --- | --- |
| GET | `/organization/{orgId}/workspace/{wsId}/backend/terraform.tfstate` | HTTP backend read; `204` when absent, otherwise `200` `application/json` |
| POST/PUT | same | Store current state; returns `200`; validates `Content-MD5`; `400` for empty body or bad MD5; `413` above the size limit |
| DELETE | same | Delete current state; returns `200` |
| GET | `/organization/{orgId}/workspace/{wsId}/state/terraform.tfstate` | Current state |
| GET | `/organization/{orgId}/workspace/{wsId}/state/{name}.json` | Archived JSON state |
| GET | `/organization/{orgId}/workspace/{wsId}/jobId/{jobId}/step/{stepId}/terraform.tfstate` | Plan artifact |
| PUT | `/archive/{archiveId}/terraform.tfstate` | Hosted state upload; `201` on success, `403` for an unknown archive |
| PUT | `/archive/{archiveId}/terraform.json.tfstate` | JSON hosted state upload |
| PUT | `/organization/{orgId}/workspace/{wsId}/rollback/{name}.json` | Rollback; `201` on success |

Notes:

- There is **no `LOCK`/`UNLOCK` handler** upstream. The executor writes an
  HTTP backend with only `address`, so Terraform does not perform state
  locking. Workspace locking is the TFE action
  `POST /workspaces/{id}/actions/lock`.
- `POST`/`PUT` on the backend path only update the current state object. The
  `history` rows are created by the TFE state-version and executor apply flows.
- `GET` on the `/state/...` and plan-artifact paths returns an empty `200`
  response when the object is missing, because the controller returns the
  storage byte slice directly.
- `GET /organization/:org/workspace/:ws?include=history` adds
  `relationships.history` and the workspace's `history` resources in `included`,
  newest first; the States screen reads state versions from that include.

Auth for executor calls is HTTP Basic with username `terraform` and an
internal JWT as the password (bearer tokens are also accepted). The JWT is
issued with `iss=TerrakubeInternal`, `sub=TerrakubeInternal (EXECUTOR)`,
`aud=TerrakubeInternal`, and `organizationId`, `workspaceId`, `jobId` and
`stepId` claims. The signing key is the base64url-decoded
`io.terrakube.token.internal` secret; HMAC algorithm selection follows key
length (HS256, HS384, HS512). Missing or invalid credentials return `401`;
wrong organization/workspace scope or a non-executor token returns `403`.
Writes additionally require an active step. The configured
`TERRAKUBE_AUTH_TOKEN` (the development user token) is accepted for state reads
and rollback because the CLI downloads hosted state and the console rolls it
back with its own credentials; it is never accepted for backend writes.

A runner token may read another workspace's state in the same organization when
that workspace shares it: `globalRemoteState` opens it to the whole
organization, `projectRemoteState` to workspaces in the same project, and
`sharedIds` to the listed workspace ids. The two scopes are mutually exclusive;
enabling project sharing requires a project, and a workspace already covered by
the project cannot also be listed individually (upstream #3939).

Storage keys mirror upstream per backend:

- Local: `backend/{orgId}/{wsId}/terraform.tfstate`,
  `state/{orgId}/{wsId}/state/{historyId}.raw.json`,
  `state/{orgId}/{wsId}/state/{historyId}.json`,
  `state/{orgId}/{wsId}/{jobId}/{stepId}/terraformLibrary.tfPlan` and
  `tfoutput/{orgId}/{jobId}/{stepId}.tfoutput`.
- S3: `tfstate/{orgId}/{wsId}/terraform.tfstate`,
  `tfstate/{orgId}/{wsId}/state/{historyId}.raw.json`,
  `tfstate/{orgId}/{wsId}/state/{historyId}.json`,
  `tfstate/{orgId}/{wsId}/{jobId}/{stepId}/terraformLibrary.tfPlan` and
  `tfoutput/{orgId}/{jobId}/{stepId}.tfoutput`.

Archive uploads are unauthenticated upstream; the unguessable archive UUID is
the capability. A successful upload deletes the `temp_archive` row. The raw
upload writes the current state plus `{historyId}.raw.json`; the JSON upload
writes `{historyId}.json`. Both uploads are bounded by the configured state
size limit (`TERRAKUBE_STATE_MAX_SIZE_BYTES`) and return `413` beyond it.
Rollback reads the archived JSON and raw state, writes the new current/raw/JSON
objects, and only then creates a new `history` row with `serial=1`, `md5=0`,
`lineage=0` and the new state URL in `history.output`.

## Live log ingestion — `/logs`

Source: `api/.../plugin/logs/LogsController.java` and `LogsService.java`.

| Method | Path | Notes |
| --- | --- | --- |
| POST | `/logs` | Append a batch of live log lines from an executor |
| POST | `/logs/{jobId}/setup-consumer-groups` | Create the `CLI` and `UI` consumer groups on the job's stream |

Both endpoints return `200` with an empty `application/vnd.api+json` body.
Any valid bearer credential authenticates: the shared development token, an
internal executor JWT (a workspace runner token must still point at an active
step), or a user token. The endpoints do not check that the caller owns the job,
matching upstream's controller.

`POST /logs` takes `{"data":[{"jobId":42,"stepId":"...","lineNumber":1,
"output":"..."}]}`. An absent `data` list or an empty list is accepted without
writing anything; a line without `jobId` is rejected with `400` rather than
upstream's null-pointer `500`. Before writing, the whole request is costed at
96 bytes per line plus the UTF-8 size of its `output`; over
`TERRAKUBE_LOGS_APPEND_MAX_BYTES` (upstream `LogsAppendMaxBytes`, default
4,194,304, zero disables the check) it answers `413` with the limit in the
detail and writes nothing. Each line is capped at
`TERRAKUBE_LOGS_APPEND_LINE_MAX_BYTES` (upstream `LogsAppendLineMaxBytes`,
default 65,536, zero keeps it whole) on a UTF-8 character boundary, ending with
` ... [N bytes left out of the live view, the saved output has the whole line]`.
Lines are appended in one Redis pipeline to the stream named after the decimal
`jobId`, with fields `jobId`, `stepId`, `lineNumber` and `output`, trimmed
approximately to `TERRAKUBE_LOGS_REDIS_MAX_LEN` (upstream `LogsRedisMaxLen`,
default 200,000). That is the same stream `/tfoutput/v1` reads, so an upstream
executor using `io.executor.log-via-api=true` works against this API.

`setup-consumer-groups` creates consumer groups `CLI` and `UI` started at the
beginning of the job's stream. Creation errors are logged and swallowed, so
the call still answers `200`.

## Executor logs — `/tfoutput/v1`

Source: `api/.../plugin/storage/controller/TerraformOutputController.java`.

| Method | Path | Notes |
| --- | --- | --- |
| GET | `/organization/{orgId}/job/{jobId}/step/{stepId}` | Step log; `application/octet-stream`; `404` when the job/step pair is unknown or has no output |
| GET | `/organization/{orgId}/job/{jobId}/step/{stepId}/stream` | Server-Sent Events live log |

The plain endpoint returns the archived step output for finished steps and the
live Redis stream for running steps. The stream resumes from `Last-Event-ID`,
emits `id:`/`data:` frames with the Redis stream ID, a `gap` event when the
requested ID was trimmed (`recovery: "step-log"`), `: heartbeat` comments after
idle reads, and an `end` event (`{"reason":"complete"}`) once the job is
terminal. Before ending a terminal stream it reads once more without waiting,
so output written between the last empty read and the terminal check is still
delivered. Requests are authorized with the signed-in user's token or an
internal executor JWT; both endpoints verify that the job belongs to the
organization in the path and that the step belongs to the job. A user may read
a job's log when they are the instance owner, an organization member, or a
holder of a workspace or project grant on the job's workspace, as upstream's
`JobLogAccessService` decides; anyone else gets `403`. A workspace-scoped JWT
must also match the job's organization and workspace and is refused with `403`
otherwise; it is only accepted while its step is active.

`internal/tfoutput/stream_integration_test.go` covers the live path end to
end against Redis: a record reaches an open SSE client, a record for another
step does not, finishing the job emits `event: end` with
`{"reason":"complete"}`, and a line written as the job finishes is delivered
before that end event.

Live records use the Redis stream named after the job ID with the fields
`stepId` and `output` (one log line per record), matching the upstream
executor; records ingested through `/logs` also carry `jobId` and `lineNumber`,
which these readers ignore. A record's line breaks (`\r\n`, `\r` or `\n`) are normalized to
`\n` before each line becomes its own `data:` field, so a client that, per the
SSE spec, strips one space after `data:` and ends a line at `\r` recovers the
text exactly, leading spaces included. Final step output is uploaded to
`tfoutput/{orgId}/{jobId}/{stepId}.tfoutput`, and the plain endpoint serves
that object for finished steps before falling back to `step.output`. This
implementation also keeps the text inline in `step.output`; upstream stores a
`/tfoutput/v1/...` URL there. Imported upstream rows resolve through the same
object key.

## Dynamic credentials — workload identity

Source: `api/.../plugin/token/dynamic/DynamicCredentialsService.java`,
`JwksController.java`, `OpenIdConfigurationController.java`, and the
executor's `SetupWorkspaceImpl.java` and `TerraformExecutorServiceImpl.java`.

Two unauthenticated discovery endpoints publish the signing key and issuer:

- `GET /.well-known/jwks` returns `application/json`
  `{"keys":[{"kty":"RSA","use":"sig","n":"…","e":"…","kid":"…","alg":"RS512"}]}`.
  `n` and `e` are big-endian unsigned base64url without padding. The key is
  cached on first request, as upstream caches `JwkData`. With no readable
  public key the endpoint still answers `200` with `{"keys":null}` and logs
  the error.
- `GET /.well-known/openid-configuration` returns `issuer`
  (`https://<DynamicCredentialHostname>` when set, otherwise
  `https://<TERRAKUBE_HOSTNAME>`), `jwks_uri` (`issuer + "/.well-known/jwks"`),
  `response_types_supported: ["id_token"]`, `claims_supported` in this order:
  `sub`, `aud`, `exp`, `iat`, `iss`, `jti`, `terrakube_workspace_id`,
  `terrakube_organization_id`, `terrakube_job_id`, `terrakube_workspace_name`,
  `terrakube_organization_name`, `terrakube_project_name`,
  `https://aws.amazon.com/tags`; `id_token_signing_alg_values_supported:
  ["RS512"]`, `scopes_supported: ["openid"]`, `subject_types_supported:
  ["public"]`.

Settings and upstream aliases (defaults match upstream):

| Setting | Alias | Default |
| --- | --- | --- |
| `TERRAKUBE_DYNAMIC_CREDENTIAL_HOSTNAME` | `DynamicCredentialHostname` | empty (uses `TERRAKUBE_HOSTNAME`) |
| `TERRAKUBE_DYNAMIC_CREDENTIAL_ID` | `DynamicCredentialId` | `03446895-220d-47e1-9564-4eeaa3691b42` |
| `TERRAKUBE_DYNAMIC_CREDENTIAL_TTL_MINUTES` | `DynamicCredentialTtl` | `30` |
| `TERRAKUBE_DYNAMIC_CREDENTIAL_PUBLIC_KEY_PATH` | `DynamicCredentialPublicKeyPath` | empty |
| `TERRAKUBE_DYNAMIC_CREDENTIAL_PRIVATE_KEY_PATH` | `DynamicCredentialPrivateKeyPath` | empty |
| `TERRAKUBE_DYNAMIC_CREDENTIAL_VAULT_CONNECT_TIMEOUT_SECONDS` | `DynamicCredentialVaultConnectTimeoutSeconds` | `3` |
| `TERRAKUBE_DYNAMIC_CREDENTIAL_VAULT_READ_TIMEOUT_SECONDS` | `DynamicCredentialVaultReadTimeoutSeconds` | `10` |
| `TERRAKUBE_DYNAMIC_CREDENTIAL_VAULT_DEADLINE_SECONDS` | `DynamicCredentialVaultDeadlineSeconds` | `20` |

When a run's resolved environment contains `ENABLE_DYNAMIC_CREDENTIALS_AZURE`,
`_AWS`, `_GCP` or `_VAULT` (any value, as upstream `containsKey` checks), the
executor mints an RS512 JWT from the PKCS 8 private key and adds the
provider's variables:

- **Azure**: `ARM_OIDC_TOKEN`, audience `WORKLOAD_IDENTITY_AUDIENCE_AZURE`.
- **AWS**: `AWS_ROLE_ARN` from `WORKLOAD_IDENTITY_ROLE_AWS`,
  `AWS_WEB_IDENTITY_TOKEN_FILE` pointing at the absolute
  `<workDir>/terrakube_config_dynamic_credentials_aws.txt` (mode `0600`) that
  holds the JWT, audience `WORKLOAD_IDENTITY_AUDIENCE_AWS`. When
  `ENABLE_AWS_SESSION_TAGS` parses as `true` the token also carries
  `https://aws.amazon.com/tags` with `principal_tags`
  (`terrakube:org`, `terrakube:workspace`, and `terrakube:project` only when
  the workspace has a project) and `transitive_tag_keys` in that order; tag
  values keep `A-Za-z0-9 _.:/=+@-`, other characters become `_`, and values
  are cut at 256 characters.
- **GCP**: `GOOGLE_APPLICATION_CREDENTIALS` pointing at
  `<workDir>/terrakube_config_dynamic_credentials.json`; the JWT goes in
  `<workDir>/terrakube_dynamic_credentials.json` as
  `{"access_token":"<jwt>"}` (mode `0600`). Both files are mode `0600`. The
  config is upstream's `external_account` document with audience
  `WORKLOAD_IDENTITY_AUDIENCE_GCP`, impersonation of
  `WORKLOAD_IDENTITY_SERVICE_ACCOUNT_EMAIL`, and
  `${WORKSPACE_DIRECTORY}` replaced by the absolute work directory.
- **Vault**: requires `VAULT_ADDR` and `WORKLOAD_IDENTITY_VAULT_ROLE`;
  `POST <VAULT_ADDR>/v1/auth/<path>/login` where `<path>` is
  `WORKLOAD_IDENTITY_VAULT_AUTH_PATH` (default `jwt`), JSON body
  `{"role":…,"jwt":…}`, audience `WORKLOAD_IDENTITY_VAULT_AUDIENCE`, and
  `X-Vault-Namespace` when `VAULT_NAMESPACE` is present. A non-blank
  `auth.client_token` becomes `VAULT_TOKEN`. Redirects are not followed;
  I/O errors and 5xx are retried once inside the total deadline, 4xx and
  malformed/empty responses fail without a retry. Errors never include the
  JWT, client token or response body.

The JWT carries `iss` (`https://<host>`), `sub`
(`organization:<org>:workspace:<workspace>`), `jti` (UUID), `aud`, `iat`,
`exp`, `kid` in the header, `terrakube_workspace_id`,
`terrakube_organization_id`, `terrakube_workspace_name`,
`terrakube_organization_name`, `terrakube_job_id` (string), and
`terrakube_project_name` only when the workspace has a project.

A missing signing key logs an error and yields an empty token for Azure, AWS
and GCP (the AWS/GCP files are still written); Vault fails before any request.
Generated credentials are added to the job's redaction list and are never
logged. The generated files are excluded from workspace artifacts and state.
Unlike upstream, which mints these in the API during job scheduling, this
implementation mints them in the executor after environment resolution, so the
executor hosts need the private key and the API hosts need the public key; the
API and executor must share the `kid` and issuer settings.

## Management API — `/api/v1`

Elide-generated JSON:API. This API implements 182 routes (organization, project,
workspace, variable, globalvar, job, action, collection/item/reference,
ssh, agent, vcs, template, team, notification configuration/trigger,
tag/workspacetag, policy set/exemption and the atomic extension); the 106
REST operations the UI actually sends are listed in
`docs/upstream/ui-rest-operations.md`, with what is missing. Reference
specification (upstream, v2.27.0) is at
`openapi-spec/v2_27_0.yml`; resources include organization, project, workspace,
variable, tag, workspacetag, job, step, template, history, team, token, vcs,
module, provider, schedule, agent, webhook and policy objects.

`workspace.lastJobStatus` and `lastJobDate` follow the run that holds the
workspace's queue: the oldest job in `pending`, `waitingApproval`, `approved`,
`queue` or `running`, otherwise the latest job. A run created behind one that
waits for approval therefore does not hide the approval, and an update of an
older finished run does not bring its status back (#3746).

Query conventions:

- `filter[type]=...` uses RSQL: `==`, `!=`, `=in=(...)`, `=out=(...)`,
  `=isnull=true|false`, `=ini=`/`=outi=` (case-insensitive), `=lt=`, `=le=`,
  `=gt=`, `=ge=`, `=between=(a,b)`, `=notbetween=(a,b)`, `*` as the wildcard,
  `;` (AND), `,` (OR) and parentheses.
  `==` is case-sensitive; the UI's name search uses `=ini='*term*'`. A filter
  naming an attribute we do not model is ignored whole, so it widens instead of
  hiding rows. A malformed expression is a `400`. Semicolons must be URL-encoded
  (`%3B`). On the workspace list, the related attributes `workspaceTag.tagId`,
  `workspaceTag.value` and `job.status` filter through an `EXISTS` subquery and
  accept the membership operators (`==`, `!=`, `=in=`, `=out=`, `=ini=`,
  `=outi=`), plus `=hasmember=`/`=hasnomember=` and ranges; `!=`/`=out=`/
  `=hasnomember=` become `NOT EXISTS`, so an untagged workspace matches, and
  discarded jobs are ignored. The relationship itself takes `=isempty=`:
  `workspaceTag=isempty=true` lists workspaces with no tag binding.
- `sort=name`, `sort=-name`, or comma-separated keys (`sort=name,-id`); `name`
  compares case-insensitively and `id` is the tiebreaker.
- `page[size]`, `page[number]`, `page[totals]`. Any page parameter makes Elide
  emit `meta.page` (`{number, limit}`, default limit 10000); `page[totals]` adds
  `totalPages` and `totalRecords`. No page parameter means no `meta` at all.
- `include=step`, `fields[workspace]=name`.
- Content type `application/vnd.api+json`; errors use a JSON:API `errors`
  array. `DELETE` must not send a body or content type.
- JSON:API, GraphQL, `/pat/v1`, `/access-token/v1`, `/proxy/v1` and the
  webhook receiver limit request bodies to 8 MiB and answer `413` with a
  JSON:API error above it. Configuration tarballs allow 1 GiB (upstream's
  `io.terrakube.configuration.max-size-bytes` default) and are streamed to
  storage through the backend's own spool file, so memory does not grow with
  the archive; a declared oversize `Content-Length` is rejected before anything
  is spooled. State uploads allow 100 MiB.
- `TERRAKUBE_RATE_LIMIT` caps requests per second per caller and answers `429`
  with `Retry-After`; unset means no limit, as upstream.
- Responses carry `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`,
  `Referrer-Policy: strict-origin-when-cross-origin`, and
  `Strict-Transport-Security` when the request arrives over HTTPS (directly or
  via `X-Forwarded-Proto`). A content security policy is not set because the
  bundled React UI owns its asset policy.
- Outbound URLs are checked against SSRF: notification destinations and
  `/proxy/v1` target URLs reject private, loopback, link-local and reserved
  addresses, and a stored VCS
  `apiUrl` must be `http`/`https` and resolve to a non-loopback,
  non-link-local, non-reserved address (`422` otherwise). RFC 1918 and IPv6
  unique-local VCS endpoints stay allowed for self-hosted GitLab/GitHub
  Enterprise; `TERRAKUBE_VCS_ALLOW_LOCAL=true` also permits loopback and
  link-local provider URLs for a development stack.

Organization names are unique across the instance and workspace names within an
organization, both ignoring case: creating `ACME` while `Acme` exists, or
renaming a row to a case variant of another row, answers **409** with upstream's
`An organization named … already exists.` or `A workspace named … already exists
in this organization.` A rename that only changes the row's own case is allowed,
and a soft-deleted workspace no longer holds its name. The TFE workspace create
still returns an exact-name match as before; a case variant is the 409.

`DELETE` on a workspace is a soft delete and cancels its active runs
(`pending`, `approved`, `queue`, `running`, `waitingApproval`) and their open
steps, so none of them sits pending behind a workspace the executor can no
longer load (#3832).

Names are validated on create and on a rename: organization and workspace names
may only contain letters, numbers, hyphens and underscores, and are at most 32
and 128 characters; project names may also contain spaces, must not start or end
with one, and are at most 256 characters. An invalid name answers **400** with
the validator's detail on both the Elide and TFE endpoints, and an update that
does not touch `name` leaves a legacy invalid name editable.

An organization carries `default_project_id`, the project the workspace form
preselects. Setting it on `PATCH /organization/{id}` requires a project id of
the same organization: a malformed id answers **400** `The provided default
project id is not valid.`, and an unknown project or one from another
organization answers **400** `The provided default project id is not valid for
this organization.`. A set value assigns every non-deleted workspace of the
organization that has no project or a different one, as upstream's
`MigrateWorkspaceProjectJob` does; clearing it to `null` assigns nothing.

Our initial implementation targets the resources needed by the CLI workflow and
the UI's core screens. Anything missing is filled in against the upstream spec.

### Personal access tokens — `/pat/v1`

Captured from `azbuilder/api-server:2.34.3`. This surface is plain JSON, not
JSON:API, and is served outside `/api/v1`:

- `POST /pat/v1` `{"days":1,"description":"…"}` → `201 {"token":"<jwt>"}`. The
  token is shown once and never stored.
- `GET /pat/v1` → `202` with an array of
  `{id, days, description, deleted, source, lastUsedAt, createdDate,
  updatedDate, createdBy, updatedBy}` for the caller only.
- `DELETE /pat/v1/{id}` → `202` with no body; `404` unknown, `403` another
  user's token. Revocation is a soft delete and takes effect immediately.
- The token is an HMAC JWT with `iss`/`aud` `Terrakube`, `jti` = the `pat` row
  id, `sub`/`name` `"<name> (Token)"`, `email`, `email_verified`, `groups`,
  `iat`, and `exp` only when `days > 0`. Verification checks the signature,
  issuer, expiry and a live non-deleted row; `last_used_at` is stamped at most
  hourly.
- Only an interactive user may mint one. A PAT cannot mint another PAT.
- The signing secret is `TERRAKUBE_PAT_SECRET` (base64, ≥ 32 bytes) and the
  instance owner is `TERRAKUBE_ADMIN_GROUP` (default `TERRAKUBE_ADMIN`), which
  may revoke any token.

### Team permissions — `/access-token/v1`

Captured from `azbuilder/api-server:2.34.3` (`TeamTokenController`). The UI
calls these on every screen, so they are implemented ahead of grant CRUD. Like
`/pat/v1` this is plain JSON served outside `/api/v1`; every answer is **202**,
never JSON:API, except the errors:

- `GET /access-token/v1/teams/current-teams` →
  `202 {"groups":["team-a","TERRAKUBE_ADMIN"]}` — the token's `groups` claim,
  in order, with no membership lookup. A federated token instead answers the
  names of its matching credentials. A token without groups answers an empty
  array.
- `GET /access-token/v1/teams/permissions/organization/{org}` → `202` with the
  twelve-boolean `PermissionSet` below. `{org}` and `{ws}` must be UUIDs; a
  malformed one is **500** upstream and **400** here.
- `GET /access-token/v1/teams/permissions/organization/{org}/workspace/{ws}`
  → the organization set plus the workspace's `access` rows and its project's
  `project_access` rows. A missing workspace is not an error: it answers the
  organization set with 202.
- No token → **401 with an empty body** upstream; this API sends a JSON:API
  error instead.

The body is `{manageState, manageWorkspace, manageModule, manageProvider,
manageVcs, manageTemplate, manageCollection, manageJob, planJob, approveJob,
managePermission, managePolicies}`. Roles decide; `custom` (and a blank or
unknown role, which is upstream's normalisation) falls back to the row's
booleans:

| check | admin | write | plan | read | custom |
| --- | --- | --- | --- | --- | --- |
| `manageWorkspace`, `manageState` | yes | yes | no | no | flag |
| `manageModule`, `manageProvider`, `manageVcs`, `manageTemplate`, `manageCollection`, `managePolicies` | yes | no | no | no | flag |
| `planJob` | yes | yes | yes | no | flag |
| `approveJob`, `destroyJob` | yes | yes | no | no | flag |
| `manageJob` | yes | yes | yes | no | `planJob` or `approveJob` |

`managePermission` mirrors `manageWorkspace` for teams. A caller whose groups
contain the instance owner group gets `managePermission` and `managePolicies`
set even when no team matches, including for an unknown organization; the other
ten stay as the teams decided. The development token (`TERRAKUBE_AUTH_TOKEN`)
is a Go-only convenience that bypasses every write check, so the permission
bodies return every flag true for it (upstream has no development token). `access` and `project_access` rows have no
module/provider/VCS/template/collection/policy columns, so they only add the
five workspace permissions.

One deliberate divergence: upstream applies **every** `access` row of the
workspace to every caller (`workspace.getAccess().forEach`, no name check),
which would hand out grants to unrelated users. This API only applies the rows
whose `name` is one of the caller's groups; `project_access` rows are filtered
by name upstream too. The captured responses are in
`docs/upstream/rest/access-token-*.json`.

#### Team tokens — `/access-token/v1/teams`

Source: `plugin/token/team/TeamTokenController.java` and
`TeamTokenService.java` in 2.34.3. A team token is the non-interactive
credential for CI: a JWT whose only group is the team it was minted for.

- `POST /access-token/v1/teams`
  `{"group":"…","description":"…","days":0,"hours":1,"minutes":0}` →
  `201 {"token":"<jwt>"}`. The caller must belong to `group` (its `groups`
  claim), otherwise **403**; a token minted by this API (`iss` `Terrakube`)
  cannot mint another, also **403**; a negative lifetime is **400**. The token
  is shown once and never stored.
- `GET /access-token/v1/teams` → **202** with the active tokens of the caller's
  groups: `{id, days, hours, minutes, group, description, deleted, lastUsedAt,
  createdDate, updatedDate, createdBy, updatedBy}`.
- `DELETE /access-token/v1/teams/{id}` → **202** with no body; **400** unknown
  or already revoked, **403** when the caller is in neither the token's team nor
  the instance owner group. Revocation is a soft delete and takes effect
  immediately.
- The JWT has `iss`/`aud` `Terrakube`, `jti` = the `team_token` row id, `sub`
  `"<group> (Team Token)"`, `name` `"<group> (Token)"`, `email` (the minting
  user), `description`, `email_verified`, `groups` `["<group>"]`, `iat`, and
  `exp` only when the lifetime is non-zero. Verification checks the signature,
  issuer, expiry and a live non-deleted row; `last_used_at` is stamped at most
  hourly. The token authenticates REST and GraphQL as its group, so its
  permissions are the team's.
- Team tokens share `TERRAKUBE_PAT_SECRET` with personal access tokens, as
  upstream uses one `PatSecret`. The lifetime limit (`TokenMaxDays`, default
  unlimited) is not configurable here, so any non-negative lifetime is accepted.
  Rotation is mint-then-revoke; there is no in-place rotation endpoint upstream
  either.

### Workspace and project grants

Source: `api/.../rs/workspace/access/Access.java`,
`api/.../rs/project/access/ProjectAccess.java` and the Elide routes in 2.34.3.

Both are relationship resources upstream (`@Include(rootLevel = false)`), so
their CRUD lives under the parent and is implemented here:

- `GET|POST /api/v1/organization/{org}/workspace/{ws}/access`
- `GET|PATCH|DELETE /api/v1/organization/{org}/workspace/{ws}/access/{id}`
- `GET|POST /api/v1/organization/{org}/project/{project}/projectAccess`
- `GET|PATCH|DELETE /api/v1/organization/{org}/project/{project}/projectAccess/{id}`

Create answers **201** with the resource; PATCH and DELETE answer **204** with
no body, and DELETE carries no content type. Attributes are `name`, `role` and
the five permission booleans plus `destroyJob`; `destroyJob` defaults to
**true**, the rest to **false**, and an omitted `role` stays `null`. `name` is
required for `access` (upstream's data-integrity **409**) but nullable for
`project_access`. `role` is a free string upstream does not validate.

A grant id that does not exist, or that belongs to another workspace/project,
answers **404 `Unknown identifier [id] for access|projectAccess`**. A project
outside the organization answers **404 `Unknown identifier [id] for project`**;
the workspace routes share the generic `The requested resource does not exist.`
detail for a missing or foreign workspace, with the same 404 status. Lists
answer every row for the parent, ordered by name then id; `page`, `sort` and
`filter` parameters are not applied yet, as with the other in-memory lists.
The GraphQL `access` and `projectAccess` relations read the same tables.

Divergence: a duplicate `access.name` within a workspace violates upstream's
`const_workspace_access` unique constraint (added to this schema by `0017`),
which upstream lets surface as **500**; this API answers **409**. An unknown
attribute in a create or PATCH answers **404
`Unknown attribute <name> in access|project_access`**, as upstream Elide does.
Writes are gated on the `manage workspace access` / `manage project access`
permissions upstream annotates, which resolve to `manageWorkspace` here (see
below). Captures are in `docs/upstream/rest/workspace-access-*.json` and
`project-access-*.json`.

### Permission enforcement

Source: Elide's security annotations on the 2.34.3 resource classes, checked
against a live upstream with owner, admin, write and read tokens.

The caller is the **instance owner** when authentication is disabled, when the
token is the development token (`TERRAKUBE_AUTH_TOKEN`), or when its `groups`
contain `TERRAKUBE_ADMIN_GROUP` (default `TERRAKUBE_ADMIN`). The owner bypasses
every check.

Every other caller must match a `team.name`, an `access.name` or a
`project_access.name` in the organization. A caller that matches none gets
**403** `{"errors":[{"detail":"ReadPermission Denied"}]}` on every
organization-scoped route, reads included; `GET /organization` answers an
empty collection rather than an error. A matching caller may read every
resource in that organization. Writes additionally need the permission
upstream annotates:

| Routes | Write permission |
| --- | --- |
| `vcs`, `ssh` | `manageVcs` |
| `template` | `manageTemplate` |
| `collection`, its items and references | `manageCollection` |
| `workspace`, `project`, `tag`, `workspaceTag`, `variable`, `notificationConfiguration`, `access`, `projectAccess` | `manageWorkspace` |
| `PATCH /organization/{org}/job/{id}` | `approveJob` (cancelling too) |
| `POST /organization/{org}/job` | `planJob`, plus `destroyJob` or `approveJob` for a flow without an approval step (see below) |
| `organization`, `team`, `agent`, `globalvar`, `action` | owner only |

A workspace `access` row and its project's `project_access` rows add the five
workspace permissions to the team set, so a grant can unlock a write without a
team. Denied writes answer **403** with `CreatePermission Denied`,
`UpdatePermission Denied` or `DeletePermission Denied` by method, matching the
detail the UI displays.

Root-level resources (`/workspace/{id}`, `/variable/{id}`,
`/notification_configuration/{id}`, `/reference/{id}/collection`) resolve their
organization from the resource, so a token cannot reach another organization's
resource by id. `POST /operations` checks the organization or workspace each
operation names. The GraphQL collections are scoped to the caller's
organizations the same way, and the job-status subscriptions refuse a workspace
or organization outside them.

Divergence: upstream applies every `access` row of a workspace to every caller
(see the permission endpoint note above); this API only applies rows naming one
of the caller's groups, and enforces with the same filtered set.

### Workspace webhooks — `/api/v1`

Source: `rs/webhook/Webhook.java`, `WebhookEvent.java` and
`plugin/vcs/WebhookService.java` in 2.34.3. Tables mirror upstream
(`webhook`, `webhook_event`; see Database).

Reads: `GET /organization/:org/workspace/:ws/webhook/:id` returns the
`webhook` resource (`remoteHookId`, `migratedV2`, `syncError`, audit fields) and
`GET .../webhook/:id/events` its `webhook_event` rows in ascending `priority`,
the order upstream checks triggers in. An event carries `branch`, `path`,
`pathType` (`PATTERN|REGEX`), `event` (`PUSH|PULL_REQUEST|PR_COMMENT|PING|
RELEASE|UNKNOWN`), `templateId`, `priority`, `prWorkflowEnabled` and
`prApplyEnabled`. An id belonging to another workspace is `404`, as Elide
answers for an id outside the relationship. The workspace GET with
`include=webhook` adds `relationships.webhook` (`{"data":null}` when the
workspace has none) and the resource in `included`; without that include the
relationship is omitted rather than guessed (upstream always emits it, but only
the workspace details request reads it).

Writes: `POST .../workspace/:ws/webhook` (client id required, as Elide allows)
creates the one webhook a workspace may have, `PATCH`/`DELETE
.../webhook/:id` update it, and `POST`/`PATCH`/`DELETE
.../webhook/:id/events[/:eventId]` manage its triggers. The UI's save sends
these as JSON:API atomic operations to `/operations`; the hrefs are the same
paths and the webhook update addresses its collection href with the id in
`data`. Creating or changing a trigger registers the repository hook with the
provider API in the connection's `api_url` (default
`https://api.github.com`, `https://gitlab.com/api/v4`, `https://api.bitbucket.org/2.0`
or `https://dev.azure.com`) using the stored access token (an `AZURE_SP_MI`
connection mints an Azure DevOps token from the Azure default credential chain
on each call instead): GitHub
`POST/PATCH /repos/:owner/:repo/hooks`, GitLab `POST/PUT /projects/:id/hooks`
after resolving the id by encoded path, Bitbucket Cloud
`POST/PUT /repositories/:owner/:repo/hooks`, and Azure DevOps one
`POST /_apis/hooks/subscriptions` per event type. The callback is
`<TERRAKUBE_PUBLIC_URL>/webhook/v1/:webhookId`; the secret is
`base64(workspace id)`, upstream's derivation, or the configured
`TERRAKUBE_WEBHOOK_V1_SECRET` when that is set, and is sent to the provider
only, never returned. (Setting the secret re-registers hooks with it; hooks
still holding the derived one must be saved again.) GitHub subscribes every
trigger's event plus
`issue_comment` when PR workflow is on; GitLab enables push, merge request and
release events, plus note events for PR workflow; Bitbucket subscribes
`repo:push`, the pull-request events and `pullrequest:comment_created` when the
workflow is on; Azure maps them to `git.push`, the pull-request events and the
pull-request comment event. Azure stores the comma-separated subscription ids
in `remoteHookId`. The provider's id is stored in `remoteHookId` and deleting
the webhook deletes the hook. A trigger needs a
`branch`, `path`, `templateId` from the workspace's organization and a known
`event`/`pathType`, else `400` (a template from another organization is `403`,
upstream's permission check). A provider refusal answers `424` with its
message (the UI's "VCS connection can't manage webhooks" copy), and a batch
that fails this way leaves no newly created webhook behind.

Divergence: `migratedV2=true` registers one shared repository hook for every
migrated workspace on the same normalized repository, at
`<TERRAKUBE_PUBLIC_URL>/webhook/v2/:repoWebhookId` with a per-repository random
secret, and the provider id is stored on the `repo_webhook` row rather than the
workspace's. The union of the migrated workspaces' triggers decides the
subscription, and deleting the last migrated webhook removes the shared hook
and its row. Deleting a VCS connection first releases the shared hooks that
point at it (#4108): a hook no live migrated workspace still uses is deleted
from the provider and its row removed, and a hook another organization's
workspaces still watch through their own connection moves to that connection,
so the row never blocks the delete on its foreign key. The registration is
driven by the webhook save rather than a
periodic sync job. The result of the last sync is written to `syncError` on
every migrated webhook of the repository, so the workspace settings can explain
a failed registration; a nil result clears it. Bitbucket Cloud registers the
same shared hook
(`POST|PUT {apiUrl}/repositories/{owner}/{repo}/hooks` with the per-repository
secret in the body) and Azure DevOps its shared service-hook subscriptions;
Bitbucket Server connections answer `422` instead. A failed provider update on
an existing webhook keeps the saved trigger rows rather than rolling back
(upstream runs the whole save in one transaction).

Webhook v1 is disabled by default, as upstream 2.35 does:
`TERRAKUBE_WEBHOOK_V1_DISABLED=false` keeps it. While disabled,
`POST /webhook/v1/:id` answers `404`, a webhook created for a shared provider
(GitHub, GitLab, Bitbucket, Azure DevOps) is stored with `migratedV2=true` even
when the request omits it, an update of an unmigrated v1 webhook answers `400`
`Webhook v1 is disabled; migrate this webhook to the shared v2 webhook first`,
and switching a migrated webhook back (`migratedV2` true to false) answers `400`
`Webhook v1 is disabled; switching to webhook v1 is not allowed`.

At startup, while v1 is disabled and
`TERRAKUBE_WEBHOOK_V1_MIGRATION_ON_STARTUP=true` (the default), remaining v1
webhooks on those providers are migrated in the background: every webhook of a
repository is marked migrated (with `syncError` set to
`Pending shared repository webhook sync.`), one shared hook is synced per
repository, and the legacy per-workspace hook is deleted once the provider
confirms (a `404` counts as gone). A failed sync or delete is recorded on the
webhook and retried on the next startup. Workspaces without a VCS connection or
source URL are skipped.

### Webhook receiver — `/webhook/v1`

Source: `plugin/vcs/controller/WebHookController.java`, `WebhookService.java`,
`WebhookEventMatcher.java`, `WebhookServiceBase.java` and the
GitHub/GitLab/Bitbucket/Azure DevOps webhook services in 2.34.3.

`POST /webhook/v1/:webhookId` is public and is the callback registered for the
per-workspace hook. While `TERRAKUBE_WEBHOOK_V1_DISABLED` is set (the default)
the route answers `404` and the body is not read. The caller is authenticated
by the provider signature over the raw body, using `base64(workspace id)` as
the secret (the value `#147` registers), or one operator-chosen
`TERRAKUBE_WEBHOOK_V1_SECRET` for every v1 hook when it is set; GitHub sends
`X-Hub-Signature-256: sha256=<hex HMAC-SHA256>`; GitLab sends
`X-Gitlab-Token: <secret>`; Bitbucket sends
`X-Hub-Signature: sha256=<hex HMAC-SHA256>`. Azure DevOps sends
`X-Terrakube-Token: <secret>`, because its service hooks cannot sign. A missing
or wrong signature is `401` and creates nothing.

A verified delivery is reduced to `PUSH`, `PULL_REQUEST` or `RELEASE` from the
`X-GitHub-Event` header, GitLab's `object_kind` (push/tag_push, merge_request
open/update/reopen, release create), Bitbucket's `X-Event-Key` (`repo:push`,
`pullrequest:created|updated|comment_created`) or Azure DevOps's `eventType`
(`git.push`, `git.pullrequest.created|updated`,
`ms.vss-code.git-pullrequest-comment-event`); `ping` and events we do not model
are acknowledged without a run. The payload repository (`repository.clone_url` /
`html_url`, `project.git_http_url` / `web_url`, Bitbucket's
`repository.links.html.href`, Azure's `resource.repository.webUrl` /
`remoteUrl`) must match the workspace `source` after normalising scheme,
credentials and `.git`, otherwise the delivery is acknowledged without a run.
Triggers are checked in ascending `priority`: the event must equal the trigger's
`event`, the branch must fully match one of its comma-separated regular
expressions, and a changed file must match one of its comma-separated `path`
patterns (`REGEX` full match, `PATTERN` with `*` spanning directories and `?`
one character). A pull request payload carries no file list, so its branch alone
decides; Bitbucket push and pull-request payloads carry a diff link, whose
`diff --git` headers supply the changed files, and when a matching trigger
filters on paths the changed files of a pull request are read from the provider
API (GitHub `/files`, GitLab `/changes`, Bitbucket's diff, Azure's latest
iteration) before the trigger is chosen.

With `TERRAKUBE_WEBHOOK_PR_BASE_BRANCH_FILTER=true` (upstream's
`io.terrakube.webhook.pr-base-branch-filter`, off by default), a pull-request
delivery or pull-request comment is additionally routed only to a workspace
whose configured branch the pull request targets (#3847). The target branch is
read from the payload (`pull_request.base.ref`, GitLab's
`object_attributes.target_branch`, Bitbucket's `destination.branch.name`, Azure
DevOps's `targetRefName`); the workspace branch is a comma-separated list,
`refs/heads/` and `refs/tags/` prefixes are stripped from both sides, a missing
target branch fails closed, and a workspace with no branch or with
`remote-content` is not filtered. Push and release deliveries are unaffected.

A workspace with `restrict_apply_to_configured_branch` also holds the runs a
webhook event starts (#3821). A plan-only template, whose flow has only
`terraformPlan`/`terraformPlanDestroy` steps, may always run. Otherwise a push
must be on the workspace's first configured branch; a pull request event or a
`terrakube plan|apply` comment on one may only run a plan-only template,
whatever its branch, because a fork's branch can share its name; and a release
starts, with the executor checking below that the released commit is on the
branch. A refused run starts no job and is logged at info level; a refused
comment command also gets a notice on the pull request. The check runs before
a PR apply command locks the workspace. In the executor, an apply or destroy
started by a webhook on a restricted workspace refuses a commit that is not an
ancestor of the configured branch's tip, fetching the branch or the history a
shallow clone lacks; a branch that cannot be fetched is a refusal, not a pass.

A matching trigger starts the normal run: `via` is `Github`, `Gitlab`,
`Bitbucket` or `AzureDevops`, `status=pending`, `refresh`, `plan_changes`, the
trigger template and its `tcl`, the delivery commit in `commit_id` and the
branch in `override_branch` (`refs/tags/:tag` for a release), followed by the
plan, approval and apply steps (or the trigger template's own TCL flow, see the
executor contract) and the executor queue. Bitbucket's author is the
push commit's email (`Name <email>`), Azure's the `pushedBy`/`createdBy`
display name. That actor is stored as the run's `created_by` after upstream's
audit normalization (#3704): control, format and separator characters are
dropped, the value is trimmed and capped at 128 UTF-16 units without splitting a
surrogate pair, and an actor that normalizes to nothing leaves `created_by`
unset. The provider delivery id (`X-GitHub-Delivery`,
`X-Gitlab-Event-UUID`, `Idempotency-Key`, or the SHA-256 of the body when none
is sent) is stored in `webhook_delivery`; a repeat is answered `200` without a
second run, matching upstream's v2 delivery dedupe. Accepted deliveries are
pruned after 30 days. Internal failures answer `500` and forget the delivery id
so the provider's retry is processed.

Divergence: upstream's v1 receiver does not compare the payload repository, does
not deduplicate, and reports an unknown webhook as `500`; this receiver
acknowledges unknown ids and mismatches with `200` for the provider's sake, as
the issue requires. Bitbucket Server webhooks are not registered (Cloud only);
a delivery from one is still parsed if it reaches a registered callback.

### Pull-request comment commands

Source: `WebhookService.handlePrCommentCommand` and `PrCommentService` in
2.34.3, plus `job.pr_number`/`pr_comment_id`/`command_comment_id`/
`pr_apply_enabled`/`pr_comment_error`.

A GitHub `issue_comment` with `action=created` on an issue that has a
`pull_request`, a GitLab `note` whose `noteable_type` is `MergeRequest`, or a
Bitbucket `pullrequest:comment_created`, whose body is `terrakube plan` or
`terrakube apply` (trimmed, case-insensitive, followed by end or a space) is
reduced to a `PULL_REQUEST` delivery with `IsComment` set, the PR/MR number and
the commanding comment id. GitHub's payload lacks the branch and head commit, so
they (and the changed files) are read from `GET /pulls/{n}` and
`/pulls/{n}/files`; GitLab's note and Bitbucket's comment carry the source
branch and commit. A comment matches only a trigger with
`pr_workflow_enabled`; the command then overrides the trigger event.

`terrakube plan` starts a run with the matching trigger's template,
`auto_apply=false`. `terrakube apply` requires both `pr_workflow_enabled` and
`pr_apply_enabled`, uses the workspace's `default_template`, sets
`auto_apply=true`, locks the workspace with the description
`Locked by PR #<n> apply`, and records `command_comment_id`; when apply is
disabled the pull request receives a notice instead of a run. Before the
workspace is locked, the comment author is checked against the repository, as
upstream's `PrApplyAuthorizationService` does: GitHub
`GET /repos/{owner}/{repo}/collaborators/{login}/permission` and Bitbucket Cloud
`GET /workspaces/{workspace}/permissions/repositories/{repo}?q=user.uuid="…"`
need `admin` or `write`; GitLab
`GET /projects/{id}/members/all/{userId}` needs Developer (access level 30) or
higher. A refused or unreadable check posts a notice and starts no run; an
unreadable check includes a missing author id, which is why GitLab notes and
Bitbucket comments keep the author's provider id. Azure DevOps has no check
yet: its apply comments keep working and are logged. The result
dispatcher clears that lock once the apply comment is posted, and only when the
description still matches, so a manual lock is left alone. A pull-request
(non-comment) delivery records `pr_number` only when its trigger opted into the
workflow.

`internal/prcomment` claims terminal PR runs that have no result comment
(`pr_comment_id IS NULL`; the `posting` claim is reclaimable after five
minutes and a failure retried after ten) and posts the result with the
workspace's VCS connection. A plan comment updates the most recent previous
plan comment on the same PR (same workspace, `auto_apply=false`) instead of
posting a new one; an apply comment is always new. The comment has upstream's
shape: `## Terrakube Plan Output` / `## Terrakube Apply Output`, workspace,
status, run link, the Terraform summary line, the resource-changes table read
from the archived plan JSON (capped at 50 rows), the structured policy
guardrails table, and the console output in a `<details>` block truncated at
60000 characters. A `|` in a table value is escaped as `\|`, so a `for_each`
key such as `grants["WH|ROLE"]` stays in its cell. `pr_comment_error` records
the last failure. GitHub, GitLab
and Bitbucket Cloud are supported; Azure DevOps result comments are not.
GitHub and GitLab also react to the command comment with eyes when it is
accepted and with a checkmark or cross when the run completes (`eyes`, then
`+1`/`-1` on GitHub or `white_check_mark`/`x` on GitLab); a reaction failure
is logged and never blocks the run or its result comment. Bitbucket Cloud has
no comment-reaction API and ignores reactions, as upstream does.

A finished run that a webhook started also publishes its state to the
workspace's VCS, as upstream's `ScheduleJob.updateJobStatusOnVcs` does; runs
started in the UI, the CLI or by a schedule are skipped. The status dispatcher
claims each run once through `job.commit_status_date` and posts the mapped
state (`success`/`failure`/`error` on GitHub, `success`/`failed` on GitLab,
`succeeded`/`failed`/`error` on Azure DevOps) with upstream's description
("Your task has been completed successfully." and so on, plus the run
summary), the context `Terrakube - <org> - <workspace>` (Azure uses
`<org>-<workspace>` with genre `Terrakube`) and the run's UI URL. A GitLab
post is retried three times, one second apart, on a 5xx or a dropped
connection; a 4xx is final. Bitbucket gets no status, matching upstream's
provider switch.

### Webhook receiver — `/webhook/v2`

Source: `plugin/vcs/RepoWebhookService.java`, `WebHookController.java` and the
`repo_webhook`/`repo_webhook_delivery` tables in 2.34.3.

`POST /webhook/v2/:repoWebhookId` is the callback registered for the shared
repository hook. The caller is authenticated with the row's `webhook_secret`:
GitHub's `X-Hub-Signature-256` HMAC over the raw body, GitLab's
`X-Gitlab-Token`, Bitbucket's `X-Hub-Signature`, or Azure DevOps's
`X-Terrakube-Token`; a missing or wrong value is `401`. The payload is reduced
to the same `PUSH`/`PULL_REQUEST`/`RELEASE` delivery as v1 and its repository
must equal the shared hook's normalized URL. Every workspace whose `webhook` row
is `migrated_v2` on that repository is checked in turn and each matching
trigger starts its own run, so one delivery can start runs in several
workspaces.

Each accepted delivery is stored in `repo_webhook_delivery` with the payload and
headers, its status set to `DISPATCHED` (or `FAILED` with `last_error`), for
debugging and retry. Unlike upstream, dispatch is synchronous and there is no
retry poller, so a provider retry is a new delivery; the ledger is not exposed
through JSON:API or GraphQL. Bitbucket pushes with several changes start one run
per changed branch or tag, as upstream #4064 does; v1 keeps its single-run
behaviour and prefers a branch change. Azure DevOps shared hooks are a
divergence: upstream registers shared hooks for GitHub, GitLab and Bitbucket.
Azure DevOps subscriptions are recreated on every save because their event set
cannot be changed in place, and their `httpHeaders` carries the shared secret.

### Terraform login — `/oauth`

Source: `api/.../plugin/token/login/OAuthBrokerController.java`,
`CliLoginService.java`, `DexExchangeClient.java` and `PkceUtil.java` in 2.34.3.

Off unless `TERRAKUBE_TERRAFORM_LOGIN_ENABLED=true`; it then needs
`TERRAKUBE_DEX_ISSUER_URL`, `TERRAKUBE_DEX_CLIENT_ID`, `TERRAKUBE_PAT_SECRET`
and `TERRAKUBE_PUBLIC_URL`. The Dex client must be public and list
`<public URL>/oauth/callback`; the CLI's loopback redirects are intercepted by
the broker, so they need no registration. `terraform login` reads the flow from
`login.v1` in `/.well-known/terraform.json`.

- `GET /oauth/authorize?client_id=terraform-cli&redirect_uri=…&response_type=code&code_challenge=…&code_challenge_method=S256&state=…`
  → `302` to Dex with the broker's own PKCE challenge. `client_id` must be
  `terraform-cli`, the method S256, and `redirect_uri` must be
  `http://{localhost,127.0.0.1,[::1]}:10000-10010/login` with no query,
  fragment or userinfo; anything else is `400`.
- `GET /oauth/callback?code=…&state=…` exchanges the code at Dex and redirects
  the browser to `/oauth/consent`. The `id_token` is verified like a UI bearer
  token with the Dex client as the required audience. `error=access_denied`
  redirects straight to the CLI loopback with `error=access_denied&state=…`.
- `GET /oauth/consent` renders the consent page (signed-in email, token name,
  days). `POST /oauth/consent` is form-urlencoded with `decision`
  (`approve`/`deny`), `days` and `name`; it requires a same-origin
  `Origin`/`Referer` and the signed `tk_cli_login` cookie, then redirects to the
  loopback with `code=…&state=…` or `error=access_denied&state=…`.
- `POST /oauth/token` (form-urlencoded `grant_type=authorization_code`, `code`,
  `code_verifier`, `redirect_uri`, `client_id`) → `200
  {"access_token","token_type":"Bearer","expires_in"}`; bad input is `400
  {"error":"invalid_grant"}`. The one-time code is stored SHA-256 hashed,
  expires after 60 s and can be redeemed once.
- Sessions live in `cli_auth_session` for 10 minutes with the upstream statuses
  (`PENDING_IDP`, `PENDING_CONSENT`, `CODE_ISSUED`, `EXCHANGED`, `DENIED`,
  `FAILED`); expired rows are pruned when the next login starts.
- The issued token is an ordinary personal access token with `source`
  `CLI_LOGIN` and `createdBy` set to the authorizing user. Days default to 30
  and are capped at 365 (`TERRAKUBE_TERRAFORM_LOGIN_DEFAULT_DAYS`,
  `TERRAKUBE_TERRAFORM_LOGIN_MAX_DAYS`).
- `tk_cli_login` is an HMAC-SHA256 cookie over the session id, keyed with
  HKDF-SHA256 of the PAT secret, `Path=/oauth`, `HttpOnly`, `Secure`,
  `SameSite=Lax`.

Verified with `tofu login localhost:8443` against a local Dex v2.44: the CLI
picked port 10004, the broker redeemed the Dex code, the token was stored and
then accepted by `/api/v1`, `/graphql/api/v1` and the PAT list.

### Verified against a live upstream (2026-11-20)

Captured from `azbuilder/api-server:2.34.3`; the responses are in
`docs/upstream/rest/` and the differences are listed there. What matters:

- `GET /organization` matches: id plus `name`, `description`, `disabled`,
  `executionMode`, `icon`, which is all the UI's organization list reads
  (`listOrganizations` in `organizationService.ts`).
- Unknown paths answer `404 {"errors":[{"detail":"Unknown collection <name>"}]}`;
  ours matches. A malformed id is `400 {"errors":[{"detail":"Invalid value: ..."}]}`;
  a well-formed id that does not exist is a 404 whose detail text differs from
  upstream's `Unknown identifier <id> for organization`.
- We are a superset in two places: `organization` accepts page parameters
  (upstream answers 400 `Cannot paginate organization`) and our error objects
  carry `status` and `title` as well as `detail`.
- Every organization carries Elide's sixteen to-many relationships (`agent`,
  `collection`, `globalvar`, `job`, `module`, `notificationConfiguration`,
  `policyExemption`, `policySet`, `project`, `provider`, `ssh`, `tag`, `team`,
  `template`, `vcs`, `workspace`), each with its id list even in the collection
  (verified against `docs/upstream/rest/organization-list.json`);
  `include=module` replaces the `module` ids with the included ones. The
  workspace carries `organization`, `project`, `vcs`, `ssh` and `agent`, and
  its `/relationships/{relation}` PATCH route exists for those four.
- `fields[type]` is honoured: only the named attributes and relationships are
  returned, a parameter for another type removes both entirely, and an empty
  parameter leaves neither member, as a live 2.34.3 does. A name we do not
  implement is dropped; upstream answers `400 organization does not contain
  the fields: [name]`, but it knows attribute sets we do not model yet and
  refusing a field the UI asked for would break the screen.
- Upstream answers an unauthenticated request with **401 and an empty body**. A
  client must use the status code, not the body.
- Runs: `job` is read and PATCHed with the upstream attribute set (35 keys,
  including the dispatch and PR columns we do not have yet, as null). PATCH
  answers **204 with no body** like upstream, accepts its status enum, rejects
  anything else with `400 Invalid value: ...`, and refuses `approved` unless the
  job is `waitingApproval` (409). The status field is approve-only upstream: the
  plan role cannot move a run, cancelling included, so a plan-only member gets
  **403 UpdatePermission Denied**. Approving or rejecting a job whose flow names
  an approval `team` also needs one of the caller's groups to match that team
  (the instance owner is exempt), and approving a flow that destroys needs
  `destroyJob`. An approval records `approved_by`/`approved_at` and puts the
  job back in `pending` (`ApproveJob`), then re-queues it so the executor runs
  the approval step's `commands` and the rest of the flow; every other status
  uses the same `UpdateJobStatus` path as the TFE discard action, so
  `jobstatus.Wrap` still publishes to subscriptions. When that publish fails,
  the leader's wake sweep republishes a decided run whose approval step is
  still pending after five idle minutes, so the decision is not lost to a
  Redis outage; a duplicate message for a run already in hand is discarded by
  the executor's job lock.
- A run is started with `POST /organization/{id}/job`, the route the UI's
  "Run now" dialog calls. The body names the workspace relationship and the
  template, and may carry `overrideBranch`, `commitId`, `targetAddrs`,
  `replaceAddrs` and `via`. The caller needs `planJob` on the workspace — not
  `manageJob`, because an approve-only grant must not queue runs — and gets
  upstream's `CreatePermission Denied` otherwise. Like upstream's
  `JobRunRightsHook`, a template that destroys with no approval step before it
  needs `destroyJob`, and on a workspace with `requireApproveToApply` a
  template that applies with no approval step before it needs `approveJob`;
  both answer `403` with upstream's `JobRunRights` text. A run that waits at an
  approval step stays queueable by a plan-only member, and deciding that
  approval still needs `approveJob` (and `destroyJob` for a destroying flow).
  The same `WorkspaceBranchPolicy` rule as upstream refuses a run that can
  change infrastructure from another branch or with a pinned commit (`403`);
  a plan-only template may run on any branch. The API creates the row, seeds
  the template's steps and publishes the job to the executor.
- Workspace PATCH answers **204 with no body**, for attributes and relationships
  alike, as upstream does. `relationships.project` is stored on create and
  update; an id that does not exist is `404 Unknown identifier <id> for project`
  and a project from another organization is `403 Project does not belong to the
  workspace organization`. `relationships.vcs`, `.ssh` and `.agent` are validated against their
  tables for both create and update: an unknown id is `404 Unknown identifier
  <id> for vcs|ssh|agent`, and one from another organization is `403`. The same four relations have a
  `PATCH /organization/{id}/workspace/{id}/relationships/{relation}` route, the
  one the UI's settings screens call; `moduleSshKey` and `sharedIds` are stored
  as attributes. `projectRemoteState` is stored too, and an update is refused
  with `400` when both sharing scopes are on, when project sharing is turned on
  without a project, or when a newly listed `sharedIds` workspace is already in
  the same project (upstream #3939).
- The recordings are replayed by `internal/api/upstream_contract_test.go`, so an
  attribute rename fails `make check` for every replayed capture; a deferred one
  keeps its reason in that test. They are regenerated with
  `scripts/upstream-capture/` against a new upstream tag; a capture that is
  neither replayed nor deferred with a reason fails the build.

### Implemented resources

| Resource | Routes |
| --- | --- |
| organization | `GET/POST /organization`, `GET/PATCH/DELETE /organization/{id}` |
| project | `GET/POST /organization/{id}/project`, `GET/PATCH/DELETE /project/{id}`, `GET/PATCH/DELETE /organization/{id}/project/{id}`, `GET /project/{id}/workspace` |
| workspace | `GET/POST /organization/{id}/workspace`, `GET/PATCH/DELETE /workspace/{id}`, and the same pair under `/organization/{id}/workspace/{id}` |
| variable | `GET/POST /workspace/{id}/variable`, `GET/PATCH/DELETE /variable/{id}`, and the same under `/organization/{id}/workspace/{id}/variable[/{id}]` |
| job | `GET/POST /organization/{id}/job`, `GET/PATCH /organization/{id}/job/{id}` |
| globalvar | `GET/POST /organization/{id}/globalvar`, `GET/PATCH/DELETE /organization/{id}/globalvar/{id}` |
| operations | `POST /operations` — JSON:API atomic `add`/`update`/`remove` for workspace and webhook resources |

`project` carries upstream's audit attributes (`createdDate`, `createdBy`,
`updatedDate`, `updatedBy`); creates and updates record the authenticated
caller's email, and rows created through the TFE API record `tfe-api`, like the
run history.

The organization-scoped workspace and variable routes exist because the React UI
uses them; a resource reached through the wrong organization answers 404, and a
variable from a sibling workspace is not reachable through another workspace's
path. `GET /workspace/{id}?include=variable,organization,project` returns those
in `included`, and `relationships.variable` carries the identifiers. Other
`include` names are ignored rather than failing the request, because the UI sends
relationship names whose tables do not exist yet.

Organization `globalvar` rows are inherited by every executor run in the
organization; a workspace variable with the same key in the same category wins,
which is upstream's `putIfAbsent` order. A sensitive global's value is omitted
from every response, including the create response, as upstream does. Duplicate
keys are `409`; upstream's lifecycle hook throws and Spring answers `500`, a
bug recorded in the captures rather than copied.

`action` is the catalog behind the workspace resource drawer and Settings >
Actions. Ids are the editor's slugs (`terrakube.open-ai`), not UUIDs; the list
answers the UI's `filter[action]=active==true;type=in=(...)` expression, reads
are open, and writes exist because the UI's editor sends them (upstream
restricts writes to superusers, as this API does). Creating does not
set `createdBy`/`updatedBy` because a static token carries no user identity, so
they are null; timestamps are set.

`collection`, `item` and `reference` are the Settings > Collections screen and
the read-only "Collection Variables" table on the workspace page. A collection
belongs to one organization and lists its items and references; a reference
binds a collection to a workspace in the same organization, and
`GET /reference/:id/collection?include=item` is the read the workspace page
makes for each reference. Missing required attributes answer upstream's `409`
data-integrity conflict (its Elide/primitive behaviour), an invalid category is
`400`, and a collection created without `priority` gets `0` as upstream does.
Upstream gates collection writes on a team's `manageCollection` permission,
and this API enforces the same one.
`GET /workspace/:id?include=reference` now emits the reference relationship and
`included` rows, and workspace resources carry the audit attributes and
`lastJobDate` upstream serialises.

`ssh` is the Settings > SSH Keys screen and the workspace SSH picker: list, get,
create, patch and delete under `/organization/:id/ssh`. The private key is
write-only — requests accept `privateKey`, but no response echoes it, as
upstream's `read private key` permission hides it. `agent` is the self-hosted
agent pool the Agents screen and the workspace picker use: list, create and
delete. Upstream requires no attribute beyond the JSON:API `type` on either, so
a key without a name is accepted with `name: null`; agent writes are owner-only
and ssh writes need `manageVcs`, as upstream. `GET /workspace/:id?include=ssh,agent` now emits both `included` rows. Deleting
a key or pool a workspace still points at answers upstream's data-integrity
`409` rather than leaving a dangling id. The ssh private key and variable
values are encrypted at rest; see Database below.

`team` is the Settings > Teams screen and the name the access and project-access
entries carry: list, get, create, patch and delete under
`/organization/:id/team`. `name` is the only required attribute (missing or null
answers upstream's `409`); every permission is a boolean, missing ones default to
false except `destroyJob`, which defaults to true as upstream does. `role` is a
free string upstream does not validate, and null is accepted. Upstream gates
team writes on superuser, as this API does.

`notificationConfiguration` is the Settings > Notifications screen. A
configuration is organization-wide or workspace-scoped (created under
`/organization/:id/workspace/:workspaceId/notificationConfiguration`, which
fills both ids); `name`, `channelType` and `destinationUrl` are required and a
missing or null one answers upstream's `409`. `channelType` is
`SLACK|TEAMS|WEBHOOK`; `messageStyle` is `DETAILED|SIMPLE` and defaults to
`DETAILED`; `active` defaults to true. `signingSecret` is write-only: it is
never returned, and PATCHing null clears it. Triggers live at
`/notification_configuration/:id/triggers` (create) and
`/notification_configuration/:id/triggers/:triggerId` (delete); `jobStatus` is
required (`409`) and is upstream's `JobStatus` enum (`400 Invalid value: x`).
`PATCH /notification_configuration/:id/relationships/templates` replaces the
"applies to these templates" set wholesale; an empty list means every template,
and an unknown template is `404`, as upstream. Deleting a configuration cascades
its triggers and template links. Every configuration carries upstream's
`organization`, `policySet`, `templates`, `triggers` and `workspace`
relationships filled with resource identifiers, the last `data:null` for an
organization-wide configuration. An unknown attribute in a create or PATCH
answers **404 `Unknown attribute <name> in notification_configuration`**, as
upstream. Real delivery (#155) is driven by
`notification_outbox`: every job status update
writes one row per matching configuration in the same statement, so a crash
cannot lose it. A configuration matches when it is active, is workspace-scoped
to the run's workspace or organization-wide, has a trigger naming the new
status, and its template filter is empty or contains the job's
`templateReference`; the `(job, configuration, status)` triple is unique, so a
repeated status is a no-op and a `SKIPPED` row leaves room for a later genuine
occurrence. The leader replica keeps the outbox bounded with a daily sweep that
deletes `SENT`, `FAILED` and `SKIPPED` rows older than 90 days, upstream's
default; the window is not configurable here. A `failed` row is held for 90 seconds and dropped as
`SKIPPED` if the job's live status moved on by delivery time (a lost
API-to-executor dispatch response flips it briefly before the executor's
callback corrects it). Every API replica drains the outbox at its own pace: a
claim is `PENDING -> SENDING` with `SKIP LOCKED`, delivery happens outside any
transaction, and the result is keyed on the attempt's `lastAttemptAt`. Slack,
Teams and webhook failures retry with 1 minute then 5 minute backoff (a
server-supplied `Retry-After` wins) up to 3 attempts; a 4xx other than 429, an
invalid payload or the attempt limit is terminal `FAILED`; a row stuck in
`SENDING` for 5 minutes is reclaimed for retry, or failed at the limit. The
payload column exists for schema parity but stays null: the payload is rendered
at delivery time from the live job, workspace, organization and configuration.
The one exception is a policy-violation notification, which stores the rendered
payload because its reason lives in the evaluation, not in a step's output; the
dispatcher delivers a stored payload verbatim.
Delivery history is `GET /notification/v1/workspace/:id/deliveries?limit=10`,
which returns a raw (non-JSON:API) array of
`{id, jobId, configurationName, channelType, status, attemptCount,
lastAttemptAt, lastError, createdDate}`; a malformed or out-of-range `limit` is
`400` (capped at 100). `POST /notification/v1/workspace/:id/deliveries/:deliveryId/retry`
re-arms a `FAILED` row to `PENDING` and answers `200`, `404` for an id outside
the workspace and `409` for a row that is not failed. Reading needs workspace
membership; retrying needs `manageWorkspace`. The two test sends are
implemented (#153): `POST /notification/v1/configuration/:id/test` and
`POST /notification/v1/organization/:org/configuration/test` (raw
`channelType`, `destinationUrl`, `signingSecret`) render the same payload as a
delivery with job `0`, status `completed`, workspace `(test notification)` and
no run/workspace URL. Success is `200`, a delivery failure `502`, an invalid
channel or body `400`, and an unknown configuration or organization `404` here
(upstream's permission check fails closed with `403` for an unknown id, but the
notification routes in this API answer `404`); neither send persists a
configuration or delivery row. The payload builders and senders are
implemented (#154): Slack gets Block Kit cards with a coloured attachment for
`DETAILED` and a one-line top-level `text` for `SIMPLE`; Teams gets adaptive
cards (1.4) with a fact set and an optional View Run action; a generic webhook
gets a flat JSON body (`organization`, `workspace`, `jobId`, `status`, `runUrl`,
`workspaceUrl`, `commitId`, `failureReason`, `configurationName`, absent values
null), signed with
`X-Terrakube-Signature: <lowercase hex HMAC-SHA256 of the raw body>` when
`signingSecret` is set. Sends time out after 30s (10s to connect), never follow
redirects, treat 2xx as success, 4xx other than 429 as terminal, and 429/5xx or
network failures as retryable while honouring `Retry-After` (delta seconds or
HTTP-date); Slack additionally treats a 2xx body other than `ok` as terminal.
Destinations resolving to loopback, link-local, private, CGNAT
`100.64.0.0/10`, unspecified or multicast space are refused on every send
(upstream's `blockPrivateNetworks` default). Writes need `manageWorkspace`, as
upstream.


`template` is the Settings > Templates screen and the source of the workspace's
`defaultTemplate`: list, get, create, patch and delete under
`/organization/:id/template`. Upstream requires no attribute beyond the
JSON:API `type`, so an empty `attributes` object answers `201` with nulls; an
unknown id is `404` and a malformed one `400 Invalid value: x`. Deleting a
template leaves `workspace.default_template` alone, as upstream does (no foreign
key). Creating a workspace carries its `defaultTemplate` (the template id) and
nothing else: upstream does not validate the id, so a nonexistent template is
stored and echoed, and upstream has no template versions at all. This API
behaves the same; changing the template is an ordinary workspace PATCH, never
automatic. Upstream gates writes on a team's `manageTemplate` permission, and this
API enforces the same one. An unknown attribute in a create or PATCH answers
**404 `Unknown attribute <name> in template`**, as upstream.

`provider` is the Settings > Registry provider list and the workspace
provider picker: list, get, create, patch and delete under
`/organization/:id/provider`, with versions at
`.../provider/:id/version[/:versionID]` and platform implementations at
`.../version/:versionID/implementation[/:implementationID]`. A provider carries
`name`, `description`, `imported` and `registryNamespace`; a version carries
`versionNumber`, `protocols`, `status` (`active|deprecated|removed`, default
`active`) and `deprecationMessage`; an implementation carries the platform and
download metadata the registry serves. `GET .../provider?include=version` and
`.../version.implementation` fill `included`; a provider always lists its
version ids, and a version its implementation ids. Deletes do not cascade:
the UI deletes implementations, then versions, then the provider. Resource
writes need a team's `manageProvider` permission, as upstream. Missing required
attributes answer upstream's `409` data-integrity conflict and an unknown
`status` answers `400 Invalid value: x`; duplicate names and versions are `409`
here where upstream's uncaught Spring constraint answers `500`, a bug recorded
in the captures rather than copied.

`module` is the Settings > Registry module list and the module picker: list,
get, create, patch and delete under `/organization/:id/module`, with versions at
`.../module/:id/version/:versionID` (created by the refresh poller, so only
`GET` and `PATCH` are exposed). Attributes are `name`, `description`, `provider`,
`source`, `folder`, `tagPrefix`, `latestVersion`, `downloadQuantity`, the audit
fields and a computed `registryPath` (`<organization>/<module>/<provider>`).
`include=vcs,ssh,version` fills `included`, and the `vcs`/`ssh` relationships
accept a same-organization id (`404` otherwise). `GET /organization/:id?include=module`
fills `included` with the organization's modules, which is the read the module
import wizard makes before offering to import a module that already exists. The provider attribute must
match upstream's `^[A-Za-z0-9]{1,64}$`, with its exact `400` message; missing
required attributes answer `409`, and an invalid module-version status answers
`400 Invalid value: x`. Deleting a module cascades its version rows. Writes need
a team's `manageModule` permission, as upstream. The module row carries
upstream's nullable `github_app_token_id` link to `github_app_token`.

The refresh poller runs inside the API process every
`TERRAKUBE_MODULE_REFRESH_INTERVAL` (default `15m`; `0` disables it). It runs
`git ls-remote --tags <source>`, so the host needs the `git` binary (`ssh` too
when a module uses an SSH key), and records one `module_version` per tag that
normalizes to a SemVer version: the configured `tagPrefix` is stripped, then a
leading `v`, then the remainder must be a full SemVer (`1.2.3`, `1.2.3-rc.1`,
`1.2.3+build`). An annotated tag's peeled commit is stored in `commit`; two
tags that normalize to the same version are a collision and are skipped, as
upstream's `ModuleRefreshWorker` does. Existing versions are never rewritten,
so a `removed` or `deprecated` status survives a refresh. `latestVersion` is
recalculated after each successful refresh as the highest non-removed SemVer
version, or `Version pending` when none exists. Failures are logged per module
and do not stop the other modules. The poller supplies the module's VCS
credential the way upstream's `ModuleRefreshJob` does: the stored access token
for GitHub OAuth, GitLab, Bitbucket and Azure DevOps, an Azure DevOps token
minted from the Azure default credential chain on each call for `AZURE_SP_MI`,
a GitHub App installation
token minted for the repository when the connection has a private key and no
token, and an SSH key written to a temporary `0600` file for the module's `ssh`
relationship. Credentials are passed through git's environment rather than its
command line; a module with both relationships uses SSH, as upstream does.

The module registry protocol is served by the API at
`/terraform/modules/v1`, matching upstream's `ModuleWebServiceImpl` paths. The
optional `cmd/registry` service serves the same module and provider protocols,
the public registry proxy and a registry-host discovery document
(`modules.v1`, `providers.v1` and `login.v1`) for a split deployment that routes
the upstream `terrakube-registry` host separately:

- `GET /{organization}/{module}/{provider}/versions` answers
  `{"modules":[{"versions":[{"version":"1.2.3"}]}]}` with
  `Cache-Control: no-cache, private` and `Vary: Authorization`. Removed
  versions are omitted; an unknown module or provider answers the same empty
  list; an unknown or unauthorized organization answers `403`.
- `GET /{organization}/{module}/{provider}/{version}/download` answers `204`
  with `X-Terraform-Get` and `Access-Control-Expose-Headers`, and increments the
  module's `downloadQuantity`. The URL points at the archive endpoint and
  carries a ticket when `TERRAKUBE_INTERNAL_TOKEN_SECRET` is set.
- `GET /download/{organization}/{module}/{provider}/{version}/module.zip`
  serves the archive as `application/octet-stream`. The archive is built on
  first use by cloning the version's `gitTag` at depth 1 with the local `git`
  client, dropping `.git`, packing the module's `folder` (or the repository
  root), and caching it in object storage under
  `registry/modules/<organization>/<module>/<provider>/<version>/module.zip`.
  An unknown or removed version is `404`.
- Authentication is the API bearer token, or a ticket on the archive URL. The
  ticket is upstream's `ModuleDownloadTicketService` format,
  `<expiry>.<hex HMAC-SHA256("<path>/<expiry>")>`, keyed by the base64url
  `TERRAKUBE_INTERNAL_TOKEN_SECRET` and valid for five minutes. A valid ticket
  is accepted without a bearer token, because Terraform does not forward the
  registry credential to `X-Terraform-Get`. Without the secret the archive
  endpoint requires the bearer token.
- `GET /{organization}/{module}/{provider}/{version}/details?submodule=` reads
  the version archive and returns the detail page upstream's
  `ModuleInspectorService` builds: `submodules`, `variables`
  (`name`, raw `type` and `defaultValue`, unquoted `description`),
  `outputs` (`name`, unquoted `description`), `resources` (`type`, `name`), and
  `readme` (null when absent). The root module reads only its top-level `.tf`
  files; a submodule reads everything under `modules/<name>/`. Submodule names
  are sorted, only `modules/<name>/` entries count, and `.`/`..` segments are
  not submodules. Unknown modules, versions and submodules answer `404`; an
  archive whose extracted HCL or README exceeds 4 MiB per file or 32 MiB total
  answers `422`. The response is `Cache-Control: no-cache, private` with
  `Vary: Authorization`.
- The UI reads `REACT_APP_REGISTRY_URI` as the API's public URL, so its module
  details call reaches `/terraform/modules/v1/...`.

Divergences: the archive is built in the API process rather than the separate
registry service, and the inspector reads the archive from object storage on
each request instead of upstream's Redis cache. An invalid version path answers
`404` here; upstream's unchecked `IllegalArgumentException` answers `500`.

The provider registry protocol is served by the API at
`/terraform/providers/v1`, matching upstream's `ProviderWebServiceImpl`:

- `GET /{organization}/{provider}/versions` answers
  `{"versions":[{"version":"1.0.0","protocols":["5.0"],"platforms":[{"os":"linux","arch":"amd64"}]}]}`
  with `Cache-Control: no-cache, private` and `Vary: Authorization`. Removed
  versions are omitted. Deprecated versions are listed and summarized in a
  top-level `warnings` array using upstream's one-line text, capped at five
  listed versions. An unknown provider answers an empty list; an unknown or
  unauthorized organization answers `403`.
- `GET /{organization}/{provider}/{version}/download/{os}/{arch}` answers the
  platform descriptor Terraform needs: `protocols`, `os`, `arch`, `filename`,
  `download_url`, `shasums_url`, `shasums_signature_url`, `shasum` and
  `signing_keys.gpg_public_keys` (`key_id`, `ascii_armor`, `trust_signature`,
  `source`, `source_url`) taken from the `implementation` row. A missing
  provider, version or platform, and a removed version, answer `404`.
- The archive, `SHA256SUMS` and its detached signature are fetched from the
  URLs stored on the implementation row; the API does not proxy or verify
  them. Terraform checks `shasum` and the signature itself.

The UI's module and provider browser searches the public registry through
`/registry/v1` (`PublicRegistryProxyController`), on the API origin and with
the caller's token: `GET /providers?q=&limit=` (default 20),
`GET /modules?q=&limit=`, `GET /providers/{namespace}/{name}[/{version}]`,
`GET /providers/{namespace}/{name}/versions` and
`GET /providers/{namespace}/{name}/{version}/download/{os}/{arch}`. Requests go
to `https://registry.terraform.io` (overridable in tests), with a 30-second
timeout and a 16 MB response cap. Provider search asks the v2 API
(`/v2/providers?filter[name]=`) and maps the JSON:API answer to the v1 shape the
UI expects (`providers`, `meta` with `limit`, `current_offset`, `next_offset`,
relative provider logos made absolute); the other calls pass the upstream body
through. An upstream 4xx is passed through (an unknown provider stays `404`);
an upstream 5xx or a network failure answers **502**
`{"error":"The public registry is unavailable. Try again later."}`.

`policy_set` is the Settings > Policies list and editor: list, get, create,
patch and delete at `/policy_set` (root-level, as the UI calls it), with
attachments at `.../policy_set/:id/attachments[/:attachmentID]` and parameters
at `.../policy_set/:id/parameters[/:parameterID]`. Attributes are `name`,
`description`, `enforcementLevel` (`ADVISORY|SOFT_MANDATORY|HARD_MANDATORY`,
default `HARD_MANDATORY`), `shadowEnforcementLevel`, `overrideTeam`, `global`,
`repository`, `branch` (default `main`), `folder` (default `/`), `opaVersion`
and the audit fields; relationships are `organization`, `vcs`,
`notificationConfiguration`, `attachments`, `parameters` and `exemptions`.
`include=attachments,parameters,exemptions,vcs,notificationConfiguration` fills
`included`; the attachments list and item accept `include=workspace,project,tag`
and fill `included` with those targets, deduplicated. `GET /organization/:id/policySet` lists one organization's sets;
the root list is restricted to the caller's organizations. Deleting a set
cascades its attachments, parameters and exemptions, as upstream's JPA
orphanRemoval does. Deleting a workspace, project or tag also deletes the scope
rows that point at it: our foreign keys cascade, where upstream's JPA deletes
them in the service layer, so deleting an organization that owns a scoped set
works here. Writes need `managePolicies`; a `vcs` or notification
configuration from another organization is `403`. Missing required attributes
answer `409`, an invalid enforcement level `400 Invalid value: x`, an unknown id
`404`, and a malformed one `400 Invalid value: x`. The VCS usage count the UI
makes with `GET /policy_set?filter[policy_set]=vcs.id==...` is not filtered: the
root list ignores list parameters whole, the same caveat as the other
collections.

`policy_exemption` is the Settings > Policies exemption list and modal: list at
`/organization/:id/policyExemption`, create at `/policy_exemption`, and get,
patch and delete at `/policy_exemption/:id`. Attributes are `ruleId`,
`ticketReference`, `justification`, `expiresAt` and the audit fields;
relationships are `organization`, `policySet`, `workspace` and `project`.
`include=policySet,workspace,project` fills `included`. `ruleId`,
`ticketReference`, `justification`, `organization` and `policySet` are required.
A missing or blank `ticketReference` answers `400` `ticketReference is
required`; a missing `ruleId` or `justification` answers `400` with upstream's
missing-value detail; a missing relationship still answers `409`. The workspace
and project must belong to the exemption's organization (`403` otherwise).

Policy evaluation runs in the executor after a successful plan. The attached
sets are resolved cumulatively, as upstream's `PolicyResolutionService` does:
every set of the workspace's organization that is `global` or attached to the
workspace, its project or one of its tags. Each set is evaluated with
`opa eval --data <bundle> --data <lib> --data <inputs.json> --input <plan.json>
--format json data.terraform.analysis` (120 s timeout); `repository`/`branch`/
`folder` select the bundle, a set without `repository` reads the workspace
folder, and the VCS token authenticates an `https` clone. `policy_set_parameter`
rows become the `terrakube.inputs` data document. Active exemptions (`expires_at`
null or in the future) match on policy set and `rule_id`; an exempted violation
is removed from the blocking set and kept in the result with its ticket,
justification and expiry.

The aggregate is one `policy_evaluation` row per job and plan step, with
`status` (`PASSED`, `FAILED` for hard violations, `WAITING_APPROVAL` for soft
ones, `WARNING` for advisory-only), `passed_rules` (one per set that produced no
violation), `warning_rules`, the soft/hard and shadow violation counts, and
`storage_uri` pointing at the per-set JSON archived under
`policy-evaluations/<jobID>/violations.json`. The workspace's
`policy_compliance_status` becomes `COMPLIANT` or `NON_COMPLIANT`. The
`policy_evaluation` and `policy_override` tables mirror upstream's
`changelog-2.34.0-opa-policy.xml`; the `policy_override` columns and the
`policy_evaluation` row join are in place, and the override action is served
(below).

Approval is gated by the stored evaluations on every path: `POST
/runs/{id}/actions/apply`, the REST `PATCH /job/{id}` with `status=approved`, and
the executor's auto-apply. A hard violation can never be approved; an
evaluation that is `FAILED` with no counted violation means the policy engine
never ran and blocks; a soft violation blocks until an override row exists;
shadow and advisory results never block. A workspace with no attached set is
never evaluated and its compliance status stays `UNKNOWN`.

`GET /runs/{id}/policy-checks` lists the evaluations with upstream's attributes
(`scope`, `status` as `passed|soft_failed|hard_failed|overridden|errored`,
`actions.is-overridable`, `permissions.can-override`, `result` counts and
`status-timestamps`), and `GET /policy-checks/{id}` returns one.
`GET /policy-checks/{id}/output` returns upstream's text/plain summary (passed,
advisory, soft and hard counts, the override actor and justification, and the
overall status), answering `200` with "Policy evaluation not found." for an
unknown id as upstream does. These routes, and the override action, also accept
the signed-in user's token (Dex, personal or team token), because that is what
the UI sends; every other TFE route keeps the shared token or an internal
token. A user token may read a check when it is
a member of the run's organization or holds a workspace or project grant, as
upstream's `validateUserViewWorkspace` requires.

`POST /policy-checks/{id}/actions/override` records the override. The caller
needs a user token (`401` for the shared token, as upstream refuses a principal
that is not a JWT), must be a member of an `overrideTeam` configured on any
policy set of the organization or of a team that may manage the workspace
(`403` otherwise; the instance owner is always allowed), and the check must have
soft-mandatory violations and no hard ones (`400` otherwise, with upstream's
text). The body's `justification` defaults to `Overridden via CLI`; the actor is
the token's email, falling back to its name. The override is stored in
`policy_override`, the evaluation becomes `PASSED`, and the workspace
compliance is recomputed from the run's evaluations — upstream leaves the
workspace `NON_COMPLIANT` until the next evaluation, so this is a deliberate
extension. Repeating the call returns the recorded override instead of failing
on the unique `evaluation_id`. The check resource carries an `override`
relationship, and `include=override` adds the `policy-overrides` resource with
`overriddenBy`, `overriddenAt` and `justification`.

Deliberate differences from upstream: the executor writes the evaluation
directly to the database instead of posting it to `/context/v1`, and
`GET /context/v1/{jobId}` derives the document from those rows and from the
plan JSON archived beside each saved plan when no stored document exists. A job
with no stored evaluation or
archived plan answers upstream's PENDING body; otherwise the latest evaluation
is returned together with `planStructuredOutput` (real changes only, sensitive
values redacted, `changedSensitive` marking changed secrets), the
`terrakubeUI` marker and `noChangePlan`, keyed by plan step; `terraformOutputs`
is read from the state archived for the job, with sensitive values nulled. The
derived plan and outputs are cached for 30 seconds because the run page polls
the document. Reads use the same organization or workspace access as job logs
and accept the signed-in user's token, the shared token and the executor's
internal token. `jobDiagnostics` is derived from the top-level `diagnostics` of
the archived plan JSON, keyed by plan step: only `error` and `warning` entries
are kept, and a diagnostic's source range becomes its `file:line` `location`.
A plan that failed before writing its plan file therefore has none, where
upstream's live event parser would still report its errors. Once the apply step
is terminal, `applyStructuredOutput` is derived from the plan's resource
changes and the console lines terraform prints per resource: completed
resources are `applied` with their elapsed seconds, an in-flight resource on a
failed apply is `errored`, the rest are `not-started` (or `interrupted` for a
cancellation), and a successful apply marks everything applied. Output changes
stay plan-only. Live apply progress is not derived, so a running apply keeps
showing its log. `GET /context/v1/{jobId}/stream` is served as SSE: it pushes
each derivable plan view as soon as the archived plan JSON is readable and the
apply view once the apply step is terminal, in the run page's
`{phase, changes, jobDiagnostics}` shape, with a heartbeat, an `end` event on a
terminal run or after five minutes, and the same access rules as the read.
`POST /context/v1/{jobId}` replaces the stored document and
`POST /context/v1/{jobId}/patch` applies `{"revision": n, "set": {path:
value|null}}` entries newer than the stored revision; a full replace keeps
every revisioned entry, and both refuse a job outside pending, waitingApproval,
approved, queue, running, completed and noChanges with `409`. A stored document
is served sanitized by the read endpoint (plan/apply `before`/`after` values
nulled through their sensitive markers, sensitive output values nulled), and
the derived document is used only when none is stored. Writes accept the
executor's shared token and internal executor claims; a signed-in user cannot
write. The read-modify-write is serialized by an in-process lock plus a
per-job Postgres advisory lock, so concurrent writers on different replicas are
ordered (upstream uses a Redis lock).
The OPA binary follows
upstream's `OpaBinaryService`:
the policy set's `opa_version` (default `1.20.2`, the leading `v` optional and
anything but a semantic version rejected) is resolved from
`~/.terrakube/bin/opa/<version>/<os>_<arch>/opa`, then from the object-storage
cache at `opa/<version>/<os>_<arch>/opa`, then downloaded from
`openpolicyagent.org` with the GitHub releases URL as fallback, and cached back
to both. `TERRAKUBE_EXECUTOR_OPA` still names an explicit binary, and a failed
resolution logs a warning and falls back to `opa` on `PATH`; the default version
is not configurable (`ExecutorOpaDefaultVersion` is ignored) and the advisory
Redis upload lock is omitted, so two runners may fetch and upload the same
version once. Compliance is recomputed when a check is overridden.

Policy drift evaluation mirrors upstream's `PolicyDriftEvaluationJob`, but runs
from the leader's daily sweeper instead of a Quartz cron. A workspace is
eligible when it is not deleted or locked, has run before, has no active job,
has not had a drift run in the last 12 hours, and its latest completed non-drift
run has a plan step. It also needs an attached policy set and the plan JSON
archived by that run (`<plan key>.json`, next to the binary plan); the sweeper
skips a workspace without either and retries it on the next pass. At most five
drift runs are active at once and at most 100 are dispatched per sweep. The
dispatched job is `via=DRIFT` with a single `policyEvaluation` step 100; it
evaluates OPA against the archived plan without checking out the configuration
or running Terraform, fails on a hard violation, completes otherwise (there is
no approval step for a soft violation to wait on), and notifies as a normal
evaluation does. Because the job table has no `terraform_plan` column, the
drift job points at its source run with `triggered_by_job_id` and the executor
reads that run's plan JSON; upstream copies the plan URL onto the drift job
instead. The executor runs OPA for a `policyEvaluation` step when the job has a
source run and `via` is `DRIFT` or `UI`; other flows still treat the step as
already handled by the plan.

`POST /policy/v1/organization/:org/workspace/:ws/evaluation` queues the same
evaluation manually from the console. It answers `application/json` with
upstream's `{"message": ...}` errors: 400 for a malformed id, a deleted
workspace, or no completed non-drift run with archived plan JSON; 404 for an
unknown workspace or one in another organization; 409 for a locked workspace;
403 without `manageWorkspace` or `planJob` (owners excepted). Otherwise it
creates a `via=UI` `policyEvaluation` job pointing at the last completed run's
plan, queues it, and answers 202 with `{"jobId": "<id>", "status": "pending"}`.
Policy evaluations (`policy_override` cascades)
and their archived violations JSON are pruned after 90 days by the same daily
leader sweep as the notification outbox.

When a plan evaluation has hard or soft violations, the executor enqueues one
notification per violating policy set that names a notification configuration,
mirroring `PolicyNotificationService`: the row is written for
`waitingApproval` (the status the run takes next, unless it is a speculative
plan that finishes without approval), its webhook payload carries upstream's
reason (`Job N produced X hard violations and Y soft violations requiring
review.`), and the `(job, configuration, status)` unique index makes a retried
plan step idempotent. The payload is rendered when the violation is recorded,
because the reason is not in any failed step's output; the dispatcher delivers a
stored payload verbatim and renders status notifications at dispatch time. The
configuration is used even when it is inactive, as upstream does; a missing
configuration or a rendering failure is logged and never fails the run.

`federated` is the Settings > Federated credentials screen: list and create at
`/federated`, get, patch and delete at `/federated/:id`, and the claim
conditions at `/federated/:id/claims[/:claimID]`. A credential carries `name`,
`issuerUrl` and `audience`, all required; a claim carries `claimKey` and
`claimValue`. There is no organization relationship: upstream makes the
credential's `name` the team a matching token acts as, and the claims narrow the
match. Both resources are instance-level and superuser-only, which this API
enforces with the owner check on every method. A missing attribute answers
upstream's Elide constraint violation (`400`, `code: NotBlank`,
`source.pointer: /data/attributes/<name>`) rather than the policy resources'
generic `409`. Deleting a credential that still has claims answers `409 This
operation conflicts with data that already exists.`, as upstream's foreign key
does, so the UI deletes the claims first. An unknown id is `404 Unknown
identifier <id> for federated`, a claim addressed through the wrong credential
is `404 Unknown identifier [<id>] for claims`, and a malformed id is `400
Invalid value: x`.

An external OIDC token is verified against the registered credentials: its
`iss` and any `aud` select the candidates, every claim condition must hold (a
credential with no claims never matches), and the signature is checked against
the issuer's JWKS before it is accepted. A matching token acts as every
matching credential's `name` team, and its `sub`/`email`/`name` fill the
identity; the external token's own `groups` claim is ignored. Verification is
tried after the development token, PATs and Dex, so those tokens are
unaffected. Revocation is immediate because the credential table is read on
every verification; the key cache is per issuer and refetches on an unknown
kid. RSA (RS256), ECDSA (ES256/ES384/ES512) and Ed25519 (EdDSA) signing
keys are accepted, as the Dex validator does.

`schedule` is the workspace Schedules tab: list and create under
`/organization/:id/workspace/:id/schedule`, get, patch and delete under
`/organization/:id/workspace/:id/schedule/:scheduleID`. Attributes are `cron`,
`description`, `templateReference`, `enabled` (default `true`) and the audit
fields; the workspace is the only relationship. Writes need `manageWorkspace`,
as upstream's schedule checks delegate to its workspace check. A
`templateReference` must be a template in the workspace's organization: an empty
value is allowed, anything else answers `403` as upstream's security check does.
An unknown schedule is `404` and one reached through another workspace is also
`404`. Cron expressions are stored verbatim — upstream's create hook logs a
Quartz parse failure and still keeps the row — and an expression this API cannot
parse is logged once and skipped by the dispatcher.

The API dispatches schedules itself (upstream uses Quartz): every 20 seconds it
scans the elapsed seconds for matches, so a non-zero seconds field fires
regardless of tick phase, and creates an ordinary plan/approval/apply run with
`via=SCHEDULE`, `created_by=serviceAccount`, the schedule's `tcl` or its
template's body and the template reference. It skips a locked or deleted
workspace and a template that has left the workspace's organization, as
upstream's trigger does. Deleting a workspace disables its schedules, as
upstream's delete hook does.
Expressions are Quartz's six or seven fields (seconds first; one of
day-of-month/day-of-week must be `?`; weekdays are 1 = Sunday through 7 =
Saturday); the calendar extensions (`L`, `W`, `#`) and month/weekday names are
not supported and are skipped rather than guessed. Only one API replica
dispatches: it holds a Postgres advisory lock and the others retry every 30
seconds.

`runTrigger` is the workspace Run Triggers tab. The UI calls the collection at
the root: `GET/POST /runTrigger` and `GET/PATCH/DELETE /runTrigger/:id`.
Attributes are `enabled` (default `true`) and the audit fields; the
relationships are `sourceWorkspace`, `destinationWorkspace` and an optional
`template`. Both ends must be live workspaces of one organization, must differ,
and a template override must belong to that organization; a malformed shape is
`403`, as upstream's structural check answers. The `organization` is derived
from the destination and is not part of the API surface. Reads are open to every
member of that organization, and a caller outside it sees neither the edge nor
its place in the collection. Creating or changing an edge needs `manageWorkspace`
on the destination and membership on the source; only the instance owner may
repoint an existing edge, so a manager's `PATCH` of `sourceWorkspace` or
`destinationWorkspace` is `403 UpdatePermission Denied` while `enabled` and
`template` are accepted and answer `204`. A duplicate pair is `409`. The
organization's graph must stay acyclic: an edge that would close a loop is
`400`, as is a source workspace past 20 enabled outbound edges. Validation and
the write are serialized per organization with a Postgres advisory lock, so two
API replicas cannot each pass the check and then close a loop between them. `GET` accepts
`include=sourceWorkspace,destinationWorkspace,template`; the page's
`filter[runTrigger]=sourceWorkspace.id==X,destinationWorkspace.id==X` returns
both directions in one request. `DELETE` with a declared content type is `400`,
matching upstream Elide.

Dispatch is implemented by the API rather than Quartz. The same statement that
marks a job `completed` writes one `run_trigger_event` row when the workspace
has an enabled edge to a live destination, so a crash between the two cannot
lose the dispatch. A poller on the leader replica claims due rows and, for a run
that changed state, creates one ordinary plan/approval/apply job per edge with
`via=RUN_TRIGGER`, `created_by=serviceAccount`, the edge's template or the
destination's `defaultTemplate`, and `triggered_by_job_id` / `cascade_depth`
lineage. A plan-only run never fires, and an apply whose state serial and md5
match the previous history row does not either. A chain stops at cascade depth
10, the runtime net for a cycle that slipped past the write-time check. A
destination without a template, or with a template that has left the
organization, is skipped with a warning. Enqueue failures retry exponentially
(5s to 15min, 10 attempts), and a retry re-queues a still-`pending` dependent
instead of creating a second one. `PROCESSED` and `FAILED` events are pruned
after 90 days (upstream's default, not configurable here) by the leader's daily
retention sweep. Divergences: the lookback is the DB, not Quartz's job store,
and `TERRAKUBE_RUN_TRIGGER_DISPATCH_ENABLED=false` stops the worker from
starting downstream runs (upstream's `event-worker-enabled`). The completed
run still writes its event row, so events wait, unclaimed, until the worker is
re-enabled; upstream's separate `enabled` switch, which suppresses the write
itself, has no equivalent.

`POST /operations` implements the JSON:API atomic operations extension the UI
uses to create, update and remove workspaces and to save workspace webhooks.
It accepts `add`, `update` and `remove` (case-insensitive, as Elide's enum
parser is) for workspace hrefs and for the workspace webhook and event hrefs,
with the same media-type rule on `Content-Type` **and** `Accept` (`415`
otherwise). The success shape is upstream's `{"atomic:results":[{"data":…}]}`.
A failed batch answers `400` with upstream's array of per-operation containers:
the failed operation carries `detail` and `status`, earlier operations carry
"Subsequent operation failed.", and later ones carry "Operation not executed.
Terminated by earlier failure.". A workspace-name conflict is a precommit
lifecycle hook upstream, so it answers one JSON:API error with `409` instead of
the array. An unknown `op` fails parsing with one `400` JSON:API error before
any operation runs. Limit: other resource hrefs are not
modeled and answer a `400` container with `Unsupported href`; upstream would
apply the operation to any Elide resource.

Current limitations (the accepted 1.x set is in `docs/limits.md`):

- Filters, sorts and paging run in SQL for the organization, project, tag and
  workspace lists. Sortable attributes are `name` and `id` everywhere, plus
  `lastJobDate` on workspaces; modeled filter attributes are `name`,
  `description`, `id`, and for workspaces also `lastJobStatus`,
  `policyComplianceStatus`, `project.id`, `lastJobDate`, `workspaceTag.tagId`,
  `workspaceTag.value` and `job.status`. Other relationship filters are ignored,
  as is the `action` catalog, which keeps its own in-memory two-term parser. The organization list also
  applies the caller's membership restriction in the query, so `page[totals]`
  counts only visible rows.
- Authentication is a static bearer token (`TERRAKUBE_AUTH_TOKEN`), a Dex JWT
  with `TERRAKUBE_DEX_ENABLED=true`, a personal access token issued at
  `/pat/v1`, or a team token issued at `/access-token/v1/teams` (see above).
  Both token kinds carry the caller's groups, which drive the same permissions.
  Internal executor tokens are accepted only by the TFE, log and state
  endpoints, scoped to their workspace.
- `include=` is implemented for the relationships the UI reads: the workspace's
  `variable`, `job`, `schedule`, `organization`, `project`, `reference`, `vcs`,
  `ssh`, `agent`, `webhook` and `history`; run triggers; provider versions and
  implementations; module `vcs`, `ssh` and versions; job `step` and `workspace`;
  policy set children, VCS and notification configuration; policy attachments'
  workspace, project and tag; policy exemptions' set, workspace and project; and
  VCS workspaces. Other relationship names are ignored. Relationship writes
  exist only for the workspace's `project`, `vcs`, `ssh` and `agent`.
- Secret columns are encrypted at rest (see Database). `make rotate-keys`
  re-encrypts them under the active key and verifies that nothing remains
  under an old key; it is an operator command, not an API endpoint, and
  changes no schema.
- `tag` and `workspacetag` are served both through the TFE tag-binding
  endpoints and through the Elide-style management routes.

### VCS repository discovery — `/vcs/v1`

Upstream mounts repository discovery at the root (`VcsRepositoryController`,
`@RequestMapping("/vcs/v1")`), not under `/api/v1`, and the workspace wizard
calls it directly (`Workspaces/Create.tsx`). We mount the same two routes.

- `GET /vcs/v1/:vcsId/groups` returns a raw (non-JSON:API) array of
  `{id, name}`. GitHub lists `@me` (`"<login> (personal)"`) then `/user/orgs`;
  GitLab lists `@me` (`"My Projects"`) then its groups (`membership=true`);
  Bitbucket Cloud lists the member workspaces and Bitbucket Server its
  projects; Azure DevOps lists the account names from the profile and
  accounts APIs.
- `GET /vcs/v1/:vcsId/repositories?group=<g>&search=<s>&page=<n>` returns
  `{items, hasMore, page}` with
  `{name, fullName, group, url, privateRepo, defaultBranch}`. `group` is
  required (`400` when absent) and `page` defaults to 1. Page size is 50.
  For GitHub, `@me` reads `/user/repos?affiliation=owner` and any other group
  reads `/orgs/:group/repos`; a search goes to `/search/repositories` with
  `"<s> in:name"` (plus `user:<group>`), and `hasMore` comes from
  `total_count`. For GitLab, `@me` reads `/projects?owned=true` and any other
  group reads `/groups/:group/projects?include_subgroups=true`; `hasMore`
  comes from `X-Next-Page`. For Bitbucket Cloud, groups are the member
  workspaces (`/workspaces?role=member`) and repositories read
  `/repositories/:workspace` (`sort=name`, `q=name~...`), `hasMore` from the
  `next` link; Bitbucket Server groups are `/projects` and repositories
  `/projects/:key/repos` with `start`/`limit` paging. `defaultBranch` is null
  when the provider omits it.
- Reads require `manageVcs` or `manageWorkspace` in the connection's
  organization, which is what upstream's
  `VcsRepositoryAccessService.hasViewPermission` checks. A malformed id is
  `400`.

Divergences and limits: a rejected or revoked credential answers the useful
status the provider gave (`401`, `403`, `404`, `429`, `502` for a 5xx or an
unreachable host) with the provider's message, where upstream logs and answers
`500` or an empty list. `PUBLIC` answers `422` with a message (upstream answers
`422` with an empty page). `AZURE_SP_MI` also answers `422` for discovery
because upstream's `AzDevOpsRepositoryDiscoveryService.requireOAuth` refuses
managed-identity connections, so the wizard falls back to entering the
repository URL by hand. Azure DevOps Services discovery otherwise needs an
OAuth/PAT token; groups are the
account names from the profile and accounts APIs, repositories read
`/:org/_apis/git/repositories?api-version=7.0` (search and paging run client
side, as upstream does), and branches read `/:org/:project/refs?filter=heads/`
for a `organization/project/repository` full name. Bitbucket Cloud and
Bitbucket Server are both stored as `BITBUCKET` and told apart by `apiUrl`:
`api.bitbucket.org` means Cloud and any other host is Server, as upstream's
`isCloud`; their webhook registration is Cloud-only.

A `GITHUB` connection with a private key and no access token is a GitHub App:
the stored client id is the App id and the private key signs a new RS256 app JWT
for every call (issued a minute ago, valid for nine minutes). Groups are the
App's installations (`GET /app/installations`, id and account login), pages are
read through the installation token (`POST
/app/installations/{id}/access_tokens`, then `GET /installation/repositories`),
and the installation endpoint has no server-side search, so one provider page
is filtered by name and `hasMore` follows whether that page was full. Branches
and webhooks resolve the repository's installation (`GET
/repos/{owner}/{repo}/installation`) before using its token. `POST
/vcs/v1/:vcsId/test` answers `Connected as <app slug> (GitHub App)`. A missing
App id, a non-PEM key or a non-RSA key answers `422`. Installation tokens are
minted per call rather than cached in a `github_app_token` table refreshed by a
scheduler as upstream does.

An `AZURE_SP_MI` connection needs no stored token: Azure DevOps provider calls
(`/vcs/v1/:vcsId/test`, webhook sync/delete, pull-request lookups, changed
files and commit statuses), workspace clones and module refresh mint a token
from the Azure SDK default credential chain (environment, workload identity,
managed identity, Azure CLI) for scope
`499b84ac-1321-427f-aa17-267ca6975798/.default` on each call, as upstream's
`AzDevOpsTokenService.getAzureDefaultToken` and executor/registry credentials
providers do. Discovery still refuses explicit `AZURE_SP_MI` connections (above).
A failed token acquisition answers `502` for provider calls and fails the
clone or refresh; upstream logs the error and returns an empty token, leaving
the request unauthenticated. Private-extension, policy and import repository
credentials keep their stored-token lookup, as upstream's `TokenService` and
`TclService` do.

A stored `apiUrl` is
checked before any provider request: a non-`http(s)` scheme or an address that
resolves to loopback, link-local (cloud metadata), CGNAT or another reserved
range answers `422` instead of issuing the request. Private RFC 1918 and IPv6
unique-local endpoints remain allowed for self-hosted providers, and
`TERRAKUBE_VCS_ALLOW_LOCAL=true` opts a development stack into loopback
endpoints.

Two extensions the wizard's issue (#156) asked for, absent upstream:
`GET /vcs/v1/:vcsId/branches?repository=<full name>&page=<n>` returns
`{items: [{name}], hasMore, page}` and `POST /vcs/v1/:vcsId/test` returns
`{"ok": true, "message": "Connected as <login>"}` (or the provider error
status). The access token is decrypted by the store for the provider call and
never returned or logged.

### VCS OAuth callback — `/callback/v1`

Upstream's `CallbackController` and `TokenService` finish the browser OAuth
flow at `GET /callback/v1/vcs/:vcsId?code=…`, mounted outside `/api/v1` and
unauthenticated so the provider can redirect the browser to it. The connection
is found by its `callback` column first, then by its own id (UUID). A missing
`code` query parameter answers `400`; an empty `code` is passed on to the
provider, as Spring's `@RequestParam` does. An unknown connection answers `404`
(upstream raises its lazy JPA reference lookup as `500`).

The callback exchanges `code` at the connection's `endpoint` (defaults:
`https://github.com`, `https://gitlab.com`, `https://bitbucket.org`,
`https://app.vssps.visualstudio.com`) using the provider's token call:

- GitHub: `POST {endpoint}/login/oauth/access_token` with `client_id`,
  `client_secret` and `code` in the query string and `Accept: application/json`.
  Only the access token is stored; an existing refresh token and expiration are
  left as they are.
- GitLab: `POST {endpoint}/oauth/token` with `client_id`, `client_secret`,
  `code`, `grant_type=authorization_code` and `redirect_uri` in the query
  string. Access token, refresh token and `token_expiration = now + expires_in`
  are stored.
- Bitbucket: `POST {endpoint}/site/oauth2/access_token` with basic auth
  `clientId:clientSecret` and form body `grant_type=authorization_code`, `code`;
  retried up to five times, as upstream's token service does.
- Azure DevOps: `POST {endpoint}/oauth2/token` with form
  `client_assertion_type=urn:ietf:params:oauth:client-assertion-type:jwt-bearer`,
  `client_assertion=<clientSecret>`,
  `grant_type=urn:ietf:params:oauth:grant-type:jwt-bearer`,
  `assertion=<code>` and `redirect_uri`.

For GitLab and Azure DevOps `redirect_uri` is
`https://<hostname>/callback/v1/vcs/<callback-or-vcsId>`, where `<hostname>` is
`TERRAKUBE_HOSTNAME`; a non-null `callback` is used even when empty, matching
upstream. On success the token columns and `status=COMPLETED` are saved (tokens
are encrypted at rest) and the response is `302` with `Location: redirectUrl`
when the connection has one, otherwise `200` with body `Connected`. Unsupported
types (`AZURE_SP_MI`, `PUBLIC`) skip the exchange and are simply marked
`COMPLETED`.

Token renewal mirrors `ScheduleVcs`/`TokenService.refreshAccessToken`: a
leader-locked API sweep runs every minute and renews `COMPLETED` GitLab and
Bitbucket connections whose last token write is at least 60 minutes old and
Azure DevOps connections at least 30 minutes old (upstream schedules Quartz
jobs at those cadences). GitLab and Azure DevOps send a refresh grant with
`redirect_uri`; Bitbucket sends `grant_type=refresh_token` as a form body with
basic auth and is retried five times. A renewed access token, rotated refresh
token (kept when the provider omits one) and new expiration are saved; a failed
refresh marks the connection `ERROR` without changing its tokens, and `ERROR`
connections are no longer refreshed until reconnected, matching upstream.

Divergences: a non-2xx provider response to the callback exchange or a GitHub
error payload without `access_token` marks the connection `ERROR` and answers
`200 Connected` (upstream lets the WebClient error surface as `500` without
updating the status, and stores a null token when GitHub returns an error
payload). Custom `endpoint` URLs go through the same SSRF check as VCS
discovery, and error messages never include the client secret, authorization
code or refresh token.

## Workspace variable proxy — `/proxy/v1`

Upstream's `ProxyController`/`ProxyService` lets a workspace manager send a
request to an external API with workspace and global variables interpolated.
`GET`, `POST`, `PUT`, `DELETE` and `PATCH` under `/proxy/v1/**` accept
`workspaceId` (UUID, required), `targetUrl` (required) and an optional
`proxyheaders` query parameter holding a JSON object of header names to values.
Authentication is required. Authorization matches upstream's
`ProxyAccessService`: the instance owner, an organization team that can manage
workspaces, or a workspace or project access row that can manage workspaces.
An unknown workspace, or a caller without that permission, answers `403` with a
JSON:API permission error. `POST` consumes `application/json` or
`application/x-www-form-urlencoded`, as upstream's mapping does (`415`
otherwise).

Organization global variables are loaded first, then workspace variables of
the same key override them. `{{var.NAME}}` (`A-Za-z0-9_` word characters) is
replaced in the target URL, header values and body; an unknown token is left
untouched. A sensitive variable in `targetUrl` answers `400` with
`Interpolation of sensitive variable 'NAME' into URL is strictly forbidden`;
sensitive variables are allowed in headers and the body. The target URL is
validated against the same SSRF block as notifications (loopback, link-local,
private, CGNAT, unique local, unspecified and multicast) before any header or
body work, even when `proxyheaders` is malformed; a blocked target answers
`403` `Target URL destination is not allowed`. The block is always on: this API
does not expose upstream's `io.terrakube.notification.ssrf.blockPrivateNetworks`
off switch. Malformed `proxyheaders` JSON answers `400` `Invalid proxyheaders
format`. The `targetUrl` value is forwarded verbatim and only the
`proxyheaders` headers and the interpolated body are sent; incoming headers,
including `Authorization`, are not copied.

The body is URL-decoded and parsed as JSON, and when a top-level `proxyBody`
field exists its text value (string, number, boolean or null) replaces the body
after interpolation; an object or array value becomes empty. A decode or parse
failure leaves the body unchanged. The upstream response status and body are
returned with `text/plain`; a forwarding failure answers `500`
`Error forwarding request` and logs only the workspace id. Redirects are not
followed and the dialer connects to the SSRF-checked address, with upstream's
`RestTemplateFactory` timeouts (10s connect, 30s overall). Requests above the
8 MiB API body limit answer `413`, where upstream has no proxy-specific cap.

## Workspace migration — `/migrate/v1`

Upstream's `MigrateController` moves a workspace to another organization with
`POST /migrate/v1/workspace/{workspaceId}/moveTo/{organizationId}`. The route
requires bearer authentication and answers upstream's plain JSON bodies rather
than JSON:API: `200 {"status":"success"}` or `400 {"status":"error","message":
"Migration failed. Workspace may be locked, deleted, or target organization
invalid."}`. Permission denials answer `403` with the shared JSON:API error
body, and an unexpected store failure answers `500`.

Authorization mirrors `MigrateAccessService`. The instance owner may migrate
anything before the ids are parsed (so the owner with a malformed id reaches
the service and answers `500`, as upstream). Otherwise both ids must parse,
the source workspace must exist, and the caller must manage it through a
source-organization team, a workspace access row, or the workspace project's
access row. The target organization must exist, not be disabled, and the
caller must manage it through one of its teams. An unknown workspace,
unparsable id, missing or disabled target organization, or missing permission
answers `403`; the same conditions after a successful permission check answer
the `400` failure body.

A successful migration moves the workspace and its live (`deleted = false`)
jobs to the target organization in one SQL statement, then rewrites every
non-null history output URL from the source organization id to the target id.
The workspace must be unlocked and not soft-deleted. Storage is moved after the
database change: local storage renames
`output|state|backend/{sourceOrg}/{workspaceId}` to the target organization,
and S3 copies every object under `tfstate|tfoutput/{sourceOrg}/{workspaceId}/`
to the target prefix and leaves the source objects in place, as upstream does.
A missing local source is a no-op; an existing local target is an error. S3
pagination follows every page, where upstream copies only the first page.
Storage failures are logged and do not change the `200` response, matching
upstream's catch-and-log behaviour. A null history output is left untouched
instead of raising upstream's null-pointer failure.

## Scheduler reconciliation — `/admin/v1/scheduler/reconciliation`

Upstream's `SchedulerReconciliationController` and
`JobReconciliationService` expose an operator recovery endpoint for jobs
stuck non-terminal with no remaining executable step. `GET` returns a plain
JSON array of current report entries and `POST` returns a plain JSON array of
applied transitions; neither uses JSON:API envelopes.

Authorization mirrors `SchedulerReconciliationAccessService`. A valid
internal executor-service JWT (`iss=TerrakubeInternal`,
`sub=TerrakubeInternal (EXECUTOR)`, no `workspaceId`) or a user whose
effective groups contain the instance owner group is allowed. The development
token is treated as the instance owner, as elsewhere in this API.
Workspace-executor tokens, registry tokens, other internal tokens, and users
without the owner group answer `403`; a missing or invalid token answers
`401`. A federated token's effective groups are the teams of its matching
federated credentials, never the external token's `groups` claim. The endpoint
fails closed when no authentication mechanism is configured.

`GET` lists active (`pending`, `approved`, `waitingApproval`, `queue`,
`running`) non-deleted jobs by id ascending, skips jobs with zero steps or any
step in `pending`, `running` or `queue`, and derives each remaining job's
outcome from its persisted step states (terminal-transition outcomes answer
`DRY_RUN`, anomalies and waiting approval answer `HELD_ANOMALY`). `POST` accepts
`{"confirm": bool, "jobIds": [int, ...]}`; `confirm` must be true (otherwise
`400` with an empty body). Omitted `jobIds` (or `null`) applies every
deterministic terminal transition from the report; an explicit list restricts
it to those job ids, and an empty list applies none. Entries with
`ALREADY_TERMINAL`, `RETAIN_WAITING_APPROVAL` or `ANOMALY` are never
transitioned; each deterministic entry is reconciled with `dryRun=false`.

Reconciliation locks the job row (`FOR UPDATE`, excluding soft-deleted jobs),
re-reads its steps, and returns `SKIPPED_HAS_WORK` if an active step appeared,
`ALREADY_TERMINAL` if the job is already terminal, or `HELD_ANOMALY` for an
anomaly or waiting approval. Deterministic transitions update the job status,
write the run-trigger event (only for `completed`), enqueue matching
notification outbox rows, refresh `workspace.last_job_status` / date, and
publish the status event after commit, all serialized against concurrent
reconcilers and other status writers. Already-terminal jobs and dry runs write
nothing and publish no event. This API has no Quartz scheduler, so upstream's
post-commit trigger deletion and re-creation of the next job trigger are not
reproduced; there is no executor dispatch side effect beyond the status and
durable event rows above.

## Terraform Cloud importer — `/importer/tfcloud`

Implemented in `internal/api/importer*.go` from upstream's `TfCloudController`
and `WorkspaceService`. The route requires bearer authentication like the rest
of the authenticated surface; upstream has no controller `@PreAuthorize`, so
there is no organization/role check beyond authentication. Requests require
both `X-TFC-Url` and `X-TFC-Token` headers (`400` if either is absent);
`GET /workspaces` also requires `organization` (`400` if absent). Outbound
requests carry `Authorization: Bearer <token>` and
`Content-Type: application/vnd.api+json`. API metadata requests (`429`) are
retried up to three attempts, honouring a numeric `Retry-After` or otherwise
backing off 1s then 2s capped at 5s. A final `429` answers `429` with
`Retry-After` when upstream sent one and the plain body `Terraform Cloud API
rate limit exceeded. Please wait a moment and try again.`. Hosted state
downloads are not retried, matching upstream: a raw-state `429` answers `429`,
while a JSON-state `429` becomes the JSON warning below.

| Method | Path | Behaviour |
| --- | --- | --- |
| GET | `/workspaces?organization={org}` | Paginates upstream `GET {apiUrl}/organizations/{org}/workspaces?page[size]=50&page[number]=N` until `meta.pagination.next-page` is null. A disallowed `X-TFC-Url` answers `403` `[]` as `application/json`. |
| GET | `/workspaces/{workspaceId}/varsets` | Paginates `GET {apiUrl}/workspaces/{id}/varsets?page[size]=50&page[number]=N`, skips null entries/attributes, and maps blank names to `Unnamed variable collection (<id>)` or `Unnamed variable collection`. Returns `[{id,name}]`. A disallowed URL answers `403` plain text `Invalid Importer URL, only approved URL are allowed please check with your Terrakube admin`. |
| GET | `/workspaces/{workspaceId}/sensitive-variables` | Reads `GET {apiUrl}/workspaces/{id}/vars`, keeps `sensitive=true` entries and returns `id`, `key`, `description`, `category` and `hcl`. Same plain `403` message. |
| POST | `/workspaces` | Creates the workspace, links collections, imports variables, tags and state as below. Success is `200 text/plain` with an HTML `<li>` list, not JSON. Same plain `403` message. |

`X-TFC-Url` must match an entry in the comma-separated
`TERRAKUBE_IMPORTER_ALLOWED_URL` allowlist (default
`https://app.terraform.io`; upstream alias `ImporterAllowedUrl`) by scheme,
hostname, effective port and path prefix (when the allowlist entry has one).
URLs with userinfo, blank/missing hosts, non-HTTP(S) schemes or malformed
syntax are refused, as are hosts that do not resolve or resolve to loopback,
link-local, unspecified, multicast or `169.254.0.0/16` addresses. Outbound
connections dial the address that was validated (DNS rebinding guard); every
redirect target is validated the same way and `Authorization` is dropped on a
cross-origin redirect.

POST import semantics mirror upstream:

- The workspace is created first with `iacType: terraform`, `globalRemoteState:
  true`, remote-only-project defaults, and `executionMode: local` only when the
  request says exactly `"local"` (otherwise `remote`). With a VCS id the VCS is
  looked up and linked, with branch defaulting to `main` when null; without a
  VCS the branch is `remote-content` and source is `empty`. Workspace creation
  failures return early as `<li>There was an error creating the workspace:…</li>`.
- Collection ids are deduplicated in order; blank/non-UUID ids, missing
  collections, collections in another organization, and already-linked
  collections are skipped with upstream's warning `<li>` entries. New links get
  description `Reference created during Terraform Cloud import for collection
  <name>`.
- Variables use the upstream `vars` response. Non-sensitive variables keep
  their value; a selected sensitive variable uses the request's
  `sourceVariableId` match (first duplicate wins), an unselected sensitive
  variable is discarded and counted, and a selected blank sensitive value is
  stored `incomplete=true`. Category `env` maps to `ENV`, anything else to
  `TERRAFORM`.
- Workspace tags are read from `relationships/tags`; each is found by
  destination organization and name, created when absent, then attached as a
  workspace tag.
- State comes from `current-state-version`; `404` or null attributes produces
  `<li>No state to import.</li>`. A history row (`serial=1`, `md5="0"`,
  `lineage="0"`, null job reference) is created and its output set to
  `https://<hostname>/tfstate/v1/organization/<org>/workspace/<ws>/state/<history>.json`.
  The raw state is written through `tfstate.Layout` to both current state and
  `state/<history>.raw.json` (`backend/` current-state prefix for local,
  `tfstate/` for S3); the JSON state is written to `state/<history>.json`. A
  JSON-state failure is a warning and leaves the successfully imported raw
  state; a raw-state failure returns an error `<li>` without claiming success.
- `<hostname>` comes from `TERRAKUBE_HOSTNAME` (upstream alias
  `TerrakubeHostname`), falling back to the host of `TERRAKUBE_PUBLIC_URL` and
  finally `localhost:8080`.

## Compatibility tests

- `internal/tfe/contract_test.go` pins the JSON:API media type, success and
  error envelopes, discovery, ping headers and the main TFE status codes.
- `internal/tfe/*_test.go` cover handler behaviour and edge cases, including
  step-driven plan/apply status and log capability tokens.
- `internal/executor/*_test.go` cover tarball extraction and traversal safety,
  variable/source parsing, log line splitting and state history archiving;
  `policy_notification_test.go` covers the violation notification enqueue.
- `internal/opabinary` covers version validation, the local and object-storage
  caches, the primary download and the GitHub fallback.
- `internal/drift` covers the eligibility checks, the active-job ceiling and a
  failed dispatch; `policy_e2e_test.go` runs a drift evaluation against the plan
  archived by a completed run.
- `internal/retention` covers the sweep cutoffs and the archive deletion;
  `internal/store/retention_test.go` covers the terminal-only predicates and
  the override cascade against Postgres.
- `internal/federated` covers issuer/audience selection, scalar and collection
  claim matching, multiple matching credentials, and rejecting an unknown,
  mismatched or badly signed token.
- `internal/tfoutput/handler_test.go` covers archived logs, scoping, auth,
  resume IDs and SSE framing; `context_test.go` covers the policy evaluation
  read, the pending body and access checks; `plan_test.go` covers the derived
  structured plan, sensitivity redaction, output changes, the no-change marker,
  the archived plan's diagnostics, the apply view derived from the step log and
  the outputs read from the archived state; `context_write_test.go` covers
  stored-document sanitization, revision protection, patch ordering and the
  write guards; `stream_test.go` covers the live plan/apply events.
- `internal/registry/hcl_test.go` and `inspect_test.go` cover the module
  details scanner (templates, heredocs, escapes, nesting) and archive
  inspection (submodules, README, size limits); `internal/api/registry_inspect_test.go`
  drives the endpoint from a real git tag.
- `scripts/tfe-smoke.sh` exercises the real API for discovery, workspaces, tags,
  state, configuration versions, runs, locking and projects.
- `scripts/executor-e2e.sh` (also `make executor-e2e`) drives a real OpenTofu
  plan, apply and destroy through the executor and verifies logs, state outputs
  and current state.
- `scripts/smoke.sh` and `scripts/state-smoke.sh` cover the management API and
  state backend.
- New TFE endpoints must add contract coverage in the same change.

## Executor contract

The M3 executor (`cmd/executor`, `internal/executor`) consumes the Redis Stream
`terrakube:jobs` with the consumer group `terrakube-executor`. It takes a
Postgres advisory lock on the job for the length of the run, so a duplicate
message is acknowledged and skipped instead of running the job twice; the lock
is released with the connection when an executor dies. Messages idle for longer
than the job timeout plus 15 minutes are reclaimed, so a surviving executor
picks up work left by a dead consumer without stealing a job that is still
running.

- **Configuration**: a job with a VCS source clones that repository, otherwise
  `job.override_source` holds either an object-storage key
  (`content/{configurationId}/terraformContent.tar.gz`) or the TFE download URL
  written by run creation. The executor prefers object storage, falls back to
  HTTP, and extracts the gzip tarball with path traversal checks. When the
  workspace has a `folder`, the first entry is used as the working directory.
- **Git sources**: `job.override_source`/`workspace.source` supply the
  repository and `job.commit_id`, `job.override_branch` or `workspace.branch`
  the revision. The synthetic `remote-content` branch is ignored. Clones are
  shallow (`--depth 1`), use `--no-checkout` plus a shallow fetch of the
  revision, and disable interactive credential prompts. A workspace VCS
  connection authenticates the clone with its stored token (a GitHub App
  connection without a token mints an installation token) through git's
  environment config, `workspace.ssh` writes its key under `.ssh/` and clones
  over SSH, and other repositories are cloned anonymously, as upstream's
  `SetupWorkspaceImpl` does. Submodules are initialized recursively and later
  origin fetches reuse the same credentials. For Terraform's module downloads
  the executor sets `GIT_SSH_COMMAND` to the workspace's `module_ssh_key` when
  set and otherwise to the workspace SSH key; key files stay in the job's
  private working directory (`.ssh/`, `.sshModule/`), are excluded from
  artifacts and removed with it. Embedded credentials are stripped from error
  messages.
- **Archive safety**: symlinks and hardlinks in an uploaded tarball are dropped.
  Extraction is capped at 128 MiB per file, 1 GiB per archive and 100 000
  entries so a malformed upload cannot exhaust the executor host.
- **Backend**: the executor writes `terrakube_override.tf` containing only the
  HTTP backend `address` at
  `{TERRAKUBE_PUBLIC_URL}/tfstate/v1/organization/{orgId}/workspace/{wsId}/backend/terraform.tfstate`.
  It does not configure locking, matching upstream. Because the HTTP backend
  only knows `address`, the executor drops the `-backend-config` arguments of a
  workspace's `TF_CLI_ARGS_init` before Terraform runs (`=`, separate-value and
  double-dash forms, read with shell quoting) and logs a warning naming the keys
  or files, never the values. Other `TF_CLI_ARGS_*` variables are untouched.
- **Variables**: `ENV` variables become plain environment entries; `TERRAFORM`
  variables become `TF_VAR_*`. Incomplete variables are skipped. Values are
  encrypted at rest (see Database).
- **Secrets**: values of variables marked `sensitive` and the minted internal
  JWT are replaced with `[REDACTED]` in live logs and in the stored job/step
  output. Terraform's own `(sensitive value)` masking is preserved.
- **Isolation**: each job runs in a private `0700` directory under
  `TERRAKUBE_EXECUTOR_WORK_DIR`, removed when the step finishes. Startup sweeps
  `terrakube-job-*` directories older than the job timeout plus one hour, which
  covers an executor that was killed. Terraform commands inherit only an
  allowlist of host variables (`PATH`, `HOME`, `TMPDIR`, locale, proxy and TLS
  certificate settings) plus the workspace environment; the executor's own
  database, Redis, storage and signing secrets are not passed through. The
  executor warns when it runs as root; production deployments should run it as
  an unprivileged user. Host network access and credential scope are the
  deployment's responsibility (container network policy, cloud identity), not
  something the executor sandboxes.
- **Timeouts**: `TERRAKUBE_EXECUTOR_JOB_TIMEOUT` (default `2h`, `0` disables)
  bounds configuration acquisition and every Terraform command. Commands run in
  their own process group, so a timeout or a cancelled job kills the provider
  plugins too and marks the step `failed` or `cancelled` respectively.
- **Auth**: when `TERRAKUBE_INTERNAL_TOKEN_SECRET` is set, the executor mints a
  workspace-scoped internal JWT (two-hour expiry) and passes it as
  `TF_HTTP_PASSWORD` with `TF_HTTP_USERNAME=terraform`. The API confines that
  token to the job's organization and workspace and stops accepting it when the
  step finishes.
- **Steps**: a job's steps come from its template's TCL, the base64 YAML
  `flow` upstream's `TclService` reads: each entry's `step` is the step number,
  its `type` is the command the executor runs and its `name` is what the run
  page shows. A job with no TCL (a Terraform CLI run) keeps plan `100`,
  approval `150` and apply `200`. A template that cannot be decoded seeds one
  `yamlError` step and the run fails with the reason instead of running a
  default plan. `terraformPlan`/`terraformPlanDestroy` run `init` and
  `plan -detailed-exitcode -out=tfplan`; exit code `2` records
  `plan_changes=true`. The saved plan is stored under the upstream plan key and
  applied by a `terraformApply` step; `terraformDestroy` runs
  `apply -destroy`. `is-destroy` runs `plan -destroy`. An `approval` step moves
  the job to `waitingApproval` and records the team it names in
  `job.approval_team`; `auto-apply` jobs approve themselves and
  continue, and a policy violation still waits for a person. A
  `policyEvaluation` step re-evaluates the source run's archived plan when the
  job has a `triggered_by_job_id` and `via` is `DRIFT` or `UI`; in every other
  flow it completes, because Go evaluates a workspace's policies inside the
  plan step, which stores the job's evaluations and gates its approval. A
  `disableWorkspace` step finishes the run, disables the workspace's
  schedules, cancels its other active runs and soft deletes the workspace, as
  upstream's API-side step does. A `scheduleTemplates` step creates one
  enabled schedule per template it names in the workspace's organization,
  with that template's cron, and lets the run continue; a name that does not
  resolve or a cron this API cannot parse fails the run. A `customScripts`
  step runs its `commands` in priority order in the workspace with the run's
  environment plus upstream's script variables: `workingDirectory`,
  `organizationId`, `workspaceId`, `jobId`, `stepId`, `terrakubeApi`,
  `terraformVersion`, `source`, `branch`, and, when the run has them,
  `terrakubeToken` (its scoped state token), `vcsType` and `accessToken` (the
  workspace's VCS connection). Their output streams; the step fails when a
  script exits non-zero. `BASH` writes the script to a file and runs it with
  `bash`. `GROOVY` runs the script with the configured Groovy launcher
  (`TERRAKUBE_EXECUTOR_GROOVY`, default `groovy`; the executor image ships
  Apache Groovy and a headless JRE): the environment is bound into script
  variables and `terrakubeOutput` is stdout before the script runs, as
  upstream's `GroovyProcessRunner` does. A `TERRAKUBE_TOOLS_REPOSITORY` (branch
  from `TERRAKUBE_TOOLS_BRANCH`) is cloned into `.terrakube/toolsRepository`
  before the first script, as upstream's `ScriptEngineService` does: every
  directory with a `.groovy` file joins the Groovy classpath, `.sh` files are
  made executable and their directories prepended to Bash's `PATH`, and both
  runtimes see `terrakubeToolsRepository` and `bashToolsDirectory`. A workspace
  that sets `PRIVATE_EXTENSION_VCS_ID_AUTH` gets
  `TERRAKUBE_PRIVATE_EXTENSION_REPO_TYPE`/`_TOKEN_TYPE`/`_TOKEN` from that VCS
  connection (an installation token for a GitHub App), so a private tools
  repository clones too; a failed clone is logged and the script still runs,
  while a failed token exchange fails the job. `verbose` prints upstream's
  banner, and a command without a runtime does nothing as upstream's switch
  does. Scripts get `terrakubeEnv`, the path of `.terrakube_temp_env`; its
  `KEY=value` lines are loaded before each script runs and sit beneath the
  run's variables, so one script can pass variables to the next. After apply
  or destroy, the step's scripts get `terraformOutput` from
  `terraform output -json` (Groovy also gets `terraformOutputJson`), empty when
  the command fails. A plan,
  apply or destroy step also runs the commands it carries: `beforeInit`
  scripts before `terraform init`, `before` scripts after init and before the
  command, and `after` scripts once the command succeeded. A terraform command
  failure, including a failed init, runs the step's `onFailure` scripts and
  then fails the run as before. A step with `ignoreError` completes despite a
  failed plan or apply and still runs its `after` scripts; a failed apply runs
  its `onFailure` scripts first. A step with `requireSavedPlan` fails its apply
  with a clear message when the plan step's saved plan is missing or empty,
  instead of planning fresh inside apply. A step that sets `inputsEnv` or
  `inputsTerraform` loads the organization globals it names (each value is a
  global's key, with or without a leading `$`) instead of every global of that
  category; the workspace's own variables still win and keep their names.
  A plan step's `artifacts` globs name the files it hands to its apply step:
  the plan step packs them into one bundle at
  `plan-artifacts/{org}/{workspace}/{job}/{step}/plan-artifacts.tar.gz`, records
  its location and sha256 on the job (`terraformPlanArtifacts` and
  `terraformPlanArtifactsChecksum`), and the apply step restores them into its
  fresh clone before `terraform init`, refusing a location that is not this
  job's bundle and a checksum that does not match. A pattern may reference a
  `${VAR}` from the run's environment (a pattern whose variable is unset is
  dropped) and may be prefixed `optional:` when matching nothing is fine; every
  other pattern that matches no file fails the plan, symbolic links are never
  packaged, and Terraform's own working data and credentials are excluded.
  `TERRAKUBE_PLAN_ARTIFACTS` replaces the step's globs, and an empty value
  disables the feature for that workspace. Only a plan with changes that has a
  later step packages anything. The executor deletes the bundle after a
  successful apply, and the API deletes it when a run ends through
  `PATCH /job/{id}` (cancel, reject or failure).
  A step that sets `importCommands` fetches its `commands` from the named
  repository instead of the template: the executor clones `repository` at
  `branch` (a public clone when `vcsId` is empty, and the VCS connection's
  token otherwise), reads `commands.yaml` from the first folder of the
  comma-separated `folder` list (`/` or an empty folder means the repository
  root), and runs those commands in the step's phases. The file has the same
  `commands` list as a flow step, at most 1 MiB. The imported
  `inputsEnv`/`inputsTerraform` are loaded like the step's own, and win over
  them when both name the same key, as upstream's `loadOtherEnvironmentVariables`
  merges them. A repository that cannot be cloned or read, or a missing
  `commands.yaml`, fails the step with a clear message rather than running it
  without the scripts it was built on; upstream logs the error and runs no
  commands.
  An approval step runs its `commands` when the run is approved and its
  `onReject` scripts when it is rejected, both dispatched to the executor by
  the re-queued run. A rejected run stays `rejected`: its `onReject` scripts
  run once into the approval step's output, and every pending step is marked
  `failed`, as upstream's scheduler does without letting the executor move the
  status back.
- **Logs**: each command line is published to the Redis stream named after the
  job with `stepId`/`output` fields. The stream is capped at 200,000 records and
  deleted when the job finishes, so Redis does not accumulate one stream per
  run; finished steps are served from their archived output. Ordering and step
  boundaries come from the stream order and `stepId`, and the
  stream ID carries the timestamp. When a step finishes, the final output is
  uploaded to `tfoutput/{orgId}/{jobId}/{stepId}.tfoutput` (the upstream S3
  key). `/tfoutput/v1` serves that object for finished steps and falls back to
  `step.output`, which still holds the same text inline (truncated at 10 MiB)
  for the TFE log endpoints; `job.output` keeps the latest step's text for the
  TFE run-log fallback. A log upload failure marks the step `failed` and
  fails the run, unless the step was already cancelled or failed.
- **History**: after a successful apply the executor reads the current state,
  uploads the raw and JSON state objects under the upstream `state/...`
  (local) or `tfstate/...` (S3) keys,
  then creates a `history` row with the state `serial`, `lineage` and MD5 and
  sets `history.output` to
  `{publicUrl}/tfstate/v1/organization/{orgId}/workspace/{wsId}/state/{historyId}.json`.
  The row is created last, so a failed upload leaves no state version pointing
  at a missing artifact. Archiving is idempotent per job reference, so a
  retried job cannot create a second row. A history upload failure marks the
  step `failed` and fails the run.
- **Reliability**: transient failures (database, storage, network) are retried
  up to three attempts by republishing the job with an `attempt` field. A
  message is acknowledged only after its work is finished or safely requeued,
  and acknowledged entries are deleted from `terrakube:jobs` so the stream does
  not grow by one entry per run;
  during shutdown it is left pending so another executor reclaims it after the
  idle window. Permanent Terraform failures are not retried. Log and
  history upload failures are treated as permanent: when a step was completing,
  they mark it `failed` and fail the run, rather than republishing a job that
  would re-run the step.
- **Cancellation**: while a command runs the executor polls the job status. A
  discard or cancel kills the command's process group, marks the current step
  `cancelled` and leaves the API's `cancelled` job status intact. Status writes
  are conditional: none moves a job away from `cancelled`, so an executor that
  lost the race to a cancel before it started stops without running a step, and
  one finishing at that moment reports no completion over the cancel.
- **Resume**: a reclaimed job treats a `running` step as the next step, so a
  crashed executor resumes the interrupted step instead of finishing early.
- **Binary**: `TERRAKUBE_EXECUTOR_BINARY` overrides the CLI. Otherwise
  `iac_type` containing `tofu` selects `tofu`; other workspaces use
  `terraform` when installed and fall back to `tofu`.
- **Work dir**: `TERRAKUBE_EXECUTOR_WORK_DIR` sets the temporary root; each job
  gets a unique directory that is removed afterwards.
- **Self-hosted agents**: a workspace's `agent` selects the executor that runs
  its jobs. The API publishes an agent-bound run to
  `terrakube:jobs:agent:<agent id>` instead of `terrakube:jobs`, and an executor
  started with `TERRAKUBE_EXECUTOR_AGENT_ID=<agent id>` consumes only that
  stream. The agent object is created and linked through the REST API as
  upstream does; see `docs/limits.md` for why its `url` is not dialled.

The API also serves upstream's executor-facing endpoints outside `/api/v1`.
`GET /execution/v1/capabilities` answers `{"jobVariables": true}`: both a
Terraform CLI run's variables (see Runs) and the Elide job resource's
`variables` map are stored and applied. A job created through
`POST /organization/{org}/job` may carry `data.attributes.variables`, a map of
Terraform names to string values. Up to 100 valid names
(`[A-Za-z_][A-Za-z0-9_-]*`, no `TF_VAR_` prefix) with string values without NUL
and a JSON encoding of at most 64 KiB are accepted, otherwise `400` without
echoing a value. Setting a non-empty map needs the manage workspace right
(`403`). The map is stored as one encrypted JSON value in
`job.encrypted_variables` with the sorted names in `job.variable_names` and
`variables_as_arguments=false`; the job resource lists `variableNames` and
`variablesAsArguments`, never the values, and a PATCH to those create-only
fields is `403`. At dispatch the variables replace the workspace entry of the
same name and are passed as `TF_VAR_` environment variables.
`PUT /version/v1/organization/:org/job/:id` pins the Terraform/OpenTofu
version an executor resolved from the workspace constraint: the body is
`{"version":"1.16.5"}`, only an executor-service token may call it (step-runner
and user tokens are `403`, a missing token `401`), an invalid version is `400`,
an unknown job or one from another organization is `404`, and a finished job
or a different already-pinned version is `409` (the latter replies
`{"version":"<pinned>"}`). The first version wins, and the job resource exposes
it as `resolvedTerraformVersion`.

Divergences to keep in mind:

- `step.output` stores log text inline; upstream stores a `/tfoutput/v1/...`
  URL there. The JSON:API step resource presents the upstream URL so the UI
  can fetch the archived log, while the TFE log endpoints keep reading the
  inline text. The executor also archives the text under the upstream
  `tfoutput/...` object key, which `/tfoutput/v1` prefers.
- A workspace may carry the literal source `empty`, which upstream treats as
  "no Git source" — the run uses the uploaded configuration tarball. The same
  rule applies here.
- The built-in tool templates run: the executor clones the configured tools
  repository and puts it on the Groovy classpath and Bash `PATH`. Cost
  estimation itself comes from the repository's Infracost extension, so it needs
  `TERRAKUBE_TOOLS_REPOSITORY` and network access to the tool's API; the
  executor computes no cost estimate of its own.
- The executor resolves a workspace's `terraform_version` constraint against
  the release index, installs the chosen release under
  `TERRAKUBE_EXECUTOR_VERSION_DIR`, and pins it on the job through
  `PinJobResolvedVersion` (the same column `/version/v1` writes), so every step
  of a run uses one release and the UI shows it. A CLI already on `PATH` that
  satisfies the constraint is used instead of downloading, and
  `TERRAKUBE_EXECUTOR_BINARY` still bypasses resolution entirely. When the
  index cannot be read, the executor warns and keeps the CLI on `PATH`.

## Database

Migrations intentionally use upstream table and column names so that existing
data can be imported and the UI's assumptions hold. Core tables implemented in
`migrations/0001_core.sql`:

`organization`, `project`, `workspace`, `variable`, `tag`, `workspacetag`,
`template`, `job`, `step`, `history`.

`migrations/0002_temp_archive.sql` adds upstream's `temp_archive` table
(`id`, `type`, `history_id`) used by the hosted-state and rollback flows.

`migrations/0029_provider_module.sql` adds upstream's `provider`, `version`,
`implementation`, `module` and `module_version` tables. `migrations/0045_github_app_token.sql`
adds upstream's `github_app_token` table and `module.github_app_token_id`
foreign key for schema parity; the API does not cache tokens there.

`migrations/0035_repo_webhook.sql` adds upstream's shared repository hook
tables `repo_webhook` and `repo_webhook_delivery` (the latter is an internal
dispatch ledger, not a JSON:API resource).

`migrations/0036_job_pr_workflow.sql` adds upstream's pull-request workflow
columns to `job`: `pr_number`, `pr_comment_id`, `command_comment_id`,
`pr_apply_enabled` and `pr_comment_error`, plus a partial index over terminal
PR runs awaiting a result comment. `migrations/0037_job_commit_status.sql`
adds `job.commit_status_date`, the one-attempt marker for publishing a
finished run's state to the VCS. `migrations/0038_job_resolved_version.sql`
adds `job.resolved_terraform_version`, the version the executor pinned for the
job.

`migrations/0004_remote_content.sql` adds `job.override_source` and
`job.override_branch` (upstream stores the CLI configuration tarball URL there
with `override_branch = remote-content`) plus an index on
`step(job_id, step_number)` for step lookups.

Differences from upstream at this stage:

- UUID primary keys stay `varchar(36)` as upstream.
- Audit columns use upstream names (`created_date`, `created_by`,
  `updated_date`, `updated_by`).
- Additional upstream tables (tokens, registry, policies, the notification
  outbox) arrive in later migrations rather than all at once.
- `vcs.client_secret`, `vcs.access_token`, `vcs.refresh_token`,
  `vcs.private_key` and `notification_configuration.signing_secret` are `text`
  rather than upstream's `varchar`, because the encryption envelope below can
  exceed the original widths.

Secret columns are encrypted at rest with a versioned AES-256-GCM envelope
(`enc:v1:<key>:<nonce>:<ciphertext>`) and a per-column AAD. The JSON:API and
GraphQL responses still return plaintext, so the upstream UI and clients see
no difference. The keyring is configured with `TERRAKUBE_ENCRYPTION_KEYS`;
`make db-migrate` backfills legacy rows. `notification_configuration.destination_url`
remains plaintext because upstream treats it as configuration.

## UI contract

The React UI talks REST/JSON:API plus:

- **GraphQL over HTTP** at `/graphql/api/v1`, for ten operations: workspace and
  project lists, workspace/project access lists, notification configuration
  lists and details, and run resolution by name. Everything else, including the
  organization list, uses JSON:API REST. The operations are captured verbatim in
  `docs/upstream/ui-operations.md` and `docs/upstream/ui-operations/`.
- **GraphQL subscriptions** at `/subscriptions` via **graphql-ws** for live job
  updates (`ui/src/modules/api/subscriptionClient.ts`).
- **SSE** event streams for run logs (`eventStream.ts`, `Last-Event-ID`
  support).
- **OpenAPI document** at `GET /doc`, which upstream Elide generates for the
  `/api/v1` surface and the UI's API reference (`/api-docs`) reads. The API
  serves upstream's published spec (`openapi-spec/v2_27_0.yml`, Apache-2.0)
  as JSON behind the same bearer-token authentication as `/api/v1`.

Consequence: M5 needs a GraphQL query surface for ten operations over ten entity
types, not the whole Elide schema. The schema only has to cover the entities and
relationship paths in `docs/upstream/ui-operations.md`.

Implemented so far (`internal/graphql`, backed by gqlgen):

- Queries at `/graphql/api/v1` for organization, workspace, project and
  notification_configuration at the root, with every relationship connection the
  UI traverses. Relay connection shape, `pageInfo.totalRecords`, offset cursors,
  `first`/`after` as `StringOrInt`, RSQL `filter` and Elide `sort`.
- Queries are scoped to the caller's organizations once authentication is
  enabled: the root collections add an organization predicate, nested
  connections inherit the parent's scope, and a token without a matching team
  or grant sees nothing. The job-status subscriptions refuse a workspace or
  organization outside that set. The owner rule is the management API's
  (development token, admin group, or authentication disabled).
- Same bearer token as `/api/v1` (`TERRAKUBE_AUTH_TOKEN`). Resolver errors are
  logged and replaced with a generic message.
- **Subscriptions** at `/subscriptions` over graphql-ws: `jobStatusChanged`
  and `organizationJobStatusChanged`, matching upstream's
  `subscriptions.graphqls`. Status updates are published to Redis from a thin
  store wrapper, so every writer (management API and executor) notifies
  subscribers without call-site changes. The UI sends its token as a
  connection parameter, so it is checked after the socket upgrade.
  `TestSubscriptionSeesAStatusWrittenThroughTheStore` covers the whole loop
  against Redis: a status written through the wrapped store reaches an open
  socket.
- Missing tables the UI reads were added in migration `0005_graphql_entities.sql`
  (`access`, `project_access`, `notification_configuration`,
  `notification_trigger`, `notification_configuration_template`).
- **Static hosting.** Set `TERRAKUBE_UI_DIR` to an upstream UI build or the
  console build (`terrakube-ui/dist`) and the API serves it at `/`. Published
  API images embed the console build at `/ui` and set `TERRAKUBE_UI_DIR=/ui`;
  setting the variable explicitly still selects the upstream build or any other
  build. Either build is served the same way:
  `index.html` for `/` and every extensionless path (so deep
  links work), `/assets/*` immutable, a missing asset a real 404, and
  `/env-config.js` generated from `TERRAKUBE_PUBLIC_URL`,
  `TERRAKUBE_DEX_CLIENT_ID`, `TERRAKUBE_DEX_ISSUER_URL` and the build version
  with `Cache-Control: no-store`. `REACT_APP_TERRAKUBE_API_URL` is
  `<public URL>/api/v1/`, the base the UI's axios clients append resource paths
  to; the registry stays at the origin (`REACT_APP_REGISTRY_URI`), and
  `REACT_APP_TERRAKUBE_PUBLIC_URL` is left unset so legacy paths (`/tfstate/v1`,
  `/remote/tfe/v2`, `/graphql/api/v1`, `/subscriptions`) resolve on the origin
  the UI is served from. UI and API share an origin, so no CORS
  exception is required. `/api/v1`, `/graphql/api/v1` and `/subscriptions` send
  `Access-Control-Allow-Origin: *` by default, as they always have; set
  `TERRAKUBE_CORS_ORIGINS` to a comma-separated allowlist to restrict browser
  access for a split-origin deployment. Verified against a real 2.34.3 build:
  single-origin serving passes `scripts/ui-smoke.sh`, and the split-origin
  container answers GraphQL queries with the UI's origin echoed.
- **Run deep links.** `GET /app/{organization}/{workspace}/runs/{jobId}` answers
  `302` to `<public URL>/app/{organization}/{workspace}/runs/{id}`, stripping the
  older `run-` prefix from the job id, as upstream's `RedirectController` does.
  It is unauthenticated (upstream `permitAll`) and reads no rows.
- **Release indexes.** `GET /terraform/index.json` and `GET /tofu/index.json`
  answer the version lists the workspace form offers, as upstream's
  `TerraformJsonController` and `TofuJsonController` do. They are unauthenticated
  (upstream `permitAll`), reuse a fetched index for
  `TERRAKUBE_RELEASES_CACHE_TTL` (30 minutes, upstream's Redis cache), and serve
  the last good copy if the upstream fails; with no copy they answer `503`
  `{"error":"release index temporarily unavailable"}`. The upstreams are
  `TERRAKUBE_TERRAFORM_RELEASES_URL` (default
  `https://releases.hashicorp.com/terraform/index.json`) and
  `TERRAKUBE_TOFU_RELEASES_URL` (default the OpenTofu GitHub releases API).
  A paged list is followed through `Link: <...>; rel="next"` and merged into one
  array, so the index holds every release, not only GitHub's newest 30: GitHub
  URLs are asked for `per_page=100` unless they already set it, at most 20
  pages are read under one 60-second deadline, and only same-origin next links
  are followed. A page after the first that fails, leaves the origin, links
  back or hits the cap serves the pages read so far, cached for one minute
  instead of the full TTL; a first-page failure keeps the last-good/`503`
  fallback. The cache is per process rather than in Redis, so each replica
  fetches once.
- **Dex authentication.** With `TERRAKUBE_DEX_ENABLED=true` the API accepts the
  Dex JWT the UI stores and sends as `Authorization: Bearer …`, mirroring
  upstream's `DexAuthenticationManagerResolver`. The token is verified against
  the issuer's OIDC discovery document and JWKS: an RS256, ES256, ES384, ES512
  or EdDSA signature, `iss` and `exp` (60 s leeway). `TERRAKUBE_DEX_AUDIENCE_VALIDATION=true` additionally
  requires `aud` to contain `TERRAKUBE_DEX_CLIENT_ID` or one of
  `TERRAKUBE_DEX_EXTRA_AUDIENCES`; it is off by default, as upstream's
  `DexAudienceValidation`. Discovery is cached, signing keys are cached, and an
  unknown `kid` refetches the JWKS (at most once a minute) so Dex key rotation
  works. The same credential is accepted on `/api/v1`, `/graphql/api/v1` and
  the `/subscriptions` connection parameter. Tokens are never logged. The
  token's `groups` claim drives the team and access resolution, so a Dex user
  sees and changes exactly what their teams allow on `/api/v1`, the GraphQL
  queries and the policy-check routes.

- **Contract tests.** `internal/graphql/contract_test.go` validates every
  captured UI operation against the SDL and then executes it against Postgres,
  so a field the UI reads and the SQL behind it are both pinned. CI runs it in
  the `integration` job, since it skips without a database.

Not implemented: GraphQL mutations and the rest of the 53 upstream entities.

## Open questions

- GraphQL mutations for the operations in `docs/upstream/ui-operations.md`.
- Exact JSON:API error objects and RSQL edge cases (differential tests).
- Terraform login/OAuth broker behaviour (M3/M5).
- Kubernetes ephemeral executor contract (M6).
- Variable encryption and key management (before variable values are exposed).
