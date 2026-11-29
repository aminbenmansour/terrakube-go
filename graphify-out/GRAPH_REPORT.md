# Graph Report - terrakube-go  (2026-11-29)

## Corpus Check
- 684 files · ~336,352 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 22 file(s) not represented in the graph (top: .graphql 10, (none) 5, .example 1)

## Summary
- 5985 nodes · 25227 edges · 345 communities (173 shown, 172 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 4250 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `d8a830ea`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- Agent Workflows and Compatibility Docs
- ResolveOrganization
- io.Reader
- 0001_core.sql
- NewCipher
- Handler
- newFixture
- New
- encryptedStore
- Executor
- jobs
- net/http/httptest.ResponseRecorder
- context.Context
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- Flags
- Module
- sqlc Generation Config
- models_gen.go
- Upstream Elide entities (GraphQL surface)
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- Workspace
- deliver_test.go
- Local Dev Services Script
- Compose Build Configuration
- Compose Environment Settings
- Postgres Compose Service
- api/main.go
- Link
- newWorkspaceStub
- OpenTofu State Conformance
- Compose Project Definition
- Compose Healthchecks
- Compose Service Dependencies
- generated.go
- Redis Compose Service
- M4 run logs and artifacts — design
- Management API Smoke Test
- TFE API Smoke Test
- State Backend Smoke Test
- Schedule
- newRegistryStub
- needsEncryption
- History
- CliAuthSession
- graphql/collections.go
- Go Module Definition
- time.Duration
- testing.T
- Pat
- executor-e2e.sh
- federatedStub
- stubQuerier
- Queries
- Version
- tagStub
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- Load
- stubQuerier
- parser
- ._NotificationConfiguration
- WorkspaceRunTrigger
- testDeps
- where_test.go
- organization
- vcs/vcs.go
- .CreateProvider
- graphql/models.go
- Workspace
- Deps
- Secret encryption at rest — design
- .Encrypt
- REST contract, captured from upstream
- pat.py
- .refreshModule
- upstreamCapture
- jsonapi.ResourceIdentifier
- AccessConnection
- .CreateImplementation
- environment
- cron.go
- NewSubscriptions
- newTestService
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- github.com/aminbenmansour/terrakube-go/internal/store.Step
- ui-rest-inventory.sh
- ui-smoke.sh
- Deps
- NotificationTriggerConnection
- capture.sh
- 0008_action.sql
- strPtr
- Service
- compare.sh
- start.sh
- job
- Dispatcher
- time.Time
- .listVCSRepositories
- steps
- Parse
- Variable
- TestSetupExportsOneTraceAcrossAQueueHop
- grantsAPI
- .EnqueueJob
- github_test.go
- API
- WebhookEvent
- 0005_graphql_entities.sql
- 0029_provider_module.sql
- dispatcherWith
- stubQuerier
- 0030_policy.sql
- runTriggerAPI
- Deps
- registryStub
- webhook_test.go
- policyStub
- .internalError
- notificationSendAPI
- .server
- newService
- Metrics
- transientError
- Review Focus
- sort.go
- Threat model
- .cloneConfiguration
- workspaceQuery
- .CreateArchive
- Service
- RSQL filters in SQL — design
- Upstream UI GraphQL operations
- Workspace
- 0009_collection.sql
- .PublishCapped
- Secret key rotation — design
- Repository
- newRedactor
- TeamToken
- ParseRSQL
- workspace_run_trigger
- webhook
- notification_outbox
- .SetCliAuthSessionIdentity
- Backend
- Observability
- .build
- OrganizationConnection
- auth.DexValidator
- run
- ParsePage
- .SoftDeletePat
- clilogin/handler_test.go
- Review Focus
- .SoftDeleteTeamToken
- 0016_cli_auth_session.sql
- New
- 0031_federated.sql
- newJWKSServer
- steps
- store.Team
- getJSON
- with
- .Query
- New
- newService
- Backend
- content
- Kubernetes
- store.Querier
- schedule
- image
- github.com/99designs/gqlgen/graphql.Marshaler
- postgres
- 0028_team_token.sql
- Node
- integration
- executor-e2e
- ui_test.go
- fakeStore
- .SetGlobalVariableSecret
- 0015_pat.sql
- .QueryRow
- api
- ingress
- authzAPI
- Chart.yaml
- values.yaml
- storage
- redis
- env
- .Decrypt
- minio
- Review Focus
- executor
- postgres
- registry
- discoveryStub
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `API` - 320 edges
3. `Queries` - 317 edges
4. `New()` - 237 edges
5. `WriteError()` - 192 edges
6. `stubQuerier` - 169 edges
7. `param()` - 117 edges
8. `ParseFieldsets()` - 110 edges
9. `WriteResource()` - 86 edges
10. `API` - 67 edges

## Surprising Connections (you probably didn't know these)
- `Where we stand` --references--> `provider`  [INFERRED]
  docs/upstream/ui-rest-operations.md → internal/vcs/vcs.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 2: Store list builder and resource specs` --references--> `Pool()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-rsql-sql-filters.md → internal/dbtest/dbtest.go
- `RBAC: permission resolution and `/access-token/v1` Implementation Plan` --references--> `Flags`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (345 total, 172 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (26): activeRunStatus(), approvalGateStatus(), failedJobStatus(), parseRunID(), runResource(), runStatus(), stepStatusTFE(), stepStatusValue() (+18 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (78): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+70 more)

### Community 2 - "Agent Workflows and Compatibility Docs"
Cohesion: 0.06
Nodes (36): Compatibility Reviewer Subagent, Migration Reviewer Subagent, /compat Command, /generate Command, /pr Command, /smoke Command, /verify Command, Local Dev Stack (+28 more)

### Community 3 - "ResolveOrganization"
Cohesion: 0.13
Nodes (12): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveOrganization(), ResolveProject(), ResolveWorkspace(), contains(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access (+4 more)

### Community 4 - "io.Reader"
Cohesion: 0.07
Nodes (16): cleanupReadCloser, failingBackend, failingKeyBackend, memoryBackend, cleanKey(), pathClean(), TestCleanKey(), isS3NotFound() (+8 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.15
Nodes (19): history, history_workspace_idx, project, project_organization_idx, tag, tag_org_name_uq, variable, variable_workspace_idx (+11 more)

### Community 7 - "NewCipher"
Cohesion: 0.05
Nodes (85): Archive, ExportOptions, ImportOptions, Report, TableReport, connect(), logReport(), main() (+77 more)

### Community 8 - "Handler"
Cohesion: 0.07
Nodes (37): Claims, Type, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI(), TestExtractToken() (+29 more)

### Community 9 - "newFixture"
Cohesion: 0.09
Nodes (36): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+28 more)

### Community 10 - "New"
Cohesion: 0.10
Nodes (25): globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID(), nonEmptyPtr() (+17 more)

### Community 11 - "encryptedStore"
Cohesion: 0.14
Nodes (8): encryptedStore, fakeQuerier, CreateNotificationConfigurationParams, CreateSSHKeyParams, CreateVCSParams, UpdateNotificationConfigurationParams, UpdateSSHKeyParams, UpdateVCSParams

### Community 13 - "Executor"
Cohesion: 0.10
Nodes (10): Executor, logSink, preparedWorkspace, isCancelledStatus(), isTerminalStatus(), stringPointer(), TestBinarySelection(), TestIsTerminalStatus() (+2 more)

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.07
Nodes (47): expectPermissions(), serveAccessToken(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups(), TestAccessTokenRejectsBadInput() (+39 more)

### Community 16 - "context.Context"
Cohesion: 0.02
Nodes (20): actionStub, collectionStub, globalVarStub, sshAgentStub, teamStub, templateStub, vcsStub, artifactStore (+12 more)

### Community 17 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.04
Nodes (21): listQuery, stubLists, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs (+13 more)

### Community 18 - "Flags"
Cohesion: 0.26
Nodes (22): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+14 more)

### Community 19 - "Module"
Cohesion: 0.13
Nodes (8): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, CreateModuleVersionParams, Module, ModuleVersion

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "models_gen.go"
Cohesion: 0.08
Nodes (9): JobConnection, JobEdge, PageInfo, ProjectAccessConnection, ProjectAccessEdge, Query, Subscription, TemplateConnection (+1 more)

### Community 22 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.15
Nodes (12): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+4 more)

### Community 23 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.23
Nodes (4): NewDispatcher(), strPtr(), Dispatcher, NotificationOutbox

### Community 24 - "Workspace"
Cohesion: 0.13
Nodes (8): atomicOperation, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), webhookResource(), Webhook

### Community 25 - "deliver_test.go"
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
Nodes (75): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+67 more)

### Community 31 - "Link"
Cohesion: 0.07
Nodes (53): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+45 more)

### Community 32 - "newWorkspaceStub"
Cohesion: 0.18
Nodes (22): decodeAtomicResults(), serveAtomic(), TestAtomicOperationCreatesAWorkspace(), TestAtomicOperationOnAnotherOrganizationsWorkspaceIsNotFound(), TestAtomicOperationRejectsAnUnsupportedOp(), TestAtomicOperationRequiresTheAtomicMediaType(), TestAtomicOperationUpdatesAWorkspace(), TestAtomicOperationWithNoOperationsReturnsNoResults() (+14 more)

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

### Community 37 - "generated.go"
Cohesion: 0.04
Nodes (17): ComplexityRoot, DirectiveRoot, NotificationConfigurationConnection, notificationConfigurationResolver, organizationResolver, ProjectConnection, projectResolver, queryResolver (+9 more)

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

### Community 44 - "Schedule"
Cohesion: 0.11
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 45 - "newRegistryStub"
Cohesion: 0.12
Nodes (24): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), initModuleRepository() (+16 more)

### Community 46 - "needsEncryption"
Cohesion: 0.13
Nodes (12): Task 5: Backfill implementation, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+4 more)

### Community 47 - "History"
Cohesion: 0.08
Nodes (7): reliabilityStore, CreateHistoryParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History, UpdateStepStatusParams, mutableQuerier

### Community 48 - "CliAuthSession"
Cohesion: 0.16
Nodes (4): fakeStore, Store, CliAuthSession, CreateCliAuthSessionParams

### Community 49 - "graphql/collections.go"
Cohesion: 0.18
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

### Community 51 - "time.Duration"
Cohesion: 0.09
Nodes (11): waitFor(), envDuration(), defaultRetryDelay(), isTransient(), parseAttempt(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff() (+3 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (166): pageMeta, serveTeamTokens(), TestAccessTokenWithoutStore(), TestTeamTokenCreatePassesTheRequestAndReturnsTheToken(), TestTeamTokenCreateRejectsNonMembersAndBadInput(), TestTeamTokenDeleteMapsErrors(), TestTeamTokenListIsAccepted(), TestTeamTokenRoutesRefuseOversizedBodies() (+158 more)

### Community 53 - "Pat"
Cohesion: 0.21
Nodes (5): newFakeStore(), fakeStore, Store, CreatePatParams, Pat

### Community 54 - "executor-e2e.sh"
Cohesion: 0.67
Nodes (4): fail(), req(), executor-e2e.sh script, wait_for()

### Community 55 - "federatedStub"
Cohesion: 0.10
Nodes (7): federatedStub, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 57 - "stubQuerier"
Cohesion: 0.11
Nodes (5): CreateContentParams, UpdateContentStatusParams, configurationVersionResource(), Content, stubQuerier

### Community 61 - "Queries"
Cohesion: 0.05
Nodes (7): AddNotificationConfigurationTemplateParams, CreateTemplateParams, DBTX, Queries, RecordWebhookDeliveryParams, UpdateHistoryOutputParams, UpdateTemplateParams

### Community 62 - "Version"
Cohesion: 0.14
Nodes (3): CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams

### Community 63 - "tagStub"
Cohesion: 0.10
Nodes (5): tagStub, CreateTagParams, CreateWorkspaceTagParams, UpdateTagParams, UpdateWorkspaceTagValueParams

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.04
Nodes (78): Task 3: Record the state URL and fail on history errors, archiveLimits, tarEntry, gitOutput(), initGitRepo(), requireGit(), tarGzEntries(), TestAcquireConfigurationClonesGitSource() (+70 more)

### Community 67 - "Authenticate"
Cohesion: 0.10
Nodes (26): Deps, TestProjectAuditFields(), Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), TestIdentityRoundTripsThroughContext(), WithIdentity() (+18 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "Load"
Cohesion: 0.14
Nodes (22): Config, Storage, Task 2: Serve archived logs from `/tfoutput/v1`, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64() (+14 more)

### Community 73 - "WorkspaceRunTrigger"
Cohesion: 0.14
Nodes (3): CreateRunTriggerParams, UpdateRunTriggerParams, WorkspaceRunTrigger

### Community 74 - "testDeps"
Cohesion: 0.19
Nodes (9): runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIDocumentsMatchTheSchema(), TestUpstreamUIQueriesExecute(), runQuery(), testDeps(), TestFilterByTagAndJobStatus(), TestRelationshipIDsSelectOneRow() (+1 more)

### Community 75 - "where_test.go"
Cohesion: 0.26
Nodes (14): column(), predicate(), Field, likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode() (+6 more)

### Community 76 - "organization"
Cohesion: 0.15
Nodes (13): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+5 more)

### Community 77 - "vcs/vcs.go"
Cohesion: 0.27
Nodes (12): TestProviderForRefusesALoopbackAPIURL(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), baseURL(), Branches(), failed(), providerError(), providerFor() (+4 more)

### Community 78 - ".CreateProvider"
Cohesion: 0.17
Nodes (3): CreateProviderParams, GetProviderByOrganizationAndNameParams, UpdateProviderParams

### Community 79 - "graphql/models.go"
Cohesion: 0.11
Nodes (13): Access, Job, JobStatusEvent, NotificationConfiguration, NotificationTrigger, Organization, Project, ProjectAccess (+5 more)

### Community 80 - "Workspace"
Cohesion: 0.05
Nodes (3): workspaceStub, Ssh, Vc

### Community 81 - "Deps"
Cohesion: 0.09
Nodes (13): groupVerifier, stubDexVerifier, stubIdentityVerifier, fakeVerifier, Identity, fakeIssuer, groupVerifier, stubDexVerifier (+5 more)

### Community 82 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 83 - ".Encrypt"
Cohesion: 0.36
Nodes (12): envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue(), rotateVariables(), rotateVCS() (+4 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - ".refreshModule"
Cohesion: 0.14
Nodes (12): isUniqueViolation(), canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag() (+4 more)

### Community 89 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): missingOrganizationStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 91 - "jsonapi.ResourceIdentifier"
Cohesion: 0.29
Nodes (4): nestedDocument, RelationshipList(), identifierStringAttribute(), RequestRelationship

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "cron.go"
Cohesion: 0.24
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 100 - "NewSubscriptions"
Cohesion: 0.14
Nodes (8): EventSource, fakeEvents, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource(), Event, Bus

### Community 101 - "newTestService"
Cohesion: 0.15
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 103 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.07
Nodes (11): timestamp(), dispatcherStore, FailStuckNotificationOutboxParams, FailStuckRunTriggerEventsParams, IssueCliAuthCodeParams, ListNotificationDeliveriesByWorkspaceParams, ListNotificationDeliveriesByWorkspaceRow, ReclaimStuckNotificationOutboxParams (+3 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Deps"
Cohesion: 0.24
Nodes (6): stubPATService, stubTeamTokens, timePtr(), timePtr(), Token, Token

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - "strPtr"
Cohesion: 0.19
Nodes (13): sshTestAPI(), TestAgentsJSONAPI(), TestSSHKeysJSONAPI(), TestWorkspaceLinksAnSSHKeyOrAgent(), newTeamStub(), TestTeamJSONAPI(), newTemplateStub(), TestTemplateJSONAPI() (+5 more)

### Community 128 - "Service"
Cohesion: 0.14
Nodes (12): Exchanger, Service, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+4 more)

### Community 133 - "job"
Cohesion: 0.21
Nodes (10): job, job_organization_idx, job_workspace_idx, step, step_job_idx, step_job_number_idx, idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date (+2 more)

### Community 135 - "Dispatcher"
Cohesion: 0.23
Nodes (8): strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt(), Dispatcher

### Community 137 - "time.Time"
Cohesion: 0.15
Nodes (13): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+5 more)

### Community 140 - ".listVCSRepositories"
Cohesion: 0.42
Nodes (3): strValue(), discoveryPage(), writeRawJSON()

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "Parse"
Cohesion: 0.12
Nodes (16): Parse(), dump(), TestParse(), TestParseRejects(), ptr(), seedWorkspaces(), TestListPageBetween(), TestListPageFilters() (+8 more)

### Community 145 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.22
Nodes (6): Extract(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), carrier

### Community 146 - "grantsAPI"
Cohesion: 0.31
Nodes (10): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName(), TestWorkspaceAccessCreateWithoutNameConflicts() (+2 more)

### Community 147 - ".EnqueueJob"
Cohesion: 0.21
Nodes (8): Inject(), fakeQueue, JobQueue, fakeQueue, JobQueue, JobQueue, stubJobQueue, stubQueue

### Community 149 - "github_test.go"
Cohesion: 0.23
Nodes (15): githubRoutes(), TestBranchesGitHub(), TestGitHubConnectionsWithoutAToken(), TestGroupsGitHub(), TestRepositoriesGitHub(), TestTestConnection(), TestGitLabConnectionWithoutAToken(), TestGitLabDiscovery() (+7 more)

### Community 150 - "API"
Cohesion: 0.07
Nodes (11): API, New(), param(), parseList(), unknownCollection(), federatedNotBlank(), federatedRequired(), projectAccessResource() (+3 more)

### Community 151 - "WebhookEvent"
Cohesion: 0.15
Nodes (3): CreateWebhookEventParams, UpdateWebhookEventParams, WebhookEvent

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 157 - "dispatcherWith"
Cohesion: 0.33
Nodes (9): dispatcherWith(), newDispatcherFixture(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures(), TestDispatcherSendsAndRecordsSuccess() (+1 more)

### Community 159 - "stubQuerier"
Cohesion: 0.02
Nodes (22): AccessTokenStore, actionFilter, fakeAccessTokenStore, stubQuerier, contains(), parseActionFilter(), captureAccessRow(), captureGrantProjects() (+14 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.35
Nodes (10): idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule, idx_policy_param_set, idx_policy_set_org, policy_attachment, policy_exemption (+2 more)

### Community 162 - "runTriggerAPI"
Cohesion: 0.24
Nodes (13): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+5 more)

### Community 163 - "Deps"
Cohesion: 0.29
Nodes (3): Deps, PATService, TeamTokenService

### Community 165 - "webhook_test.go"
Cohesion: 0.36
Nodes (10): DeleteWebhook(), SyncWebhook(), newHookServer(), TestDeleteWebhookTreats404AsRemoved(), TestGitHubWebhookCreate(), TestGitHubWebhookUpdateAndDelete(), TestGitLabWebhookCreate(), TestGitLabWebhookDelete() (+2 more)

### Community 166 - "policyStub"
Cohesion: 0.04
Nodes (5): policyStub, PolicyAttachment, PolicyExemption, PolicySet, PolicySetParameter

### Community 167 - ".internalError"
Cohesion: 0.06
Nodes (26): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+18 more)

### Community 168 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 169 - ".server"
Cohesion: 0.33
Nodes (7): fakeHooks, TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook(), TestWebhookEventTemplateOutsideOrganizationIsRejected(), webhookWriteStub()

### Community 171 - "newService"
Cohesion: 0.23
Nodes (10): stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret() (+2 more)

### Community 172 - "Metrics"
Cohesion: 0.11
Nodes (6): metricsSource, fakeStats, Metrics, StatsSource, DeliveryMetrics, deliveryRecorder

### Community 174 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 175 - "sort.go"
Cohesion: 0.33
Nodes (6): Order, OrderBy(), ParseSort(), TestOrderByRendersSQL(), TestParseSort(), TestParseSortRejectsUnknownField()

### Community 180 - "Threat model"
Cohesion: 0.15
Nodes (11): Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Our own checks, Reporting a vulnerability, Scope (+3 more)

### Community 183 - ".cloneConfiguration"
Cohesion: 0.20
Nodes (10): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), transient(), gitEnv(), gitSource(), isConfigurationTarball(), normalizeGitURL() (+2 more)

### Community 184 - "workspaceQuery"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 191 - "Service"
Cohesion: 0.36
Nodes (5): contains(), decodeSecret(), New(), stringPtr(), Service

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 197 - "Upstream UI GraphQL operations"
Cohesion: 0.17
Nodes (10): Connection shape, Entity and relationship surface, Filter expressions the UI generates, Other contracts observed, Sort strings, Upstream UI GraphQL operations, Measured route surface, Order that unblocks the most UI (+2 more)

### Community 199 - "Workspace"
Cohesion: 0.13
Nodes (4): CreateWorkspaceParams, GetWorkspaceByNameParams, SetWorkspaceLockParams, UpdateWorkspaceParams

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 204 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 229 - "Repository"
Cohesion: 0.40
Nodes (4): optional(), githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 230 - "newRedactor"
Cohesion: 0.29
Nodes (6): redactor, TestLogSinkRedactsSecrets(), TestNilRedactorIsSafe(), TestRedactorPrefersLongestValue(), TestRedactorReplacesSensitiveValues(), newRedactor()

### Community 231 - "TeamToken"
Cohesion: 0.24
Nodes (4): CreateTeamTokenParams, TeamToken, fakeStore, Store

### Community 235 - "ParseRSQL"
Cohesion: 0.48
Nodes (6): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors()

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 250 - "notification_outbox"
Cohesion: 0.60
Nodes (5): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status

### Community 252 - "Backend"
Cohesion: 0.09
Nodes (16): Validator, Locker, Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 4: End-to-end coverage, docs and graph (+8 more)

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 254 - ".build"
Cohesion: 0.16
Nodes (7): collectionSpec, DB, failingDB, listArgs, afterString(), loadPage(), collectStrings()

### Community 256 - "auth.DexValidator"
Cohesion: 0.17
Nodes (4): Dex, fakeDex, decodeJWKPart(), rsaPublicKey()

### Community 257 - "run"
Cohesion: 0.04
Nodes (60): main(), run(), shutdownTelemetryWith(), startScheduler(), main(), run(), formatOldKeys(), logReport() (+52 more)

### Community 258 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 261 - "Review Focus"
Cohesion: 0.40
Nodes (5): Review Focus, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 7: Documentation and graph, Task 8: Verification

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "New"
Cohesion: 0.49
Nodes (11): New(), githubSignature(), newStubStore(), post(), TestBranchAndPathMustMatchTheTrigger(), TestGitHubBadOrMissingSignatureIsRejected(), TestGitHubPushStartsRun(), TestGitLabPushRequiresTheToken() (+3 more)

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.17
Nodes (20): jwksServer, dexFixture, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken(), TestDexValidatorAcceptsAValidToken() (+12 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 276 - "getJSON"
Cohesion: 0.15
Nodes (11): doJSON(), getJSON(), githubOwnerAndRepo(), Branch, BranchPage, github, gitlab, Group (+3 more)

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - ".Query"
Cohesion: 0.03
Nodes (20): ApproveJobParams, CountJobsByStatusRow, GetJobByWorkspaceAndTriggerParams, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow (+12 more)

### Community 279 - "New"
Cohesion: 0.21
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 282 - "newService"
Cohesion: 0.21
Nodes (14): decodeSecret(), New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 284 - "Backend"
Cohesion: 0.22
Nodes (13): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+5 more)

### Community 286 - "Kubernetes"
Cohesion: 0.08
Nodes (24): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Backup and restore, Images, Install (+16 more)

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 291 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.04
Nodes (4): ProjectEdge, WorkspaceEdge, WorkspaceTagConnection, WorkspaceTagEdge

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 295 - "Node"
Cohesion: 0.24
Nodes (6): And, builder, Compare, Node, Op, Or

### Community 296 - "integration"
Cohesion: 0.33
Nodes (7): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env, runs-on, services, integration

### Community 297 - "executor-e2e"
Cohesion: 0.29
Nodes (7): runs-on, services, executor-e2e, image, options, ports, redis

### Community 298 - "ui_test.go"
Cohesion: 0.53
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 299 - "fakeStore"
Cohesion: 0.04
Nodes (32): captureJobs(), captureSteps(), strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob() (+24 more)

### Community 305 - ".QueryRow"
Cohesion: 0.03
Nodes (17): CountEnabledRunTriggersBySourceParams, CreateActionParams, CreateCollectionParams, CreateItemParams, CreateProjectParams, CreateReferenceParams, CreateWebhookParams, GetProjectByNameParams (+9 more)

### Community 310 - "api"
Cohesion: 0.22
Nodes (11): api, affinity, nodeSelector, replicaCount, resources, service, tolerations, service (+3 more)

### Community 315 - "ingress"
Cohesion: 0.20
Nodes (10): host, paths, ingress, annotations, className, enabled, hosts, tls (+2 more)

### Community 316 - "authzAPI"
Cohesion: 0.33
Nodes (10): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), strPtr(), TestResolveOrganization() (+2 more)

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

### Community 327 - ".Decrypt"
Cohesion: 0.21
Nodes (5): tableSpec, Task 2: Cipher and envelope, Task 3: Rotation scan and re-encryption, tableSpecs(), validateSecrets()

### Community 332 - "minio"
Cohesion: 0.29
Nodes (7): minio, bucket, bucketInitImage, createBucket, enabled, image, resources

### Community 333 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 765 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **172 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `API` to `WriteError`, `Deps`, `.internalError`, `.listVCSRepositories`, `Module`, `Workspace`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.07366735300846489 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `API` to `run`, `WriteError`, `Deps`, `runTriggerAPI`, `NewLayout`, `.internalError`, `notificationSendAPI`, `.server`, `testDeps`, `Schedule`, `strPtr`, `net/http/httptest.ResponseRecorder`, `testing.T`, `Backend`, `Workspace`, `authzAPI`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.012) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.04516129032258064 - nodes in this community are weakly interconnected._
- **Why does `Cipher` connect `.Encrypt` to `.Decrypt`, `NewCipher`, `encryptedStore`, `needsEncryption`, `Secret encryption at rest — design`, `api/main.go`?**
  _High betweenness centrality (0.011) - this node is a cross-community bridge._
- **Should `Agent Workflows and Compatibility Docs` be split into smaller, more focused modules?**
  _Cohesion score 0.05989110707803993 - nodes in this community are weakly interconnected._