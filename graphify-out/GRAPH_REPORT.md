# Graph Report - terrakube-go  (2026-12-09)

## Corpus Check
- 775 files · ~413,176 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 6947 nodes · 33626 edges · 271 communities (191 shown, 80 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5283 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `21f6b56a`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- Schedule
- NewCipher
- 0001_core.sql
- .QueryRow
- collectionStub
- stubStore
- newFixture
- New
- Webhook
- Refresher
- Globalvar
- jobs
- net/http/httptest.ResponseRecorder
- stubQuerier
- Flags
- New
- sqlc Generation Config
- io.Reader
- models_gen.go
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
- newRegistryStub
- backup.go
- applyChangesFromLog
- ApplyWorkspaceGrants
- getJSON
- Go Module Definition
- Federated
- testing.T
- Pat
- executor-e2e.sh
- FederatedClaim
- ._Project
- net/http.Handler
- package.json
- Contributing Guide
- tfe_test.go
- context.Context
- graphql/collections.go
- store.Tag
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- Organization
- Executor
- ParseRSQL
- .server
- Step
- stubStore
- payload_test.go
- organization
- Dex
- New
- graphql/models.go
- Resolver
- Deps
- Claims
- stubPATService
- REST contract, captured from upstream
- IssuerKeys
- pat.py
- registryStub
- ._Job
- fakeStore
- .CreateWebhookEvent
- generated.go
- Kubernetes
- Import and export
- Handler
- RepoWebhook
- plan.go
- .streamStepLog
- environment
- store.Job
- newTestExecutor
- newTestService
- Service
- runTriggerAPI
- Security policy
- newService
- store.Vc
- ui-rest-inventory.sh
- CliAuthSession
- fake-terraform.sh
- store.Team
- New
- resolver
- github.com/99designs/gqlgen/graphql.Marshaler
- TeamToken
- ui-smoke.sh
- ProjectAccess
- newDispatcher
- hcl_test.go
- webhook/providers.go
- capture.sh
- 0008_action.sql
- .listVCSRepositories
- TestSetupExportsOneTraceAcrossAQueueHop
- store.History
- compare.sh
- start.sh
- job
- AccessConnection
- newFakeProvider
- TemplateConnection
- steps
- .Query
- WorkspaceTagConnection
- doJSON
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- Access
- newStubStore
- authorized
- net/http.Request
- New
- 0005_graphql_entities.sql
- Handler
- 0029_provider_module.sql
- vcs
- rsql.Node
- Load
- ui.go
- where_test.go
- 0030_policy.sql
- Agent
- ._NotificationConfiguration
- .Exchange
- loadPage
- context.Context
- Permissions
- IdentityFromContext
- PolicyEvaluation
- grantsAPI
- where.go
- transientError
- idsFrom
- Event
- PolicyOverride
- opabinary_test.go
- Deps
- .updateWorkspaceRelationship
- Threat model
- names.go
- .createVCS
- policy_evaluation
- cron.go
- Service
- parseContextPatch
- Review Focus
- query.go
- .IssueCliAuthCode
- stubQuerier
- RSQL filters in SQL — design
- azure
- .SetCliAuthSessionIdentity
- Permission
- .SoftDeletePat
- strPtr
- teamTestAPI
- 0009_collection.sql
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- releases_test.go
- sshAgentStub
- Secret encryption at rest — design
- Repository
- newService
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- renderChangesTable
- workspace_run_trigger
- deliver_test.go
- webhook
- notification_outbox
- Observability
- clilogin/handler_test.go
- log/slog.Logger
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
3. `Queries` - 360 edges
4. `API` - 336 edges
5. `New()` - 217 edges
6. `WriteError()` - 197 edges
7. `stubQuerier` - 182 edges
8. `param()` - 117 edges
9. `ParseFieldsets()` - 110 edges
10. `Job` - 100 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 2: Store list builder and resource specs` --references--> `Tag`  [INFERRED]
  docs/superpowers/plans/2026-11-25-rsql-sql-filters.md → internal/store/models.go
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

## Communities (271 total, 80 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (33): registryLimit(), writeJSON(), size(), writeTooLarge(), BlockingReason(), configurationVersionResource(), policyCheckResource(), approvalGateStatus() (+25 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (69): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+61 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "Schedule"
Cohesion: 0.09
Nodes (12): scheduleStub, strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt() (+4 more)

### Community 4 - "NewCipher"
Cohesion: 0.05
Nodes (83): connect(), main(), run(), main(), run(), main(), run(), Locker (+75 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.15
Nodes (19): history, history_workspace_idx, project, project_organization_idx, tag, tag_org_name_uq, variable, variable_workspace_idx (+11 more)

### Community 6 - ".QueryRow"
Cohesion: 0.03
Nodes (11): createTestProject(), Content, CreateOrganizationParams, CreateWebhookParams, GetJobByWorkspaceAndTriggerParams, GetProjectByNameParams, OrganizationNameTakenByOtherParams, UpdateJobPlanChangesParams (+3 more)

### Community 7 - "collectionStub"
Cohesion: 0.04
Nodes (4): collectionStub, Collection, Item, Reference

### Community 8 - "stubStore"
Cohesion: 0.12
Nodes (5): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.10
Nodes (30): TestTerrakubeCommandParsing(), globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID() (+22 more)

### Community 11 - "Webhook"
Cohesion: 0.11
Nodes (8): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), Webhook

### Community 12 - "Refresher"
Cohesion: 0.11
Nodes (23): isUniqueViolation(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+15 more)

### Community 13 - "Globalvar"
Cohesion: 0.05
Nodes (14): globalVarStub, nestedStub, Review Focus, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation, Task 7: Documentation and graph (+6 more)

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
Nodes (76): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+68 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "io.Reader"
Cohesion: 0.06
Nodes (19): cleanupReadCloser, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend (+11 more)

### Community 22 - "models_gen.go"
Cohesion: 0.06
Nodes (10): ComplexityRoot, NotificationConfigurationConnection, NotificationConfigurationEdge, OrganizationConnection, OrganizationEdge, PageInfo, ProjectConnection, Query (+2 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "store.Action"
Cohesion: 0.13
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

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
Nodes (65): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+57 more)

### Community 31 - "Link"
Cohesion: 0.06
Nodes (61): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedResource(), globalVarResource() (+53 more)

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
Nodes (38): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), diffPaths(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffPaths() (+30 more)

### Community 45 - "newRegistryStub"
Cohesion: 0.12
Nodes (29): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+21 more)

### Community 46 - "backup.go"
Cohesion: 0.09
Nodes (30): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+22 more)

### Community 47 - "applyChangesFromLog"
Cohesion: 0.18
Nodes (18): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+10 more)

### Community 48 - "ApplyWorkspaceGrants"
Cohesion: 0.16
Nodes (10): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromProjectAccess(), Access, fakeWorkspaceStore (+2 more)

### Community 49 - "getJSON"
Cohesion: 0.14
Nodes (9): githubHeaders(), getJSON(), ownerAndRepo(), headerValue(), bitbucket, Branch, BranchPage, Group (+1 more)

### Community 51 - "Federated"
Cohesion: 0.18
Nodes (4): fakeStore, CreateFederatedParams, Federated, UpdateFederatedParams

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (149): archiveLimits, tarEntry, expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions() (+141 more)

### Community 53 - "Pat"
Cohesion: 0.19
Nodes (6): stringSlice(), newFakeStore(), fakeStore, Store, CreatePatParams, Pat

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "FederatedClaim"
Cohesion: 0.16
Nodes (5): federatedStub, Store, CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 56 - "._Project"
Cohesion: 0.13
Nodes (3): ProjectAccessConnection, ProjectAccessEdge, ProjectEdge

### Community 57 - "net/http.Handler"
Cohesion: 0.03
Nodes (86): main(), run(), shutdownTelemetryWith(), main(), run(), Deps, handler, requireUUIDParams() (+78 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.06
Nodes (60): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), evaluationRow(), policyTestAPI(), servePolicy() (+52 more)

### Community 61 - "context.Context"
Cohesion: 0.02
Nodes (45): replay, startScheduler(), Global Constraints, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 3: Rotation scan and re-encryption, fakeStore, NewDispatcher() (+37 more)

### Community 62 - "graphql/collections.go"
Cohesion: 0.11
Nodes (21): collectionSpec, listArgs, page, accessEdges(), afterString(), column(), jobEdges(), notificationConfigurationEdges() (+13 more)

### Community 63 - "store.Tag"
Cohesion: 0.06
Nodes (3): tagStub, Tag, Workspacetag

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.06
Nodes (66): fakeLocker, JobLocker, gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource() (+58 more)

### Community 67 - "Authenticate"
Cohesion: 0.09
Nodes (26): Deps, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIDocumentsMatchTheSchema(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema() (+18 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "Organization"
Cohesion: 0.07
Nodes (5): missingOrganizationStub, templateStub, demoOrganizations(), Organization, Template

### Community 70 - "Executor"
Cohesion: 0.05
Nodes (32): Executor, logSink, policyResult, policySummary, policyViolation, redactor, isTerminalStatus(), isTransient() (+24 more)

### Community 71 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 72 - ".server"
Cohesion: 0.26
Nodes (10): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook() (+2 more)

### Community 73 - "Step"
Cohesion: 0.08
Nodes (5): captureSteps(), GetArchiveRow, Step, stubQuerier, stubStore

### Community 74 - "stubStore"
Cohesion: 0.12
Nodes (3): SetJobPRDetailsParams, SetWorkspaceLockParams, stubStore

### Community 75 - "payload_test.go"
Cohesion: 0.09
Nodes (38): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+30 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 78 - "New"
Cohesion: 0.12
Nodes (21): Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, New(), newHandler() (+13 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "Resolver"
Cohesion: 0.14
Nodes (8): ProjectResolver, Resolver, SubscriptionResolver, TestOwnerRule(), streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 81 - "Deps"
Cohesion: 0.12
Nodes (10): groupVerifier, stubDexVerifier, stubIdentityVerifier, fakeVerifier, fakeIssuer, groupVerifier, stubDexVerifier, stringPtr() (+2 more)

### Community 82 - "Claims"
Cohesion: 0.13
Nodes (15): Claims, Type, Validator, ClaimsFromContext(), Classify(), TestClassify(), TestEffectiveStepIDFromJTI(), runnerClaims() (+7 more)

### Community 83 - "stubPATService"
Cohesion: 0.27
Nodes (5): stubPATService, stubTeamTokens, timePtr(), Token, Token

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "IssuerKeys"
Cohesion: 0.16
Nodes (9): DexValidator, IssuerKeys, Service, contains(), stringSlice(), decodeJWKPart(), NewIssuerKeys(), rsaPublicKey() (+1 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "registryStub"
Cohesion: 0.03
Nodes (25): registryStub, filterVersions(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, CreateImplementationParams (+17 more)

### Community 89 - "fakeStore"
Cohesion: 0.18
Nodes (16): strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+8 more)

### Community 90 - ".CreateWebhookEvent"
Cohesion: 0.21
Nodes (3): CreateWebhookEventParams, UpdateWebhookEventParams, WebhookEvent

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
Cohesion: 0.11
Nodes (7): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, sharedStub

### Community 96 - "plan.go"
Cohesion: 0.20
Nodes (18): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+10 more)

### Community 97 - ".streamStepLog"
Cohesion: 0.14
Nodes (15): compareStreamIDs(), isTerminal(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey(), TestCompareStreamIDs() (+7 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "store.Job"
Cohesion: 0.06
Nodes (14): jobStub, cancelRunStore, statusQuerier, isCancelledStatus(), captureJobs(), driftSourceJob(), isCancelledStatus(), Publisher (+6 more)

### Community 101 - "newTestExecutor"
Cohesion: 0.18
Nodes (14): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+6 more)

### Community 102 - "newTestService"
Cohesion: 0.16
Nodes (17): AuthorizeRequest, fakeStore, NewCodeVerifier(), TestNewCodeVerifier(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), codeFromLocation(), newFakeStore() (+9 more)

### Community 103 - "Service"
Cohesion: 0.22
Nodes (7): contains(), decodeSecret(), New(), stringPtr(), SoftDeleteTeamTokenParams, Service, Store

### Community 104 - "runTriggerAPI"
Cohesion: 0.13
Nodes (22): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+14 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "newService"
Cohesion: 0.21
Nodes (14): decodeSecret(), New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 108 - "store.Vc"
Cohesion: 0.05
Nodes (6): vcsStub, encryptedStore, fakeQuerier, NotificationConfiguration, Ssh, Vc

### Community 114 - "store.Team"
Cohesion: 0.11
Nodes (3): teamStub, fakeOrganizationStore, Team

### Community 115 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 116 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "ProjectAccess"
Cohesion: 0.33
Nodes (3): contains(), contains(), ProjectAccess

### Community 121 - "newDispatcher"
Cohesion: 0.13
Nodes (22): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling() (+14 more)

### Community 122 - "hcl_test.go"
Cohesion: 0.13
Nodes (27): zipNames(), blockAttributes(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation(), TestQuotedHeredocMarkerStillEndsTheHeredoc() (+19 more)

### Community 123 - "webhook/providers.go"
Cohesion: 0.26
Nodes (10): azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef, githubCommit, githubPayload (+2 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.11
Nodes (16): fakeQueue, JobQueue, Extract(), Inject(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop() (+8 more)

### Community 128 - "store.History"
Cohesion: 0.09
Nodes (5): artifactStore, historyStub, reliabilityStore, GetHistoryBeforeParams, History

### Community 133 - "job"
Cohesion: 0.27
Nodes (8): job, job_organization_idx, job_workspace_idx, idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event, job_pr_comment_pending_idx

### Community 139 - "newFakeProvider"
Cohesion: 0.24
Nodes (20): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage(), TestGitHubAppTestNamesTheApp() (+12 more)

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - ".Query"
Cohesion: 0.04
Nodes (14): createTestWorkspace(), DBTX, GetWorkspaceByNameParams, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListSSHKeySecretsAfterParams (+6 more)

### Community 144 - "doJSON"
Cohesion: 0.12
Nodes (9): isDigits(), retryableCommitStatus(), doJSON(), githubOwnerAndRepo(), github, gitlab, provider, PullRequestInfo (+1 more)

### Community 147 - "newStubStore"
Cohesion: 0.22
Nodes (30): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+22 more)

### Community 149 - "authorized"
Cohesion: 0.67
Nodes (3): authorized(), claimsMatch(), claimValueMatches()

### Community 150 - "net/http.Request"
Cohesion: 0.05
Nodes (22): API, authorization, New(), param(), parseList(), unknownCollection(), authorizationFrom(), isWriteMethod() (+14 more)

### Community 151 - "New"
Cohesion: 0.29
Nodes (7): Deps, ConsentPage(), ErrorPage(), New(), writeHTML(), writeJSON(), TestConsentPageEscapesAndShowsLimits()

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "Handler"
Cohesion: 0.17
Nodes (8): applyStepStatus(), contextLock(), sanitizeContextDocument(), sanitizeContextNode(), writeEndEvent(), writeLiveEvent(), Handler, liveEvent

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "rsql.Node"
Cohesion: 0.06
Nodes (20): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+12 more)

### Community 157 - "Load"
Cohesion: 0.16
Nodes (21): Config, Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst(), envInt64(), envList() (+13 more)

### Community 158 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 159 - "where_test.go"
Cohesion: 0.38
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.35
Nodes (10): idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule, idx_policy_param_set, idx_policy_set_org, policy_attachment, policy_exemption (+2 more)

### Community 164 - ".Exchange"
Cohesion: 0.20
Nodes (8): TokenResponse, ChallengeS256(), TestPKCEMatchesTheRFCVector(), VerifyS256(), decodeGroups(), int32Value(), stringValue(), TestStartAuthorizationRejectsBadRequests()

### Community 165 - "loadPage"
Cohesion: 0.24
Nodes (3): DB, failingDB, loadPage()

### Community 166 - "context.Context"
Cohesion: 0.02
Nodes (15): policyStub, captureLogPublisher, fakeQueue, JobQueue, LogPublisher, fakePinger, SpanID(), fakeBackend (+7 more)

### Community 167 - "Permissions"
Cohesion: 0.18
Nodes (10): canManageCollection(), canManageJob(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 168 - "IdentityFromContext"
Cohesion: 0.12
Nodes (10): Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), writePlainJSON(), IdentityFromContext(), TestIdentityRoundTripsThroughContext(), WithIdentity(), ExtractToken() (+2 more)

### Community 169 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 170 - "grantsAPI"
Cohesion: 0.31
Nodes (10): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName(), TestWorkspaceAccessCreateWithoutNameConflicts() (+2 more)

### Community 174 - "idsFrom"
Cohesion: 0.11
Nodes (9): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, ResolverRoot, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom() (+1 more)

### Community 175 - "Event"
Cohesion: 0.29
Nodes (4): EventSource, fakeEvents, Bus, Event

### Community 177 - "opabinary_test.go"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 178 - "Deps"
Cohesion: 0.33
Nodes (4): AccessTokenStore, Deps, PATService, TeamTokenService

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 181 - "names.go"
Cohesion: 0.33
Nodes (8): TestValidateOrganization(), TestValidateProject(), TestValidateWorkspace(), ValidateOrganization(), ValidateProject(), validateRequiredAndLength(), validateSlug(), ValidateWorkspace()

### Community 182 - ".createVCS"
Cohesion: 0.39
Nodes (6): vcsAttrs, strPtr(), strValue(), decodeVCSAttrs(), validVCSEnum(), vcsEnumOrDefault()

### Community 185 - "policy_evaluation"
Cohesion: 0.21
Nodes (9): step, step_job_idx, step_job_number_idx, idx_eval_job, idx_eval_job_step, policy_evaluation, policy_override, idx_notification_outbox_status_created_date (+1 more)

### Community 186 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 187 - "Service"
Cohesion: 0.14
Nodes (9): Exchanger, Service, Store, TokenIssuer, cliRedirect(), hashCode(), NewService(), randomToken() (+1 more)

### Community 188 - "parseContextPatch"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 189 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 190 - "query.go"
Cohesion: 0.47
Nodes (3): parseWorkspaceQuery(), tagFilter, workspaceQuery

### Community 192 - "stubQuerier"
Cohesion: 0.02
Nodes (10): stubLists, stubQuerier, scopeIDs(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow() (+2 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "azure"
Cohesion: 0.20
Nodes (9): azureBranch(), azureEventTypes(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), bitbucketEvents(), azure, azureRepo (+1 more)

### Community 196 - "Permission"
Cohesion: 0.40
Nodes (5): Permission(), TestBitbucketRepositoryPermissionReadsOnlyTheAuthor(), TestBitbucketRepositoryPermissionRefusesAnUnfilteredPage(), TestGitHubRepositoryPermission(), TestGitLabRepositoryPermissionUsesTheAccessLevel()

### Community 198 - "strPtr"
Cohesion: 0.50
Nodes (4): strPtr(), TestResolveOrganization(), TestResolveOrganizationUsesTheRequestedOrganization(), TestResolveWorkspaceAddsGrantRows()

### Community 199 - "teamTestAPI"
Cohesion: 0.67
Nodes (3): newTeamStub(), teamTestAPI(), TestTeamJSONAPI()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 205 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.04
Nodes (27): gitConfig, preparedWorkspace, TestGitSourceDetection(), TestSanitizeGitURL(), transient(), contentIDFromSource(), gitEnv(), gitSource() (+19 more)

### Community 208 - "releases_test.go"
Cohesion: 0.36
Nodes (11): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+3 more)

### Community 209 - "sshAgentStub"
Cohesion: 0.06
Nodes (5): sshAgentStub, workspaceStub, policyNotifyStore, WorkspaceNameTakenByOtherParams, WorkspaceNameTakenParams

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 229 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 231 - "newService"
Cohesion: 0.19
Nodes (11): stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret() (+3 more)

### Community 234 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.03
Nodes (35): policyExemptionAttrs, waitFor(), bucket, limiter, defaultRetryDelay(), backoff(), strPtr(), blockedDelivery() (+27 more)

### Community 242 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 246 - "deliver_test.go"
Cohesion: 0.07
Nodes (46): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+38 more)

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 250 - "notification_outbox"
Cohesion: 0.60
Nodes (5): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 269 - "log/slog.Logger"
Cohesion: 0.05
Nodes (25): metricsSource, formatOldKeys(), logReport(), Deps, Deps, fakeStats, Metrics, Pinger (+17 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.08
Nodes (33): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+25 more)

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 745 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **80 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `context.Context` to `store.History`, `Schedule`, `NewCipher`, `.QueryRow`, `collectionStub`, `stubStore`, `Refresher`, `Globalvar`, `log/slog.Logger`, `.Query`, `stubQuerier`, `New`, `store.Action`, `NewContext`, `api/main.go`, `Agent`, `context.Context`, `PolicyEvaluation`, `.CreateNotificationTrigger`, `newRegistryStub`, `PolicyOverride`, `Deps`, `Federated`, `testing.T`, `Pat`, `FederatedClaim`, `.CreateAccess`, `net/http.Handler`, `.CreateNotificationConfiguration`, `tfe_test.go`, `store.Tag`, `stubQuerier`, `.IssueCliAuthCode`, `.SetCliAuthSessionIdentity`, `Organization`, `.SoftDeletePat`, `teamTestAPI`, `Step`, `stubStore`, `New`, `sshAgentStub`, `Claims`, `registryStub`, `fakeStore`, `.CreateWebhookEvent`, `Handler`, `RepoWebhook`, `store.Job`, `newTestExecutor`, `Service`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `.CreateProjectAccess`, `store.Vc`, `CliAuthSession`, `store.Team`, `deliver_test.go`, `TeamToken`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05290322580645161 - nodes in this community are weakly interconnected._
- **Why does `API` connect `net/http.Request` to `net/http.ResponseWriter`, `WriteError`, `IdentityFromContext`, `Webhook`, `Deps`, `.updateWorkspaceRelationship`, `.createVCS`, `api/main.go`, `net/http.Handler`, `.listVCSRepositories`, `Link`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.05291970802919708 - nodes in this community are weakly interconnected._
- **Why does `stubQuerier` connect `stubQuerier` to `net/http.ResponseWriter`, `.QueryRow`, `collectionStub`, `stubStore`, `Webhook`, `Globalvar`, `stubQuerier`, `Access`, `store.Action`, `api/main.go`, `Agent`, `context.Context`, `ApplyWorkspaceGrants`, `testing.T`, `context.Context`, `store.Tag`, `Organization`, `Step`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `sshAgentStub`, `.CreateWebhookEvent`, `RepoWebhook`, `store.Job`, `store.Vc`, `store.Team`, `ProjectAccess`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._