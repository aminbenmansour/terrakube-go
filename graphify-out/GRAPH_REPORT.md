# Graph Report - terrakube-go  (2026-12-06)

## Corpus Check
- 766 files · ~404,416 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 6755 nodes · 33240 edges · 264 communities (187 shown, 77 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5263 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `c2a96605`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- stubQuerier
- NewCipher
- 0001_core.sql
- New
- Cipher
- stubStore
- newFixture
- New
- Workspace
- logSink
- jobs
- net/http/httptest.ResponseRecorder
- Ssh
- store.Step
- Flags
- New
- sqlc Generation Config
- clilogin/handler.go
- net/http/httptest.ResponseRecorder
- upstreamCapture
- ModuleVersion
- .build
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
- Workspacetag
- newRegistryStub
- Module
- applyChangesFromLog
- TemplateConnection
- githubApp
- Go Module Definition
- newFakeProvider
- testing.T
- Pat
- executor-e2e.sh
- FederatedClaim
- Job
- NewPublicRegistry
- package.json
- Contributing Guide
- tfe_test.go
- Querier
- NotificationTriggerConnection
- Workspacetag
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- New
- Executor
- ParseRSQL
- ApplyWorkspaceGrants
- Vc
- Secret encryption at rest — design
- organization
- Provider
- vcs/vcs.go
- graphql/models.go
- ._Job
- Deps
- backup.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- REST contract, captured from upstream
- store.Project
- pat.py
- where_test.go
- runTriggerAPI
- models_gen.go
- .node
- log/slog.Logger
- Kubernetes
- Import and export
- Handler
- RepoWebhook
- newTestExecutor
- store.Access
- environment
- Dispatcher
- Event
- github.com/aminbenmansour/terrakube-go/internal/storage.Backend
- newTestService
- Implementation
- Security policy
- newService
- Globalvar
- ui-rest-inventory.sh
- registryStub
- fake-terraform.sh
- stubStore
- stubQuerier
- deliver_test.go
- github.com/99designs/gqlgen/graphql.Marshaler
- tarGzEntries
- ui-smoke.sh
- newDispatcher
- payload_test.go
- Deps
- capture.sh
- 0008_action.sql
- WorkspaceConnection
- rsql.Node
- Permissions
- compare.sh
- start.sh
- job
- grantsAPI
- where.go
- cron.go
- steps
- New
- .server
- doJSON
- vcsDiscoveryAPI
- Organization
- newStubStore
- Review Focus
- API
- ParseRSQL
- 0005_graphql_entities.sql
- parseContextPatch
- 0029_provider_module.sql
- vcs
- ListSpec
- Load
- ui.go
- .listVCSRepositories
- 0030_policy.sql
- Review Focus
- fakeStore
- canonicalVersions
- fakeStore
- policyStub
- Schedule
- net/http.Handler
- .QueryRow
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- Metrics
- transientError
- graphql/collections.go
- ParsePage
- compareStreamIDs
- workspaceTagBindings
- Threat model
- newExecutionContext
- parser
- tfstate.Layout
- policy_evaluation
- CliAuthSession
- .Query
- applyChangesFromLog
- RSQL filters in SQL — design
- azure
- stubStore
- 0009_collection.sql
- WebhookEvent
- releases_test.go
- Dispatcher
- listQuery
- context.Context
- AccessConnection
- .CreateOrganization
- NewShared
- Repository
- TeamToken
- .ListOrganizations
- renderChangesTable
- workspace_run_trigger
- deliver_test.go
- webhook
- notification_outbox
- Observability
- clilogin/handler_test.go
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
2. `Querier` - 402 edges
3. `Queries` - 356 edges
4. `API` - 334 edges
5. `New()` - 220 edges
6. `WriteError()` - 194 edges
7. `stubQuerier` - 178 edges
8. `Job` - 127 edges
9. `param()` - 117 edges
10. `ParseFieldsets()` - 110 edges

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

## Communities (264 total, 77 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (24): WriteResource(), BlockingReason(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), parseRunID(), stepStatusTFE(), stepStatusValue() (+16 more)

### Community 1 - "WriteError"
Cohesion: 0.06
Nodes (69): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+61 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "stubQuerier"
Cohesion: 0.02
Nodes (10): actionFilter, actionStub, collectionStub, stubQuerier, parseActionFilter(), Action, Collection, Item (+2 more)

### Community 4 - "NewCipher"
Cohesion: 0.08
Nodes (53): connect(), main(), run(), main(), run(), main(), run(), Locker (+45 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.15
Nodes (19): history, history_workspace_idx, project, project_organization_idx, tag, tag_org_name_uq, variable, variable_workspace_idx (+11 more)

### Community 6 - "New"
Cohesion: 0.16
Nodes (18): New(), New(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope(), TestGetStepLogRequiresToken() (+10 more)

### Community 7 - "Cipher"
Cohesion: 0.07
Nodes (40): tableSpec, Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries (+32 more)

### Community 8 - "stubStore"
Cohesion: 0.13
Nodes (6): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams, SetWorkspaceLastJobParams

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.10
Nodes (35): TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID(), nonEmptyPtr(), NormalizeRepository(), terrakubeCommand() (+27 more)

### Community 11 - "Workspace"
Cohesion: 0.09
Nodes (11): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), webhookEventResource() (+3 more)

### Community 13 - "logSink"
Cohesion: 0.09
Nodes (16): logSink, policyResult, policySummary, policyViolation, driftSourceJob(), applyPolicyExemptions(), confinedDir(), derefString() (+8 more)

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.11
Nodes (33): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+25 more)

### Community 16 - "Ssh"
Cohesion: 0.04
Nodes (6): sshAgentStub, workspaceStub, Agent, CreateWorkspaceParams, Ssh, UpdateWorkspaceParams

### Community 17 - "store.Step"
Cohesion: 0.14
Nodes (5): captureSteps(), CreateStepParams, GetStepByJobAndNumberParams, Step, UpdateStepStatusParams

### Community 18 - "Flags"
Cohesion: 0.26
Nodes (21): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+13 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (69): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+61 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "clilogin/handler.go"
Cohesion: 0.21
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 22 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.08
Nodes (39): federatedServe(), federatedTestStore(), TestFederatedClaimRoutes(), TestFederatedRoutes(), TestFederatedTokenIsRefused(), decodeAtomicResults(), serveAtomic(), TestAtomicOperationCreatesAWorkspace() (+31 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "ModuleVersion"
Cohesion: 0.11
Nodes (13): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), isUniqueViolation(), compareNumeric(), comparePrerelease(), compareSemver() (+5 more)

### Community 25 - ".build"
Cohesion: 0.18
Nodes (12): collectionSpec, listArgs, afterString(), column(), predicate(), OrderBy(), ParseSort(), TestOrderByRendersSQL() (+4 more)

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
Nodes (63): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+55 more)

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

### Community 44 - "Workspacetag"
Cohesion: 0.12
Nodes (7): parseWorkspaceQuery(), matchesTagFilters(), CreateWorkspaceTagParams, UpdateWorkspaceTagValueParams, Workspacetag, tagFilter, workspaceQuery

### Community 45 - "newRegistryStub"
Cohesion: 0.12
Nodes (25): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+17 more)

### Community 46 - "Module"
Cohesion: 0.17
Nodes (5): refreshStore, CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 47 - "applyChangesFromLog"
Cohesion: 0.18
Nodes (18): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+10 more)

### Community 49 - "githubApp"
Cohesion: 0.13
Nodes (6): splitGitHubRepository(), Branch, BranchPage, githubApp, provider, RunStatus

### Community 51 - "newFakeProvider"
Cohesion: 0.24
Nodes (19): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+11 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (175): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+167 more)

### Community 53 - "Pat"
Cohesion: 0.14
Nodes (7): stringSlice(), fakeStore, Service, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "FederatedClaim"
Cohesion: 0.05
Nodes (25): federatedStub, DexValidator, IssuerKeys, fakeStore, Service, Store, contains(), stringSlice() (+17 more)

### Community 56 - "Job"
Cohesion: 0.05
Nodes (14): cancelRunStore, statusQuerier, isCancelledStatus(), captureJobs(), Publisher, publishingStore, stubQuerier, fakeStore (+6 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.11
Nodes (28): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+20 more)

### Community 61 - "Querier"
Cohesion: 0.02
Nodes (6): replay, fakeStore, PinJobResolvedVersionParams, Querier, Queries, RecordJobPRCommentParams

### Community 63 - "Workspacetag"
Cohesion: 0.09
Nodes (3): tagStub, CreateTagParams, Tag

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.05
Nodes (71): redactor, appliedVersions(), applyMigration(), Migrate(), path(), gitOutput(), initGitRepo(), requireGit() (+63 more)

### Community 67 - "Authenticate"
Cohesion: 0.07
Nodes (34): Deps, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIDocumentsMatchTheSchema() (+26 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "New"
Cohesion: 0.10
Nodes (22): main(), run(), NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken() (+14 more)

### Community 70 - "Executor"
Cohesion: 0.06
Nodes (26): Executor, gitConfig, preparedWorkspace, TestGitSourceDetection(), TestSanitizeGitURL(), isCancelledStatus(), isTerminalStatus(), isTransient() (+18 more)

### Community 71 - "ParseRSQL"
Cohesion: 0.24
Nodes (6): And, Compare, Node, Op, Or, parser

### Community 72 - "ApplyWorkspaceGrants"
Cohesion: 0.18
Nodes (10): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromAccess(), FlagsFromProjectAccess(), stringValue() (+2 more)

### Community 73 - "Vc"
Cohesion: 0.04
Nodes (14): nestedStub, vcsStub, policyNotifyStore, newVCSStub(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI(), encryptedStore (+6 more)

### Community 74 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Provider"
Cohesion: 0.19
Nodes (4): CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 78 - "vcs/vcs.go"
Cohesion: 0.09
Nodes (41): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+33 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 81 - "Deps"
Cohesion: 0.07
Nodes (22): AccessTokenStore, Deps, groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens (+14 more)

### Community 82 - "backup.go"
Cohesion: 0.11
Nodes (30): Archive, ExportOptions, ImportOptions, Report, TableReport, logReport(), main(), readArchive() (+22 more)

### Community 83 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.04
Nodes (37): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), channelLabel(), Configuration (+29 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "store.Project"
Cohesion: 0.18
Nodes (6): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), fakeWorkspaceStore

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "where_test.go"
Cohesion: 0.38
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 88 - "runTriggerAPI"
Cohesion: 0.24
Nodes (13): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+5 more)

### Community 89 - "models_gen.go"
Cohesion: 0.07
Nodes (9): OrganizationConnection, OrganizationEdge, PageInfo, ProjectAccessConnection, ProjectAccessEdge, Query, Subscription, WorkspaceTagConnection (+1 more)

### Community 91 - "log/slog.Logger"
Cohesion: 0.17
Nodes (15): shutdownTelemetryWith(), formatOldKeys(), logReport(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails() (+7 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.06
Nodes (39): Claims, Type, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI(), runnerClaims() (+31 more)

### Community 95 - "RepoWebhook"
Cohesion: 0.11
Nodes (7): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, sharedStub

### Community 96 - "newTestExecutor"
Cohesion: 0.19
Nodes (13): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+5 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "Dispatcher"
Cohesion: 0.22
Nodes (10): NewDispatcher(), strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt() (+2 more)

### Community 100 - "Event"
Cohesion: 0.29
Nodes (4): EventSource, fakeEvents, Bus, Event

### Community 101 - "github.com/aminbenmansour/terrakube-go/internal/storage.Backend"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 102 - "newTestService"
Cohesion: 0.15
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 103 - "Implementation"
Cohesion: 0.22
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 108 - "Globalvar"
Cohesion: 0.11
Nodes (3): globalVarStub, variableStore, Globalvar

### Community 110 - "registryStub"
Cohesion: 0.13
Nodes (6): registryStub, filterVersions(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 115 - "stubQuerier"
Cohesion: 0.17
Nodes (3): fakeOrganizationStore, OrganizationStore, stubQuerier

### Community 116 - "deliver_test.go"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 118 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 121 - "newDispatcher"
Cohesion: 0.13
Nodes (22): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling() (+14 more)

### Community 122 - "payload_test.go"
Cohesion: 0.06
Nodes (63): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+55 more)

### Community 123 - "Deps"
Cohesion: 0.08
Nodes (31): fakeQueue, JobQueue, requestLogger(), strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore() (+23 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 128 - "Permissions"
Cohesion: 0.18
Nodes (10): canManageCollection(), canManageJob(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 133 - "job"
Cohesion: 0.27
Nodes (8): job, job_organization_idx, job_workspace_idx, idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event, job_pr_comment_pending_idx

### Community 135 - "grantsAPI"
Cohesion: 0.31
Nodes (10): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName(), TestWorkspaceAccessCreateWithoutNameConflicts() (+2 more)

### Community 140 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 143 - ".server"
Cohesion: 0.26
Nodes (10): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook() (+2 more)

### Community 144 - "doJSON"
Cohesion: 0.16
Nodes (9): bitbucketEvents(), githubHeaders(), doJSON(), githubOwnerAndRepo(), headerValue(), github, gitlab, PullRequestInfo (+1 more)

### Community 145 - "vcsDiscoveryAPI"
Cohesion: 0.39
Nodes (9): decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGitHubAppUsesTheStoredAppID(), TestVCSDiscoveryGroups(), TestVCSDiscoveryRejectsBadRequests(), TestVCSDiscoveryRepositoriesAndBranches(), TestVCSDiscoveryTestConnection() (+1 more)

### Community 146 - "Organization"
Cohesion: 0.25
Nodes (3): missingOrganizationStub, demoOrganizations(), Organization

### Community 147 - "newStubStore"
Cohesion: 0.21
Nodes (28): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored(), TestGitHubNonCommandCommentIsIgnored(), TestGitHubPlanCommentStartsPRRun() (+20 more)

### Community 149 - "Review Focus"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 150 - "API"
Cohesion: 0.06
Nodes (11): API, New(), param(), parseList(), unknownCollection(), providerWarnings(), validRegistryIdentifier(), validRegistryVersion() (+3 more)

### Community 151 - "ParseRSQL"
Cohesion: 0.48
Nodes (6): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors()

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "parseContextPatch"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "ListSpec"
Cohesion: 0.20
Nodes (8): exists(), likePattern(), relate(), Compare, Op, Attr, Kind, ListSpec

### Community 157 - "Load"
Cohesion: 0.14
Nodes (22): Config, Storage, Task 2: Serve archived logs from `/tfoutput/v1`, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64() (+14 more)

### Community 158 - "ui.go"
Cohesion: 0.20
Nodes (14): envConfig(), exists(), New(), get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound() (+6 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.35
Nodes (10): idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule, idx_policy_param_set, idx_policy_set_org, policy_attachment, policy_exemption (+2 more)

### Community 162 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 163 - "fakeStore"
Cohesion: 0.03
Nodes (15): templateStub, newTemplateStub(), TestTemplateJSONAPI(), backoff(), NewDispatcher(), TestBackoffGrowsAndCaps(), Dispatcher, fakeStore (+7 more)

### Community 164 - "canonicalVersions"
Cohesion: 0.33
Nodes (6): canonicalVersions(), isSemver(), normalizeTag(), TestCanonicalVersionsSkipsCollisions(), TestNormalizeTag(), versionRef

### Community 165 - "fakeStore"
Cohesion: 0.05
Nodes (11): artifactStore, historyStub, reliabilityStore, TestHandleGivesUpAfterMaxAttempts(), CreateHistoryParams, GetArchiveRow, GetHistoryBeforeParams, UpdateHistoryOutputParams (+3 more)

### Community 166 - "policyStub"
Cohesion: 0.04
Nodes (14): policyStub, CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, PolicyAttachment, PolicyExemption (+6 more)

### Community 167 - "Schedule"
Cohesion: 0.11
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 168 - "net/http.Handler"
Cohesion: 0.05
Nodes (40): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON() (+32 more)

### Community 169 - ".QueryRow"
Cohesion: 0.03
Nodes (16): policyCheckOutput(), ApproveJobParams, Content, CreateWebhookParams, FindReusablePlanPRCommentParams, GetJobByWorkspaceAndTriggerParams, GetPolicyEvaluationByJobAndStepParams, GetProjectByNameParams (+8 more)

### Community 172 - "Metrics"
Cohesion: 0.14
Nodes (4): metricsSource, fakeStats, Metrics, StatsSource

### Community 174 - "graphql/collections.go"
Cohesion: 0.03
Nodes (32): ComplexityRoot, DB, DirectiveRoot, failingDB, NotificationConfigurationResolver, OrganizationResolver, page, ProjectConnection (+24 more)

### Community 175 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 176 - "compareStreamIDs"
Cohesion: 0.67
Nodes (3): compareStreamIDs(), splitStreamID(), TestCompareStreamIDs()

### Community 178 - "workspaceTagBindings"
Cohesion: 0.20
Nodes (10): nestedDocument, RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), identifierStringAttribute(), validateTagBindings(), workspaceTagBindings(), RequestRelationship (+2 more)

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 184 - "tfstate.Layout"
Cohesion: 0.07
Nodes (28): Validator, startScheduler(), waitFor(), Review Focus, Task 1: Archive the final step log, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, Deps (+20 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.21
Nodes (9): step, step_job_idx, step_job_number_idx, idx_eval_job, idx_eval_job_step, policy_evaluation, policy_override, idx_notification_outbox_status_created_date (+1 more)

### Community 187 - "CliAuthSession"
Cohesion: 0.05
Nodes (20): Dex, Exchanger, fakeDex, fakeStore, Service, Store, TokenIssuer, TokenResponse (+12 more)

### Community 189 - ".Query"
Cohesion: 0.05
Nodes (17): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+9 more)

### Community 192 - "applyChangesFromLog"
Cohesion: 0.19
Nodes (18): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+10 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "azure"
Cohesion: 0.26
Nodes (7): azureBranch(), azureEventTypes(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), azure, azureRepo

### Community 199 - "stubStore"
Cohesion: 0.11
Nodes (3): jobStub, policyStatus(), stubStore

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 203 - "WebhookEvent"
Cohesion: 0.19
Nodes (6): globToRegex(), matchPaths(), pathRegex(), CreateWebhookEventParams, UpdateWebhookEventParams, WebhookEvent

### Community 208 - "releases_test.go"
Cohesion: 0.18
Nodes (15): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+7 more)

### Community 210 - "Dispatcher"
Cohesion: 0.14
Nodes (13): connectionFor(), formatApply(), formatPlan(), jobURL(), statusIcon(), stepOutput(), strValue(), summary() (+5 more)

### Community 213 - "listQuery"
Cohesion: 0.14
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 215 - "context.Context"
Cohesion: 0.02
Nodes (34): cleanupReadCloser, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, captureLogPublisher, failingBackend, failingKeyBackend (+26 more)

### Community 227 - "NewShared"
Cohesion: 0.38
Nodes (11): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedGitHubBadSignatureIsRejected(), TestSharedGitHubPushStartsRunInMigratedWorkspace() (+3 more)

### Community 229 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 231 - "TeamToken"
Cohesion: 0.11
Nodes (17): decodeSecret(), New(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken() (+9 more)

### Community 242 - "renderChangesTable"
Cohesion: 0.29
Nodes (7): actionIcon(), changeAction(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 246 - "deliver_test.go"
Cohesion: 0.19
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
Cohesion: 0.12
Nodes (22): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+14 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "Team"
Cohesion: 0.10
Nodes (5): teamStub, contains(), newTeamStub(), TestTeamJSONAPI(), contains()

### Community 276 - "getJSON"
Cohesion: 0.18
Nodes (7): diffPaths(), TestBitbucketDiffPaths(), getJSON(), ownerAndRepo(), bitbucket, Group, RepositoryPage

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 684 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **77 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `stubQuerier`, `NewCipher`, `New`, `Cipher`, `stubStore`, `logSink`, `Ssh`, `store.Step`, `Team`, `New`, `newStubStore`, `ModuleVersion`, `api/main.go`, `fakeStore`, `fakeStore`, `policyStub`, `Schedule`, `net/http.Handler`, `.QueryRow`, `Metrics`, `newRegistryStub`, `Module`, `Workspacetag`, `testing.T`, `Pat`, `FederatedClaim`, `tfstate.Layout`, `Job`, `CliAuthSession`, `tfe_test.go`, `.Query`, `Workspacetag`, `Authenticate`, `stubStore`, `Vc`, `WebhookEvent`, `Provider`, `Deps`, `Dispatcher`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `.CreateOrganization`, `log/slog.Logger`, `Handler`, `RepoWebhook`, `newTestExecutor`, `Dispatcher`, `Implementation`, `.CreateNotificationConfiguration`, `TeamToken`, `.CreateProjectAccess`, `Globalvar`, `registryStub`, `stubStore`, `stubQuerier`, `deliver_test.go`, `.CreateAccess`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.07310108509423187 - nodes in this community are weakly interconnected._
- **Why does `API` connect `API` to `WriteError`, `net/http.Handler`, `Workspace`, `Deps`, `ModuleVersion`, `NewPublicRegistry`, `Link`, `api/main.go`, `.listVCSRepositories`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.05504464880714381 - nodes in this community are weakly interconnected._
- **Why does `Queries` connect `Querier` to `stubQuerier`, `NewCipher`, `Cipher`, `stubStore`, `Ssh`, `store.Step`, `New`, `Team`, `ModuleVersion`, `ListSpec`, `api/main.go`, `fakeStore`, `fakeStore`, `policyStub`, `Schedule`, `.QueryRow`, `Workspacetag`, `Module`, `Pat`, `FederatedClaim`, `Job`, `CliAuthSession`, `.Query`, `Workspacetag`, `store.SortKey`, `ApplyWorkspaceGrants`, `Vc`, `WebhookEvent`, `store.ProjectAccess`, `Provider`, `Deps`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `.CreateOrganization`, `RepoWebhook`, `store.Access`, `Implementation`, `.CreateNotificationConfiguration`, `TeamToken`, `.CreateProjectAccess`, `Globalvar`, `registryStub`, `.ListOrganizations`, `.CreateAccess`, `rsql.Node`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._