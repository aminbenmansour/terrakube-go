# Graph Report - terrakube-go  (2026-11-29)

## Corpus Check
- 654 files · ~322,506 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 19 file(s) not represented in the graph (top: .graphql 10, (none) 5, .example 1)

## Summary
- 5591 nodes · 23966 edges · 351 communities (143 shown, 208 thin omitted)
- Extraction: 82% EXTRACTED · 18% INFERRED · 0% AMBIGUOUS · INFERRED: 4267 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `72a52551`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- Agent Workflows and Compatibility Docs
- ._Project
- .Delete
- Core Database Schema
- registryStub
- run
- Handler
- newFixture
- New
- fakeQuerier
- PolicyExemption
- Executor
- steps
- context.Context
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- rbac.go
- tfe_test.go
- sqlc Generation Config
- github.com/vektah/gqlparser/v2/ast.SelectionSet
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
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- ResolveOrganization
- reliabilityStore
- CliAuthSession
- Content
- Go Module Definition
- time.Duration
- testing.T
- Pat
- executor-e2e.sh
- federatedStub
- .Exec
- github.com/99designs/gqlgen/graphql.Marshaler
- tagStub
- dex-config.yaml
- NewLayout
- Workspace
- models
- Load
- stubQuerier
- collections.go
- dispatcherWith
- Organization
- generated.go
- where_test.go
- streamEvents
- vcs/vcs.go
- decodeJSON
- graphql/models.go
- auth/dex_test.go
- Deps
- Secret encryption at rest — design
- Cipher
- REST contract, captured from upstream
- pat.py
- stubQuerier
- Job
- startScheduler
- Querier
- environment
- cron.go
- NewSubscriptions
- newTestService
- executionContext
- Claims
- ui-rest-inventory.sh
- ui-smoke.sh
- runTriggerAPI
- ModuleVersion
- capture.sh
- 0008_action.sql
- Queries
- Service
- compare.sh
- start.sh
- WorkspaceTagConnection
- .EnqueueJob
- time.Time
- strPtr
- Identity
- Parse
- store.Action
- Module
- newTestAPI
- ui.go
- collectionStub
- addDestination
- net/http.Request
- WebhookEvent
- NewSubscriptions
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- stubQuerier
- New
- runTriggerAPI
- tarGzEntries
- webhook_test.go
- PolicySetParameter
- net/http.Handler
- notificationSendAPI
- listQuery
- Review Focus
- Metrics
- transientError
- Threat model
- .cloneConfiguration
- auth.DexValidator
- fakeStore
- Resolver
- RSQL filters in SQL — design
- Upstream UI GraphQL operations
- Workspace
- ValidateActiveStep
- OrganizationConnection
- PolicySet
- Repository
- Variable
- TeamToken
- PolicyAttachment
- store.ProjectAccess
- page
- .Query
- CreateCollectionParams
- .UpdateItem
- RelationshipID
- .CreateTag
- Layout
- M4 run logs and artifacts Implementation Plan
- auth.DexValidator
- log/slog.Logger
- store.Access
- clilogin/handler_test.go
- grantsAPI
- History
- templateStub
- New
- discoveryStub
- vcsDiscoveryAPI
- workspaceQuery
- WorkspaceRunTrigger
- .CreateArchive
- New
- logSink
- cancelRunStore
- newService
- Dispatcher
- .CreateProject
- store.Job
- Secret key rotation — design
- stubStore
- .CreateOrganization
- Review Focus
- TemplateConnection
- io.Reader
- Object
- NotificationTriggerEdge
- .ListTeamsByOrganizationAndNames
- vcsStub
- github_test.go
- policyStub
- Project
- cleanKey
- queryResolver
- authzAPI
- io.ReadCloser
- Review Focus
- teamStub
- ui_test.go
- artifactStore
- .ListVariableSecrets
- IssueCliAuthCodeParams
- .SetCliAuthSessionIdentity
- .CreateModule
- RunTriggerEvent
- FailStuckRunTriggerEventsParams
- .ReclaimStuckRunTriggerEvents
- .ListNotificationSecretsAfter
- .ListSSHKeySecretsAfter
- .ListVariableSecretsAfter
- .ListVCSSecretsAfter
- .RecordWebhookDelivery
- historyStub
- variableStore
- .ListNotificationSecrets
- .SetGlobalVariableSecret
- .SetNotificationSecret
- .SetSSHKeySecret
- .SetVariableSecret
- .SetVCSSecrets

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 329 edges
3. `API` - 316 edges
4. `Queries` - 315 edges
5. `New()` - 238 edges
6. `WriteError()` - 192 edges
7. `stubQuerier` - 171 edges
8. `param()` - 114 edges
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
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (351 total, 208 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (27): WriteResource(), configurationVersionResource(), projectResource(), parseWorkspaceQuery(), activeRunStatus(), approvalGateStatus(), failedJobStatus(), parseRunID() (+19 more)

### Community 1 - "WriteError"
Cohesion: 0.06
Nodes (65): actionAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, policySetAttrs, policySetParameterAttrs, providerAttrs (+57 more)

### Community 2 - "Agent Workflows and Compatibility Docs"
Cohesion: 0.06
Nodes (36): Compatibility Reviewer Subagent, Migration Reviewer Subagent, /compat Command, /generate Command, /pr Command, /smoke Command, /verify Command, Local Dev Stack (+28 more)

### Community 5 - "Core Database Schema"
Cohesion: 0.06
Nodes (54): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, organization, organization_name_uq, project (+46 more)

### Community 7 - "run"
Cohesion: 0.05
Nodes (69): main(), run(), main(), run(), main(), run(), formatOldKeys(), logReport() (+61 more)

### Community 8 - "Handler"
Cohesion: 0.21
Nodes (7): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), sharedIDsContain(), Handler

### Community 9 - "newFixture"
Cohesion: 0.14
Nodes (24): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+16 more)

### Community 10 - "New"
Cohesion: 0.10
Nodes (25): globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID(), nonEmptyPtr() (+17 more)

### Community 13 - "Executor"
Cohesion: 0.08
Nodes (13): Executor, preparedWorkspace, isCancelledStatus(), isTerminalStatus(), isTransient(), parseAttempt(), stringPointer(), TestBinarySelection() (+5 more)

### Community 14 - "steps"
Cohesion: 0.06
Nodes (44): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, runs-on, services (+36 more)

### Community 17 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.13
Nodes (3): listQuery, stubLists, Task 3: Handler cutover

### Community 18 - "rbac.go"
Cohesion: 0.26
Nodes (22): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+14 more)

### Community 19 - "tfe_test.go"
Cohesion: 0.09
Nodes (39): TestContractDiscoveryAndPing(), Discovery(), capabilitySecret(), extractLogReadURL(), newTestAPI(), newTestAPIWithQueue(), newTestAPIWithStorage(), stringPtr() (+31 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "github.com/vektah/gqlparser/v2/ast.SelectionSet"
Cohesion: 0.04
Nodes (14): AccessConnection, AccessEdge, ComplexityRoot, JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, NotificationTriggerConnection (+6 more)

### Community 22 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.15
Nodes (12): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+4 more)

### Community 23 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.27
Nodes (4): NewDispatcher(), strPtr(), Dispatcher, NotificationOutbox

### Community 24 - "Webhook"
Cohesion: 0.08
Nodes (21): atomicOperation, federatedAttrs, webhookEventAttrs, webhookSyncRef, strPtr(), strValue(), federatedNotBlank(), federatedRequired() (+13 more)

### Community 25 - "payload_test.go"
Cohesion: 0.07
Nodes (51): channelLabel(), networkCause(), NewDeliverer(), parseRetryAfter(), deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer() (+43 more)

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
Nodes (91): actionFilter, agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup (+83 more)

### Community 31 - "Link"
Cohesion: 0.07
Nodes (43): actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), globalVarResource(), accessResource(), jobResource() (+35 more)

### Community 32 - "getJSON"
Cohesion: 0.15
Nodes (11): doJSON(), getJSON(), githubOwnerAndRepo(), Branch, BranchPage, github, gitlab, Group (+3 more)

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
Cohesion: 0.19
Nodes (4): notificationConfigurationResolver, organizationResolver, idsFrom(), workspaceEdges()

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
Cohesion: 0.09
Nodes (4): fakeStore, CreateJobParams, DeleteWebhookDeliveryParams, stubStore

### Community 45 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.13
Nodes (5): dispatcherStore, FailStuckNotificationOutboxParams, ReclaimStuckNotificationOutboxParams, RecordNotificationOutboxParams, WebhookDelivery

### Community 46 - "ResolveOrganization"
Cohesion: 0.22
Nodes (9): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveOrganization(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, OrganizationStore (+1 more)

### Community 47 - "reliabilityStore"
Cohesion: 0.16
Nodes (3): reliabilityStore, CreateHistoryParams, UpdateStepStatusParams

### Community 48 - "CliAuthSession"
Cohesion: 0.18
Nodes (4): fakeStore, Store, CliAuthSession, CreateCliAuthSessionParams

### Community 49 - "Content"
Cohesion: 0.23
Nodes (3): CreateContentParams, UpdateContentStatusParams, Content

### Community 51 - "time.Duration"
Cohesion: 0.07
Nodes (10): captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces() (+2 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (130): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+122 more)

### Community 53 - "Pat"
Cohesion: 0.14
Nodes (6): newFakeStore(), fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.67
Nodes (4): fail(), req(), executor-e2e.sh script, wait_for()

### Community 55 - "federatedStub"
Cohesion: 0.10
Nodes (7): federatedStub, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.05
Nodes (72): fakeLocker, gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive() (+64 more)

### Community 67 - "Workspace"
Cohesion: 0.15
Nodes (4): AccessTokenStore, workspaceStub, Agent, Workspace

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "Load"
Cohesion: 0.14
Nodes (22): Config, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envList(), Load() (+14 more)

### Community 70 - "stubQuerier"
Cohesion: 0.07
Nodes (4): jobStub, statusQuerier, stubQuerier, stubQuerier

### Community 71 - "collections.go"
Cohesion: 0.14
Nodes (14): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), likePattern(), And (+6 more)

### Community 72 - "dispatcherWith"
Cohesion: 0.36
Nodes (8): dispatcherWith(), newDispatcherFixture(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRetriesTransientFailures(), TestDispatcherSendsAndRecordsSuccess(), TestDispatcherSkipsSupersededJobStatus()

### Community 73 - "Organization"
Cohesion: 0.16
Nodes (3): scopeIDs(), demoOrganizations(), Organization

### Community 74 - "generated.go"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 75 - "where_test.go"
Cohesion: 0.24
Nodes (13): TestOrderByRendersSQL(), TestParseSort(), TestParseSortRejectsUnknownField(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+5 more)

### Community 76 - "streamEvents"
Cohesion: 0.14
Nodes (7): projectResolver, ResolverRoot, subscriptionResolver, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 77 - "vcs/vcs.go"
Cohesion: 0.20
Nodes (19): TestGitHubConnectionsWithoutAToken(), TestGitLabConnectionWithoutAToken(), TestGitLabDiscovery(), TestProviderForRefusesALoopbackAPIURL(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), baseURL(), Branches() (+11 more)

### Community 78 - "decodeJSON"
Cohesion: 0.07
Nodes (53): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+45 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.11
Nodes (13): Access, Job, JobStatusEvent, NotificationConfiguration, NotificationTrigger, Organization, Project, ProjectAccess (+5 more)

### Community 80 - "auth/dex_test.go"
Cohesion: 0.30
Nodes (14): jwksServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken(), TestDexValidatorAcceptsAValidToken(), TestDexValidatorAudienceValidationIsOptIn() (+6 more)

### Community 81 - "Deps"
Cohesion: 0.15
Nodes (10): Deps, PATService, stubPATService, stubTeamTokens, TeamTokenService, stringPtr(), timePtr(), timePtr() (+2 more)

### Community 82 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 83 - "Cipher"
Cohesion: 0.22
Nodes (20): Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+12 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 89 - "stubQuerier"
Cohesion: 0.13
Nodes (27): missingOrganizationStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 91 - "Job"
Cohesion: 0.11
Nodes (4): ApproveJobParams, GetJobByWorkspaceAndTriggerParams, SetJobOverrideSourceParams, UpdateJobPlanChangesParams

### Community 92 - "startScheduler"
Cohesion: 0.25
Nodes (4): metricsSource, startScheduler(), waitFor(), CountJobsByStatusRow

### Community 94 - "Querier"
Cohesion: 0.10
Nodes (3): replay, ListSSHKeySecretsRow, Querier

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 100 - "NewSubscriptions"
Cohesion: 0.29
Nodes (4): EventSource, fakeEvents, Event, Bus

### Community 101 - "newTestService"
Cohesion: 0.15
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 108 - "Claims"
Cohesion: 0.13
Nodes (14): Claims, Type, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI(), TestExtractToken() (+6 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "runTriggerAPI"
Cohesion: 0.17
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 121 - "ModuleVersion"
Cohesion: 0.14
Nodes (8): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), isUniqueViolation(), CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 128 - "Service"
Cohesion: 0.15
Nodes (11): Service, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value(), NewService() (+3 more)

### Community 135 - ".EnqueueJob"
Cohesion: 0.22
Nodes (7): NewDispatcher(), fakeQueue, JobQueue, fakeQueue, JobQueue, stubJobQueue, stubQueue

### Community 137 - "time.Time"
Cohesion: 0.11
Nodes (20): policyExemptionAttrs, bucket, limiter, key(), newLimiter(), RateLimit(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets() (+12 more)

### Community 140 - "strPtr"
Cohesion: 0.19
Nodes (13): sshTestAPI(), TestAgentsJSONAPI(), TestSSHKeysJSONAPI(), TestWorkspaceLinksAnSSHKeyOrAgent(), newTeamStub(), TestTeamJSONAPI(), newTemplateStub(), TestTemplateJSONAPI() (+5 more)

### Community 141 - "Identity"
Cohesion: 0.09
Nodes (15): groupVerifier, stubDexVerifier, stubIdentityVerifier, fakeVerifier, Identity, fakeIssuer, groupVerifier, stubDexVerifier (+7 more)

### Community 142 - "Parse"
Cohesion: 0.09
Nodes (22): Parse(), dump(), TestParse(), TestParseRejects(), exists(), likePattern(), relate(), ptr() (+14 more)

### Community 143 - "store.Action"
Cohesion: 0.15
Nodes (3): actionStub, CreateActionParams, UpdateActionParams

### Community 144 - "Module"
Cohesion: 0.16
Nodes (4): refreshStore, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 145 - "newTestAPI"
Cohesion: 0.05
Nodes (52): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+44 more)

### Community 146 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 147 - "collectionStub"
Cohesion: 0.12
Nodes (3): collectionStub, CreateItemParams, CreateReferenceParams

### Community 149 - "addDestination"
Cohesion: 0.37
Nodes (15): strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+7 more)

### Community 150 - "net/http.Request"
Cohesion: 0.07
Nodes (16): API, notificationConfigurationAttrs, New(), param(), parseList(), unknownCollection(), federatedClaimResource(), federatedResource() (+8 more)

### Community 154 - "NewSubscriptions"
Cohesion: 0.08
Nodes (33): Deps, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), TestIdentityRoundTripsThroughContext(), WithIdentity(), TestDexTokenIsAcceptedOnGraphQL() (+25 more)

### Community 161 - "New"
Cohesion: 0.15
Nodes (15): compareStreamIDs(), isTerminal(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey(), TestCompareStreamIDs() (+7 more)

### Community 162 - "runTriggerAPI"
Cohesion: 0.16
Nodes (22): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+14 more)

### Community 164 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 165 - "webhook_test.go"
Cohesion: 0.36
Nodes (10): DeleteWebhook(), SyncWebhook(), newHookServer(), TestDeleteWebhookTreats404AsRemoved(), TestGitHubWebhookCreate(), TestGitHubWebhookUpdateAndDelete(), TestGitLabWebhookCreate(), TestGitLabWebhookDelete() (+2 more)

### Community 167 - "net/http.Handler"
Cohesion: 0.06
Nodes (27): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom() (+19 more)

### Community 168 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 169 - "listQuery"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 171 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 172 - "Metrics"
Cohesion: 0.11
Nodes (6): Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.17
Nodes (10): Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Our own checks, Reporting a vulnerability, Scope (+2 more)

### Community 183 - ".cloneConfiguration"
Cohesion: 0.22
Nodes (9): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), gitEnv(), gitSource(), isConfigurationTarball(), normalizeGitURL(), runGit() (+1 more)

### Community 184 - "auth.DexValidator"
Cohesion: 0.21
Nodes (3): Dex, Exchanger, fakeDex

### Community 190 - "fakeStore"
Cohesion: 0.17
Nodes (4): captureSteps(), fakeStore, CreateStepParams, RecordRunTriggerEventParams

### Community 191 - "Resolver"
Cohesion: 0.15
Nodes (6): DB, failingDB, Resolver, TestOwnerRule(), loadPage(), collectStrings()

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 197 - "Upstream UI GraphQL operations"
Cohesion: 0.17
Nodes (10): Connection shape, Entity and relationship surface, Filter expressions the UI generates, Other contracts observed, Sort strings, Upstream UI GraphQL operations, Measured route surface, Order that unblocks the most UI (+2 more)

### Community 201 - "ValidateActiveStep"
Cohesion: 0.18
Nodes (3): isActiveStepStatus(), ValidateActiveStep(), GetStepByJobAndNumberParams

### Community 229 - "Repository"
Cohesion: 0.40
Nodes (4): optional(), githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 231 - "TeamToken"
Cohesion: 0.16
Nodes (6): contains(), CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore, Store

### Community 235 - "page"
Cohesion: 0.13
Nodes (9): page, workspaceResolver, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), templateEdges() (+1 more)

### Community 236 - ".Query"
Cohesion: 0.08
Nodes (3): ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow

### Community 248 - "RelationshipID"
Cohesion: 0.29
Nodes (5): nestedDocument, RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 251 - "Layout"
Cohesion: 0.21
Nodes (8): Validator, Deps, JobLocker, Backend, Layout, Deps, Deps, Deps

### Community 252 - "M4 run logs and artifacts Implementation Plan"
Cohesion: 0.18
Nodes (9): Storage, Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors (+1 more)

### Community 256 - "auth.DexValidator"
Cohesion: 0.24
Nodes (5): contains(), decodeJWKPart(), rsaPublicKey(), stringSlice(), mutableQuerier

### Community 257 - "log/slog.Logger"
Cohesion: 0.21
Nodes (12): NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+4 more)

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 261 - "grantsAPI"
Cohesion: 0.31
Nodes (10): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName(), TestWorkspaceAccessCreateWithoutNameConflicts() (+2 more)

### Community 262 - "History"
Cohesion: 0.19
Nodes (3): GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History

### Community 270 - "templateStub"
Cohesion: 0.17
Nodes (3): templateStub, CreateTemplateParams, UpdateTemplateParams

### Community 271 - "New"
Cohesion: 0.42
Nodes (12): TestWebhookQueries(), New(), githubSignature(), newStubStore(), post(), TestBranchAndPathMustMatchTheTrigger(), TestGitHubBadOrMissingSignatureIsRejected(), TestGitHubPushStartsRun() (+4 more)

### Community 273 - "vcsDiscoveryAPI"
Cohesion: 0.11
Nodes (21): fakeHooks, dexFixture, decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGroups(), TestVCSDiscoveryRejectsBadRequests(), TestVCSDiscoveryRepositoriesAndBranches() (+13 more)

### Community 274 - "workspaceQuery"
Cohesion: 0.40
Nodes (3): matchesTagFilters(), tagFilter, workspaceQuery

### Community 279 - "New"
Cohesion: 0.21
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 280 - "logSink"
Cohesion: 0.18
Nodes (7): logSink, redactor, TestLogSinkRedactsSecrets(), TestNilRedactorIsSafe(), TestRedactorPrefersLongestValue(), TestRedactorReplacesSensitiveValues(), newRedactor()

### Community 281 - "cancelRunStore"
Cohesion: 0.15
Nodes (3): cancelRunStore, UpdateJobOutputParams, UpdateStepOutputParams

### Community 282 - "newService"
Cohesion: 0.21
Nodes (14): decodeSecret(), New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 284 - "Dispatcher"
Cohesion: 0.25
Nodes (10): NewDispatcher(), strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt() (+2 more)

### Community 285 - ".CreateProject"
Cohesion: 0.20
Nodes (3): CreateProjectParams, GetProjectByNameParams, UpdateProjectParams

### Community 287 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 288 - "stubStore"
Cohesion: 0.18
Nodes (3): GetArchiveRow, UpdateHistoryOutputParams, stubStore

### Community 290 - "Review Focus"
Cohesion: 0.18
Nodes (12): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+4 more)

### Community 301 - "github_test.go"
Cohesion: 0.35
Nodes (10): githubRoutes(), TestBranchesGitHub(), TestGroupsGitHub(), TestRepositoriesGitHub(), TestTestConnection(), gitlabRoutes(), newFakeProvider(), requireBearer() (+2 more)

### Community 304 - "Project"
Cohesion: 0.20
Nodes (6): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), Project

### Community 307 - "cleanKey"
Cohesion: 0.24
Nodes (7): cleanKey(), pathClean(), TestCleanKey(), isS3NotFound(), NewS3(), New(), S3

### Community 308 - "queryResolver"
Cohesion: 0.27
Nodes (4): queryResolver, organizationScope(), TestOrganizationScope(), projectEdges()

### Community 309 - "authzAPI"
Cohesion: 0.33
Nodes (10): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), strPtr(), TestResolveOrganization() (+2 more)

### Community 312 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 315 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

## Knowledge Gaps
- **11 isolated node(s):** `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG`, `TF_LOG_PATH` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 598 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **208 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `WriteError`, `net/http.Handler`, `Deps`, `Webhook`, `ModuleVersion`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.049) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.06903965599617773 - nodes in this community are weakly interconnected._
- **Why does `Querier` connect `Querier` to `registryStub`, `run`, `New`, `fakeQuerier`, `PolicyExemption`, `context.Context`, `tfe_test.go`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `api/main.go`, `fakeStore`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `reliabilityStore`, `CliAuthSession`, `Content`, `testing.T`, `Pat`, `federatedStub`, `.Exec`, `tagStub`, `NewLayout`, `Workspace`, `stubQuerier`, `Deps`, `Job`, `startScheduler`, `runTriggerAPI`, `ModuleVersion`, `Queries`, `.EnqueueJob`, `time.Time`, `store.Action`, `Module`, `newTestAPI`, `collectionStub`, `WebhookEvent`, `stubQuerier`, `.CreateNotificationConfiguration`, `PolicySetParameter`, `notificationSendAPI`, `Reference`, `._NotificationTrigger`, `fakeStore`, `Workspace`, `ValidateActiveStep`, `PolicySet`, `Variable`, `TeamToken`, `PolicyAttachment`, `store.ProjectAccess`, `.Query`, `CreateCollectionParams`, `store.Provider`, `.UpdateItem`, `.CreateSSHKey`, `.CreateTeam`, `.CreateVCS`, `.CreateTag`, `Layout`, `.CreateGlobalVariable`, `.QueryRow`, `log/slog.Logger`, `store.Access`, `History`, `templateStub`, `WorkspaceRunTrigger`, `.UpdateWebhook`, `.CreateArchive`, `cancelRunStore`, `Dispatcher`, `.CreateProject`, `stubStore`, `.CreateOrganization`, `Review Focus`, `store.Implementation`, `.CreateAccess`, `.CreateProjectAccess`, `policyStub`, `.CreateAgent`, `.ListNotificationDeliveriesByWorkspace`, `.ListVariableSecrets`, `.CreateWebhook`, `IssueCliAuthCodeParams`, `.SetCliAuthSessionIdentity`, `.AddNotificationConfigurationTemplate`, `.CreateModule`, `.ClaimCliAuthCode`, `.CountEnabledRunTriggersBySource`, `.NotificationOutboxExistsForWorkspace`, `RunTriggerEvent`, `FailStuckRunTriggerEventsParams`, `.ReclaimStuckRunTriggerEvents`, `.ListNotificationSecretsAfter`, `.ListSSHKeySecretsAfter`, `.ListVariableSecretsAfter`, `.ListVCSSecretsAfter`, `.RecordWebhookDelivery`, `.ListNotificationSecrets`, `.SetGlobalVariableSecret`, `.SetNotificationSecret`, `.SetSSHKeySecret`, `.SetVariableSecret`, `.SetVCSSecrets`, `.DeleteArchive`, `.DeleteItem`, `.DeleteWebhook`, `.DeleteWorkspaceTag`, `.PruneWebhookDeliveries`, `.SoftDeleteWorkspace`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.055405212932630676 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `net/http.Request` to `WriteError`, `runTriggerAPI`, `NewLayout`, `net/http.Handler`, `notificationSendAPI`, `strPtr`, `Deps`, `newTestAPI`, `vcsDiscoveryAPI`, `testing.T`, `authzAPI`, `Webhook`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Should `Agent Workflows and Compatibility Docs` be split into smaller, more focused modules?**
  _Cohesion score 0.05989110707803993 - nodes in this community are weakly interconnected._