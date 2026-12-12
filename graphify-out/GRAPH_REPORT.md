# Graph Report - terrakube-go  (2026-12-12)

## Corpus Check
- 810 files · ~454,014 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7378 nodes · 36048 edges · 365 communities (208 shown, 157 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5531 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `fbdbb7be`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- ._Project
- Queries
- 0001_core.sql
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- store.Workspace
- Import
- newFixture
- store.WebhookEvent
- FederatedClaim
- stubQuerier
- vcsStub
- jobs
- Cipher
- New
- Flags
- New
- sqlc Generation Config
- store.Job
- collectionStub
- upstreamCapture
- clilogin/handler_test.go
- store.Team
- Local Dev Services Script
- Compose Build Configuration
- Compose Environment Settings
- Postgres Compose Service
- api/main.go
- store.Team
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
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- queue.Queue
- NewShared
- deliver_test.go
- Module
- Executor
- Go Module Definition
- net/http.Request
- testing.T
- newService
- executor-e2e.sh
- releases_test.go
- graphql/collections.go
- Globalvar
- package.json
- Contributing Guide
- tfe_test.go
- chart
- .Query
- deliver_test.go
- dex-config.yaml
- NewCipher
- graphql_test.go
- models
- store.History
- Dispatcher
- executionContext
- logSink
- inspect.go
- idsFrom
- TeamToken
- organization
- encryptedStore
- Upstream Elide entities (GraphQL surface)
- notificationSendAPI
- auth.Identity
- hcl_test.go
- New
- REST contract, captured from upstream
- Template
- pat.py
- CliAuthSession
- .handle
- store.Step
- doJSON
- plan.go
- Kubernetes
- models_gen.go
- Handler
- fakeQuerier
- sshAgentStub
- environment
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- Accepted limits in 1.0
- Groups
- github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook
- newTestService
- Review Focus
- Security policy
- store.Querier
- time.Time
- Module
- ui-rest-inventory.sh
- registryStub
- fake-terraform.sh
- Dispatcher
- BuildPayload
- deliver_test.go
- steps
- publish
- ui-smoke.sh
- vcs/vcs.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- store.PolicyExemption
- parser
- capture.sh
- 0008_action.sql
- graphql/collections.go
- fakeStore
- newExecutionContext
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- newTestExecutor
- backup.go
- with
- .QueryRow
- github.com/aminbenmansour/terrakube-go/internal/store.Webhook
- generated.go
- Variable
- newStubStore
- process_other.go
- net/http.Handler
- newTestExecutor
- 0005_graphql_entities.sql
- 0029_provider_module.sql
- vcs
- failed
- fakeQuerier
- jobflow_test.go
- 0030_policy.sql
- azure
- .CreateAccess
- store.PolicyExemption
- Dispatcher
- Executor
- artifacts.go
- encryptedStore
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- ModuleVersion
- transientError
- Collection
- dispatcherStore
- dispatcherStore
- Metrics
- Threat model
- store.Workspacetag
- policy_evaluation
- address
- .CreateProject
- Handler
- ._WorkspaceTag
- plan.go
- RSQL filters in SQL — design
- PolicyAttachment
- PolicySetParameter
- StringOrInt
- fakeStore
- teamStub
- 0009_collection.sql
- BranchPage
- .resolveImportCommands
- rsql.Node
- models_gen.go
- store.Access
- store.Organization
- StringOrInt
- ProjectAccess
- cleanKey
- Secret encryption at rest — design
- .childFields_JobStatusEvent
- fakeBackend
- .ListStepsByJob
- ui.go
- NotificationConfigurationConnection
- policyStub
- Job
- resolver
- JobConnection
- WorkspaceTagConnection
- NewPublicRegistry
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- .GetTemplate
- Upstream UI GraphQL operations
- ui.go
- stubStore
- failed
- io.Reader
- .CreateOrganization
- io.ReadCloser
- cron.go
- cancelRunStore
- PolicyEvaluation
- log/slog.Logger
- provider-acceptance
- workspace_run_trigger
- webhook
- where.go
- store.PolicyOverride
- Accepted limits in 1.0
- Resolver
- PageInfo
- where.go
- renderChangesTable
- newExecutionContext
- .listVCSRepositories
- .ListOrganizationIDsByGroupNames
- Import and export
- latestVersion
- Dispatcher
- Review Focus
- Terrakube Compatibility Skill
- ProjectEdge
- 0016_cli_auth_session.sql
- Review Focus
- 0031_federated.sql
- newJWKSServer
- steps
- memStorage
- with
- ui_test.go
- Observability
- .CreateRepoWebhookDelivery
- NotificationConfigurationResolver
- content
- Runbook
- captureGrantStore
- ResourceIdentifier
- schedule
- image
- postgres
- 0028_team_token.sql
- redis
- .ListMigratedWebhooksNeedingRetry
- .OrganizationNameTakenByOther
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
- .UpdateJobOutput
- .Ping
- Seed
- .FindReusablePlanPRComment
- .RecordJobPRComment
- GetArchiveRow
- .ListSSHKeySecretsAfter
- .ListVCSSecretsAfter
- backup.sh
- restore.sh
- .MigrateWorkspaceProject
- .SetJobPlanArtifacts
- .SetVCSSecrets
- Cipher

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Queries` - 372 edges
3. `API` - 350 edges
4. `New()` - 213 edges
5. `WriteError()` - 200 edges
6. `stubQuerier` - 197 edges
7. `param()` - 118 edges
8. `ParseFieldsets()` - 111 edges
9. `WriteResource()` - 88 edges
10. `stubQuerier` - 87 edges

## Surprising Connections (you probably didn't know these)
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go
- `Task 3: `/access-token/v1` permission endpoints` --references--> `Permissions`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (365 total, 157 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (31): WriteResource(), BlockingReason(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), optionalJSONList(), parseRunID(), stepStatusTFE() (+23 more)

### Community 1 - "WriteError"
Cohesion: 0.04
Nodes (82): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+74 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 4 - "Queries"
Cohesion: 0.03
Nodes (103): connect(), main(), run(), main(), run(), main(), run(), main() (+95 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 7 - "store.Workspace"
Cohesion: 0.04
Nodes (16): workspaceStub, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), ApplyProjectGrants(), ApplyWorkspaceGrants() (+8 more)

### Community 8 - "Import"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "store.WebhookEvent"
Cohesion: 0.07
Nodes (49): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID() (+41 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.15
Nodes (8): federatedStub, Store, authorized(), claimsMatch(), claimValueMatches(), CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 12 - "stubQuerier"
Cohesion: 0.03
Nodes (3): stubQuerier, SpanID(), NotificationTrigger

### Community 13 - "vcsStub"
Cohesion: 0.08
Nodes (4): vcsStub, policyStatus(), stubStore, stubQuerier

### Community 14 - "jobs"
Cohesion: 0.22
Nodes (8): jobs, name, on, pull_request, push, permissions, contents, branches

### Community 15 - "Cipher"
Cohesion: 0.06
Nodes (67): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+59 more)

### Community 17 - "New"
Cohesion: 0.12
Nodes (22): New(), New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope() (+14 more)

### Community 18 - "Flags"
Cohesion: 0.11
Nodes (39): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canApproveJob(), canManageCollection() (+31 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (78): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+70 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "store.Job"
Cohesion: 0.05
Nodes (20): jobStub, statusQuerier, isCancelledStatus(), captureJobs(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), driftSourceJob(), workspaceBlocksDispatch(), applyJobVariables() (+12 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "clilogin/handler_test.go"
Cohesion: 0.14
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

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
Nodes (58): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+50 more)

### Community 31 - "store.Team"
Cohesion: 0.06
Nodes (60): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+52 more)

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
Cohesion: 0.24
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

### Community 44 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.18
Nodes (17): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure(), TestMigrateWebhooksV1ToV2RetriesFailedSync() (+9 more)

### Community 45 - "queue.Queue"
Cohesion: 0.06
Nodes (12): waitFor(), captureLogPublisher, fakeQueue, JobQueue, envDuration(), TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), TestCleanupStaleWorkspaces() (+4 more)

### Community 46 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 47 - "deliver_test.go"
Cohesion: 0.22
Nodes (13): dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership(), TestInstanceOwnerCanRevokeAnyToken() (+5 more)

### Community 48 - "Module"
Cohesion: 0.13
Nodes (5): refreshStore, CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 49 - "Executor"
Cohesion: 0.07
Nodes (29): Executor, preparedWorkspace, captureSteps(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), environmentMap(), isCancelledStatus() (+21 more)

### Community 51 - "net/http.Request"
Cohesion: 0.05
Nodes (32): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom() (+24 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (183): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+175 more)

### Community 53 - "newService"
Cohesion: 0.14
Nodes (9): decodeSecret(), New(), stringSlice(), fakeStore, Service, Store, CreatePatParams, Pat (+1 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.36
Nodes (11): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+3 more)

### Community 56 - "graphql/collections.go"
Cohesion: 0.13
Nodes (5): filterVersions(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 57 - "Globalvar"
Cohesion: 0.09
Nodes (5): globalVarStub, Task 2: Cipher and envelope, validateSecrets(), flowInputs(), Globalvar

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.17
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.05
Nodes (70): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+62 more)

### Community 61 - "chart"
Cohesion: 0.22
Nodes (8): if, runs-on, jobs, chart, sbom, name, if, runs-on

### Community 62 - ".Query"
Cohesion: 0.04
Nodes (13): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+5 more)

### Community 63 - "deliver_test.go"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewCipher"
Cohesion: 0.05
Nodes (73): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive(), TestCloneConfigurationChecksOutCommit() (+65 more)

### Community 67 - "graphql_test.go"
Cohesion: 0.09
Nodes (23): failingRow, graphQLResponse, SubscriptionResolver, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), streamEvents(), TestUpstreamUIDocumentsMatchTheSchema(), TestUpstreamUIQueriesExecute() (+15 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "store.History"
Cohesion: 0.08
Nodes (6): artifactStore, historyStub, reliabilityStore, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, stubStore

### Community 70 - "Dispatcher"
Cohesion: 0.10
Nodes (5): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 72 - "logSink"
Cohesion: 0.10
Nodes (21): LogPublisher, logSink, policyResult, policySummary, policyViolation, redactor, TestLogSinkSplitsLinesAndKeepsTail(), TestLogSinkRedactsSecrets() (+13 more)

### Community 73 - "inspect.go"
Cohesion: 0.07
Nodes (41): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), blockAttributes(), hexCodePoint(), hexDigit() (+33 more)

### Community 74 - "idsFrom"
Cohesion: 0.11
Nodes (8): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, ResolverRoot, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 75 - "TeamToken"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 79 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.06
Nodes (26): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+18 more)

### Community 80 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (17): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+9 more)

### Community 82 - "hcl_test.go"
Cohesion: 0.12
Nodes (12): DexValidator, IssuerKeys, Dex, Service, contains(), stringSlice(), decodeJWKPart(), NewIssuerKeys() (+4 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Template"
Cohesion: 0.06
Nodes (30): runTriggerStub, scheduleStub, templateStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships() (+22 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "CliAuthSession"
Cohesion: 0.08
Nodes (11): Exchanger, fakeDex, fakeStore, Service, Store, TokenIssuer, cliRedirect(), NewService() (+3 more)

### Community 88 - ".handle"
Cohesion: 0.09
Nodes (13): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), requestLogger(), Extract(), Inject(), exportedSpans() (+5 more)

### Community 89 - "store.Step"
Cohesion: 0.15
Nodes (7): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 90 - "doJSON"
Cohesion: 0.15
Nodes (9): githubHeaders(), isDigits(), retryableCommitStatus(), doJSON(), githubOwnerAndRepo(), headerValue(), github, gitlab (+1 more)

### Community 91 - "plan.go"
Cohesion: 0.12
Nodes (25): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+17 more)

### Community 92 - "Kubernetes"
Cohesion: 0.15
Nodes (12): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+4 more)

### Community 93 - "models_gen.go"
Cohesion: 0.17
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 94 - "Handler"
Cohesion: 0.09
Nodes (27): Claims, Type, Deps, handler, WithIdentity(), Classify(), ExtractToken(), TestClassify() (+19 more)

### Community 95 - "fakeQuerier"
Cohesion: 0.11
Nodes (3): fakeQuerier, Ssh, Vc

### Community 96 - "sshAgentStub"
Cohesion: 0.22
Nodes (4): fakeStore, CreateFederatedParams, Federated, UpdateFederatedParams

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.11
Nodes (26): Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), TestSubscriptionAcceptsADexConnectionToken(), NewSubscriptions(), dialSubscriptions(), readMessage() (+18 more)

### Community 100 - "Accepted limits in 1.0"
Cohesion: 0.29
Nodes (7): binary, setup, version, include, strategy, fail-fast, matrix

### Community 101 - "Groups"
Cohesion: 0.15
Nodes (30): TestAzureDiscovery(), TestBitbucketCloudDiscovery(), TestBitbucketRequiresToken(), TestBitbucketServerDiscovery(), appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation() (+22 more)

### Community 102 - "github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook"
Cohesion: 0.09
Nodes (5): CreateRepoWebhookParams, RepoWebhook, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams, sharedStub

### Community 103 - "newTestService"
Cohesion: 0.15
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 104 - "Review Focus"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "store.Querier"
Cohesion: 0.03
Nodes (6): replay, CreateSteps(), Queries, SetJobApprovalTeamParams, UpdateHistoryOutputParams, UpdateRepoWebhookDeliveryStatusParams

### Community 107 - "time.Time"
Cohesion: 0.14
Nodes (12): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+4 more)

### Community 108 - "Module"
Cohesion: 0.12
Nodes (6): registryStub, emptyRegistryStore(), CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 114 - "Dispatcher"
Cohesion: 0.14
Nodes (10): channelLabel(), Configuration, networkCause(), parseRetryAfter(), NewDispatcher(), strPtr(), DeliveryMetrics, deliveryRecorder (+2 more)

### Community 115 - "BuildPayload"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 116 - "deliver_test.go"
Cohesion: 0.15
Nodes (20): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+12 more)

### Community 117 - "steps"
Cohesion: 0.33
Nodes (9): steps, GH_TOKEN, steps, steps, env, id, name, run (+1 more)

### Community 118 - "publish"
Cohesion: 0.25
Nodes (8): dockerfile, service, publish, include, if, runs-on, strategy, matrix

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "vcs/vcs.go"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 121 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.14
Nodes (9): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Store, Sweeper, sweepStore (+1 more)

### Community 122 - "store.PolicyExemption"
Cohesion: 0.20
Nodes (27): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+19 more)

### Community 123 - "parser"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "graphql/collections.go"
Cohesion: 0.09
Nodes (24): collectionSpec, listArgs, page, accessEdges(), afterString(), jobEdges(), loadPage(), notificationConfigurationEdges() (+16 more)

### Community 127 - "fakeStore"
Cohesion: 0.16
Nodes (13): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue (+5 more)

### Community 128 - "newExecutionContext"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.40
Nodes (5): on, push, release, tags, types

### Community 139 - "newTestExecutor"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 140 - "backup.go"
Cohesion: 0.09
Nodes (34): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+26 more)

### Community 141 - "with"
Cohesion: 0.11
Nodes (19): with, build-args, cache, cache-from, cache-to, context, file, go-version-file (+11 more)

### Community 143 - "github.com/aminbenmansour/terrakube-go/internal/store.Webhook"
Cohesion: 0.10
Nodes (10): atomicOperation, webhookSyncRef, strPtr(), strValue(), atomicWorkspaceHref(), isAtomicRequest(), vcsConnection(), isWebhookAtomicHref() (+2 more)

### Community 144 - "generated.go"
Cohesion: 0.07
Nodes (3): collectionStub, Item, Reference

### Community 146 - "Variable"
Cohesion: 0.15
Nodes (5): nestedStub, variableStore, CreateVariableParams, UpdateVariableParams, Variable

### Community 147 - "newStubStore"
Cohesion: 0.17
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 149 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 150 - "net/http.Handler"
Cohesion: 0.06
Nodes (11): API, New(), param(), parseList(), unknownCollection(), providerWarnings(), validRegistryIdentifier(), validRegistryVersion() (+3 more)

### Community 151 - "newTestExecutor"
Cohesion: 0.12
Nodes (19): fakeLocker, JobLocker, newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage() (+11 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "failed"
Cohesion: 0.11
Nodes (9): azureEventTypes(), bitbucketEvents(), splitGitHubRepository(), ownerAndRepo(), bitbucket, githubApp, provider, PullRequestInfo (+1 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.11
Nodes (35): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+27 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "azure"
Cohesion: 0.18
Nodes (7): azureBranch(), parseAzureSource(), getJSON(), azure, azureRepo, Group, RepositoryPage

### Community 164 - ".CreateAccess"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 167 - "Executor"
Cohesion: 0.15
Nodes (8): TokenResponse, decodeGroups(), hashCode(), int32Value(), randomToken(), sanitizeName(), stringValue(), IssueCliAuthCodeParams

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "encryptedStore"
Cohesion: 0.11
Nodes (12): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), newFakeStore(), CreateTeamTokenParams, SoftDeleteTeamTokenParams (+4 more)

### Community 172 - "ModuleVersion"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 175 - "dispatcherStore"
Cohesion: 0.10
Nodes (14): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+6 more)

### Community 176 - "dispatcherStore"
Cohesion: 0.25
Nodes (5): GQL, LC_ALL, ORG_ID, ORG_NAME, load-test.sh script

### Community 179 - "Metrics"
Cohesion: 0.13
Nodes (5): Deps, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (9): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries (+1 more)

### Community 181 - "store.Workspacetag"
Cohesion: 0.10
Nodes (5): tagStub, parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 190 - "Handler"
Cohesion: 0.06
Nodes (33): staticVerifier, ClaimsFromContext(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), parseContextPatch(), protectContextRevisions() (+25 more)

### Community 191 - "._WorkspaceTag"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 192 - "plan.go"
Cohesion: 0.08
Nodes (28): Config, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, Task 1: Keyring configuration (+20 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 196 - "StringOrInt"
Cohesion: 0.17
Nodes (3): ComplexityRoot, ProjectConnection, WorkspaceConnection

### Community 197 - "fakeStore"
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 199 - "teamStub"
Cohesion: 0.14
Nodes (3): teamStub, newTeamStub(), TestTeamJSONAPI()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "BranchPage"
Cohesion: 0.33
Nodes (4): azureRepositoryName(), TestParseAzureSource(), Branch, BranchPage

### Community 203 - ".resolveImportCommands"
Cohesion: 0.11
Nodes (16): gitConfig, TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey() (+8 more)

### Community 205 - "rsql.Node"
Cohesion: 0.08
Nodes (10): exists(), likePattern(), relate(), And, Compare, Op, Or, Attr (+2 more)

### Community 208 - "models_gen.go"
Cohesion: 0.20
Nodes (4): AccessConnection, AccessEdge, Query, Subscription

### Community 211 - "StringOrInt"
Cohesion: 0.19
Nodes (13): isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+5 more)

### Community 212 - "ProjectAccess"
Cohesion: 0.30
Nodes (3): contains(), contains(), ProjectAccess

### Community 213 - "cleanKey"
Cohesion: 0.24
Nodes (4): cleanKey(), pathClean(), TestCleanKey(), Local

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 215 - ".childFields_JobStatusEvent"
Cohesion: 0.19
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 218 - "ui.go"
Cohesion: 0.09
Nodes (23): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+15 more)

### Community 224 - "Job"
Cohesion: 0.07
Nodes (3): GetJobByWorkspaceAndTriggerParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams

### Community 225 - "resolver"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 231 - ".GetTemplate"
Cohesion: 0.33
Nodes (5): effectivePort(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 232 - "Upstream UI GraphQL operations"
Cohesion: 0.17
Nodes (10): Connection shape, Entity and relationship surface, Filter expressions the UI generates, Other contracts observed, Sort strings, Upstream UI GraphQL operations, Measured route surface, Order that unblocks the most UI (+2 more)

### Community 233 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 235 - "failed"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 236 - "io.Reader"
Cohesion: 0.10
Nodes (9): S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend, NewS3() (+1 more)

### Community 238 - "io.ReadCloser"
Cohesion: 0.24
Nodes (3): cleanupReadCloser, isS3NotFound(), fakeStorage

### Community 239 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 241 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 242 - "log/slog.Logger"
Cohesion: 0.08
Nodes (27): AccessTokenStore, Deps, metricsSource, Validator, shutdownTelemetryWith(), startScheduler(), Deps, Resolve() (+19 more)

### Community 243 - "provider-acceptance"
Cohesion: 0.29
Nodes (7): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, provider-acceptance, env, runs-on, services

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 251 - "Accepted limits in 1.0"
Cohesion: 0.22
Nodes (8): Accepted limits in 1.0, API shape, Authentication, Executor and VCS, Operations, Resource fields, Security, Upgrade

### Community 253 - "Resolver"
Cohesion: 0.12
Nodes (7): DB, Deps, EventSource, failingDB, ProjectResolver, Resolver, TestOwnerRule()

### Community 255 - "where.go"
Cohesion: 0.14
Nodes (25): newAzure(), TestAzurePullRequestRead(), DiffFiles(), diffPaths(), newBitbucket(), TestBitbucketDiffPaths(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+17 more)

### Community 256 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 257 - "newExecutionContext"
Cohesion: 0.10
Nodes (4): DirectiveRoot, NewExecutableSchema(), newExecutionContext(), TestSchemaLoads()

### Community 260 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 263 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 266 - "Review Focus"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 267 - "Terrakube Compatibility Skill"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "Review Focus"
Cohesion: 0.33
Nodes (7): permissions, permissions, contents, id-token, packages, permissions, permissions

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.12
Nodes (23): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+15 more)

### Community 274 - "steps"
Cohesion: 0.18
Nodes (18): TERRAKUBE_ACCEPTANCE_BINARY, steps, runs-on, steps, steps, image-scan, secret-scan, test (+10 more)

### Community 276 - "memStorage"
Cohesion: 0.29
Nodes (3): newMemStorage(), memObject, memStorage

### Community 277 - "with"
Cohesion: 0.13
Nodes (15): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+7 more)

### Community 278 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 279 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 287 - "captureGrantStore"
Cohesion: 0.40
Nodes (5): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow()

### Community 288 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 296 - "redis"
Cohesion: 0.16
Nodes (14): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, runs-on, services, env, runs-on, services (+6 more)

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

### Community 344 - "Seed"
Cohesion: 0.67
Nodes (4): DefaultSteps(), Seed(), TestSeed(), YamlErrorStep()

### Community 367 - "Cipher"
Cohesion: 0.11
Nodes (26): formatOldKeys(), logReport(), Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS() (+18 more)

## Knowledge Gaps
- **19 isolated node(s):** `GQL`, `LC_ALL`, `ORG_ID`, `ORG_NAME`, `LC_ALL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 794 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **157 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Handler` to `WriteError`, `.listVCSRepositories`, `NewPublicRegistry`, `github.com/aminbenmansour/terrakube-go/internal/store.Webhook`, `log/slog.Logger`, `net/http.Request`, `api/main.go`, `store.Team`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **What connects `GQL`, `LC_ALL`, `ORG_ID` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.06455379482902418 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `Kubernetes` to `testing.T`, `Queries`, `api/main.go`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.043442771630691095 - nodes in this community are weakly interconnected._
- **Should `Queries` be split into smaller, more focused modules?**
  _Cohesion score 0.034292035398230086 - nodes in this community are weakly interconnected._
- **Should `0001_core.sql` be split into smaller, more focused modules?**
  _Cohesion score 0.1225071225071225 - nodes in this community are weakly interconnected._