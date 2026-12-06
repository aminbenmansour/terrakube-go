# Graph Report - terrakube-go  (2026-12-06)

## Corpus Check
- 766 files · ~404,747 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 6805 nodes · 33217 edges · 271 communities (188 shown, 83 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5248 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `940e5a00`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- collectionStub
- NewCipher
- 0001_core.sql
- .QueryRow
- Cipher
- stubStore
- newFixture
- New
- Webhook
- executionContext
- jobs
- net/http/httptest.ResponseRecorder
- Ssh
- stubQuerier
- Flags
- New
- sqlc Generation Config
- clilogin/handler.go
- ._Project
- upstreamCapture
- store.Action
- .build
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
- time.Duration
- newRegistryStub
- logSink
- applyChangesFromLog
- TemplateConnection
- getJSON
- Go Module Definition
- newFakeProvider
- testing.T
- Pat
- executor-e2e.sh
- FederatedClaim
- stubStore
- NewContext
- package.json
- Contributing Guide
- servePolicy
- Querier
- NotificationTriggerConnection
- store.Workspacetag
- dex-config.yaml
- github.com/99designs/gqlgen/graphql.CollectedField
- NewLayout
- Authenticate
- models
- net/http.Handler
- Executor
- ParseRSQL
- ResolveOrganization
- store.Vc
- Secret encryption at rest — design
- organization
- .Verify
- failed
- graphql/models.go
- ._WorkspaceTag
- Deps
- backup.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- REST contract, captured from upstream
- stubQuerier
- pat.py
- where_test.go
- runTriggerAPI
- models_gen.go
- io.Reader
- log/slog.Logger
- Kubernetes
- Import and export
- Handler
- RepoWebhook
- reliabilityStore
- store.Access
- environment
- telemetry_test.go
- Event
- github.com/aminbenmansour/terrakube-go/internal/storage.Backend
- newTestService
- webhook/providers.go
- writePermissionDenied
- Security policy
- newService
- Globalvar
- ui-rest-inventory.sh
- registryStub
- fake-terraform.sh
- idsFrom
- store.Project
- deliver_test.go
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- tarGzEntries
- ui-smoke.sh
- newDispatcher
- payload_test.go
- .EnqueueJob
- capture.sh
- 0008_action.sql
- stubStore
- rsql.Node
- Permissions
- compare.sh
- start.sh
- job
- StringOrInt
- inspect.go
- steps
- store.PolicyOverride
- .server
- githubApp
- New
- Organization
- newStubStore
- .GetWorkspace
- net/http.Request
- 0005_graphql_entities.sql
- Handler
- 0029_provider_module.sql
- vcs
- ListSpec
- Load
- ui.go
- 0030_policy.sql
- Review Focus
- time.Time
- Dispatcher
- fakeStore
- policyStub
- Schedule
- net/http.ResponseWriter
- .CreateProject
- github.com/99designs/gqlgen/graphql.Marshaler
- Metrics
- transientError
- generated.go
- storage.Backend
- graphql/collections.go
- Federated
- addDestination
- IssuerKeys
- Threat model
- newExecutionContext
- parser
- tfstate.Layout
- policy_evaluation
- cron.go
- CliAuthSession
- PolicyEvaluation
- .Query
- grantsAPI
- Sweeper
- doJSON
- RSQL filters in SQL — design
- azure
- .cloneConfiguration
- New
- query.go
- .createVCS
- SendCommitStatus
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- 0009_collection.sql
- authorized
- teamTestAPI
- sync.Mutex
- listQuery
- context.Context
- Repository
- TeamToken
- renderChangesTable
- workspace_run_trigger
- deliver_test.go
- webhook
- notification_outbox
- Observability
- clilogin/handler_test.go
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
- Team
- BranchPage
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
2. `Queries` - 356 edges
3. `API` - 334 edges
4. `New()` - 218 edges
5. `WriteError()` - 195 edges
6. `stubQuerier` - 178 edges
7. `param()` - 117 edges
8. `ParseFieldsets()` - 110 edges
9. `WriteResource()` - 88 edges
10. `API` - 80 edges

## Surprising Connections (you probably didn't know these)
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go
- `Task 3: `/access-token/v1` permission endpoints` --references--> `Permissions`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go
- `RBAC: permission resolution and `/access-token/v1` Implementation Plan` --references--> `Flags`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (271 total, 83 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (33): WriteResource(), BlockingReason(), configurationVersionResource(), policyCheckResource(), activeRunStatus(), approvalGateStatus(), failedJobStatus(), parseRunID() (+25 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (71): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+63 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 4 - "NewCipher"
Cohesion: 0.05
Nodes (75): connect(), main(), run(), main(), run(), Locker, Task 6: Wiring and round-trip test, Global Constraints (+67 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.15
Nodes (19): history, history_workspace_idx, project, project_organization_idx, tag, tag_org_name_uq, variable, variable_workspace_idx (+11 more)

### Community 6 - ".QueryRow"
Cohesion: 0.03
Nodes (8): CreateWebhookEventParams, CreateWebhookParams, FindReusablePlanPRCommentParams, GetJobByWorkspaceAndTriggerParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams, UpdateWebhookEventParams, UpdateWebhookParams

### Community 7 - "Cipher"
Cohesion: 0.06
Nodes (50): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+42 more)

### Community 8 - "stubStore"
Cohesion: 0.12
Nodes (5): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.12
Nodes (27): PRApplyLockDescription(), TestTerrakubeCommandParsing(), globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef() (+19 more)

### Community 11 - "Webhook"
Cohesion: 0.09
Nodes (12): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), webhookEventResource() (+4 more)

### Community 13 - "executionContext"
Cohesion: 0.06
Nodes (3): executionContext, JobConnection, JobEdge

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.07
Nodes (56): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+48 more)

### Community 18 - "Flags"
Cohesion: 0.28
Nodes (20): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+12 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (69): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+61 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "clilogin/handler.go"
Cohesion: 0.21
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "store.Action"
Cohesion: 0.12
Nodes (3): actionFilter, actionStub, parseActionFilter()

### Community 25 - ".build"
Cohesion: 0.10
Nodes (16): collectionSpec, DB, failingDB, listArgs, afterString(), loadPage(), ParsePage(), TestParsePage() (+8 more)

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
Nodes (61): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+53 more)

### Community 31 - "Link"
Cohesion: 0.06
Nodes (60): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+52 more)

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

### Community 44 - "time.Duration"
Cohesion: 0.18
Nodes (7): envDuration(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff(), backoff(), TestBackoffGrowsAndCaps()

### Community 45 - "newRegistryStub"
Cohesion: 0.11
Nodes (30): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+22 more)

### Community 46 - "logSink"
Cohesion: 0.10
Nodes (22): logSink, policyResult, policySummary, policyViolation, redactor, TestLogSinkRedactsSecrets(), TestNilRedactorIsSafe(), TestRedactorPrefersLongestValue() (+14 more)

### Community 47 - "applyChangesFromLog"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 49 - "getJSON"
Cohesion: 0.17
Nodes (7): githubHeaders(), getJSON(), githubOwnerAndRepo(), headerValue(), github, Group, RepositoryPage

### Community 51 - "newFakeProvider"
Cohesion: 0.11
Nodes (45): TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff(), TestBitbucketRequiresToken() (+37 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (164): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+156 more)

### Community 53 - "Pat"
Cohesion: 0.14
Nodes (7): stringSlice(), fakeStore, Service, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "FederatedClaim"
Cohesion: 0.18
Nodes (5): federatedStub, fakeStore, CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 57 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "servePolicy"
Cohesion: 0.13
Nodes (25): evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved(), TestOverridePolicyCheck() (+17 more)

### Community 61 - "Querier"
Cohesion: 0.02
Nodes (6): replay, fakeStore, PinJobResolvedVersionParams, Queries, RecordJobPRCommentParams, UpdateOrganizationParams

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.06
Nodes (69): main(), run(), gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource() (+61 more)

### Community 67 - "Authenticate"
Cohesion: 0.07
Nodes (35): Deps, EventSource, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller() (+27 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "net/http.Handler"
Cohesion: 0.04
Nodes (77): main(), run(), main(), run(), requireUUIDParams(), NewNotification(), NewPAT(), TestPATRoutesRefuseOversizedBodies() (+69 more)

### Community 70 - "Executor"
Cohesion: 0.08
Nodes (18): Executor, preparedWorkspace, captureJobs(), captureSteps(), driftSourceJob(), isCancelledStatus(), isTerminalStatus(), isTransient() (+10 more)

### Community 71 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 72 - "ResolveOrganization"
Cohesion: 0.17
Nodes (17): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveOrganization(), ResolveProject(), ResolveWorkspace(), strPtr(), TestResolveOrganization(), TestResolveOrganizationUsesTheRequestedOrganization() (+9 more)

### Community 73 - "store.Vc"
Cohesion: 0.04
Nodes (8): nestedStub, vcsStub, encryptedStore, fakeQuerier, CreateVariableParams, NotificationConfiguration, UpdateVariableParams, Variable

### Community 74 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - ".Verify"
Cohesion: 0.25
Nodes (4): DexValidator, Dex, contains(), stringSlice()

### Community 78 - "failed"
Cohesion: 0.19
Nodes (11): diffPaths(), newBitbucket(), TestBitbucketDiffPaths(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), failed(), providerError(), providerMessage() (+3 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 81 - "Deps"
Cohesion: 0.08
Nodes (18): Deps, groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService (+10 more)

### Community 82 - "backup.go"
Cohesion: 0.15
Nodes (22): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+14 more)

### Community 83 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.06
Nodes (13): policyNotifyStore, strPtr(), DeliveryMetrics, deliveryRecorder, Dispatcher, dispatcherStore, Store, sweepStore (+5 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "stubQuerier"
Cohesion: 0.03
Nodes (6): stubQuerier, captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow()

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "where_test.go"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 88 - "runTriggerAPI"
Cohesion: 0.14
Nodes (22): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+14 more)

### Community 89 - "models_gen.go"
Cohesion: 0.09
Nodes (7): AccessConnection, AccessEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query, Subscription

### Community 90 - "io.Reader"
Cohesion: 0.06
Nodes (18): cleanupReadCloser, S3, failingBackend, failingKeyBackend, memoryBackend, Deps, Pinger, cleanKey() (+10 more)

### Community 91 - "log/slog.Logger"
Cohesion: 0.17
Nodes (15): shutdownTelemetryWith(), formatOldKeys(), logReport(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails() (+7 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.08
Nodes (31): Claims, Type, Validator, Deps, handler, TestIdentityRoundTripsThroughContext(), WithIdentity(), Classify() (+23 more)

### Community 95 - "RepoWebhook"
Cohesion: 0.11
Nodes (7): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, sharedStub

### Community 96 - "reliabilityStore"
Cohesion: 0.07
Nodes (7): cancelRunStore, reliabilityStore, statusQuerier, isCancelledStatus(), Publisher, publishingStore, stubQuerier

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "telemetry_test.go"
Cohesion: 0.22
Nodes (6): Extract(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), carrier

### Community 100 - "Event"
Cohesion: 0.15
Nodes (7): fakeEvents, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource(), Bus, Event

### Community 101 - "github.com/aminbenmansour/terrakube-go/internal/storage.Backend"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 102 - "newTestService"
Cohesion: 0.10
Nodes (24): AuthorizeRequest, Exchanger, fakeDex, TokenIssuer, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector() (+16 more)

### Community 103 - "webhook/providers.go"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 104 - "writePermissionDenied"
Cohesion: 0.15
Nodes (7): authorization, authorizationFrom(), permissionDeniedDetail(), withAuthorization(), writePermissionDenied(), findTriggerPath(), formatTriggerPath()

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 110 - "registryStub"
Cohesion: 0.03
Nodes (37): missingOrganizationStub, registryStub, buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), demoOrganizations(), isUniqueViolation() (+29 more)

### Community 114 - "idsFrom"
Cohesion: 0.15
Nodes (7): QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom(), projectEdges(), workspaceEdges()

### Community 116 - "deliver_test.go"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 118 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 121 - "newDispatcher"
Cohesion: 0.13
Nodes (22): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling() (+14 more)

### Community 122 - "payload_test.go"
Cohesion: 0.08
Nodes (47): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+39 more)

### Community 123 - ".EnqueueJob"
Cohesion: 0.16
Nodes (12): fakeQueue, JobQueue, NewDispatcher(), Inject(), fakeQueue, JobQueue, fakeQueue, JobQueue (+4 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "stubStore"
Cohesion: 0.10
Nodes (4): jobStub, policyStatus(), stubStore, stubQuerier

### Community 127 - "rsql.Node"
Cohesion: 0.08
Nodes (3): stubLists, scopeIDs(), WorkspaceRunTrigger

### Community 128 - "Permissions"
Cohesion: 0.18
Nodes (10): canManageCollection(), canManageJob(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 133 - "job"
Cohesion: 0.27
Nodes (8): job, job_organization_idx, job_workspace_idx, idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event, job_pr_comment_pending_idx

### Community 135 - "StringOrInt"
Cohesion: 0.13
Nodes (3): ComplexityRoot, ProjectConnection, ProjectEdge

### Community 139 - "inspect.go"
Cohesion: 0.20
Nodes (17): zipNames(), InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge() (+9 more)

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 143 - ".server"
Cohesion: 0.26
Nodes (10): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook() (+2 more)

### Community 144 - "githubApp"
Cohesion: 0.15
Nodes (5): splitGitHubRepository(), githubApp, provider, PullRequestInfo, RunStatus

### Community 145 - "New"
Cohesion: 0.15
Nodes (18): Storage, Task 2: Serve archived logs from `/tfoutput/v1`, New(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope() (+10 more)

### Community 146 - "Organization"
Cohesion: 0.11
Nodes (4): templateStub, newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI()

### Community 147 - "newStubStore"
Cohesion: 0.23
Nodes (26): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored(), TestGitHubNonCommandCommentIsIgnored(), TestGitHubPlanCommentStartsPRRun() (+18 more)

### Community 150 - "net/http.Request"
Cohesion: 0.07
Nodes (8): API, New(), param(), parseList(), unknownCollection(), writeInUseConflict(), ParseFieldsets(), WriteCollection()

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "Handler"
Cohesion: 0.07
Nodes (32): ClaimsFromContext(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), contextLock(), parseContextPatch(), protectContextRevisions() (+24 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "ListSpec"
Cohesion: 0.14
Nodes (10): exists(), likePattern(), relate(), And, Compare, Op, Or, Attr (+2 more)

### Community 157 - "Load"
Cohesion: 0.17
Nodes (20): Config, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envList(), Load() (+12 more)

### Community 158 - "ui.go"
Cohesion: 0.20
Nodes (14): envConfig(), exists(), New(), get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound() (+6 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.35
Nodes (10): idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule, idx_policy_param_set, idx_policy_set_org, policy_attachment, policy_exemption (+2 more)

### Community 162 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 163 - "time.Time"
Cohesion: 0.18
Nodes (9): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), strptr(), pgtypeTime() (+1 more)

### Community 164 - "Dispatcher"
Cohesion: 0.22
Nodes (10): NewDispatcher(), strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt() (+2 more)

### Community 165 - "fakeStore"
Cohesion: 0.04
Nodes (12): artifactStore, historyStub, fakeStore, FailStuckRunTriggerEventsParams, GetArchiveRow, GetHistoryBeforeParams, ReclaimStuckRunTriggerEventsParams, RecordRunTriggerEventParams (+4 more)

### Community 166 - "policyStub"
Cohesion: 0.05
Nodes (5): policyStub, ListActivePolicyExemptionsParams, PolicyAttachment, PolicyExemption, PolicySetParameter

### Community 167 - "Schedule"
Cohesion: 0.18
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 168 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (14): Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), isWriteMethod(), writePlainJSON(), providerWarnings(), registryLimit(), validRegistryIdentifier() (+6 more)

### Community 172 - "Metrics"
Cohesion: 0.13
Nodes (4): metricsSource, fakeStats, Metrics, StatsSource

### Community 174 - "generated.go"
Cohesion: 0.10
Nodes (8): DirectiveRoot, NotificationConfigurationResolver, OrganizationResolver, ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule()

### Community 175 - "storage.Backend"
Cohesion: 0.50
Nodes (3): Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes

### Community 176 - "graphql/collections.go"
Cohesion: 0.22
Nodes (8): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), templateEdges(), workspaceTagEdges()

### Community 177 - "Federated"
Cohesion: 0.23
Nodes (4): Store, CreateFederatedParams, Federated, UpdateFederatedParams

### Community 178 - "addDestination"
Cohesion: 0.36
Nodes (14): addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun(), TestTickIgnoresUnchangedState() (+6 more)

### Community 179 - "IssuerKeys"
Cohesion: 0.26
Nodes (6): IssuerKeys, Service, decodeJWKPart(), NewIssuerKeys(), rsaPublicKey(), audiences()

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 184 - "tfstate.Layout"
Cohesion: 0.07
Nodes (25): startScheduler(), waitFor(), Review Focus, Task 1: Archive the final step log, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, Deps, JobLocker (+17 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.21
Nodes (9): step, step_job_idx, step_job_number_idx, idx_eval_job, idx_eval_job_step, policy_evaluation, policy_override, idx_notification_outbox_status_created_date (+1 more)

### Community 186 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 187 - "CliAuthSession"
Cohesion: 0.07
Nodes (15): fakeStore, Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+7 more)

### Community 188 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 189 - ".Query"
Cohesion: 0.04
Nodes (17): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+9 more)

### Community 190 - "grantsAPI"
Cohesion: 0.31
Nodes (10): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName(), TestWorkspaceAccessCreateWithoutNameConflicts() (+2 more)

### Community 191 - "Sweeper"
Cohesion: 0.33
Nodes (6): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "azure"
Cohesion: 0.20
Nodes (10): azureBranch(), azureEventTypes(), azureRepositoryName(), newAzure(), parseAzureSource(), TestParseAzureSource(), bitbucketEvents(), azure (+2 more)

### Community 195 - ".cloneConfiguration"
Cohesion: 0.22
Nodes (9): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), gitEnv(), gitSource(), isConfigurationTarball(), normalizeGitURL(), runGit() (+1 more)

### Community 196 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 197 - "query.go"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 198 - ".createVCS"
Cohesion: 0.53
Nodes (4): strPtr(), strValue(), validVCSEnum(), vcsEnumOrDefault()

### Community 199 - "SendCommitStatus"
Cohesion: 0.47
Nodes (6): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "authorized"
Cohesion: 0.67
Nodes (3): authorized(), claimsMatch(), claimValueMatches()

### Community 203 - "teamTestAPI"
Cohesion: 0.67
Nodes (3): newTeamStub(), teamTestAPI(), TestTeamJSONAPI()

### Community 208 - "sync.Mutex"
Cohesion: 0.18
Nodes (5): writeIndex(), Deps, source, mutableQuerier, commentServer

### Community 213 - "listQuery"
Cohesion: 0.14
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 215 - "context.Context"
Cohesion: 0.04
Nodes (9): captureLogPublisher, fakeLocker, fakeQueue, JobQueue, LogPublisher, fakePinger, SpanID(), fakeBackend (+1 more)

### Community 229 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 231 - "TeamToken"
Cohesion: 0.09
Nodes (20): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService() (+12 more)

### Community 242 - "renderChangesTable"
Cohesion: 0.29
Nodes (7): actionIcon(), changeAction(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 246 - "deliver_test.go"
Cohesion: 0.11
Nodes (25): channelLabel(), Configuration, networkCause(), parseRetryAfter(), deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer() (+17 more)

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 250 - "notification_outbox"
Cohesion: 0.60
Nodes (5): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.08
Nodes (35): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+27 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "Team"
Cohesion: 0.12
Nodes (3): teamStub, contains(), contains()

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
- **11 isolated node(s):** `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG`, `TF_LOG_PATH` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 718 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **83 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `WriteError`, `net/http.Handler`, `.createVCS`, `net/http.ResponseWriter`, `writePermissionDenied`, `Webhook`, `Deps`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05896805896805897 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `net/http.Request` to `WriteError`, `net/http.Handler`, `.createVCS`, `writePermissionDenied`, `net/http.ResponseWriter`, `Webhook`, `teamTestAPI`, `newRegistryStub`, `.server`, `Deps`, `Organization`, `testing.T`, `deliver_test.go`, `runTriggerAPI`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.05432258064516129 - nodes in this community are weakly interconnected._
- **Why does `startScheduler()` connect `tfstate.Layout` to `NewCipher`, `net/http.Handler`, `Dispatcher`, `.EnqueueJob`, `Metrics`, `context.Context`, `log/slog.Logger`, `Querier`, `api/main.go`?**
  _High betweenness centrality (0.012) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._