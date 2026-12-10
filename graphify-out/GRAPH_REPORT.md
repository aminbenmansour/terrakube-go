# Graph Report - terrakube-go  (2026-12-10)

## Corpus Check
- 798 files · ~432,141 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7151 nodes · 34914 edges · 362 communities (209 shown, 153 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5418 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `2c6ced34`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- .Encrypt
- NewCipher
- 0001_core.sql
- context.Context
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- runTriggerAPI
- newFixture
- New
- Module
- stubQuerier
- Job
- jobs
- net/http/httptest.ResponseRecorder
- store.Workspace
- Flags
- New
- sqlc Generation Config
- backup.go
- .Verify
- upstreamCapture
- store.Action
- Querier
- Local Dev Services Script
- Compose Build Configuration
- Compose Environment Settings
- Postgres Compose Service
- api/main.go
- Link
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
- failed
- inspect.go
- gitSource
- Item
- newFakeProvider
- getJSON
- Go Module Definition
- newDispatcher
- testing.T
- newService
- executor-e2e.sh
- FederatedClaim
- graphql/collections.go
- net/http.Handler
- package.json
- Contributing Guide
- stringPtr
- log/slog.Logger
- fakeStore
- tfstate.Layout
- dex-config.yaml
- NewLayout
- Authenticate
- models
- .Query
- Dispatcher
- ParseRSQL
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- Dispatcher
- Schedule
- where_test.go
- organization
- Refresher
- newRegistryStub
- graphql/models.go
- notificationSendAPI
- Deps
- newExecutionContext
- encryptedStore
- REST contract, captured from upstream
- streamEvents
- pat.py
- ListSpec
- idsFrom
- History
- Secret key rotation — design
- plan.go
- Kubernetes
- Import and export
- net/http.Handler
- Schedule
- stubStore
- newTestExecutor
- environment
- deliver_test.go
- vcsStub
- newTestService
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- doJSON
- Security policy
- Queries
- executionContext
- ui-rest-inventory.sh
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- fake-terraform.sh
- Team
- time.Time
- store.Job
- Service
- .CreateNotificationConfiguration
- ui-smoke.sh
- Repository
- sshAgentStub
- registryStub
- capture.sh
- 0008_action.sql
- fakeQuerier
- .EnqueueJob
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- New
- latestVersion
- steps
- Job
- github.com/aminbenmansour/terrakube-go/internal/store.Webhook
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- Parse
- newStubStore
- cron.go
- net/http.Request
- 0005_graphql_entities.sql
- New
- 0029_provider_module.sql
- vcs
- store.Project
- .handle
- generated.go
- 0030_policy.sql
- Module
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- queue.Queue
- queue.Queue
- Tag
- Workspacetag
- newFakeProvider
- stubQuerier
- ui.go
- transientError
- .build
- Globalvar
- time.Duration
- Cipher
- Metrics
- Threat model
- ._Organization
- opabinary_test.go
- Webhook
- ._WorkspaceTag
- policy_evaluation
- address
- renderChangesTable
- plan.go
- PolicyAttachment
- PolicyExemption
- RSQL filters in SQL — design
- ResourceIdentifier
- Provider
- WorkspaceRunTrigger
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- .QueryRow
- Step
- 0009_collection.sql
- Load
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- Resolver
- NotificationTriggerConnection
- notification/payload_test.go
- PolicySet
- releases_test.go
- getJSON
- ModuleVersion
- CliAuthSession
- .enqueue
- Secret encryption at rest — design
- io.Reader
- StringOrInt
- ProjectAccess
- rsql.Node
- PolicyAttachment
- tarGzEntries
- PolicySetParameter
- Reference
- Implementation
- Access
- PageInfo
- models_gen.go
- NewShared
- githubApp
- listQuery
- .CreateWebhookEvent
- SendCommitStatus
- NewPublicRegistry
- Content
- Review Focus
- AccessConnection
- JobConnection
- stubStore
- ProjectAccessConnection
- workspace_run_trigger
- TemplateConnection
- WorkspaceConnection
- notification/payload.go
- webhook
- where_test.go
- PolicyEvaluation
- policyStub
- Observability
- NotificationConfiguration
- Permissions
- tagStub
- PolicyOverride
- clilogin/handler_test.go
- OrganizationResolver
- branchRestrictionRefusal
- .listVCSRepositories
- collectionStub
- 0016_cli_auth_session.sql
- Address
- 0031_federated.sql
- newJWKSServer
- steps
- ParseRSQL
- with
- ui_test.go
- Review Focus
- fakeStore
- content
- Runbook
- .CreateRepoWebhookDelivery
- schedule
- image
- NotificationTrigger
- postgres
- 0028_team_token.sql
- integration
- executor-e2e
- captureGrantStore
- vcsTestAPI
- ParsePage
- 0015_pat.sql
- api
- ingress
- Chart.yaml
- values.yaml
- storage
- redis
- env
- .node
- minio
- executor
- postgres
- registry
- .ListMigratedWebhooksNeedingRetry
- FailStuckNotificationOutboxParams
- .ListGlobalVariableSecretsAfter
- .ListNotificationSecretsAfter
- .ListSSHKeySecretsAfter
- .ListVariableSecretsAfter
- .UpdateRepoWebhookDeliveryStatus
- compareStreamIDs
- parseResumeID
- backup.sh
- restore.sh
- .CountJobsByStatus
- failingRow

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 414 edges
3. `Queries` - 369 edges
4. `API` - 345 edges
5. `New()` - 220 edges
6. `WriteError()` - 199 edges
7. `stubQuerier` - 189 edges
8. `param()` - 117 edges
9. `ParseFieldsets()` - 110 edges
10. `WriteResource()` - 88 edges

## Surprising Connections (you probably didn't know these)
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 2: Serve archived logs from `/tfoutput/v1`` --references--> `Storage`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/config/config.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (362 total, 153 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (31): WriteResource(), BlockingReason(), writeIndex(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), optionalJSONList(), parseRunID() (+23 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (82): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+74 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - ".Encrypt"
Cohesion: 0.11
Nodes (13): Task 5: Backfill implementation, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+5 more)

### Community 4 - "NewCipher"
Cohesion: 0.11
Nodes (39): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs, TestBackfillEncryptsPlaintextRows() (+31 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "context.Context"
Cohesion: 0.04
Nodes (9): stubLists, SpanID(), withExternalUser(), fakeBackend, FindReusablePlanPRCommentParams, GetArchiveRow, RecordJobPRCommentParams, UpdateHistoryOutputParams (+1 more)

### Community 7 - "github.com/vektah/gqlparser/v2/ast.SelectionSet"
Cohesion: 0.09
Nodes (25): LogPublisher, logSink, policyResult, policySummary, policyViolation, redactor, TestLogSinkSplitsLinesAndKeepsTail(), TestLogSinkRedactsSecrets() (+17 more)

### Community 8 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.09
Nodes (34): TestTerrakubeCommandParsing(), globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID() (+26 more)

### Community 13 - "Job"
Cohesion: 0.09
Nodes (17): Executor, preparedWorkspace, TestSanitizeGitURL(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), branchTip(), configuredBranchName() (+9 more)

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (64): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+56 more)

### Community 17 - "store.Workspace"
Cohesion: 0.07
Nodes (8): workspaceStub, captureSteps(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), stringPointer(), workspaceBlocksDispatch(), applyStepStatus(), PRApplyLockDescription(), workspaceWithTags

### Community 18 - "Flags"
Cohesion: 0.23
Nodes (24): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+16 more)

### Community 19 - "New"
Cohesion: 0.06
Nodes (64): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+56 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "backup.go"
Cohesion: 0.09
Nodes (35): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+27 more)

### Community 22 - ".Verify"
Cohesion: 0.15
Nodes (5): DexValidator, Dex, fakeDex, contains(), stringSlice()

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "store.Action"
Cohesion: 0.14
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "Querier"
Cohesion: 0.03
Nodes (9): replay, ListGlobalVariableSecretsRow, ListNotificationSecretsRow, ListSSHKeySecretsRow, ListVariableSecretsRow, ListVCSSecretsAfterParams, ListVCSSecretsAfterRow, ListVCSSecretsRow (+1 more)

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
Nodes (64): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+56 more)

### Community 31 - "Link"
Cohesion: 0.07
Nodes (56): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+48 more)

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

### Community 44 - "failed"
Cohesion: 0.11
Nodes (37): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), diffPaths(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffPaths() (+29 more)

### Community 45 - "inspect.go"
Cohesion: 0.07
Nodes (40): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), blockAttributes(), hexCodePoint(), hexDigit() (+32 more)

### Community 46 - "gitSource"
Cohesion: 0.40
Nodes (5): gitConfig, TestGitSourceDetection(), gitSource(), isConfigurationTarball(), normalizeGitURL()

### Community 48 - "newFakeProvider"
Cohesion: 0.26
Nodes (18): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage(), TestGitHubAppTestNamesTheApp() (+10 more)

### Community 49 - "getJSON"
Cohesion: 0.14
Nodes (8): azureBranch(), azureEventTypes(), parseAzureSource(), bitbucketEvents(), azure, azureRepo, provider, WebhookSpec

### Community 51 - "newDispatcher"
Cohesion: 0.11
Nodes (29): Parse(), encode(), TestParseReadsScheduleTemplates(), TestParseReadsTheFlow(), TestParseRejectsUnreadableTemplates(), TestTypeForStep(), TypeForStep(), dispatcherWith() (+21 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (197): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+189 more)

### Community 53 - "newService"
Cohesion: 0.12
Nodes (9): stringPtr(), stringSlice(), newFakeStore(), fakeStore, Service, Store, CreatePatParams, Pat (+1 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "FederatedClaim"
Cohesion: 0.06
Nodes (28): federatedStub, IssuerKeys, fakeStore, Service, Store, decodeJWKPart(), NewIssuerKeys(), rsaPublicKey() (+20 more)

### Community 56 - "graphql/collections.go"
Cohesion: 0.18
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

### Community 57 - "net/http.Handler"
Cohesion: 0.04
Nodes (38): authorization, missingOrganizationStub, main(), run(), Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams() (+30 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "stringPtr"
Cohesion: 0.06
Nodes (65): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), evaluationRow(), policyTestAPI(), servePolicy() (+57 more)

### Community 61 - "log/slog.Logger"
Cohesion: 0.08
Nodes (25): AccessTokenStore, Deps, Validator, shutdownTelemetryWith(), captureJobs(), Resolve(), connectionFor(), formatApply() (+17 more)

### Community 62 - "fakeStore"
Cohesion: 0.15
Nodes (17): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+9 more)

### Community 63 - "tfstate.Layout"
Cohesion: 0.13
Nodes (14): Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, postContext(), TestContextWritesRejectTerminalFailure(), TestContextWritesRequireAToken() (+6 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.05
Nodes (84): connect(), main(), run(), main(), run(), main(), run(), Locker (+76 more)

### Community 67 - "Authenticate"
Cohesion: 0.07
Nodes (35): Deps, EventSource, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller() (+27 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - ".Query"
Cohesion: 0.18
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 70 - "Dispatcher"
Cohesion: 0.11
Nodes (5): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 71 - "ParseRSQL"
Cohesion: 0.24
Nodes (6): And, Compare, Node, Op, Or, parser

### Community 73 - "Dispatcher"
Cohesion: 0.11
Nodes (11): channelLabel(), Configuration, networkCause(), parseRetryAfter(), NewDispatcher(), strPtr(), DeliveryMetrics, deliveryRecorder (+3 more)

### Community 74 - "Schedule"
Cohesion: 0.14
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 75 - "where_test.go"
Cohesion: 0.27
Nodes (5): column(), predicate(), likePattern(), builder, Field

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Refresher"
Cohesion: 0.19
Nodes (13): isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+5 more)

### Community 78 - "newRegistryStub"
Cohesion: 0.08
Nodes (38): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+30 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 81 - "Deps"
Cohesion: 0.08
Nodes (18): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+10 more)

### Community 82 - "newExecutionContext"
Cohesion: 0.13
Nodes (4): fakeEvents, newExecutionContext(), Bus, Event

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "streamEvents"
Cohesion: 0.19
Nodes (5): SubscriptionResolver, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "ListSpec"
Cohesion: 0.23
Nodes (8): exists(), likePattern(), relate(), Compare, Op, Attr, Kind, ListSpec

### Community 88 - "idsFrom"
Cohesion: 0.22
Nodes (3): organizationScope(), TestOrganizationScope(), idsFrom()

### Community 89 - "History"
Cohesion: 0.07
Nodes (6): artifactStore, historyStub, reliabilityStore, GetHistoryByJobReferenceParams, History, stubStore

### Community 90 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 91 - "plan.go"
Cohesion: 0.17
Nodes (19): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+11 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "net/http.Handler"
Cohesion: 0.06
Nodes (36): Claims, Type, Deps, handler, ClaimsFromContext(), Classify(), ExtractToken(), WithClaims() (+28 more)

### Community 95 - "Schedule"
Cohesion: 0.20
Nodes (4): discoveryStub, mutableQuerier, terminalRaceQuerier, commentServer

### Community 96 - "stubStore"
Cohesion: 0.08
Nodes (5): runTriggerStub, templateStub, newTemplateStub(), TestTemplateJSONAPI(), stubStore

### Community 97 - "newTestExecutor"
Cohesion: 0.17
Nodes (14): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+6 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.19
Nodes (18): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+10 more)

### Community 101 - "vcsStub"
Cohesion: 0.10
Nodes (5): CreateRepoWebhookParams, RepoWebhook, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams, sharedStub

### Community 102 - "newTestService"
Cohesion: 0.13
Nodes (21): AuthorizeRequest, fakeStore, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+13 more)

### Community 103 - "github.com/aminbenmansour/terrakube-go/internal/store.Organization"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 104 - "doJSON"
Cohesion: 0.15
Nodes (9): githubHeaders(), isDigits(), retryableCommitStatus(), doJSON(), githubOwnerAndRepo(), headerValue(), github, gitlab (+1 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "Queries"
Cohesion: 0.02
Nodes (4): createTestWorkspace(), DBTX, MigrateWorkspaceProjectParams, Queries

### Community 114 - "Team"
Cohesion: 0.10
Nodes (5): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore, Team

### Community 115 - "time.Time"
Cohesion: 0.12
Nodes (16): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+8 more)

### Community 116 - "store.Job"
Cohesion: 0.06
Nodes (20): jobStub, cancelRunStore, statusQuerier, isCancelledStatus(), driftSourceJob(), isCancelledStatus(), applyJobVariables(), jobVariableArguments() (+12 more)

### Community 117 - "Service"
Cohesion: 0.08
Nodes (15): Exchanger, Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode() (+7 more)

### Community 118 - ".CreateNotificationConfiguration"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 121 - "sshAgentStub"
Cohesion: 0.27
Nodes (7): effectivePort(), originMatches(), effectivePort(), nextPageURL(), sameOrigin(), Deps, source

### Community 123 - "registryStub"
Cohesion: 0.11
Nodes (6): registryStub, filterVersions(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "fakeQuerier"
Cohesion: 0.12
Nodes (5): nestedStub, fakeQuerier, CreateVariableParams, UpdateVariableParams, Variable

### Community 127 - ".EnqueueJob"
Cohesion: 0.16
Nodes (11): fakeQueue, JobQueue, NewDispatcher(), fakeQueue, fakeQueue, JobQueue, JobQueue, stubJobQueue (+3 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 139 - "New"
Cohesion: 0.24
Nodes (7): Deps, ConsentPage(), ErrorPage(), New(), writeHTML(), writeJSON(), TestConsentPageEscapesAndShowsLimits()

### Community 140 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "Job"
Cohesion: 0.09
Nodes (3): ApproveJobParams, SetJobOverrideSourceParams, UpdateJobPlanChangesParams

### Community 143 - "github.com/aminbenmansour/terrakube-go/internal/store.Webhook"
Cohesion: 0.07
Nodes (11): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), vcsConnection(), isWebhookAtomicHref(), parseWebhookHref() (+3 more)

### Community 144 - "github.com/aminbenmansour/terrakube-go/internal/store.Organization"
Cohesion: 0.10
Nodes (6): policyNotifyStore, scopeIDs(), demoOrganizations(), dispatcherStore, CreateOrganizationParams, RecordNotificationOutboxParams

### Community 145 - "Parse"
Cohesion: 0.18
Nodes (14): Parse(), dump(), TestParse(), TestParseRejects(), ptr(), seedWorkspaces(), TestListPageBetween(), TestListPageFilters() (+6 more)

### Community 147 - "newStubStore"
Cohesion: 0.17
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 149 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 150 - "net/http.Request"
Cohesion: 0.07
Nodes (10): API, New(), param(), parseList(), strPtr(), unknownCollection(), writeInUseConflict(), ParseFieldsets() (+2 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "New"
Cohesion: 0.10
Nodes (22): main(), run(), NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken() (+14 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "store.Project"
Cohesion: 0.14
Nodes (9): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, fakeWorkspaceStore, OrganizationStore (+1 more)

### Community 157 - ".handle"
Cohesion: 0.10
Nodes (13): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), requestLogger(), Extract(), Inject(), exportedSpans() (+5 more)

### Community 159 - "generated.go"
Cohesion: 0.11
Nodes (5): ComplexityRoot, DirectiveRoot, NotificationConfigurationResolver, ProjectResolver, ResolverRoot

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "Module"
Cohesion: 0.15
Nodes (8): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 163 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.12
Nodes (10): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), pgtypeTime(), Store, Sweeper (+2 more)

### Community 165 - "queue.Queue"
Cohesion: 0.33
Nodes (4): azureRepositoryName(), TestParseAzureSource(), Branch, BranchPage

### Community 166 - "queue.Queue"
Cohesion: 0.07
Nodes (5): captureLogPublisher, fakeQueue, JobQueue, fakePinger, TestWorkspaceLockHoldsTheRun()

### Community 168 - "Workspacetag"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 169 - "newFakeProvider"
Cohesion: 0.09
Nodes (18): decodeSecret(), New(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken() (+10 more)

### Community 171 - "stubQuerier"
Cohesion: 0.09
Nodes (4): CreateArchiveParams, SetJobVariablesParams, TempArchive, stubQuerier

### Community 172 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 174 - ".build"
Cohesion: 0.22
Nodes (10): collectionSpec, listArgs, afterString(), loadPage(), OrderBy(), ParseSort(), TestOrderByRendersSQL(), TestParseSort() (+2 more)

### Community 175 - "Globalvar"
Cohesion: 0.15
Nodes (3): globalVarStub, variableStore, Globalvar

### Community 176 - "time.Duration"
Cohesion: 0.10
Nodes (12): Deps, fakeLocker, JobLocker, envDuration(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff() (+4 more)

### Community 178 - "Cipher"
Cohesion: 0.26
Nodes (15): formatOldKeys(), logReport(), Task 3: Rotation scan and re-encryption, envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys() (+7 more)

### Community 179 - "Metrics"
Cohesion: 0.11
Nodes (8): metricsSource, startScheduler(), waitFor(), Deps, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 182 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 190 - "plan.go"
Cohesion: 0.22
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 191 - "PolicyAttachment"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 195 - "Provider"
Cohesion: 0.19
Nodes (4): CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 198 - ".QueryRow"
Cohesion: 0.15
Nodes (3): OrganizationNameTakenByOtherParams, SetJobAddressesParams, UpdateOrganizationParams

### Community 199 - "Step"
Cohesion: 0.15
Nodes (8): CreateSteps(), DefaultSteps(), Seed(), TestSeed(), YamlErrorStep(), ScheduleTemplate, Step, GetStepByJobAndNumberParams

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "Load"
Cohesion: 0.15
Nodes (21): Config, Storage, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envList() (+13 more)

### Community 204 - "Resolver"
Cohesion: 0.16
Nodes (4): DB, failingDB, Resolver, TestOwnerRule()

### Community 206 - "notification/payload_test.go"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 208 - "releases_test.go"
Cohesion: 0.17
Nodes (18): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+10 more)

### Community 209 - "getJSON"
Cohesion: 0.21
Nodes (5): getJSON(), ownerAndRepo(), bitbucket, Group, RepositoryPage

### Community 210 - "ModuleVersion"
Cohesion: 0.21
Nodes (4): refreshStore, CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 215 - "io.Reader"
Cohesion: 0.06
Nodes (19): cleanupReadCloser, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend (+11 more)

### Community 220 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 223 - "Implementation"
Cohesion: 0.22
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 225 - "Access"
Cohesion: 0.23
Nodes (3): fakeAccessTokenStore, contains(), Access

### Community 227 - "models_gen.go"
Cohesion: 0.23
Nodes (4): NotificationConfigurationConnection, NotificationConfigurationEdge, Query, Subscription

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 229 - "githubApp"
Cohesion: 0.26
Nodes (3): splitGitHubRepository(), githubApp, PullRequestInfo

### Community 230 - "listQuery"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 235 - "SendCommitStatus"
Cohesion: 0.32
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 239 - "Review Focus"
Cohesion: 0.20
Nodes (11): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 6: Wiring and round-trip test (+3 more)

### Community 242 - "stubStore"
Cohesion: 0.13
Nodes (14): New(), commentFixture(), newCommentAPI(), runTick(), stringPointer(), TestCommentIncludesChangesTableFromPlanJSON(), TestPolicySummary(), TestPostFailureIsRecorded() (+6 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 247 - "notification/payload.go"
Cohesion: 0.38
Nodes (11): buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank(), slackStatusColor() (+3 more)

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "where_test.go"
Cohesion: 0.38
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 250 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 255 - "Permissions"
Cohesion: 0.18
Nodes (10): canManageCollection(), canManageJob(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 262 - "branchRestrictionRefusal"
Cohesion: 0.29
Nodes (8): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), branchRestrictionRefusal(), firstConfiguredBranch(), runSource

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "Address"
Cohesion: 0.48
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.09
Nodes (32): jwksServer, dexFixture, oidcServer, decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGitHubAppUsesTheStoredAppID(), TestVCSDiscoveryGroups() (+24 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 276 - "ParseRSQL"
Cohesion: 0.48
Nodes (6): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors()

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 282 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 296 - "integration"
Cohesion: 0.33
Nodes (7): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env, runs-on, services, integration

### Community 297 - "executor-e2e"
Cohesion: 0.29
Nodes (7): runs-on, services, executor-e2e, image, options, ports, redis

### Community 298 - "captureGrantStore"
Cohesion: 0.40
Nodes (5): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow()

### Community 299 - "vcsTestAPI"
Cohesion: 0.60
Nodes (5): newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 300 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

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

### Community 356 - "compareStreamIDs"
Cohesion: 0.67
Nodes (3): compareStreamIDs(), splitStreamID(), TestCompareStreamIDs()

### Community 357 - "parseResumeID"
Cohesion: 0.67
Nodes (3): parseResumeID(), TestParseResumeID(), validStreamID()

## Knowledge Gaps
- **11 isolated node(s):** `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG`, `TF_LOG_PATH` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 742 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **153 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `.Encrypt`, `NewCipher`, `context.Context`, `Module`, `stubQuerier`, `Job`, `store.Workspace`, `New`, `store.Action`, `api/main.go`, `Item`, `testing.T`, `newService`, `FederatedClaim`, `net/http.Handler`, `stringPtr`, `log/slog.Logger`, `fakeStore`, `Authenticate`, `Dispatcher`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `Dispatcher`, `Schedule`, `Refresher`, `newRegistryStub`, `notificationSendAPI`, `encryptedStore`, `History`, `net/http.Handler`, `stubStore`, `newTestExecutor`, `vcsStub`, `Queries`, `github.com/aminbenmansour/terrakube-go/internal/rsql.Node`, `Team`, `time.Time`, `store.Job`, `Service`, `registryStub`, `fakeQuerier`, `.EnqueueJob`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `Job`, `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `Workspace`, `Module`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `.ListAccessByWorkspaceAndNames`, `Tag`, `newFakeProvider`, `.CreateProjectAccess`, `stubQuerier`, `Globalvar`, `time.Duration`, `Metrics`, `Webhook`, `PolicyExemption`, `Provider`, `WorkspaceRunTrigger`, `.QueryRow`, `Step`, `PolicySet`, `ModuleVersion`, `CliAuthSession`, `.enqueue`, `.CreateNotificationConfiguration`, `rsql.Node`, `PolicyAttachment`, `PolicySetParameter`, `Reference`, `Implementation`, `.CreateWebhookEvent`, `.CreateSSHKey`, `.CreateVCS`, `Content`, `Review Focus`, `PolicyEvaluation`, `store.Agent`, `policyStub`, `tagStub`, `.CreateNotificationTrigger`, `PolicyOverride`, `.GetTemplate`, `collectionStub`, `Address`, `.WorkspaceNameTaken`, `fakeStore`, `.UpdateJobOutput`, `.CreateRepoWebhookDelivery`, `.ListNotificationDeliveriesByWorkspace`, `.UpdateTag`, `.FailStuckRunTriggerEvents`, `vcsTestAPI`, `.ReclaimStuckRunTriggerEvents`, `.UpdateWorkspacePolicyCompliance`, `.AddNotificationConfigurationTemplate`, `.CountEnabledRunTriggersBySource`, `.DeleteWebhookDelivery`, `.GetTagByName`, `FailStuckNotificationOutboxParams`, `.NotificationOutboxExistsForWorkspace`, `.RecordWebhookDelivery`, `.ListGlobalVariableSecretsAfter`, `.ListNotificationSecretsAfter`, `.ListSSHKeySecretsAfter`, `.ListVariableSecretsAfter`, `.UpdateCollection`, `.UpdateRepoWebhookDeliveryStatus`, `.CountJobsByStatus`?**
  _High betweenness centrality (0.046) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.06322393822393822 - nodes in this community are weakly interconnected._
- **Why does `API` connect `net/http.Request` to `WriteError`, `Module`, `.listVCSRepositories`, `NewPublicRegistry`, `github.com/aminbenmansour/terrakube-go/internal/store.Webhook`, `net/http.Handler`, `log/slog.Logger`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.04609929078014184 - nodes in this community are weakly interconnected._
- **Why does `seedPolicyJob()` connect `NewLayout` to `context.Context`, `Step`, `Queries`, `Job`, `PolicySet`, `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `store.Workspace`, `New`, `testing.T`, `store.Job`, `.enqueue`, `rsql.Node`, `PolicyAttachment`, `log/slog.Logger`, `api/main.go`, `tfstate.Layout`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._