# Graph Report - terrakube-go  (2026-12-11)

## Corpus Check
- 804 files · ~446,550 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7283 nodes · 35602 edges · 349 communities (192 shown, 157 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5515 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `da8e385c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- New
- TFE API /remote/tfe/v2/
- Cipher
- NewCipher
- 0001_core.sql
- graphql/collections.go
- stubQuerier
- clilogin/handler_test.go
- newFixture
- New
- FederatedClaim
- stubQuerier
- seedPolicyJob
- jobs
- net/http/httptest.ResponseRecorder
- jobStub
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
- Job
- Querier
- newService
- getJSON
- Go Module Definition
- newDispatcher
- testing.T
- newService
- executor-e2e.sh
- context.Context
- ParsePage
- net/http.Handler
- package.json
- Contributing Guide
- tfe_test.go
- time.Duration
- models_gen.go
- Handler
- dex-config.yaml
- executionContext
- run
- Authenticate
- models
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- fakeStore
- Layout
- runTriggerAPI
- renderChangesTable
- sync.Mutex
- Workspace
- organization
- IssuerKeys
- time.Time
- graphql/models.go
- deliver_test.go
- auth.Identity
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- .ListStepsByJob
- REST contract, captured from upstream
- Schedule
- pat.py
- config.go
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
- newTestService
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
- Import
- logSink
- CliAuthSession
- opabinary_test.go
- ui-smoke.sh
- vcs/vcs.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- hcl.go
- ParseRSQL
- capture.sh
- 0008_action.sql
- WebhookEvent
- .EnqueueJob
- New
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- PolicyExemption
- .listVCSRepositories
- with
- NewContext
- .atomicWebhook
- Webhook
- store.Globalvar
- vcsStub
- newStubStore
- cron.go
- net/http.ResponseWriter
- Dispatcher
- 0005_graphql_entities.sql
- workspaceStub
- 0029_provider_module.sql
- vcs
- webhookWriteStub
- PolicySet
- jobflow_test.go
- Provider
- 0030_policy.sql
- doJSON
- encryptedStore
- Refresher
- UpdateJobStatusParams
- artifacts.go
- TeamToken
- PolicyAttachment
- Implementation
- fakeQuerier
- transientError
- Workspacetag
- streamEvents
- registryStub
- PolicySetParameter
- newTestExecutor
- Metrics
- Threat model
- ModuleVersion
- addDestination
- .fetch
- ApplyWorkspaceGrants
- policy_evaluation
- address
- teamStub
- stubStore
- RSQL filters in SQL — design
- ProjectAccess
- Tag
- fakeStore
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- .GetProject
- Secret key rotation — design
- 0009_collection.sql
- fakeBackend
- ._Project
- rsql.Node
- Workspace
- fakeStore
- releases_test.go
- github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook
- policyStub
- Review Focus
- .notifyPolicyViolations
- store.Template
- Secret encryption at rest — design
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- Agent
- ui.go
- AccessConnection
- tarGzEntries
- NotificationTriggerConnection
- TemplateConnection
- WorkspaceTagConnection
- requireCommitOnBranch
- resolver
- seedPolicyJob
- ._Project
- NewShared
- Content
- .Query
- tagStub
- Step
- .Query
- .headers
- SendCommitStatus
- io.ReadCloser
- PolicyEvaluation
- SetWorkspaceLastJobParams
- where.go
- storage.Backend
- names.go
- log/slog.Logger
- workspace_run_trigger
- PolicyOverride
- Project
- io.Reader
- webhook
- Address
- NewPublicRegistry
- cleanKey
- vcsDiscoveryAPI
- Observability
- .GetOrganization
- Dispatcher
- ParseRSQL
- memStorage
- .SetJobAddresses
- fakeStore
- .Stat
- canonicalVersions
- Local
- NotificationTrigger
- .TryLock
- policyNotifyStore
- 0016_cli_auth_session.sql
- Permission
- 0031_federated.sql
- newJWKSServer
- steps
- with
- workspaceTagBindings
- matchPaths
- GetArchiveRow
- .ListGlobalVariableSecretsAfter
- .ListNotificationSecretsAfter
- content
- Runbook
- .ListSSHKeySecretsAfter
- .ListVariableSecretsAfter
- schedule
- image
- .ListVCSSecretsAfter
- .UpdateHistoryOutput
- postgres
- 0028_team_token.sql
- actionFilter
- integration
- executor-e2e
- os.Process
- .ListNotificationSecrets
- 0015_pat.sql
- .ListSSHKeySecrets
- api
- ingress
- Chart.yaml
- values.yaml
- storage
- redis
- env
- .MigrateWorkspaceProject
- minio
- .SetNotificationSecret
- executor
- postgres
- registry
- .SetSSHKeySecret
- .SetVariableSecret
- failingRow
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 416 edges
3. `Queries` - 372 edges
4. `API` - 349 edges
5. `New()` - 221 edges
6. `WriteError()` - 200 edges
7. `stubQuerier` - 197 edges
8. `Job` - 139 edges
9. `param()` - 118 edges
10. `ParseFieldsets()` - 111 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 2: Store list builder and resource specs` --references--> `Tag`  [INFERRED]
  docs/superpowers/plans/2026-11-25-rsql-sql-filters.md → internal/store/models.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (349 total, 157 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (34): WriteResource(), BlockingReason(), configurationVersionResource(), parseWorkspaceQuery(), activeRunStatus(), approvalGateStatus(), failedJobStatus(), optionalJSONList() (+26 more)

### Community 1 - "New"
Cohesion: 0.05
Nodes (74): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+66 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "Cipher"
Cohesion: 0.11
Nodes (26): formatOldKeys(), logReport(), Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS() (+18 more)

### Community 4 - "NewCipher"
Cohesion: 0.09
Nodes (46): connect(), main(), run(), main(), run(), Global Constraints, Review Focus, Secret Key Rotation Implementation Plan (+38 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "graphql/collections.go"
Cohesion: 0.16
Nodes (14): collectionSpec, DB, listArgs, afterString(), column(), loadPage(), predicate(), OrderBy() (+6 more)

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.15
Nodes (17): CookieSigner, Deps, ConsentPage(), ErrorPage(), New(), authorize(), doRequest(), newTestHandler() (+9 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.08
Nodes (43): TestAzurePullRequestRead(), DiffFiles(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff(), PostPullRequestComment(), PullRequest(), UpdatePullRequestComment() (+35 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.09
Nodes (9): federatedStub, fakeStore, Store, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams (+1 more)

### Community 13 - "seedPolicyJob"
Cohesion: 0.08
Nodes (4): ApproveJobParams, GetJobByWorkspaceAndTriggerParams, SetJobOverrideSourceParams, UpdateJobPlanChangesParams

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (67): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+59 more)

### Community 16 - "jobStub"
Cohesion: 0.12
Nodes (3): jobStub, policyStatus(), stubQuerier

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
Cohesion: 0.18
Nodes (15): authorEmail(), azureBranch(), parseBitbucket(), parseBitbucketDeliveries(), TestBitbucketMultiChangePushFansOut(), azurePayload, azureRepository, azureUser (+7 more)

### Community 22 - "collectionStub"
Cohesion: 0.05
Nodes (4): collectionStub, Collection, Item, Reference

### Community 23 - "upstreamCapture"
Cohesion: 0.08
Nodes (47): discoveryStub, upstreamCapture, authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite() (+39 more)

### Community 25 - "Team"
Cohesion: 0.16
Nodes (4): contains(), contains(), fakeOrganizationStore, Team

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
Nodes (55): actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource(), globalVarResource() (+47 more)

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

### Community 45 - "Job"
Cohesion: 0.13
Nodes (21): Executor, preparedWorkspace, captureJobs(), captureSteps(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), environmentMap() (+13 more)

### Community 46 - "Querier"
Cohesion: 0.06
Nodes (4): replay, CreateSteps(), ListVariableSecretsRow, Querier

### Community 47 - "newService"
Cohesion: 0.21
Nodes (14): decodeSecret(), New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 49 - "getJSON"
Cohesion: 0.14
Nodes (11): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), githubHeaders(), getJSON(), headerValue(), azure (+3 more)

### Community 51 - "newDispatcher"
Cohesion: 0.16
Nodes (20): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+12 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (205): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+197 more)

### Community 53 - "newService"
Cohesion: 0.16
Nodes (6): newFakeStore(), fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "context.Context"
Cohesion: 0.09
Nodes (6): SpanID(), stubStore, OrganizationStore, FindReusablePlanPRCommentParams, OrganizationNameTakenByOtherParams, RecordJobPRCommentParams

### Community 56 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 57 - "net/http.Handler"
Cohesion: 0.05
Nodes (32): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+24 more)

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
Cohesion: 0.06
Nodes (11): waitFor(), captureLogPublisher, fakeQueue, JobQueue, TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces() (+3 more)

### Community 62 - "models_gen.go"
Cohesion: 0.08
Nodes (9): JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query (+1 more)

### Community 63 - "Handler"
Cohesion: 0.11
Nodes (17): applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), contextLock(), parseContextPatch(), protectContextRevisions(), readContextValue() (+9 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "run"
Cohesion: 0.04
Nodes (89): main(), run(), shutdownTelemetryWith(), main(), run(), Locker, NewPool(), NewLocker() (+81 more)

### Community 67 - "Authenticate"
Cohesion: 0.06
Nodes (39): Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIDocumentsMatchTheSchema(), TestUpstreamUIQueriesExecute() (+31 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.10
Nodes (10): cancelRunStore, reliabilityStore, isCancelledStatus(), gitSource(), isConfigurationTarball(), normalizeGitURL(), formatApply(), formatPlan() (+2 more)

### Community 70 - "fakeStore"
Cohesion: 0.20
Nodes (4): fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 71 - "Layout"
Cohesion: 0.15
Nodes (7): Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, Layout

### Community 72 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "sync.Mutex"
Cohesion: 0.07
Nodes (33): commentFixture(), newCommentAPI(), runTick(), stringPointer(), TestCommentIncludesChangesTableFromPlanJSON(), TestPolicySummary(), TestPostFailureIsRecorded(), TestPublishApplyComment() (+25 more)

### Community 75 - "Workspace"
Cohesion: 0.09
Nodes (18): runTriggerStub, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), captureAccessRow(), captureGrantProjects() (+10 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "IssuerKeys"
Cohesion: 0.09
Nodes (15): DexValidator, IssuerKeys, Dex, Exchanger, fakeDex, Service, contains(), stringSlice() (+7 more)

### Community 78 - "time.Time"
Cohesion: 0.11
Nodes (20): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+12 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "deliver_test.go"
Cohesion: 0.06
Nodes (47): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+39 more)

### Community 81 - "auth.Identity"
Cohesion: 0.07
Nodes (22): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+14 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Schedule"
Cohesion: 0.18
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "config.go"
Cohesion: 0.16
Nodes (23): Config, S3, Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst(), envInt64() (+15 more)

### Community 88 - ".handle"
Cohesion: 0.09
Nodes (13): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), requestLogger(), Extract(), Inject(), exportedSpans() (+5 more)

### Community 89 - "History"
Cohesion: 0.09
Nodes (8): artifactStore, historyStub, CreateHistoryParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History, UpdateJobOutputParams, UpdateStepOutputParams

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
Cohesion: 0.07
Nodes (32): Claims, Type, handler, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI() (+24 more)

### Community 95 - "Variable"
Cohesion: 0.10
Nodes (7): nestedStub, tableSpec, tableSpecs(), validateSecrets(), CreateVariableParams, UpdateVariableParams, Variable

### Community 96 - "failed"
Cohesion: 0.08
Nodes (22): azureEventTypes(), newAzure(), bitbucketEvents(), diffPaths(), newBitbucket(), TestBitbucketDiffPaths(), newGitHubApp(), splitGitHubRepository() (+14 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "generated.go"
Cohesion: 0.04
Nodes (26): ComplexityRoot, DirectiveRoot, NotificationConfigurationResolver, OrganizationResolver, page, ProjectConnection, ProjectResolver, QueryResolver (+18 more)

### Community 102 - "newTestService"
Cohesion: 0.14
Nodes (22): AuthorizeRequest, TokenIssuer, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+14 more)

### Community 104 - "where_test.go"
Cohesion: 0.38
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "context.Context"
Cohesion: 0.03
Nodes (3): Queries, SetJobApprovalTeamParams, SetJobPlanArtifactsParams

### Community 108 - "Module"
Cohesion: 0.15
Nodes (4): CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 110 - "Version"
Cohesion: 0.14
Nodes (4): CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 115 - "Import"
Cohesion: 0.11
Nodes (30): Archive, ExportOptions, ImportOptions, Report, TableReport, logReport(), main(), readArchive() (+22 more)

### Community 116 - "logSink"
Cohesion: 0.10
Nodes (23): LogPublisher, logSink, policyResult, policySummary, policyViolation, redactor, TestLogSinkSplitsLinesAndKeepsTail(), TestLogSinkRedactsSecrets() (+15 more)

### Community 117 - "CliAuthSession"
Cohesion: 0.07
Nodes (15): fakeStore, Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+7 more)

### Community 118 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "vcs/vcs.go"
Cohesion: 0.13
Nodes (12): baseURL(), optional(), providerError(), providerMessage(), bitbucketCloudRepo, bitbucketServerRepo, Branch, BranchPage (+4 more)

### Community 121 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.06
Nodes (12): strPtr(), Dispatcher, dispatcherStore, Store, sweepStore, CreateRepoWebhookDeliveryParams, FailStuckNotificationOutboxParams, NotificationOutbox (+4 more)

### Community 122 - "hcl.go"
Cohesion: 0.05
Nodes (68): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+60 more)

### Community 123 - "ParseRSQL"
Cohesion: 0.24
Nodes (6): And, Compare, Node, Op, Or, parser

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "WebhookEvent"
Cohesion: 0.19
Nodes (3): CreateWebhookEventParams, UpdateWebhookEventParams, WebhookEvent

### Community 127 - ".EnqueueJob"
Cohesion: 0.16
Nodes (13): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue (+5 more)

### Community 128 - "New"
Cohesion: 0.10
Nodes (21): main(), run(), NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken() (+13 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 141 - "with"
Cohesion: 0.05
Nodes (46): GH_TOKEN, dockerfile, service, jobs, publish, sbom, include, name (+38 more)

### Community 142 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 143 - ".atomicWebhook"
Cohesion: 0.07
Nodes (12): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), sharedWebhookProvider(), vcsConnection(), isWebhookAtomicHref() (+4 more)

### Community 144 - "Webhook"
Cohesion: 0.13
Nodes (3): CreateWebhookParams, UpdateWebhookParams, Webhook

### Community 145 - "store.Globalvar"
Cohesion: 0.09
Nodes (4): globalVarStub, variableStore, flowInputs(), Globalvar

### Community 147 - "newStubStore"
Cohesion: 0.16
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 149 - "cron.go"
Cohesion: 0.24
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 150 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (10): API, New(), param(), parseList(), strPtr(), unknownCollection(), withAuthorization(), writeInUseConflict() (+2 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "webhookWriteStub"
Cohesion: 0.18
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.17
Nodes (24): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+16 more)

### Community 159 - "Provider"
Cohesion: 0.17
Nodes (4): CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "doJSON"
Cohesion: 0.26
Nodes (5): isDigits(), retryableCommitStatus(), doJSON(), gitlab, RunStatus

### Community 166 - "Refresher"
Cohesion: 0.21
Nodes (12): NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+4 more)

### Community 167 - "UpdateJobStatusParams"
Cohesion: 0.14
Nodes (5): statusQuerier, isCancelledStatus(), publishingStore, stubQuerier, UpdateJobStatusParams

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "TeamToken"
Cohesion: 0.17
Nodes (5): CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore, Store

### Community 171 - "Implementation"
Cohesion: 0.17
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 172 - "fakeQuerier"
Cohesion: 0.16
Nodes (3): fakeQuerier, NotificationConfiguration, SetJobVariablesParams

### Community 175 - "streamEvents"
Cohesion: 0.14
Nodes (8): EventSource, fakeEvents, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource(), Bus, Event

### Community 176 - "registryStub"
Cohesion: 0.13
Nodes (4): missingOrganizationStub, registryStub, demoOrganizations(), Organization

### Community 178 - "newTestExecutor"
Cohesion: 0.17
Nodes (14): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+6 more)

### Community 179 - "Metrics"
Cohesion: 0.08
Nodes (9): metricsSource, Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource, DeliveryMetrics (+1 more)

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 181 - "ModuleVersion"
Cohesion: 0.12
Nodes (10): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), isUniqueViolation(), latestVersion(), refreshStore, CreateModuleVersionParams (+2 more)

### Community 182 - "addDestination"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 183 - ".fetch"
Cohesion: 0.16
Nodes (10): nestedDocument, effectivePort(), originMatches(), effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex() (+2 more)

### Community 184 - "ApplyWorkspaceGrants"
Cohesion: 0.21
Nodes (8): AccessTokenStore, ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, WorkspaceStore

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 199 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 205 - "rsql.Node"
Cohesion: 0.06
Nodes (20): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+12 more)

### Community 208 - "releases_test.go"
Cohesion: 0.36
Nodes (11): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+3 more)

### Community 209 - "github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook"
Cohesion: 0.11
Nodes (5): CreateRepoWebhookParams, RepoWebhook, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, sharedStub

### Community 211 - "Review Focus"
Cohesion: 0.18
Nodes (12): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+4 more)

### Community 212 - ".notifyPolicyViolations"
Cohesion: 0.22
Nodes (5): confinedDir(), derefString(), policyLibDir(), TestConfinedDir(), contentIDFromSource()

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 218 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 220 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 224 - "requireCommitOnBranch"
Cohesion: 0.24
Nodes (9): gitConfig, TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), gitEnv(), runGit() (+1 more)

### Community 225 - "resolver"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 232 - "Step"
Cohesion: 0.29
Nodes (8): transient(), DefaultSteps(), Seed(), TestSeed(), TypeForStep(), YamlErrorStep(), ScheduleTemplate, Step

### Community 235 - "SendCommitStatus"
Cohesion: 0.32
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 237 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 240 - "storage.Backend"
Cohesion: 0.20
Nodes (4): Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend

### Community 241 - "names.go"
Cohesion: 0.33
Nodes (8): TestValidateOrganization(), TestValidateProject(), TestValidateWorkspace(), ValidateOrganization(), ValidateProject(), validateRequiredAndLength(), validateSlug(), ValidateWorkspace()

### Community 242 - "log/slog.Logger"
Cohesion: 0.07
Nodes (26): Deps, Validator, startScheduler(), Deps, Deps, Deps, Resolve(), connectionFor() (+18 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "Address"
Cohesion: 0.33
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 251 - "cleanKey"
Cohesion: 0.22
Nodes (4): cleanKey(), pathClean(), TestCleanKey(), S3

### Community 252 - "vcsDiscoveryAPI"
Cohesion: 0.39
Nodes (9): decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGitHubAppUsesTheStoredAppID(), TestVCSDiscoveryGroups(), TestVCSDiscoveryRejectsBadRequests(), TestVCSDiscoveryRepositoriesAndBranches(), TestVCSDiscoveryTestConnection() (+1 more)

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 256 - "ParseRSQL"
Cohesion: 0.48
Nodes (6): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors()

### Community 257 - "memStorage"
Cohesion: 0.29
Nodes (3): newMemStorage(), memObject, memStorage

### Community 261 - "canonicalVersions"
Cohesion: 0.33
Nodes (6): canonicalVersions(), isSemver(), normalizeTag(), TestCanonicalVersionsSkipsCollisions(), TestNormalizeTag(), versionRef

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "Permission"
Cohesion: 0.40
Nodes (5): Permission(), TestBitbucketRepositoryPermissionReadsOnlyTheAuthor(), TestBitbucketRepositoryPermissionRefusesAnUnfilteredPage(), TestGitHubRepositoryPermission(), TestGitLabRepositoryPermissionUsesTheAccessLevel()

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.09
Nodes (33): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+25 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - "workspaceTagBindings"
Cohesion: 0.24
Nodes (9): RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), identifierStringAttribute(), validateTagBindings(), workspaceTagBindings(), RequestRelationship, ResourceIdentifier (+1 more)

### Community 279 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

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
- **157 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `Cipher`, `NewCipher`, `stubQuerier`, `FederatedClaim`, `stubQuerier`, `seedPolicyJob`, `jobStub`, `TempArchive`, `New`, `collectionStub`, `store.Action`, `Team`, `api/main.go`, `Job`, `testing.T`, `newService`, `context.Context`, `net/http.Handler`, `tfe_test.go`, `run`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `fakeStore`, `sync.Mutex`, `time.Time`, `deliver_test.go`, `.ListStepsByJob`, `Schedule`, `History`, `WorkspaceRunTrigger`, `Handler`, `Variable`, `sshAgentStub`, `Ssh`, `context.Context`, `Vc`, `Module`, `Version`, `CliAuthSession`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `WebhookEvent`, `.EnqueueJob`, `PolicyExemption`, `NewContext`, `Webhook`, `store.Globalvar`, `vcsStub`, `Dispatcher`, `workspaceStub`, `PolicySet`, `Provider`, `encryptedStore`, `.CreateAccess`, `Refresher`, `UpdateJobStatusParams`, `TeamToken`, `PolicyAttachment`, `Implementation`, `fakeQuerier`, `Workspacetag`, `registryStub`, `PolicySetParameter`, `newTestExecutor`, `Metrics`, `ModuleVersion`, `teamStub`, `.QueryRow`, `stubStore`, `.CreateProjectAccess`, `Tag`, `fakeStore`, `.GetProject`, `.CreateNotificationConfiguration`, `Workspace`, `fakeStore`, `github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook`, `policyStub`, `Review Focus`, `store.Template`, `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `Agent`, `seedPolicyJob`, `Content`, `.Query`, `tagStub`, `PolicyEvaluation`, `log/slog.Logger`, `.CreateNotificationTrigger`, `PolicyOverride`, `Address`, `.GetOrganization`, `.SetJobAddresses`, `fakeStore`, `.CreateTag`, `.UpdateTag`, `.UpdateWorkspaceTagValue`, `policyNotifyStore`, `.AddNotificationConfigurationTemplate`, `.GetTagByName`, `.NotificationOutboxExistsForWorkspace`, `.RecordWebhookDelivery`, `GetArchiveRow`, `.ListGlobalVariableSecretsAfter`, `.ListNotificationSecretsAfter`, `.ListSSHKeySecretsAfter`, `.ListVariableSecretsAfter`, `.ListVCSSecretsAfter`, `.UpdateHistoryOutput`, `.InsertNotificationOutbox`, `.ListNotificationSecrets`, `.ListSSHKeySecrets`, `.MigrateWorkspaceProject`, `.SetNotificationSecret`, `.SetSSHKeySecret`, `.SetVariableSecret`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05982008995502249 - nodes in this community are weakly interconnected._
- **Why does `API` connect `net/http.ResponseWriter` to `New`, `.listVCSRepositories`, `.atomicWebhook`, `log/slog.Logger`, `ModuleVersion`, `net/http.Handler`, `NewPublicRegistry`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `New` be split into smaller, more focused modules?**
  _Cohesion score 0.054778554778554776 - nodes in this community are weakly interconnected._
- **Why does `Queries` connect `context.Context` to `Cipher`, `NewCipher`, `FederatedClaim`, `seedPolicyJob`, `TempArchive`, `New`, `collectionStub`, `store.Action`, `Team`, `api/main.go`, `Querier`, `newService`, `context.Context`, `fakeStore`, `.ListStepsByJob`, `Schedule`, `History`, `WorkspaceRunTrigger`, `Variable`, `sshAgentStub`, `Ssh`, `Vc`, `Module`, `Version`, `Access`, `CliAuthSession`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `WebhookEvent`, `PolicyExemption`, `Webhook`, `store.Globalvar`, `vcsStub`, `Dispatcher`, `PolicySet`, `Provider`, `.CreateAccess`, `UpdateJobStatusParams`, `TeamToken`, `PolicyAttachment`, `Implementation`, `Workspacetag`, `PolicySetParameter`, `ModuleVersion`, `teamStub`, `.QueryRow`, `stubStore`, `.CreateProjectAccess`, `ProjectAccess`, `Tag`, `fakeStore`, `.GetProject`, `.CreateNotificationConfiguration`, `rsql.Node`, `Workspace`, `fakeStore`, `github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook`, `Review Focus`, `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `Agent`, `seedPolicyJob`, `Content`, `.Query`, `PolicyEvaluation`, `SetWorkspaceLastJobParams`, `.CreateNotificationTrigger`, `PolicyOverride`, `Address`, `.GetOrganization`, `.SetJobAddresses`, `fakeStore`, `.CreateTag`, `.UpdateTag`, `.UpdateWorkspaceTagValue`, `.AddNotificationConfigurationTemplate`, `.GetTagByName`, `.NotificationOutboxExistsForWorkspace`, `.RecordWebhookDelivery`, `GetArchiveRow`, `.ListGlobalVariableSecretsAfter`, `.ListNotificationSecretsAfter`, `.ListSSHKeySecretsAfter`, `.ListVariableSecretsAfter`, `.ListVCSSecretsAfter`, `.UpdateHistoryOutput`, `.InsertNotificationOutbox`, `.ListNotificationSecrets`, `.ListSSHKeySecrets`, `.MigrateWorkspaceProject`, `.SetNotificationSecret`, `.SetSSHKeySecret`, `.SetVariableSecret`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._