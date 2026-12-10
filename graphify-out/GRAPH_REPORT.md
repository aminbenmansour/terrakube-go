# Graph Report - terrakube-go  (2026-12-10)

## Corpus Check
- 794 files · ~428,167 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7104 nodes · 34629 edges · 273 communities (192 shown, 81 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5389 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `b3bbde1e`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- .Query
- NewCipher
- 0001_core.sql
- store.Globalvar
- github.com/99designs/gqlgen/graphql.Marshaler
- Schedule
- newFixture
- New
- .registryOrganization
- context.Context
- Job
- jobs
- net/http/httptest.ResponseRecorder
- stubQuerier
- Flags
- New
- sqlc Generation Config
- backup.go
- upstreamCapture
- store.Action
- New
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
- Job
- Workspace
- collectionStub
- NotificationTriggerConnection
- getJSON
- Go Module Definition
- newDispatcher
- testing.T
- Pat
- executor-e2e.sh
- FederatedClaim
- graphql/collections.go
- logSink
- package.json
- Contributing Guide
- stringPtr
- net/http.ResponseWriter
- cancelRunStore
- NewContext
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- logSink
- Dispatcher
- ParseRSQL
- Step
- RepoWebhook
- Tag
- where_test.go
- organization
- models_gen.go
- newRegistryStub
- graphql/models.go
- notificationSendAPI
- Deps
- generated.go
- fakeQuerier
- REST contract, captured from upstream
- Resolver
- pat.py
- ListSpec
- idsFrom
- History
- .Query
- Template
- Kubernetes
- Import and export
- Handler
- webhookWriteStub
- stubStore
- newFakeProvider
- environment
- deliver_test.go
- New
- vcsStub
- newTestService
- plan.go
- webhook/providers.go
- Security policy
- Querier
- newTestExecutor
- grantsAPI
- ui-rest-inventory.sh
- .Exchange
- fake-terraform.sh
- Team
- ProjectAccess
- listQuery
- CliAuthSession
- .CreateNotificationConfiguration
- ui-smoke.sh
- Repository
- Project
- inspect.go
- registryStub
- capture.sh
- 0008_action.sql
- newService
- jobflow_test.go
- TemplateConnection
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- New
- ._Project
- steps
- github.com/aminbenmansour/terrakube-go/internal/store.Webhook
- doJSON
- Permissions
- policyStub
- newStubStore
- cron.go
- net/http.Request
- PolicyEvaluation
- 0005_graphql_entities.sql
- Handler
- 0029_provider_module.sql
- vcs
- github.com/aminbenmansour/terrakube-go/internal/queue.Message
- latestVersion
- names.go
- 0030_policy.sql
- io.Reader
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- BranchPage
- memStorage
- Workspacetag
- query.go
- newService
- parser
- ui.go
- transientError
- .build
- Event
- Address
- vcsTestAPI
- Review Focus
- Metrics
- Threat model
- failingBackend
- .node
- cleanKey
- policy_evaluation
- address
- S3
- storage.Backend
- Local
- RSQL filters in SQL — design
- ResourceIdentifier
- 0009_collection.sql
- Load
- releases_test.go
- githubApp
- Secret encryption at rest — design
- io.ReadCloser
- .QueryRow
- Module
- tarGzEntries
- Content
- Access
- Dispatcher
- NewShared
- TeamToken
- AccessConnection
- SendCommitStatus
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- workspace_run_trigger
- webhook
- Observability
- PolicyOverride
- clilogin/handler_test.go
- log/slog.Logger
- 0016_cli_auth_session.sql
- fakeStore
- 0031_federated.sql
- newJWKSServer
- steps
- with
- content
- Runbook
- schedule
- image
- postgres
- 0028_team_token.sql
- integration
- executor-e2e
- 0015_pat.sql
- api
- ingress
- Chart.yaml
- values.yaml
- storage
- redis
- env
- minio
- executor
- postgres
- registry
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 413 edges
3. `Queries` - 368 edges
4. `API` - 345 edges
5. `New()` - 220 edges
6. `WriteError()` - 199 edges
7. `stubQuerier` - 189 edges
8. `Job` - 126 edges
9. `param()` - 117 edges
10. `ParseFieldsets()` - 110 edges

## Surprising Connections (you probably didn't know these)
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go
- `RBAC: permission resolution and `/access-token/v1` Implementation Plan` --references--> `Flags`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go
- `Task 3: `/access-token/v1` permission endpoints` --references--> `Permissions`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go
- `Task 3: Transparent store decorator` --references--> `fakeQuerier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/store_test.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (273 total, 81 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (32): BlockingReason(), configurationVersionResource(), policyCheckResource(), activeRunStatus(), approvalGateStatus(), failedJobStatus(), optionalJSONList(), parseRunID() (+24 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (71): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+63 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - ".Query"
Cohesion: 0.04
Nodes (16): DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow, ListSSHKeySecretsAfterParams (+8 more)

### Community 4 - "NewCipher"
Cohesion: 0.06
Nodes (68): main(), run(), main(), run(), main(), run(), Locker, Global Constraints (+60 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "store.Globalvar"
Cohesion: 0.14
Nodes (3): globalVarStub, variableStore, Globalvar

### Community 7 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.04
Nodes (7): JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, PageInfo, WorkspaceTagConnection, WorkspaceTagEdge

### Community 8 - "Schedule"
Cohesion: 0.11
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.07
Nodes (38): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), TestTerrakubeCommandParsing(), globToRegex(), matchBranch() (+30 more)

### Community 11 - ".registryOrganization"
Cohesion: 0.17
Nodes (7): missingOrganizationStub, providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), organizationPermissions(), organizationResource(), Organization

### Community 12 - "context.Context"
Cohesion: 0.01
Nodes (25): sshAgentStub, stubLists, stubQuerier, vcsStub, workspaceStub, captureLogPublisher, fakeLocker, fakeQueue (+17 more)

### Community 13 - "Job"
Cohesion: 0.07
Nodes (32): Executor, preparedWorkspace, TestSanitizeGitURL(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), driftSourceJob(), isCancelledStatus() (+24 more)

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (64): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+56 more)

### Community 17 - "stubQuerier"
Cohesion: 0.07
Nodes (4): CreateArchiveParams, SetJobVariablesParams, TempArchive, stubQuerier

### Community 18 - "Flags"
Cohesion: 0.23
Nodes (24): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+16 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (79): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+71 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "backup.go"
Cohesion: 0.09
Nodes (31): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect() (+23 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "store.Action"
Cohesion: 0.13
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "New"
Cohesion: 0.14
Nodes (21): New(), New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope() (+13 more)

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
Nodes (65): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+57 more)

### Community 31 - "Link"
Cohesion: 0.07
Nodes (54): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+46 more)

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
Cohesion: 0.09
Nodes (41): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), diffPaths(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffPaths() (+33 more)

### Community 45 - "Job"
Cohesion: 0.15
Nodes (32): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+24 more)

### Community 46 - "Workspace"
Cohesion: 0.10
Nodes (11): gitConfig, TestGitSourceDetection(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch(), gitSource(), isConfigurationTarball(), normalizeGitURL(), PRApplyLockDescription() (+3 more)

### Community 47 - "collectionStub"
Cohesion: 0.07
Nodes (4): collectionStub, Collection, Item, Reference

### Community 49 - "getJSON"
Cohesion: 0.22
Nodes (7): azureBranch(), azureEventTypes(), parseAzureSource(), bitbucketEvents(), azure, azureRepo, WebhookSpec

### Community 51 - "newDispatcher"
Cohesion: 0.13
Nodes (22): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling() (+14 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (187): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+179 more)

### Community 53 - "Pat"
Cohesion: 0.13
Nodes (8): stringPtr(), stringSlice(), fakeStore, Service, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "FederatedClaim"
Cohesion: 0.07
Nodes (21): federatedStub, DexValidator, IssuerKeys, fakeStore, Service, Store, contains(), stringSlice() (+13 more)

### Community 56 - "graphql/collections.go"
Cohesion: 0.18
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

### Community 57 - "logSink"
Cohesion: 0.08
Nodes (16): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), authorizationFrom(), permissionDeniedDetail(), writePermissionDenied(), NewPAT() (+8 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "stringPtr"
Cohesion: 0.10
Nodes (32): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+24 more)

### Community 61 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (21): vcsAttrs, strPtr(), NewPublicRegistry(), registryLimit(), writeInUseConflict(), decodeVCSAttrs(), discoveryPage(), NewVCS() (+13 more)

### Community 62 - "cancelRunStore"
Cohesion: 0.09
Nodes (5): discoveryStub, cancelRunStore, mutableQuerier, terminalRaceQuerier, commentServer

### Community 63 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.05
Nodes (71): Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, gitOutput(), initGitRepo() (+63 more)

### Community 67 - "Authenticate"
Cohesion: 0.05
Nodes (48): main(), run(), shutdownTelemetryWith(), Deps, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL() (+40 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "logSink"
Cohesion: 0.08
Nodes (24): logSink, policyResult, policySummary, policyViolation, redactor, captureSteps(), TestLogSinkRedactsSecrets(), TestNilRedactorIsSafe() (+16 more)

### Community 70 - "Dispatcher"
Cohesion: 0.11
Nodes (6): Dispatcher, fakeStore, Store, CreateJobParams, ListPolicyDriftCandidatesRow, SetWorkspaceLastJobParams

### Community 71 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 72 - "Step"
Cohesion: 0.11
Nodes (5): fakeStore, CreateStepParams, GetStepByJobAndNumberParams, Step, stubQuerier

### Community 73 - "RepoWebhook"
Cohesion: 0.22
Nodes (13): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+5 more)

### Community 75 - "where_test.go"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "models_gen.go"
Cohesion: 0.07
Nodes (9): ComplexityRoot, OrganizationConnection, OrganizationEdge, ProjectConnection, ProjectEdge, Query, Subscription, WorkspaceConnection (+1 more)

### Community 78 - "newRegistryStub"
Cohesion: 0.10
Nodes (31): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+23 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 81 - "Deps"
Cohesion: 0.09
Nodes (14): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+6 more)

### Community 82 - "generated.go"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 83 - "fakeQuerier"
Cohesion: 0.06
Nodes (10): nestedStub, policyNotifyStore, encryptedStore, fakeQuerier, CreateVariableParams, NotificationConfiguration, Ssh, UpdateVariableParams (+2 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Resolver"
Cohesion: 0.10
Nodes (9): ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule(), streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace() (+1 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "ListSpec"
Cohesion: 0.28
Nodes (8): exists(), likePattern(), relate(), Compare, Op, Attr, Kind, ListSpec

### Community 88 - "idsFrom"
Cohesion: 0.17
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 89 - "History"
Cohesion: 0.13
Nodes (5): artifactStore, historyStub, reliabilityStore, GetHistoryByJobReferenceParams, History

### Community 90 - ".Query"
Cohesion: 0.06
Nodes (51): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+43 more)

### Community 91 - "Template"
Cohesion: 0.13
Nodes (5): templateStub, newTemplateStub(), TestTemplateJSONAPI(), fakeStore, Template

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.09
Nodes (25): Claims, Type, Deps, handler, Authenticate(), TestIdentityRoundTripsThroughContext(), WithIdentity(), ClaimsFromContext() (+17 more)

### Community 95 - "webhookWriteStub"
Cohesion: 0.18
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 96 - "stubStore"
Cohesion: 0.05
Nodes (10): jobStub, statusQuerier, isCancelledStatus(), policyStatus(), Publisher, publishingStore, stubQuerier, stubStore (+2 more)

### Community 97 - "newFakeProvider"
Cohesion: 0.22
Nodes (20): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+12 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.19
Nodes (18): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+10 more)

### Community 100 - "New"
Cohesion: 0.09
Nodes (25): main(), run(), NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken() (+17 more)

### Community 101 - "vcsStub"
Cohesion: 0.10
Nodes (7): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, sharedStub

### Community 102 - "newTestService"
Cohesion: 0.15
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 103 - "plan.go"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 104 - "webhook/providers.go"
Cohesion: 0.18
Nodes (15): authorEmail(), azureBranch(), parseBitbucket(), parseBitbucketDeliveries(), TestBitbucketMultiChangePushFansOut(), azurePayload, azureRepository, azureUser (+7 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "Querier"
Cohesion: 0.02
Nodes (8): replay, createTestProject(), GetProjectByNameParams, MigrateWorkspaceProjectParams, Querier, Queries, RecordJobPRCommentParams, UpdateHistoryOutputParams

### Community 107 - "newTestExecutor"
Cohesion: 0.17
Nodes (14): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+6 more)

### Community 108 - "grantsAPI"
Cohesion: 0.18
Nodes (16): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName() (+8 more)

### Community 110 - ".Exchange"
Cohesion: 0.15
Nodes (8): TokenResponse, decodeGroups(), hashCode(), int32Value(), randomToken(), sanitizeName(), stringValue(), IssueCliAuthCodeParams

### Community 114 - "Team"
Cohesion: 0.11
Nodes (5): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore, Team

### Community 116 - "listQuery"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 117 - "CliAuthSession"
Cohesion: 0.08
Nodes (12): Dex, Exchanger, fakeDex, fakeStore, Service, Store, TokenIssuer, cliRedirect() (+4 more)

### Community 118 - ".CreateNotificationConfiguration"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 121 - "Project"
Cohesion: 0.26
Nodes (9): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, fakeWorkspaceStore, WorkspaceStore (+1 more)

### Community 122 - "inspect.go"
Cohesion: 0.09
Nodes (36): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), parseHCLItems(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected() (+28 more)

### Community 123 - "registryStub"
Cohesion: 0.05
Nodes (13): registryStub, filterVersions(), CreateImplementationParams, CreateProviderParams, CreateProviderVersionParams, GetProviderByOrganizationAndNameParams, GetProviderVersionByNumberParams, Implementation (+5 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 127 - "jobflow_test.go"
Cohesion: 0.07
Nodes (47): fakeQueue, JobQueue, CreateSteps(), DefaultSteps(), Parse(), Seed(), encode(), TestParseReadsTheFlow() (+39 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 139 - "New"
Cohesion: 0.29
Nodes (7): Deps, ConsentPage(), ErrorPage(), New(), writeHTML(), writeJSON(), TestConsentPageEscapesAndShowsLimits()

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 143 - "github.com/aminbenmansour/terrakube-go/internal/store.Webhook"
Cohesion: 0.09
Nodes (9): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), vcsConnection(), isWebhookAtomicHref(), parseWebhookHref() (+1 more)

### Community 144 - "doJSON"
Cohesion: 0.13
Nodes (11): githubHeaders(), isDigits(), retryableCommitStatus(), doJSON(), getJSON(), githubOwnerAndRepo(), headerValue(), github (+3 more)

### Community 145 - "Permissions"
Cohesion: 0.18
Nodes (10): canManageCollection(), canManageJob(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 146 - "policyStub"
Cohesion: 0.04
Nodes (6): policyStub, ListActivePolicyExemptionsParams, PolicyAttachment, PolicyExemption, PolicySet, PolicySetParameter

### Community 147 - "newStubStore"
Cohesion: 0.20
Nodes (32): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+24 more)

### Community 149 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 150 - "net/http.Request"
Cohesion: 0.06
Nodes (14): API, New(), param(), parseList(), unknownCollection(), isWriteMethod(), withAuthorization(), NewNotification() (+6 more)

### Community 151 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "Handler"
Cohesion: 0.10
Nodes (17): staticVerifier, applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), contextLock(), parseContextPatch(), protectContextRevisions() (+9 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 157 - "github.com/aminbenmansour/terrakube-go/internal/queue.Message"
Cohesion: 0.14
Nodes (9): requestLogger(), Extract(), Inject(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TraceID() (+1 more)

### Community 158 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 159 - "names.go"
Cohesion: 0.33
Nodes (8): TestValidateOrganization(), TestValidateProject(), TestValidateWorkspace(), ValidateOrganization(), ValidateProject(), validateRequiredAndLength(), validateSlug(), ValidateWorkspace()

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 163 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.04
Nodes (30): policyExemptionAttrs, bucket, limiter, channelLabel(), Configuration, networkCause(), NewDeliverer(), parseRetryAfter() (+22 more)

### Community 165 - "BranchPage"
Cohesion: 0.36
Nodes (4): azureRepositoryName(), TestParseAzureSource(), Branch, BranchPage

### Community 166 - "memStorage"
Cohesion: 0.29
Nodes (3): newMemStorage(), memObject, memStorage

### Community 168 - "query.go"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 169 - "newService"
Cohesion: 0.21
Nodes (12): decodeSecret(), New(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken() (+4 more)

### Community 172 - "ui.go"
Cohesion: 0.20
Nodes (14): envConfig(), exists(), New(), get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound() (+6 more)

### Community 174 - ".build"
Cohesion: 0.10
Nodes (16): collectionSpec, DB, failingDB, listArgs, afterString(), loadPage(), ParsePage(), TestParsePage() (+8 more)

### Community 175 - "Event"
Cohesion: 0.29
Nodes (4): EventSource, fakeEvents, Bus, Event

### Community 176 - "Address"
Cohesion: 0.36
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 177 - "vcsTestAPI"
Cohesion: 0.60
Nodes (5): newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 178 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 179 - "Metrics"
Cohesion: 0.11
Nodes (7): metricsSource, Deps, fakeStats, Metrics, Pinger, StatsSource, CountJobsByStatusRow

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 184 - "cleanKey"
Cohesion: 0.33
Nodes (3): cleanKey(), pathClean(), TestCleanKey()

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "S3"
Cohesion: 0.40
Nodes (3): S3, NewS3(), S3

### Community 190 - "storage.Backend"
Cohesion: 0.40
Nodes (3): Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "Load"
Cohesion: 0.17
Nodes (20): Config, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envList(), Load() (+12 more)

### Community 208 - "releases_test.go"
Cohesion: 0.36
Nodes (11): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+3 more)

### Community 209 - "githubApp"
Cohesion: 0.11
Nodes (7): splitGitHubRepository(), ownerAndRepo(), bitbucket, githubApp, Group, provider, PullRequestInfo

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 215 - "io.ReadCloser"
Cohesion: 0.24
Nodes (3): cleanupReadCloser, isS3NotFound(), fakeStorage

### Community 218 - ".QueryRow"
Cohesion: 0.03
Nodes (9): ApproveJobParams, CreateOrganizationParams, FindReusablePlanPRCommentParams, GetArchiveRow, OrganizationNameTakenByOtherParams, SetJobAddressesParams, SetJobOverrideSourceParams, UpdateJobPlanChangesParams (+1 more)

### Community 219 - "Module"
Cohesion: 0.06
Nodes (25): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), isUniqueViolation(), NewRefresher(), redactURL(), testLogger() (+17 more)

### Community 220 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 225 - "Access"
Cohesion: 0.25
Nodes (3): fakeAccessTokenStore, contains(), Access

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 231 - "TeamToken"
Cohesion: 0.13
Nodes (8): contains(), stringPtr(), CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore, Service, Store

### Community 235 - "SendCommitStatus"
Cohesion: 0.32
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 242 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.09
Nodes (19): captureJobs(), actionIcon(), changeAction(), connectionFor(), escapeTableCell(), formatApply(), formatPlan(), jobURL() (+11 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 269 - "log/slog.Logger"
Cohesion: 0.05
Nodes (28): AccessTokenStore, Deps, Validator, startScheduler(), waitFor(), formatOldKeys(), logReport(), Deps (+20 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.07
Nodes (43): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+35 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version, ignore-unfixed, image-ref, name (+4 more)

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

## Knowledge Gaps
- **11 isolated node(s):** `github.com/aminbenmansour/terrakube-go`, `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 731 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **81 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `.Query`, `NewCipher`, `store.Globalvar`, `github.com/aminbenmansour/terrakube-go/internal/auth.Identity`, `Schedule`, `New`, `context.Context`, `log/slog.Logger`, `Job`, `fakeStore`, `.GetTemplate`, `stubQuerier`, `policyStub`, `New`, `net/http.Request`, `.GetWorkspace`, `store.Action`, `New`, `PolicyEvaluation`, `api/main.go`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `.ListAccessByWorkspaceAndNames`, `Workspacetag`, `.CreateProjectAccess`, `collectionStub`, `Address`, `vcsTestAPI`, `Metrics`, `testing.T`, `Pat`, `FederatedClaim`, `stringPtr`, `cancelRunStore`, `NewContext`, `NewLayout`, `Authenticate`, `logSink`, `Dispatcher`, `Step`, `Tag`, `newRegistryStub`, `notificationSendAPI`, `fakeQuerier`, `History`, `.Query`, `Template`, `Module`, `.QueryRow`, `Handler`, `Content`, `stubStore`, `Dispatcher`, `vcsStub`, `TeamToken`, `newTestExecutor`, `.Exchange`, `Team`, `CliAuthSession`, `registryStub`, `PolicyOverride`, `jobflow_test.go`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/aminbenmansour/terrakube-go`, `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.062244062244062245 - nodes in this community are weakly interconnected._
- **Why does `API` connect `net/http.Request` to `WriteError`, `.registryOrganization`, `log/slog.Logger`, `github.com/aminbenmansour/terrakube-go/internal/store.Webhook`, `logSink`, `Module`, `net/http.ResponseWriter`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.04912612187057156 - nodes in this community are weakly interconnected._
- **Why does `seedPolicyJob()` connect `NewLayout` to `Dispatcher`, `Step`, `Querier`, `context.Context`, `log/slog.Logger`, `Job`, `policyStub`, `New`, `testing.T`, `.GetWorkspace`, `.QueryRow`, `api/main.go`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._