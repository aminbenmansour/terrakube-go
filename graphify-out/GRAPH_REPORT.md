# Graph Report - terrakube-go  (2026-12-12)

## Corpus Check
- 810 files · ~453,952 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7371 nodes · 36041 edges · 359 communities (218 shown, 141 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5531 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `7099a3e4`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- Cipher
- Queries
- 0001_core.sql
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- Import
- newFixture
- store.WebhookEvent
- FederatedClaim
- stubQuerier
- jobs
- Cipher
- executionContext
- New
- Flags
- New
- sqlc Generation Config
- .applyWorkspaceUpdate
- collectionStub
- upstreamCapture
- clilogin/handler_test.go
- store.Team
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
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- NewShared
- deliver_test.go
- Module
- parser
- Go Module Definition
- net/http.Request
- testing.T
- newService
- executor-e2e.sh
- releases_test.go
- graphql/collections.go
- Globalvar
- package.json
- Contributing Guide
- tfe_test.go
- chart
- webhook/providers.go
- deliver_test.go
- dex-config.yaml
- NewCipher
- New
- models
- store.History
- Dispatcher
- .ListOrganizationIDsByGroupNames
- Schedule
- hcl.go
- Resolver
- TeamToken
- organization
- store.PolicySet
- inspect.go
- Upstream Elide entities (GraphQL surface)
- notificationSendAPI
- auth.Identity
- hcl_test.go
- New
- REST contract, captured from upstream
- .GetTemplate
- pat.py
- Service
- .streamStepLog
- store.Step
- doJSON
- plan.go
- Import and export
- models_gen.go
- Handler
- Claims
- sshAgentStub
- github.com/99designs/gqlgen/graphql.Marshaler
- environment
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- Accepted limits in 1.0
- .CreateWorkspace
- Handler
- newTestService
- Review Focus
- Security policy
- store.Querier
- Collection
- Module
- ui-rest-inventory.sh
- registryStub
- fake-terraform.sh
- BuildPayload
- store.Workspace
- steps
- publish
- ui-smoke.sh
- vcs/vcs.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- store.PolicyExemption
- parser
- capture.sh
- 0008_action.sql
- graphql/collections.go
- fakeStore
- newExecutionContext
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- newTestExecutor
- backup.go
- with
- .QueryRow
- github.com/aminbenmansour/terrakube-go/internal/store.Webhook
- generated.go
- Parse
- newStubStore
- load-test.sh
- net/http.Handler
- 0005_graphql_entities.sql
- store.Organization
- 0029_provider_module.sql
- vcs
- failed
- fakeQuerier
- jobflow_test.go
- 0030_policy.sql
- azure
- Dispatcher
- BranchPage
- Dispatcher
- Executor
- artifacts.go
- encryptedStore
- workspaceTagBindings
- where_test.go
- ModuleVersion
- transientError
- store.Job
- Dispatcher
- dispatcherStore
- JobQueue
- process_other.go
- Metrics
- Threat model
- .Encrypt
- time.Time
- policy_evaluation
- address
- NotificationTriggerEdge
- Job
- ._WorkspaceTag
- plan.go
- RSQL filters in SQL — design
- Variable
- CliAuthSession
- store.Workspacetag
- fakeStore
- PolicyAttachment
- 0009_collection.sql
- seedPolicyJob
- jobflow.Step
- PolicySetParameter
- rsql.Node
- Provider
- Ssh
- Cipher
- context.Context
- go_pkg_reflect
- StringOrInt
- Refresher
- addDestination
- Secret encryption at rest — design
- retention/retention_test.go
- ui.go
- Federated
- store.WebhookEvent
- .streamStepLog
- policyStub
- Implementation
- fakeBackend
- resolver
- deliver_test.go
- listQuery
- AccessConnection
- streamEvents
- teamStub
- Vc
- Resolver
- NotificationConfigurationConnection
- failed
- OrganizationConnection
- TemplateConnection
- Attr
- cron.go
- Agent
- PolicyEvaluation
- log/slog.Logger
- provider-acceptance
- workspace_run_trigger
- Review Focus
- New
- loadPage
- webhook
- where.go
- Review Focus
- store.PolicyOverride
- Service
- generated.go
- where.go
- parser
- newExecutionContext
- Dex
- Accepted limits in 1.0
- store.Address
- io.Reader
- latestVersion
- ui_test.go
- .fetch
- Review Focus
- query/rsql.go
- 0016_cli_auth_session.sql
- Review Focus
- 0031_federated.sql
- newJWKSServer
- steps
- Review Focus
- oauth_test.go
- with
- Dispatcher
- vcs/ssrf.go
- NotificationConfigurationResolver
- ParseRSQL
- ParseRSQL
- parseContextPatch
- content
- Runbook
- .SetJobApprovalTeam
- schedule
- image
- fakeStore
- sync.Mutex
- postgres
- 0028_team_token.sql
- JSON:API 1.0 Conventions
- redis
- NotificationTrigger
- policyNotifyStore
- 0015_pat.sql
- api
- ingress
- Chart.yaml
- values.yaml
- storage
- redis
- env
- minio
- .ListMigratedWebhooksNeedingRetry
- executor
- postgres
- registry
- .OrganizationNameTakenByOther
- backfillSSHKeys
- .RecordJobPRComment
- RunTriggerEvent
- .ListGlobalVariableSecretsAfter
- actionFilter
- .SetJobPlanArtifacts
- .SetVCSSecrets
- backup.sh
- restore.sh
- stubStore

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
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 2: Serve archived logs from `/tfoutput/v1`` --references--> `Storage`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/config/config.go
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

## Communities (359 total, 141 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (39): federatedNotBlank(), Write(), WriteResource(), BlockingReason(), configurationVersionResource(), policyCheckResource(), projectResource(), parseWorkspaceQuery() (+31 more)

### Community 1 - "WriteError"
Cohesion: 0.04
Nodes (82): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+74 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "Cipher"
Cohesion: 0.11
Nodes (42): importArchive(), readFixture(), restrictToOrganization(), testCipher(), TestExportImportRoundTripsSecrets(), TestExportRedactsSecrets(), TestImportDryRunReportsMissingReference(), TestImportFixtureIsIdempotent() (+34 more)

### Community 4 - "Queries"
Cohesion: 0.04
Nodes (17): createTestProject(), CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow, ListSSHKeySecretsAfterParams (+9 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.12
Nodes (26): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+18 more)

### Community 8 - "Import"
Cohesion: 0.33
Nodes (8): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays()

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (32): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+24 more)

### Community 10 - "store.WebhookEvent"
Cohesion: 0.09
Nodes (37): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID() (+29 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.18
Nodes (4): federatedStub, CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 12 - "stubQuerier"
Cohesion: 0.13
Nodes (11): channelLabel(), Configuration, networkCause(), NewDeliverer(), parseRetryAfter(), NewDispatcher(), strPtr(), DeliveryMetrics (+3 more)

### Community 14 - "jobs"
Cohesion: 0.22
Nodes (8): jobs, name, on, pull_request, push, permissions, contents, branches

### Community 15 - "Cipher"
Cohesion: 0.05
Nodes (68): nestedStub, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts() (+60 more)

### Community 16 - "executionContext"
Cohesion: 0.08
Nodes (3): executionContext, ProjectAccessConnection, ProjectAccessEdge

### Community 17 - "New"
Cohesion: 0.15
Nodes (17): newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown() (+9 more)

### Community 18 - "Flags"
Cohesion: 0.09
Nodes (46): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canApproveJob(), canManageCollection() (+38 more)

### Community 19 - "New"
Cohesion: 0.03
Nodes (120): pageMeta, main(), run(), main(), run(), main(), run(), main() (+112 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - ".applyWorkspaceUpdate"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 22 - "collectionStub"
Cohesion: 0.10
Nodes (20): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+12 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 25 - "store.Team"
Cohesion: 0.05
Nodes (10): fakeAccessTokenStore, contains(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), contains() (+2 more)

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
Cohesion: 0.10
Nodes (60): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+52 more)

### Community 31 - "store.Team"
Cohesion: 0.06
Nodes (48): atomicOperation, policySetChildren, actionResource(), collectionResource(), itemResource(), referenceResource(), federatedResource(), globalVarResource() (+40 more)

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
Cohesion: 0.24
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

### Community 44 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.05
Nodes (20): vcsStub, cancelRunStore, gitConfig, preparedWorkspace, reliabilityStore, TestGitSourceDetection(), isCancelledStatus(), transient() (+12 more)

### Community 46 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 47 - "deliver_test.go"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 48 - "Module"
Cohesion: 0.14
Nodes (26): Config, S3, Storage, Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst() (+18 more)

### Community 49 - "parser"
Cohesion: 0.18
Nodes (16): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RetriesFailedSync(), TestAtomicWebhookInvalidTriggerChangesNothing() (+8 more)

### Community 51 - "net/http.Request"
Cohesion: 0.06
Nodes (13): API, New(), param(), parseInclude(), parseList(), unknownCollection(), withAuthorization(), federatedClaimResource() (+5 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (189): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+181 more)

### Community 53 - "newService"
Cohesion: 0.13
Nodes (8): stringPtr(), stringSlice(), fakeStore, Service, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.20
Nodes (17): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+9 more)

### Community 56 - "graphql/collections.go"
Cohesion: 0.34
Nodes (4): isDigits(), doJSON(), headerValue(), gitlab

### Community 57 - "Globalvar"
Cohesion: 0.13
Nodes (4): globalVarStub, variableStore, flowInputs(), Globalvar

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.24
Nodes (10): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+2 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.05
Nodes (71): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+63 more)

### Community 61 - "chart"
Cohesion: 0.22
Nodes (8): if, runs-on, jobs, chart, sbom, name, if, runs-on

### Community 62 - "webhook/providers.go"
Cohesion: 0.10
Nodes (11): waitFor(), fakeQueue, TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff(), blockedDelivery() (+3 more)

### Community 63 - "deliver_test.go"
Cohesion: 0.17
Nodes (19): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+11 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewCipher"
Cohesion: 0.04
Nodes (75): Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, gitOutput(), initGitRepo(), requireGit() (+67 more)

### Community 67 - "New"
Cohesion: 0.09
Nodes (29): Deps, EventSource, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller() (+21 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "store.History"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 70 - "Dispatcher"
Cohesion: 0.11
Nodes (5): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 72 - "Schedule"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 73 - "hcl.go"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "Resolver"
Cohesion: 0.22
Nodes (4): WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 75 - "TeamToken"
Cohesion: 0.09
Nodes (20): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService() (+12 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "store.PolicySet"
Cohesion: 0.08
Nodes (16): logSink, policyResult, policySummary, policyViolation, environmentMap(), TestNilRedactorIsSafe(), applyPolicyExemptions(), derefString() (+8 more)

### Community 78 - "inspect.go"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 79 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (17): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+9 more)

### Community 82 - "hcl_test.go"
Cohesion: 0.22
Nodes (6): DexValidator, IssuerKeys, contains(), stringSlice(), decodeJWKPart(), rsaPublicKey()

### Community 83 - "New"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - ".GetTemplate"
Cohesion: 0.15
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Service"
Cohesion: 0.15
Nodes (10): Service, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value(), randomToken() (+2 more)

### Community 88 - ".streamStepLog"
Cohesion: 0.24
Nodes (6): requestLogger(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TraceID()

### Community 89 - "store.Step"
Cohesion: 0.06
Nodes (9): artifactStore, historyStub, captureSteps(), CreateSteps(), fakeStore, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, stubQuerier (+1 more)

### Community 91 - "plan.go"
Cohesion: 0.15
Nodes (14): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+6 more)

### Community 92 - "Import and export"
Cohesion: 0.13
Nodes (13): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Backup and restore, Images, Install (+5 more)

### Community 93 - "models_gen.go"
Cohesion: 0.09
Nodes (7): JobConnection, JobEdge, NotificationTriggerConnection, PageInfo, ProjectEdge, Query, Subscription

### Community 94 - "Handler"
Cohesion: 0.23
Nodes (6): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), Handler

### Community 95 - "Claims"
Cohesion: 0.09
Nodes (23): Claims, Type, handler, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI() (+15 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 100 - "Accepted limits in 1.0"
Cohesion: 0.32
Nodes (3): Locker, fakeLocker, JobLocker

### Community 102 - "Handler"
Cohesion: 0.17
Nodes (8): applyStepStatus(), sanitizeContextDocument(), sanitizeContextNode(), isTerminal(), writeEndEvent(), writeLiveEvent(), Handler, liveEvent

### Community 103 - "newTestService"
Cohesion: 0.09
Nodes (21): AuthorizeRequest, fakeStore, Store, ChallengeS256(), TestPKCEMatchesTheRFCVector(), VerifyS256(), NewService(), codeFromLocation() (+13 more)

### Community 104 - "Review Focus"
Cohesion: 0.38
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "store.Querier"
Cohesion: 0.02
Nodes (4): replay, MigrateWorkspaceProjectParams, UpdateJobOutputParams, UpdateRepoWebhookDeliveryStatusParams

### Community 108 - "Module"
Cohesion: 0.16
Nodes (5): isUniqueViolation(), CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 110 - "registryStub"
Cohesion: 0.12
Nodes (6): registryStub, filterVersions(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 115 - "BuildPayload"
Cohesion: 0.05
Nodes (67): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+59 more)

### Community 116 - "store.Workspace"
Cohesion: 0.04
Nodes (12): workspaceStub, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch() (+4 more)

### Community 117 - "steps"
Cohesion: 0.33
Nodes (9): steps, GH_TOKEN, steps, steps, env, id, name, run (+1 more)

### Community 118 - "publish"
Cohesion: 0.25
Nodes (8): dockerfile, service, publish, include, if, runs-on, strategy, matrix

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "vcs/vcs.go"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 121 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.17
Nodes (3): Store, sweepStore, WebhookDelivery

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "graphql/collections.go"
Cohesion: 0.18
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

### Community 127 - "fakeStore"
Cohesion: 0.15
Nodes (12): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue (+4 more)

### Community 128 - "newExecutionContext"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.40
Nodes (5): on, push, release, tags, types

### Community 139 - "newTestExecutor"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 140 - "backup.go"
Cohesion: 0.13
Nodes (24): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect() (+16 more)

### Community 141 - "with"
Cohesion: 0.11
Nodes (19): with, build-args, cache, cache-from, cache-to, context, file, go-version-file (+11 more)

### Community 142 - ".QueryRow"
Cohesion: 0.04
Nodes (4): CreateOrganizationParams, FindReusablePlanPRCommentParams, GetArchiveRow, UpdateOrganizationParams

### Community 143 - "github.com/aminbenmansour/terrakube-go/internal/store.Webhook"
Cohesion: 0.12
Nodes (7): webhookEventAttrs, webhookSyncRef, strPtr(), strValue(), vcsConnection(), TestMigrateWebhooksV1ToV2RecordsSyncFailure(), NormalizeRepository()

### Community 144 - "generated.go"
Cohesion: 0.06
Nodes (3): collectionStub, Item, Reference

### Community 146 - "Parse"
Cohesion: 0.18
Nodes (15): TestOrganizationListEscapesWildcards(), Parse(), dump(), TestParse(), TestParseRejects(), ptr(), seedWorkspaces(), TestListPageBetween() (+7 more)

### Community 147 - "newStubStore"
Cohesion: 0.17
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 149 - "load-test.sh"
Cohesion: 0.25
Nodes (5): GQL, LC_ALL, ORG_ID, ORG_NAME, load-test.sh script

### Community 150 - "net/http.Handler"
Cohesion: 0.05
Nodes (29): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+21 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "store.Organization"
Cohesion: 0.16
Nodes (7): missingOrganizationStub, providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), demoOrganizations(), organizationPermissions(), organizationResource()

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "failed"
Cohesion: 0.10
Nodes (9): splitGitHubRepository(), githubHeaders(), retryableCommitStatus(), githubOwnerAndRepo(), github, githubApp, provider, PullRequestInfo (+1 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.17
Nodes (25): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+17 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "azure"
Cohesion: 0.19
Nodes (9): azureBranch(), azureEventTypes(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), bitbucketEvents(), azure, azureRepo (+1 more)

### Community 163 - "Dispatcher"
Cohesion: 0.10
Nodes (7): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams, sharedStub

### Community 166 - "Dispatcher"
Cohesion: 0.19
Nodes (7): connectionFor(), jobURL(), strValue(), summary(), TestSummaryPatterns(), Dispatcher, StatusDispatcher

### Community 167 - "Executor"
Cohesion: 0.07
Nodes (24): Executor, LogPublisher, redactor, jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), isTerminalStatus(), isTransient() (+16 more)

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 170 - "workspaceTagBindings"
Cohesion: 0.24
Nodes (9): RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), identifierStringAttribute(), validateTagBindings(), workspaceTagBindings(), RequestRelationship, ResourceIdentifier (+1 more)

### Community 172 - "ModuleVersion"
Cohesion: 0.17
Nodes (8): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 174 - "store.Job"
Cohesion: 0.06
Nodes (16): jobStub, statusQuerier, isCancelledStatus(), captureJobs(), driftSourceJob(), applyJobVariables(), jobVariableArguments(), jobWithVariables() (+8 more)

### Community 175 - "Dispatcher"
Cohesion: 0.16
Nodes (20): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+12 more)

### Community 176 - "dispatcherStore"
Cohesion: 0.14
Nodes (4): dispatcherStore, FailStuckNotificationOutboxParams, ReclaimStuckNotificationOutboxParams, RecordNotificationOutboxParams

### Community 178 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 179 - "Metrics"
Cohesion: 0.10
Nodes (6): Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 181 - ".Encrypt"
Cohesion: 0.15
Nodes (11): Task 2: Cipher and envelope, Task 5: Backfill implementation, backfillGlobalVariables(), backfillNotifications(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+3 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 190 - "Job"
Cohesion: 0.07
Nodes (3): GetJobByWorkspaceAndTriggerParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams

### Community 192 - "plan.go"
Cohesion: 0.22
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "Variable"
Cohesion: 0.20
Nodes (3): CreateVariableParams, UpdateVariableParams, Variable

### Community 197 - "fakeStore"
Cohesion: 0.24
Nodes (8): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "seedPolicyJob"
Cohesion: 0.14
Nodes (9): diffPaths(), TestBitbucketDiffPaths(), getJSON(), ownerAndRepo(), bitbucket, Branch, BranchPage, Group (+1 more)

### Community 203 - "jobflow.Step"
Cohesion: 0.09
Nodes (22): TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey(), confinedDir() (+14 more)

### Community 205 - "rsql.Node"
Cohesion: 0.11
Nodes (3): And, Or, ListSpec

### Community 206 - "Provider"
Cohesion: 0.19
Nodes (4): CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 208 - "Cipher"
Cohesion: 0.31
Nodes (13): Task 3: Rotation scan and re-encryption, envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue(), rotateVariables() (+5 more)

### Community 210 - "go_pkg_reflect"
Cohesion: 0.18
Nodes (12): collectionSpec, listArgs, afterString(), column(), predicate(), OrderBy(), ParseSort(), TestOrderByRendersSQL() (+4 more)

### Community 211 - "StringOrInt"
Cohesion: 0.18
Nodes (3): ProjectConnection, QueryResolver, WorkspaceConnection

### Community 212 - "Refresher"
Cohesion: 0.21
Nodes (12): NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+4 more)

### Community 213 - "addDestination"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 216 - "retention/retention_test.go"
Cohesion: 0.27
Nodes (7): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper, sweepStorage

### Community 218 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 219 - "Federated"
Cohesion: 0.24
Nodes (4): fakeStore, CreateFederatedParams, Federated, UpdateFederatedParams

### Community 220 - "store.WebhookEvent"
Cohesion: 0.19
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 221 - ".streamStepLog"
Cohesion: 0.15
Nodes (12): compareStreamIDs(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), TestCompareStreamIDs(), TestParseResumeID(), TestWriteDataSplitsMultilineOutput() (+4 more)

### Community 223 - "Implementation"
Cohesion: 0.22
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 225 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 226 - "deliver_test.go"
Cohesion: 0.28
Nodes (15): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+7 more)

### Community 227 - "listQuery"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 229 - "streamEvents"
Cohesion: 0.19
Nodes (5): SubscriptionResolver, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 230 - "teamStub"
Cohesion: 0.20
Nodes (3): teamStub, newTeamStub(), TestTeamJSONAPI()

### Community 233 - "Resolver"
Cohesion: 0.16
Nodes (5): OrganizationResolver, ProjectResolver, Resolver, ResolverRoot, TestOwnerRule()

### Community 235 - "failed"
Cohesion: 0.12
Nodes (29): newAzure(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff(), PostPullRequestComment() (+21 more)

### Community 238 - "Attr"
Cohesion: 0.26
Nodes (7): exists(), likePattern(), relate(), Compare, Op, Attr, Kind

### Community 239 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 241 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 242 - "log/slog.Logger"
Cohesion: 0.13
Nodes (18): AccessTokenStore, Deps, metricsSource, Validator, shutdownTelemetryWith(), startScheduler(), Deps, Deps (+10 more)

### Community 243 - "provider-acceptance"
Cohesion: 0.18
Nodes (11): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, provider-acceptance, terraform, env, runs-on, services (+3 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 245 - "Review Focus"
Cohesion: 0.22
Nodes (10): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 6: Wiring and round-trip test, Task 7: Documentation and graph (+2 more)

### Community 246 - "New"
Cohesion: 0.12
Nodes (22): New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope(), TestGetStepLogRequiresToken() (+14 more)

### Community 247 - "loadPage"
Cohesion: 0.24
Nodes (3): DB, failingDB, loadPage()

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 250 - "Review Focus"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 253 - "Service"
Cohesion: 0.24
Nodes (7): Service, Store, NewIssuerKeys(), audiences(), authorized(), claimsMatch(), claimValueMatches()

### Community 255 - "where.go"
Cohesion: 0.15
Nodes (30): TestAzureDiscovery(), TestBitbucketCloudDiscovery(), TestBitbucketRequiresToken(), TestBitbucketServerDiscovery(), appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation() (+22 more)

### Community 259 - "Accepted limits in 1.0"
Cohesion: 0.22
Nodes (8): Accepted limits in 1.0, API shape, Authentication, Executor and VCS, Operations, Resource fields, Security, Upgrade

### Community 262 - "io.Reader"
Cohesion: 0.06
Nodes (17): cleanupReadCloser, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend, cleanKey() (+9 more)

### Community 263 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 264 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 265 - ".fetch"
Cohesion: 0.33
Nodes (5): effectivePort(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 266 - "Review Focus"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 267 - "query/rsql.go"
Cohesion: 0.31
Nodes (4): And, Compare, Op, Or

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "Review Focus"
Cohesion: 0.33
Nodes (7): permissions, permissions, contents, id-token, packages, permissions, permissions

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.12
Nodes (23): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+15 more)

### Community 274 - "steps"
Cohesion: 0.23
Nodes (15): steps, runs-on, steps, steps, image-scan, secret-scan, test, steps (+7 more)

### Community 275 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 276 - "oauth_test.go"
Cohesion: 0.25
Nodes (7): NewCodeVerifier(), NewCookieSigner(), TestConsentPageEscapesAndShowsLimits(), TestCookieBindsAndDetectsTampering(), TestNewCodeVerifier(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect()

### Community 277 - "with"
Cohesion: 0.14
Nodes (14): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+6 more)

### Community 280 - "vcs/ssrf.go"
Cohesion: 0.33
Nodes (5): disallowedDestination(), blockedAddress(), TestBlockedAddressRanges(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint()

### Community 282 - "ParseRSQL"
Cohesion: 0.48
Nodes (6): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors()

### Community 283 - "ParseRSQL"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 284 - "parseContextPatch"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 292 - "sync.Mutex"
Cohesion: 0.33
Nodes (3): contextLock(), terminalRaceQuerier, commentServer

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 296 - "redis"
Cohesion: 0.16
Nodes (14): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, runs-on, services, env, runs-on, services (+6 more)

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

### Community 378 - "stubStore"
Cohesion: 0.07
Nodes (6): runTriggerStub, templateStub, newTemplateStub(), TestTemplateJSONAPI(), Template, stubStore

## Knowledge Gaps
- **19 isolated node(s):** `GQL`, `LC_ALL`, `ORG_ID`, `ORG_NAME`, `LC_ALL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 789 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **141 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `WriteError`, `ModuleVersion`, `github.com/aminbenmansour/terrakube-go/internal/store.Webhook`, `log/slog.Logger`, `net/http.Handler`, `store.Organization`, `doJSON`, `api/main.go`, `store.Team`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **What connects `GQL`, `LC_ALL`, `ORG_ID` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05896595926506196 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `New` to `testing.T`, `api/main.go`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.04326710816777042 - nodes in this community are weakly interconnected._
- **Why does `Upgrade` connect `New` to `Import and export`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._