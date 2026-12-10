# Graph Report - terrakube-go  (2026-12-10)

## Corpus Check
- 799 files · ~434,523 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7164 nodes · 35042 edges · 290 communities (198 shown, 92 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5446 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `4b11b9d5`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- .Encrypt
- NewCipher
- 0001_core.sql
- Tag
- logSink
- Import
- newFixture
- New
- FederatedClaim
- context.Context
- cancelRunStore
- jobs
- net/http/httptest.ResponseRecorder
- stubQuerier
- Flags
- New
- sqlc Generation Config
- Module
- Service
- upstreamCapture
- store.Action
- NewLayout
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
- collectionStub
- store.Step
- time.Duration
- getJSON
- Go Module Definition
- newDispatcher
- testing.T
- newService
- executor-e2e.sh
- Federated
- .build
- net/http.Handler
- package.json
- Contributing Guide
- stringPtr
- stubStore
- fakeStore
- Handler
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- IssuerKeys
- Dispatcher
- grantsAPI
- runTriggerAPI
- workspaceStub
- stubStore
- time.Time
- organization
- Refresher
- newRegistryStub
- graphql/models.go
- deliver_test.go
- Deps
- .CreateProject
- seedPolicyJob
- REST contract, captured from upstream
- Schedule
- pat.py
- Queries
- generated.go
- History
- Secret key rotation — design
- plan.go
- Kubernetes
- Import and export
- Handler
- webhook/providers.go
- githubApp
- store.Project
- environment
- .registryOrganization
- RepoWebhook
- newTestService
- matchPaths
- Security policy
- context.Context
- authorized
- github.com/99designs/gqlgen/graphql.Marshaler
- ui-rest-inventory.sh
- fakeBackend
- fake-terraform.sh
- Team
- process_other.go
- Executor
- Service
- .CreateNotificationConfiguration
- ui-smoke.sh
- Repository
- sshAgentStub
- rsql.Node
- parser
- capture.sh
- 0008_action.sql
- .CreateWebhookEvent
- .EnqueueJob
- tfstate.Layout
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- New
- NewPublicRegistry
- steps
- Globalvar
- store.WebhookEvent
- failed
- fakeQuerier
- Content
- newStubStore
- cron.go
- net/http.Request
- store.Job
- 0005_graphql_entities.sql
- webhookWriteStub
- 0029_provider_module.sql
- vcs
- WorkspaceTagConnection
- queue.Queue
- where_test.go
- Sweeper
- 0030_policy.sql
- registryStub
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- where.go
- S3
- Workspacetag
- New
- newFakeProvider
- New
- .publishStatus
- transientError
- newService
- Event
- policyStub
- .listVCSRepositories
- query/rsql.go
- Metrics
- Threat model
- names/names_test.go
- ParseRSQL
- query.go
- fakeStore
- policy_evaluation
- address
- renderChangesTable
- cleanKey
- PolicyAttachment
- storage.Backend
- RSQL filters in SQL — design
- ParsePage
- compareStreamIDs
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- 0009_collection.sql
- Load
- releases_test.go
- newService
- ProjectAccess
- .QueryRow
- Secret encryption at rest — design
- Local
- tarGzEntries
- models_gen.go
- telemetry.go
- Access
- ._NotificationConfiguration
- ProjectAccessConnection
- NewShared
- .Query
- applyChangesFromLog
- jobflow_test.go
- SendCommitStatus
- Dispatcher
- .Stat
- log/slog.Logger
- workspace_run_trigger
- PolicyOverride
- webhook
- Address
- Permissions
- io.ReadCloser
- Observability
- io.Reader
- clilogin/handler_test.go
- memStorage
- Review Focus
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
- failingRow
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

## Communities (290 total, 92 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (35): BlockingReason(), configurationVersionResource(), projectResource(), activeRunStatus(), approvalGateStatus(), failedJobStatus(), optionalJSONList(), parseRunID() (+27 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (62): actionAttrs, atomicOperation, federatedAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+54 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - ".Encrypt"
Cohesion: 0.07
Nodes (39): formatOldKeys(), logReport(), Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator (+31 more)

### Community 4 - "NewCipher"
Cohesion: 0.05
Nodes (80): main(), run(), connect(), main(), run(), main(), run(), main() (+72 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "Tag"
Cohesion: 0.10
Nodes (7): listQuery, Review Focus, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover, Task 4: Docs and graph, Tag

### Community 7 - "logSink"
Cohesion: 0.11
Nodes (18): logSink, policyResult, policySummary, policyViolation, redactor, TestNilRedactorIsSafe(), applyPolicyExemptions(), confinedDir() (+10 more)

### Community 8 - "Import"
Cohesion: 0.10
Nodes (33): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+25 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.09
Nodes (39): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger() (+31 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.15
Nodes (4): federatedStub, CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 12 - "context.Context"
Cohesion: 0.02
Nodes (15): sshAgentStub, stubLists, stubQuerier, vcsStub, fakePinger, scopeIDs(), sharedWebhookProvider(), demoOrganizations() (+7 more)

### Community 13 - "cancelRunStore"
Cohesion: 0.06
Nodes (6): discoveryStub, cancelRunStore, reliabilityStore, mutableQuerier, terminalRaceQuerier, commentServer

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (64): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+56 more)

### Community 17 - "stubQuerier"
Cohesion: 0.07
Nodes (3): CreateArchiveParams, TempArchive, stubQuerier

### Community 18 - "Flags"
Cohesion: 0.23
Nodes (23): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+15 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (77): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+69 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "Module"
Cohesion: 0.06
Nodes (24): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), isUniqueViolation(), canonicalVersions(), compareNumeric(), comparePrerelease() (+16 more)

### Community 22 - "Service"
Cohesion: 0.09
Nodes (14): Dex, Exchanger, fakeDex, Service, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups() (+6 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "store.Action"
Cohesion: 0.13
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "NewLayout"
Cohesion: 0.06
Nodes (57): NewStatus(), TestPublishCommitStatus(), TestPublishCommitStatusSkipsUnconnectedWorkspace(), stateVersionOutputID(), newTestAPIWithStorage(), TestConfigurationUploadRejectsOversizeAndEmpty(), TestCreateAndGetStateVersion(), TestCreateGetUploadConfigurationVersion() (+49 more)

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
Nodes (58): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+50 more)

### Community 31 - "Link"
Cohesion: 0.07
Nodes (52): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+44 more)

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
Nodes (49): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+41 more)

### Community 45 - "inspect.go"
Cohesion: 0.15
Nodes (32): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+24 more)

### Community 46 - "collectionStub"
Cohesion: 0.07
Nodes (3): collectionStub, Item, Reference

### Community 47 - "store.Step"
Cohesion: 0.11
Nodes (3): GetStepByJobAndNumberParams, stubQuerier, stubStore

### Community 48 - "time.Duration"
Cohesion: 0.12
Nodes (10): waitFor(), envDuration(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff(), blockedDelivery(), backoff() (+2 more)

### Community 49 - "getJSON"
Cohesion: 0.13
Nodes (12): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), githubHeaders(), getJSON(), headerValue(), azure (+4 more)

### Community 51 - "newDispatcher"
Cohesion: 0.09
Nodes (32): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling() (+24 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (200): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+192 more)

### Community 53 - "newService"
Cohesion: 0.11
Nodes (10): stringPtr(), stringSlice(), newFakeStore(), timePtr(), fakeStore, Service, Store, CreatePatParams (+2 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "Federated"
Cohesion: 0.21
Nodes (4): fakeStore, CreateFederatedParams, Federated, UpdateFederatedParams

### Community 56 - ".build"
Cohesion: 0.18
Nodes (12): collectionSpec, listArgs, afterString(), column(), predicate(), OrderBy(), ParseSort(), TestOrderByRendersSQL() (+4 more)

### Community 57 - "net/http.Handler"
Cohesion: 0.05
Nodes (37): authorization, Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom() (+29 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "stringPtr"
Cohesion: 0.15
Nodes (22): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+14 more)

### Community 62 - "fakeStore"
Cohesion: 0.14
Nodes (17): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+9 more)

### Community 63 - "Handler"
Cohesion: 0.12
Nodes (18): ClaimsFromContext(), applyStepStatus(), internalMayRead(), contextLock(), isTerminal(), New(), outputOf(), stepOf() (+10 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.05
Nodes (69): fakeLocker, JobLocker, gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource() (+61 more)

### Community 67 - "Authenticate"
Cohesion: 0.10
Nodes (25): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIDocumentsMatchTheSchema(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken() (+17 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "IssuerKeys"
Cohesion: 0.17
Nodes (10): DexValidator, IssuerKeys, Service, Store, contains(), stringSlice(), decodeJWKPart(), NewIssuerKeys() (+2 more)

### Community 70 - "Dispatcher"
Cohesion: 0.12
Nodes (5): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 71 - "grantsAPI"
Cohesion: 0.18
Nodes (16): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName() (+8 more)

### Community 72 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 74 - "stubStore"
Cohesion: 0.07
Nodes (6): runTriggerStub, templateStub, newTemplateStub(), TestTemplateJSONAPI(), fakeStore, stubStore

### Community 75 - "time.Time"
Cohesion: 0.17
Nodes (15): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+7 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Refresher"
Cohesion: 0.19
Nodes (12): NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+4 more)

### Community 78 - "newRegistryStub"
Cohesion: 0.14
Nodes (24): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+16 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "deliver_test.go"
Cohesion: 0.07
Nodes (47): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+39 more)

### Community 81 - "Deps"
Cohesion: 0.09
Nodes (15): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+7 more)

### Community 83 - "seedPolicyJob"
Cohesion: 0.06
Nodes (6): seedPolicyJob(), ApproveJobParams, SetJobAddressesParams, SetJobOverrideSourceParams, SetJobVariablesParams, UpdateJobPlanChangesParams

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Schedule"
Cohesion: 0.13
Nodes (5): scheduleStub, Dispatcher, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Queries"
Cohesion: 0.07
Nodes (14): Global Constraints, RSQL filters in SQL — implementation plan, Self-review, exists(), likePattern(), relate(), And, Compare (+6 more)

### Community 88 - "generated.go"
Cohesion: 0.03
Nodes (33): ComplexityRoot, DB, DirectiveRoot, failingDB, NotificationConfigurationResolver, OrganizationResolver, page, ProjectConnection (+25 more)

### Community 90 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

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
Cohesion: 0.14
Nodes (15): Claims, Type, Classify(), runnerClaims(), claimsFromContext(), isActiveStepStatus(), isExternalUser(), ValidateActiveStep() (+7 more)

### Community 95 - "webhook/providers.go"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 96 - "githubApp"
Cohesion: 0.25
Nodes (3): splitGitHubRepository(), githubApp, Group

### Community 97 - "store.Project"
Cohesion: 0.14
Nodes (10): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromProjectAccess(), Access, fakeOrganizationStore (+2 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - ".registryOrganization"
Cohesion: 0.24
Nodes (4): providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), stringValue()

### Community 101 - "RepoWebhook"
Cohesion: 0.09
Nodes (7): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, sharedStub

### Community 102 - "newTestService"
Cohesion: 0.15
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 104 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "context.Context"
Cohesion: 0.02
Nodes (8): replay, createTestWorkspace(), CreateSteps(), MigrateWorkspaceProjectParams, Querier, Queries, RecordJobPRCommentParams, UpdateHistoryOutputParams

### Community 107 - "authorized"
Cohesion: 0.67
Nodes (3): authorized(), claimsMatch(), claimValueMatches()

### Community 108 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.04
Nodes (4): JobConnection, JobEdge, ProjectEdge, WorkspaceEdge

### Community 114 - "Team"
Cohesion: 0.11
Nodes (6): teamStub, contains(), newTeamStub(), TestTeamJSONAPI(), contains(), Team

### Community 115 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 116 - "Executor"
Cohesion: 0.10
Nodes (21): Executor, preparedWorkspace, captureJobs(), captureSteps(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), isCancelledStatus(), stringPointer(), TestBinarySelection() (+13 more)

### Community 117 - "Service"
Cohesion: 0.11
Nodes (6): fakeStore, Store, CliAuthSession, CreateCliAuthSessionParams, IssueCliAuthCodeParams, SetCliAuthSessionIdentityParams

### Community 118 - ".CreateNotificationConfiguration"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 121 - "sshAgentStub"
Cohesion: 0.19
Nodes (8): nestedDocument, effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex(), Deps, source

### Community 122 - "rsql.Node"
Cohesion: 0.08
Nodes (37): zipNames(), blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), parseHCLItems(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks() (+29 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - ".EnqueueJob"
Cohesion: 0.17
Nodes (11): fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, JobQueue, stubJobQueue (+3 more)

### Community 128 - "tfstate.Layout"
Cohesion: 0.16
Nodes (6): Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 139 - "New"
Cohesion: 0.26
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "Globalvar"
Cohesion: 0.15
Nodes (3): globalVarStub, variableStore, Globalvar

### Community 143 - "store.WebhookEvent"
Cohesion: 0.08
Nodes (9): webhookEventAttrs, webhookSyncRef, strPtr(), atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), webhookEventResource() (+1 more)

### Community 144 - "failed"
Cohesion: 0.09
Nodes (18): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), isDigits(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), doJSON() (+10 more)

### Community 145 - "fakeQuerier"
Cohesion: 0.06
Nodes (8): nestedStub, policyNotifyStore, encryptedStore, fakeQuerier, CreateVariableParams, NotificationConfiguration, UpdateVariableParams, Variable

### Community 147 - "newStubStore"
Cohesion: 0.15
Nodes (40): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+32 more)

### Community 149 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 150 - "net/http.Request"
Cohesion: 0.06
Nodes (29): API, federatedClaimAttrs, providerVersionAttrs, teamAttrs, templateAttrs, stringOr(), boolValue(), New() (+21 more)

### Community 151 - "store.Job"
Cohesion: 0.06
Nodes (30): jobStub, gitConfig, statusQuerier, isCancelledStatus(), TestGitSourceDetection(), TestSanitizeGitURL(), branchTip(), configuredBranchName() (+22 more)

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

### Community 157 - "queue.Queue"
Cohesion: 0.09
Nodes (5): captureLogPublisher, fakeQueue, JobQueue, LogPublisher, TestWorkspaceLockHoldsTheRun()

### Community 158 - "where_test.go"
Cohesion: 0.38
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 159 - "Sweeper"
Cohesion: 0.33
Nodes (6): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "registryStub"
Cohesion: 0.04
Nodes (15): missingOrganizationStub, registryStub, filterVersions(), emptyRegistryStore(), CreateImplementationParams, CreateProviderParams, CreateProviderVersionParams, GetProviderByOrganizationAndNameParams (+7 more)

### Community 163 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.07
Nodes (11): strPtr(), DeliveryMetrics, deliveryRecorder, Dispatcher, Store, sweepStore, FailStuckNotificationOutboxParams, NotificationOutbox (+3 more)

### Community 166 - "S3"
Cohesion: 0.20
Nodes (4): S3, failingBackend, NewS3(), S3

### Community 168 - "New"
Cohesion: 0.07
Nodes (35): main(), run(), NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken() (+27 more)

### Community 169 - "newFakeProvider"
Cohesion: 0.12
Nodes (11): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken (+3 more)

### Community 171 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 172 - ".publishStatus"
Cohesion: 0.31
Nodes (5): connectionFor(), strValue(), summary(), TestSummaryPatterns(), StatusDispatcher

### Community 174 - "newService"
Cohesion: 0.29
Nodes (9): dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret(), TestVerifyRejectsAnExpiredToken() (+1 more)

### Community 175 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 176 - "policyStub"
Cohesion: 0.04
Nodes (7): policyStub, emptyPolicyStore(), ListActivePolicyExemptionsParams, PolicyAttachment, PolicyExemption, PolicySet, PolicySetParameter

### Community 177 - ".listVCSRepositories"
Cohesion: 0.42
Nodes (3): discoveryPage(), vcsConnection(), writeRawJSON()

### Community 178 - "query/rsql.go"
Cohesion: 0.36
Nodes (4): And, Compare, Node, Or

### Community 179 - "Metrics"
Cohesion: 0.12
Nodes (6): metricsSource, Deps, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 181 - "names/names_test.go"
Cohesion: 0.29
Nodes (7): TestValidateOrganization(), TestValidateProject(), TestValidateWorkspace(), ValidateOrganization(), ValidateProject(), validateRequiredAndLength(), validateSlug()

### Community 182 - "ParseRSQL"
Cohesion: 0.48
Nodes (6): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors()

### Community 183 - "query.go"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 190 - "cleanKey"
Cohesion: 0.33
Nodes (3): cleanKey(), pathClean(), TestCleanKey()

### Community 191 - "PolicyAttachment"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 192 - "storage.Backend"
Cohesion: 0.40
Nodes (3): Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 195 - "compareStreamIDs"
Cohesion: 0.67
Nodes (3): compareStreamIDs(), splitStreamID(), TestCompareStreamIDs()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "Load"
Cohesion: 0.17
Nodes (20): Config, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envList(), Load() (+12 more)

### Community 208 - "releases_test.go"
Cohesion: 0.36
Nodes (11): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+3 more)

### Community 210 - "newService"
Cohesion: 0.21
Nodes (14): decodeSecret(), New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 213 - ".QueryRow"
Cohesion: 0.03
Nodes (9): CreateWebhookParams, FindReusablePlanPRCommentParams, GetArchiveRow, GetPolicyEvaluationByJobAndStepParams, OrganizationNameTakenByOtherParams, PolicyEvaluation, UpdateOrganizationParams, UpdateWebhookParams (+1 more)

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 220 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 222 - "models_gen.go"
Cohesion: 0.06
Nodes (11): AccessConnection, AccessEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query (+3 more)

### Community 223 - "telemetry.go"
Cohesion: 0.07
Nodes (18): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), requestLogger(), collectorURL(), Extract(), Inject() (+10 more)

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 230 - ".Query"
Cohesion: 0.05
Nodes (17): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+9 more)

### Community 231 - "applyChangesFromLog"
Cohesion: 0.20
Nodes (17): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+9 more)

### Community 234 - "jobflow_test.go"
Cohesion: 0.27
Nodes (15): DefaultSteps(), Parse(), Seed(), encode(), TestParseReadsCommands(), TestParseReadsScheduleTemplates(), TestParseReadsStepHooks(), TestParseReadsTheFlow() (+7 more)

### Community 235 - "SendCommitStatus"
Cohesion: 0.20
Nodes (10): retryableCommitStatus(), SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError() (+2 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.11
Nodes (17): AccessTokenStore, Deps, Validator, shutdownTelemetryWith(), startScheduler(), Deps, Resolve(), New() (+9 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "Address"
Cohesion: 0.24
Nodes (6): addressQuerier, jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), Address, CreateAddressParams

### Community 250 - "Permissions"
Cohesion: 0.18
Nodes (10): canManageCollection(), canManageJob(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 267 - "memStorage"
Cohesion: 0.29
Nodes (3): newMemStorage(), memObject, memStorage

### Community 269 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.08
Nodes (34): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+26 more)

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
- **11 isolated node(s):** `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG`, `TF_LOG_PATH` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 745 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **92 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `WriteError`, `.registryOrganization`, `NewPublicRegistry`, `store.WebhookEvent`, `.listVCSRepositories`, `log/slog.Logger`, `Module`, `net/http.Handler`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.057541660732089446 - nodes in this community are weakly interconnected._
- **Why does `Querier` connect `context.Context` to `.Encrypt`, `NewCipher`, `Tag`, `.CreateVCS`, `FederatedClaim`, `context.Context`, `cancelRunStore`, `Globalvar`, `fakeQuerier`, `stubQuerier`, `New`, `Content`, `Module`, `store.Job`, `store.Action`, `NewLayout`, `api/main.go`, `registryStub`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `.ListAccessByWorkspaceAndNames`, `Workspacetag`, `newFakeProvider`, `.CreateProjectAccess`, `.publishStatus`, `collectionStub`, `store.Step`, `policyStub`, `Metrics`, `testing.T`, `newService`, `Federated`, `fakeStore`, `net/http.Handler`, `stringPtr`, `fakeStore`, `NewLayout`, `Dispatcher`, `workspaceStub`, `stubStore`, `.CreateNotificationConfiguration`, `Refresher`, `newRegistryStub`, `Workspace`, `deliver_test.go`, `.CreateProject`, `seedPolicyJob`, `Schedule`, `.QueryRow`, `.CreateSSHKey`, `History`, `Handler`, `RepoWebhook`, `.Query`, `store.Agent`, `Dispatcher`, `.CreateNotificationTrigger`, `log/slog.Logger`, `Team`, `Service`, `PolicyOverride`, `Address`, `.CreateWebhookEvent`, `.EnqueueJob`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.05493221131369799 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `net/http.Request` to `WriteError`, `webhookWriteStub`, `NewCipher`, `runTriggerAPI`, `newRegistryStub`, `store.WebhookEvent`, `deliver_test.go`, `log/slog.Logger`, `testing.T`, `upstreamCapture`, `net/http.Handler`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._