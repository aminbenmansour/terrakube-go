# Graph Report - terrakube-go  (2026-12-13)

## Corpus Check
- 814 files · ~461,017 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7494 nodes · 36420 edges · 367 communities (213 shown, 154 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5551 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1392ff60`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- Queries
- run
- 0001_core.sql
- Handler
- Ssh
- clilogin/handler.go
- newFixture
- store.WebhookEvent
- store.FederatedClaim
- context.Context
- store.PolicyExemption
- jobs
- Cipher
- Cipher
- Flags
- New
- sqlc Generation Config
- Cipher
- notificationSendAPI
- upstreamCapture
- authzRequest
- runTriggerAPI
- Local Dev Services Script
- Compose Build Configuration
- Compose Environment Settings
- Postgres Compose Service
- api/main.go
- store.Team
- config.yaml
- OpenTofu State Conformance
- Compose Project Definition
- Compose Healthchecks
- Compose Service Dependencies
- Compatibility Contract
- Redis Compose Service
- M4 run logs and artifacts — design
- Management API Smoke Test
- TFE API Smoke Test
- State Backend Smoke Test
- getJSON
- time.Time
- stringPtr
- net/http.Handler
- Module
- Go Module Definition
- .handle
- testing.T
- newService
- executor-e2e.sh
- releases_test.go
- parser
- encryptedStore
- package.json
- Contributing Guide
- New
- chart
- .fetch
- grantsAPI
- dex-config.yaml
- Dispatcher
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- New
- models
- New
- graphql/collections.go
- reliabilityStore
- inspect.go
- vcsDiscoveryAPI
- .CreateProject
- organization
- idsFrom
- Upstream Elide entities (GraphQL surface)
- .CreateNotificationConfiguration
- auth.Identity
- hcl_test.go
- store.RepoWebhook
- REST contract, captured from upstream
- PolicyAttachment
- pat.py
- store.PolicySet
- newTestExecutor
- store.History
- doJSON
- applyChangesFromLog
- Kubernetes
- githubApp
- Handler
- executionContext
- storage.Backend
- .unmarshalOString2ᚕᚖstring
- environment
- rsql.Node
- Accepted limits in 1.0
- Schedule
- .QueryRow
- store.Job
- Security policy
- store.Querier
- Queue
- fakeQuerier
- ui-rest-inventory.sh
- stubQuerier
- fake-terraform.sh
- os/exec.Cmd
- newService
- grantsAPI
- steps
- publish
- ui-smoke.sh
- store.PolicyOverride
- .CreateNotificationConfiguration
- notificationSendAPI
- time.Duration
- capture.sh
- 0008_action.sql
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- fakeStore
- NewShared
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- where_test.go
- store.Variable
- with
- streamEvents
- .atomicWebhook
- store.Address
- newService
- newStubStore
- store.Workspacetag
- API
- logSink
- 0005_graphql_entities.sql
- 0029_provider_module.sql
- vcs
- failed
- io.Reader
- jobflow_test.go
- generated.go
- 0030_policy.sql
- azure
- stubStore
- ProjectConnection
- registryStub
- .ListProjectAccessByProjectAndNames
- artifacts.go
- TeamToken
- Module
- store.Access
- Vc
- transientError
- where.go
- Ssh
- assertSameDocumentShape
- addDestination
- Metrics
- Threat model
- Version
- vcsStub
- policy_evaluation
- address
- .CreateProject
- New
- CreateSteps
- IssuerKeys
- RSQL filters in SQL — design
- ModuleVersion
- CliAuthSession
- ._WorkspaceTag
- fakeStore
- tarGzEntries
- teamStub
- 0009_collection.sql
- PolicyAttachment
- PolicySetParameter
- resolver
- Provider
- time.Time
- teamStub
- store.Organization
- Resolver
- deliver_test.go
- Secret encryption at rest — design
- doJSON
- fakeQuerier
- .headers
- policyStub
- Implementation
- rotateValue
- fakeBackend
- retention/retention_test.go
- ListSpec
- listQuery
- store.Template
- ui_test.go
- Review Focus
- Cipher
- AccessConnection
- Executor
- store.Organization
- opabinary_test.go
- failed
- NotificationConfigurationConnection
- jobs
- sshAgentStub
- Executor
- grantsAPI
- log/slog.Logger
- .CreateOrganization
- workspace_run_trigger
- PolicyEvaluation
- Agent
- .CountEnabledRunTriggersBySource
- webhook
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- store.PolicyOverride
- parser
- ResourceIdentifier
- newService
- BranchPage
- Locker
- .listVCSRepositories
- Review Focus
- Import and export
- fakeStore
- .ListOrganizationIDsByGroupNames
- provider-acceptance.sh
- vcs/ssrf.go
- provider-acceptance
- Terrakube Compatibility Skill
- .GetPolicyEvaluation
- 0016_cli_auth_session.sql
- backup.go
- 0031_federated.sql
- newJWKSServer
- steps
- memStorage
- with
- env
- .CreateRepoWebhookDelivery
- NotificationTrigger
- .IssueCliAuthCode
- vcsTestAPI
- content
- Runbook
- dispatcherStore
- ParsePage
- schedule
- image
- postgres
- 0028_team_token.sql
- .ListMigratedWebhooksNeedingRetry
- redis
- New
- 0015_pat.sql
- stubStore
- api
- ingress
- Chart.yaml
- values.yaml
- storage
- redis
- env
- minio
- .RecordJobPRComment
- executor
- postgres
- registry
- RunTriggerEvent
- GetArchiveRow
- .ListNotificationSecretsAfter
- .ListSSHKeySecretsAfter
- .ListVariableSecretsAfter
- .UpdateHistoryOutput
- .UpdateRepoWebhookDeliveryStatus
- os.Process
- .ListSSHKeySecrets
- latestVersion
- .MigrateWorkspaceProject
- backup.sh
- restore.sh
- .SetGlobalVariableSecret
- .SetJobApprovalTeam
- .SetNotificationSecret
- .SetSSHKeySecret
- .SetVariableSecret
- .SetVCSSecrets

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Queries` - 372 edges
3. `API` - 350 edges
4. `New()` - 213 edges
5. `WriteError()` - 200 edges
6. `stubQuerier` - 197 edges
7. `param()` - 118 edges
8. `ParseFieldsets()` - 111 edges
9. `WriteResource()` - 88 edges
10. `stubQuerier` - 87 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (367 total, 154 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (39): BlockingReason(), configurationVersionResource(), policyCheckResource(), projectResource(), parseWorkspaceQuery(), activeRunStatus(), approvalGateStatus(), failedJobStatus() (+31 more)

### Community 1 - "WriteError"
Cohesion: 0.04
Nodes (88): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+80 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - "Queries"
Cohesion: 0.03
Nodes (11): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsRow, ListVariableSecretsRow, ListVCSSecretsAfterParams (+3 more)

### Community 4 - "run"
Cohesion: 0.05
Nodes (72): Config, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, gitOutput() (+64 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "Handler"
Cohesion: 0.10
Nodes (22): Claims, Type, TestIdentityRoundTripsThroughContext(), WithIdentity(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI() (+14 more)

### Community 7 - "Ssh"
Cohesion: 0.14
Nodes (3): globalVarStub, variableStore, flowInputs()

### Community 8 - "clilogin/handler.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "store.WebhookEvent"
Cohesion: 0.08
Nodes (44): prBranchAllowed(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID(), nonEmptyPtr(), runActor() (+36 more)

### Community 11 - "store.FederatedClaim"
Cohesion: 0.06
Nodes (24): federatedStub, staticVerifier, fakeStore, Service, Store, audiences(), authorized(), claimsMatch() (+16 more)

### Community 14 - "jobs"
Cohesion: 0.25
Nodes (7): name, on, pull_request, push, permissions, contents, branches

### Community 15 - "Cipher"
Cohesion: 0.06
Nodes (67): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+59 more)

### Community 16 - "Cipher"
Cohesion: 0.14
Nodes (10): channelLabel(), Configuration, networkCause(), parseRetryAfter(), NewDispatcher(), strPtr(), DeliveryMetrics, deliveryRecorder (+2 more)

### Community 18 - "Flags"
Cohesion: 0.09
Nodes (46): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canApproveJob(), canManageCollection() (+38 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (79): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+71 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "Cipher"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 22 - "notificationSendAPI"
Cohesion: 0.06
Nodes (4): collectionStub, Collection, Item, Reference

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+18 more)

### Community 24 - "authzRequest"
Cohesion: 0.16
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "runTriggerAPI"
Cohesion: 0.23
Nodes (12): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations() (+4 more)

### Community 26 - "Local Dev Services Script"
Cohesion: 0.28
Nodes (10): container_exists(), down(), ensure_network(), ensure_volume(), dev-services.sh script, status(), up(), wipe() (+2 more)

### Community 27 - "Compose Build Configuration"
Cohesion: 0.25
Nodes (8): build, ports, profiles, SERVICE, args, context, dockerfile, api

### Community 28 - "Compose Environment Settings"
Cohesion: 0.22
Nodes (9): environment, TERRAKUBE_CORS_ORIGINS, TERRAKUBE_DATABASE_URL, TERRAKUBE_ENV, TERRAKUBE_LOG_LEVEL, TERRAKUBE_PUBLIC_URL, TERRAKUBE_REDIS_URL, TERRAKUBE_STORAGE_LOCAL_PATH (+1 more)

### Community 29 - "Postgres Compose Service"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, environment, image, ports, volumes, postgres

### Community 30 - "api/main.go"
Cohesion: 0.09
Nodes (59): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+51 more)

### Community 32 - "config.yaml"
Cohesion: 0.10
Nodes (20): enablePasswordDB, issuer, oauth2, skipApprovalScreen, staticClients, id, name, public (+12 more)

### Community 33 - "OpenTofu State Conformance"
Cohesion: 0.25
Nodes (6): tofu-state-conformance.sh script, TF_HTTP_PASSWORD, TF_HTTP_USERNAME, TF_IN_AUTOMATION, TF_LOG, TF_LOG_PATH

### Community 34 - "Compose Project Definition"
Cohesion: 0.17
Nodes (11): command, image, ports, volumes, name, services, minio, volumes (+3 more)

### Community 35 - "Compose Healthchecks"
Cohesion: 0.53
Nodes (6): interval, retries, test, timeout, healthcheck, healthcheck

### Community 36 - "Compose Service Dependencies"
Cohesion: 0.40
Nodes (5): depends_on, postgres, redis, condition, condition

### Community 37 - "Compatibility Contract"
Cohesion: 0.21
Nodes (8): Compatibility Reviewer Subagent, Migration Reviewer Subagent, /compat Command, /generate Command, sqlc Workflow, Compatibility Contract, Management API /api/v1 (Elide JSON:API), RSQL Filter Conventions

### Community 38 - "Redis Compose Service"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, redis

### Community 39 - "M4 run logs and artifacts — design"
Cohesion: 0.25
Nodes (7): Approaches considered, Decisions, Goals, Intent, M4 run logs and artifacts — design, Non-goals, What is left to the builder

### Community 40 - "Management API Smoke Test"
Cohesion: 0.48
Nodes (5): expect_status(), gql_query(), req(), smoke.sh script, status()

### Community 41 - "TFE API Smoke Test"
Cohesion: 0.70
Nodes (4): expect_status(), req(), tfe-smoke.sh script, status()

### Community 44 - "getJSON"
Cohesion: 0.17
Nodes (7): diffPaths(), TestBitbucketDiffPaths(), getJSON(), ownerAndRepo(), bitbucket, Group, RepositoryPage

### Community 45 - "time.Time"
Cohesion: 0.20
Nodes (11): strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace(), TestTickSkipsLockedWorkspaceAndUnparseableCron() (+3 more)

### Community 46 - "stringPtr"
Cohesion: 0.16
Nodes (22): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+14 more)

### Community 47 - "net/http.Handler"
Cohesion: 0.06
Nodes (29): main(), run(), Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams() (+21 more)

### Community 48 - "Module"
Cohesion: 0.18
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 51 - ".handle"
Cohesion: 0.11
Nodes (11): isTransient(), parseAttempt(), requestLogger(), Extract(), Inject(), exportedSpans(), keys(), serviceName() (+3 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (190): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+182 more)

### Community 53 - "newService"
Cohesion: 0.17
Nodes (5): fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.20
Nodes (17): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+9 more)

### Community 56 - "parser"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 57 - "encryptedStore"
Cohesion: 0.13
Nodes (3): policyNotifyStore, encryptedStore, NotificationConfiguration

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "New"
Cohesion: 0.10
Nodes (20): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+12 more)

### Community 61 - "chart"
Cohesion: 0.22
Nodes (8): if, runs-on, jobs, chart, sbom, name, if, runs-on

### Community 62 - ".fetch"
Cohesion: 0.24
Nodes (8): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON()

### Community 63 - "grantsAPI"
Cohesion: 0.11
Nodes (23): cliBuild, cliRelease, constraintTerm, assetBuild(), checksum(), compareVersions(), constraintTerms(), download() (+15 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "Dispatcher"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 66 - "github.com/vektah/gqlparser/v2/ast.SelectionSet"
Cohesion: 0.06
Nodes (13): JobConnection, JobEdge, NotificationTriggerConnection, NotificationTriggerEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query (+5 more)

### Community 67 - "New"
Cohesion: 0.09
Nodes (30): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema() (+22 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "New"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 70 - "graphql/collections.go"
Cohesion: 0.11
Nodes (20): collectionSpec, listArgs, page, accessEdges(), afterString(), jobEdges(), loadPage(), notificationConfigurationEdges() (+12 more)

### Community 72 - "reliabilityStore"
Cohesion: 0.05
Nodes (8): cancelRunStore, reliabilityStore, versionCache, versionIndex, contextLock(), mutableQuerier, terminalRaceQuerier, commentServer

### Community 73 - "inspect.go"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "vcsDiscoveryAPI"
Cohesion: 0.18
Nodes (13): signingKey, decodeJWKPart(), ecCurve(), jwkKey(), NewIssuerKeys(), rsaPublicKey(), ecSigningKey(), ed25519SigningKey() (+5 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "idsFrom"
Cohesion: 0.12
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 79 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - ".CreateNotificationConfiguration"
Cohesion: 0.23
Nodes (7): nestedDocument, effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (16): groupVerifier, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, fakeVerifier, fakeIssuer, groupVerifier (+8 more)

### Community 82 - "hcl_test.go"
Cohesion: 0.06
Nodes (67): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+59 more)

### Community 83 - "store.RepoWebhook"
Cohesion: 0.14
Nodes (4): CreateRepoWebhookParams, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams, sharedStub

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "store.PolicySet"
Cohesion: 0.16
Nodes (21): Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envInt64Zero(), envList(), Load() (+13 more)

### Community 88 - "newTestExecutor"
Cohesion: 0.15
Nodes (18): newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown() (+10 more)

### Community 89 - "store.History"
Cohesion: 0.12
Nodes (3): artifactStore, historyStub, GetHistoryByJobReferenceParams

### Community 90 - "doJSON"
Cohesion: 0.17
Nodes (17): AuthorizeRequest, fakeStore, ChallengeS256(), TestPKCEMatchesTheRFCVector(), VerifyS256(), codeFromLocation(), newFakeStore(), newTestService() (+9 more)

### Community 91 - "applyChangesFromLog"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 92 - "Kubernetes"
Cohesion: 0.16
Nodes (10): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+2 more)

### Community 93 - "githubApp"
Cohesion: 0.13
Nodes (5): splitGitHubRepository(), githubApp, provider, PullRequestInfo, RunStatus

### Community 94 - "Handler"
Cohesion: 0.07
Nodes (31): ClaimsFromContext(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue() (+23 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 100 - "Accepted limits in 1.0"
Cohesion: 0.22
Nodes (8): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Security, Upgrade

### Community 101 - "Schedule"
Cohesion: 0.15
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 104 - "store.Job"
Cohesion: 0.04
Nodes (24): jobStub, workspaceStub, policySummary, statusQuerier, isCancelledStatus(), captureJobs(), captureSteps(), captureWorkspaces() (+16 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 107 - "Queue"
Cohesion: 0.08
Nodes (4): captureLogPublisher, JobQueue, fakePinger, Queue

### Community 108 - "fakeQuerier"
Cohesion: 0.28
Nodes (7): matchesConfiguredBranch(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), branchRestrictionRefusal(), firstConfiguredBranch(), runSource

### Community 115 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 116 - "grantsAPI"
Cohesion: 0.23
Nodes (6): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), fakeWorkspaceStore

### Community 117 - "steps"
Cohesion: 0.33
Nodes (9): steps, GH_TOKEN, steps, steps, env, id, name, run (+1 more)

### Community 118 - "publish"
Cohesion: 0.25
Nodes (8): dockerfile, service, publish, include, if, runs-on, strategy, matrix

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "store.PolicyOverride"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 122 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 123 - "time.Duration"
Cohesion: 0.11
Nodes (13): waitFor(), fakeQueue, envDuration(), TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff() (+5 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - "fakeStore"
Cohesion: 0.17
Nodes (12): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue (+4 more)

### Community 128 - "NewShared"
Cohesion: 0.12
Nodes (27): NewCodeVerifier(), TestConsentPageEscapesAndShowsLimits(), TestNewCodeVerifier(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), TestContractDiscoveryAndPing(), Discovery(), discoveryDocument() (+19 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.40
Nodes (5): on, push, release, tags, types

### Community 139 - "where_test.go"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 140 - "store.Variable"
Cohesion: 0.15
Nodes (3): nestedStub, CreateVariableParams, UpdateVariableParams

### Community 141 - "with"
Cohesion: 0.11
Nodes (19): with, build-args, cache, cache-from, cache-to, context, file, go-version-file (+11 more)

### Community 142 - "streamEvents"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 143 - ".atomicWebhook"
Cohesion: 0.07
Nodes (14): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), NewPublicRegistry(), registryLimit(), discoveryPage() (+6 more)

### Community 146 - "newService"
Cohesion: 0.18
Nodes (8): AccessTokenStore, Deps, PATService, TeamTokenService, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier()

### Community 147 - "newStubStore"
Cohesion: 0.16
Nodes (40): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+32 more)

### Community 150 - "API"
Cohesion: 0.06
Nodes (15): API, authorization, New(), param(), parseList(), strPtr(), unknownCollection(), authorizationFrom() (+7 more)

### Community 151 - "logSink"
Cohesion: 0.15
Nodes (14): LogPublisher, logSink, policyResult, policyViolation, TestNilRedactorIsSafe(), applyPolicyExemptions(), finalizePolicyResult(), parseOPAResult() (+6 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "failed"
Cohesion: 0.11
Nodes (37): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+29 more)

### Community 157 - "io.Reader"
Cohesion: 0.06
Nodes (19): cleanupReadCloser, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend (+11 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.17
Nodes (25): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+17 more)

### Community 159 - "generated.go"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "azure"
Cohesion: 0.22
Nodes (7): azureBranch(), azureEventTypes(), parseAzureSource(), bitbucketEvents(), azure, azureRepo, WebhookSpec

### Community 163 - "stubStore"
Cohesion: 0.08
Nodes (6): Dispatcher, fakeStore, Store, fakeStore, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 166 - "registryStub"
Cohesion: 0.13
Nodes (7): registryStub, filterVersions(), emptyRegistryStore(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 167 - ".ListProjectAccessByProjectAndNames"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "TeamToken"
Cohesion: 0.12
Nodes (11): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken (+3 more)

### Community 170 - "Module"
Cohesion: 0.16
Nodes (5): refreshStore, CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 171 - "store.Access"
Cohesion: 1.00
Nodes (3): configuredBranch(), runBranchRefusal(), shortRef()

### Community 176 - "assertSameDocumentShape"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 178 - "addDestination"
Cohesion: 0.14
Nodes (16): addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+8 more)

### Community 179 - "Metrics"
Cohesion: 0.13
Nodes (5): Deps, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 183 - "Version"
Cohesion: 0.18
Nodes (23): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+15 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - ".CreateProject"
Cohesion: 0.07
Nodes (39): TestTerminalStatusCleansUpPlanArtifacts(), providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions() (+31 more)

### Community 190 - "New"
Cohesion: 0.15
Nodes (20): New(), New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope() (+12 more)

### Community 192 - "IssuerKeys"
Cohesion: 0.14
Nodes (6): DexValidator, IssuerKeys, Dex, fakeDex, contains(), stringSlice()

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "ModuleVersion"
Cohesion: 0.17
Nodes (7): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 195 - "CliAuthSession"
Cohesion: 0.08
Nodes (16): Exchanger, Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode() (+8 more)

### Community 197 - "fakeStore"
Cohesion: 0.06
Nodes (51): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+43 more)

### Community 198 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 199 - "teamStub"
Cohesion: 0.33
Nodes (7): permissions, permissions, contents, id-token, packages, permissions, permissions

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 204 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 205 - "Provider"
Cohesion: 0.19
Nodes (4): CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 206 - "time.Time"
Cohesion: 0.13
Nodes (16): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+8 more)

### Community 207 - "teamStub"
Cohesion: 0.14
Nodes (3): teamStub, newTeamStub(), TestTeamJSONAPI()

### Community 210 - "store.Organization"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 212 - "Resolver"
Cohesion: 0.09
Nodes (11): DB, failingDB, ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule(), streamEvents() (+3 more)

### Community 213 - "deliver_test.go"
Cohesion: 0.28
Nodes (15): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+7 more)

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 215 - "doJSON"
Cohesion: 0.33
Nodes (4): isDigits(), retryableCommitStatus(), doJSON(), gitlab

### Community 217 - ".headers"
Cohesion: 0.28
Nodes (5): nextLink(), githubHeaders(), githubOwnerAndRepo(), headerValue(), github

### Community 219 - "Implementation"
Cohesion: 0.22
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 220 - "rotateValue"
Cohesion: 0.33
Nodes (13): formatOldKeys(), logReport(), envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue() (+5 more)

### Community 222 - "retention/retention_test.go"
Cohesion: 0.27
Nodes (7): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper, sweepStorage

### Community 223 - "ListSpec"
Cohesion: 0.25
Nodes (8): exists(), likePattern(), relate(), Compare, Op, Attr, Kind, ListSpec

### Community 224 - "listQuery"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 225 - "store.Template"
Cohesion: 0.23
Nodes (3): templateStub, newTemplateStub(), TestTemplateJSONAPI()

### Community 226 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 227 - "Review Focus"
Cohesion: 0.18
Nodes (12): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+4 more)

### Community 228 - "Cipher"
Cohesion: 0.32
Nodes (9): Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+1 more)

### Community 231 - "Executor"
Cohesion: 0.07
Nodes (35): Executor, preparedWorkspace, redactor, applyRefusal(), destroyRefusal(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows() (+27 more)

### Community 233 - "opabinary_test.go"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 235 - "failed"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 237 - "jobs"
Cohesion: 0.33
Nodes (6): runs-on, jobs, image-scan, ui-e2e, runs-on, timeout-minutes

### Community 240 - "Executor"
Cohesion: 0.07
Nodes (27): gitConfig, TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey() (+19 more)

### Community 241 - "grantsAPI"
Cohesion: 0.29
Nodes (11): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName() (+3 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.09
Nodes (25): metricsSource, Validator, shutdownTelemetryWith(), startScheduler(), Deps, Resolve(), connectionFor(), jobURL() (+17 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 245 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.19
Nodes (3): Store, sweepStore, WebhookDelivery

### Community 254 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 255 - "newService"
Cohesion: 0.29
Nodes (9): dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret(), TestVerifyRejectsAnExpiredToken() (+1 more)

### Community 256 - "BranchPage"
Cohesion: 0.33
Nodes (4): azureRepositoryName(), TestParseAzureSource(), Branch, BranchPage

### Community 257 - "Locker"
Cohesion: 0.32
Nodes (3): Locker, fakeLocker, JobLocker

### Community 258 - ".listVCSRepositories"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 259 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 260 - "Import and export"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 264 - "vcs/ssrf.go"
Cohesion: 0.33
Nodes (5): disallowedDestination(), blockedAddress(), TestBlockedAddressRanges(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint()

### Community 265 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 267 - "Terrakube Compatibility Skill"
Cohesion: 0.19
Nodes (13): isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+5 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "backup.go"
Cohesion: 0.04
Nodes (99): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect(), logReport() (+91 more)

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.12
Nodes (22): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+14 more)

### Community 274 - "steps"
Cohesion: 0.23
Nodes (16): steps, steps, steps, secret-scan, test, steps, runs-on, steps (+8 more)

### Community 276 - "memStorage"
Cohesion: 0.25
Nodes (5): GQL, LC_ALL, ORG_ID, ORG_NAME, load-test.sh script

### Community 277 - "with"
Cohesion: 0.12
Nodes (16): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+8 more)

### Community 278 - "env"
Cohesion: 0.40
Nodes (5): TERRAKUBE_ACCEPTANCE_BINARY, TERRAKUBE_E2E_UI_DIR, UPSTREAM_SHA, UPSTREAM_TAG, env

### Community 284 - "vcsTestAPI"
Cohesion: 0.60
Nodes (5): newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 287 - "dispatcherStore"
Cohesion: 0.10
Nodes (14): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+6 more)

### Community 288 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 296 - "redis"
Cohesion: 0.16
Nodes (14): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, runs-on, services, env, runs-on, services (+6 more)

### Community 300 - "New"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 310 - "api"
Cohesion: 0.22
Nodes (11): api, affinity, nodeSelector, replicaCount, resources, service, tolerations, service (+3 more)

### Community 315 - "ingress"
Cohesion: 0.20
Nodes (10): host, paths, ingress, annotations, className, enabled, hosts, tls (+2 more)

### Community 322 - "Chart.yaml"
Cohesion: 0.22
Nodes (8): apiVersion, appVersion, description, home, name, sources, type, version

### Community 323 - "values.yaml"
Cohesion: 0.22
Nodes (8): dex, audienceValidation, clientID, enabled, issuerURL, existingSecret, fullnameOverride, nameOverride

### Community 324 - "storage"
Cohesion: 0.22
Nodes (9): size, storageClass, endpoint, region, usePathStyle, storage, local, s3 (+1 more)

### Community 325 - "redis"
Cohesion: 0.28
Nodes (9): persistence, size, storageClass, persistence, redis, enabled, image, persistence (+1 more)

### Community 326 - "env"
Cohesion: 0.25
Nodes (8): env, TERRAKUBE_CORS_ORIGINS, TERRAKUBE_ENV, TERRAKUBE_LOG_LEVEL, TERRAKUBE_MODULE_REFRESH_INTERVAL, TERRAKUBE_OTLP_ENDPOINT, TERRAKUBE_PUBLIC_URL, TERRAKUBE_TERRAFORM_LOGIN_ENABLED

### Community 332 - "minio"
Cohesion: 0.29
Nodes (7): minio, bucket, bucketInitImage, createBucket, enabled, image, resources

### Community 335 - "executor"
Cohesion: 0.33
Nodes (6): executor, affinity, nodeSelector, replicaCount, resources, tolerations

### Community 336 - "postgres"
Cohesion: 0.33
Nodes (6): postgres, database, enabled, image, resources, user

### Community 337 - "registry"
Cohesion: 0.33
Nodes (6): registry, affinity, nodeSelector, replicaCount, resources, tolerations

### Community 356 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 815 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **154 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `API` to `WriteError`, `ModuleVersion`, `fakeStore`, `net/http.Handler`, `.atomicWebhook`, `newService`, `api/main.go`?**
  _High betweenness centrality (0.040) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05454545454545454 - nodes in this community are weakly interconnected._
- **Why does `seedPolicyJob()` connect `run` to `.QueryRow`, `Executor`, `store.Job`, `PolicyAttachment`, `.CreateProject`, `context.Context`, `writePermissionDenied`, `log/slog.Logger`, `New`, `testing.T`, `.CreateOrganization`, `store.PolicySet`, `api/main.go`, `CreateSteps`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.03910614525139665 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `API` to `WriteError`, `fakeStore`, `New`, `Schedule`, `.atomicWebhook`, `net/http.Handler`, `newService`, `testing.T`, `runTriggerAPI`, `notificationSendAPI`, `.CreateProject`, `api/main.go`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `Queries` be split into smaller, more focused modules?**
  _Cohesion score 0.030855539971949508 - nodes in this community are weakly interconnected._