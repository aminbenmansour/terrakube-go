# Graph Report - terrakube-go  (2026-12-04)

## Corpus Check
- 731 files · ~372,725 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 6289 nodes · 30680 edges · 323 communities (210 shown, 113 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 4852 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a9aa3817`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- Queries
- 0001_core.sql
- collectionStub
- Handler
- .Exec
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
- Claims
- graphql/collections.go
- upstreamCapture
- Sweeper
- validateEndpoint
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
- storage.Backend
- newRegistryStub
- logSink
- store.Project
- failed
- Go Module Definition
- time.Duration
- testing.T
- Pat
- executor-e2e.sh
- federatedStub
- UpdateJobStatusParams
- NewCipher
- package.json
- Contributing Guide
- servePolicy
- context.Context
- models_gen.go
- stubQuerier
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- Load
- registryStub
- parser
- Resolver
- stubQuerier
- Secret encryption at rest — design
- store.Step
- organization
- where_test.go
- vcs/vcs.go
- graphql/models.go
- TestSetupExportsOneTraceAcrossAQueueHop
- auth.Identity
- backup.go
- Metrics
- REST contract, captured from upstream
- .streamStepLog
- pat.py
- streamEvents
- Template
- store.Access
- policyStub
- log/slog.Logger
- Kubernetes
- Import and export
- idsFrom
- UpdateWorkspaceParams
- .Exec
- Dispatcher
- environment
- cron.go
- Event
- stubQuerier
- newTestService
- plan.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- Security policy
- newService
- CliAuthSession
- Globalvar
- ui-rest-inventory.sh
- resolver
- fake-terraform.sh
- payload_test.go
- ._NotificationConfiguration
- Dispatcher
- deliver_test.go
- github.com/99designs/gqlgen/graphql.Marshaler
- New
- ui-smoke.sh
- TestFlagsFromRows
- newDispatcher
- clilogin/handler.go
- capture.sh
- 0008_action.sql
- newService
- Node
- ListSpec
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- NotificationTriggerConnection
- opabinary_test.go
- ProjectAccessConnection
- steps
- IssuerKeys
- getContext
- .CreateAccess
- Variable
- store.Module
- Version
- github_app_test.go
- API
- ResourceIdentifier
- 0005_graphql_entities.sql
- store.Workspace
- 0029_provider_module.sql
- releases_test.go
- WorkspaceRunTrigger
- fakeStore
- ui.go
- ui_test.go
- 0030_policy.sql
- runTriggerAPI
- jobContextResponse
- stubPATService
- store.PolicyExemption
- policyStub
- net/http.Handler
- AccessConnection
- store.ModuleVersion
- SortKey
- startScheduler
- transientError
- NotificationConfigurationConnection
- .cloneConfiguration
- tarGzEntries
- latestVersion
- New
- PolicyEvaluation
- Threat model
- newExecutionContext
- parser
- New
- policy_evaluation
- fakeQuerier
- .ListOrganizationIDsByGroupNames
- Ssh
- .QueryRow
- Federated
- store.Organization
- RSQL filters in SQL — design
- Implementation
- store.Querier
- store.WebhookEvent
- Review Focus
- sshAgentStub
- encryptedStore
- 0009_collection.sql
- .CreateProjectAccess
- newTestExecutor
- Secret key rotation — design
- .CreateProject
- PolicyAttachment
- PolicySetParameter
- Cipher
- stubStore
- fakeStore
- listQuery
- .CreateOrganization
- WorkspaceTagConnection
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- .handle
- stubQuerier
- fakeStore
- Action
- .notifyPolicyViolations
- .CreateNotificationTrigger
- SyncWebhook
- .listVCSRepositories
- .Decrypt
- backfillVCS
- TempArchive
- PolicyOverride
- .PublishCapped
- Repository
- newRedactor
- TeamToken
- backfillGlobalVariables
- backfillNotifications
- backfillVariables
- .createVCS
- UpdateStepOutputParams
- Deps
- workspaceQuery
- ParsePage
- .AddNotificationConfigurationTemplate
- .UpdateJobOutput
- workspace_run_trigger
- .Ping
- vcsTestAPI
- FailStuckRunTriggerEventsParams
- webhook
- .ReclaimStuckRunTriggerEvents
- notification_outbox
- DeleteWebhookDeliveryParams
- .ListNotificationSecretsAfter
- Observability
- .ListVariableSecretsAfter
- .ListVCSSecretsAfter
- .RecordWebhookDelivery
- tfstate.Layout
- .UpdateHistoryOutput
- actionFilter
- clilogin/handler_test.go
- discoveryStub
- buildModuleArchive
- .ListSSHKeySecrets
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
- Team
- getJSON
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
- seedPolicyJob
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
2. `Queries` - 341 edges
3. `API` - 321 edges
4. `New()` - 223 edges
5. `WriteError()` - 193 edges
6. `stubQuerier` - 171 edges
7. `param()` - 117 edges
8. `ParseFieldsets()` - 110 edges
9. `WriteResource()` - 87 edges
10. `stubQuerier` - 79 edges

## Surprising Connections (you probably didn't know these)
- `Self-review` --references--> `SortKey`  [INFERRED]
  docs/superpowers/plans/2026-11-25-rsql-sql-filters.md → internal/store/list.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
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

## Communities (323 total, 113 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.08
Nodes (24): WriteResource(), BlockingReason(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), parseRunID(), stepStatusTFE(), stepStatusValue() (+16 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (68): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, policySetAttrs, policySetParameterAttrs (+60 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 4 - "Queries"
Cohesion: 0.11
Nodes (6): CountJobsByStatusRow, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListSSHKeySecretsAfterParams, ListSSHKeySecretsAfterRow, Queries

### Community 5 - "0001_core.sql"
Cohesion: 0.11
Nodes (25): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, project, project_organization_idx, step (+17 more)

### Community 6 - "collectionStub"
Cohesion: 0.06
Nodes (9): collectionStub, Collection, CreateCollectionParams, CreateItemParams, CreateReferenceParams, Item, Reference, UpdateCollectionParams (+1 more)

### Community 7 - "Handler"
Cohesion: 0.22
Nodes (7): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), sharedIDsContain(), Handler

### Community 8 - ".Exec"
Cohesion: 0.12
Nodes (6): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams, SetWorkspaceLastJobParams

### Community 9 - "newFixture"
Cohesion: 0.07
Nodes (42): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+34 more)

### Community 10 - "New"
Cohesion: 0.10
Nodes (24): globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID(), nonEmptyPtr() (+16 more)

### Community 11 - "store.Webhook"
Cohesion: 0.13
Nodes (7): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref()

### Community 13 - "Executor"
Cohesion: 0.21
Nodes (4): Executor, isCancelledStatus(), TestBinarySelection(), baseEnvironment()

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
Cohesion: 0.09
Nodes (6): artifactStore, historyStub, CreateHistoryParams, GetArchiveRow, GetHistoryBeforeParams, stubStore

### Community 18 - "Flags"
Cohesion: 0.11
Nodes (39): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canManageCollection(), canManageJob() (+31 more)

### Community 19 - "newTestAPI"
Cohesion: 0.05
Nodes (69): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+61 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "Claims"
Cohesion: 0.13
Nodes (18): Claims, Type, TestIdentityRoundTripsThroughContext(), WithIdentity(), ClaimsFromContext(), Classify(), ExtractToken(), TestClassify() (+10 more)

### Community 22 - "graphql/collections.go"
Cohesion: 0.11
Nodes (21): collectionSpec, listArgs, page, accessEdges(), afterString(), column(), jobEdges(), notificationConfigurationEdges() (+13 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "Sweeper"
Cohesion: 0.33
Nodes (6): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper

### Community 25 - "validateEndpoint"
Cohesion: 0.33
Nodes (5): disallowedDestination(), blockedAddress(), TestBlockedAddressRanges(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint()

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
Nodes (62): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+54 more)

### Community 31 - "Link"
Cohesion: 0.07
Nodes (61): actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource(), globalVarResource() (+53 more)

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

### Community 44 - "storage.Backend"
Cohesion: 0.06
Nodes (16): cleanupReadCloser, S3, failingBackend, failingKeyBackend, memoryBackend, cleanKey(), pathClean(), TestCleanKey() (+8 more)

### Community 45 - "newRegistryStub"
Cohesion: 0.14
Nodes (24): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+16 more)

### Community 46 - "logSink"
Cohesion: 0.18
Nodes (12): logSink, policyResult, policySummary, policyViolation, applyPolicyExemptions(), finalizePolicyResult(), parseOPAResult(), parseViolations() (+4 more)

### Community 47 - "store.Project"
Cohesion: 0.16
Nodes (7): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), fakeOrganizationStore, fakeWorkspaceStore

### Community 49 - "failed"
Cohesion: 0.21
Nodes (7): splitGitHubRepository(), doJSON(), failed(), githubOwnerAndRepo(), githubApp, gitlab, WebhookSpec

### Community 51 - "time.Duration"
Cohesion: 0.10
Nodes (8): fakeQueue, JobQueue, envDuration(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff(), TestBackoffGrowsAndCaps()

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (154): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+146 more)

### Community 53 - "Pat"
Cohesion: 0.17
Nodes (5): fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "federatedStub"
Cohesion: 0.15
Nodes (4): federatedStub, CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 56 - "UpdateJobStatusParams"
Cohesion: 0.10
Nodes (7): jobStub, cancelRunStore, statusQuerier, captureJobs(), publishingStore, stubQuerier, UpdateJobStatusParams

### Community 57 - "NewCipher"
Cohesion: 0.05
Nodes (78): main(), run(), connect(), main(), run(), main(), run(), main() (+70 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "servePolicy"
Cohesion: 0.19
Nodes (20): TestContractWorkspaceAndRunEnvelopes(), policyCheckOutput(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck() (+12 more)

### Community 62 - "models_gen.go"
Cohesion: 0.06
Nodes (10): ComplexityRoot, JobConnection, JobEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query, Subscription (+2 more)

### Community 63 - "stubQuerier"
Cohesion: 0.06
Nodes (8): tagStub, CreateTagParams, CreateWorkspaceTagParams, GetTagByNameParams, Tag, UpdateTagParams, UpdateWorkspaceTagValueParams, Workspacetag

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.07
Nodes (59): Task 3: Record the state URL and fail on history errors, gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive() (+51 more)

### Community 67 - "Authenticate"
Cohesion: 0.07
Nodes (36): Deps, EventSource, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller() (+28 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "Load"
Cohesion: 0.14
Nodes (22): Config, Storage, Task 2: Serve archived logs from `/tfoutput/v1`, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64() (+14 more)

### Community 70 - "registryStub"
Cohesion: 0.13
Nodes (5): registryStub, CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 71 - "parser"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 72 - "Resolver"
Cohesion: 0.14
Nodes (6): DB, failingDB, ProjectResolver, Resolver, TestOwnerRule(), loadPage()

### Community 74 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 75 - "store.Step"
Cohesion: 0.11
Nodes (4): reliabilityStore, captureSteps(), GetStepByJobAndNumberParams, UpdateStepStatusParams

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "where_test.go"
Cohesion: 0.19
Nodes (12): likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField() (+4 more)

### Community 78 - "vcs/vcs.go"
Cohesion: 0.19
Nodes (16): newGitHubApp(), TestGitLabDiscovery(), TestProviderForRefusesALoopbackAPIURL(), baseURL(), Branches(), Test(), providerError(), providerFor() (+8 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.18
Nodes (8): requestLogger(), Extract(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TraceID(), carrier

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (18): AccessTokenStore, Deps, groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, TeamTokenService, fakeVerifier (+10 more)

### Community 82 - "backup.go"
Cohesion: 0.10
Nodes (33): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+25 more)

### Community 83 - "Metrics"
Cohesion: 0.15
Nodes (3): Metrics, DeliveryMetrics, deliveryRecorder

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - ".streamStepLog"
Cohesion: 0.12
Nodes (15): compareStreamIDs(), isTerminal(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey(), TestCompareStreamIDs() (+7 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "streamEvents"
Cohesion: 0.19
Nodes (5): SubscriptionResolver, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 88 - "Template"
Cohesion: 0.07
Nodes (9): runTriggerStub, scheduleStub, templateStub, CreateScheduleParams, CreateTemplateParams, Schedule, Template, UpdateScheduleParams (+1 more)

### Community 90 - "policyStub"
Cohesion: 0.08
Nodes (37): zipNames(), blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), parseHCLItems(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks() (+29 more)

### Community 91 - "log/slog.Logger"
Cohesion: 0.19
Nodes (13): shutdownTelemetryWith(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+5 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "idsFrom"
Cohesion: 0.11
Nodes (9): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, ResolverRoot, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom() (+1 more)

### Community 97 - "Dispatcher"
Cohesion: 0.12
Nodes (8): JobQueue, NewDispatcher(), Inject(), Dispatcher, JobQueue, RunTriggerEvent, stubJobQueue, stubQueue

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "cron.go"
Cohesion: 0.24
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 100 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 101 - "stubQuerier"
Cohesion: 0.14
Nodes (5): Content, CreateContentParams, UpdateContentStatusParams, UpdateWorkspacePolicyComplianceParams, stubQuerier

### Community 102 - "newTestService"
Cohesion: 0.11
Nodes (23): AuthorizeRequest, Exchanger, fakeDex, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect() (+15 more)

### Community 103 - "plan.go"
Cohesion: 0.19
Nodes (19): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+11 more)

### Community 104 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.06
Nodes (14): policyNotifyStore, backoff(), strPtr(), Dispatcher, dispatcherStore, Store, sweepStore, FailStuckNotificationOutboxParams (+6 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 107 - "CliAuthSession"
Cohesion: 0.09
Nodes (15): fakeStore, Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+7 more)

### Community 108 - "Globalvar"
Cohesion: 0.12
Nodes (5): globalVarStub, variableStore, CreateGlobalVariableParams, Globalvar, UpdateGlobalVariableParams

### Community 110 - "resolver"
Cohesion: 0.18
Nodes (7): executable(), normalizeArch(), normalizeOS(), Resolve(), fakeStorage, resolver, sweepStorage

### Community 113 - "payload_test.go"
Cohesion: 0.20
Nodes (27): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+19 more)

### Community 115 - "Dispatcher"
Cohesion: 0.20
Nodes (11): NewDispatcher(), strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt() (+3 more)

### Community 116 - "deliver_test.go"
Cohesion: 0.07
Nodes (47): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+39 more)

### Community 118 - "New"
Cohesion: 0.06
Nodes (30): Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 4: End-to-end coverage, docs and graph, Deps, Pinger (+22 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "TestFlagsFromRows"
Cohesion: 0.52
Nodes (7): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, WorkspaceStore

### Community 121 - "newDispatcher"
Cohesion: 0.12
Nodes (23): fakeQueue, strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies() (+15 more)

### Community 123 - "clilogin/handler.go"
Cohesion: 0.21
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "newService"
Cohesion: 0.13
Nodes (15): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService() (+7 more)

### Community 127 - "Node"
Cohesion: 0.16
Nodes (3): stubLists, Node, Lister

### Community 128 - "ListSpec"
Cohesion: 0.15
Nodes (10): exists(), likePattern(), relate(), And, Compare, Op, Or, Attr (+2 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 139 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "IssuerKeys"
Cohesion: 0.08
Nodes (17): DexValidator, IssuerKeys, Dex, Service, contains(), stringSlice(), decodeJWKPart(), NewIssuerKeys() (+9 more)

### Community 143 - "getContext"
Cohesion: 0.31
Nodes (11): NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation(), TestContextUnknownJobIsNotFound(), TestContextWithoutEvaluationIsPending() (+3 more)

### Community 145 - "Variable"
Cohesion: 0.12
Nodes (4): nestedStub, CreateVariableParams, UpdateVariableParams, Variable

### Community 146 - "store.Module"
Cohesion: 0.13
Nodes (4): refreshStore, CreateModuleParams, GetModuleByOrganizationAndNameParams, UpdateModuleParams

### Community 147 - "Version"
Cohesion: 0.14
Nodes (4): CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 149 - "github_app_test.go"
Cohesion: 0.19
Nodes (23): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+15 more)

### Community 150 - "API"
Cohesion: 0.06
Nodes (14): API, notificationConfigurationAttrs, New(), param(), parseList(), unknownCollection(), projectAccessResource(), decodeNotificationConfigurationAttrs() (+6 more)

### Community 151 - "ResourceIdentifier"
Cohesion: 0.29
Nodes (5): nestedDocument, RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "store.Workspace"
Cohesion: 0.12
Nodes (4): workspaceStub, CreateWorkspaceParams, UpdateWorkspaceParams, workspaceWithTags

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.24
Nodes (12): vcs, vcs_organization_idx, idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version (+4 more)

### Community 155 - "releases_test.go"
Cohesion: 0.40
Nodes (8): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesTheLastCopyWhenTheUpstreamFails()

### Community 156 - "WorkspaceRunTrigger"
Cohesion: 0.15
Nodes (3): CreateRunTriggerParams, UpdateRunTriggerParams, WorkspaceRunTrigger

### Community 157 - "fakeStore"
Cohesion: 0.30
Nodes (16): strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+8 more)

### Community 158 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 160 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 161 - "0030_policy.sql"
Cohesion: 0.35
Nodes (10): idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule, idx_policy_param_set, idx_policy_set_org, policy_attachment, policy_exemption (+2 more)

### Community 162 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 163 - "jobContextResponse"
Cohesion: 0.33
Nodes (6): cachedOutputs, jobContextResponse, noChangePlan, policyEvaluationContext, structuredOutputStatus, terraformOutput

### Community 165 - "stubPATService"
Cohesion: 0.13
Nodes (16): policyExemptionAttrs, stubPATService, stubTeamTokens, bucket, limiter, timePtr(), decodeTicketSecret(), SignTicket() (+8 more)

### Community 166 - "store.PolicyExemption"
Cohesion: 0.13
Nodes (4): policySetChildren, CreatePolicyExemptionParams, ListActivePolicyExemptionsParams, UpdatePolicyExemptionParams

### Community 167 - "policyStub"
Cohesion: 0.16
Nodes (3): policyStub, CreatePolicySetParams, UpdatePolicySetParams

### Community 168 - "net/http.Handler"
Cohesion: 0.06
Nodes (27): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+19 more)

### Community 170 - "store.ModuleVersion"
Cohesion: 0.14
Nodes (4): moduleArchiveKey(), isUniqueViolation(), CreateModuleVersionParams, UpdateModuleVersionParams

### Community 172 - "startScheduler"
Cohesion: 0.18
Nodes (6): metricsSource, startScheduler(), waitFor(), fakeStats, StatsSource, Deps

### Community 175 - ".cloneConfiguration"
Cohesion: 0.13
Nodes (12): gitConfig, preparedWorkspace, TestGitSourceDetection(), TestSanitizeGitURL(), transient(), contentIDFromSource(), gitEnv(), gitSource() (+4 more)

### Community 176 - "tarGzEntries"
Cohesion: 0.22
Nodes (13): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+5 more)

### Community 177 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 178 - "New"
Cohesion: 0.49
Nodes (11): New(), githubSignature(), newStubStore(), post(), TestBranchAndPathMustMatchTheTrigger(), TestGitHubBadOrMissingSignatureIsRejected(), TestGitHubPushStartsRun(), TestGitLabPushRequiresTheToken() (+3 more)

### Community 179 - "PolicyEvaluation"
Cohesion: 0.31
Nodes (4): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetPolicyEvaluationStatusParams, UpsertPolicyEvaluationParams

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 184 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.36
Nodes (6): idx_eval_job, idx_eval_job_step, policy_evaluation, policy_override, idx_notification_outbox_status_created_date, idx_policy_evaluation_created_date

### Community 186 - "fakeQuerier"
Cohesion: 0.16
Nodes (3): fakeQuerier, CreateNotificationConfigurationParams, UpdateNotificationConfigurationParams

### Community 188 - "Ssh"
Cohesion: 0.16
Nodes (3): CreateSSHKeyParams, Ssh, UpdateSSHKeyParams

### Community 189 - ".QueryRow"
Cohesion: 0.14
Nodes (3): CountEnabledRunTriggersBySourceParams, CreateWebhookParams, UpdateWebhookParams

### Community 191 - "Federated"
Cohesion: 0.19
Nodes (5): fakeStore, Store, CreateFederatedParams, Federated, UpdateFederatedParams

### Community 192 - "store.Organization"
Cohesion: 0.14
Nodes (3): missingOrganizationStub, scopeIDs(), demoOrganizations()

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "Implementation"
Cohesion: 0.17
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 198 - "Review Focus"
Cohesion: 0.15
Nodes (14): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation, Task 6: Wiring and round-trip test (+6 more)

### Community 199 - "sshAgentStub"
Cohesion: 0.10
Nodes (3): sshAgentStub, Agent, CreateAgentParams

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 203 - "newTestExecutor"
Cohesion: 0.18
Nodes (13): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+5 more)

### Community 204 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 205 - ".CreateProject"
Cohesion: 0.18
Nodes (3): CreateProjectParams, GetProjectByNameParams, UpdateProjectParams

### Community 206 - "PolicyAttachment"
Cohesion: 0.21
Nodes (3): CreatePolicyAttachmentParams, PolicyAttachment, UpdatePolicyAttachmentParams

### Community 207 - "PolicySetParameter"
Cohesion: 0.21
Nodes (3): CreatePolicySetParameterParams, PolicySetParameter, UpdatePolicySetParameterParams

### Community 208 - "Cipher"
Cohesion: 0.36
Nodes (12): envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue(), rotateVariables(), rotateVCS() (+4 more)

### Community 211 - "listQuery"
Cohesion: 0.17
Nodes (10): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+2 more)

### Community 215 - ".handle"
Cohesion: 0.18
Nodes (4): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus()

### Community 218 - "Action"
Cohesion: 0.17
Nodes (4): actionStub, Action, CreateActionParams, UpdateActionParams

### Community 219 - ".notifyPolicyViolations"
Cohesion: 0.31
Nodes (4): confinedDir(), derefString(), policyLibDir(), TestConfinedDir()

### Community 221 - "SyncWebhook"
Cohesion: 0.31
Nodes (9): DeleteWebhook(), SyncWebhook(), newHookServer(), TestDeleteWebhookTreats404AsRemoved(), TestGitHubWebhookCreate(), TestGitHubWebhookUpdateAndDelete(), TestGitLabWebhookCreate(), TestGitLabWebhookDelete() (+1 more)

### Community 225 - "backfillVCS"
Cohesion: 0.32
Nodes (4): backfillVCS(), encryptIfNeeded(), ListVCSSecretsRow, SetVCSSecretsParams

### Community 229 - "Repository"
Cohesion: 0.40
Nodes (4): optional(), githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 230 - "newRedactor"
Cohesion: 0.29
Nodes (6): redactor, TestLogSinkRedactsSecrets(), TestNilRedactorIsSafe(), TestRedactorPrefersLongestValue(), TestRedactorReplacesSensitiveValues(), newRedactor()

### Community 231 - "TeamToken"
Cohesion: 0.17
Nodes (5): CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore, Store

### Community 232 - "backfillGlobalVariables"
Cohesion: 0.38
Nodes (3): backfillGlobalVariables(), ListGlobalVariableSecretsRow, SetGlobalVariableSecretParams

### Community 233 - "backfillNotifications"
Cohesion: 0.38
Nodes (3): backfillNotifications(), ListNotificationSecretsRow, SetNotificationSecretParams

### Community 234 - "backfillVariables"
Cohesion: 0.38
Nodes (3): backfillVariables(), ListVariableSecretsRow, SetVariableSecretParams

### Community 235 - ".createVCS"
Cohesion: 0.53
Nodes (4): strPtr(), strValue(), validVCSEnum(), vcsEnumOrDefault()

### Community 237 - "Deps"
Cohesion: 0.33
Nodes (3): Deps, fakeLocker, JobLocker

### Community 238 - "workspaceQuery"
Cohesion: 0.33
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 239 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 246 - "vcsTestAPI"
Cohesion: 0.67
Nodes (4): newVCSStub(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 250 - "notification_outbox"
Cohesion: 0.60
Nodes (5): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 257 - "tfstate.Layout"
Cohesion: 0.20
Nodes (4): Validator, Deps, JobQueue, Deps

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 263 - "buildModuleArchive"
Cohesion: 0.67
Nodes (3): buildModuleArchive(), validGitTag(), zipDirectory()

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.09
Nodes (30): fakeHooks, jwksServer, dexFixture, oidcServer, TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook() (+22 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "Team"
Cohesion: 0.11
Nodes (5): teamStub, contains(), contains(), CreateTeamParams, UpdateTeamParams

### Community 276 - "getJSON"
Cohesion: 0.22
Nodes (6): githubHeaders(), getJSON(), headerValue(), github, Group, RepositoryPage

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

### Community 305 - "seedPolicyJob"
Cohesion: 0.09
Nodes (5): seedPolicyJob(), ApproveJobParams, GetJobByWorkspaceAndTriggerParams, SetJobOverrideSourceParams, UpdateJobPlanChangesParams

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 624 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **113 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Queries` connect `Queries` to `collectionStub`, `.Exec`, `Vc`, `History`, `newTestAPI`, `api/main.go`, `.DenyCliAuthSession`, `Pat`, `federatedStub`, `NewCipher`, `context.Context`, `stubQuerier`, `registryStub`, `store.Step`, `Template`, `store.Access`, `UpdateWorkspaceParams`, `.Exec`, `Dispatcher`, `stubQuerier`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `CliAuthSession`, `Globalvar`, `store.ProjectAccess`, `Node`, `.CreateAccess`, `Variable`, `store.Module`, `Version`, `store.Workspace`, `WorkspaceRunTrigger`, `.ClaimCliAuthCode`, `store.PolicyExemption`, `policyStub`, `store.ModuleVersion`, `SortKey`, `PolicyEvaluation`, `fakeQuerier`, `.ListOrganizationIDsByGroupNames`, `Ssh`, `.QueryRow`, `Federated`, `store.Organization`, `Implementation`, `store.Querier`, `store.WebhookEvent`, `Review Focus`, `sshAgentStub`, `.CreateProjectAccess`, `.CreateProject`, `PolicyAttachment`, `PolicySetParameter`, `Cipher`, `fakeStore`, `.CreateOrganization`, `fakeStore`, `Action`, `.CreateNotificationTrigger`, `PolicySet`, `backfillVCS`, `TempArchive`, `PolicyOverride`, `TeamToken`, `backfillGlobalVariables`, `backfillNotifications`, `backfillVariables`, `UpdateStepOutputParams`, `.AddNotificationConfigurationTemplate`, `.DeleteExpiredCliAuthSessions`, `.FailCliAuthSession`, `.UpdateJobOutput`, `FailStuckRunTriggerEventsParams`, `.ReclaimStuckRunTriggerEvents`, `DeleteWebhookDeliveryParams`, `.ListNotificationSecretsAfter`, `.ListVariableSecretsAfter`, `.ListVCSSecretsAfter`, `.RecordWebhookDelivery`, `.UpdateHistoryOutput`, `.InsertNotificationOutbox`, `.ListSSHKeySecrets`, `.DeleteRunTrigger`, `.DeleteVCS`, `.PruneWebhookDeliveries`, `Team`, `seedPolicyJob`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.07595959595959596 - nodes in this community are weakly interconnected._
- **Why does `API` connect `API` to `WriteError`, `net/http.Handler`, `store.Webhook`, `.createVCS`, `auth.Identity`, `Link`, `api/main.go`, `.listVCSRepositories`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.0542432195975503 - nodes in this community are weakly interconnected._
- **Why does `openRotationTest()` connect `NewCipher` to `Queries`, `newTestAPI`, `testing.T`, `context.Context`, `api/main.go`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._