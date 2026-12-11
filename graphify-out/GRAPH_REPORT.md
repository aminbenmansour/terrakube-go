# Graph Report - terrakube-go  (2026-12-11)

## Corpus Check
- 803 files · ~444,306 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7269 nodes · 35498 edges · 260 communities (179 shown, 81 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5506 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `8e7b0815`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- New
- TFE API /remote/tfe/v2/
- Cipher
- run
- 0001_core.sql
- graphql/collections.go
- stubQuerier
- Import
- newFixture
- New
- FederatedClaim
- stubQuerier
- seedPolicyJob
- jobs
- net/http/httptest.ResponseRecorder
- Job
- TempArchive
- Flags
- New
- sqlc Generation Config
- webhook/providers.go
- collectionStub
- upstreamCapture
- store.Action
- Team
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
- Connection
- Handler
- newService
- azure
- Go Module Definition
- newDispatcher
- testing.T
- newService
- executor-e2e.sh
- authzRequest
- ParsePage
- net/http.Handler
- package.json
- Contributing Guide
- tfe_test.go
- context.Context
- ._Job
- Handler
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- Service
- fakeStore
- M4 run logs and artifacts Implementation Plan
- runTriggerAPI
- renderChangesTable
- sync.Mutex
- Workspace
- organization
- Service
- newRegistryStub
- graphql/models.go
- deliver_test.go
- auth.Identity
- sync.Mutex
- .QueryRow
- REST contract, captured from upstream
- Schedule
- pat.py
- stubPATService
- .handle
- History
- WorkspaceRunTrigger
- plan.go
- Kubernetes
- Import and export
- Handler
- fakeQuerier
- githubApp
- github.com/99designs/gqlgen/graphql.Marshaler
- environment
- idsFrom
- sshAgentStub
- newTestService
- ui_test.go
- where_test.go
- Security policy
- context.Context
- New
- OrganizationConnection
- ui-rest-inventory.sh
- getJSON
- fake-terraform.sh
- store.Access
- importArchive
- Executor
- CliAuthSession
- opabinary_test.go
- ui-smoke.sh
- Repository
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- hcl.go
- ParseRSQL
- capture.sh
- 0008_action.sql
- WebhookEvent
- .EnqueueJob
- newService
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- policyStub
- .listVCSRepositories
- with
- .SoftDeletePat
- .atomicWebhook
- failed
- store.Globalvar
- newStubStore
- cron.go
- net/http.ResponseWriter
- 0005_graphql_entities.sql
- 0029_provider_module.sql
- vcs
- jobflow_test.go
- 0030_policy.sql
- Refresher
- artifacts.go
- TeamToken
- transientError
- generated.go
- Event
- Metrics
- Threat model
- registryStub
- policy_evaluation
- address
- Dispatcher
- plan.go
- RSQL filters in SQL — design
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- .GetProject
- 0009_collection.sql
- StringOrInt
- rsql.Node
- Workspace
- releases_test.go
- github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook
- store.Template
- Secret encryption at rest — design
- tarGzEntries
- requireCommitOnBranch
- ._Project
- NewShared
- Content
- .Query
- streamEvents
- SendCommitStatus
- PolicyEvaluation
- store.Querier
- workspace_run_trigger
- PolicyOverride
- webhook
- Address
- NewPublicRegistry
- Observability
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
- with
- workspaceTagBindings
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
2. `Queries` - 370 edges
3. `API` - 348 edges
4. `New()` - 221 edges
5. `WriteError()` - 200 edges
6. `stubQuerier` - 197 edges
7. `Job` - 125 edges
8. `param()` - 118 edges
9. `ParseFieldsets()` - 111 edges
10. `Workspace` - 104 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go
- `Task 3: `/access-token/v1` permission endpoints` --references--> `Permissions`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (260 total, 81 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (30): WriteResource(), BlockingReason(), writeIndex(), configurationVersionResource(), policyCheckResource(), approvalGateStatus(), failedJobStatus(), optionalJSONList() (+22 more)

### Community 1 - "New"
Cohesion: 0.05
Nodes (78): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+70 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "Cipher"
Cohesion: 0.06
Nodes (43): formatOldKeys(), logReport(), Task 3: Rotation scan and re-encryption, Approaches considered, Command, Compatibility and docs, Decisions, Goals (+35 more)

### Community 4 - "run"
Cohesion: 0.03
Nodes (129): main(), run(), shutdownTelemetryWith(), connect(), main(), run(), main(), run() (+121 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "graphql/collections.go"
Cohesion: 0.11
Nodes (20): collectionSpec, listArgs, page, accessEdges(), afterString(), jobEdges(), loadPage(), notificationConfigurationEdges() (+12 more)

### Community 7 - "stubQuerier"
Cohesion: 0.03
Nodes (8): tagStub, parseWorkspaceQuery(), matchesTagFilters(), fakeWorkspaceStore, SetJobAddressesParams, stubQuerier, tagFilter, workspaceQuery

### Community 8 - "Import"
Cohesion: 0.06
Nodes (46): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, CookieSigner (+38 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.09
Nodes (38): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID() (+30 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.05
Nodes (26): federatedStub, DexValidator, IssuerKeys, Dex, fakeStore, Service, Store, contains() (+18 more)

### Community 12 - "stubQuerier"
Cohesion: 0.02
Nodes (4): stubLists, stubQuerier, scopeIDs(), CreateOrganizationParams

### Community 13 - "seedPolicyJob"
Cohesion: 0.06
Nodes (5): seedPolicyJob(), GetJobByWorkspaceAndTriggerParams, SetJobOverrideSourceParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (67): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+59 more)

### Community 16 - "Job"
Cohesion: 0.03
Nodes (28): jobStub, statusQuerier, isCancelledStatus(), captureJobs(), captureSteps(), driftSourceJob(), applyJobVariables(), jobVariableArguments() (+20 more)

### Community 18 - "Flags"
Cohesion: 0.11
Nodes (39): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canApproveJob(), canManageCollection() (+31 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (77): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+69 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "webhook/providers.go"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "store.Action"
Cohesion: 0.13
Nodes (3): actionFilter, actionStub, parseActionFilter()

### Community 25 - "Team"
Cohesion: 0.07
Nodes (6): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore, OrganizationStore, Team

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
Nodes (64): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+56 more)

### Community 31 - "Link"
Cohesion: 0.07
Nodes (57): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+49 more)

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

### Community 44 - "Connection"
Cohesion: 0.22
Nodes (20): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+12 more)

### Community 46 - "Handler"
Cohesion: 0.21
Nodes (7): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), Deps, Handler

### Community 47 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 49 - "azure"
Cohesion: 0.28
Nodes (6): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), azure, azureRepo

### Community 51 - "newDispatcher"
Cohesion: 0.09
Nodes (32): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling() (+24 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (195): fakeHooks, expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner() (+187 more)

### Community 53 - "newService"
Cohesion: 0.20
Nodes (5): stringSlice(), fakeStore, Store, CreatePatParams, Pat

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "authzRequest"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 56 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 57 - "net/http.Handler"
Cohesion: 0.06
Nodes (29): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+21 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.06
Nodes (64): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), evaluationRow(), policyTestAPI(), servePolicy() (+56 more)

### Community 61 - "context.Context"
Cohesion: 0.03
Nodes (36): cleanupReadCloser, waitFor(), S3, captureLogPublisher, failingBackend, failingKeyBackend, fakeLocker, fakeQueue (+28 more)

### Community 63 - "Handler"
Cohesion: 0.12
Nodes (16): applyStepStatus(), applyContextPatch(), contextLock(), parseContextPatch(), protectContextRevisions(), readContextValue(), sanitizeContextDocument(), sanitizeContextNode() (+8 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.04
Nodes (84): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive(), TestCloneConfigurationChecksOutCommit() (+76 more)

### Community 67 - "Authenticate"
Cohesion: 0.10
Nodes (28): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema() (+20 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "Service"
Cohesion: 0.16
Nodes (8): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), SoftDeleteTeamTokenParams, Service, Store

### Community 70 - "fakeStore"
Cohesion: 0.11
Nodes (6): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams, SetWorkspaceLastJobParams

### Community 71 - "M4 run logs and artifacts Implementation Plan"
Cohesion: 0.25
Nodes (7): Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph

### Community 72 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "sync.Mutex"
Cohesion: 0.15
Nodes (20): New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope(), TestGetStepLogRequiresToken() (+12 more)

### Community 75 - "Workspace"
Cohesion: 0.06
Nodes (13): AccessTokenStore, workspaceStub, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), TestWorkspaceLockExemptsItsOwnPRApplyRun() (+5 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Service"
Cohesion: 0.19
Nodes (4): PATService, TeamTokenService, stringPtr(), Service

### Community 78 - "newRegistryStub"
Cohesion: 0.11
Nodes (30): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+22 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "deliver_test.go"
Cohesion: 0.06
Nodes (48): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+40 more)

### Community 81 - "auth.Identity"
Cohesion: 0.12
Nodes (9): groupVerifier, stubDexVerifier, stubIdentityVerifier, fakeVerifier, fakeDex, fakeIssuer, groupVerifier, stubDexVerifier (+1 more)

### Community 82 - "sync.Mutex"
Cohesion: 0.15
Nodes (12): compareStreamIDs(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), TestCompareStreamIDs(), TestParseResumeID(), TestWriteDataSplitsMultilineOutput() (+4 more)

### Community 83 - ".QueryRow"
Cohesion: 0.02
Nodes (5): FindReusablePlanPRCommentParams, GetArchiveRow, GetStepByJobAndNumberParams, OrganizationNameTakenByOtherParams, UpdateStepStatusParams

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Schedule"
Cohesion: 0.11
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "stubPATService"
Cohesion: 0.24
Nodes (6): stubPATService, stubTeamTokens, timePtr(), timePtr(), Token, Token

### Community 88 - ".handle"
Cohesion: 0.09
Nodes (13): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), requestLogger(), Extract(), Inject(), exportedSpans() (+5 more)

### Community 89 - "History"
Cohesion: 0.10
Nodes (7): artifactStore, historyStub, reliabilityStore, isCancelledStatus(), CreateHistoryParams, GetHistoryByJobReferenceParams, History

### Community 91 - "plan.go"
Cohesion: 0.17
Nodes (19): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+11 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.08
Nodes (31): Claims, Type, Validator, Deps, handler, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials() (+23 more)

### Community 95 - "fakeQuerier"
Cohesion: 0.05
Nodes (7): nestedStub, encryptedStore, fakeQuerier, CreateVariableParams, SetJobVariablesParams, UpdateVariableParams, Variable

### Community 96 - "githubApp"
Cohesion: 0.08
Nodes (16): azureEventTypes(), bitbucketEvents(), splitGitHubRepository(), githubHeaders(), isDigits(), retryableCommitStatus(), doJSON(), githubOwnerAndRepo() (+8 more)

### Community 97 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.04
Nodes (14): AccessConnection, AccessEdge, NotificationConfigurationEdge, NotificationTriggerConnection, NotificationTriggerEdge, PageInfo, Query, Subscription (+6 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "idsFrom"
Cohesion: 0.12
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 101 - "sshAgentStub"
Cohesion: 0.05
Nodes (4): sshAgentStub, vcsStub, policyNotifyStore, dispatcherStore

### Community 102 - "newTestService"
Cohesion: 0.15
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 103 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 104 - "where_test.go"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "context.Context"
Cohesion: 0.02
Nodes (8): createTestProject(), MigrateWorkspaceProjectParams, Queries, RecordJobPRCommentParams, SetJobApprovalTeamParams, UpdateHistoryOutputParams, UpdateJobOutputParams, UpdateStepOutputParams

### Community 107 - "New"
Cohesion: 0.27
Nodes (11): oidcServer, New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature() (+3 more)

### Community 110 - "getJSON"
Cohesion: 0.15
Nodes (7): getJSON(), ownerAndRepo(), bitbucket, Branch, BranchPage, Group, RepositoryPage

### Community 114 - "store.Access"
Cohesion: 0.08
Nodes (15): fakeAccessTokenStore, contains(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), ApplyProjectGrants() (+7 more)

### Community 115 - "importArchive"
Cohesion: 0.31
Nodes (12): importArchive(), readFixture(), restrictToOrganization(), testCipher(), TestExportImportRoundTripsSecrets(), TestExportRedactsSecrets(), TestImportDryRunReportsMissingReference(), TestImportFixtureIsIdempotent() (+4 more)

### Community 116 - "Executor"
Cohesion: 0.05
Nodes (56): Executor, gitConfig, LogPublisher, logSink, policyResult, policySummary, policyViolation, preparedWorkspace (+48 more)

### Community 117 - "CliAuthSession"
Cohesion: 0.06
Nodes (18): Exchanger, fakeStore, Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups() (+10 more)

### Community 118 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 121 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.04
Nodes (27): policyExemptionAttrs, bucket, limiter, CreateSteps(), strPtr(), strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows() (+19 more)

### Community 122 - "hcl.go"
Cohesion: 0.05
Nodes (69): envWord, zipNames(), backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack() (+61 more)

### Community 123 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "WebhookEvent"
Cohesion: 0.19
Nodes (6): globToRegex(), matchPaths(), pathRegex(), CreateWebhookEventParams, UpdateWebhookEventParams, WebhookEvent

### Community 127 - ".EnqueueJob"
Cohesion: 0.11
Nodes (27): JobQueue, stubJobQueue, fakeQueue, JobQueue, addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest() (+19 more)

### Community 128 - "newService"
Cohesion: 0.29
Nodes (9): dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret(), TestVerifyRejectsAnExpiredToken() (+1 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "policyStub"
Cohesion: 0.04
Nodes (6): policyStub, ListActivePolicyExemptionsParams, PolicyAttachment, PolicyExemption, PolicySet, PolicySetParameter

### Community 141 - "with"
Cohesion: 0.05
Nodes (46): GH_TOKEN, dockerfile, service, jobs, publish, sbom, include, name (+38 more)

### Community 143 - ".atomicWebhook"
Cohesion: 0.07
Nodes (15): atomicOperation, webhookEventAttrs, webhookSyncRef, strPtr(), strValue(), atomicWorkspaceHref(), isAtomicRequest(), sharedWebhookProvider() (+7 more)

### Community 144 - "failed"
Cohesion: 0.11
Nodes (35): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), diffPaths(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffPaths() (+27 more)

### Community 145 - "store.Globalvar"
Cohesion: 0.05
Nodes (8): globalVarStub, cancelRunStore, variableStore, flowInputs(), commentAPI, mutableQuerier, terminalRaceQuerier, commentServer

### Community 147 - "newStubStore"
Cohesion: 0.16
Nodes (39): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+31 more)

### Community 149 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 150 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (10): API, New(), param(), parseList(), unknownCollection(), providerWarnings(), validRegistryIdentifier(), validRegistryVersion() (+2 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 158 - "jobflow_test.go"
Cohesion: 0.20
Nodes (22): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+14 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 166 - "Refresher"
Cohesion: 0.11
Nodes (23): isUniqueViolation(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+15 more)

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (33): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+25 more)

### Community 169 - "TeamToken"
Cohesion: 0.28
Nodes (3): CreateTeamTokenParams, TeamToken, fakeStore

### Community 174 - "generated.go"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 175 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 179 - "Metrics"
Cohesion: 0.14
Nodes (4): metricsSource, fakeStats, Metrics, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 181 - "registryStub"
Cohesion: 0.03
Nodes (27): missingOrganizationStub, registryStub, filterVersions(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), demoOrganizations() (+19 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "Dispatcher"
Cohesion: 0.35
Nodes (3): connectionFor(), strValue(), Dispatcher

### Community 191 - "plan.go"
Cohesion: 0.22
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 203 - "StringOrInt"
Cohesion: 0.08
Nodes (4): ComplexityRoot, NotificationConfigurationConnection, ProjectConnection, ProjectEdge

### Community 205 - "rsql.Node"
Cohesion: 0.06
Nodes (20): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+12 more)

### Community 208 - "releases_test.go"
Cohesion: 0.16
Nodes (19): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+11 more)

### Community 209 - "github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook"
Cohesion: 0.08
Nodes (8): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams, sharedStub

### Community 213 - "store.Template"
Cohesion: 0.13
Nodes (4): runTriggerStub, templateStub, newTemplateStub(), TestTemplateJSONAPI()

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 220 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 224 - "requireCommitOnBranch"
Cohesion: 0.40
Nodes (6): branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), gitEnv(), runGit()

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 230 - ".Query"
Cohesion: 0.03
Nodes (15): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+7 more)

### Community 233 - "streamEvents"
Cohesion: 0.09
Nodes (11): DB, failingDB, ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule(), streamEvents() (+3 more)

### Community 235 - "SendCommitStatus"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 237 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 242 - "store.Querier"
Cohesion: 0.04
Nodes (26): Deps, replay, startScheduler(), fakeStore, Deps, NewDispatcher(), Resolve(), jobURL() (+18 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "Address"
Cohesion: 0.33
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.15
Nodes (21): jwksServer, dexFixture, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken(), TestDexValidatorAcceptsAValidToken() (+13 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - "workspaceTagBindings"
Cohesion: 0.24
Nodes (9): RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), identifierStringAttribute(), validateTagBindings(), workspaceTagBindings(), RequestRelationship, ResourceIdentifier (+1 more)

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 757 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **81 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.ResponseWriter` to `New`, `.listVCSRepositories`, `.atomicWebhook`, `store.Querier`, `net/http.Handler`, `NewPublicRegistry`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `store.Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`store.Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.06355446355446355 - nodes in this community are weakly interconnected._
- **Why does `Queries` connect `context.Context` to `Cipher`, `run`, `policyStub`, `stubQuerier`, `FederatedClaim`, `seedPolicyJob`, `.SoftDeletePat`, `TempArchive`, `store.Globalvar`, `New`, `collectionStub`, `store.Action`, `Team`, `api/main.go`, `.CreateAccess`, `TeamToken`, `registryStub`, `newService`, `.CreateProjectAccess`, `Service`, `.GetProject`, `fakeStore`, `.CreateNotificationConfiguration`, `rsql.Node`, `Workspace`, `github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook`, `.QueryRow`, `Schedule`, `History`, `WorkspaceRunTrigger`, `fakeQuerier`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `Content`, `.Query`, `PolicyEvaluation`, `store.Querier`, `.CreateNotificationTrigger`, `store.Access`, `CliAuthSession`, `PolicyOverride`, `Address`, `WebhookEvent`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `New` be split into smaller, more focused modules?**
  _Cohesion score 0.04639022948882104 - nodes in this community are weakly interconnected._
- **Why does `seedPolicyJob()` connect `seedPolicyJob` to `NewLayout`, `run`, `policyStub`, `context.Context`, `Workspace`, `Workspace`, `Job`, `store.Querier`, `New`, `testing.T`, `.QueryRow`, `context.Context`, `api/main.go`?**
  _High betweenness centrality (0.012) - this node is a cross-community bridge._