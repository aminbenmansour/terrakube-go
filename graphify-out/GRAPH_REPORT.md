# Graph Report - terrakube-go  (2026-12-04)

## Corpus Check
- 713 files · ~360,122 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 6078 nodes · 29675 edges · 244 communities (177 shown, 67 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 4710 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `3080ab3c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- inspect.go
- io.Reader
- 0001_core.sql
- collectionStub
- Cipher
- newFixture
- New
- store.Webhook
- Executor
- jobs
- net/http/httptest.ResponseRecorder
- Vc
- History
- Flags
- newTestAPI
- sqlc Generation Config
- models_gen.go
- New
- PolicyEvaluation
- Import
- payload_test.go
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
- StringOrInt
- newRegistryStub
- logSink
- store.Project
- CliAuthSession
- doJSON
- Go Module Definition
- time.Duration
- testing.T
- Pat
- executor-e2e.sh
- federatedStub
- Resolver
- NewCipher
- package.json
- Contributing Guide
- servePolicy
- context.Context
- github.com/99designs/gqlgen/graphql.Marshaler
- Tag
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- Load
- Refresher
- ParseRSQL
- ParsePage
- Node
- graphql/collections.go
- where_test.go
- organization
- ListSpec
- vcs/vcs.go
- graphql/models.go
- .acquireConfiguration
- Deps
- Secret encryption at rest — design
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- REST contract, captured from upstream
- time.Time
- pat.py
- idsFrom
- Version
- upstreamCapture
- store.WebhookEvent
- ResourceIdentifier
- Kubernetes
- Import and export
- generated.go
- newService
- releases_test.go
- Dispatcher
- environment
- cron.go
- Event
- newTestService
- Dispatcher
- Workspace
- ._NotificationConfiguration
- Security policy
- JobConnection
- .CreateAccess
- Globalvar
- ui-rest-inventory.sh
- .CreateProject
- fake-terraform.sh
- CliAuthSession
- store.Organization
- stubQuerier
- Schedule
- notificationSendAPI
- Content
- New
- ui-smoke.sh
- store.Workspace
- dispatcherWith
- vcsTestAPI
- cancelRunStore
- capture.sh
- 0008_action.sql
- newScheduleAPI
- .CreateNotificationTrigger
- PolicyOverride
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- Review Focus
- stubPATService
- fakeStore
- steps
- ui_test.go
- BranchPage
- ListNotificationDeliveriesByWorkspaceRow
- DexValidator
- stubQuerier
- .EnqueueJob
- github_app_test.go
- API
- FailStuckRunTriggerEventsParams
- 0005_graphql_entities.sql
- 0029_provider_module.sql
- addDestination
- ui.go
- Action
- 0030_policy.sql
- runTriggerAPI
- ProjectAccessConnection
- registryStub
- webhook_test.go
- policyStub
- net/http.ResponseWriter
- deliver_test.go
- WorkspaceTagConnection
- Metrics
- transientError
- tarGzEntries
- Threat model
- parser
- policy_evaluation
- RSQL filters in SQL — design
- Ssh
- NotificationConfigurationConnection
- 0009_collection.sql
- Secret key rotation — design
- stubQuerier
- Repository
- TeamToken
- workspace_run_trigger
- webhook
- notification_outbox
- Observability
- storage.Backend
- clilogin/handler_test.go
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
- Team
- getJSON
- with
- Queries
- New
- newTestExecutor
- content
- Runbook
- schedule
- image
- postgres
- 0028_team_token.sql
- integration
- executor-e2e
- 0015_pat.sql
- Querier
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
2. `Querier` - 374 edges
3. `Queries` - 336 edges
4. `API` - 321 edges
5. `New()` - 223 edges
6. `WriteError()` - 193 edges
7. `stubQuerier` - 171 edges
8. `param()` - 117 edges
9. `ParseFieldsets()` - 110 edges
10. `Job` - 93 edges

## Surprising Connections (you probably didn't know these)
- `Self-review` --references--> `SortKey`  [INFERRED]
  docs/superpowers/plans/2026-11-25-rsql-sql-filters.md → internal/store/list.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Secret Encryption at Rest Implementation Plan` --references--> `Querier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/store/querier.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (244 total, 67 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (24): BlockingReason(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), parseRunID(), stepStatusTFE(), stepStatusValue(), decodeStateAttribute() (+16 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (76): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+68 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "inspect.go"
Cohesion: 0.08
Nodes (37): zipNames(), blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), parseHCLItems(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks() (+29 more)

### Community 4 - "io.Reader"
Cohesion: 0.06
Nodes (16): cleanupReadCloser, S3, failingBackend, failingKeyBackend, memoryBackend, cleanKey(), pathClean(), TestCleanKey() (+8 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.11
Nodes (25): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, project, project_organization_idx, step (+17 more)

### Community 6 - "collectionStub"
Cohesion: 0.06
Nodes (9): collectionStub, Collection, CreateCollectionParams, CreateItemParams, CreateReferenceParams, Item, Reference, UpdateCollectionParams (+1 more)

### Community 8 - "Cipher"
Cohesion: 0.07
Nodes (38): formatOldKeys(), logReport(), Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator (+30 more)

### Community 9 - "newFixture"
Cohesion: 0.14
Nodes (24): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+16 more)

### Community 10 - "New"
Cohesion: 0.09
Nodes (35): globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID(), nonEmptyPtr() (+27 more)

### Community 11 - "store.Webhook"
Cohesion: 0.10
Nodes (9): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), webhookEventResource() (+1 more)

### Community 13 - "Executor"
Cohesion: 0.10
Nodes (14): Executor, preparedWorkspace, captureJobs(), captureSteps(), isCancelledStatus(), isTerminalStatus(), isTransient(), parseAttempt() (+6 more)

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.07
Nodes (54): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+46 more)

### Community 16 - "Vc"
Cohesion: 0.06
Nodes (13): nestedStub, vcsStub, encryptedStore, fakeQuerier, CreateNotificationConfigurationParams, CreateVariableParams, CreateVCSParams, NotificationConfiguration (+5 more)

### Community 17 - "History"
Cohesion: 0.10
Nodes (8): artifactStore, historyStub, reliabilityStore, CreateHistoryParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History, UpdateStepStatusParams

### Community 18 - "Flags"
Cohesion: 0.11
Nodes (39): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canManageCollection(), canManageJob() (+31 more)

### Community 19 - "newTestAPI"
Cohesion: 0.04
Nodes (78): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+70 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "models_gen.go"
Cohesion: 0.07
Nodes (9): AccessConnection, AccessEdge, NotificationTriggerConnection, NotificationTriggerEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query (+1 more)

### Community 22 - "New"
Cohesion: 0.06
Nodes (37): Claims, Type, TestIdentityRoundTripsThroughContext(), WithIdentity(), ClaimsFromContext(), Classify(), ExtractToken(), TestClassify() (+29 more)

### Community 23 - "PolicyEvaluation"
Cohesion: 0.31
Nodes (4): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetPolicyEvaluationStatusParams, UpsertPolicyEvaluationParams

### Community 24 - "Import"
Cohesion: 0.09
Nodes (39): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect(), logReport() (+31 more)

### Community 25 - "payload_test.go"
Cohesion: 0.20
Nodes (27): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+19 more)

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
Cohesion: 0.10
Nodes (63): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+55 more)

### Community 31 - "Link"
Cohesion: 0.05
Nodes (61): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+53 more)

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

### Community 44 - "StringOrInt"
Cohesion: 0.10
Nodes (3): ComplexityRoot, WorkspaceConnection, WorkspaceEdge

### Community 45 - "newRegistryStub"
Cohesion: 0.11
Nodes (28): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+20 more)

### Community 46 - "logSink"
Cohesion: 0.12
Nodes (14): logSink, policyResult, policySummary, policyViolation, applyPolicyExemptions(), confinedDir(), derefString(), finalizePolicyResult() (+6 more)

### Community 47 - "store.Project"
Cohesion: 0.07
Nodes (22): fakeAccessTokenStore, contains(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), ApplyProjectGrants() (+14 more)

### Community 48 - "CliAuthSession"
Cohesion: 0.08
Nodes (15): Exchanger, Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode() (+7 more)

### Community 49 - "doJSON"
Cohesion: 0.24
Nodes (8): newGitHubApp(), splitGitHubRepository(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), failed(), githubOwnerAndRepo(), githubApp, WebhookSpec

### Community 51 - "time.Duration"
Cohesion: 0.07
Nodes (12): startScheduler(), waitFor(), captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), defaultRetryDelay() (+4 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (161): redactor, expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner() (+153 more)

### Community 53 - "Pat"
Cohesion: 0.12
Nodes (9): stringPtr(), stringSlice(), newFakeStore(), fakeStore, Service, Store, CreatePatParams, Pat (+1 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "federatedStub"
Cohesion: 0.10
Nodes (7): federatedStub, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 56 - "Resolver"
Cohesion: 0.09
Nodes (11): DB, failingDB, ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule(), streamEvents() (+3 more)

### Community 57 - "NewCipher"
Cohesion: 0.08
Nodes (49): main(), run(), main(), run(), Task 6: Wiring and round-trip test, Global Constraints, Review Focus, Secret Key Rotation Implementation Plan (+41 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "servePolicy"
Cohesion: 0.14
Nodes (26): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+18 more)

### Community 61 - "context.Context"
Cohesion: 0.02
Nodes (12): discoveryStub, policyNotifyStore, SpanID(), AddNotificationConfigurationTemplateParams, DBTX, DeleteWebhookDeliveryParams, InsertNotificationOutboxParams, RecordWebhookDeliveryParams (+4 more)

### Community 63 - "Tag"
Cohesion: 0.06
Nodes (12): tagStub, parseWorkspaceQuery(), matchesTagFilters(), CreateTagParams, CreateWorkspaceTagParams, GetTagByNameParams, Tag, UpdateTagParams (+4 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.07
Nodes (65): main(), run(), NewPool(), gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive() (+57 more)

### Community 67 - "Authenticate"
Cohesion: 0.06
Nodes (43): Deps, EventSource, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller() (+35 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "Load"
Cohesion: 0.14
Nodes (22): Config, Storage, Task 2: Serve archived logs from `/tfoutput/v1`, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64() (+14 more)

### Community 70 - "Refresher"
Cohesion: 0.10
Nodes (25): shutdownTelemetryWith(), isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions() (+17 more)

### Community 71 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 72 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 73 - "Node"
Cohesion: 0.08
Nodes (9): listQuery, stubLists, Task 3: Handler cutover, Page, And, Node, Or, Lister (+1 more)

### Community 74 - "graphql/collections.go"
Cohesion: 0.11
Nodes (20): collectionSpec, listArgs, page, accessEdges(), afterString(), jobEdges(), loadPage(), notificationConfigurationEdges() (+12 more)

### Community 75 - "where_test.go"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "ListSpec"
Cohesion: 0.21
Nodes (8): exists(), likePattern(), relate(), Compare, Op, Attr, Kind, ListSpec

### Community 78 - "vcs/vcs.go"
Cohesion: 0.22
Nodes (16): TestGitHubConnectionsWithoutAToken(), TestGitLabConnectionWithoutAToken(), TestGitLabDiscovery(), TestProviderForRefusesALoopbackAPIURL(), baseURL(), Branches(), Test(), Groups() (+8 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - ".acquireConfiguration"
Cohesion: 0.22
Nodes (9): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), gitEnv(), gitSource(), isConfigurationTarball(), normalizeGitURL(), runGit() (+1 more)

### Community 81 - "Deps"
Cohesion: 0.08
Nodes (17): Deps, groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, TeamTokenService, fakeVerifier, Identity (+9 more)

### Community 82 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 83 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.09
Nodes (14): channelLabel(), Configuration, networkCause(), parseRetryAfter(), NewDispatcher(), strPtr(), Deliverer, Dispatcher (+6 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "time.Time"
Cohesion: 0.15
Nodes (14): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+6 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "idsFrom"
Cohesion: 0.12
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 88 - "Version"
Cohesion: 0.13
Nodes (5): filterVersions(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 89 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 91 - "ResourceIdentifier"
Cohesion: 0.29
Nodes (5): nestedDocument, RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "generated.go"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 95 - "newService"
Cohesion: 0.21
Nodes (14): decodeSecret(), New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 96 - "releases_test.go"
Cohesion: 0.57
Nodes (7): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesTheLastCopyWhenTheUpstreamFails()

### Community 97 - "Dispatcher"
Cohesion: 0.13
Nodes (8): backoff(), NewDispatcher(), TestBackoffGrowsAndCaps(), Dispatcher, JobQueue, ReclaimStuckRunTriggerEventsParams, RecordRunTriggerEventParams, RunTriggerEvent

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 100 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 101 - "newTestService"
Cohesion: 0.12
Nodes (21): AuthorizeRequest, fakeStore, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+13 more)

### Community 102 - "Dispatcher"
Cohesion: 0.18
Nodes (10): NewDispatcher(), strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt() (+2 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 108 - "Globalvar"
Cohesion: 0.13
Nodes (5): globalVarStub, variableStore, CreateGlobalVariableParams, Globalvar, UpdateGlobalVariableParams

### Community 110 - ".CreateProject"
Cohesion: 0.18
Nodes (3): CreateProjectParams, GetProjectByNameParams, UpdateProjectParams

### Community 113 - "store.Organization"
Cohesion: 0.18
Nodes (3): missingOrganizationStub, scopeIDs(), demoOrganizations()

### Community 115 - "Schedule"
Cohesion: 0.17
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 116 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 117 - "Content"
Cohesion: 0.27
Nodes (3): Content, CreateContentParams, UpdateContentStatusParams

### Community 118 - "New"
Cohesion: 0.09
Nodes (25): main(), run(), NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken() (+17 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "store.Workspace"
Cohesion: 0.12
Nodes (5): AccessTokenStore, CreateWorkspaceParams, UpdateWorkspaceParams, workspaceWithTags, stubStore

### Community 121 - "dispatcherWith"
Cohesion: 0.31
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+2 more)

### Community 122 - "vcsTestAPI"
Cohesion: 0.67
Nodes (4): newVCSStub(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "newScheduleAPI"
Cohesion: 0.36
Nodes (9): newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup(), TestListAndUpdateSchedule() (+1 more)

### Community 128 - "PolicyOverride"
Cohesion: 0.33
Nodes (3): policyCheckOutput(), CreatePolicyOverrideParams, PolicyOverride

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 137 - "stubPATService"
Cohesion: 0.24
Nodes (6): stubPATService, stubTeamTokens, timePtr(), timePtr(), Token, Token

### Community 139 - "fakeStore"
Cohesion: 0.05
Nodes (12): templateStub, newTemplateStub(), TestTemplateJSONAPI(), fakeStore, fakeStore, CreateJobParams, CreateStepParams, CreateTemplateParams (+4 more)

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 145 - "DexValidator"
Cohesion: 0.26
Nodes (6): DexValidator, Dex, contains(), decodeJWKPart(), rsaPublicKey(), stringSlice()

### Community 146 - "stubQuerier"
Cohesion: 0.10
Nodes (8): statusQuerier, Publisher, publishingStore, stubQuerier, CreateArchiveParams, TempArchive, UpdateJobStatusParams, stubQuerier

### Community 147 - ".EnqueueJob"
Cohesion: 0.11
Nodes (14): requestLogger(), Extract(), Inject(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TraceID() (+6 more)

### Community 149 - "github_app_test.go"
Cohesion: 0.24
Nodes (19): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+11 more)

### Community 150 - "API"
Cohesion: 0.06
Nodes (17): API, authorization, New(), param(), parseList(), unknownCollection(), authorizationFrom(), isWriteMethod() (+9 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.24
Nodes (12): vcs, vcs_organization_idx, idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version (+4 more)

### Community 157 - "addDestination"
Cohesion: 0.33
Nodes (15): strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+7 more)

### Community 158 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 159 - "Action"
Cohesion: 0.14
Nodes (6): actionFilter, actionStub, parseActionFilter(), Action, CreateActionParams, UpdateActionParams

### Community 161 - "0030_policy.sql"
Cohesion: 0.35
Nodes (10): idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule, idx_policy_param_set, idx_policy_set_org, policy_attachment, policy_exemption (+2 more)

### Community 162 - "runTriggerAPI"
Cohesion: 0.24
Nodes (13): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+5 more)

### Community 164 - "registryStub"
Cohesion: 0.04
Nodes (18): registryStub, buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, CreateImplementationParams, CreateModuleParams (+10 more)

### Community 165 - "webhook_test.go"
Cohesion: 0.31
Nodes (9): DeleteWebhook(), SyncWebhook(), newHookServer(), TestDeleteWebhookTreats404AsRemoved(), TestGitHubWebhookCreate(), TestGitHubWebhookUpdateAndDelete(), TestGitLabWebhookCreate(), TestGitLabWebhookDelete() (+1 more)

### Community 166 - "policyStub"
Cohesion: 0.04
Nodes (13): policyStub, CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, ListPolicySetsForWorkspaceParams, PolicyAttachment (+5 more)

### Community 167 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (29): main(), run(), Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), NewPAT(), writePlainJSON(), NewProviderRegistry() (+21 more)

### Community 168 - "deliver_test.go"
Cohesion: 0.15
Nodes (20): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+12 more)

### Community 172 - "Metrics"
Cohesion: 0.08
Nodes (9): metricsSource, Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource, DeliveryMetrics (+1 more)

### Community 176 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 185 - "policy_evaluation"
Cohesion: 0.70
Nodes (4): idx_eval_job, idx_eval_job_step, policy_evaluation, policy_override

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 199 - "Ssh"
Cohesion: 0.07
Nodes (7): sshAgentStub, workspaceStub, Agent, CreateAgentParams, CreateSSHKeyParams, Ssh, UpdateSSHKeyParams

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 204 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 218 - "stubQuerier"
Cohesion: 0.05
Nodes (6): stubQuerier, CreateProjectAccessParams, CreateRunTriggerParams, NotificationTrigger, UpdateRunTriggerParams, WorkspaceRunTrigger

### Community 229 - "Repository"
Cohesion: 0.40
Nodes (4): optional(), githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 231 - "TeamToken"
Cohesion: 0.13
Nodes (9): decodeSecret(), New(), stringSlice(), CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore, Service (+1 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 250 - "notification_outbox"
Cohesion: 0.60
Nodes (5): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 257 - "storage.Backend"
Cohesion: 0.09
Nodes (15): Validator, Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph (+7 more)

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
Nodes (38): fakeHooks, jwksServer, dexFixture, decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGitHubAppUsesTheStoredAppID(), TestVCSDiscoveryGroups() (+30 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "Team"
Cohesion: 0.12
Nodes (6): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore, CreateTeamParams, UpdateTeamParams

### Community 276 - "getJSON"
Cohesion: 0.17
Nodes (9): githubHeaders(), doJSON(), getJSON(), headerValue(), github, gitlab, Group, provider (+1 more)

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - "Queries"
Cohesion: 0.04
Nodes (17): CountJobsByStatusRow, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow, ListSSHKeySecretsAfterParams (+9 more)

### Community 279 - "New"
Cohesion: 0.23
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 284 - "newTestExecutor"
Cohesion: 0.20
Nodes (13): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+5 more)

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

### Community 305 - "Querier"
Cohesion: 0.03
Nodes (15): replay, ApproveJobParams, CountEnabledRunTriggersBySourceParams, CreateOrganizationParams, CreateWebhookParams, GetArchiveRow, GetJobByWorkspaceAndTriggerParams, GetStepByJobAndNumberParams (+7 more)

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 609 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **67 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `API` to `WriteError`, `registryStub`, `net/http.ResponseWriter`, `store.Webhook`, `Deps`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.07421150278293136 - nodes in this community are weakly interconnected._
- **Why does `Querier` connect `Querier` to `PolicyOverride`, `storage.Backend`, `net/http.ResponseWriter`, `collectionStub`, `Cipher`, `New`, `fakeStore`, `.GetTemplate`, `Vc`, `History`, `stubQuerier`, `Team`, `newTestAPI`, `ListNotificationDeliveriesByWorkspaceRow`, `API`, `New`, `Queries`, `FailStuckRunTriggerEventsParams`, `PolicyEvaluation`, `newTestExecutor`, `api/main.go`, `Action`, `registryStub`, `policyStub`, `Metrics`, `newRegistryStub`, `CliAuthSession`, `time.Duration`, `testing.T`, `Pat`, `federatedStub`, `NewCipher`, `servePolicy`, `context.Context`, `Tag`, `Authenticate`, `Refresher`, `Ssh`, `Deps`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `Version`, `stubQuerier`, `store.WebhookEvent`, `Dispatcher`, `Dispatcher`, `TeamToken`, `Workspace`, `.CreateAccess`, `Globalvar`, `.CreateProject`, `CliAuthSession`, `stubQuerier`, `Schedule`, `notificationSendAPI`, `Content`, `store.Workspace`, `vcsTestAPI`, `cancelRunStore`, `.CreateNotificationTrigger`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.049525596913773326 - nodes in this community are weakly interconnected._
- **Why does `executionContext` connect `executionContext` to `ProjectAccessConnection`, `._Job`, `NotificationConfigurationConnection`, `._NotificationConfiguration`, `JobConnection`, `WorkspaceTagConnection`, `StringOrInt`, `.marshalOBoolean2bool`, `models_gen.go`, `github.com/99designs/gqlgen/graphql.Marshaler`, `Resolver`, `context.Context`, `generated.go`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._