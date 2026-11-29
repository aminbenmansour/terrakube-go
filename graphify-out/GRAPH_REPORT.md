# Graph Report - terrakube-go  (2026-11-29)

## Corpus Check
- 667 files · ~331,124 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 20 file(s) not represented in the graph (top: .graphql 10, (none) 5, .example 1)

## Summary
- 5766 nodes · 24714 edges · 300 communities (154 shown, 146 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 4312 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `eecfeab2`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- Agent Workflows and Compatibility Docs
- github.com/aminbenmansour/terrakube-go/internal/store.Project
- io.Reader
- Core Database Schema
- NewCipher
- Handler
- newFixture
- New
- fakeQuerier
- newTestAPI
- Executor
- jobs
- net/http/httptest.ResponseRecorder
- context.Context
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- Flags
- ._NotificationConfiguration
- sqlc Generation Config
- StringOrInt
- Upstream Elide entities (GraphQL surface)
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- net/http.ResponseWriter
- payload_test.go
- Local Dev Services Script
- Compose Build Configuration
- Compose Environment Settings
- Postgres Compose Service
- api/main.go
- Link
- getJSON
- OpenTofu State Conformance
- Compose Project Definition
- Compose Healthchecks
- Compose Service Dependencies
- idsFrom
- Redis Compose Service
- M4 run logs and artifacts — design
- Management API Smoke Test
- TFE API Smoke Test
- State Backend Smoke Test
- store.Job
- newRegistryStub
- deliver_test.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- CliAuthSession
- Content
- Go Module Definition
- time.Duration
- testing.T
- Pat
- executor-e2e.sh
- federatedStub
- stubQuerier
- Querier
- tagStub
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- Load
- stubQuerier
- collections.go
- .CreateProvider
- generated.go
- where_test.go
- Resolver
- vcs/vcs.go
- decodeJSON
- graphql/models.go
- auth/dex_test.go
- Deps
- Secret encryption at rest — design
- .Encrypt
- REST contract, captured from upstream
- pat.py
- store.Access
- stubQuerier
- Import
- .CreateTag
- .CreateImplementation
- environment
- cron.go
- NewSubscriptions
- newTestService
- dispatcherStore
- Claims
- ui-rest-inventory.sh
- ui-smoke.sh
- Deps
- registryStub
- capture.sh
- 0008_action.sql
- New
- Service
- compare.sh
- start.sh
- Version
- Dispatcher
- time.Time
- strPtr
- steps
- Parse
- store.Action
- Variable
- .CreateProject
- ui.go
- .EnqueueJob
- JobConnection
- API
- WebhookEvent
- CreateCollectionParams
- .registryOrganization
- CreateItemParams
- stubQuerier
- New
- runTriggerAPI
- store.ModuleVersion
- store.Module
- webhook_test.go
- policyStub
- .internalError
- notificationSendAPI
- TestSetupExportsOneTraceAcrossAQueueHop
- newService
- Metrics
- transientError
- NotificationTriggerConnection
- serveAccessToken
- Threat model
- .cloneConfiguration
- github_test.go
- WorkspaceRunTrigger
- TestModelColumnOrder
- RSQL filters in SQL — design
- Upstream UI GraphQL operations
- Workspace
- grantsAPI
- dispatcherWith
- Secret key rotation — design
- Repository
- logSink
- TeamToken
- graphql/collections.go
- testDeps
- RelationshipID
- latestVersion
- AccessConnection
- M4 run logs and artifacts Implementation Plan
- Observability
- ParsePage
- models_gen.go
- auth.DexValidator
- log/slog.Logger
- ._Project
- .SoftDeletePat
- clilogin/handler_test.go
- Review Focus
- Review Focus
- Review Focus
- New
- .SoftDeleteTeamToken
- .server
- steps
- run
- BranchPage
- with
- .Query
- New
- validateEndpoint
- newService
- Backend
- .QueryRow
- Import and export
- M4 run logs and artifacts Implementation Plan
- seedWorkspaces
- github.com/99designs/gqlgen/graphql.Marshaler
- postgres
- query/rsql.go
- integration
- executor-e2e
- ui_test.go
- .CreateArchive
- Store
- IssueCliAuthCodeParams

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 333 edges
3. `API` - 320 edges
4. `Queries` - 317 edges
5. `New()` - 237 edges
6. `WriteError()` - 192 edges
7. `stubQuerier` - 171 edges
8. `param()` - 117 edges
9. `ParseFieldsets()` - 110 edges
10. `WriteResource()` - 86 edges

## Surprising Connections (you probably didn't know these)
- `Where we stand` --references--> `provider`  [INFERRED]
  docs/upstream/ui-rest-operations.md → internal/vcs/vcs.go
- `Task 2: Store list builder and resource specs` --references--> `Pool()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-rsql-sql-filters.md → internal/dbtest/dbtest.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Task 3: Transparent store decorator` --references--> `fakeQuerier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/store_test.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (300 total, 146 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.08
Nodes (28): WriteResource(), configurationVersionResource(), projectResource(), parseWorkspaceQuery(), activeRunStatus(), approvalGateStatus(), failedJobStatus(), parseRunID() (+20 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (67): actionAttrs, atomicOperation, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, policySetAttrs (+59 more)

### Community 2 - "Agent Workflows and Compatibility Docs"
Cohesion: 0.06
Nodes (36): Compatibility Reviewer Subagent, Migration Reviewer Subagent, /compat Command, /generate Command, /pr Command, /smoke Command, /verify Command, Local Dev Stack (+28 more)

### Community 3 - "github.com/aminbenmansour/terrakube-go/internal/store.Project"
Cohesion: 0.23
Nodes (7): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, WorkspaceStore

### Community 4 - "io.Reader"
Cohesion: 0.07
Nodes (16): cleanupReadCloser, failingBackend, failingKeyBackend, memoryBackend, cleanKey(), pathClean(), TestCleanKey(), isS3NotFound() (+8 more)

### Community 5 - "Core Database Schema"
Cohesion: 0.06
Nodes (54): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, organization, organization_name_uq, project (+46 more)

### Community 7 - "NewCipher"
Cohesion: 0.15
Nodes (31): TestBackfillEncryptsPlaintextRows(), NewCipher(), TestCipherEmptyAndPlaintext(), TestCipherKeyring(), TestCipherRejectsBadConfiguration(), TestCipherRejectsWrongColumnAndKey(), TestCipherRoundTrip(), testKey() (+23 more)

### Community 8 - "Handler"
Cohesion: 0.22
Nodes (7): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), sharedIDsContain(), Handler

### Community 9 - "newFixture"
Cohesion: 0.15
Nodes (23): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+15 more)

### Community 10 - "New"
Cohesion: 0.10
Nodes (25): globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID(), nonEmptyPtr() (+17 more)

### Community 12 - "newTestAPI"
Cohesion: 0.05
Nodes (52): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+44 more)

### Community 13 - "Executor"
Cohesion: 0.09
Nodes (12): Executor, preparedWorkspace, isCancelledStatus(), isTerminalStatus(), isTransient(), parseAttempt(), stringPointer(), TestBinarySelection() (+4 more)

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.18
Nodes (22): decodeAtomicResults(), serveAtomic(), TestAtomicOperationCreatesAWorkspace(), TestAtomicOperationOnAnotherOrganizationsWorkspaceIsNotFound(), TestAtomicOperationRejectsAnUnsupportedOp(), TestAtomicOperationRequiresTheAtomicMediaType(), TestAtomicOperationUpdatesAWorkspace(), TestAtomicOperationWithNoOperationsReturnsNoResults() (+14 more)

### Community 16 - "context.Context"
Cohesion: 0.02
Nodes (14): collectionStub, discoveryStub, globalVarStub, sshAgentStub, teamStub, templateStub, vcsStub, artifactStore (+6 more)

### Community 17 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.06
Nodes (4): listQuery, stubLists, Task 3: Handler cutover, ListSpec

### Community 18 - "Flags"
Cohesion: 0.19
Nodes (27): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, adminOnly(), CanApproveJob() (+19 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "StringOrInt"
Cohesion: 0.08
Nodes (4): ComplexityRoot, ProjectConnection, WorkspaceConnection, WorkspaceEdge

### Community 22 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.15
Nodes (12): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+4 more)

### Community 23 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.27
Nodes (4): NewDispatcher(), strPtr(), Dispatcher, NotificationOutbox

### Community 24 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (22): notificationConfigurationAttrs, vcsAttrs, webhookEventAttrs, webhookSyncRef, strPtr(), strValue(), decodeNotificationConfigurationAttrs(), atomicWorkspaceHref() (+14 more)

### Community 25 - "payload_test.go"
Cohesion: 0.19
Nodes (26): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+18 more)

### Community 26 - "Local Dev Services Script"
Cohesion: 0.47
Nodes (8): container_exists(), down(), ensure_network(), ensure_volume(), dev-services.sh script, status(), up(), wipe()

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
Cohesion: 0.06
Nodes (78): actionFilter, agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup (+70 more)

### Community 31 - "Link"
Cohesion: 0.07
Nodes (43): actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), globalVarResource(), accessResource(), jobResource() (+35 more)

### Community 32 - "getJSON"
Cohesion: 0.18
Nodes (11): doJSON(), failed(), getJSON(), providerError(), providerMessage(), githubOwnerAndRepo(), github, gitlab (+3 more)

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

### Community 37 - "idsFrom"
Cohesion: 0.17
Nodes (7): notificationConfigurationResolver, organizationResolver, queryResolver, workspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 38 - "Redis Compose Service"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, redis

### Community 39 - "M4 run logs and artifacts — design"
Cohesion: 0.25
Nodes (7): Approaches considered, Decisions, Goals, Intent, M4 run logs and artifacts — design, Non-goals, What is left to the builder

### Community 40 - "Management API Smoke Test"
Cohesion: 0.43
Nodes (4): expect_status(), gql_query(), req(), smoke.sh script

### Community 41 - "TFE API Smoke Test"
Cohesion: 0.70
Nodes (4): expect_status(), req(), tfe-smoke.sh script, status()

### Community 44 - "store.Job"
Cohesion: 0.04
Nodes (16): scheduleStub, captureJobs(), CreateTemplateParams, UpdateTemplateParams, TestWebhookQueries(), Publisher, publishingStore, stubQuerier (+8 more)

### Community 45 - "newRegistryStub"
Cohesion: 0.12
Nodes (24): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), initModuleRepository() (+16 more)

### Community 46 - "deliver_test.go"
Cohesion: 0.13
Nodes (22): channelLabel(), networkCause(), NewDeliverer(), parseRetryAfter(), deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer() (+14 more)

### Community 47 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.04
Nodes (30): reliabilityStore, captureSteps(), strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob() (+22 more)

### Community 48 - "CliAuthSession"
Cohesion: 0.28
Nodes (3): fakeStore, CliAuthSession, CreateCliAuthSessionParams

### Community 49 - "Content"
Cohesion: 0.29
Nodes (3): CreateContentParams, UpdateContentStatusParams, Content

### Community 51 - "time.Duration"
Cohesion: 0.06
Nodes (19): waitFor(), captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), defaultRetryDelay(), TestCleanupStaleWorkspaces() (+11 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (139): serveTeamTokens(), TestAccessTokenWithoutStore(), TestTeamTokenCreatePassesTheRequestAndReturnsTheToken(), TestTeamTokenCreateRejectsNonMembersAndBadInput(), TestTeamTokenDeleteMapsErrors(), TestTeamTokenListIsAccepted(), TestTeamTokenRoutesRefuseOversizedBodies(), TestTeamTokensAnswer503WithoutAService() (+131 more)

### Community 53 - "Pat"
Cohesion: 0.23
Nodes (4): fakeStore, Store, CreatePatParams, Pat

### Community 54 - "executor-e2e.sh"
Cohesion: 0.67
Nodes (4): fail(), req(), executor-e2e.sh script, wait_for()

### Community 55 - "federatedStub"
Cohesion: 0.10
Nodes (7): federatedStub, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 61 - "Querier"
Cohesion: 0.02
Nodes (7): replay, DBTX, Querier, Queries, UpdateHistoryOutputParams, UpdateJobOutputParams, UpdateStepOutputParams

### Community 63 - "tagStub"
Cohesion: 0.08
Nodes (4): tagStub, matchesTagFilters(), tagFilter, workspaceQuery

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.04
Nodes (66): archiveLimits, cancelRunStore, tarEntry, gitOutput(), initGitRepo(), requireGit(), tarGzEntries(), TestAcquireConfigurationClonesGitSource() (+58 more)

### Community 67 - "Authenticate"
Cohesion: 0.11
Nodes (27): Deps, decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGroups(), TestVCSDiscoveryRejectsBadRequests(), TestVCSDiscoveryRepositoriesAndBranches(), TestVCSDiscoveryTestConnection() (+19 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "Load"
Cohesion: 0.17
Nodes (20): Config, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envList(), Load() (+12 more)

### Community 70 - "stubQuerier"
Cohesion: 0.11
Nodes (3): jobStub, statusQuerier, stubQuerier

### Community 71 - "collections.go"
Cohesion: 0.27
Nodes (8): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), Node, parser

### Community 72 - ".CreateProvider"
Cohesion: 0.20
Nodes (3): CreateProviderParams, GetProviderByOrganizationAndNameParams, UpdateProviderParams

### Community 74 - "generated.go"
Cohesion: 0.09
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 75 - "where_test.go"
Cohesion: 0.44
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 76 - "Resolver"
Cohesion: 0.10
Nodes (9): projectResolver, Resolver, ResolverRoot, subscriptionResolver, TestOwnerRule(), streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace() (+1 more)

### Community 77 - "vcs/vcs.go"
Cohesion: 0.28
Nodes (13): TestGitLabConnectionWithoutAToken(), TestGitLabDiscovery(), TestProviderForRefusesALoopbackAPIURL(), baseURL(), Branches(), Test(), Groups(), providerFor() (+5 more)

### Community 78 - "decodeJSON"
Cohesion: 0.12
Nodes (31): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+23 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.11
Nodes (13): Access, Job, JobStatusEvent, NotificationConfiguration, NotificationTrigger, Organization, Project, ProjectAccess (+5 more)

### Community 80 - "auth/dex_test.go"
Cohesion: 0.17
Nodes (20): jwksServer, dexFixture, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken(), TestDexValidatorAcceptsAValidToken() (+12 more)

### Community 81 - "Deps"
Cohesion: 0.11
Nodes (11): groupVerifier, stubDexVerifier, stubIdentityVerifier, fakeVerifier, Identity, fakeIssuer, TokenIssuer, groupVerifier (+3 more)

### Community 82 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 83 - ".Encrypt"
Cohesion: 0.11
Nodes (25): Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+17 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "store.Access"
Cohesion: 0.04
Nodes (7): AccessTokenStore, fakeAccessTokenStore, contains(), contains(), fakeOrganizationStore, fakeWorkspaceStore, OrganizationStore

### Community 89 - "stubQuerier"
Cohesion: 0.09
Nodes (30): missingOrganizationStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+22 more)

### Community 91 - "Import"
Cohesion: 0.10
Nodes (33): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+25 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "cron.go"
Cohesion: 0.24
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 100 - "NewSubscriptions"
Cohesion: 0.29
Nodes (4): EventSource, fakeEvents, Event, Bus

### Community 101 - "newTestService"
Cohesion: 0.15
Nodes (21): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+13 more)

### Community 108 - "Claims"
Cohesion: 0.15
Nodes (15): Claims, Type, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI(), TestExtractToken() (+7 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Deps"
Cohesion: 0.13
Nodes (10): Deps, PATService, stubPATService, stubTeamTokens, TeamTokenService, stringPtr(), timePtr(), timePtr() (+2 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - "New"
Cohesion: 0.11
Nodes (19): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+11 more)

### Community 128 - "Service"
Cohesion: 0.16
Nodes (9): Service, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value(), randomToken(), sanitizeName() (+1 more)

### Community 133 - "Version"
Cohesion: 0.18
Nodes (3): CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams

### Community 135 - "Dispatcher"
Cohesion: 0.21
Nodes (12): shutdownTelemetryWith(), startScheduler(), NewDispatcher(), NewDispatcher(), strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued() (+4 more)

### Community 137 - "time.Time"
Cohesion: 0.18
Nodes (10): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+2 more)

### Community 140 - "strPtr"
Cohesion: 0.19
Nodes (13): sshTestAPI(), TestAgentsJSONAPI(), TestSSHKeysJSONAPI(), TestWorkspaceLinksAnSSHKeyOrAgent(), newTeamStub(), TestTeamJSONAPI(), newTemplateStub(), TestTemplateJSONAPI() (+5 more)

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "Parse"
Cohesion: 0.16
Nodes (8): exists(), likePattern(), relate(), And, Or, parser, Attr, Kind

### Community 143 - "store.Action"
Cohesion: 0.15
Nodes (3): actionStub, CreateActionParams, UpdateActionParams

### Community 145 - ".CreateProject"
Cohesion: 0.20
Nodes (3): CreateProjectParams, GetProjectByNameParams, UpdateProjectParams

### Community 146 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 147 - ".EnqueueJob"
Cohesion: 0.23
Nodes (7): Inject(), fakeQueue, JobQueue, fakeQueue, JobQueue, stubJobQueue, stubQueue

### Community 150 - "API"
Cohesion: 0.07
Nodes (12): API, New(), param(), parseList(), unknownCollection(), federatedClaimResource(), projectAccessResource(), tagResource() (+4 more)

### Community 154 - ".registryOrganization"
Cohesion: 0.21
Nodes (4): NewProviderRegistry(), providerWarnings(), validRegistryIdentifier(), validRegistryVersion()

### Community 159 - "stubQuerier"
Cohesion: 0.02
Nodes (13): stubQuerier, workspaceStub, scopeIDs(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow() (+5 more)

### Community 161 - "New"
Cohesion: 0.15
Nodes (15): compareStreamIDs(), isTerminal(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey(), TestCompareStreamIDs() (+7 more)

### Community 162 - "runTriggerAPI"
Cohesion: 0.14
Nodes (22): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+14 more)

### Community 163 - "store.ModuleVersion"
Cohesion: 0.19
Nodes (5): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleVersionParams

### Community 165 - "webhook_test.go"
Cohesion: 0.36
Nodes (10): DeleteWebhook(), SyncWebhook(), newHookServer(), TestDeleteWebhookTreats404AsRemoved(), TestGitHubWebhookCreate(), TestGitHubWebhookUpdateAndDelete(), TestGitLabWebhookCreate(), TestGitLabWebhookDelete() (+2 more)

### Community 166 - "policyStub"
Cohesion: 0.04
Nodes (6): policySetChildren, policyStub, PolicyAttachment, PolicyExemption, PolicySet, PolicySetParameter

### Community 167 - ".internalError"
Cohesion: 0.06
Nodes (24): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+16 more)

### Community 168 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 169 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.18
Nodes (8): requestLogger(), Extract(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TraceID(), carrier

### Community 171 - "newService"
Cohesion: 0.14
Nodes (15): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService() (+7 more)

### Community 172 - "Metrics"
Cohesion: 0.09
Nodes (8): metricsSource, Deps, fakeStats, Metrics, Pinger, StatsSource, DeliveryMetrics, deliveryRecorder

### Community 175 - "serveAccessToken"
Cohesion: 0.25
Nodes (11): expectPermissions(), serveAccessToken(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups(), TestAccessTokenRejectsBadInput() (+3 more)

### Community 180 - "Threat model"
Cohesion: 0.15
Nodes (11): Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Our own checks, Reporting a vulnerability, Scope (+3 more)

### Community 183 - ".cloneConfiguration"
Cohesion: 0.22
Nodes (9): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), gitEnv(), gitSource(), isConfigurationTarball(), normalizeGitURL(), runGit() (+1 more)

### Community 184 - "github_test.go"
Cohesion: 0.30
Nodes (11): githubRoutes(), TestBranchesGitHub(), TestGitHubConnectionsWithoutAToken(), TestGroupsGitHub(), TestRepositoriesGitHub(), TestTestConnection(), gitlabRoutes(), newFakeProvider() (+3 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 197 - "Upstream UI GraphQL operations"
Cohesion: 0.17
Nodes (10): Connection shape, Entity and relationship surface, Filter expressions the UI generates, Other contracts observed, Sort strings, Upstream UI GraphQL operations, Measured route surface, Order that unblocks the most UI (+2 more)

### Community 201 - "grantsAPI"
Cohesion: 0.31
Nodes (10): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName(), TestWorkspaceAccessCreateWithoutNameConflicts() (+2 more)

### Community 202 - "dispatcherWith"
Cohesion: 0.33
Nodes (9): dispatcherWith(), newDispatcherFixture(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures(), TestDispatcherSendsAndRecordsSuccess() (+1 more)

### Community 204 - "Secret key rotation — design"
Cohesion: 0.11
Nodes (18): formatOldKeys(), logReport(), main(), run(), Approaches considered, Command, Compatibility and docs, Decisions (+10 more)

### Community 229 - "Repository"
Cohesion: 0.27
Nodes (5): optional(), githubRepositoryJSON, gitlabProjectJSON, Repository, RepositoryPage

### Community 230 - "logSink"
Cohesion: 0.16
Nodes (7): logSink, redactor, TestLogSinkRedactsSecrets(), TestNilRedactorIsSafe(), TestRedactorPrefersLongestValue(), TestRedactorReplacesSensitiveValues(), newRedactor()

### Community 231 - "TeamToken"
Cohesion: 0.23
Nodes (4): CreateTeamTokenParams, TeamToken, fakeStore, Store

### Community 235 - "graphql/collections.go"
Cohesion: 0.09
Nodes (24): collectionSpec, DB, listArgs, page, accessEdges(), afterString(), column(), jobEdges() (+16 more)

### Community 245 - "testDeps"
Cohesion: 0.31
Nodes (8): runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), runQuery(), testDeps(), TestFilterByTagAndJobStatus(), TestRelationshipIDsSelectOneRow(), TestWorkspacePageEndToEnd()

### Community 248 - "RelationshipID"
Cohesion: 0.33
Nodes (4): nestedDocument, RelationshipList(), RequestRelationship, ResourceIdentifier

### Community 250 - "latestVersion"
Cohesion: 0.25
Nodes (8): canonicalVersions(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions(), TestLatestVersion(), TestNormalizeTag(), versionRef

### Community 252 - "M4 run logs and artifacts Implementation Plan"
Cohesion: 0.20
Nodes (6): Validator, Layout, Deps, JobQueue, Deps, Deps

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 254 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 255 - "models_gen.go"
Cohesion: 0.08
Nodes (8): NotificationConfigurationConnection, OrganizationConnection, OrganizationEdge, PageInfo, Query, Subscription, WorkspaceTagConnection, WorkspaceTagEdge

### Community 256 - "auth.DexValidator"
Cohesion: 0.13
Nodes (7): Dex, Exchanger, fakeDex, contains(), decodeJWKPart(), rsaPublicKey(), stringSlice()

### Community 257 - "log/slog.Logger"
Cohesion: 0.19
Nodes (13): isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+5 more)

### Community 258 - "._Project"
Cohesion: 0.13
Nodes (3): ProjectAccessConnection, ProjectAccessEdge, ProjectEdge

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 261 - "Review Focus"
Cohesion: 0.12
Nodes (18): main(), run(), Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator (+10 more)

### Community 262 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 270 - "Review Focus"
Cohesion: 0.22
Nodes (8): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 4: `rotatekeys` command, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 271 - "New"
Cohesion: 0.49
Nodes (11): New(), githubSignature(), newStubStore(), post(), TestBranchAndPathMustMatchTheTrigger(), TestGitHubBadOrMissingSignatureIsRejected(), TestGitHubPushStartsRun(), TestGitLabPushRequiresTheToken() (+3 more)

### Community 273 - ".server"
Cohesion: 0.33
Nodes (7): fakeHooks, TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook(), TestWebhookEventTemplateOutsideOrganizationIsRejected(), webhookWriteStub()

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "run"
Cohesion: 0.11
Nodes (24): main(), run(), connect(), main(), run(), main(), run(), Locker (+16 more)

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - ".Query"
Cohesion: 0.04
Nodes (17): CreateReferenceParams, CountJobsByStatusRow, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+9 more)

### Community 279 - "New"
Cohesion: 0.21
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 280 - "validateEndpoint"
Cohesion: 0.33
Nodes (5): disallowedDestination(), blockedAddress(), TestBlockedAddressRanges(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint()

### Community 282 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 284 - "Backend"
Cohesion: 0.10
Nodes (24): Deps, fakeLocker, newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestStaleClaimIdleOutlivesTheJobTimeout() (+16 more)

### Community 285 - ".QueryRow"
Cohesion: 0.03
Nodes (5): ApproveJobParams, GetJobByWorkspaceAndTriggerParams, SetJobOverrideSourceParams, UpdateJobPlanChangesParams, UpdateOrganizationParams

### Community 286 - "Import and export"
Cohesion: 0.40
Nodes (4): Export, Import, Import and export, Limitations

### Community 287 - "M4 run logs and artifacts Implementation Plan"
Cohesion: 0.18
Nodes (9): Storage, Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors (+1 more)

### Community 289 - "seedWorkspaces"
Cohesion: 0.19
Nodes (14): Parse(), dump(), TestParse(), TestParseRejects(), ptr(), seedWorkspaces(), TestListPageBetween(), TestListPageFilters() (+6 more)

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 295 - "query/rsql.go"
Cohesion: 0.19
Nodes (6): likePattern(), And, builder, Compare, Op, Or

### Community 296 - "integration"
Cohesion: 0.33
Nodes (7): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env, runs-on, services, integration

### Community 297 - "executor-e2e"
Cohesion: 0.29
Nodes (7): runs-on, services, executor-e2e, image, options, ports, redis

### Community 298 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

## Knowledge Gaps
- **11 isolated node(s):** `github.com/aminbenmansour/terrakube-go`, `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 646 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **146 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `log/slog.Logger`, `.SoftDeletePat`, `Review Focus`, `Version`, `Dispatcher`, `NewCipher`, `time.Time`, `New`, `fakeQuerier`, `newTestAPI`, `store.Action`, `Variable`, `context.Context`, `.CreateProject`, `.SoftDeleteTeamToken`, `.Query`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `CreateCollectionParams`, `WebhookEvent`, `Backend`, `.QueryRow`, `api/main.go`, `stubQuerier`, `CreateItemParams`, `store.ModuleVersion`, `store.Module`, `policyStub`, `notificationSendAPI`, `Metrics`, `store.Job`, `newRegistryStub`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `.CreateArchive`, `CliAuthSession`, `Content`, `Store`, `testing.T`, `Pat`, `federatedStub`, `stubQuerier`, `.marshalOBoolean2bool`, `tagStub`, `WorkspaceRunTrigger`, `IssueCliAuthCodeParams`, `NewLayout`, `stubQuerier`, `Workspace`, `.CreateProvider`, `.Encrypt`, `store.Access`, `.CreateTag`, `.CreateImplementation`, `dispatcherStore`, `TeamToken`, `Claims`, `.CreateSSHKey`, `Deps`, `registryStub`, `M4 run logs and artifacts Implementation Plan`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._
- **What connects `github.com/aminbenmansour/terrakube-go`, `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.0802675585284281 - nodes in this community are weakly interconnected._
- **Why does `API` connect `API` to `WriteError`, `store.ModuleVersion`, `.internalError`, `net/http.ResponseWriter`, `.registryOrganization`, `Deps`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.051493563304586924 - nodes in this community are weakly interconnected._
- **Why does `Queries` connect `Querier` to `.SoftDeletePat`, `Version`, `NewCipher`, `newTestAPI`, `store.Action`, `context.Context`, `github.com/aminbenmansour/terrakube-go/internal/rsql.Node`, `.CreateProject`, `Variable`, `.SoftDeleteTeamToken`, `.Query`, `WebhookEvent`, `CreateCollectionParams`, `.QueryRow`, `api/main.go`, `stubQuerier`, `CreateItemParams`, `seedWorkspaces`, `store.ModuleVersion`, `store.Module`, `policyStub`, `.CreateArchive`, `store.Job`, `Store`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `CliAuthSession`, `Content`, `Pat`, `federatedStub`, `.marshalOBoolean2bool`, `WorkspaceRunTrigger`, `IssueCliAuthCodeParams`, `Workspace`, `.CreateProvider`, `Secret key rotation — design`, `.Encrypt`, `store.Access`, `.CreateTag`, `.CreateImplementation`, `TeamToken`, `dispatcherStore`, `.CreateSSHKey`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `Agent Workflows and Compatibility Docs` be split into smaller, more focused modules?**
  _Cohesion score 0.05989110707803993 - nodes in this community are weakly interconnected._