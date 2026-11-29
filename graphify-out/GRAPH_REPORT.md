# Graph Report - terrakube-go  (2026-11-29)

## Corpus Check
- 661 files · ~328,610 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 19 file(s) not represented in the graph (top: .graphql 10, (none) 5, .example 1)

## Summary
- 5681 nodes · 24422 edges · 294 communities (140 shown, 154 thin omitted)
- Extraction: 82% EXTRACTED · 18% INFERRED · 0% AMBIGUOUS · INFERRED: 4298 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `b54b7890`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- Agent Workflows and Compatibility Docs
- github.com/aminbenmansour/terrakube-go/internal/store.Project
- memStorage
- Core Database Schema
- run
- Handler
- newFixture
- New
- fakeQuerier
- store.Module
- Executor
- steps
- net/http/httptest.ResponseRecorder
- context.Context
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- Flags
- sqlc Generation Config
- models_gen.go
- Upstream Elide entities (GraphQL surface)
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- Webhook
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
- fakeStore
- net/http.Handler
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
- Version
- github.com/99designs/gqlgen/graphql.Marshaler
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
- NotificationTriggerConnection
- generated.go
- where_test.go
- Resolver
- vcs/vcs.go
- decodeJSON
- graphql/models.go
- auth/dex_test.go
- Deps
- Secret encryption at rest — design
- Cipher
- REST contract, captured from upstream
- pat.py
- store.Access
- stubQuerier
- .CreateTag
- .CreateImplementation
- environment
- cron.go
- NewSubscriptions
- newTestService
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
- WorkspaceTagConnection
- Dispatcher
- time.Time
- strPtr
- .Verify
- Parse
- store.Action
- .CreateProject
- ui.go
- .EnqueueJob
- JobConnection
- net/http.Request
- WebhookEvent
- CreateCollectionParams
- NewSubscriptions
- CreateItemParams
- stubQuerier
- New
- runTriggerAPI
- tarGzEntries
- webhook_test.go
- policyStub
- net/http.Handler
- notificationSendAPI
- Attr
- newService
- Metrics
- transientError
- io.Reader
- Threat model
- .cloneConfiguration
- .createVCS
- fakeStore
- TestModelColumnOrder
- RSQL filters in SQL — design
- Upstream UI GraphQL operations
- Workspace
- time.Time
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- ParsePage
- Repository
- NotificationConfigurationEdge
- TeamToken
- graphql/collections.go
- RelationshipID
- .updateWorkspaceRelationship
- cleanKey
- M4 run logs and artifacts Implementation Plan
- authzAPI
- Step
- auth.DexValidator
- log/slog.Logger
- io.ReadCloser
- clilogin/handler_test.go
- grantsAPI
- Review Focus
- Review Focus
- New
- discoveryStub
- .server
- Deps
- Review Focus
- Object
- .Query
- New
- validateEndpoint
- cancelRunStore
- newService
- Local
- .QueryRow
- Import and export
- Backend
- TestWebhookQueries
- assertSameDocumentShape
- ._Template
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
- `RBAC: permission resolution and `/access-token/v1` Implementation Plan` --references--> `Flags`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go
- `Task 3: Transparent store decorator` --references--> `fakeQuerier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/store_test.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (294 total, 154 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (32): WriteResource(), configurationVersionResource(), projectResource(), parseWorkspaceQuery(), activeRunStatus(), approvalGateStatus(), failedJobStatus(), parseRunID() (+24 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (66): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+58 more)

### Community 2 - "Agent Workflows and Compatibility Docs"
Cohesion: 0.06
Nodes (36): Compatibility Reviewer Subagent, Migration Reviewer Subagent, /compat Command, /generate Command, /pr Command, /smoke Command, /verify Command, Local Dev Stack (+28 more)

### Community 3 - "github.com/aminbenmansour/terrakube-go/internal/store.Project"
Cohesion: 0.13
Nodes (9): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromProjectAccess(), Access, fakeWorkspaceStore (+1 more)

### Community 4 - "memStorage"
Cohesion: 0.15
Nodes (5): failingBackend, newMemStorage(), logBackend, memObject, memStorage

### Community 5 - "Core Database Schema"
Cohesion: 0.06
Nodes (54): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, organization, organization_name_uq, project (+46 more)

### Community 7 - "run"
Cohesion: 0.04
Nodes (97): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, main(), run() (+89 more)

### Community 8 - "Handler"
Cohesion: 0.23
Nodes (7): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), Deps, Handler

### Community 9 - "newFixture"
Cohesion: 0.15
Nodes (23): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+15 more)

### Community 10 - "New"
Cohesion: 0.10
Nodes (25): globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID(), nonEmptyPtr() (+17 more)

### Community 11 - "fakeQuerier"
Cohesion: 0.07
Nodes (4): nestedStub, encryptedStore, fakeQuerier, Variable

### Community 12 - "store.Module"
Cohesion: 0.15
Nodes (6): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, CreateModuleVersionParams

### Community 13 - "Executor"
Cohesion: 0.07
Nodes (14): Executor, logSink, preparedWorkspace, isCancelledStatus(), isTerminalStatus(), isTransient(), parseAttempt(), stringPointer() (+6 more)

### Community 14 - "steps"
Cohesion: 0.06
Nodes (44): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, runs-on, services (+36 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.18
Nodes (22): decodeAtomicResults(), serveAtomic(), TestAtomicOperationCreatesAWorkspace(), TestAtomicOperationOnAnotherOrganizationsWorkspaceIsNotFound(), TestAtomicOperationRejectsAnUnsupportedOp(), TestAtomicOperationRequiresTheAtomicMediaType(), TestAtomicOperationUpdatesAWorkspace(), TestAtomicOperationWithNoOperationsReturnsNoResults() (+14 more)

### Community 16 - "context.Context"
Cohesion: 0.02
Nodes (14): collectionStub, globalVarStub, sshAgentStub, teamStub, templateStub, vcsStub, artifactStore, historyStub (+6 more)

### Community 17 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.07
Nodes (4): listQuery, stubLists, Task 3: Handler cutover, ListSpec

### Community 18 - "Flags"
Cohesion: 0.24
Nodes (21): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+13 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "models_gen.go"
Cohesion: 0.06
Nodes (13): AccessConnection, AccessEdge, ComplexityRoot, NotificationConfigurationConnection, OrganizationConnection, PageInfo, ProjectAccessConnection, ProjectAccessEdge (+5 more)

### Community 22 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.15
Nodes (12): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+4 more)

### Community 23 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.07
Nodes (11): captureJobs(), NewDispatcher(), strPtr(), Publisher, publishingStore, stubQuerier, Dispatcher, dispatcherStore (+3 more)

### Community 24 - "Webhook"
Cohesion: 0.07
Nodes (19): atomicOperation, webhookEventAttrs, webhookSyncRef, strValue(), atomicWorkspaceHref(), isAtomicRequest(), providerWarnings(), validRegistryIdentifier() (+11 more)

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
Nodes (88): actionFilter, agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup (+80 more)

### Community 31 - "Link"
Cohesion: 0.07
Nodes (44): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+36 more)

### Community 32 - "getJSON"
Cohesion: 0.20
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
Cohesion: 0.11
Nodes (9): notificationConfigurationResolver, organizationResolver, queryResolver, ResolverRoot, workspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom() (+1 more)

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
Cohesion: 0.08
Nodes (5): captureSteps(), fakeStore, CreateJobParams, CreateStepParams, stubStore

### Community 45 - "net/http.Handler"
Cohesion: 0.04
Nodes (69): NewAccessToken(), expectPermissions(), serveAccessToken(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+61 more)

### Community 46 - "deliver_test.go"
Cohesion: 0.11
Nodes (28): channelLabel(), networkCause(), NewDeliverer(), parseRetryAfter(), deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer() (+20 more)

### Community 47 - "reliabilityStore"
Cohesion: 0.09
Nodes (6): reliabilityStore, CreateHistoryParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History, UpdateStepStatusParams

### Community 48 - "CliAuthSession"
Cohesion: 0.16
Nodes (4): fakeStore, Store, CliAuthSession, CreateCliAuthSessionParams

### Community 49 - "Content"
Cohesion: 0.29
Nodes (3): CreateContentParams, UpdateContentStatusParams, Content

### Community 51 - "time.Duration"
Cohesion: 0.06
Nodes (15): waitFor(), captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), defaultRetryDelay(), TestCleanupStaleWorkspaces() (+7 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (157): pageMeta, serveTeamTokens(), TestTeamTokenCreatePassesTheRequestAndReturnsTheToken(), TestTeamTokenCreateRejectsNonMembersAndBadInput(), TestTeamTokenDeleteMapsErrors(), TestTeamTokenListIsAccepted(), TestTeamTokensAnswer503WithoutAService(), newActionStub() (+149 more)

### Community 53 - "Pat"
Cohesion: 0.14
Nodes (6): newFakeStore(), fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.67
Nodes (4): fail(), req(), executor-e2e.sh script, wait_for()

### Community 55 - "federatedStub"
Cohesion: 0.10
Nodes (7): federatedStub, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 59 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.05
Nodes (3): OrganizationEdge, ProjectEdge, WorkspaceEdge

### Community 61 - "Querier"
Cohesion: 0.03
Nodes (12): replay, FailStuckNotificationOutboxParams, FailStuckRunTriggerEventsParams, Querier, Queries, ReclaimStuckNotificationOutboxParams, ReclaimStuckRunTriggerEventsParams, RecordWebhookDeliveryParams (+4 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.03
Nodes (93): redactor, gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive() (+85 more)

### Community 67 - "workspaceStub"
Cohesion: 0.05
Nodes (11): workspaceStub, scopeIDs(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), demoOrganizations() (+3 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "Load"
Cohesion: 0.17
Nodes (20): Config, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envList(), Load() (+12 more)

### Community 70 - "stubQuerier"
Cohesion: 0.07
Nodes (4): jobStub, statusQuerier, stubQuerier, stubQuerier

### Community 71 - "collections.go"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 72 - ".CreateProvider"
Cohesion: 0.17
Nodes (3): CreateProviderParams, GetProviderByOrganizationAndNameParams, UpdateProviderParams

### Community 74 - "generated.go"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 75 - "where_test.go"
Cohesion: 0.19
Nodes (15): column(), predicate(), Field, likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode() (+7 more)

### Community 76 - "Resolver"
Cohesion: 0.14
Nodes (8): projectResolver, Resolver, subscriptionResolver, TestOwnerRule(), streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 77 - "vcs/vcs.go"
Cohesion: 0.20
Nodes (21): githubRoutes(), TestBranchesGitHub(), TestGitHubConnectionsWithoutAToken(), TestGroupsGitHub(), TestRepositoriesGitHub(), TestTestConnection(), TestGitLabConnectionWithoutAToken(), TestGitLabDiscovery() (+13 more)

### Community 78 - "decodeJSON"
Cohesion: 0.10
Nodes (36): federatedServe(), federatedTestStore(), TestFederatedClaimRoutes(), TestFederatedRoutes(), TestFederatedTokenIsRefused(), TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub() (+28 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.11
Nodes (13): Access, Job, JobStatusEvent, NotificationConfiguration, NotificationTrigger, Organization, Project, ProjectAccess (+5 more)

### Community 80 - "auth/dex_test.go"
Cohesion: 0.17
Nodes (20): jwksServer, dexFixture, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken(), TestDexValidatorAcceptsAValidToken() (+12 more)

### Community 81 - "Deps"
Cohesion: 0.08
Nodes (20): Deps, groupVerifier, PATService, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, Identity (+12 more)

### Community 82 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 83 - "Cipher"
Cohesion: 0.04
Nodes (60): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+52 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "store.Access"
Cohesion: 0.07
Nodes (6): AccessTokenStore, fakeAccessTokenStore, contains(), contains(), fakeOrganizationStore, OrganizationStore

### Community 89 - "stubQuerier"
Cohesion: 0.14
Nodes (24): missingOrganizationStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+16 more)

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
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 108 - "Claims"
Cohesion: 0.13
Nodes (16): Claims, Type, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI(), TestExtractToken() (+8 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "runTriggerAPI"
Cohesion: 0.11
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - "doJSON"
Cohesion: 0.26
Nodes (8): doJSON(), failed(), providerError(), providerMessage(), githubOwnerAndRepo(), Error, gitlab, WebhookSpec

### Community 128 - "Service"
Cohesion: 0.14
Nodes (12): Exchanger, Service, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+4 more)

### Community 135 - "Dispatcher"
Cohesion: 0.28
Nodes (8): strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt(), Dispatcher

### Community 137 - "time.Time"
Cohesion: 0.23
Nodes (7): startScheduler(), formatOldKeys(), logReport(), NewDispatcher(), NewDispatcher(), Dispatcher, JobQueue

### Community 140 - "strPtr"
Cohesion: 0.16
Nodes (15): sshTestAPI(), TestAgentsJSONAPI(), TestSSHKeysJSONAPI(), TestWorkspaceLinksAnSSHKeyOrAgent(), newTeamStub(), teamTestAPI(), TestTeamJSONAPI(), newTemplateStub() (+7 more)

### Community 141 - ".Verify"
Cohesion: 0.25
Nodes (3): stubDexVerifier, fakeVerifier, stubDexVerifier

### Community 142 - "Parse"
Cohesion: 0.12
Nodes (16): Parse(), dump(), TestParse(), TestParseRejects(), ptr(), seedWorkspaces(), TestListPageBetween(), TestListPageFilters() (+8 more)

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
Cohesion: 0.24
Nodes (6): fakeQueue, fakeQueue, JobQueue, JobQueue, stubJobQueue, stubQueue

### Community 150 - "net/http.Request"
Cohesion: 0.06
Nodes (13): API, New(), param(), parseList(), unknownCollection(), accessResource(), projectAccessResource(), writeInUseConflict() (+5 more)

### Community 154 - "NewSubscriptions"
Cohesion: 0.08
Nodes (31): Deps, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), TestIdentityRoundTripsThroughContext(), WithIdentity(), runAuthorizedQuery() (+23 more)

### Community 161 - "New"
Cohesion: 0.15
Nodes (15): compareStreamIDs(), isTerminal(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey(), TestCompareStreamIDs() (+7 more)

### Community 162 - "runTriggerAPI"
Cohesion: 0.24
Nodes (13): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+5 more)

### Community 164 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 165 - "webhook_test.go"
Cohesion: 0.36
Nodes (10): DeleteWebhook(), SyncWebhook(), newHookServer(), TestDeleteWebhookTreats404AsRemoved(), TestGitHubWebhookCreate(), TestGitHubWebhookUpdateAndDelete(), TestGitLabWebhookCreate(), TestGitLabWebhookDelete() (+2 more)

### Community 166 - "policyStub"
Cohesion: 0.04
Nodes (5): policyStub, PolicyAttachment, PolicyExemption, PolicySet, PolicySetParameter

### Community 167 - "net/http.Handler"
Cohesion: 0.08
Nodes (14): authorization, writeAccessTokenJSON(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail(), withAuthorization(), writePermissionDenied(), NewNotification() (+6 more)

### Community 168 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 169 - "Attr"
Cohesion: 0.43
Nodes (5): exists(), likePattern(), relate(), Attr, Kind

### Community 171 - "newService"
Cohesion: 0.21
Nodes (12): decodeSecret(), New(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken() (+4 more)

### Community 172 - "Metrics"
Cohesion: 0.10
Nodes (7): metricsSource, Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.17
Nodes (10): Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Our own checks, Reporting a vulnerability, Scope (+2 more)

### Community 183 - ".cloneConfiguration"
Cohesion: 0.22
Nodes (9): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), gitEnv(), gitSource(), isConfigurationTarball(), normalizeGitURL(), runGit() (+1 more)

### Community 184 - ".createVCS"
Cohesion: 0.39
Nodes (6): vcsAttrs, strPtr(), decodeVCSAttrs(), requiredVCSString(), validVCSEnum(), vcsEnumOrDefault()

### Community 190 - "fakeStore"
Cohesion: 0.14
Nodes (19): strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+11 more)

### Community 191 - "TestModelColumnOrder"
Cohesion: 0.25
Nodes (4): failingDB, collectStrings(), snakeCase(), TestModelColumnOrder()

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 197 - "Upstream UI GraphQL operations"
Cohesion: 0.17
Nodes (10): Connection shape, Entity and relationship surface, Filter expressions the UI generates, Other contracts observed, Sort strings, Upstream UI GraphQL operations, Measured route surface, Order that unblocks the most UI (+2 more)

### Community 201 - "time.Time"
Cohesion: 0.22
Nodes (12): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+4 more)

### Community 204 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 229 - "Repository"
Cohesion: 0.40
Nodes (4): optional(), githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 231 - "TeamToken"
Cohesion: 0.17
Nodes (5): CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore, Store

### Community 235 - "graphql/collections.go"
Cohesion: 0.10
Nodes (20): collectionSpec, DB, listArgs, page, accessEdges(), afterString(), jobEdges(), loadPage() (+12 more)

### Community 248 - "RelationshipID"
Cohesion: 0.29
Nodes (5): nestedDocument, RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 251 - "cleanKey"
Cohesion: 0.27
Nodes (6): cleanKey(), pathClean(), TestCleanKey(), isS3NotFound(), NewS3(), S3

### Community 252 - "M4 run logs and artifacts Implementation Plan"
Cohesion: 0.14
Nodes (9): Validator, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, Layout (+1 more)

### Community 254 - "authzAPI"
Cohesion: 0.33
Nodes (10): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), strPtr(), TestResolveOrganization() (+2 more)

### Community 256 - "auth.DexValidator"
Cohesion: 0.13
Nodes (6): Dex, fakeDex, contains(), decodeJWKPart(), rsaPublicKey(), stringSlice()

### Community 257 - "log/slog.Logger"
Cohesion: 0.19
Nodes (13): isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+5 more)

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 261 - "grantsAPI"
Cohesion: 0.31
Nodes (10): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName(), TestWorkspaceAccessCreateWithoutNameConflicts() (+2 more)

### Community 262 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 270 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 271 - "New"
Cohesion: 0.49
Nodes (11): New(), githubSignature(), newStubStore(), post(), TestBranchAndPathMustMatchTheTrigger(), TestGitHubBadOrMissingSignatureIsRejected(), TestGitHubPushStartsRun(), TestGitLabPushRequiresTheToken() (+3 more)

### Community 273 - ".server"
Cohesion: 0.33
Nodes (7): fakeHooks, TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook(), TestWebhookEventTemplateOutsideOrganizationIsRejected(), webhookWriteStub()

### Community 275 - "Deps"
Cohesion: 0.29
Nodes (3): Deps, fakeLocker, JobLocker

### Community 276 - "Review Focus"
Cohesion: 0.29
Nodes (6): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 3: `/access-token/v1` permission endpoints, Task 4: Record the contract

### Community 278 - ".Query"
Cohesion: 0.04
Nodes (11): CreateReferenceParams, CountJobsByStatusRow, CreateArchiveParams, DBTX, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListSSHKeySecretsRow (+3 more)

### Community 279 - "New"
Cohesion: 0.21
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 280 - "validateEndpoint"
Cohesion: 0.33
Nodes (5): disallowedDestination(), blockedAddress(), TestBlockedAddressRanges(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint()

### Community 282 - "newService"
Cohesion: 0.21
Nodes (14): decodeSecret(), New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 285 - ".QueryRow"
Cohesion: 0.03
Nodes (4): ApproveJobParams, SetJobOverrideSourceParams, UpdateJobPlanChangesParams, UpdateOrganizationParams

### Community 286 - "Import and export"
Cohesion: 0.40
Nodes (4): Export, Import, Import and export, Limitations

### Community 287 - "Backend"
Cohesion: 0.40
Nodes (4): Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, Backend

### Community 290 - "assertSameDocumentShape"
Cohesion: 1.00
Nodes (3): assertSameDocumentShape(), assertSameResourceShape(), sortedKeys()

## Knowledge Gaps
- **11 isolated node(s):** `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG`, `TF_LOG_PATH` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 611 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **154 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `net/http.ResponseWriter`, `WriteError`, `net/http.Handler`, `store.Module`, `net/http.Handler`, `Deps`, `api/main.go`, `Webhook`, `.updateWorkspaceRelationship`, `.createVCS`, `Link`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.07216494845360824 - nodes in this community are weakly interconnected._
- **Why does `Querier` connect `Querier` to `net/http.ResponseWriter`, `log/slog.Logger`, `run`, `Dispatcher`, `time.Time`, `New`, `fakeQuerier`, `store.Module`, `store.Action`, `context.Context`, `Module`, `.CreateProject`, `.UpdateModuleVersion`, `.Query`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `CreateCollectionParams`, `WebhookEvent`, `.QueryRow`, `api/main.go`, `stubQuerier`, `CreateItemParams`, `TestWebhookQueries`, `.CreateNotificationConfiguration`, `policyStub`, `notificationSendAPI`, `Metrics`, `net/http.Handler`, `fakeStore`, `reliabilityStore`, `CliAuthSession`, `Content`, `.CreateVCS`, `testing.T`, `Pat`, `federatedStub`, `Version`, `fakeStore`, `tagStub`, `IssueCliAuthCodeParams`, `.marshalOBoolean2bool`, `NewLayout`, `workspaceStub`, `stubQuerier`, `Workspace`, `.CreateProvider`, `Deps`, `Cipher`, `.CreateTag`, `.CreateImplementation`, `TeamToken`, `Claims`, `.CreateSSHKey`, `.CreateTeam`, `runTriggerAPI`, `registryStub`, `M4 run logs and artifacts Implementation Plan`, `.CreateGlobalVariable`, `Step`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.05440771349862259 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `net/http.Request` to `net/http.ResponseWriter`, `WriteError`, `run`, `strPtr`, `.server`, `Webhook`, `NewSubscriptions`, `api/main.go`, `Link`, `runTriggerAPI`, `net/http.Handler`, `notificationSendAPI`, `net/http.Handler`, `testing.T`, `.createVCS`, `NewLayout`, `decodeJSON`, `Deps`, `runTriggerAPI`, `.updateWorkspaceRelationship`, `authzAPI`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `Agent Workflows and Compatibility Docs` be split into smaller, more focused modules?**
  _Cohesion score 0.05989110707803993 - nodes in this community are weakly interconnected._