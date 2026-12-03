# Graph Report - terrakube-go  (2026-12-03)

## Corpus Check
- 704 files · ~352,371 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 5967 nodes · 29271 edges · 328 communities (201 shown, 127 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 4609 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `88dc712d`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- io.Reader
- 0001_core.sql
- collectionStub
- backup.go
- Handler
- newFixture
- New
- encryptedStore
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
- dispatcherStore
- net/http.Request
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
- store.Step
- newRegistryStub
- logSink
- store.Project
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- doJSON
- Go Module Definition
- time.Duration
- testing.T
- Pat
- executor-e2e.sh
- federatedStub
- net/http.ResponseWriter
- NewCipher
- package.json
- Contributing Guide
- servePolicy
- .Exec
- Tag
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- Load
- latestVersion
- ParseRSQL
- Resolver
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- graphql/collections.go
- where_test.go
- organization
- Claims
- vcs/vcs.go
- graphql/models.go
- .prepareWorkspace
- Deps
- Secret encryption at rest — design
- Cipher
- REST contract, captured from upstream
- io.Reader
- pat.py
- idsFrom
- PolicyEvaluation
- upstreamCapture
- Module
- ResourceIdentifier
- Kubernetes
- Import and export
- generated.go
- Tag
- releases_test.go
- NotificationTriggerConnection
- environment
- cron.go
- Event
- newTestService
- Version
- ._NotificationConfiguration
- ListSpec
- Security policy
- Action
- ParsePage
- Globalvar
- ui-rest-inventory.sh
- vcsTestAPI
- fake-terraform.sh
- PolicyExemption
- fakeQuerier
- Querier
- Schedule
- ModuleVersion
- Organization
- New
- ui-smoke.sh
- store.Workspace
- NotificationConfigurationConnection
- Implementation
- capture.sh
- 0008_action.sql
- workspaceStub
- PolicySetParameter
- .CreateProject
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- newDispatcherFixture
- time.Time
- Template
- Collection
- steps
- PolicyAttachment
- WebhookEvent
- Variable
- DexValidator
- Job
- .EnqueueJob
- github_test.go
- API
- rotateValue
- 0005_graphql_entities.sql
- newService
- 0029_provider_module.sql
- listQuery
- Agent
- addDestination
- ui.go
- context.Context
- AccessConnection
- 0030_policy.sql
- runTriggerAPI
- ProjectAccessConnection
- registryStub
- webhook_test.go
- policyStub
- net/http.Handler
- notificationSendAPI
- WorkspaceTagConnection
- Dispatcher
- metricsSource
- Metrics
- transientError
- log/slog.Logger
- .QueryRow
- tarGzEntries
- grantsAPI
- .RefreshAll
- Threat model
- parser
- .server
- stubQuerier
- policy_evaluation
- SetWorkspaceLastJobParams
- Deps
- TestSetupExportsOneTraceAcrossAQueueHop
- TempArchive
- PolicyOverride
- .PublishCapped
- RSQL filters in SQL — design
- Refresher
- query.go
- encoding/json.RawMessage
- validateEndpoint
- Ssh
- Deps
- 0009_collection.sql
- .Verify
- ListNotificationDeliveriesByWorkspaceRow
- Secret key rotation — design
- carrier
- .AddNotificationConfigurationTemplate
- .CountEnabledRunTriggersBySource
- .CreateWebhook
- .NotificationOutboxExistsForWorkspace
- .UpdateWebhook
- DeliveryError
- RunTriggerEvent
- FailStuckRunTriggerEventsParams
- .ReclaimStuckRunTriggerEvents
- RecordRunTriggerEventParams
- DeleteWebhookDeliveryParams
- GetArchiveRow
- .RecordWebhookDelivery
- .SetJobOverrideSource
- .UpdateHistoryOutput
- .UpdateWorkspacePolicyCompliance
- actionFilter
- discoveryStub
- .ListPolicySetsForWorkspace
- .SetGlobalVariableSecret
- .SetNotificationSecret
- Repository
- .SetSSHKeySecret
- TeamToken
- .SetVariableSecret
- .SetVCSSecrets
- workspace_run_trigger
- webhook
- notification_outbox
- Observability
- loadPage
- storage.Backend
- clilogin/handler_test.go
- Review Focus
- 0016_cli_auth_session.sql
- New
- 0031_federated.sql
- newJWKSServer
- steps
- Team
- getJSON
- with
- .Query
- New
- newTestExecutor
- content
- Runbook
- schedule
- image
- github.com/99designs/gqlgen/graphql.Marshaler
- postgres
- 0028_team_token.sql
- integration
- executor-e2e
- stubQuerier
- 0015_pat.sql
- Job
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
2. `Querier` - 372 edges
3. `Queries` - 335 edges
4. `API` - 320 edges
5. `New()` - 223 edges
6. `WriteError()` - 193 edges
7. `stubQuerier` - 171 edges
8. `param()` - 117 edges
9. `ParseFieldsets()` - 110 edges
10. `Job` - 92 edges

## Surprising Connections (you probably didn't know these)
- `Self-review` --references--> `SortKey`  [INFERRED]
  docs/superpowers/plans/2026-11-25-rsql-sql-filters.md → internal/store/list.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (328 total, 127 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (26): WriteResource(), BlockingReason(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), parseRunID(), stepStatusTFE(), stepStatusValue() (+18 more)

### Community 1 - "WriteError"
Cohesion: 0.06
Nodes (73): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+65 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 4 - "io.Reader"
Cohesion: 0.11
Nodes (7): cleanupReadCloser, cleanKey(), pathClean(), TestCleanKey(), isS3NotFound(), Local, logBackend

### Community 5 - "0001_core.sql"
Cohesion: 0.11
Nodes (25): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, project, project_organization_idx, step (+17 more)

### Community 6 - "collectionStub"
Cohesion: 0.10
Nodes (6): collectionStub, CreateItemParams, CreateReferenceParams, Item, Reference, UpdateItemParams

### Community 7 - "backup.go"
Cohesion: 0.16
Nodes (21): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+13 more)

### Community 8 - "Handler"
Cohesion: 0.23
Nodes (6): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), Handler

### Community 9 - "newFixture"
Cohesion: 0.14
Nodes (24): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+16 more)

### Community 10 - "New"
Cohesion: 0.10
Nodes (25): globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID(), nonEmptyPtr() (+17 more)

### Community 13 - "Executor"
Cohesion: 0.12
Nodes (6): Executor, isCancelledStatus(), isTerminalStatus(), isTransient(), parseAttempt(), stringPointer()

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.07
Nodes (54): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+46 more)

### Community 16 - "Vc"
Cohesion: 0.12
Nodes (4): vcsStub, CreateVCSParams, UpdateVCSParams, Vc

### Community 17 - "History"
Cohesion: 0.07
Nodes (10): artifactStore, historyStub, reliabilityStore, CreateHistoryParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History, UpdateJobOutputParams (+2 more)

### Community 18 - "Flags"
Cohesion: 0.08
Nodes (52): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canManageCollection(), canManageJob() (+44 more)

### Community 19 - "newTestAPI"
Cohesion: 0.05
Nodes (68): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+60 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "models_gen.go"
Cohesion: 0.06
Nodes (10): ComplexityRoot, JobConnection, JobEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query, Subscription (+2 more)

### Community 22 - "New"
Cohesion: 0.11
Nodes (18): compareStreamIDs(), isTerminal(), New(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey() (+10 more)

### Community 23 - "dispatcherStore"
Cohesion: 0.11
Nodes (8): strPtr(), Dispatcher, dispatcherStore, FailStuckNotificationOutboxParams, NotificationOutbox, ReclaimStuckNotificationOutboxParams, RecordNotificationOutboxParams, WebhookDelivery

### Community 24 - "net/http.Request"
Cohesion: 0.10
Nodes (11): atomicOperation, webhookEventAttrs, webhookSyncRef, strValue(), atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref() (+3 more)

### Community 25 - "payload_test.go"
Cohesion: 0.19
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
Cohesion: 0.07
Nodes (59): actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource(), globalVarResource() (+51 more)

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

### Community 44 - "store.Step"
Cohesion: 0.12
Nodes (6): captureSteps(), seedPolicyJob(), fakeStore, fakeStore, CreateStepParams, GetStepByJobAndNumberParams

### Community 45 - "newRegistryStub"
Cohesion: 0.10
Nodes (28): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), initModuleRepository() (+20 more)

### Community 46 - "logSink"
Cohesion: 0.16
Nodes (8): logSink, policyResult, policySummary, applyPolicyExemptions(), derefString(), finalizePolicyResult(), policyLibDir(), baseEnvironment()

### Community 47 - "store.Project"
Cohesion: 0.05
Nodes (13): fakeAccessTokenStore, contains(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), contains() (+5 more)

### Community 48 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.07
Nodes (17): Exchanger, Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode() (+9 more)

### Community 49 - "doJSON"
Cohesion: 0.28
Nodes (8): doJSON(), failed(), providerError(), providerMessage(), githubOwnerAndRepo(), Error, gitlab, WebhookSpec

### Community 51 - "time.Duration"
Cohesion: 0.10
Nodes (9): fakeQueue, JobQueue, defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff(), backoff(), TestBackoffGrowsAndCaps() (+1 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (166): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+158 more)

### Community 53 - "Pat"
Cohesion: 0.14
Nodes (9): decodeSecret(), New(), stringPtr(), fakeStore, Service, Store, CreatePatParams, Pat (+1 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "federatedStub"
Cohesion: 0.10
Nodes (7): federatedStub, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 56 - "net/http.ResponseWriter"
Cohesion: 0.08
Nodes (14): Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), writePlainJSON(), providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), discoveryPage() (+6 more)

### Community 57 - "NewCipher"
Cohesion: 0.05
Nodes (86): main(), run(), connect(), main(), run(), main(), run(), main() (+78 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "servePolicy"
Cohesion: 0.13
Nodes (27): TestContractWorkspaceAndRunEnvelopes(), policyCheckOutput(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck() (+19 more)

### Community 63 - "Tag"
Cohesion: 0.11
Nodes (4): tagStub, CreateWorkspaceTagParams, UpdateWorkspaceTagValueParams, Workspacetag

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.05
Nodes (72): gitConfig, redactor, gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource() (+64 more)

### Community 67 - "Authenticate"
Cohesion: 0.08
Nodes (34): Deps, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), TestIdentityRoundTripsThroughContext(), WithIdentity(), runAuthorizedQuery() (+26 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "Load"
Cohesion: 0.16
Nodes (20): Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst(), envInt64(), envList(), Load() (+12 more)

### Community 70 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 71 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 72 - "Resolver"
Cohesion: 0.09
Nodes (9): ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule(), streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace() (+1 more)

### Community 73 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.06
Nodes (9): stubLists, Node, CreateNotificationTriggerParams, CreateRunTriggerParams, Lister, Queries, SortKey, UpdateRunTriggerParams (+1 more)

### Community 74 - "graphql/collections.go"
Cohesion: 0.10
Nodes (22): collectionSpec, listArgs, page, accessEdges(), afterString(), column(), jobEdges(), notificationConfigurationEdges() (+14 more)

### Community 75 - "where_test.go"
Cohesion: 0.19
Nodes (12): likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField() (+4 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Claims"
Cohesion: 0.11
Nodes (18): Claims, Type, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI(), TestExtractToken() (+10 more)

### Community 78 - "vcs/vcs.go"
Cohesion: 0.29
Nodes (14): TestGitHubConnectionsWithoutAToken(), TestGitLabConnectionWithoutAToken(), TestGitLabDiscovery(), TestProviderForRefusesALoopbackAPIURL(), baseURL(), Branches(), Test(), Groups() (+6 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - ".prepareWorkspace"
Cohesion: 0.21
Nodes (5): preparedWorkspace, transient(), contentIDFromSource(), gitEnv(), runGit()

### Community 81 - "Deps"
Cohesion: 0.09
Nodes (15): AccessTokenStore, Deps, groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, TeamTokenService, fakeVerifier (+7 more)

### Community 82 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 83 - "Cipher"
Cohesion: 0.32
Nodes (9): Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+1 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "io.Reader"
Cohesion: 0.10
Nodes (9): S3, failingBackend, failingKeyBackend, memoryBackend, NewS3(), newMemStorage(), S3, memObject (+1 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "idsFrom"
Cohesion: 0.17
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 88 - "PolicyEvaluation"
Cohesion: 0.31
Nodes (4): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetPolicyEvaluationStatusParams, UpsertPolicyEvaluationParams

### Community 89 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 90 - "Module"
Cohesion: 0.13
Nodes (5): refreshStore, CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 91 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "generated.go"
Cohesion: 0.09
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 95 - "Tag"
Cohesion: 0.14
Nodes (4): CreateTagParams, GetTagByNameParams, Tag, UpdateTagParams

### Community 96 - "releases_test.go"
Cohesion: 0.57
Nodes (7): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesTheLastCopyWhenTheUpstreamFails()

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 100 - "Event"
Cohesion: 0.29
Nodes (4): EventSource, fakeEvents, Bus, Event

### Community 101 - "newTestService"
Cohesion: 0.13
Nodes (22): AuthorizeRequest, fakeDex, fakeStore, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect() (+14 more)

### Community 102 - "Version"
Cohesion: 0.14
Nodes (4): CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 104 - "ListSpec"
Cohesion: 0.14
Nodes (10): exists(), likePattern(), relate(), And, Compare, Op, Or, Attr (+2 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "Action"
Cohesion: 0.17
Nodes (4): actionStub, Action, CreateActionParams, UpdateActionParams

### Community 107 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 108 - "Globalvar"
Cohesion: 0.13
Nodes (5): globalVarStub, variableStore, CreateGlobalVariableParams, Globalvar, UpdateGlobalVariableParams

### Community 110 - "vcsTestAPI"
Cohesion: 0.67
Nodes (4): newVCSStub(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 112 - "PolicyExemption"
Cohesion: 0.15
Nodes (4): CreatePolicyExemptionParams, ListActivePolicyExemptionsParams, PolicyExemption, UpdatePolicyExemptionParams

### Community 113 - "fakeQuerier"
Cohesion: 0.13
Nodes (5): Task 3: Transparent store decorator, fakeQuerier, CreateNotificationConfigurationParams, NotificationConfiguration, UpdateNotificationConfigurationParams

### Community 114 - "Querier"
Cohesion: 0.10
Nodes (4): replay, isActiveStepStatus(), ValidateActiveStep(), Querier

### Community 115 - "Schedule"
Cohesion: 0.17
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 116 - "ModuleVersion"
Cohesion: 0.15
Nodes (7): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 117 - "Organization"
Cohesion: 0.12
Nodes (5): missingOrganizationStub, scopeIDs(), demoOrganizations(), CreateOrganizationParams, Organization

### Community 118 - "New"
Cohesion: 0.11
Nodes (19): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+11 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "store.Workspace"
Cohesion: 0.13
Nodes (3): workspaceWithTags, stubStore, stubStore

### Community 123 - "Implementation"
Cohesion: 0.17
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "workspaceStub"
Cohesion: 0.14
Nodes (3): workspaceStub, CreateWorkspaceParams, UpdateWorkspaceParams

### Community 127 - "PolicySetParameter"
Cohesion: 0.19
Nodes (4): policySetChildren, CreatePolicySetParameterParams, PolicySetParameter, UpdatePolicySetParameterParams

### Community 128 - ".CreateProject"
Cohesion: 0.18
Nodes (3): CreateProjectParams, GetProjectByNameParams, UpdateProjectParams

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "newDispatcherFixture"
Cohesion: 0.33
Nodes (8): strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt(), fakeQueue

### Community 137 - "time.Time"
Cohesion: 0.11
Nodes (19): policyExemptionAttrs, stubPATService, stubTeamTokens, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets() (+11 more)

### Community 139 - "Template"
Cohesion: 0.13
Nodes (5): runTriggerStub, templateStub, CreateTemplateParams, Template, UpdateTemplateParams

### Community 140 - "Collection"
Cohesion: 0.22
Nodes (3): Collection, CreateCollectionParams, UpdateCollectionParams

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "PolicyAttachment"
Cohesion: 0.21
Nodes (3): CreatePolicyAttachmentParams, PolicyAttachment, UpdatePolicyAttachmentParams

### Community 143 - "WebhookEvent"
Cohesion: 0.21
Nodes (3): CreateWebhookEventParams, UpdateWebhookEventParams, WebhookEvent

### Community 144 - "Variable"
Cohesion: 0.15
Nodes (4): nestedStub, CreateVariableParams, UpdateVariableParams, Variable

### Community 145 - "DexValidator"
Cohesion: 0.13
Nodes (10): DexValidator, Dex, contains(), decodeJWKPart(), rsaPublicKey(), stringSlice(), Handler(), writeIndex() (+2 more)

### Community 146 - "Job"
Cohesion: 0.10
Nodes (9): jobStub, cancelRunStore, statusQuerier, captureJobs(), publishingStore, stubQuerier, CreateJobParams, Job (+1 more)

### Community 147 - ".EnqueueJob"
Cohesion: 0.27
Nodes (5): NewDispatcher(), Inject(), JobQueue, stubJobQueue, stubQueue

### Community 149 - "github_test.go"
Cohesion: 0.44
Nodes (8): githubRoutes(), TestBranchesGitHub(), TestGroupsGitHub(), TestRepositoriesGitHub(), TestTestConnection(), newFakeProvider(), TestRejectedCredentialIsAUseful4xx(), writeJSON()

### Community 150 - "API"
Cohesion: 0.07
Nodes (8): API, New(), param(), parseList(), unknownCollection(), writeInUseConflict(), ParseFieldsets(), WriteCollection()

### Community 151 - "rotateValue"
Cohesion: 0.33
Nodes (13): formatOldKeys(), logReport(), envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue() (+5 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "newService"
Cohesion: 0.22
Nodes (13): dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership(), TestInstanceOwnerCanRevokeAnyToken() (+5 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.24
Nodes (12): vcs, vcs_organization_idx, idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version (+4 more)

### Community 155 - "listQuery"
Cohesion: 0.17
Nodes (10): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+2 more)

### Community 157 - "addDestination"
Cohesion: 0.30
Nodes (16): strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+8 more)

### Community 158 - "ui.go"
Cohesion: 0.28
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 159 - "context.Context"
Cohesion: 0.05
Nodes (3): stubQuerier, SpanID(), NotificationTrigger

### Community 161 - "0030_policy.sql"
Cohesion: 0.35
Nodes (10): idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule, idx_policy_param_set, idx_policy_set_org, policy_attachment, policy_exemption (+2 more)

### Community 162 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 164 - "registryStub"
Cohesion: 0.13
Nodes (5): registryStub, CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 165 - "webhook_test.go"
Cohesion: 0.31
Nodes (9): DeleteWebhook(), SyncWebhook(), newHookServer(), TestDeleteWebhookTreats404AsRemoved(), TestGitHubWebhookCreate(), TestGitHubWebhookUpdateAndDelete(), TestGitLabWebhookCreate(), TestGitLabWebhookDelete() (+1 more)

### Community 166 - "policyStub"
Cohesion: 0.11
Nodes (4): policyStub, CreatePolicySetParams, PolicySet, UpdatePolicySetParams

### Community 167 - "net/http.Handler"
Cohesion: 0.07
Nodes (20): authorization, requireUUIDParams(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail(), withAuthorization(), writePermissionDenied(), NewNotification() (+12 more)

### Community 168 - "notificationSendAPI"
Cohesion: 0.06
Nodes (54): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+46 more)

### Community 171 - "metricsSource"
Cohesion: 0.21
Nodes (4): metricsSource, fakeStats, StatsSource, CountJobsByStatusRow

### Community 172 - "Metrics"
Cohesion: 0.15
Nodes (3): Metrics, DeliveryMetrics, deliveryRecorder

### Community 174 - "log/slog.Logger"
Cohesion: 0.30
Nodes (6): shutdownTelemetryWith(), startScheduler(), waitFor(), NewDispatcher(), Dispatcher, JobQueue

### Community 176 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 177 - "grantsAPI"
Cohesion: 0.31
Nodes (10): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName(), TestWorkspaceAccessCreateWithoutNameConflicts() (+2 more)

### Community 179 - ".RefreshAll"
Cohesion: 0.38
Nodes (8): redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails(), TestRefreshModuleSkipsCollidingVersions()

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 183 - ".server"
Cohesion: 0.33
Nodes (7): fakeHooks, TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook(), TestWebhookEventTemplateOutsideOrganizationIsRejected(), webhookWriteStub()

### Community 185 - "policy_evaluation"
Cohesion: 0.70
Nodes (4): idx_eval_job, idx_eval_job_step, policy_evaluation, policy_override

### Community 187 - "Deps"
Cohesion: 0.25
Nodes (4): Locker, Deps, fakeLocker, JobLocker

### Community 189 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.32
Nodes (6): requestLogger(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TraceID()

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "Refresher"
Cohesion: 0.38
Nodes (3): isUniqueViolation(), NewRefresher(), Refresher

### Community 195 - "query.go"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 197 - "encoding/json.RawMessage"
Cohesion: 0.40
Nodes (5): nestedDocument, policyViolation, parseOPAResult(), parseViolations(), TestParseOPAResult()

### Community 198 - "validateEndpoint"
Cohesion: 0.33
Nodes (5): disallowedDestination(), blockedAddress(), TestBlockedAddressRanges(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint()

### Community 199 - "Ssh"
Cohesion: 0.14
Nodes (4): sshAgentStub, CreateSSHKeyParams, Ssh, UpdateSSHKeyParams

### Community 200 - "Deps"
Cohesion: 0.33
Nodes (3): Deps, fakePinger, Pinger

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 204 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 229 - "Repository"
Cohesion: 0.40
Nodes (4): optional(), githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 231 - "TeamToken"
Cohesion: 0.09
Nodes (20): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService() (+12 more)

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

### Community 254 - "loadPage"
Cohesion: 0.24
Nodes (3): DB, failingDB, loadPage()

### Community 257 - "storage.Backend"
Cohesion: 0.10
Nodes (14): Validator, Config, Storage, Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log (+6 more)

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 261 - "Review Focus"
Cohesion: 0.33
Nodes (6): Review Focus, Task 2: Cipher and envelope, Task 4: Backfill queries, Task 5: Backfill implementation, Task 7: Documentation and graph, Task 8: Verification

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
Cohesion: 0.11
Nodes (29): jwksServer, dexFixture, decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGroups(), TestVCSDiscoveryRejectsBadRequests(), TestVCSDiscoveryRepositoriesAndBranches() (+21 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "Team"
Cohesion: 0.13
Nodes (4): teamStub, fakeOrganizationStore, CreateTeamParams, UpdateTeamParams

### Community 276 - "getJSON"
Cohesion: 0.18
Nodes (6): getJSON(), Branch, BranchPage, github, Group, RepositoryPage

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - ".Query"
Cohesion: 0.05
Nodes (17): GetWorkspaceByNameParams, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow, ListSSHKeySecretsAfterParams (+9 more)

### Community 279 - "New"
Cohesion: 0.21
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 284 - "newTestExecutor"
Cohesion: 0.18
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

### Community 299 - "stubQuerier"
Cohesion: 0.16
Nodes (4): Content, CreateContentParams, UpdateContentStatusParams, stubQuerier

### Community 305 - "Job"
Cohesion: 0.13
Nodes (3): ApproveJobParams, GetJobByWorkspaceAndTriggerParams, UpdateJobPlanChangesParams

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
- **127 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `API` to `WriteError`, `net/http.Handler`, `Deps`, `ModuleVersion`, `net/http.Request`, `net/http.ResponseWriter`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.0642593671131819 - nodes in this community are weakly interconnected._
- **Why does `Querier` connect `Querier` to `net/http.ResponseWriter`, `collectionStub`, `New`, `encryptedStore`, `Vc`, `History`, `newTestAPI`, `dispatcherStore`, `api/main.go`, `store.Step`, `newRegistryStub`, `store.Project`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `testing.T`, `Pat`, `federatedStub`, `NewCipher`, `servePolicy`, `.Exec`, `Tag`, `Authenticate`, `github.com/aminbenmansour/terrakube-go/internal/rsql.Node`, `Deps`, `PolicyEvaluation`, `Module`, `Tag`, `Version`, `Action`, `Globalvar`, `vcsTestAPI`, `PolicyExemption`, `fakeQuerier`, `Schedule`, `ModuleVersion`, `Organization`, `store.Workspace`, `Implementation`, `workspaceStub`, `PolicySetParameter`, `.CreateProject`, `Template`, `Collection`, `PolicyAttachment`, `WebhookEvent`, `Variable`, `Job`, `.EnqueueJob`, `Agent`, `context.Context`, `registryStub`, `policyStub`, `net/http.Handler`, `notificationSendAPI`, `Dispatcher`, `metricsSource`, `log/slog.Logger`, `.QueryRow`, `.CreateNotificationConfiguration`, `stubQuerier`, `SetWorkspaceLastJobParams`, `Deps`, `TempArchive`, `PolicyOverride`, `Refresher`, `.fire`, `Ssh`, `.Verify`, `ListNotificationDeliveriesByWorkspaceRow`, `.AddNotificationConfigurationTemplate`, `.CountEnabledRunTriggersBySource`, `.CreateWebhook`, `.NotificationOutboxExistsForWorkspace`, `.UpdateWebhook`, `.DeleteExpiredCliAuthSessions`, `RunTriggerEvent`, `FailStuckRunTriggerEventsParams`, `.ReclaimStuckRunTriggerEvents`, `RecordRunTriggerEventParams`, `DeleteWebhookDeliveryParams`, `GetArchiveRow`, `.RecordWebhookDelivery`, `.SetJobOverrideSource`, `.StampTeamTokenLastUsed`, `.UpdateHistoryOutput`, `.UpdateWorkspacePolicyCompliance`, `.ListPolicySetsForWorkspace`, `.SetGlobalVariableSecret`, `.SetNotificationSecret`, `.SetSSHKeySecret`, `TeamToken`, `.SetVariableSecret`, `.SetVCSSecrets`, `.ClearWorkspaceVCS`, `.DeleteAccess`, `.DeleteAgent`, `.DeleteCollection`, `.DeleteFederated`, `.DeleteGlobalVariable`, `.DeleteImplementation`, `.DeleteItem`, `.DeleteJob`, `.DeleteNotificationConfiguration`, `.DeleteNotificationTrigger`, `.DeleteOrganization`, `.DeletePolicyExemption`, `.DeleteProjectAccess`, `.DeleteProvider`, `.DeleteProviderVersion`, `.DeleteReference`, `.DeleteSSHKey`, `storage.Backend`, `.DeleteTeam`, `.DeleteWebhook`, `.DenyCliAuthSession`, `.FailCliAuthSession`, `.IncrementModuleDownloadQuantity`, `.PruneWebhookDeliveries`, `.SoftDeleteWorkspace`, `Team`, `.Query`, `newTestExecutor`, `stubQuerier`, `Job`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.05702479338842975 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `API` to `upstreamCapture`, `WriteError`, `runTriggerAPI`, `net/http.Handler`, `notificationSendAPI`, `newRegistryStub`, `vcsTestAPI`, `Deps`, `newTestAPI`, `testing.T`, `.server`, `net/http.Request`, `NewCipher`, `net/http.ResponseWriter`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._