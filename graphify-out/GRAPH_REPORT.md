# Graph Report - terrakube-go  (2026-12-10)

## Corpus Check
- 791 files · ~426,184 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7088 nodes · 34444 edges · 274 communities (183 shown, 91 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5378 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `cc863e83`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- .Query
- NewCipher
- 0001_core.sql
- store.Globalvar
- github.com/99designs/gqlgen/graphql.Marshaler
- Schedule
- newFixture
- New
- .registryOrganization
- stubQuerier
- Job
- jobs
- net/http/httptest.ResponseRecorder
- stubQuerier
- Flags
- New
- sqlc Generation Config
- .fetch
- .GetWorkspace
- upstreamCapture
- store.Action
- New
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
- Job
- .cloneConfiguration
- collectionStub
- models_gen.go
- getJSON
- Go Module Definition
- newDispatcher
- testing.T
- Pat
- executor-e2e.sh
- FederatedClaim
- graphql/collections.go
- logSink
- package.json
- Contributing Guide
- stringPtr
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- github.com/aminbenmansour/terrakube-go/internal/store.Step
- NewContext
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- IssuerKeys
- Dispatcher
- ParseRSQL
- sshAgentStub
- RepoWebhook
- Tag
- where_test.go
- organization
- generated.go
- newRegistryStub
- graphql/models.go
- deliver_test.go
- Deps
- newExecutionContext
- fakeQuerier
- REST contract, captured from upstream
- pat.py
- ListSpec
- addDestination
- .Query
- Ssh
- Kubernetes
- Import and export
- Handler
- webhookWriteStub
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- Webhook
- environment
- seedPolicyJob
- New
- vcsStub
- newTestService
- plan.go
- Federated
- Security policy
- Querier
- CliAuthSession
- ui-rest-inventory.sh
- githubApp
- fake-terraform.sh
- Team
- parser
- listQuery
- Service
- .CreateNotificationConfiguration
- ui-smoke.sh
- Repository
- inspect.go
- registryStub
- capture.sh
- 0008_action.sql
- newService
- .EnqueueJob
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- New
- ._Project
- steps
- JobConnection
- github.com/aminbenmansour/terrakube-go/internal/store.Webhook
- doJSON
- NotificationConfigurationConnection
- policyStub
- newStubStore
- time.Time
- net/http.Request
- PolicyEvaluation
- 0005_graphql_entities.sql
- Handler
- 0029_provider_module.sql
- vcs
- time.Duration
- where.go
- 0030_policy.sql
- opabinary_test.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- New
- telemetry_test.go
- Workspacetag
- query.go
- newService
- parser
- ui.go
- transientError
- .build
- Event
- Address
- net/http.Handler
- WorkspaceTagConnection
- Metrics
- Threat model
- go_pkg_reflect
- .node
- Service
- assertSameDocumentShape
- policy_evaluation
- address
- vcsStub
- RSQL filters in SQL — design
- workspaceTagBindings
- ParsePage
- WebhookEvent
- 0009_collection.sql
- Load
- releases_test.go
- getJSON
- Secret encryption at rest — design
- context.Context
- .QueryRow
- Refresher
- tarGzEntries
- Content
- Access
- fakeStore
- NewShared
- TeamToken
- AccessConnection
- SendCommitStatus
- renderChangesTable
- workspace_run_trigger
- webhook
- Observability
- PolicyOverride
- clilogin/handler_test.go
- log/slog.Logger
- 0016_cli_auth_session.sql
- fakeStore
- 0031_federated.sql
- newJWKSServer
- steps
- branch.go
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
2. `Querier` - 408 edges
3. `Queries` - 368 edges
4. `API` - 345 edges
5. `New()` - 220 edges
6. `WriteError()` - 199 edges
7. `stubQuerier` - 189 edges
8. `param()` - 117 edges
9. `Job` - 111 edges
10. `ParseFieldsets()` - 110 edges

## Surprising Connections (you probably didn't know these)
- `Task 2: Store list builder and resource specs` --references--> `Tag`  [INFERRED]
  docs/superpowers/plans/2026-11-25-rsql-sql-filters.md → internal/store/models.go
- `Secret Encryption at Rest Implementation Plan` --references--> `Querier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/store/querier.go
- `Task 3: Transparent store decorator` --references--> `Querier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/store/querier.go
- `Task 2: Serve archived logs from `/tfoutput/v1`` --references--> `Storage`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/config/config.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (274 total, 91 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (30): BlockingReason(), configurationVersionResource(), policyCheckResource(), approvalGateStatus(), failedJobStatus(), optionalJSONList(), parseRunID(), stepStatusTFE() (+22 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (76): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+68 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - ".Query"
Cohesion: 0.05
Nodes (17): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+9 more)

### Community 4 - "NewCipher"
Cohesion: 0.04
Nodes (109): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, main(), run() (+101 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "store.Globalvar"
Cohesion: 0.14
Nodes (3): globalVarStub, variableStore, Globalvar

### Community 8 - "Schedule"
Cohesion: 0.06
Nodes (9): scheduleStub, templateStub, newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI(), CreateScheduleParams, Schedule, Template (+1 more)

### Community 9 - "newFixture"
Cohesion: 0.09
Nodes (35): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+27 more)

### Community 10 - "New"
Cohesion: 0.08
Nodes (43): prBranchAllowed(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID(), nonEmptyPtr(), runActor() (+35 more)

### Community 11 - ".registryOrganization"
Cohesion: 0.21
Nodes (6): providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), organizationPermissions(), organizationResource(), Organization

### Community 12 - "stubQuerier"
Cohesion: 0.03
Nodes (4): stubQuerier, sharedWebhookProvider(), NotificationTrigger, Webhook

### Community 13 - "Job"
Cohesion: 0.05
Nodes (46): Executor, logSink, policyResult, policySummary, policyViolation, preparedWorkspace, redactor, jobAddressArguments() (+38 more)

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (64): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+56 more)

### Community 17 - "stubQuerier"
Cohesion: 0.06
Nodes (5): CreateArchiveParams, GetStepByJobAndNumberParams, SetJobVariablesParams, TempArchive, stubQuerier

### Community 18 - "Flags"
Cohesion: 0.10
Nodes (40): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 3: `/access-token/v1` permission endpoints, Task 4: Record the contract, canManageCollection() (+32 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (77): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+69 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - ".fetch"
Cohesion: 0.23
Nodes (7): nestedDocument, effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 23 - "upstreamCapture"
Cohesion: 0.15
Nodes (23): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+15 more)

### Community 24 - "store.Action"
Cohesion: 0.13
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "New"
Cohesion: 0.15
Nodes (20): New(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope(), TestGetStepLogRequiresToken(), TestGetStepLogReturnsArchivedOutput() (+12 more)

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
Cohesion: 0.07
Nodes (56): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+48 more)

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
Cohesion: 0.08
Nodes (54): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+46 more)

### Community 45 - "Job"
Cohesion: 0.15
Nodes (32): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+24 more)

### Community 46 - ".cloneConfiguration"
Cohesion: 0.22
Nodes (9): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), gitEnv(), gitSource(), isConfigurationTarball(), normalizeGitURL(), runGit() (+1 more)

### Community 47 - "collectionStub"
Cohesion: 0.04
Nodes (4): collectionStub, Collection, Item, Reference

### Community 48 - "models_gen.go"
Cohesion: 0.09
Nodes (8): NotificationTriggerConnection, NotificationTriggerEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query, Subscription, TemplateConnection

### Community 49 - "getJSON"
Cohesion: 0.19
Nodes (9): azureBranch(), azureEventTypes(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), bitbucketEvents(), azure, azureRepo (+1 more)

### Community 51 - "newDispatcher"
Cohesion: 0.13
Nodes (22): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling() (+14 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (160): serveTeamTokens(), TestTeamTokenCreatePassesTheRequestAndReturnsTheToken(), TestTeamTokenCreateRejectsNonMembersAndBadInput(), TestTeamTokenDeleteMapsErrors(), TestTeamTokenListIsAccepted(), TestTeamTokensAnswer503WithoutAService(), TestAuthMiddleware(), TestCreateOrganization() (+152 more)

### Community 53 - "Pat"
Cohesion: 0.17
Nodes (5): fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "FederatedClaim"
Cohesion: 0.18
Nodes (5): federatedStub, Store, CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 56 - "graphql/collections.go"
Cohesion: 0.18
Nodes (12): collectionSpec, page, accessEdges(), column(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), predicate() (+4 more)

### Community 57 - "logSink"
Cohesion: 0.07
Nodes (19): authorization, writeAccessTokenJSON(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail(), writePermissionDenied(), writePlainJSON(), registryLimit() (+11 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "stringPtr"
Cohesion: 0.16
Nodes (22): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+14 more)

### Community 62 - "github.com/aminbenmansour/terrakube-go/internal/store.Step"
Cohesion: 0.06
Nodes (12): discoveryStub, reliabilityStore, statusQuerier, isCancelledStatus(), Publisher, publishingStore, stubQuerier, UpdateJobStatusParams (+4 more)

### Community 63 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.04
Nodes (80): Task 3: Record the state URL and fail on history errors, gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive() (+72 more)

### Community 67 - "Authenticate"
Cohesion: 0.07
Nodes (38): Deps, failingRow, graphQLResponse, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery() (+30 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "IssuerKeys"
Cohesion: 0.12
Nodes (9): DexValidator, IssuerKeys, Dex, Exchanger, fakeDex, contains(), stringSlice(), decodeJWKPart() (+1 more)

### Community 70 - "Dispatcher"
Cohesion: 0.06
Nodes (11): Dispatcher, fakeStore, Store, captureSteps(), dispatcherStore, fakeStore, CreateJobParams, CreateStepParams (+3 more)

### Community 71 - "ParseRSQL"
Cohesion: 0.21
Nodes (10): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+2 more)

### Community 73 - "RepoWebhook"
Cohesion: 0.14
Nodes (22): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+14 more)

### Community 75 - "where_test.go"
Cohesion: 0.38
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "generated.go"
Cohesion: 0.04
Nodes (19): ComplexityRoot, DirectiveRoot, NotificationConfigurationResolver, OrganizationResolver, ProjectConnection, ProjectEdge, ProjectResolver, QueryResolver (+11 more)

### Community 78 - "newRegistryStub"
Cohesion: 0.11
Nodes (30): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+22 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (35): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+27 more)

### Community 80 - "deliver_test.go"
Cohesion: 0.06
Nodes (47): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+39 more)

### Community 81 - "Deps"
Cohesion: 0.08
Nodes (18): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+10 more)

### Community 83 - "fakeQuerier"
Cohesion: 0.06
Nodes (8): nestedStub, encryptedStore, fakeQuerier, CreateVariableParams, NotificationConfiguration, UpdateVariableParams, Variable, Vc

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "ListSpec"
Cohesion: 0.21
Nodes (8): exists(), likePattern(), relate(), Compare, Op, Attr, Kind, ListSpec

### Community 89 - "addDestination"
Cohesion: 0.33
Nodes (15): strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+7 more)

### Community 90 - ".Query"
Cohesion: 0.05
Nodes (59): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+51 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.11
Nodes (20): Claims, Type, Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI(), TestExtractToken(), WithClaims() (+12 more)

### Community 95 - "webhookWriteStub"
Cohesion: 0.16
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 96 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.05
Nodes (6): jobStub, workspaceStub, policyStatus(), stubStore, stubQuerier, stubStore

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "seedPolicyJob"
Cohesion: 0.20
Nodes (5): Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 4: End-to-end coverage, docs and graph, seedPolicyJob()

### Community 100 - "New"
Cohesion: 0.09
Nodes (24): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+16 more)

### Community 101 - "vcsStub"
Cohesion: 0.08
Nodes (8): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams, sharedStub

### Community 102 - "newTestService"
Cohesion: 0.09
Nodes (28): AuthorizeRequest, fakeIssuer, fakeStore, TokenIssuer, TokenResponse, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier() (+20 more)

### Community 103 - "plan.go"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 104 - "Federated"
Cohesion: 0.24
Nodes (4): fakeStore, CreateFederatedParams, Federated, UpdateFederatedParams

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "Querier"
Cohesion: 0.02
Nodes (7): replay, createTestWorkspace(), MigrateWorkspaceProjectParams, Querier, Queries, RecordJobPRCommentParams, UpdateHistoryOutputParams

### Community 110 - "githubApp"
Cohesion: 0.26
Nodes (3): splitGitHubRepository(), githubApp, PullRequestInfo

### Community 114 - "Team"
Cohesion: 0.08
Nodes (4): teamStub, fakeOrganizationStore, OrganizationStore, Team

### Community 116 - "listQuery"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 117 - "Service"
Cohesion: 0.11
Nodes (8): Service, Store, cliRedirect(), hashCode(), randomToken(), sanitizeName(), IssueCliAuthCodeParams, SetCliAuthSessionIdentityParams

### Community 118 - ".CreateNotificationConfiguration"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 122 - "inspect.go"
Cohesion: 0.09
Nodes (36): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), parseHCLItems(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected() (+28 more)

### Community 123 - "registryStub"
Cohesion: 0.03
Nodes (25): registryStub, filterVersions(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, CreateImplementationParams (+17 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 127 - ".EnqueueJob"
Cohesion: 0.14
Nodes (11): fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, JobQueue, stubJobQueue (+3 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 139 - "New"
Cohesion: 0.26
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 143 - "github.com/aminbenmansour/terrakube-go/internal/store.Webhook"
Cohesion: 0.08
Nodes (10): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), vcsConnection(), isWebhookAtomicHref(), parseWebhookHref() (+2 more)

### Community 144 - "doJSON"
Cohesion: 0.11
Nodes (16): diffPaths(), TestBitbucketDiffPaths(), githubHeaders(), isDigits(), blockedAddress(), TestBlockedAddressRanges(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint() (+8 more)

### Community 146 - "policyStub"
Cohesion: 0.04
Nodes (6): policyStub, ListActivePolicyExemptionsParams, PolicyAttachment, PolicyExemption, PolicySet, PolicySetParameter

### Community 147 - "newStubStore"
Cohesion: 0.20
Nodes (32): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+24 more)

### Community 149 - "time.Time"
Cohesion: 0.07
Nodes (29): policyExemptionAttrs, bucket, Deps, fakePinger, limiter, Pinger, strPtr(), testLogger() (+21 more)

### Community 150 - "net/http.Request"
Cohesion: 0.06
Nodes (12): API, New(), param(), parseList(), strPtr(), unknownCollection(), withAuthorization(), NewNotification() (+4 more)

### Community 151 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "Handler"
Cohesion: 0.06
Nodes (34): staticVerifier, ClaimsFromContext(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), contextLock(), parseContextPatch() (+26 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 157 - "time.Duration"
Cohesion: 0.05
Nodes (17): waitFor(), captureLogPublisher, fakeQueue, JobQueue, LogPublisher, TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), isTransient() (+9 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "opabinary_test.go"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 163 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.07
Nodes (11): strPtr(), DeliveryMetrics, deliveryRecorder, Dispatcher, Store, sweepStore, FailStuckNotificationOutboxParams, NotificationOutbox (+3 more)

### Community 165 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 166 - "telemetry_test.go"
Cohesion: 0.31
Nodes (4): exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop()

### Community 168 - "query.go"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 169 - "newService"
Cohesion: 0.29
Nodes (9): dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret(), TestVerifyRejectsAnExpiredToken() (+1 more)

### Community 172 - "ui.go"
Cohesion: 0.20
Nodes (14): envConfig(), exists(), New(), get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound() (+6 more)

### Community 174 - ".build"
Cohesion: 0.18
Nodes (5): DB, failingDB, listArgs, afterString(), loadPage()

### Community 175 - "Event"
Cohesion: 0.29
Nodes (4): EventSource, fakeEvents, Bus, Event

### Community 176 - "Address"
Cohesion: 0.36
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 177 - "net/http.Handler"
Cohesion: 0.05
Nodes (59): Deps, handler, NewAccessToken(), expectPermissions(), serveAccessToken(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions() (+51 more)

### Community 179 - "Metrics"
Cohesion: 0.14
Nodes (4): metricsSource, fakeStats, Metrics, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 181 - "go_pkg_reflect"
Cohesion: 0.33
Nodes (6): OrderBy(), ParseSort(), TestOrderByRendersSQL(), TestParseSort(), TestParseSortRejectsUnknownField(), Order

### Community 183 - "Service"
Cohesion: 0.27
Nodes (6): Service, NewIssuerKeys(), audiences(), authorized(), claimsMatch(), claimValueMatches()

### Community 184 - "assertSameDocumentShape"
Cohesion: 1.00
Nodes (3): assertSameDocumentShape(), assertSameResourceShape(), sortedKeys()

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "workspaceTagBindings"
Cohesion: 0.24
Nodes (9): RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), identifierStringAttribute(), validateTagBindings(), workspaceTagBindings(), RequestRelationship, ResourceIdentifier (+1 more)

### Community 195 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 196 - "WebhookEvent"
Cohesion: 0.19
Nodes (6): globToRegex(), matchPaths(), pathRegex(), CreateWebhookEventParams, UpdateWebhookEventParams, WebhookEvent

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "Load"
Cohesion: 0.14
Nodes (24): Config, S3, Storage, Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst() (+16 more)

### Community 208 - "releases_test.go"
Cohesion: 0.16
Nodes (19): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+11 more)

### Community 209 - "getJSON"
Cohesion: 0.15
Nodes (7): getJSON(), ownerAndRepo(), bitbucket, Branch, BranchPage, Group, RepositoryPage

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 215 - "context.Context"
Cohesion: 0.03
Nodes (20): cleanupReadCloser, missingOrganizationStub, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, fakeLocker (+12 more)

### Community 218 - ".QueryRow"
Cohesion: 0.03
Nodes (11): ApproveJobParams, CreateOrganizationParams, FindReusablePlanPRCommentParams, GetArchiveRow, GetJobByWorkspaceAndTriggerParams, OrganizationNameTakenByOtherParams, SetJobAddressesParams, SetJobOverrideSourceParams (+3 more)

### Community 219 - "Refresher"
Cohesion: 0.10
Nodes (24): isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+16 more)

### Community 220 - "tarGzEntries"
Cohesion: 0.25
Nodes (11): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+3 more)

### Community 225 - "Access"
Cohesion: 0.06
Nodes (16): AccessTokenStore, Deps, fakeAccessTokenStore, contains(), ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace() (+8 more)

### Community 227 - "fakeStore"
Cohesion: 0.04
Nodes (15): artifactStore, historyStub, Dispatcher, fakeStore, CreateHistoryParams, FailStuckRunTriggerEventsParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams (+7 more)

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 231 - "TeamToken"
Cohesion: 0.12
Nodes (11): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken (+3 more)

### Community 235 - "SendCommitStatus"
Cohesion: 0.20
Nodes (10): retryableCommitStatus(), SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError() (+2 more)

### Community 242 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 269 - "log/slog.Logger"
Cohesion: 0.06
Nodes (33): Validator, shutdownTelemetryWith(), startScheduler(), cancelRunStore, Deps, captureJobs(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch() (+25 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.11
Nodes (24): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+16 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "branch.go"
Cohesion: 0.40
Nodes (4): matchesConfiguredBranch(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed()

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 729 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **91 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `.Query`, `NewCipher`, `store.Globalvar`, `github.com/aminbenmansour/terrakube-go/internal/auth.Identity`, `Schedule`, `stubQuerier`, `log/slog.Logger`, `Job`, `fakeStore`, `stubQuerier`, `policyStub`, `New`, `time.Time`, `.GetWorkspace`, `PolicyEvaluation`, `store.Action`, `New`, `api/main.go`, `.CreateNotificationTrigger`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `.ListAccessByWorkspaceAndNames`, `Workspacetag`, `.CreateProjectAccess`, `collectionStub`, `Address`, `net/http.Handler`, `Metrics`, `testing.T`, `Pat`, `FederatedClaim`, `stringPtr`, `github.com/aminbenmansour/terrakube-go/internal/store.Step`, `NewContext`, `vcsStub`, `NewLayout`, `WebhookEvent`, `Dispatcher`, `sshAgentStub`, `Tag`, `newRegistryStub`, `deliver_test.go`, `fakeQuerier`, `.Query`, `Refresher`, `.QueryRow`, `Ssh`, `Handler`, `Content`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `Access`, `Webhook`, `fakeStore`, `vcsStub`, `TeamToken`, `Federated`, `CliAuthSession`, `.CreateNotificationConfiguration`, `Team`, `Service`, `registryStub`, `PolicyOverride`, `.EnqueueJob`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.06472986748216106 - nodes in this community are weakly interconnected._
- **Why does `API` connect `net/http.Request` to `WriteError`, `Access`, `.registryOrganization`, `github.com/aminbenmansour/terrakube-go/internal/store.Webhook`, `net/http.Handler`, `logSink`, `registryStub`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.049783549783549784 - nodes in this community are weakly interconnected._
- **Why does `run()` connect `NewCipher` to `net/http.ResponseWriter`, `clilogin/handler_test.go`, `newFixture`, `New`, `log/slog.Logger`, `newJWKSServer`, `New`, `newStubStore`, `net/http.Request`, `New`, `api/main.go`, `New`, `ui.go`, `net/http.Handler`, `testing.T`, `NewContext`, `NewLayout`, `Authenticate`, `Load`, `deliver_test.go`, `releases_test.go`, `.Query`, `Refresher`, `Handler`, `webhookWriteStub`, `New`, `NewShared`, `newTestService`, `TeamToken`, `newService`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._