# Graph Report - terrakube-go  (2026-12-12)

## Corpus Check
- 806 files · ~448,967 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7300 nodes · 35909 edges · 287 communities (193 shown, 94 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5530 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `549d5489`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- New
- TFE API /remote/tfe/v2/
- rotateValue
- backup.go
- 0001_core.sql
- logSink
- stubQuerier
- clilogin/handler_test.go
- newFixture
- New
- FederatedClaim
- context.Context
- fakeStore
- jobs
- net/http/httptest.ResponseRecorder
- templateTestAPI
- New
- Flags
- New
- sqlc Generation Config
- newRegistryStub
- Item
- upstreamCapture
- store.Action
- store.Team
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
- store.Job
- net/http.Handler
- newService
- generated.go
- Go Module Definition
- matchPaths
- testing.T
- newService
- executor-e2e.sh
- getJSON
- ParsePage
- writePermissionDenied
- package.json
- Contributing Guide
- tfe_test.go
- time.Duration
- time.Duration
- newDispatcher
- dex-config.yaml
- executionContext
- run
- graphql_test.go
- models
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- fakeStore
- runTriggerAPI
- renderChangesTable
- Service
- organization
- Vc
- store.Workspace
- graphql/models.go
- deliver_test.go
- auth.Identity
- listQuery
- Queries
- REST contract, captured from upstream
- Schedule
- pat.py
- Load
- .handle
- History
- WorkspaceRunTrigger
- plan.go
- Kubernetes
- Import and export
- Handler
- failed
- github.com/99designs/gqlgen/graphql.Marshaler
- environment
- idsFrom
- commentFixture
- store.UpdateJobStatusParams
- where_test.go
- Security policy
- context.Context
- fakeQuerier
- latestVersion
- ui-rest-inventory.sh
- Version
- fake-terraform.sh
- Webhook
- OrganizationConnection
- authzRequest
- newTestService
- ui-smoke.sh
- Repository
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- BuildPayload
- ParseRSQL
- capture.sh
- 0008_action.sql
- graphql/collections.go
- .EnqueueJob
- Event
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- store.PolicyExemption
- opabinary_test.go
- backup.go
- with
- NewContext
- .atomicWebhook
- PolicyEvaluation
- storage.Backend
- RepoWebhook
- newStubStore
- cron.go
- net/http.ResponseWriter
- .userMayRead
- 0005_graphql_entities.sql
- store.PolicyOverride
- 0029_provider_module.sql
- vcs
- bitbucket
- stubQuerier
- jobflow_test.go
- parser
- 0030_policy.sql
- azure
- ModuleVersion
- .CreateAccess
- ._Job
- fakeQuerier
- UpdateJobStatusParams
- artifacts.go
- TeamToken
- io.Reader
- failingRow
- .listVCSRepositories
- transientError
- io.ReadCloser
- newDispatcher
- cleanKey
- sync.Mutex
- backendconfig.go
- Metrics
- Threat model
- applyJobVariables
- registryStub
- clilogin/handler.go
- memStorage
- policy_evaluation
- address
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- store.Querier
- DeliveryError
- .PublishCapped
- RSQL filters in SQL — design
- .Stat
- CliAuthSession
- Tag
- .CreateRepoWebhookDelivery
- Local
- Secret key rotation — design
- 0009_collection.sql
- blockedAddress
- Seed
- ListSpec
- ._Organization
- Secret encryption at rest — design
- encryptedStore
- ui.go
- commentFixture
- NotificationTriggerConnection
- models_gen.go
- resolver
- ._Project
- .Query
- Resolver
- SendCommitStatus
- memoryBackend
- .applyWorkspaceUpdate
- log/slog.Logger
- workspace_run_trigger
- webhook
- Address
- Observability
- New
- failed
- ui_test.go
- 0016_cli_auth_session.sql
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
- os.Process
- os/exec.Cmd
- matchPaths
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
2. `Queries` - 372 edges
3. `API` - 349 edges
4. `New()` - 221 edges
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

## Communities (287 total, 94 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (39): registryLimit(), size(), writeTooLarge(), BlockingReason(), configurationVersionResource(), policyCheckResource(), projectResource(), parseWorkspaceQuery() (+31 more)

### Community 1 - "New"
Cohesion: 0.05
Nodes (75): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+67 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "rotateValue"
Cohesion: 0.05
Nodes (53): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+45 more)

### Community 4 - "backup.go"
Cohesion: 0.07
Nodes (61): main(), run(), main(), run(), main(), run(), main(), run() (+53 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "logSink"
Cohesion: 0.08
Nodes (25): LogPublisher, logSink, policyResult, policySummary, policyViolation, redactor, environmentMap(), TestLogSinkSplitsLinesAndKeepsTail() (+17 more)

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.08
Nodes (44): prBranchAllowed(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID(), nonEmptyPtr(), runActor() (+36 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.06
Nodes (21): federatedStub, DexValidator, IssuerKeys, fakeStore, Service, Store, contains(), stringSlice() (+13 more)

### Community 12 - "context.Context"
Cohesion: 0.01
Nodes (18): sshAgentStub, stubLists, stubQuerier, templateStub, vcsStub, fakeLocker, JobLocker, fakePinger (+10 more)

### Community 13 - "fakeStore"
Cohesion: 0.07
Nodes (3): fakeStore, fakeStore, stubStore

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (67): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+59 more)

### Community 16 - "templateTestAPI"
Cohesion: 0.67
Nodes (3): newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI()

### Community 17 - "New"
Cohesion: 0.14
Nodes (21): New(), New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope() (+13 more)

### Community 18 - "Flags"
Cohesion: 0.11
Nodes (39): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canApproveJob(), canManageCollection() (+31 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (77): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+69 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "newRegistryStub"
Cohesion: 0.11
Nodes (30): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+22 more)

### Community 22 - "Item"
Cohesion: 0.05
Nodes (5): collectionStub, missingOrganizationStub, demoOrganizations(), Item, Reference

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "store.Action"
Cohesion: 0.13
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "store.Team"
Cohesion: 0.05
Nodes (22): fakeAccessTokenStore, teamStub, contains(), newTeamStub(), teamTestAPI(), TestTeamJSONAPI(), captureAccessRow(), captureGrantProjects() (+14 more)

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

### Community 31 - "Link"
Cohesion: 0.09
Nodes (40): policySetChildren, actionResource(), collectionResource(), itemResource(), referenceResource(), globalVarResource(), accessResource(), stepResource() (+32 more)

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
Cohesion: 0.22
Nodes (20): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+12 more)

### Community 45 - "store.Job"
Cohesion: 0.08
Nodes (28): Executor, preparedWorkspace, captureJobs(), captureSteps(), TestSanitizeGitURL(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows() (+20 more)

### Community 46 - "net/http.Handler"
Cohesion: 0.03
Nodes (93): main(), run(), shutdownTelemetryWith(), Deps, handler, requireUUIDParams(), NewNotification(), NewPAT() (+85 more)

### Community 47 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 49 - "generated.go"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 51 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (161): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+153 more)

### Community 53 - "newService"
Cohesion: 0.16
Nodes (6): stringSlice(), fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "getJSON"
Cohesion: 0.19
Nodes (6): isDigits(), doJSON(), getJSON(), gitlab, Group, RepositoryPage

### Community 56 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 57 - "writePermissionDenied"
Cohesion: 0.07
Nodes (14): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail(), withAuthorization() (+6 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.06
Nodes (61): assertContractJSONAPI(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy() (+53 more)

### Community 61 - "time.Duration"
Cohesion: 0.12
Nodes (3): fakeQueue, JobQueue, TestWorkspaceLockHoldsTheRun()

### Community 62 - "time.Duration"
Cohesion: 0.15
Nodes (7): waitFor(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff(), backoff(), TestBackoffGrowsAndCaps()

### Community 63 - "newDispatcher"
Cohesion: 0.21
Nodes (7): ClaimsFromContext(), internalMayRead(), TestInternalMayRead(), contextLock(), sanitizeContextDocument(), sanitizeContextNode(), Handler

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "run"
Cohesion: 0.05
Nodes (72): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive(), TestCloneConfigurationChecksOutCommit() (+64 more)

### Community 67 - "graphql_test.go"
Cohesion: 0.09
Nodes (28): runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema(), runQuery(), TestAuthenticationIsRequiredWhenConfigured() (+20 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.07
Nodes (14): cancelRunStore, gitConfig, TestGitSourceDetection(), gitSource(), isConfigurationTarball(), normalizeGitURL(), connectionFor(), formatApply() (+6 more)

### Community 70 - "fakeStore"
Cohesion: 0.07
Nodes (6): Dispatcher, fakeStore, Store, dispatcherStore, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 72 - "runTriggerAPI"
Cohesion: 0.14
Nodes (22): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+14 more)

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "Service"
Cohesion: 0.09
Nodes (14): Dex, Exchanger, fakeDex, Service, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups() (+6 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 78 - "store.Workspace"
Cohesion: 0.06
Nodes (16): workspaceStub, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), branchTip(), configuredBranchName() (+8 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "deliver_test.go"
Cohesion: 0.08
Nodes (42): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+34 more)

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (17): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+9 more)

### Community 83 - "Queries"
Cohesion: 0.27
Nodes (13): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+5 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Schedule"
Cohesion: 0.18
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Load"
Cohesion: 0.14
Nodes (24): Config, S3, Storage, Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst() (+16 more)

### Community 88 - ".handle"
Cohesion: 0.10
Nodes (11): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), Extract(), Inject(), exportedSpans(), keys() (+3 more)

### Community 89 - "History"
Cohesion: 0.08
Nodes (6): artifactStore, historyStub, reliabilityStore, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, stubStore

### Community 91 - "plan.go"
Cohesion: 0.20
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.12
Nodes (19): Claims, Type, Classify(), TestClassify(), TestEffectiveStepIDFromJTI(), runnerClaims(), claimsFromContext(), isActiveStepStatus() (+11 more)

### Community 96 - "failed"
Cohesion: 0.10
Nodes (10): splitGitHubRepository(), githubHeaders(), retryableCommitStatus(), githubOwnerAndRepo(), headerValue(), github, githubApp, provider (+2 more)

### Community 97 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.04
Nodes (3): AccessEdge, TemplateEdge, WorkspaceTagEdge

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "idsFrom"
Cohesion: 0.12
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 102 - "commentFixture"
Cohesion: 0.18
Nodes (13): New(), commentFixture(), newCommentAPI(), runTick(), stringPointer(), TestCommentIncludesChangesTableFromPlanJSON(), TestPolicySummary(), TestPostFailureIsRecorded() (+5 more)

### Community 103 - "store.UpdateJobStatusParams"
Cohesion: 0.14
Nodes (5): statusQuerier, isCancelledStatus(), Publisher, publishingStore, stubQuerier

### Community 104 - "where_test.go"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "context.Context"
Cohesion: 0.02
Nodes (6): MigrateWorkspaceProjectParams, Queries, RecordJobPRCommentParams, SetJobApprovalTeamParams, SetJobPlanArtifactsParams, UpdateJobOutputParams

### Community 107 - "fakeQuerier"
Cohesion: 0.04
Nodes (13): globalVarStub, nestedStub, policyNotifyStore, variableStore, flowInputs(), encryptedStore, fakeQuerier, CreateVariableParams (+5 more)

### Community 108 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 110 - "Version"
Cohesion: 0.03
Nodes (26): registryStub, filterVersions(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), emptyRegistryStore(), refreshStore (+18 more)

### Community 116 - "authzRequest"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 117 - "newTestService"
Cohesion: 0.14
Nodes (21): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestConsentPageEscapesAndShowsLimits(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+13 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 121 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.04
Nodes (25): policyExemptionAttrs, bucket, limiter, strPtr(), strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails() (+17 more)

### Community 122 - "BuildPayload"
Cohesion: 0.08
Nodes (37): zipNames(), blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), parseHCLItems(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks() (+29 more)

### Community 123 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "graphql/collections.go"
Cohesion: 0.11
Nodes (20): collectionSpec, listArgs, page, accessEdges(), afterString(), jobEdges(), loadPage(), notificationConfigurationEdges() (+12 more)

### Community 127 - ".EnqueueJob"
Cohesion: 0.16
Nodes (12): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue (+4 more)

### Community 128 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "store.PolicyExemption"
Cohesion: 0.04
Nodes (4): policyStub, ListActivePolicyExemptionsParams, PolicyAttachment, PolicySetParameter

### Community 139 - "opabinary_test.go"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 140 - "backup.go"
Cohesion: 0.10
Nodes (29): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect() (+21 more)

### Community 141 - "with"
Cohesion: 0.05
Nodes (46): GH_TOKEN, dockerfile, service, jobs, publish, sbom, include, name (+38 more)

### Community 142 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 143 - ".atomicWebhook"
Cohesion: 0.10
Nodes (8): atomicOperation, webhookEventAttrs, webhookSyncRef, strPtr(), vcsConnection(), webhookEventResource(), NormalizeRepository(), WebhookEvent

### Community 144 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 145 - "storage.Backend"
Cohesion: 0.20
Nodes (8): Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph

### Community 146 - "RepoWebhook"
Cohesion: 0.16
Nodes (4): CreateRepoWebhookParams, RepoWebhook, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams

### Community 147 - "newStubStore"
Cohesion: 0.17
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 149 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 150 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (21): API, New(), param(), parseInclude(), parseList(), unknownCollection(), federatedClaimResource(), projectAccessResource() (+13 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "bitbucket"
Cohesion: 0.25
Nodes (5): azureEventTypes(), bitbucketEvents(), ownerAndRepo(), bitbucket, WebhookSpec

### Community 157 - "stubQuerier"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 158 - "jobflow_test.go"
Cohesion: 0.18
Nodes (24): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+16 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "azure"
Cohesion: 0.19
Nodes (8): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), azure, azureRepo, Branch, BranchPage

### Community 163 - "ModuleVersion"
Cohesion: 0.33
Nodes (6): cachedOutputs, jobContextResponse, noChangePlan, policyEvaluationContext, structuredOutputStatus, terraformOutput

### Community 166 - "fakeQuerier"
Cohesion: 0.38
Nodes (4): applyStepStatus(), writeEndEvent(), writeLiveEvent(), liveEvent

### Community 167 - "UpdateJobStatusParams"
Cohesion: 0.10
Nodes (3): jobStub, policyStatus(), stubQuerier

### Community 168 - "artifacts.go"
Cohesion: 0.09
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "TeamToken"
Cohesion: 0.09
Nodes (18): contains(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken() (+10 more)

### Community 175 - "newDispatcher"
Cohesion: 0.09
Nodes (33): TestTerminalStatusCleansUpPlanArtifacts(), strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies() (+25 more)

### Community 176 - "cleanKey"
Cohesion: 0.25
Nodes (4): cleanKey(), pathClean(), TestCleanKey(), S3

### Community 177 - "sync.Mutex"
Cohesion: 0.25
Nodes (3): mutableQuerier, terminalRaceQuerier, commentServer

### Community 178 - "backendconfig.go"
Cohesion: 0.43
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 179 - "Metrics"
Cohesion: 0.13
Nodes (4): metricsSource, fakeStats, Metrics, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 181 - "applyJobVariables"
Cohesion: 0.48
Nodes (7): applyJobVariables(), jobVariableArguments(), jobWithVariables(), TestApplyJobVariablesAsArgumentsLeavesTheEnvAlone(), TestApplyJobVariablesReplacesTheWorkspaceValue(), TestJobVariablesIgnorePlainJobsAndBrokenValues(), variablesFromJob()

### Community 182 - "registryStub"
Cohesion: 0.33
Nodes (15): addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+7 more)

### Community 183 - "clilogin/handler.go"
Cohesion: 0.24
Nodes (8): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON()

### Community 184 - "memStorage"
Cohesion: 0.29
Nodes (3): newMemStorage(), memObject, memStorage

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.20
Nodes (27): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+19 more)

### Community 190 - "store.Querier"
Cohesion: 0.02
Nodes (17): replay, createTestProject(), createTestWorkspace(), seedPolicyJob(), CreateSteps(), CreateWebhookEventParams, FindReusablePlanPRCommentParams, GetArchiveRow (+9 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 195 - "CliAuthSession"
Cohesion: 0.11
Nodes (6): fakeStore, Store, CliAuthSession, CreateCliAuthSessionParams, IssueCliAuthCodeParams, SetCliAuthSessionIdentityParams

### Community 196 - "Tag"
Cohesion: 0.05
Nodes (8): tagStub, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 199 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "blockedAddress"
Cohesion: 0.50
Nodes (3): disallowedDestination(), blockedAddress(), TestBlockedAddressRanges()

### Community 203 - "Seed"
Cohesion: 0.67
Nodes (4): DefaultSteps(), Seed(), TestSeed(), YamlErrorStep()

### Community 205 - "ListSpec"
Cohesion: 0.16
Nodes (10): exists(), likePattern(), relate(), And, Compare, Op, Or, Attr (+2 more)

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 218 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 220 - "commentFixture"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 222 - "models_gen.go"
Cohesion: 0.05
Nodes (12): AccessConnection, ComplexityRoot, JobConnection, PageInfo, ProjectConnection, ProjectEdge, Query, Subscription (+4 more)

### Community 225 - "resolver"
Cohesion: 0.24
Nodes (7): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), Resolve(), TestNormalizeVersion(), resolver

### Community 230 - ".Query"
Cohesion: 0.04
Nodes (17): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+9 more)

### Community 233 - "Resolver"
Cohesion: 0.09
Nodes (13): DB, Deps, EventSource, failingDB, ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver (+5 more)

### Community 235 - "SendCommitStatus"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 236 - "memoryBackend"
Cohesion: 0.20
Nodes (3): failingBackend, failingKeyBackend, memoryBackend

### Community 241 - ".applyWorkspaceUpdate"
Cohesion: 0.08
Nodes (22): atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), addedSharedIDs(), splitSharedIDs(), workspaceLinks(), workspaceUpdateParams() (+14 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.06
Nodes (36): AccessTokenStore, Deps, Validator, startScheduler(), formatOldKeys(), logReport(), Deps, Deps (+28 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 254 - "New"
Cohesion: 0.22
Nodes (9): matchesConfiguredBranch(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), branchRestrictionRefusal(), firstConfiguredBranch(), planOnlyTemplate(), TestPlanOnlyTemplate() (+1 more)

### Community 255 - "failed"
Cohesion: 0.11
Nodes (35): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), diffPaths(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffPaths() (+27 more)

### Community 264 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.06
Nodes (51): fakeHooks, jwksServer, dexFixture, oidcServer, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook() (+43 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+4 more)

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

### Community 300 - "matchPaths"
Cohesion: 0.15
Nodes (13): compareStreamIDs(), isTerminal(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), TestCompareStreamIDs(), TestParseResumeID() (+5 more)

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
- **11 isolated node(s):** `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG`, `TF_LOG_PATH` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 754 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **94 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.ResponseWriter` to `net/http.ResponseWriter`, `New`, `.listVCSRepositories`, `net/http.Handler`, `.atomicWebhook`, `Version`, `.applyWorkspaceUpdate`, `log/slog.Logger`, `writePermissionDenied`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.047680563711098065 - nodes in this community are weakly interconnected._
- **Why does `seedPolicyJob()` connect `store.Querier` to `run`, `rotateValue`, `store.PolicyExemption`, `tfstate.Layout`, `context.Context`, `store.Job`, `log/slog.Logger`, `New`, `testing.T`, `api/main.go`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `New` be split into smaller, more focused modules?**
  _Cohesion score 0.052394170714781405 - nodes in this community are weakly interconnected._
- **Why does `API` connect `net/http.ResponseWriter` to `log/slog.Logger`, `api/main.go`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._