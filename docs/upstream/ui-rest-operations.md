# UI REST operations

The UI's GraphQL surface is small and is covered by
[`ui-operations.md`](ui-operations.md). Its REST surface is not: writes, run
details, variables, tags, teams, VCS connections, the registry and policy all go
through `/api/v1` (Elide) or `/registry/v1`. The verbatim list of 106 operations
the UI sends is in [`ui-rest-operations.txt`](ui-rest-operations.txt), captured
from `ui/src` and regenerated with `scripts/ui-rest-inventory.sh`.

## Where we stand

`internal/api` currently answers 186 routes, covering every operation in the
inventory below.

| Resource | Operations | Status |
| --- | --- | --- |
| `organization` | get | implemented |
| `project` | list, create, get, patch, delete | implemented |
| `workspace` | list, create, get, patch, delete | implemented |
| `workspace` relationships (`project`, `vcs`, `ssh`, `agent`) | patch | implemented |
| `collection`, `item`, `reference` | 12 (collections, items, workspace references, `/reference/:id/collection`) | implemented |
| `job` | get, patch | implemented |
| `tag`, `workspaceTag` | 10 (tag CRUD, workspace bindings list/create/patch/delete) | implemented |
| `template` | 5 (list, get, create, patch, delete) | implemented |
| `ssh`, `agent` | 5 | implemented |
| `vcs` | 5 (list, get, create, patch, delete) plus the root `/vcs/v1/:id/groups` and `/repositories` the workspace wizard reads (and the `/branches` and `/test` extensions) | implemented |
| `team` | 5 (list, get, create, patch, delete) | implemented |
| `provider`, `module` | 19 (versions, implementations, module versions) | implemented |
| `policy_set`, `policy_exemption` | 20 (policy sets, attachments, parameters, exemptions) | implemented |
| `notificationConfiguration`, `notification_trigger` | 7 (config CRUD, triggers create/delete, templates relationship) plus the two `/notification/v1/.../test` sends and the delivery history/retry | implemented |
| `federated` (OIDC credentials) | 9 | implemented — external OIDC tokens are verified against registered credentials |
| registry `/registry/v1/providers` | 4 | separate service (`cmd/registry`, M6) |
| `/remote/tfe/v2/runs/:id/policy-checks` | 1 | implemented |
| `/organization/:id/globalvar` | 4 | implemented |
| `POST /operations` (atomic extension) | 2 (`add`, `update` workspace; webhook saves use `add`/`remove`) | implemented |
| `action` | list, get, create, patch, delete | implemented |
| `/doc` | 1 | implemented — upstream's OpenAPI spec served as JSON |
| `/policy/v1/.../workspace/:id/evaluation` | 1 | implemented — queues a manual policy evaluation against the last archived plan |

Every REST operation the upstream UI sends is implemented, including the legacy
variable editor routes and run details. The federated credential routes verify
external OIDC tokens against registered credentials. `POST /operations` is the
JSON:API atomic extension, not an organization-scoped vocabulary route.

Remaining divergences from upstream are limits of behaviour within an
implemented route, not missing routes; they are recorded in
[`../limits.md`](../limits.md).

## Measured route surface

`internal/api/routes_test.go` pins the routes the management API registers, so
the list above cannot go stale in the optimistic direction: deleting or renaming
a route fails the test until the golden list is updated with it.
