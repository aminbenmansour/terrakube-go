# Graph Report - terrakube-go  (2026-12-10)

## Corpus Check
- 798 files · ~430,881 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7125 nodes · 34875 edges · 326 communities (194 shown, 132 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5412 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `48e503b6`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- rotateValue
- NewCipher
- 0001_core.sql
- WorkspaceRunTrigger
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- runTriggerAPI
- newFixture
- New
- Module
- stubQuerier
- Job
- jobs
- net/http/httptest.ResponseRecorder
- Workspace
- Flags
- New
- sqlc Generation Config
- backup.go
- IssuerKeys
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
- store.Workspace
- Item
- newFakeProvider
- getJSON
- Go Module Definition
- newDispatcher
- testing.T
- newService
- executor-e2e.sh
- FederatedClaim
- graphql/collections.go
- API
- package.json
- Contributing Guide
- stringPtr
- logSink
- fakeStore
- dex-config.yaml
- NewLayout
- Authenticate
- models
- .Query
- Dispatcher
- ParseRSQL
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- Dispatcher
- Schedule
- where_test.go
- organization
- Refresher
- newRegistryStub
- graphql/models.go
- notificationSendAPI
- Deps
- generated.go
- REST contract, captured from upstream
- Resolver
- pat.py
- ListSpec
- idsFrom
- History
- Secret key rotation — design
- plan.go
- Kubernetes
- Import and export
- net/http.Handler
- Schedule
- stubStore
- environment
- deliver_test.go
- Federated
- vcsStub
- Service
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- githubApp
- Security policy
- context.Context
- hcl_test.go
- TeamToken
- ui-rest-inventory.sh
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- fake-terraform.sh
- Team
- Refresher
- CliAuthSession
- .CreateNotificationConfiguration
- ui-smoke.sh
- Repository
- sshAgentStub
- inspect.go
- registryStub
- capture.sh
- 0008_action.sql
- grantsAPI
- .EnqueueJob
- storage.Backend
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- New
- latestVersion
- steps
- github.com/aminbenmansour/terrakube-go/internal/store.Webhook
- doJSON
- encryptedStore
- policyStub
- newStubStore
- cron.go
- net/http.Request
- io.Reader
- 0005_graphql_entities.sql
- Handler
- 0029_provider_module.sql
- vcs
- executionContext
- time.Duration
- Variable
- memStorage
- 0030_policy.sql
- sync.Mutex
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- queue.Queue
- Tag
- Workspacetag
- newFakeProvider
- TempArchive
- ui.go
- transientError
- store.Webhook
- Event
- .Stat
- Queries
- Collection
- Metrics
- Threat model
- seedPolicyJob
- opabinary_test.go
- webhookWriteStub
- policy_evaluation
- address
- renderChangesTable
- Reference
- PolicyAttachment
- ui_test.go
- RSQL filters in SQL — design
- ResourceIdentifier
- store.Querier
- PolicySetParameter
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- ParsePage
- fakeQuerier
- 0009_collection.sql
- Load
- WorkspaceRunTrigger
- teamStub
- newTestExecutor
- Access
- Ssh
- releases_test.go
- getJSON
- requireCommitOnBranch
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- Cipher
- Secret encryption at rest — design
- cleanKey
- fakeBackend
- NewPublicRegistry
- rsql.Node
- .fetch
- tarGzEntries
- Review Focus
- grantsAPI
- PolicyEvaluation
- ProjectAccess
- Organization
- time.Time
- NewShared
- tagStub
- .headers
- Agent
- PolicyOverride
- .listVCSRepositories
- collectionStub
- SendCommitStatus
- Review Focus
- process_other.go
- fakeStore
- listQuery
- run
- workspace_run_trigger
- captureGrantStore
- webhook
- .ListGlobalVariableSecretsAfter
- Observability
- .ListNotificationSecretsAfter
- .ListSSHKeySecretsAfter
- .ListVariableSecretsAfter
- .ListVCSSecretsAfter
- .ListGlobalVariableSecrets
- clilogin/handler_test.go
- .ListNotificationSecrets
- .ListSSHKeySecrets
- .ListVariableSecrets
- .ListVCSSecrets
- .SetGlobalVariableSecret
- .SetNotificationSecret
- .SetSSHKeySecret
- time.Duration
- 0016_cli_auth_session.sql
- .SetVariableSecret
- 0031_federated.sql
- newJWKSServer
- steps
- .SetVCSSecrets
- failingRow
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
2. `Queries` - 368 edges
3. `API` - 345 edges
4. `New()` - 220 edges
5. `WriteError()` - 199 edges
6. `stubQuerier` - 189 edges
7. `param()` - 117 edges
8. `ParseFieldsets()` - 110 edges
9. `WriteResource()` - 88 edges
10. `stubQuerier` - 87 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 2: Serve archived logs from `/tfoutput/v1`` --references--> `Storage`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/config/config.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (326 total, 132 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (33): writeJSON(), BlockingReason(), configurationVersionResource(), projectResource(), parseWorkspaceQuery(), activeRunStatus(), approvalGateStatus(), failedJobStatus() (+25 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (81): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+73 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "rotateValue"
Cohesion: 0.33
Nodes (13): formatOldKeys(), logReport(), envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue() (+5 more)

### Community 4 - "NewCipher"
Cohesion: 0.05
Nodes (77): connect(), main(), run(), main(), run(), main(), run(), Storage (+69 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "WorkspaceRunTrigger"
Cohesion: 0.15
Nodes (3): globalVarStub, variableStore, Globalvar

### Community 7 - "github.com/vektah/gqlparser/v2/ast.SelectionSet"
Cohesion: 0.08
Nodes (5): AccessConnection, AccessEdge, OrganizationConnection, OrganizationEdge, PageInfo

### Community 8 - "runTriggerAPI"
Cohesion: 0.10
Nodes (17): runTriggerStub, templateStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit() (+9 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.06
Nodes (53): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger() (+45 more)

### Community 11 - "Module"
Cohesion: 0.08
Nodes (12): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, CreateModuleParams, CreateModuleVersionParams, GetModuleByOrganizationAndNameParams (+4 more)

### Community 12 - "stubQuerier"
Cohesion: 0.03
Nodes (3): stubQuerier, sharedWebhookProvider(), NotificationTrigger

### Community 13 - "Job"
Cohesion: 0.08
Nodes (23): Executor, preparedWorkspace, statusQuerier, jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), driftSourceJob(), isCancelledStatus() (+15 more)

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (64): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+56 more)

### Community 17 - "Workspace"
Cohesion: 0.05
Nodes (6): Content, CreateArchiveParams, SetJobAddressesParams, SetJobVariablesParams, TempArchive, stubQuerier

### Community 18 - "Flags"
Cohesion: 0.11
Nodes (39): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canManageCollection(), canManageJob() (+31 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (77): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+69 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "backup.go"
Cohesion: 0.10
Nodes (33): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+25 more)

### Community 22 - "IssuerKeys"
Cohesion: 0.12
Nodes (9): DexValidator, IssuerKeys, Dex, Exchanger, fakeDex, contains(), stringSlice(), decodeJWKPart() (+1 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "store.Action"
Cohesion: 0.13
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "New"
Cohesion: 0.14
Nodes (21): New(), New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope() (+13 more)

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
Nodes (60): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+52 more)

### Community 31 - "Link"
Cohesion: 0.06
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

### Community 44 - "failed"
Cohesion: 0.11
Nodes (35): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), diffPaths(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffPaths() (+27 more)

### Community 45 - "Job"
Cohesion: 0.15
Nodes (32): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+24 more)

### Community 46 - "store.Workspace"
Cohesion: 0.08
Nodes (15): AccessTokenStore, cancelRunStore, TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch(), ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace() (+7 more)

### Community 49 - "getJSON"
Cohesion: 0.14
Nodes (8): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), azure, azureRepo, provider, PullRequestInfo

### Community 51 - "newDispatcher"
Cohesion: 0.17
Nodes (18): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling() (+10 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (185): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+177 more)

### Community 53 - "newService"
Cohesion: 0.12
Nodes (9): stringPtr(), stringSlice(), newFakeStore(), fakeStore, Service, Store, CreatePatParams, Pat (+1 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "FederatedClaim"
Cohesion: 0.07
Nodes (25): federatedStub, fakeStore, Service, Store, NewIssuerKeys(), audiences(), authorized(), claimsMatch() (+17 more)

### Community 56 - "graphql/collections.go"
Cohesion: 0.11
Nodes (20): collectionSpec, listArgs, page, accessEdges(), afterString(), jobEdges(), loadPage(), notificationConfigurationEdges() (+12 more)

### Community 57 - "API"
Cohesion: 0.05
Nodes (29): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+21 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "stringPtr"
Cohesion: 0.15
Nodes (22): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+14 more)

### Community 61 - "logSink"
Cohesion: 0.10
Nodes (22): logSink, policyResult, policySummary, policyViolation, redactor, TestLogSinkRedactsSecrets(), TestNilRedactorIsSafe(), TestRedactorPrefersLongestValue() (+14 more)

### Community 62 - "fakeStore"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.04
Nodes (92): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive(), TestCloneConfigurationChecksOutCommit() (+84 more)

### Community 67 - "Authenticate"
Cohesion: 0.06
Nodes (45): Deps, EventSource, decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGitHubAppUsesTheStoredAppID(), TestVCSDiscoveryGroups(), TestVCSDiscoveryRejectsBadRequests() (+37 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - ".Query"
Cohesion: 0.08
Nodes (3): DBTX, ListActivePolicyExemptionsParams, PolicyExemption

### Community 70 - "Dispatcher"
Cohesion: 0.10
Nodes (7): Dispatcher, fakeStore, Store, captureSteps(), ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams, SetWorkspaceLastJobParams

### Community 71 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 72 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.07
Nodes (8): jobStub, reliabilityStore, isCancelledStatus(), policyStatus(), fakeStore, CreateStepParams, GetStepByJobAndNumberParams, stubQuerier

### Community 73 - "Dispatcher"
Cohesion: 0.09
Nodes (9): strPtr(), DeliveryMetrics, deliveryRecorder, Dispatcher, dispatcherStore, FailStuckNotificationOutboxParams, NotificationOutbox, ReclaimStuckNotificationOutboxParams (+1 more)

### Community 74 - "Schedule"
Cohesion: 0.12
Nodes (22): CreateSteps(), DefaultSteps(), Parse(), Seed(), encode(), TestParseReadsTheFlow(), TestParseRejectsUnreadableTemplates(), TestSeed() (+14 more)

### Community 75 - "where_test.go"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Refresher"
Cohesion: 0.07
Nodes (9): ComplexityRoot, NotificationConfigurationConnection, NotificationConfigurationEdge, ProjectConnection, ProjectEdge, Query, Subscription, WorkspaceConnection (+1 more)

### Community 78 - "newRegistryStub"
Cohesion: 0.11
Nodes (30): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+22 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 81 - "Deps"
Cohesion: 0.08
Nodes (17): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+9 more)

### Community 82 - "generated.go"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Resolver"
Cohesion: 0.09
Nodes (11): DB, failingDB, ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule(), streamEvents() (+3 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "ListSpec"
Cohesion: 0.23
Nodes (8): exists(), likePattern(), relate(), Compare, Op, Attr, Kind, ListSpec

### Community 88 - "idsFrom"
Cohesion: 0.12
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 89 - "History"
Cohesion: 0.07
Nodes (6): artifactStore, historyStub, GetArchiveRow, GetHistoryByJobReferenceParams, History, stubStore

### Community 90 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 91 - "plan.go"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "net/http.Handler"
Cohesion: 0.21
Nodes (7): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), sharedIDsContain(), Handler

### Community 95 - "Schedule"
Cohesion: 0.12
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 96 - "stubStore"
Cohesion: 0.06
Nodes (6): Publisher, publishingStore, fakeStore, CreateJobParams, UpdateJobStatusParams, stubStore

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.18
Nodes (19): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+11 more)

### Community 100 - "Federated"
Cohesion: 0.09
Nodes (22): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+14 more)

### Community 101 - "vcsStub"
Cohesion: 0.09
Nodes (7): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, sharedStub

### Community 102 - "Service"
Cohesion: 0.15
Nodes (21): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+13 more)

### Community 103 - "github.com/aminbenmansour/terrakube-go/internal/store.Organization"
Cohesion: 0.08
Nodes (5): policyNotifyStore, demoOrganizations(), stubStore, FindReusablePlanPRCommentParams, RecordJobPRCommentParams

### Community 104 - "githubApp"
Cohesion: 0.20
Nodes (5): splitGitHubRepository(), githubHeaders(), retryableCommitStatus(), githubApp, RunStatus

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "context.Context"
Cohesion: 0.03
Nodes (5): SpanID(), OrganizationStore, MigrateWorkspaceProjectParams, OrganizationNameTakenByOtherParams, UpdateHistoryOutputParams

### Community 107 - "hcl_test.go"
Cohesion: 0.15
Nodes (5): globToRegex(), matchPaths(), pathRegex(), CreateWebhookEventParams, UpdateWebhookEventParams

### Community 108 - "TeamToken"
Cohesion: 0.09
Nodes (20): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService() (+12 more)

### Community 114 - "Team"
Cohesion: 0.13
Nodes (4): contains(), contains(), fakeOrganizationStore, Team

### Community 115 - "Refresher"
Cohesion: 0.11
Nodes (23): isUniqueViolation(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+15 more)

### Community 117 - "CliAuthSession"
Cohesion: 0.07
Nodes (15): fakeStore, Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+7 more)

### Community 118 - ".CreateNotificationConfiguration"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 122 - "inspect.go"
Cohesion: 0.08
Nodes (37): zipNames(), blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), parseHCLItems(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks() (+29 more)

### Community 123 - "registryStub"
Cohesion: 0.05
Nodes (13): registryStub, filterVersions(), CreateImplementationParams, CreateProviderParams, CreateProviderVersionParams, GetProviderByOrganizationAndNameParams, GetProviderVersionByNumberParams, Implementation (+5 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "grantsAPI"
Cohesion: 0.21
Nodes (14): decodeSecret(), New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 127 - ".EnqueueJob"
Cohesion: 0.17
Nodes (11): fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, JobQueue, stubJobQueue (+3 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.07
Nodes (3): vcsStub, workspaceStub, UpdateRepoWebhookVCSParams

### Community 139 - "New"
Cohesion: 0.26
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 143 - "github.com/aminbenmansour/terrakube-go/internal/store.Webhook"
Cohesion: 0.10
Nodes (10): atomicOperation, webhookEventAttrs, webhookSyncRef, strPtr(), strValue(), atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref() (+2 more)

### Community 144 - "doJSON"
Cohesion: 0.22
Nodes (7): azureEventTypes(), bitbucketEvents(), isDigits(), doJSON(), headerValue(), gitlab, WebhookSpec

### Community 147 - "newStubStore"
Cohesion: 0.17
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 149 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 150 - "net/http.Request"
Cohesion: 0.07
Nodes (9): API, New(), param(), parseList(), unknownCollection(), writeInUseConflict(), ParseFieldsets(), WriteCollection() (+1 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "Handler"
Cohesion: 0.05
Nodes (46): Claims, Type, handler, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI() (+38 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 157 - "time.Duration"
Cohesion: 0.11
Nodes (9): isTransient(), parseAttempt(), Extract(), Inject(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop() (+1 more)

### Community 158 - "Variable"
Cohesion: 0.15
Nodes (4): nestedStub, CreateVariableParams, UpdateVariableParams, Variable

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "sync.Mutex"
Cohesion: 0.10
Nodes (8): discoveryStub, captureLogPublisher, fakeQueue, LogPublisher, TestWorkspaceLockHoldsTheRun(), mutableQuerier, terminalRaceQuerier, commentServer

### Community 163 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.16
Nodes (9): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Store, Sweeper, sweepStorage (+1 more)

### Community 169 - "newFakeProvider"
Cohesion: 0.22
Nodes (20): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+12 more)

### Community 172 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 175 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 176 - ".Stat"
Cohesion: 0.36
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 177 - "Queries"
Cohesion: 0.15
Nodes (3): createTestProject(), GetProjectByNameParams, Queries

### Community 179 - "Metrics"
Cohesion: 0.09
Nodes (8): metricsSource, Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource, CountJobsByStatusRow

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 181 - "seedPolicyJob"
Cohesion: 0.13
Nodes (3): seedPolicyJob(), CreateOrganizationParams, UpdateOrganizationParams

### Community 182 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 183 - "webhookWriteStub"
Cohesion: 0.18
Nodes (17): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure(), TestMigrateWebhooksV1ToV2RetriesFailedSync() (+9 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 192 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 195 - "store.Querier"
Cohesion: 0.04
Nodes (5): replay, createTestWorkspace(), ApproveJobParams, SetJobOverrideSourceParams, UpdateJobPlanChangesParams

### Community 198 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "Load"
Cohesion: 0.17
Nodes (20): Config, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envList(), Load() (+12 more)

### Community 204 - "teamStub"
Cohesion: 0.13
Nodes (3): teamStub, newTeamStub(), TestTeamJSONAPI()

### Community 205 - "newTestExecutor"
Cohesion: 0.17
Nodes (14): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+6 more)

### Community 208 - "releases_test.go"
Cohesion: 0.36
Nodes (11): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+3 more)

### Community 209 - "getJSON"
Cohesion: 0.15
Nodes (7): getJSON(), ownerAndRepo(), bitbucket, Branch, BranchPage, Group, RepositoryPage

### Community 210 - "requireCommitOnBranch"
Cohesion: 0.16
Nodes (13): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), gitEnv() (+5 more)

### Community 212 - "Cipher"
Cohesion: 0.32
Nodes (9): Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+1 more)

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 215 - "cleanKey"
Cohesion: 0.05
Nodes (24): cleanupReadCloser, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1` (+16 more)

### Community 219 - ".fetch"
Cohesion: 0.23
Nodes (7): nestedDocument, effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 220 - "tarGzEntries"
Cohesion: 0.22
Nodes (13): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+5 more)

### Community 221 - "Review Focus"
Cohesion: 0.18
Nodes (11): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+3 more)

### Community 223 - "grantsAPI"
Cohesion: 0.29
Nodes (11): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName() (+3 more)

### Community 224 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 227 - "time.Time"
Cohesion: 0.19
Nodes (6): policyExemptionAttrs, bucket, limiter, pgtypeTime(), Dispatcher, RunTriggerEvent

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 233 - ".listVCSRepositories"
Cohesion: 0.42
Nodes (3): discoveryPage(), vcsConnection(), writeRawJSON()

### Community 235 - "SendCommitStatus"
Cohesion: 0.32
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 236 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 237 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 242 - "run"
Cohesion: 0.05
Nodes (45): Deps, Validator, main(), run(), shutdownTelemetryWith(), startScheduler(), main(), run() (+37 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 245 - "captureGrantStore"
Cohesion: 0.40
Nodes (5): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow()

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 269 - "time.Duration"
Cohesion: 0.10
Nodes (13): waitFor(), envDuration(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), channelLabel(), Configuration, networkCause() (+5 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.12
Nodes (23): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+15 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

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
- **132 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `net/http.ResponseWriter`, `WriteError`, `NewPublicRegistry`, `.listVCSRepositories`, `Module`, `github.com/aminbenmansour/terrakube-go/internal/store.Webhook`, `run`, `API`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.058581235697940506 - nodes in this community are weakly interconnected._
- **Why does `Queries` connect `Queries` to `rotateValue`, `NewCipher`, `WorkspaceRunTrigger`, `Module`, `Workspace`, `New`, `store.Action`, `api/main.go`, `store.Workspace`, `Item`, `newService`, `FederatedClaim`, `.Query`, `Dispatcher`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `Dispatcher`, `Schedule`, `store.Vc`, `History`, `Schedule`, `stubStore`, `newTestExecutor`, `vcsStub`, `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `context.Context`, `hcl_test.go`, `TeamToken`, `Team`, `CliAuthSession`, `registryStub`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `.QueryRow`, `policyStub`, `Variable`, `.ListAccessByWorkspaceAndNames`, `Deps`, `Tag`, `Workspacetag`, `.CreateProjectAccess`, `store.Webhook`, `.Stat`, `Collection`, `Metrics`, `seedPolicyJob`, `Reference`, `PolicyAttachment`, `store.Querier`, `PolicySetParameter`, `WorkspaceRunTrigger`, `teamStub`, `Access`, `Ssh`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `Cipher`, `rsql.Node`, `Review Focus`, `PolicyEvaluation`, `ProjectAccess`, `time.Time`, `Agent`, `PolicyOverride`, `.WorkspaceNameTaken`, `.WorkspaceNameTakenByOther`, `fakeStore`, `run`, `.UpdateTag`, `.UpdateWorkspacePolicyCompliance`, `.AddNotificationConfigurationTemplate`, `.GetTagByName`, `.RecordWebhookDelivery`, `store.RecordRunTriggerEventParams`, `.ListGlobalVariableSecretsAfter`, `.ListNotificationSecretsAfter`, `.ListSSHKeySecretsAfter`, `.ListVariableSecretsAfter`, `.ListVCSSecretsAfter`, `.UpdateCollection`, `.ListGlobalVariableSecrets`, `.ListNotificationSecrets`, `.ListSSHKeySecrets`, `.ListVariableSecrets`, `.ListVCSSecrets`, `.SetGlobalVariableSecret`, `.SetNotificationSecret`, `.SetSSHKeySecret`, `.SetVariableSecret`, `.SetVCSSecrets`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.04654879632404355 - nodes in this community are weakly interconnected._
- **Why does `seedPolicyJob()` connect `seedPolicyJob` to `store.Querier`, `NewCipher`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `context.Context`, `Job`, `Queries`, `run`, `New`, `testing.T`, `policyStub`, `tarGzEntries`, `api/main.go`, `PolicyAttachment`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._