# Graph Report - terrakube-go  (2026-11-29)

## Corpus Check
- 662 files · ~328,853 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 20 file(s) not represented in the graph (top: .graphql 10, (none) 5, .example 1)

## Summary
- 5713 nodes · 24461 edges · 304 communities (150 shown, 154 thin omitted)
- Extraction: 82% EXTRACTED · 18% INFERRED · 0% AMBIGUOUS · INFERRED: 4298 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1ab5efd8`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- Agent Workflows and Compatibility Docs
- github.com/aminbenmansour/terrakube-go/internal/store.Project
- io.Reader
- Core Database Schema
- run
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
- models_gen.go
- Upstream Elide entities (GraphQL surface)
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- .atomicOperations
- payload_test.go
- Local Dev Services Script
- Compose Build Configuration
- Compose Environment Settings
- Postgres Compose Service
- api/main.go
- .versionInProvider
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
- fakeStore
- newRegistryStub
- deliver_test.go
- reliabilityStore
- CliAuthSession
- Content
- Go Module Definition
- time.Duration
- testing.T
- Pat
- executor-e2e.sh
- federatedStub
- tfe_test.go
- Querier
- tagStub
- dex-config.yaml
- executionContext
- NewLayout
- workspaceStub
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
- runTriggerAPI
- registryStub
- capture.sh
- 0008_action.sql
- doJSON
- Service
- compare.sh
- start.sh
- ._WorkspaceTag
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
- CreateItemParams
- stubQuerier
- New
- runTriggerAPI
- tarGzEntries
- webhook_test.go
- policyStub
- .internalError
- notificationSendAPI
- Attr
- newService
- Metrics
- transientError
- Cipher
- Threat model
- .cloneConfiguration
- net/http.Request
- fakeStore
- TestModelColumnOrder
- RSQL filters in SQL — design
- Upstream UI GraphQL operations
- Workspace
- SignTicket
- Secret key rotation — design
- Repository
- logSink
- TeamToken
- graphql/collections.go
- RelationshipID
- AccessConnection
- M4 run logs and artifacts Implementation Plan
- authzAPI
- OrganizationConnection
- auth.DexValidator
- log/slog.Logger
- ProjectAccessConnection
- TemplateConnection
- clilogin/handler_test.go
- Review Focus
- Review Focus
- Review Focus
- New
- discoveryStub
- .server
- steps
- Deps
- Review Focus
- with
- .Query
- New
- validateEndpoint
- CreateReferenceParams
- newService
- newTestExecutor
- Queries
- Import and export
- M4 run logs and artifacts Implementation Plan
- Organization
- seedWorkspaces
- sort.go
- github.com/99designs/gqlgen/graphql.Marshaler
- postgres
- where.go
- integration
- executor-e2e
- ui_test.go
- .projectGrantParent
- .CreateArchive
- .SetCliAuthSessionIdentity
- IssueCliAuthCodeParams

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 332 edges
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
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (304 total, 154 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (33): size(), writeTooLarge(), configurationVersionResource(), projectResource(), parseWorkspaceQuery(), activeRunStatus(), approvalGateStatus(), failedJobStatus() (+25 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (64): actionAttrs, atomicOperation, federatedAttrs, federatedClaimAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+56 more)

### Community 2 - "Agent Workflows and Compatibility Docs"
Cohesion: 0.06
Nodes (36): Compatibility Reviewer Subagent, Migration Reviewer Subagent, /compat Command, /generate Command, /pr Command, /smoke Command, /verify Command, Local Dev Stack (+28 more)

### Community 3 - "github.com/aminbenmansour/terrakube-go/internal/store.Project"
Cohesion: 0.10
Nodes (12): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveOrganization(), ResolveProject(), ResolveWorkspace(), contains(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access (+4 more)

### Community 4 - "io.Reader"
Cohesion: 0.07
Nodes (16): cleanupReadCloser, failingBackend, failingKeyBackend, memoryBackend, cleanKey(), pathClean(), TestCleanKey(), isS3NotFound() (+8 more)

### Community 5 - "Core Database Schema"
Cohesion: 0.06
Nodes (54): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, organization, organization_name_uq, project (+46 more)

### Community 7 - "run"
Cohesion: 0.04
Nodes (79): main(), run(), startScheduler(), waitFor(), connect(), main(), run(), main() (+71 more)

### Community 8 - "Handler"
Cohesion: 0.24
Nodes (6): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), Handler

### Community 9 - "newFixture"
Cohesion: 0.15
Nodes (23): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+15 more)

### Community 10 - "New"
Cohesion: 0.10
Nodes (23): globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID(), nonEmptyPtr() (+15 more)

### Community 12 - "newTestAPI"
Cohesion: 0.06
Nodes (54): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+46 more)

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
Cohesion: 0.03
Nodes (13): collectionStub, globalVarStub, sshAgentStub, teamStub, templateStub, vcsStub, artifactStore, historyStub (+5 more)

### Community 17 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.06
Nodes (4): listQuery, stubLists, Task 3: Handler cutover, ListSpec

### Community 18 - "Flags"
Cohesion: 0.26
Nodes (22): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+14 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "models_gen.go"
Cohesion: 0.06
Nodes (10): ComplexityRoot, NotificationConfigurationConnection, NotificationConfigurationEdge, PageInfo, ProjectConnection, Query, Subscription, WorkspaceConnection (+2 more)

### Community 22 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.15
Nodes (12): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+4 more)

### Community 23 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.20
Nodes (5): NewDispatcher(), strPtr(), Dispatcher, NotificationOutbox, WebhookDelivery

### Community 24 - ".atomicOperations"
Cohesion: 0.15
Nodes (8): webhookSyncRef, strValue(), atomicWorkspaceHref(), isAtomicRequest(), discoveryPage(), writeRawJSON(), isWebhookAtomicHref(), parseWebhookHref()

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
Nodes (86): actionFilter, agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup (+78 more)

### Community 31 - ".versionInProvider"
Cohesion: 0.20
Nodes (3): implementationAttrs, decodeImplementationAttrs(), requiredImplementationAttrs()

### Community 32 - "getJSON"
Cohesion: 0.19
Nodes (7): getJSON(), Branch, BranchPage, github, Group, provider, RepositoryPage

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
Cohesion: 0.18
Nodes (6): organizationResolver, queryResolver, workspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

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

### Community 44 - "fakeStore"
Cohesion: 0.06
Nodes (9): runTriggerStub, captureJobs(), Publisher, publishingStore, stubQuerier, fakeStore, CreateJobParams, GetJobByWorkspaceAndTriggerParams (+1 more)

### Community 45 - "newRegistryStub"
Cohesion: 0.20
Nodes (17): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), registryProtocolHandler() (+9 more)

### Community 46 - "deliver_test.go"
Cohesion: 0.13
Nodes (23): channelLabel(), networkCause(), NewDeliverer(), parseRetryAfter(), deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer() (+15 more)

### Community 47 - "reliabilityStore"
Cohesion: 0.07
Nodes (7): reliabilityStore, CreateHistoryParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, GetStepByJobAndNumberParams, History, UpdateStepStatusParams

### Community 49 - "Content"
Cohesion: 0.23
Nodes (3): CreateContentParams, UpdateContentStatusParams, Content

### Community 51 - "time.Duration"
Cohesion: 0.07
Nodes (12): captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces() (+4 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (139): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+131 more)

### Community 53 - "Pat"
Cohesion: 0.17
Nodes (5): fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.67
Nodes (4): fail(), req(), executor-e2e.sh script, wait_for()

### Community 55 - "federatedStub"
Cohesion: 0.10
Nodes (7): federatedStub, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 57 - "tfe_test.go"
Cohesion: 0.09
Nodes (40): Backend, New(), TestContractDiscoveryAndPing(), Discovery(), extractLogReadURL(), newTestAPI(), newTestAPIWithQueue(), newTestAPIWithStorage() (+32 more)

### Community 61 - "Querier"
Cohesion: 0.02
Nodes (11): replay, DBTX, FailStuckNotificationOutboxParams, FailStuckRunTriggerEventsParams, Querier, ReclaimStuckNotificationOutboxParams, ReclaimStuckRunTriggerEventsParams, RecordWebhookDeliveryParams (+3 more)

### Community 63 - "tagStub"
Cohesion: 0.07
Nodes (3): tagStub, stubQuerier, workspaceWithTags

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.06
Nodes (60): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive(), TestCloneConfigurationChecksOutCommit() (+52 more)

### Community 67 - "workspaceStub"
Cohesion: 0.07
Nodes (3): workspaceStub, Agent, Project

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "Load"
Cohesion: 0.14
Nodes (22): Config, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envList(), Load() (+14 more)

### Community 70 - "stubQuerier"
Cohesion: 0.07
Nodes (3): jobStub, statusQuerier, stubQuerier

### Community 71 - "collections.go"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 72 - ".CreateProvider"
Cohesion: 0.18
Nodes (3): CreateProviderParams, GetProviderByOrganizationAndNameParams, UpdateProviderParams

### Community 74 - "generated.go"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 75 - "where_test.go"
Cohesion: 0.44
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 76 - "Resolver"
Cohesion: 0.10
Nodes (10): notificationConfigurationResolver, projectResolver, Resolver, ResolverRoot, subscriptionResolver, TestOwnerRule(), streamEvents(), TestJobStatusSubscriptionClosesWithTheClient() (+2 more)

### Community 77 - "vcs/vcs.go"
Cohesion: 0.20
Nodes (21): githubRoutes(), TestBranchesGitHub(), TestGitHubConnectionsWithoutAToken(), TestGroupsGitHub(), TestRepositoriesGitHub(), TestTestConnection(), TestGitLabConnectionWithoutAToken(), TestGitLabDiscovery() (+13 more)

### Community 78 - "decodeJSON"
Cohesion: 0.12
Nodes (31): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+23 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.11
Nodes (13): Access, Job, JobStatusEvent, NotificationConfiguration, NotificationTrigger, Organization, Project, ProjectAccess (+5 more)

### Community 80 - "auth/dex_test.go"
Cohesion: 0.16
Nodes (20): jwksServer, dexFixture, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken(), TestDexValidatorAcceptsAValidToken() (+12 more)

### Community 81 - "Deps"
Cohesion: 0.07
Nodes (21): Deps, groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService (+13 more)

### Community 82 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 83 - ".Encrypt"
Cohesion: 0.11
Nodes (13): Task 5: Backfill implementation, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+5 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "store.Access"
Cohesion: 0.07
Nodes (8): AccessTokenStore, fakeAccessTokenStore, contains(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow()

### Community 89 - "stubQuerier"
Cohesion: 0.08
Nodes (29): missingOrganizationStub, upstreamCapture, cancelRunStore, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID() (+21 more)

### Community 91 - "Import"
Cohesion: 0.10
Nodes (33): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+25 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 100 - "NewSubscriptions"
Cohesion: 0.25
Nodes (5): fakeEvents, Event, NewBus(), TestBusRoundTrip(), Bus

### Community 101 - "newTestService"
Cohesion: 0.12
Nodes (21): AuthorizeRequest, fakeStore, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+13 more)

### Community 103 - "dispatcherStore"
Cohesion: 0.10
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRetriesTransientFailures(), TestDispatcherSendsAndRecordsSuccess(), TestDispatcherSkipsSupersededJobStatus() (+2 more)

### Community 108 - "Claims"
Cohesion: 0.13
Nodes (16): Claims, Type, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI(), TestExtractToken() (+8 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "runTriggerAPI"
Cohesion: 0.17
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 121 - "registryStub"
Cohesion: 0.04
Nodes (11): registryStub, buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, CreateImplementationParams, CreateModuleVersionParams (+3 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - "doJSON"
Cohesion: 0.28
Nodes (8): doJSON(), failed(), providerError(), providerMessage(), githubOwnerAndRepo(), Error, gitlab, WebhookSpec

### Community 128 - "Service"
Cohesion: 0.11
Nodes (13): Exchanger, Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode() (+5 more)

### Community 135 - "Dispatcher"
Cohesion: 0.24
Nodes (10): NewDispatcher(), strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt() (+2 more)

### Community 137 - "time.Time"
Cohesion: 0.13
Nodes (15): policyExemptionAttrs, bucket, limiter, pickTimestamp(), timestamptz(), key(), newLimiter(), RateLimit() (+7 more)

### Community 140 - "strPtr"
Cohesion: 0.19
Nodes (13): sshTestAPI(), TestAgentsJSONAPI(), TestSSHKeysJSONAPI(), TestWorkspaceLinksAnSSHKeyOrAgent(), newTeamStub(), TestTeamJSONAPI(), newTemplateStub(), TestTemplateJSONAPI() (+5 more)

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "Parse"
Cohesion: 0.18
Nodes (7): Parse(), dump(), TestParse(), TestParseRejects(), And, Or, parser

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
Cohesion: 0.22
Nodes (7): fakeQueue, fakeQueue, JobQueue, stubJobQueue, Deps, JobQueue, stubQueue

### Community 150 - "API"
Cohesion: 0.05
Nodes (58): API, policySetChildren, actionResource(), New(), parseInclude(), parseList(), unknownCollection(), collectionResource() (+50 more)

### Community 161 - "New"
Cohesion: 0.14
Nodes (16): compareStreamIDs(), isTerminal(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey(), TestCompareStreamIDs() (+8 more)

### Community 162 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 164 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 165 - "webhook_test.go"
Cohesion: 0.36
Nodes (10): DeleteWebhook(), SyncWebhook(), newHookServer(), TestDeleteWebhookTreats404AsRemoved(), TestGitHubWebhookCreate(), TestGitHubWebhookUpdateAndDelete(), TestGitLabWebhookCreate(), TestGitLabWebhookDelete() (+2 more)

### Community 166 - "policyStub"
Cohesion: 0.04
Nodes (5): policyStub, PolicyAttachment, PolicyExemption, PolicySet, PolicySetParameter

### Community 167 - ".internalError"
Cohesion: 0.05
Nodes (27): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), param(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+19 more)

### Community 168 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 169 - "Attr"
Cohesion: 0.43
Nodes (5): exists(), likePattern(), relate(), Attr, Kind

### Community 171 - "newService"
Cohesion: 0.17
Nodes (13): Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser() (+5 more)

### Community 172 - "Metrics"
Cohesion: 0.10
Nodes (7): metricsSource, Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource

### Community 175 - "Cipher"
Cohesion: 0.31
Nodes (13): Task 3: Rotation scan and re-encryption, envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue(), rotateVariables() (+5 more)

### Community 180 - "Threat model"
Cohesion: 0.15
Nodes (11): Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Our own checks, Reporting a vulnerability, Scope (+3 more)

### Community 183 - ".cloneConfiguration"
Cohesion: 0.22
Nodes (9): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), gitEnv(), gitSource(), isConfigurationTarball(), normalizeGitURL(), runGit() (+1 more)

### Community 184 - "net/http.Request"
Cohesion: 0.07
Nodes (14): templateAttrs, vcsAttrs, strPtr(), writeInUseConflict(), decodeTemplateAttrs(), decodeVCSAttrs(), requiredVCSString(), validVCSEnum() (+6 more)

### Community 190 - "fakeStore"
Cohesion: 0.10
Nodes (21): captureSteps(), strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+13 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 197 - "Upstream UI GraphQL operations"
Cohesion: 0.17
Nodes (10): Connection shape, Entity and relationship surface, Filter expressions the UI generates, Other contracts observed, Sort strings, Upstream UI GraphQL operations, Measured route surface, Order that unblocks the most UI (+2 more)

### Community 201 - "SignTicket"
Cohesion: 0.53
Nodes (6): decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature(), ValidateTicket()

### Community 204 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 229 - "Repository"
Cohesion: 0.40
Nodes (4): optional(), githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 230 - "logSink"
Cohesion: 0.19
Nodes (7): logSink, redactor, TestLogSinkRedactsSecrets(), TestNilRedactorIsSafe(), TestRedactorPrefersLongestValue(), TestRedactorReplacesSensitiveValues(), newRedactor()

### Community 231 - "TeamToken"
Cohesion: 0.12
Nodes (10): contains(), decodeSecret(), New(), stringSlice(), CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore (+2 more)

### Community 235 - "graphql/collections.go"
Cohesion: 0.11
Nodes (18): collectionSpec, DB, listArgs, page, accessEdges(), afterString(), column(), jobEdges() (+10 more)

### Community 248 - "RelationshipID"
Cohesion: 0.33
Nodes (4): nestedDocument, identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 252 - "M4 run logs and artifacts Implementation Plan"
Cohesion: 0.23
Nodes (4): Validator, Layout, Deps, Deps

### Community 254 - "authzAPI"
Cohesion: 0.33
Nodes (10): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), strPtr(), TestResolveOrganization() (+2 more)

### Community 256 - "auth.DexValidator"
Cohesion: 0.13
Nodes (6): Dex, fakeDex, contains(), decodeJWKPart(), rsaPublicKey(), stringSlice()

### Community 257 - "log/slog.Logger"
Cohesion: 0.16
Nodes (15): formatOldKeys(), logReport(), isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails() (+7 more)

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 261 - "Review Focus"
Cohesion: 0.20
Nodes (11): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 6: Wiring and round-trip test (+3 more)

### Community 262 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 270 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 271 - "New"
Cohesion: 0.33
Nodes (13): TestWebhookQueries(), New(), githubSignature(), newStubStore(), post(), TestBranchAndPathMustMatchTheTrigger(), TestGitHubBadOrMissingSignatureIsRejected(), TestGitHubPushStartsRun() (+5 more)

### Community 273 - ".server"
Cohesion: 0.33
Nodes (7): fakeHooks, TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook(), TestWebhookEventTemplateOutsideOrganizationIsRejected(), webhookWriteStub()

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "Deps"
Cohesion: 0.29
Nodes (3): Deps, fakeLocker, JobLocker

### Community 276 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - ".Query"
Cohesion: 0.04
Nodes (16): CountJobsByStatusRow, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow, ListSSHKeySecretsAfterParams (+8 more)

### Community 279 - "New"
Cohesion: 0.23
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 280 - "validateEndpoint"
Cohesion: 0.40
Nodes (4): blockedAddress(), TestBlockedAddressRanges(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint()

### Community 282 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 284 - "newTestExecutor"
Cohesion: 0.31
Nodes (11): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+3 more)

### Community 285 - "Queries"
Cohesion: 0.03
Nodes (14): Rotate(), createRawVariable(), createRawVariableWithID(), openRotationTest(), rawVariable(), rotationWorkspace(), TestRotateDryRunWritesNothing(), TestRotateReencryptsOldKeyAndPlaintext() (+6 more)

### Community 286 - "Import and export"
Cohesion: 0.40
Nodes (4): Export, Import, Import and export, Limitations

### Community 287 - "M4 run logs and artifacts Implementation Plan"
Cohesion: 0.18
Nodes (9): Storage, Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors (+1 more)

### Community 288 - "Organization"
Cohesion: 0.24
Nodes (3): scopeIDs(), demoOrganizations(), Organization

### Community 289 - "seedWorkspaces"
Cohesion: 0.31
Nodes (9): ptr(), seedWorkspaces(), TestListPageBetween(), TestListPageFilters(), TestListPagePages(), TestListPageRejectsBadValues(), TestListPageRelationshipFilters(), TestListPageSortsByJobDate() (+1 more)

### Community 290 - "sort.go"
Cohesion: 0.33
Nodes (6): Order, OrderBy(), ParseSort(), TestOrderByRendersSQL(), TestParseSort(), TestParseSortRejectsUnknownField()

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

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
- **11 isolated node(s):** `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG`, `TF_LOG_PATH` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 630 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **154 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `net/http.ResponseWriter`, `log/slog.Logger`, `Review Focus`, `._WorkspaceTag`, `run`, `Dispatcher`, `time.Time`, `fakeQuerier`, `newTestAPI`, `store.Action`, `Variable`, `context.Context`, `.CreateProject`, `.EnqueueJob`, `.Query`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `CreateCollectionParams`, `CreateReferenceParams`, `WebhookEvent`, `Queries`, `api/main.go`, `stubQuerier`, `CreateItemParams`, `github.com/99designs/gqlgen/graphql.Marshaler`, `.CreateNotificationConfiguration`, `policyStub`, `notificationSendAPI`, `Metrics`, `newRegistryStub`, `fakeStore`, `.CreateArchive`, `CliAuthSession`, `Content`, `reliabilityStore`, `.CreateVCS`, `.CreateWebhook`, `Pat`, `.SetCliAuthSessionIdentity`, `federatedStub`, `tfe_test.go`, `fakeStore`, `tagStub`, `.marshalOBoolean2bool`, `IssueCliAuthCodeParams`, `NewLayout`, `workspaceStub`, `stubQuerier`, `Workspace`, `.CreateProvider`, `._NotificationTrigger`, `.CreateAgent`, `Deps`, `.Encrypt`, `.CreateTag`, `.CreateImplementation`, `dispatcherStore`, `TeamToken`, `Claims`, `.CreateSSHKey`, `.CreateTeam`, `runTriggerAPI`, `registryStub`, `M4 run logs and artifacts Implementation Plan`, `.CreateGlobalVariable`?**
  _High betweenness centrality (0.046) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.06534653465346535 - nodes in this community are weakly interconnected._
- **Why does `API` connect `API` to `WriteError`, `registryStub`, `.internalError`, `.projectGrantParent`, `Deps`, `net/http.Request`, `.atomicOperations`, `api/main.go`, `.versionInProvider`?**
  _High betweenness centrality (0.020) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.052929085303186026 - nodes in this community are weakly interconnected._
- **Why does `API` connect `net/http.ResponseWriter` to `api/main.go`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `Agent Workflows and Compatibility Docs` be split into smaller, more focused modules?**
  _Cohesion score 0.05989110707803993 - nodes in this community are weakly interconnected._