# Graph Report - terrakube-go  (2026-12-12)

## Corpus Check
- 806 files · ~448,894 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7301 nodes · 35763 edges · 365 communities (202 shown, 163 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5531 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `5ae1e4c1`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- New
- TFE API /remote/tfe/v2/
- rotateValue
- backup.go
- 0001_core.sql
- graphql/collections.go
- workspaceStub
- clilogin/handler_test.go
- newFixture
- New
- FederatedClaim
- stubQuerier
- seedPolicyJob
- jobs
- net/http/httptest.ResponseRecorder
- Template
- New
- Flags
- New
- sqlc Generation Config
- webhook/providers.go
- Item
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
- store.Job
- New
- newService
- .Exec
- logSink
- Go Module Definition
- WebhookEvent
- testing.T
- newService
- executor-e2e.sh
- doJSON
- ParsePage
- net/http.Handler
- package.json
- Contributing Guide
- tfe_test.go
- time.Duration
- webhookWriteStub
- newDispatcher
- dex-config.yaml
- executionContext
- run
- graphql_test.go
- models
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- fakeStore
- .ListStepsByJob
- runTriggerAPI
- renderChangesTable
- Service
- store.Workspace
- organization
- sync.Mutex
- time.Time
- graphql/models.go
- deliver_test.go
- auth.Identity
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- Queries
- REST contract, captured from upstream
- Schedule
- pat.py
- Load
- .handle
- History
- WorkspaceRunTrigger
- plan.go
- Kubernetes
- Import and export
- Handler
- Variable
- failed
- github.com/99designs/gqlgen/graphql.Marshaler
- environment
- generated.go
- sshAgentStub
- NewPublicRegistry
- Ssh
- where_test.go
- Security policy
- context.Context
- Vc
- Module
- ui-rest-inventory.sh
- Version
- fake-terraform.sh
- Access
- idsFrom
- authzRequest
- newTestService
- ui-smoke.sh
- Repository
- retention/retention_test.go
- BuildPayload
- ParseRSQL
- capture.sh
- 0008_action.sql
- store.Querier
- .EnqueueJob
- Event
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- store.PolicyExemption
- opabinary_test.go
- .fetch
- with
- NewContext
- .atomicWebhook
- jobflow.Step
- store.Globalvar
- vcsStub
- newStubStore
- cron.go
- net/http.ResponseWriter
- .userMayRead
- 0005_graphql_entities.sql
- .environment
- 0029_provider_module.sql
- vcs
- bitbucket
- stubQuerier
- jobflow_test.go
- Deps
- 0030_policy.sql
- getJSON
- ModuleVersion
- fakeQuerier
- UpdateJobStatusParams
- artifacts.go
- TeamToken
- Webhook
- failingRow
- transientError
- Workspacetag
- dispatcherStore
- NotificationConfigurationConnection
- Provider
- Project
- Metrics
- Threat model
- Collection
- registryStub
- clilogin/handler.go
- PolicyAttachment
- policy_evaluation
- address
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- .QueryRow
- Implementation
- RSQL filters in SQL — design
- ProjectAccess
- CliAuthSession
- Tag
- stubQuerier
- Reference
- Secret key rotation — design
- 0009_collection.sql
- PolicySetParameter
- tfstate.Layout
- rsql.Node
- github.com/aminbenmansour/terrakube-go/internal/storage.Backend
- stubStore
- releases_test.go
- startScheduler
- fakeBackend
- Dispatcher
- models_gen.go
- newService
- Secret encryption at rest — design
- ._NotificationConfiguration
- fakeStore
- encryptedStore
- ui.go
- Dispatcher
- commentFixture
- NotificationTriggerConnection
- AccessConnection
- WorkspaceTagConnection
- Content
- resolver
- ._Project
- NewShared
- Review Focus
- .Query
- fakeStore
- PolicyEvaluation
- .QueryRow
- policyStub
- SendCommitStatus
- cleanKey
- tagStub
- Review Focus
- artifactStore
- latestVersion
- Dispatcher
- workspace_run_trigger
- io.ReadCloser
- SetWorkspaceLastJobParams
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- webhook
- Address
- newExecutionContext
- stubStore
- Observability
- New
- failed
- .RefreshAll
- collectionStub
- .Decrypt
- log/slog.Logger
- PolicyOverride
- io.Reader
- Cipher
- .listVCSRepositories
- ui_test.go
- TempArchive
- CreateStepParams
- Rotate
- 0016_cli_auth_session.sql
- query.go
- 0031_federated.sql
- newJWKSServer
- steps
- memStorage
- with
- .SetJobAddresses
- fakeStore
- Local
- content
- Runbook
- schedule
- image
- .OrganizationNameTakenByOther
- postgres
- 0028_team_token.sql
- .UpdateJobOutput
- integration
- executor-e2e
- os.Process
- os/exec.Cmd
- matchPaths
- 0015_pat.sql
- .RecordJobPRComment
- api
- ingress
- Chart.yaml
- values.yaml
- storage
- redis
- env
- minio
- .ListSSHKeySecretsAfter
- executor
- postgres
- registry
- .UpdateRepoWebhookDeliveryStatus
- .UpdateStepOutput
- actionFilter
- jobAddressArguments
- .MigrateWorkspaceProject
- .SetJobApprovalTeam
- .SetNotificationSecret
- .SetVariableSecret
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Queries` - 372 edges
3. `API` - 349 edges
4. `New()` - 221 edges
5. `WriteError()` - 200 edges
6. `stubQuerier` - 197 edges
7. `param()` - 118 edges
8. `ParseFieldsets()` - 111 edges
9. `WriteResource()` - 88 edges
10. `stubQuerier` - 87 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 2: Serve archived logs from `/tfoutput/v1`` --references--> `Storage`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/config/config.go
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

## Communities (365 total, 163 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (36): RelationshipIdentifiers(), RelationshipList(), WriteResource(), BlockingReason(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), optionalJSONList() (+28 more)

### Community 1 - "New"
Cohesion: 0.04
Nodes (84): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+76 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "rotateValue"
Cohesion: 0.33
Nodes (13): formatOldKeys(), logReport(), envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue() (+5 more)

### Community 4 - "backup.go"
Cohesion: 0.04
Nodes (99): Archive, ExportOptions, ImportOptions, Report, TableReport, main(), run(), connect() (+91 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "graphql/collections.go"
Cohesion: 0.12
Nodes (19): collectionSpec, DB, listArgs, page, accessEdges(), afterString(), jobEdges(), loadPage() (+11 more)

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.07
Nodes (47): TestAzurePullRequestRead(), DiffFiles(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff(), PostPullRequestComment(), PullRequest(), UpdatePullRequestComment() (+39 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.09
Nodes (9): federatedStub, fakeStore, Store, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams (+1 more)

### Community 13 - "seedPolicyJob"
Cohesion: 0.07
Nodes (5): ApproveJobParams, GetJobByWorkspaceAndTriggerParams, SetJobOverrideSourceParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.05
Nodes (68): jobStub, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts() (+60 more)

### Community 17 - "New"
Cohesion: 0.15
Nodes (20): New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope(), TestGetStepLogRequiresToken() (+12 more)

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
Cohesion: 0.23
Nodes (11): azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef, githubCommit (+3 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 25 - "Team"
Cohesion: 0.09
Nodes (3): teamStub, fakeOrganizationStore, Team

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
Nodes (60): actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource(), globalVarResource() (+52 more)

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
Cohesion: 0.16
Nodes (31): TestAzureDiscovery(), TestBitbucketCloudDiscovery(), TestBitbucketRequiresToken(), TestBitbucketServerDiscovery(), appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation() (+23 more)

### Community 45 - "store.Job"
Cohesion: 0.13
Nodes (10): Executor, policySummary, captureJobs(), captureSteps(), driftSourceJob(), isCancelledStatus(), stringPointer(), TestBinarySelection() (+2 more)

### Community 46 - "New"
Cohesion: 0.11
Nodes (19): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+11 more)

### Community 47 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 48 - ".Exec"
Cohesion: 0.05
Nodes (4): SetGlobalVariableSecretParams, SetJobPlanArtifactsParams, SetSSHKeySecretParams, UpdateHistoryOutputParams

### Community 49 - "logSink"
Cohesion: 0.10
Nodes (22): logSink, policyResult, policyViolation, preparedWorkspace, redactor, environmentMap(), TestLogSinkSplitsLinesAndKeepsTail(), TestLogSinkRedactsSecrets() (+14 more)

### Community 51 - "WebhookEvent"
Cohesion: 0.19
Nodes (3): CreateWebhookEventParams, UpdateWebhookEventParams, WebhookEvent

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (198): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+190 more)

### Community 53 - "newService"
Cohesion: 0.17
Nodes (5): fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "doJSON"
Cohesion: 0.34
Nodes (4): isDigits(), doJSON(), headerValue(), gitlab

### Community 56 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 57 - "net/http.Handler"
Cohesion: 0.06
Nodes (28): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+20 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.06
Nodes (66): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), policyCheckOutput(), evaluationRow(), policyTestAPI() (+58 more)

### Community 61 - "time.Duration"
Cohesion: 0.07
Nodes (9): captureLogPublisher, fakeQueue, JobQueue, LogPublisher, TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), backoff(), backoff() (+1 more)

### Community 62 - "webhookWriteStub"
Cohesion: 0.18
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 63 - "newDispatcher"
Cohesion: 0.09
Nodes (33): TestTerminalStatusCleansUpPlanArtifacts(), strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies() (+25 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "run"
Cohesion: 0.04
Nodes (78): archiveLimits, Deps, fakeLocker, JobLocker, tarEntry, gitOutput(), initGitRepo(), requireGit() (+70 more)

### Community 67 - "graphql_test.go"
Cohesion: 0.09
Nodes (31): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema() (+23 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 72 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "Service"
Cohesion: 0.10
Nodes (12): Exchanger, fakeDex, Service, TokenIssuer, TokenResponse, decodeGroups(), hashCode(), int32Value() (+4 more)

### Community 75 - "store.Workspace"
Cohesion: 0.08
Nodes (21): runTriggerStub, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), captureAccessRow(), captureGrantProjects() (+13 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "sync.Mutex"
Cohesion: 0.08
Nodes (17): DexValidator, IssuerKeys, Dex, Service, contains(), stringSlice(), decodeJWKPart(), NewIssuerKeys() (+9 more)

### Community 78 - "time.Time"
Cohesion: 0.12
Nodes (20): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+12 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "deliver_test.go"
Cohesion: 0.06
Nodes (49): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+41 more)

### Community 81 - "auth.Identity"
Cohesion: 0.07
Nodes (22): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+14 more)

### Community 83 - "Queries"
Cohesion: 0.09
Nodes (8): createTestProject(), createTestWorkspace(), seedPolicyJob(), backfillVCS(), GetProjectByNameParams, ListVCSSecretsRow, Queries, SetVCSSecretsParams

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Schedule"
Cohesion: 0.13
Nodes (7): scheduleStub, NewDispatcher(), Dispatcher, JobQueue, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Load"
Cohesion: 0.14
Nodes (24): Config, S3, Storage, Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst() (+16 more)

### Community 88 - ".handle"
Cohesion: 0.08
Nodes (15): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), requestLogger(), Extract() (+7 more)

### Community 89 - "History"
Cohesion: 0.16
Nodes (3): GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History

### Community 91 - "plan.go"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.05
Nodes (45): Claims, Type, Validator, Deps, handler, WithIdentity(), ClaimsFromContext(), Classify() (+37 more)

### Community 95 - "Variable"
Cohesion: 0.13
Nodes (4): nestedStub, CreateVariableParams, UpdateVariableParams, Variable

### Community 96 - "failed"
Cohesion: 0.10
Nodes (9): splitGitHubRepository(), githubHeaders(), retryableCommitStatus(), githubOwnerAndRepo(), github, githubApp, provider, PullRequestInfo (+1 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "generated.go"
Cohesion: 0.09
Nodes (10): DirectiveRoot, NotificationConfigurationResolver, OrganizationResolver, ProjectResolver, QueryResolver, Resolver, ResolverRoot, SubscriptionResolver (+2 more)

### Community 104 - "where_test.go"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 108 - "Module"
Cohesion: 0.14
Nodes (5): refreshStore, CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 110 - "Version"
Cohesion: 0.14
Nodes (4): CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 114 - "Access"
Cohesion: 0.21
Nodes (3): fakeAccessTokenStore, contains(), Access

### Community 115 - "idsFrom"
Cohesion: 0.14
Nodes (6): WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom(), projectEdges(), workspaceEdges()

### Community 116 - "authzRequest"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 117 - "newTestService"
Cohesion: 0.15
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 121 - "retention/retention_test.go"
Cohesion: 0.60
Nodes (5): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows()

### Community 122 - "BuildPayload"
Cohesion: 0.05
Nodes (69): envWord, zipNames(), backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack() (+61 more)

### Community 123 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - ".EnqueueJob"
Cohesion: 0.10
Nodes (29): JobQueue, stubJobQueue, fakeQueue, JobQueue, NewDispatcher(), strptr(), addDestination(), defaultFlowTCL() (+21 more)

### Community 128 - "Event"
Cohesion: 0.15
Nodes (7): fakeEvents, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource(), Bus, Event

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 139 - "opabinary_test.go"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 140 - ".fetch"
Cohesion: 0.19
Nodes (9): nestedDocument, effectivePort(), originMatches(), effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex() (+1 more)

### Community 141 - "with"
Cohesion: 0.05
Nodes (46): GH_TOKEN, dockerfile, service, jobs, publish, sbom, include, name (+38 more)

### Community 142 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 143 - ".atomicWebhook"
Cohesion: 0.09
Nodes (11): atomicOperation, webhookEventAttrs, webhookSyncRef, strPtr(), atomicWorkspaceHref(), isAtomicRequest(), sharedWebhookProvider(), vcsConnection() (+3 more)

### Community 144 - "jobflow.Step"
Cohesion: 0.11
Nodes (16): mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey(), confinedDir(), derefString(), policyLibDir(), TestConfinedDir(), DefaultSteps(), ParseCommands() (+8 more)

### Community 145 - "store.Globalvar"
Cohesion: 0.09
Nodes (4): globalVarStub, variableStore, flowInputs(), Globalvar

### Community 146 - "vcsStub"
Cohesion: 0.08
Nodes (7): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams, sharedStub

### Community 147 - "newStubStore"
Cohesion: 0.16
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 149 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 150 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (11): API, New(), param(), parseList(), unknownCollection(), providerWarnings(), validRegistryIdentifier(), validRegistryVersion() (+3 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - ".environment"
Cohesion: 0.12
Nodes (19): gitConfig, TestGitSourceDetection(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), transient(), applyJobVariables() (+11 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "bitbucket"
Cohesion: 0.21
Nodes (7): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), ownerAndRepo(), bitbucket, WebhookSpec

### Community 158 - "jobflow_test.go"
Cohesion: 0.17
Nodes (25): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+17 more)

### Community 159 - "Deps"
Cohesion: 0.18
Nodes (6): Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, Deps, fakePinger, Pinger

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "getJSON"
Cohesion: 0.14
Nodes (10): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), getJSON(), azure, azureRepo, BranchPage (+2 more)

### Community 163 - "ModuleVersion"
Cohesion: 0.14
Nodes (7): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 166 - "fakeQuerier"
Cohesion: 0.13
Nodes (4): Task 3: Transparent store decorator, fakeQuerier, NotificationConfiguration, SetJobVariablesParams

### Community 167 - "UpdateJobStatusParams"
Cohesion: 0.16
Nodes (5): statusQuerier, isCancelledStatus(), publishingStore, stubQuerier, UpdateJobStatusParams

### Community 168 - "artifacts.go"
Cohesion: 0.09
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "TeamToken"
Cohesion: 0.17
Nodes (5): CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore, Store

### Community 170 - "Webhook"
Cohesion: 0.13
Nodes (3): CreateWebhookParams, UpdateWebhookParams, Webhook

### Community 175 - "dispatcherStore"
Cohesion: 0.07
Nodes (11): strPtr(), Dispatcher, dispatcherStore, Store, Sweeper, sweepStore, FailStuckNotificationOutboxParams, NotificationOutbox (+3 more)

### Community 177 - "Provider"
Cohesion: 0.17
Nodes (4): CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 178 - "Project"
Cohesion: 0.18
Nodes (10): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, fakeWorkspaceStore, OrganizationStore (+2 more)

### Community 179 - "Metrics"
Cohesion: 0.15
Nodes (3): Metrics, DeliveryMetrics, deliveryRecorder

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 182 - "registryStub"
Cohesion: 0.12
Nodes (4): missingOrganizationStub, registryStub, demoOrganizations(), Organization

### Community 183 - "clilogin/handler.go"
Cohesion: 0.29
Nodes (7): Deps, ConsentPage(), ErrorPage(), New(), writeHTML(), writeJSON(), TestConsentPageEscapesAndShowsLimits()

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 190 - ".QueryRow"
Cohesion: 0.07
Nodes (4): CreateOrganizationParams, FindReusablePlanPRCommentParams, GetArchiveRow, UpdateOrganizationParams

### Community 191 - "Implementation"
Cohesion: 0.17
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 195 - "CliAuthSession"
Cohesion: 0.09
Nodes (7): fakeStore, Store, cliRedirect(), CliAuthSession, CreateCliAuthSessionParams, IssueCliAuthCodeParams, SetCliAuthSessionIdentityParams

### Community 197 - "stubQuerier"
Cohesion: 0.14
Nodes (3): AccessTokenStore, Deps, stubQuerier

### Community 199 - "Secret key rotation — design"
Cohesion: 0.25
Nodes (7): Approaches considered, Compatibility and docs, Goals, Intent, Non-goals, Secret key rotation — design, Tests

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 204 - "tfstate.Layout"
Cohesion: 0.17
Nodes (5): Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph

### Community 205 - "rsql.Node"
Cohesion: 0.06
Nodes (20): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+12 more)

### Community 206 - "github.com/aminbenmansour/terrakube-go/internal/storage.Backend"
Cohesion: 0.21
Nodes (9): connectionFor(), jobURL(), readStep(), stepOutput(), strValue(), summary(), TestSummaryPatterns(), StatusDispatcher (+1 more)

### Community 208 - "releases_test.go"
Cohesion: 0.17
Nodes (18): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+10 more)

### Community 209 - "startScheduler"
Cohesion: 0.16
Nodes (6): metricsSource, startScheduler(), waitFor(), fakeStats, StatsSource, Deps

### Community 211 - "Dispatcher"
Cohesion: 0.27
Nodes (5): formatApply(), formatPlan(), statusIcon(), truncate(), Dispatcher

### Community 212 - "models_gen.go"
Cohesion: 0.06
Nodes (10): ComplexityRoot, JobConnection, JobEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query, Subscription (+2 more)

### Community 213 - "newService"
Cohesion: 0.19
Nodes (12): decodeSecret(), New(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken() (+4 more)

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 218 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 220 - "commentFixture"
Cohesion: 0.26
Nodes (12): New(), commentFixture(), newCommentAPI(), runTick(), stringPointer(), TestCommentIncludesChangesTableFromPlanJSON(), TestPolicySummary(), TestPostFailureIsRecorded() (+4 more)

### Community 225 - "resolver"
Cohesion: 0.24
Nodes (7): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), Resolve(), TestNormalizeVersion(), resolver

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 229 - "Review Focus"
Cohesion: 0.18
Nodes (9): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 3: Rotation scan and re-encryption, Task 4: `rotatekeys` command, Task 5: Operator documentation (+1 more)

### Community 230 - ".Query"
Cohesion: 0.06
Nodes (14): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+6 more)

### Community 231 - "fakeStore"
Cohesion: 0.26
Nodes (3): fakeStore, Store, ListPolicySetsForWorkspaceParams

### Community 232 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 235 - "SendCommitStatus"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 236 - "cleanKey"
Cohesion: 0.13
Nodes (6): failingBackend, cleanKey(), pathClean(), TestCleanKey(), isS3NotFound(), S3

### Community 238 - "Review Focus"
Cohesion: 0.22
Nodes (10): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 4: Backfill queries, Task 5: Backfill implementation, Task 6: Wiring and round-trip test, Task 7: Documentation and graph (+2 more)

### Community 239 - "artifactStore"
Cohesion: 0.24
Nodes (3): artifactStore, historyStub, CreateHistoryParams

### Community 240 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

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

### Community 254 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 255 - "failed"
Cohesion: 0.14
Nodes (19): newAzure(), newBitbucket(), newGitHubApp(), Permission(), TestBitbucketRepositoryPermissionReadsOnlyTheAuthor(), TestBitbucketRepositoryPermissionRefusesAnUnfilteredPage(), TestGitHubRepositoryPermission(), TestGitLabRepositoryPermissionUsesTheAccessLevel() (+11 more)

### Community 256 - ".RefreshAll"
Cohesion: 0.38
Nodes (8): redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails(), TestRefreshModuleSkipsCollidingVersions()

### Community 258 - ".Decrypt"
Cohesion: 0.22
Nodes (4): tableSpec, Task 2: Cipher and envelope, tableSpecs(), validateSecrets()

### Community 259 - "log/slog.Logger"
Cohesion: 0.33
Nodes (4): shutdownTelemetryWith(), isUniqueViolation(), NewRefresher(), Refresher

### Community 262 - "Cipher"
Cohesion: 0.50
Nodes (7): backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), encryptIfNeeded(), needsEncryption(), Cipher

### Community 264 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 269 - "Rotate"
Cohesion: 0.33
Nodes (7): Command, Decisions, Operator sequence, Per-value action, Report and verification, Scan, Rotate()

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "query.go"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.12
Nodes (23): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+15 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "memStorage"
Cohesion: 0.29
Nodes (3): newMemStorage(), memObject, memStorage

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+4 more)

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

### Community 300 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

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

### Community 348 - "jobAddressArguments"
Cohesion: 0.67
Nodes (3): jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows()

## Knowledge Gaps
- **11 isolated node(s):** `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG`, `TF_LOG_PATH` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 757 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **163 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.ResponseWriter` to `New`, `ModuleVersion`, `stubQuerier`, `NewPublicRegistry`, `.listVCSRepositories`, `.atomicWebhook`, `net/http.Handler`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `store.Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`store.Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05309734513274336 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `net/http.ResponseWriter` to `New`, `backup.go`, `stubQuerier`, `runTriggerAPI`, `.atomicWebhook`, `deliver_test.go`, `authzRequest`, `testing.T`, `webhookWriteStub`, `net/http.Handler`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **Should `New` be split into smaller, more focused modules?**
  _Cohesion score 0.04286353467561521 - nodes in this community are weakly interconnected._
- **Why does `seedPolicyJob()` connect `Queries` to `run`, `backup.go`, `context.Context`, `store.PolicySet`, `store.Job`, `github.com/aminbenmansour/terrakube-go/internal/storage.Backend`, `seedPolicyJob`, `tfstate.Layout`, `New`, `testing.T`, `PolicyAttachment`, `.QueryRow`, `api/main.go`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._