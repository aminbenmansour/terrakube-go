# Graph Report - terrakube-go  (2026-12-11)

## Corpus Check
- 801 files · ~440,198 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7234 nodes · 35360 edges · 358 communities (201 shown, 157 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5478 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `b4b3c0d0`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- New
- TFE API /remote/tfe/v2/
- Cipher
- NewCipher
- 0001_core.sql
- listQuery
- logSink
- Import
- newFixture
- New
- FederatedClaim
- context.Context
- cancelRunStore
- jobs
- net/http/httptest.ResponseRecorder
- Job
- stubQuerier
- Flags
- New
- sqlc Generation Config
- Implementation
- deliver_test.go
- upstreamCapture
- store.Action
- run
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
- Connection
- NewContext
- Item
- Claims
- Resolver
- getJSON
- Go Module Definition
- newDispatcher
- testing.T
- newService
- executor-e2e.sh
- authzRequest
- graphql/collections.go
- API
- package.json
- Contributing Guide
- stringPtr
- context.Context
- fakeStore
- Handler
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- NotificationConfigurationConnection
- fakeStore
- tfstate.Layout
- runTriggerAPI
- .GetWorkspace
- sync.Mutex
- workspaceStub
- organization
- Refresher
- newRegistryStub
- graphql/models.go
- notificationSendAPI
- Deps
- sync.Mutex
- Job
- REST contract, captured from upstream
- Schedule
- pat.py
- .handle
- History
- fakeStore
- plan.go
- Kubernetes
- Import and export
- Handler
- sshAgentStub
- githubApp
- github.com/99designs/gqlgen/graphql.Marshaler
- environment
- idsFrom
- vcsStub
- newTestService
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- where_test.go
- Security policy
- context.Context
- newTestExecutor
- ui-rest-inventory.sh
- getJSON
- fake-terraform.sh
- Team
- Collection
- Executor
- CliAuthSession
- Service
- ui-smoke.sh
- Repository
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- hcl.go
- ParseRSQL
- capture.sh
- 0008_action.sql
- WebhookEvent
- .EnqueueJob
- Organization
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- PolicyExemption
- New
- encryptedStore
- with
- Globalvar
- net/http.ResponseWriter
- failed
- store.Variable
- fakeQuerier
- newStubStore
- cron.go
- .projectGrantParent
- fakeStore
- 0005_graphql_entities.sql
- webhookWriteStub
- 0029_provider_module.sql
- vcs
- WorkspaceRunTrigger
- time.Duration
- jobflow_test.go
- PolicySet
- 0030_policy.sql
- inspect.go
- Sweeper
- Module
- Workspacetag
- ui.go
- newFakeProvider
- .createVCS
- ModuleVersion
- Version
- transientError
- generated.go
- Event
- doJSON
- PolicyAttachment
- PolicySetParameter
- Metrics
- Threat model
- Provider
- stubStore
- teamStub
- policy_evaluation
- address
- Dispatcher
- grantsAPI
- plan.go
- RSQL filters in SQL — design
- Webhook
- Access
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- .GetProject
- .ListStepsByJob
- 0009_collection.sql
- Load
- models_gen.go
- ListSpec
- Dispatcher
- releases_test.go
- github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook
- policyStub
- fakeBackend
- Reference
- Template
- Secret encryption at rest — design
- ProjectAccess
- time.Time
- .CreateSSHKey
- .CreateVCS
- Secret key rotation — design
- tarGzEntries
- Tag
- ._NotificationConfiguration
- AccessConnection
- requireCommitOnBranch
- WorkspaceTagConnection
- resolver
- ._Project
- NewShared
- Content
- .Query
- cleanKey
- streamEvents
- .CreateOrganization
- SendCommitStatus
- NotificationTriggerConnection
- PolicyEvaluation
- storage.Backend
- latestVersion
- io.ReadCloser
- S3
- log/slog.Logger
- workspace_run_trigger
- PolicyOverride
- parser
- io.Reader
- webhook
- Address
- NewPublicRegistry
- Refresher
- Project
- Observability
- Review Focus
- Agent
- opabinary_test.go
- clilogin/handler_test.go
- collectionStub
- metricsSource
- tagStub
- memStorage
- fakeStore
- failingBackend
- branchRestrictionRefusal
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
- applyJobVariables
- with
- workspaceTagBindings
- parseContextPatch
- .ListNotificationSecretsAfter
- .ListVariableSecretsAfter
- content
- Runbook
- .ListVCSSecretsAfter
- .SetJobAddresses
- schedule
- image
- actionFilter
- os/exec.Cmd
- postgres
- 0028_team_token.sql
- os.Process
- integration
- executor-e2e
- Local
- listQuery
- NotificationTrigger
- 0015_pat.sql
- .SetCliAuthSessionIdentity
- api
- ingress
- Chart.yaml
- values.yaml
- storage
- redis
- env
- .TryLock
- minio
- executor
- postgres
- registry
- variableStore
- matchPaths
- .ApproveJob
- .ListSSHKeySecretsAfter
- .SetJobOverrideSource
- .MigrateWorkspaceProject
- .SetJobApprovalTeam
- failingRow
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 414 edges
3. `Queries` - 370 edges
4. `API` - 348 edges
5. `New()` - 222 edges
6. `WriteError()` - 200 edges
7. `stubQuerier` - 196 edges
8. `param()` - 118 edges
9. `Job` - 111 edges
10. `ParseFieldsets()` - 111 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 3: `/access-token/v1` permission endpoints` --references--> `Permissions`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (358 total, 157 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (30): BlockingReason(), configurationVersionResource(), parseWorkspaceQuery(), approvalGateStatus(), failedJobStatus(), optionalJSONList(), parseRunID(), stepStatusTFE() (+22 more)

### Community 1 - "New"
Cohesion: 0.05
Nodes (56): actionAttrs, federatedAttrs, federatedClaimAttrs, itemAttrs, notificationConfigurationAttrs, policySetParameterAttrs, providerAttrs, providerVersionAttrs (+48 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "Cipher"
Cohesion: 0.11
Nodes (27): Task 3: Rotation scan and re-encryption, Task 4: `rotatekeys` command, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded() (+19 more)

### Community 4 - "NewCipher"
Cohesion: 0.06
Nodes (66): connect(), main(), run(), main(), run(), Config, Locker, Global Constraints (+58 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "listQuery"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 7 - "logSink"
Cohesion: 0.08
Nodes (24): captureLogPublisher, LogPublisher, logSink, policyResult, policySummary, policyViolation, redactor, driftSourceJob() (+16 more)

### Community 8 - "Import"
Cohesion: 0.14
Nodes (23): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+15 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.08
Nodes (44): prBranchAllowed(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID(), nonEmptyPtr(), runActor() (+36 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.10
Nodes (8): federatedStub, fakeStore, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (65): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+57 more)

### Community 16 - "Job"
Cohesion: 0.10
Nodes (6): jobStub, statusQuerier, publishingStore, stubQuerier, Job, UpdateJobStatusParams

### Community 17 - "stubQuerier"
Cohesion: 0.09
Nodes (3): CreateArchiveParams, TempArchive, stubQuerier

### Community 18 - "Flags"
Cohesion: 0.11
Nodes (39): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canApproveJob(), canManageCollection() (+31 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (77): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+69 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "Implementation"
Cohesion: 0.17
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 22 - "deliver_test.go"
Cohesion: 0.12
Nodes (24): channelLabel(), Configuration, networkCause(), parseRetryAfter(), deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer() (+16 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 25 - "run"
Cohesion: 0.04
Nodes (63): main(), run(), main(), run(), NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries() (+55 more)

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
Nodes (66): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+58 more)

### Community 31 - "Link"
Cohesion: 0.06
Nodes (57): actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedResource(), globalVarResource(), accessResource() (+49 more)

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

### Community 44 - "Connection"
Cohesion: 0.24
Nodes (19): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+11 more)

### Community 45 - "NewContext"
Cohesion: 0.13
Nodes (26): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+18 more)

### Community 47 - "Claims"
Cohesion: 0.11
Nodes (22): Claims, Type, Deps, handler, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify() (+14 more)

### Community 48 - "Resolver"
Cohesion: 0.10
Nodes (6): DB, failingDB, ProjectResolver, Resolver, ResolverRoot, TestOwnerRule()

### Community 49 - "getJSON"
Cohesion: 0.18
Nodes (8): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), azure, azureRepo, Branch, BranchPage

### Community 51 - "newDispatcher"
Cohesion: 0.16
Nodes (20): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+12 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (200): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+192 more)

### Community 53 - "newService"
Cohesion: 0.17
Nodes (5): fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "authzRequest"
Cohesion: 0.18
Nodes (21): discoveryStub, authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI() (+13 more)

### Community 56 - "graphql/collections.go"
Cohesion: 0.10
Nodes (23): collectionSpec, listArgs, page, accessEdges(), afterString(), jobEdges(), loadPage(), notificationConfigurationEdges() (+15 more)

### Community 57 - "API"
Cohesion: 0.04
Nodes (33): API, authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), param(), parseList(), requireUUIDParams() (+25 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "stringPtr"
Cohesion: 0.10
Nodes (33): TestContractWorkspaceAndRunEnvelopes(), policyCheckOutput(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck() (+25 more)

### Community 61 - "context.Context"
Cohesion: 0.06
Nodes (7): JobQueue, SpanID(), stubStore, OrganizationStore, FindReusablePlanPRCommentParams, OrganizationNameTakenByOtherParams, RecordJobPRCommentParams

### Community 62 - "fakeStore"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 63 - "Handler"
Cohesion: 0.17
Nodes (8): applyStepStatus(), contextLock(), sanitizeContextDocument(), sanitizeContextNode(), writeEndEvent(), writeLiveEvent(), Handler, liveEvent

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.06
Nodes (66): main(), run(), appliedVersions(), applyMigration(), Migrate(), path(), gitOutput(), initGitRepo() (+58 more)

### Community 67 - "Authenticate"
Cohesion: 0.07
Nodes (40): Deps, EventSource, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), TestIdentityRoundTripsThroughContext(), WithIdentity() (+32 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 70 - "fakeStore"
Cohesion: 0.14
Nodes (5): fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams, SetWorkspaceLastJobParams

### Community 71 - "tfstate.Layout"
Cohesion: 0.14
Nodes (7): Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, Dispatcher

### Community 72 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 73 - ".GetWorkspace"
Cohesion: 0.27
Nodes (3): fakeAccessTokenStore, Workspace, workspaceWithTags

### Community 74 - "sync.Mutex"
Cohesion: 0.08
Nodes (19): DexValidator, IssuerKeys, Dex, Service, contains(), stringSlice(), decodeJWKPart(), NewIssuerKeys() (+11 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Refresher"
Cohesion: 0.38
Nodes (8): redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails(), TestRefreshModuleSkipsCollidingVersions()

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
Cohesion: 0.07
Nodes (20): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, TeamTokenService, fakeVerifier, fakeIssuer, TokenIssuer (+12 more)

### Community 82 - "sync.Mutex"
Cohesion: 0.11
Nodes (20): compareStreamIDs(), isTerminal(), New(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey() (+12 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Schedule"
Cohesion: 0.17
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 88 - ".handle"
Cohesion: 0.10
Nodes (13): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), requestLogger(), Extract(), Inject(), exportedSpans() (+5 more)

### Community 89 - "History"
Cohesion: 0.06
Nodes (11): artifactStore, historyStub, CreateHistoryParams, GetArchiveRow, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History, UpdateHistoryOutputParams (+3 more)

### Community 90 - "fakeStore"
Cohesion: 0.12
Nodes (4): fakeStore, CreateStepParams, Step, stubQuerier

### Community 91 - "plan.go"
Cohesion: 0.17
Nodes (19): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+11 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.21
Nodes (7): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), sharedIDsContain(), Handler

### Community 96 - "githubApp"
Cohesion: 0.11
Nodes (8): splitGitHubRepository(), retryableCommitStatus(), githubOwnerAndRepo(), github, githubApp, provider, PullRequestInfo, RunStatus

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "idsFrom"
Cohesion: 0.16
Nodes (8): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom(), workspaceEdges()

### Community 102 - "newTestService"
Cohesion: 0.14
Nodes (22): AuthorizeRequest, fakeStore, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+14 more)

### Community 104 - "where_test.go"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "context.Context"
Cohesion: 0.03
Nodes (5): replay, createTestWorkspace(), CreateSteps(), Querier, Queries

### Community 107 - "newTestExecutor"
Cohesion: 0.14
Nodes (16): fakeQueue, TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestWorkspaceLockHoldsTheRun(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage() (+8 more)

### Community 110 - "getJSON"
Cohesion: 0.18
Nodes (7): githubHeaders(), getJSON(), ownerAndRepo(), headerValue(), bitbucket, Group, RepositoryPage

### Community 116 - "Executor"
Cohesion: 0.08
Nodes (23): Executor, preparedWorkspace, reliabilityStore, captureJobs(), captureSteps(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows() (+15 more)

### Community 117 - "CliAuthSession"
Cohesion: 0.19
Nodes (3): Store, CliAuthSession, CreateCliAuthSessionParams

### Community 118 - "Service"
Cohesion: 0.11
Nodes (11): Exchanger, fakeDex, Service, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+3 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 121 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.07
Nodes (11): strPtr(), Dispatcher, dispatcherStore, Store, sweepStore, FailStuckNotificationOutboxParams, IssueCliAuthCodeParams, NotificationOutbox (+3 more)

### Community 122 - "hcl.go"
Cohesion: 0.07
Nodes (52): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+44 more)

### Community 123 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "WebhookEvent"
Cohesion: 0.19
Nodes (3): CreateWebhookEventParams, UpdateWebhookEventParams, WebhookEvent

### Community 127 - ".EnqueueJob"
Cohesion: 0.16
Nodes (13): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue (+5 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 139 - "New"
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 141 - "with"
Cohesion: 0.05
Nodes (46): GH_TOKEN, dockerfile, service, jobs, publish, sbom, include, name (+38 more)

### Community 142 - "Globalvar"
Cohesion: 0.16
Nodes (3): globalVarStub, flowInputs(), Globalvar

### Community 143 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (42): atomicOperation, implementationAttrs, moduleAttrs, policySetAttrs, webhookEventAttrs, webhookSyncRef, decodeModuleAttrs(), int64Ptr() (+34 more)

### Community 144 - "failed"
Cohesion: 0.09
Nodes (41): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), diffPaths(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffPaths() (+33 more)

### Community 145 - "store.Variable"
Cohesion: 0.13
Nodes (4): nestedStub, CreateVariableParams, UpdateVariableParams, Variable

### Community 146 - "fakeQuerier"
Cohesion: 0.12
Nodes (5): Task 3: Transparent store decorator, policyNotifyStore, fakeQuerier, NotificationConfiguration, SetJobVariablesParams

### Community 147 - "newStubStore"
Cohesion: 0.16
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 149 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "webhookWriteStub"
Cohesion: 0.18
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 157 - "time.Duration"
Cohesion: 0.12
Nodes (7): waitFor(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff(), backoff(), TestBackoffGrowsAndCaps()

### Community 158 - "jobflow_test.go"
Cohesion: 0.15
Nodes (26): configuredBranch(), jobDestroys(), runBranchRefusal(), shortRef(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys() (+18 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "inspect.go"
Cohesion: 0.36
Nodes (11): InspectModule(), rawAttribute(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge(), TestInspectRootModuleListsOnlyItsOwnFiles(), TestInspectSubmoduleIncludesNestedFiles() (+3 more)

### Community 163 - "Sweeper"
Cohesion: 0.33
Nodes (6): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper

### Community 166 - "Module"
Cohesion: 0.14
Nodes (7): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleParams, GetModuleByOrganizationAndNameParams, Module

### Community 168 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 169 - "newFakeProvider"
Cohesion: 0.16
Nodes (4): CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore

### Community 170 - ".createVCS"
Cohesion: 0.16
Nodes (7): vcsAttrs, decodeVCSAttrs(), discoveryPage(), vcsConnection(), writeRawJSON(), validVCSEnum(), vcsEnumOrDefault()

### Community 171 - "ModuleVersion"
Cohesion: 0.17
Nodes (4): refreshStore, CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 172 - "Version"
Cohesion: 0.14
Nodes (4): CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 174 - "generated.go"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 175 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 176 - "doJSON"
Cohesion: 0.26
Nodes (6): azureEventTypes(), bitbucketEvents(), isDigits(), doJSON(), gitlab, WebhookSpec

### Community 179 - "Metrics"
Cohesion: 0.10
Nodes (6): Deps, fakePinger, Metrics, Pinger, DeliveryMetrics, deliveryRecorder

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 181 - "Provider"
Cohesion: 0.13
Nodes (5): registryStub, CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "Dispatcher"
Cohesion: 0.11
Nodes (18): TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch(), actionIcon(), changeAction(), connectionFor(), escapeTableCell(), formatPlan(), policyStatus() (+10 more)

### Community 190 - "grantsAPI"
Cohesion: 0.18
Nodes (16): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName() (+8 more)

### Community 191 - "plan.go"
Cohesion: 0.22
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "Webhook"
Cohesion: 0.12
Nodes (3): CreateWebhookParams, UpdateWebhookParams, Webhook

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "Load"
Cohesion: 0.18
Nodes (20): Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst(), envInt64(), envList(), Load() (+12 more)

### Community 203 - "models_gen.go"
Cohesion: 0.06
Nodes (10): ComplexityRoot, JobConnection, JobEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query, Subscription (+2 more)

### Community 205 - "ListSpec"
Cohesion: 0.14
Nodes (10): exists(), likePattern(), relate(), And, Compare, Op, Or, Attr (+2 more)

### Community 208 - "releases_test.go"
Cohesion: 0.36
Nodes (11): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+3 more)

### Community 209 - "github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook"
Cohesion: 0.07
Nodes (8): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams, sharedStub

### Community 213 - "Template"
Cohesion: 0.22
Nodes (3): runTriggerStub, templateStub, Template

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 216 - "time.Time"
Cohesion: 0.13
Nodes (16): policyExemptionAttrs, stubPATService, stubTeamTokens, bucket, limiter, timePtr(), decodeTicketSecret(), SignTicket() (+8 more)

### Community 219 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 220 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 224 - "requireCommitOnBranch"
Cohesion: 0.16
Nodes (13): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), gitEnv() (+5 more)

### Community 226 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 230 - ".Query"
Cohesion: 0.08
Nodes (9): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsRow, ListSSHKeySecretsRow, ListVariableSecretsRow (+1 more)

### Community 232 - "cleanKey"
Cohesion: 0.33
Nodes (3): cleanKey(), pathClean(), TestCleanKey()

### Community 233 - "streamEvents"
Cohesion: 0.19
Nodes (5): SubscriptionResolver, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 234 - ".CreateOrganization"
Cohesion: 0.20
Nodes (3): seedPolicyJob(), CreateOrganizationParams, UpdateOrganizationParams

### Community 235 - "SendCommitStatus"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 237 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 238 - "storage.Backend"
Cohesion: 0.40
Nodes (3): Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes

### Community 239 - "latestVersion"
Cohesion: 0.33
Nodes (6): canonicalVersions(), isSemver(), normalizeTag(), TestCanonicalVersionsSkipsCollisions(), TestNormalizeTag(), versionRef

### Community 242 - "log/slog.Logger"
Cohesion: 0.08
Nodes (26): AccessTokenStore, Deps, Validator, shutdownTelemetryWith(), startScheduler(), formatOldKeys(), logReport(), Deps (+18 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "Address"
Cohesion: 0.33
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 251 - "Refresher"
Cohesion: 0.21
Nodes (5): isUniqueViolation(), NewRefresher(), latestVersion(), Refresher, UpdateModuleParams

### Community 252 - "Project"
Cohesion: 0.26
Nodes (9): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, fakeWorkspaceStore, WorkspaceStore (+1 more)

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 254 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 259 - "opabinary_test.go"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 262 - "metricsSource"
Cohesion: 0.28
Nodes (3): metricsSource, fakeStats, StatsSource

### Community 264 - "memStorage"
Cohesion: 0.29
Nodes (3): newMemStorage(), memObject, memStorage

### Community 267 - "failingBackend"
Cohesion: 0.20
Nodes (4): S3, failingBackend, NewS3(), S3

### Community 269 - "branchRestrictionRefusal"
Cohesion: 0.28
Nodes (7): matchesConfiguredBranch(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), branchRestrictionRefusal(), firstConfiguredBranch(), runSource

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.07
Nodes (44): jwksServer, dexFixture, oidcServer, Store, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey() (+36 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 276 - "applyJobVariables"
Cohesion: 0.48
Nodes (7): applyJobVariables(), jobVariableArguments(), jobWithVariables(), TestApplyJobVariablesAsArgumentsLeavesTheEnvAlone(), TestApplyJobVariablesReplacesTheWorkspaceValue(), TestJobVariablesIgnorePlainJobsAndBrokenValues(), variablesFromJob()

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - "workspaceTagBindings"
Cohesion: 0.24
Nodes (9): RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), identifierStringAttribute(), validateTagBindings(), workspaceTagBindings(), RequestRelationship, ResourceIdentifier (+1 more)

### Community 279 - "parseContextPatch"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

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

### Community 345 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

## Knowledge Gaps
- **11 isolated node(s):** `github.com/aminbenmansour/terrakube-go`, `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 756 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **157 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `context.Context` to `Cipher`, `NewCipher`, `FederatedClaim`, `context.Context`, `cancelRunStore`, `Job`, `stubQuerier`, `New`, `Implementation`, `store.Action`, `run`, `api/main.go`, `NewContext`, `Item`, `Claims`, `testing.T`, `newService`, `API`, `stringPtr`, `context.Context`, `fakeStore`, `workspaceStub`, `newRegistryStub`, `notificationSendAPI`, `Job`, `Schedule`, `History`, `fakeStore`, `sshAgentStub`, `vcsStub`, `newTestExecutor`, `Team`, `Collection`, `Executor`, `CliAuthSession`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `WebhookEvent`, `.EnqueueJob`, `PolicyExemption`, `encryptedStore`, `Globalvar`, `store.Variable`, `fakeQuerier`, `fakeStore`, `WorkspaceRunTrigger`, `PolicySet`, `.CreateAccess`, `Module`, `Workspacetag`, `newFakeProvider`, `ModuleVersion`, `Version`, `PolicyAttachment`, `PolicySetParameter`, `Provider`, `stubStore`, `teamStub`, `.CreateProjectAccess`, `Webhook`, `.GetProject`, `.ListStepsByJob`, `.CreateNotificationConfiguration`, `Workspace`, `Dispatcher`, `github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook`, `policyStub`, `Reference`, `Template`, `.CreateSSHKey`, `.CreateVCS`, `Tag`, `Content`, `.Query`, `.GetTemplate`, `.CreateOrganization`, `PolicyEvaluation`, `log/slog.Logger`, `.CreateNotificationTrigger`, `PolicyOverride`, `Address`, `Refresher`, `Agent`, `collectionStub`, `metricsSource`, `tagStub`, `.WorkspaceNameTakenByOther`, `fakeStore`, `.ListNotificationDeliveriesByWorkspace`, `.AddNotificationConfigurationTemplate`, `.RecordWebhookDelivery`, `.WorkspaceNameTaken`, `.ListNotificationSecretsAfter`, `.ListVariableSecretsAfter`, `.ListVCSSecretsAfter`, `.SetJobAddresses`, `.SetCliAuthSessionIdentity`, `.FailStuckRunTriggerEvents`, `.ReclaimStuckRunTriggerEvents`, `.CountEnabledRunTriggersBySource`, `.NotificationOutboxExistsForWorkspace`, `.ApproveJob`, `.ListSSHKeySecretsAfter`, `.SetJobOverrideSource`, `.UpdateCollection`, `.MigrateWorkspaceProject`, `.SetJobApprovalTeam`, `.UpdateTeam`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/aminbenmansour/terrakube-go`, `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05957648546144122 - nodes in this community are weakly interconnected._
- **Why does `API` connect `API` to `New`, `Module`, `.createVCS`, `net/http.ResponseWriter`, `log/slog.Logger`, `.projectGrantParent`, `NewPublicRegistry`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `New` be split into smaller, more focused modules?**
  _Cohesion score 0.05139907227293132 - nodes in this community are weakly interconnected._
- **Why does `ParseRSQL()` connect `ParseRSQL` to `graphql/collections.go`, `where_test.go`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._