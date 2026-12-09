# Graph Report - terrakube-go  (2026-12-09)

## Corpus Check
- 778 files · ~418,287 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 6998 nodes · 33896 edges · 260 communities (187 shown, 73 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5326 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `e196ed42`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- Dispatcher
- NewCipher
- 0001_core.sql
- Job
- collectionStub
- Dispatcher
- newFixture
- New
- Webhook
- stubQuerier
- Globalvar
- jobs
- net/http/httptest.ResponseRecorder
- stubQuerier
- Flags
- New
- sqlc Generation Config
- Import
- github.com/99designs/gqlgen/graphql.Marshaler
- upstreamCapture
- store.Action
- NewContext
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
- payload_test.go
- New
- applyChangesFromLog
- githubApp
- getJSON
- Go Module Definition
- logSink
- testing.T
- Pat
- executor-e2e.sh
- FederatedClaim
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- net/http.Handler
- package.json
- Contributing Guide
- tfe_test.go
- Querier
- graphql/collections.go
- Tag
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- stubStore
- Job
- ParseRSQL
- log/slog.Logger
- New
- .build
- webhook/providers.go
- organization
- CliAuthSession
- newRegistryStub
- graphql/models.go
- Schedule
- Deps
- newService
- .headers
- REST contract, captured from upstream
- notificationSendAPI
- pat.py
- OrganizationConnection
- .Query
- fakeStore
- store.RepoWebhook
- where_test.go
- Kubernetes
- Import and export
- Handler
- grantsAPI
- context.Context
- environment
- reliabilityStore
- latestVersion
- newTestService
- Version
- runTriggerAPI
- Security policy
- Module
- seedPolicyJob
- store.Vc
- ui-rest-inventory.sh
- ModuleVersion
- fake-terraform.sh
- Team
- ParseRSQL
- .SoftDeleteTeamToken
- ui-smoke.sh
- ._Project
- payload_test.go
- Provider
- capture.sh
- 0008_action.sql
- .EnqueueJob
- History
- compare.sh
- start.sh
- job
- models_gen.go
- newFakeProvider
- TemplateConnection
- steps
- newDispatcher
- doJSON
- Implementation
- policyStub
- newStubStore
- net/http.Request
- 0005_graphql_entities.sql
- Handler
- 0029_provider_module.sql
- vcs
- Queries
- Load
- ui.go
- where_test.go
- 0030_policy.sql
- NotificationTriggerConnection
- dispatcherStore
- queue.Queue
- transientError
- generated.go
- Event
- Access
- Metrics
- Threat model
- policy_evaluation
- cron.go
- Service
- RSQL filters in SQL — design
- azure
- ProjectAccess
- stubStore
- 0009_collection.sql
- TestSetupExportsOneTraceAcrossAQueueHop
- Permissions
- stubStore
- Secret key rotation — design
- releases_test.go
- resolver
- Secret encryption at rest — design
- opabinary_test.go
- .QueryRow
- tarGzEntries
- .listVCSRepositories
- .fetch
- NewShared
- Repository
- newService
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- SendCommitStatus
- Review Focus
- renderChangesTable
- .TryLock
- workspace_run_trigger
- Project
- deliver_test.go
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- webhook
- notification_outbox
- Observability
- ParsePage
- clilogin/handler_test.go
- .RefreshAll
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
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
2. `Queries` - 362 edges
3. `API` - 342 edges
4. `New()` - 222 edges
5. `WriteError()` - 199 edges
6. `stubQuerier` - 185 edges
7. `param()` - 117 edges
8. `ParseFieldsets()` - 110 edges
9. `Job` - 109 edges
10. `WriteResource()` - 88 edges

## Surprising Connections (you probably didn't know these)
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 2: Serve archived logs from `/tfoutput/v1`` --references--> `New()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/tfoutput/handler.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (260 total, 73 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (30): Write(), WriteResource(), BlockingReason(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), parseRunID(), stepStatusTFE() (+22 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (83): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+75 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "Dispatcher"
Cohesion: 0.24
Nodes (8): strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt(), Dispatcher

### Community 4 - "NewCipher"
Cohesion: 0.07
Nodes (58): main(), run(), formatOldKeys(), logReport(), main(), run(), Global Constraints, Review Focus (+50 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.15
Nodes (19): history, history_workspace_idx, project, project_organization_idx, tag, tag_org_name_uq, variable, variable_workspace_idx (+11 more)

### Community 7 - "collectionStub"
Cohesion: 0.04
Nodes (4): collectionStub, Collection, Item, Reference

### Community 8 - "Dispatcher"
Cohesion: 0.08
Nodes (7): Dispatcher, fakeStore, JobQueue, Store, fakeStore, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.10
Nodes (31): PRApplyLockDescription(), TestTerrakubeCommandParsing(), globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef() (+23 more)

### Community 11 - "Webhook"
Cohesion: 0.10
Nodes (9): atomicOperation, webhookEventAttrs, webhookSyncRef, strValue(), atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref() (+1 more)

### Community 12 - "stubQuerier"
Cohesion: 0.02
Nodes (25): listQuery, stubLists, stubQuerier, Task 3: Handler cutover, gitConfig, preparedWorkspace, scopeIDs(), sharedWebhookProvider() (+17 more)

### Community 13 - "Globalvar"
Cohesion: 0.10
Nodes (3): globalVarStub, variableStore, Globalvar

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (63): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+55 more)

### Community 17 - "stubQuerier"
Cohesion: 0.02
Nodes (14): missingOrganizationStub, workspaceStub, createTestWorkspace(), demoOrganizations(), policyCheckOutput(), Content, CreateWorkspaceParams, GetWorkspaceByNameParams (+6 more)

### Community 18 - "Flags"
Cohesion: 0.23
Nodes (23): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+15 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (76): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+68 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "Import"
Cohesion: 0.08
Nodes (39): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect(), logReport() (+31 more)

### Community 22 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.04
Nodes (3): ProjectConnection, ProjectEdge, WorkspaceEdge

### Community 23 - "upstreamCapture"
Cohesion: 0.07
Nodes (44): discoveryStub, fakeHooks, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID() (+36 more)

### Community 24 - "store.Action"
Cohesion: 0.13
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "NewContext"
Cohesion: 0.13
Nodes (26): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+18 more)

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
Cohesion: 0.06
Nodes (62): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+54 more)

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
Cohesion: 0.10
Nodes (39): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), diffPaths(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffPaths() (+31 more)

### Community 45 - "payload_test.go"
Cohesion: 0.15
Nodes (32): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+24 more)

### Community 46 - "New"
Cohesion: 0.07
Nodes (32): main(), run(), main(), run(), NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries() (+24 more)

### Community 47 - "applyChangesFromLog"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 48 - "githubApp"
Cohesion: 0.16
Nodes (4): splitGitHubRepository(), githubApp, provider, PullRequestInfo

### Community 49 - "getJSON"
Cohesion: 0.15
Nodes (7): getJSON(), ownerAndRepo(), bitbucket, Branch, BranchPage, Group, RepositoryPage

### Community 51 - "logSink"
Cohesion: 0.10
Nodes (22): logSink, policyResult, policySummary, policyViolation, redactor, TestLogSinkRedactsSecrets(), TestNilRedactorIsSafe(), TestRedactorPrefersLongestValue() (+14 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (159): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+151 more)

### Community 53 - "Pat"
Cohesion: 0.17
Nodes (5): fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "FederatedClaim"
Cohesion: 0.06
Nodes (28): federatedStub, IssuerKeys, fakeStore, Service, Store, decodeJWKPart(), NewIssuerKeys(), rsaPublicKey() (+20 more)

### Community 56 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.17
Nodes (11): connectionFor(), formatApply(), formatPlan(), jobURL(), statusIcon(), strValue(), summary(), TestSummaryPatterns() (+3 more)

### Community 57 - "net/http.Handler"
Cohesion: 0.04
Nodes (43): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON() (+35 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.06
Nodes (62): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), evaluationRow(), policyTestAPI(), servePolicy() (+54 more)

### Community 61 - "Querier"
Cohesion: 0.02
Nodes (50): replay, Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries (+42 more)

### Community 62 - "graphql/collections.go"
Cohesion: 0.18
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

### Community 63 - "Tag"
Cohesion: 0.04
Nodes (7): tagStub, parseWorkspaceQuery(), matchesTagFilters(), Tag, Workspacetag, tagFilter, workspaceQuery

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "executionContext"
Cohesion: 0.04
Nodes (3): executionContext, NotificationConfigurationConnection, NotificationConfigurationEdge

### Community 66 - "NewLayout"
Cohesion: 0.06
Nodes (69): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive(), TestCloneConfigurationChecksOutCommit() (+61 more)

### Community 67 - "Authenticate"
Cohesion: 0.07
Nodes (35): Deps, EventSource, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller() (+27 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "stubStore"
Cohesion: 0.05
Nodes (10): runTriggerStub, templateStub, newTemplateStub(), TestTemplateJSONAPI(), CreateWebhookEventParams, SetJobPRDetailsParams, Template, UpdateWebhookEventParams (+2 more)

### Community 70 - "Job"
Cohesion: 0.07
Nodes (10): Executor, captureSteps(), isCancelledStatus(), isTerminalStatus(), isTransient(), parseAttempt(), stringPointer(), TestBinarySelection() (+2 more)

### Community 71 - "ParseRSQL"
Cohesion: 0.24
Nodes (6): And, Compare, Node, Op, Or, parser

### Community 72 - "log/slog.Logger"
Cohesion: 0.11
Nodes (18): AccessTokenStore, Deps, Validator, shutdownTelemetryWith(), startScheduler(), Deps, Resolve(), New() (+10 more)

### Community 73 - "New"
Cohesion: 0.14
Nodes (21): New(), New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope() (+13 more)

### Community 74 - ".build"
Cohesion: 0.22
Nodes (10): collectionSpec, listArgs, afterString(), loadPage(), OrderBy(), ParseSort(), TestOrderByRendersSQL(), TestParseSort() (+2 more)

### Community 75 - "webhook/providers.go"
Cohesion: 0.23
Nodes (11): azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef, githubCommit (+3 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "CliAuthSession"
Cohesion: 0.11
Nodes (6): fakeStore, Store, CliAuthSession, CreateCliAuthSessionParams, IssueCliAuthCodeParams, SetCliAuthSessionIdentityParams

### Community 78 - "newRegistryStub"
Cohesion: 0.10
Nodes (31): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+23 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "Schedule"
Cohesion: 0.11
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 81 - "Deps"
Cohesion: 0.06
Nodes (25): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+17 more)

### Community 82 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 83 - ".headers"
Cohesion: 0.31
Nodes (4): githubHeaders(), githubOwnerAndRepo(), headerValue(), github

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 88 - ".Query"
Cohesion: 0.05
Nodes (12): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListSSHKeySecretsAfterParams, ListSSHKeySecretsAfterRow (+4 more)

### Community 89 - "fakeStore"
Cohesion: 0.33
Nodes (15): strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+7 more)

### Community 91 - "where_test.go"
Cohesion: 0.38
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.14
Nodes (15): Claims, Type, Classify(), runnerClaims(), claimsFromContext(), isActiveStepStatus(), isExternalUser(), ValidateActiveStep() (+7 more)

### Community 95 - "grantsAPI"
Cohesion: 0.31
Nodes (10): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName(), TestWorkspaceAccessCreateWithoutNameConflicts() (+2 more)

### Community 97 - "context.Context"
Cohesion: 0.03
Nodes (26): cleanupReadCloser, sshAgentStub, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend (+18 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "reliabilityStore"
Cohesion: 0.05
Nodes (17): jobStub, cancelRunStore, reliabilityStore, statusQuerier, isCancelledStatus(), captureJobs(), driftSourceJob(), policyStatus() (+9 more)

### Community 100 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 102 - "newTestService"
Cohesion: 0.15
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 103 - "Version"
Cohesion: 0.13
Nodes (5): filterVersions(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 104 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "Module"
Cohesion: 0.15
Nodes (4): CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 108 - "store.Vc"
Cohesion: 0.03
Nodes (14): nestedStub, vcsStub, policyNotifyStore, newVCSStub(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI(), encryptedStore (+6 more)

### Community 110 - "ModuleVersion"
Cohesion: 0.14
Nodes (8): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 114 - "Team"
Cohesion: 0.10
Nodes (5): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore, Team

### Community 115 - "ParseRSQL"
Cohesion: 0.48
Nodes (6): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors()

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 122 - "payload_test.go"
Cohesion: 0.09
Nodes (36): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), parseHCLItems(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected() (+28 more)

### Community 123 - "Provider"
Cohesion: 0.13
Nodes (5): registryStub, CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - ".EnqueueJob"
Cohesion: 0.22
Nodes (8): Inject(), fakeQueue, fakeQueue, JobQueue, JobQueue, stubJobQueue, Deps, JobQueue

### Community 128 - "History"
Cohesion: 0.08
Nodes (5): artifactStore, historyStub, GetHistoryBeforeParams, History, UpdateJobOutputParams

### Community 133 - "job"
Cohesion: 0.27
Nodes (8): job, job_organization_idx, job_workspace_idx, idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event, job_pr_comment_pending_idx

### Community 135 - "models_gen.go"
Cohesion: 0.07
Nodes (9): AccessConnection, AccessEdge, JobConnection, JobEdge, PageInfo, Query, Subscription, WorkspaceTagConnection (+1 more)

### Community 139 - "newFakeProvider"
Cohesion: 0.26
Nodes (18): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage(), TestGitHubAppTestNamesTheApp() (+10 more)

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 143 - "newDispatcher"
Cohesion: 0.12
Nodes (23): fakeQueue, strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies() (+15 more)

### Community 144 - "doJSON"
Cohesion: 0.26
Nodes (5): isDigits(), retryableCommitStatus(), doJSON(), gitlab, RunStatus

### Community 145 - "Implementation"
Cohesion: 0.17
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 146 - "policyStub"
Cohesion: 0.04
Nodes (6): policyStub, ListActivePolicyExemptionsParams, PolicyAttachment, PolicyExemption, PolicySet, PolicySetParameter

### Community 147 - "newStubStore"
Cohesion: 0.19
Nodes (31): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+23 more)

### Community 150 - "net/http.Request"
Cohesion: 0.07
Nodes (8): API, New(), param(), parseList(), unknownCollection(), writeInUseConflict(), ParseFieldsets(), WriteCollection()

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "Handler"
Cohesion: 0.07
Nodes (31): ClaimsFromContext(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), contextLock(), parseContextPatch(), protectContextRevisions() (+23 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "Queries"
Cohesion: 0.06
Nodes (18): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph, exists() (+10 more)

### Community 157 - "Load"
Cohesion: 0.11
Nodes (29): Config, S3, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph (+21 more)

### Community 158 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 159 - "where_test.go"
Cohesion: 0.27
Nodes (5): column(), predicate(), likePattern(), builder, Field

### Community 161 - "0030_policy.sql"
Cohesion: 0.35
Nodes (10): idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule, idx_policy_param_set, idx_policy_set_org, policy_attachment, policy_exemption (+2 more)

### Community 163 - "dispatcherStore"
Cohesion: 0.07
Nodes (15): channelLabel(), Configuration, networkCause(), parseRetryAfter(), NewDispatcher(), strPtr(), DeliveryMetrics, deliveryRecorder (+7 more)

### Community 166 - "queue.Queue"
Cohesion: 0.07
Nodes (11): waitFor(), captureLogPublisher, fakeQueue, JobQueue, LogPublisher, defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces() (+3 more)

### Community 174 - "generated.go"
Cohesion: 0.03
Nodes (21): ComplexityRoot, DB, DirectiveRoot, failingDB, NotificationConfigurationResolver, OrganizationResolver, ProjectResolver, QueryResolver (+13 more)

### Community 175 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 179 - "Metrics"
Cohesion: 0.12
Nodes (6): metricsSource, Deps, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 185 - "policy_evaluation"
Cohesion: 0.21
Nodes (9): step, step_job_idx, step_job_number_idx, idx_eval_job, idx_eval_job_step, policy_evaluation, policy_override, idx_notification_outbox_status_created_date (+1 more)

### Community 186 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 187 - "Service"
Cohesion: 0.08
Nodes (17): DexValidator, Dex, Exchanger, fakeDex, Service, TokenIssuer, TokenResponse, contains() (+9 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "azure"
Cohesion: 0.19
Nodes (9): azureBranch(), azureEventTypes(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), bitbucketEvents(), azure, azureRepo (+1 more)

### Community 195 - "ProjectAccess"
Cohesion: 0.33
Nodes (3): contains(), contains(), ProjectAccess

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.18
Nodes (8): requestLogger(), Extract(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TraceID(), carrier

### Community 203 - "Permissions"
Cohesion: 0.18
Nodes (10): canManageCollection(), canManageJob(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 207 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 208 - "releases_test.go"
Cohesion: 0.23
Nodes (14): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+6 more)

### Community 211 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 216 - "opabinary_test.go"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 218 - ".QueryRow"
Cohesion: 0.03
Nodes (10): createTestProject(), CreateWebhookParams, GetPolicyEvaluationByJobAndStepParams, GetProjectByNameParams, OrganizationNameTakenByOtherParams, PolicyEvaluation, UpdateOrganizationParams, UpdateProjectParams (+2 more)

### Community 220 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 225 - ".fetch"
Cohesion: 0.19
Nodes (9): nestedDocument, effectivePort(), originMatches(), effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex() (+1 more)

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 229 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 231 - "newService"
Cohesion: 0.13
Nodes (13): stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret() (+5 more)

### Community 234 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.04
Nodes (22): policyExemptionAttrs, bucket, limiter, strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows() (+14 more)

### Community 235 - "SendCommitStatus"
Cohesion: 0.32
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 236 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 242 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 245 - "Project"
Cohesion: 0.15
Nodes (10): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromProjectAccess(), Access, fakeWorkspaceStore (+2 more)

### Community 246 - "deliver_test.go"
Cohesion: 0.17
Nodes (18): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+10 more)

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 250 - "notification_outbox"
Cohesion: 0.60
Nodes (5): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 256 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.15
Nodes (17): CookieSigner, Deps, ConsentPage(), ErrorPage(), New(), authorize(), doRequest(), newTestHandler() (+9 more)

### Community 269 - ".RefreshAll"
Cohesion: 0.19
Nodes (13): isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+5 more)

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 749 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **73 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `WriteError`, `.listVCSRepositories`, `log/slog.Logger`, `Webhook`, `ModuleVersion`, `net/http.Handler`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.06199460916442048 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `net/http.Request` to `WriteError`, `log/slog.Logger`, `runTriggerAPI`, `Webhook`, `store.Vc`, `newRegistryStub`, `Schedule`, `testing.T`, `notificationSendAPI`, `upstreamCapture`, `net/http.Handler`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.05145413870246085 - nodes in this community are weakly interconnected._
- **Why does `Queries` connect `Querier` to `History`, `NewCipher`, `Job`, `collectionStub`, `Dispatcher`, `stubQuerier`, `Globalvar`, `stubQuerier`, `Implementation`, `New`, `policyStub`, `store.Action`, `Queries`, `api/main.go`, `dispatcherStore`, `.ListAccessByWorkspaceAndNames`, `.CreateProjectAccess`, `Access`, `Pat`, `FederatedClaim`, `Tag`, `ProjectAccess`, `stubStore`, `Job`, `stubStore`, `CliAuthSession`, `Schedule`, `.Query`, `.QueryRow`, `store.RepoWebhook`, `context.Context`, `Version`, `newService`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `Module`, `store.Vc`, `ModuleVersion`, `Team`, `.SoftDeleteTeamToken`, `Project`, `Provider`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._