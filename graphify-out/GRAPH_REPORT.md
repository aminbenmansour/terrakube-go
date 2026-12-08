# Graph Report - terrakube-go  (2026-12-09)

## Corpus Check
- 768 files · ~407,472 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 6913 nodes · 33305 edges · 274 communities (192 shown, 82 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5231 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `6951864c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- collectionStub
- NewCipher
- 0001_core.sql
- .QueryRow
- Secret key rotation — design
- Dispatcher
- newFixture
- New
- Webhook
- Variable
- jobs
- net/http/httptest.ResponseRecorder
- ._Job
- stubQuerier
- Flags
- New
- sqlc Generation Config
- clilogin/handler.go
- Federated
- upstreamCapture
- store.Action
- store.History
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
- deliver_test.go
- newRegistryStub
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- plan.go
- ApplyWorkspaceGrants
- bitbucket
- Go Module Definition
- newFakeProvider
- testing.T
- Pat
- executor-e2e.sh
- FederatedClaim
- ._Project
- Job
- package.json
- Contributing Guide
- tfe_test.go
- context.Context
- store.ProjectAccess
- store.Tag
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- store.Organization
- Executor
- ParseRSQL
- .server
- Permissions
- Secret encryption at rest — design
- payload_test.go
- organization
- Service
- Module
- graphql/models.go
- ._WorkspaceTag
- Deps
- backup.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- REST contract, captured from upstream
- stubQuerier
- pat.py
- registryStub
- runTriggerAPI
- fakeStore
- commentFixture
- NewShared
- Kubernetes
- Import and export
- Handler
- RepoWebhook
- store.Step
- sshAgentStub
- environment
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- Claims
- github.com/aminbenmansour/terrakube-go/internal/storage.Backend
- newTestService
- stubStore
- graphql/collections.go
- Security policy
- newService
- store.Vc
- ui-rest-inventory.sh
- newTestExecutor
- fake-terraform.sh
- NotificationTriggerConnection
- io.Reader
- parser
- github.com/99designs/gqlgen/graphql.Marshaler
- tarGzEntries
- ui-smoke.sh
- doJSON
- newDispatcher
- payload_test.go
- .EnqueueJob
- capture.sh
- 0008_action.sql
- Review Focus
- Dispatcher
- store.Job
- compare.sh
- start.sh
- job
- .streamStepLog
- newFakeProvider
- TestSetupExportsOneTraceAcrossAQueueHop
- steps
- Querier
- where_test.go
- githubApp
- newStubStore
- applyChangesFromLog
- net/http.Request
- store.PolicyOverride
- 0005_graphql_entities.sql
- Handler
- 0029_provider_module.sql
- vcs
- rsql.Node
- Load
- ui.go
- loadPage
- 0030_policy.sql
- grantsAPI
- where.go
- .cloneConfiguration
- policyStub
- Schedule
- net/http.Handler
- dispatcherStore
- .listVCSRepositories
- Metrics
- transientError
- generated.go
- .ListOrganizationIDsByGroupNames
- WorkspaceNameTakenParams
- ParseRSQL
- IssuerKeys
- Threat model
- parseContextPatch
- .build
- Dispatcher
- policy_evaluation
- cron.go
- CliAuthSession
- ui_test.go
- query.go
- jobContextResponse
- Deps
- RSQL filters in SQL — design
- azure
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- New
- ParsePage
- NewPublicRegistry
- .CreateRepoWebhookDelivery
- 0009_collection.sql
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- releases_test.go
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- Cipher
- time.Duration
- store.Access
- Repository
- TeamToken
- time.Time
- renderChangesTable
- workspace_run_trigger
- notificationSendAPI
- webhook
- notification_outbox
- Observability
- ResourceIdentifier
- clilogin/handler_test.go
- .RefreshAll
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
- Team
- with
- content
- Runbook
- schedule
- image
- postgres
- 0028_team_token.sql
- integration
- executor-e2e
- SendCommitStatus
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
2. `Querier` - 403 edges
3. `Queries` - 357 edges
4. `API` - 336 edges
5. `New()` - 217 edges
6. `WriteError()` - 197 edges
7. `stubQuerier` - 182 edges
8. `param()` - 117 edges
9. `ParseFieldsets()` - 110 edges
10. `WriteResource()` - 88 edges

## Surprising Connections (you probably didn't know these)
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Secret Encryption at Rest Implementation Plan` --references--> `Querier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/store/querier.go
- `Task 3: Transparent store decorator` --references--> `Querier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/store/querier.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (274 total, 82 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (26): BlockingReason(), configurationVersionResource(), policyCheckResource(), approvalGateStatus(), failedJobStatus(), parseRunID(), stepStatusTFE(), stepStatusValue() (+18 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (75): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+67 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 4 - "NewCipher"
Cohesion: 0.05
Nodes (82): connect(), main(), run(), main(), run(), main(), run(), main() (+74 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.15
Nodes (19): history, history_workspace_idx, project, project_organization_idx, tag, tag_org_name_uq, variable, variable_workspace_idx (+11 more)

### Community 6 - ".QueryRow"
Cohesion: 0.03
Nodes (9): CreateWebhookParams, GetPolicyEvaluationByJobAndStepParams, GetProjectByNameParams, OrganizationNameTakenByOtherParams, PolicyEvaluation, UpdateOrganizationParams, UpdateProjectParams, UpdateWebhookParams (+1 more)

### Community 7 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 8 - "Dispatcher"
Cohesion: 0.11
Nodes (5): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 9 - "newFixture"
Cohesion: 0.07
Nodes (49): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+41 more)

### Community 10 - "New"
Cohesion: 0.06
Nodes (44): DiffFiles(), TestBitbucketDiffRejectsForeignHost(), TestTerrakubeCommandParsing(), globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex() (+36 more)

### Community 11 - "Webhook"
Cohesion: 0.10
Nodes (8): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), webhookEventResource()

### Community 13 - "Variable"
Cohesion: 0.06
Nodes (6): globalVarStub, nestedStub, variableStore, CreateVariableParams, UpdateVariableParams, Variable

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.07
Nodes (56): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+48 more)

### Community 18 - "Flags"
Cohesion: 0.23
Nodes (23): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+15 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (71): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+63 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "clilogin/handler.go"
Cohesion: 0.21
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 22 - "Federated"
Cohesion: 0.18
Nodes (4): fakeStore, CreateFederatedParams, Federated, UpdateFederatedParams

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+18 more)

### Community 24 - "store.Action"
Cohesion: 0.19
Nodes (3): actionFilter, actionStub, parseActionFilter()

### Community 25 - "store.History"
Cohesion: 0.08
Nodes (5): artifactStore, historyStub, GetArchiveRow, GetHistoryBeforeParams, stubStore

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
Nodes (58): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+50 more)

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

### Community 44 - "deliver_test.go"
Cohesion: 0.13
Nodes (22): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+14 more)

### Community 45 - "newRegistryStub"
Cohesion: 0.10
Nodes (30): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+22 more)

### Community 46 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.09
Nodes (22): logSink, policyResult, policySummary, policyViolation, redactor, TestLogSinkRedactsSecrets(), TestNilRedactorIsSafe(), TestRedactorPrefersLongestValue() (+14 more)

### Community 47 - "plan.go"
Cohesion: 0.19
Nodes (19): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+11 more)

### Community 48 - "ApplyWorkspaceGrants"
Cohesion: 0.17
Nodes (9): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromProjectAccess(), Access, fakeWorkspaceStore (+1 more)

### Community 49 - "bitbucket"
Cohesion: 0.24
Nodes (6): bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), ownerAndRepo(), bitbucket, WebhookSpec

### Community 51 - "newFakeProvider"
Cohesion: 0.13
Nodes (31): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff(), TestBitbucketRequiresToken() (+23 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (159): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+151 more)

### Community 53 - "Pat"
Cohesion: 0.12
Nodes (11): decodeSecret(), New(), stringPtr(), stringSlice(), newFakeStore(), fakeStore, Service, Store (+3 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "FederatedClaim"
Cohesion: 0.16
Nodes (5): federatedStub, Store, CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 56 - "._Project"
Cohesion: 0.13
Nodes (3): ProjectAccessConnection, ProjectAccessEdge, ProjectEdge

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.07
Nodes (57): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), evaluationRow(), policyTestAPI(), servePolicy() (+49 more)

### Community 61 - "context.Context"
Cohesion: 0.02
Nodes (18): fakeStore, captureLogPublisher, fakeLocker, fakeQueue, JobLocker, JobQueue, LogPublisher, SpanID() (+10 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.06
Nodes (71): Task 3: Record the state URL and fail on history errors, gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive() (+63 more)

### Community 67 - "Authenticate"
Cohesion: 0.06
Nodes (38): Deps, EventSource, fakeEvents, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery() (+30 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "store.Organization"
Cohesion: 0.08
Nodes (6): missingOrganizationStub, runTriggerStub, templateStub, newTemplateStub(), TestTemplateJSONAPI(), demoOrganizations()

### Community 70 - "Executor"
Cohesion: 0.08
Nodes (15): Executor, preparedWorkspace, isCancelledStatus(), isTerminalStatus(), isTransient(), parseAttempt(), stringPointer(), TestBinarySelection() (+7 more)

### Community 71 - "ParseRSQL"
Cohesion: 0.24
Nodes (6): And, Compare, Node, Op, Or, parser

### Community 72 - ".server"
Cohesion: 0.26
Nodes (10): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook() (+2 more)

### Community 73 - "Permissions"
Cohesion: 0.18
Nodes (10): canManageCollection(), canManageJob(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 74 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 75 - "payload_test.go"
Cohesion: 0.20
Nodes (27): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+19 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Service"
Cohesion: 0.08
Nodes (17): DexValidator, Dex, Exchanger, fakeDex, Service, TokenIssuer, TokenResponse, contains() (+9 more)

### Community 78 - "Module"
Cohesion: 0.06
Nodes (24): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), isUniqueViolation(), canonicalVersions(), compareNumeric(), comparePrerelease() (+16 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 81 - "Deps"
Cohesion: 0.08
Nodes (20): AccessTokenStore, Deps, groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens (+12 more)

### Community 82 - "backup.go"
Cohesion: 0.10
Nodes (33): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+25 more)

### Community 83 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.12
Nodes (10): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), pgtypeTime(), Store, Sweeper (+2 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "stubQuerier"
Cohesion: 0.02
Nodes (6): stubQuerier, captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow()

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "registryStub"
Cohesion: 0.05
Nodes (13): registryStub, filterVersions(), CreateImplementationParams, CreateProviderParams, CreateProviderVersionParams, GetProviderByOrganizationAndNameParams, GetProviderVersionByNumberParams, Implementation (+5 more)

### Community 88 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 89 - "fakeStore"
Cohesion: 0.16
Nodes (17): strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+9 more)

### Community 90 - "commentFixture"
Cohesion: 0.14
Nodes (11): commentFixture(), newCommentAPI(), runTick(), stringPointer(), TestCommentIncludesChangesTableFromPlanJSON(), TestPostFailureIsRecorded(), TestPublishApplyComment(), TestPublishPlanComment() (+3 more)

### Community 91 - "NewShared"
Cohesion: 0.44
Nodes (11): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedGitHubBadSignatureIsRejected(), TestSharedGitHubPushStartsRunInMigratedWorkspace() (+3 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.20
Nodes (8): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), sharedIDsContain(), Deps, Handler

### Community 95 - "RepoWebhook"
Cohesion: 0.14
Nodes (3): CreateRepoWebhookParams, UpdateRepoWebhookRemoteHookParams, sharedStub

### Community 96 - "store.Step"
Cohesion: 0.08
Nodes (4): jobStub, captureSteps(), policyStatus(), stubQuerier

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "github.com/aminbenmansour/terrakube-go/internal/store.Organization"
Cohesion: 0.11
Nodes (3): scopeIDs(), stubStore, CreateOrganizationParams

### Community 100 - "Claims"
Cohesion: 0.13
Nodes (19): Claims, Type, TestIdentityRoundTripsThroughContext(), WithIdentity(), ClaimsFromContext(), Classify(), ExtractToken(), TestClassify() (+11 more)

### Community 101 - "github.com/aminbenmansour/terrakube-go/internal/storage.Backend"
Cohesion: 0.24
Nodes (7): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), Resolve(), TestNormalizeVersion(), resolver

### Community 102 - "newTestService"
Cohesion: 0.15
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 103 - "stubStore"
Cohesion: 0.13
Nodes (3): SetJobPRDetailsParams, SetWorkspaceLockParams, stubStore

### Community 104 - "graphql/collections.go"
Cohesion: 0.18
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "newService"
Cohesion: 0.24
Nodes (12): dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership(), TestInstanceOwnerCanRevokeAnyToken(), TestIssueAttributesTheBrokerToken() (+4 more)

### Community 108 - "store.Vc"
Cohesion: 0.04
Nodes (8): vcsStub, policyNotifyStore, newVCSStub(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI(), encryptedStore, fakeQuerier

### Community 110 - "newTestExecutor"
Cohesion: 0.17
Nodes (14): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+6 more)

### Community 115 - "io.Reader"
Cohesion: 0.05
Nodes (20): cleanupReadCloser, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend (+12 more)

### Community 117 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.04
Nodes (12): AccessConnection, AccessEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query (+4 more)

### Community 118 - "tarGzEntries"
Cohesion: 0.22
Nodes (13): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+5 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "doJSON"
Cohesion: 0.29
Nodes (4): retryableCommitStatus(), doJSON(), gitlab, RunStatus

### Community 121 - "newDispatcher"
Cohesion: 0.17
Nodes (18): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling() (+10 more)

### Community 122 - "payload_test.go"
Cohesion: 0.07
Nodes (40): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), blockAttributes(), hexCodePoint(), hexDigit() (+32 more)

### Community 123 - ".EnqueueJob"
Cohesion: 0.17
Nodes (11): fakeQueue, JobQueue, Inject(), fakeQueue, fakeQueue, JobQueue, JobQueue, stubJobQueue (+3 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 127 - "Dispatcher"
Cohesion: 0.24
Nodes (8): strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt(), Dispatcher

### Community 128 - "store.Job"
Cohesion: 0.06
Nodes (12): cancelRunStore, reliabilityStore, statusQuerier, isCancelledStatus(), captureJobs(), driftSourceJob(), Publisher, publishingStore (+4 more)

### Community 133 - "job"
Cohesion: 0.27
Nodes (8): job, job_organization_idx, job_workspace_idx, idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event, job_pr_comment_pending_idx

### Community 135 - ".streamStepLog"
Cohesion: 0.15
Nodes (13): compareStreamIDs(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey(), TestCompareStreamIDs(), TestParseResumeID() (+5 more)

### Community 139 - "newFakeProvider"
Cohesion: 0.24
Nodes (19): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+11 more)

### Community 140 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.18
Nodes (8): requestLogger(), Extract(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TraceID(), carrier

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "Querier"
Cohesion: 0.02
Nodes (14): replay, CountJobsByStatusRow, GetWorkspaceByNameParams, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListSSHKeySecretsAfterParams (+6 more)

### Community 143 - "where_test.go"
Cohesion: 0.38
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 144 - "githubApp"
Cohesion: 0.10
Nodes (10): splitGitHubRepository(), githubHeaders(), githubOwnerAndRepo(), Branch, BranchPage, github, githubApp, provider (+2 more)

### Community 147 - "newStubStore"
Cohesion: 0.23
Nodes (26): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored(), TestGitHubNonCommandCommentIsIgnored(), TestGitHubPlanCommentStartsPRRun() (+18 more)

### Community 149 - "applyChangesFromLog"
Cohesion: 0.32
Nodes (11): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+3 more)

### Community 150 - "net/http.Request"
Cohesion: 0.07
Nodes (10): API, New(), param(), parseList(), unknownCollection(), providerWarnings(), validRegistryIdentifier(), validRegistryVersion() (+2 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "Handler"
Cohesion: 0.17
Nodes (9): applyStepStatus(), contextLock(), sanitizeContextDocument(), sanitizeContextNode(), isTerminal(), writeEndEvent(), writeLiveEvent(), Handler (+1 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "rsql.Node"
Cohesion: 0.06
Nodes (19): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+11 more)

### Community 157 - "Load"
Cohesion: 0.07
Nodes (35): Config, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 4: End-to-end coverage, docs and graph, Task 1: Keyring configuration, env() (+27 more)

### Community 158 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 159 - "loadPage"
Cohesion: 0.24
Nodes (3): DB, failingDB, loadPage()

### Community 161 - "0030_policy.sql"
Cohesion: 0.35
Nodes (10): idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule, idx_policy_param_set, idx_policy_set_org, policy_attachment, policy_exemption (+2 more)

### Community 162 - "grantsAPI"
Cohesion: 0.31
Nodes (10): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName(), TestWorkspaceAccessCreateWithoutNameConflicts() (+2 more)

### Community 164 - ".cloneConfiguration"
Cohesion: 0.22
Nodes (9): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), gitEnv(), gitSource(), isConfigurationTarball(), normalizeGitURL(), runGit() (+1 more)

### Community 166 - "policyStub"
Cohesion: 0.04
Nodes (5): policyStub, ListActivePolicyExemptionsParams, PolicyAttachment, PolicyExemption, PolicySetParameter

### Community 167 - "Schedule"
Cohesion: 0.17
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 168 - "net/http.Handler"
Cohesion: 0.05
Nodes (36): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON() (+28 more)

### Community 172 - "Metrics"
Cohesion: 0.10
Nodes (7): metricsSource, Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource

### Community 174 - "generated.go"
Cohesion: 0.04
Nodes (16): ComplexityRoot, DirectiveRoot, NotificationConfigurationResolver, OrganizationResolver, ProjectConnection, ProjectResolver, QueryResolver, Resolver (+8 more)

### Community 178 - "ParseRSQL"
Cohesion: 0.48
Nodes (6): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors()

### Community 179 - "IssuerKeys"
Cohesion: 0.18
Nodes (9): IssuerKeys, Service, decodeJWKPart(), NewIssuerKeys(), rsaPublicKey(), audiences(), authorized(), claimsMatch() (+1 more)

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 181 - "parseContextPatch"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 182 - ".build"
Cohesion: 0.18
Nodes (12): collectionSpec, listArgs, afterString(), column(), predicate(), OrderBy(), ParseSort(), TestOrderByRendersSQL() (+4 more)

### Community 184 - "Dispatcher"
Cohesion: 0.14
Nodes (10): channelLabel(), Configuration, networkCause(), parseRetryAfter(), NewDispatcher(), strPtr(), DeliveryMetrics, deliveryRecorder (+2 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.21
Nodes (9): step, step_job_idx, step_job_number_idx, idx_eval_job, idx_eval_job_step, policy_evaluation, policy_override, idx_notification_outbox_status_created_date (+1 more)

### Community 186 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 187 - "CliAuthSession"
Cohesion: 0.10
Nodes (6): fakeStore, Store, CliAuthSession, CreateCliAuthSessionParams, IssueCliAuthCodeParams, SetCliAuthSessionIdentityParams

### Community 188 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 189 - "query.go"
Cohesion: 0.47
Nodes (3): parseWorkspaceQuery(), tagFilter, workspaceQuery

### Community 191 - "jobContextResponse"
Cohesion: 0.33
Nodes (6): cachedOutputs, jobContextResponse, noChangePlan, policyEvaluationContext, structuredOutputStatus, terraformOutput

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "azure"
Cohesion: 0.19
Nodes (9): azureBranch(), azureEventTypes(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), getJSON(), azure, azureRepo (+1 more)

### Community 196 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 197 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 205 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.11
Nodes (17): connectionFor(), formatApply(), formatPlan(), jobURL(), New(), readStep(), statusIcon(), stepOutput() (+9 more)

### Community 208 - "releases_test.go"
Cohesion: 0.30
Nodes (10): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+2 more)

### Community 209 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.07
Nodes (6): stubLists, workspaceStub, captureWorkspaces(), CreateWorkspaceParams, UpdateWorkspaceParams, workspaceWithTags

### Community 214 - "Cipher"
Cohesion: 0.06
Nodes (45): formatOldKeys(), logReport(), Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator (+37 more)

### Community 215 - "time.Duration"
Cohesion: 0.16
Nodes (8): Deps, envDuration(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff(), backoff(), TestBackoffGrowsAndCaps()

### Community 229 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 231 - "TeamToken"
Cohesion: 0.09
Nodes (18): decodeSecret(), New(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken() (+10 more)

### Community 234 - "time.Time"
Cohesion: 0.11
Nodes (14): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+6 more)

### Community 242 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 246 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 250 - "notification_outbox"
Cohesion: 0.60
Nodes (5): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 254 - "ResourceIdentifier"
Cohesion: 0.20
Nodes (10): nestedDocument, RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), identifierStringAttribute(), validateTagBindings(), workspaceTagBindings(), RequestRelationship (+2 more)

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 269 - ".RefreshAll"
Cohesion: 0.14
Nodes (18): shutdownTelemetryWith(), startScheduler(), waitFor(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails() (+10 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.12
Nodes (22): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+14 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "Team"
Cohesion: 0.10
Nodes (4): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore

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

### Community 299 - "SendCommitStatus"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 747 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **82 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `store.Job`, `net/http.ResponseWriter`, `collectionStub`, `NewCipher`, `.QueryRow`, `Dispatcher`, `newFixture`, `New`, `Variable`, `.RefreshAll`, `.CreateContent`, `.GetTemplate`, `Team`, `New`, `stubQuerier`, `Federated`, `store.PolicyOverride`, `store.Action`, `store.History`, `api/main.go`, `policyStub`, `Schedule`, `net/http.Handler`, `dispatcherStore`, `Metrics`, `newRegistryStub`, `.CreateArchive`, `WorkspaceNameTakenParams`, `testing.T`, `Pat`, `FederatedClaim`, `Dispatcher`, `Job`, `.CreateAccess`, `CliAuthSession`, `tfe_test.go`, `context.Context`, `.ListNotificationDeliveriesByWorkspace`, `store.Tag`, `Deps`, `NewLayout`, `store.Organization`, `.CreateRepoWebhookDelivery`, `github.com/aminbenmansour/terrakube-go/internal/store.Job`, `Module`, `Deps`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `stubQuerier`, `Cipher`, `registryStub`, `time.Duration`, `fakeStore`, `Handler`, `RepoWebhook`, `store.Step`, `sshAgentStub`, `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `Claims`, `TeamToken`, `stubStore`, `time.Time`, `.CreateProjectAccess`, `store.Vc`, `newTestExecutor`, `notificationSendAPI`, `.EnqueueJob`, `Dispatcher`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.0673854447439353 - nodes in this community are weakly interconnected._
- **Why does `API` connect `net/http.Request` to `WriteError`, `NewPublicRegistry`, `net/http.Handler`, `Webhook`, `.listVCSRepositories`, `Module`, `Deps`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.020) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.051518036602136885 - nodes in this community are weakly interconnected._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._
- **Should `collectionStub` be split into smaller, more focused modules?**
  _Cohesion score 0.06794871794871794 - nodes in this community are weakly interconnected._