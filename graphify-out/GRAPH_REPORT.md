# Graph Report - terrakube-go  (2026-12-13)

## Corpus Check
- 820 files · ~464,776 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7575 nodes · 36819 edges · 349 communities (218 shown, 131 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5609 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `5812fa82`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- .applyWorkspaceUpdate
- run
- 0001_core.sql
- net/http.ResponseWriter
- NewContext
- clilogin/handler.go
- newFixture
- store.WebhookEvent
- federatedStub
- context.Context
- reliabilityStore
- jobs
- Cipher
- Dispatcher
- Flags
- New
- sqlc Generation Config
- New
- notificationSendAPI
- upstreamCapture
- authzRequest
- newFakeProvider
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
- BuildPayload
- time.Time
- tfe_test.go
- idsFrom
- Module
- Go Module Definition
- bitbucket
- testing.T
- newService
- executor-e2e.sh
- releases_test.go
- parser
- fakeQuerier
- package.json
- Contributing Guide
- chart
- .fetch
- grantsAPI
- dex-config.yaml
- Dispatcher
- .unmarshalOString2ᚕᚖstring
- New
- models
- New
- store.Federated
- stubStore
- inspect.go
- Parse
- .CreateProject
- organization
- Resolver
- Upstream Elide entities (GraphQL surface)
- .CreateNotificationConfiguration
- auth.Identity
- hcl_test.go
- store.SortKey
- REST contract, captured from upstream
- listQuery
- pat.py
- store.PolicySet
- newTestExecutor
- github.com/aminbenmansour/terrakube-go/internal/store.Project
- newTestService
- applyChangesFromLog
- Kubernetes
- githubApp
- Handler
- store.Access
- github.com/aminbenmansour/terrakube-go/internal/store.Tag
- environment
- rsql.Node
- Accepted limits in 1.0
- Schedule
- storage.Backend
- store.Job
- Security policy
- context.Context
- time.Duration
- notification/payload.go
- ui-rest-inventory.sh
- stubQuerier
- fake-terraform.sh
- os/exec.Cmd
- runTriggerAPI
- latestVersion
- steps
- publish
- ui-smoke.sh
- store.PolicyOverride
- io.Reader
- notificationSendAPI
- New
- capture.sh
- 0008_action.sql
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- fakeStore
- NewShared
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- where_test.go
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- with
- rsql/rsql.go
- .atomicWebhook
- store.Address
- cleanKey
- sharedStub
- newStubStore
- tagStub
- API
- stubStore
- 0005_graphql_entities.sql
- memoryBackend
- 0029_provider_module.sql
- vcs
- failed
- Event
- jobflow_test.go
- BranchPage
- 0030_policy.sql
- azure
- io.ReadCloser
- Review Focus
- Attr
- registryStub
- graphql/collections.go
- artifacts.go
- TeamToken
- store.Module
- backendconfig.go
- query.go
- transientError
- memStorage
- Threat model
- assertSameDocumentShape
- addDestination
- Metrics
- Threat model
- .SoftDeletePat
- Local
- vcsStub
- policy_evaluation
- address
- store.PolicySet
- authorized
- IssuerKeys
- RSQL filters in SQL — design
- matchPaths
- .Exchange
- runBranchRefusal
- fakeStore
- tarGzEntries
- teamStub
- 0009_collection.sql
- failingRow
- resolver
- ProjectAccess
- time.Duration
- .registryOrganization
- Ssh
- loadPage
- deliver_test.go
- Secret encryption at rest — design
- doJSON
- Secret key rotation — design
- policyStub
- Deps
- NewCipher
- retention/retention_test.go
- Dispatcher
- .getContext
- ui_test.go
- Agent
- run
- PolicyExemption
- .CreateFederatedClaim
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- registryStub
- opabinary_test.go
- grantsAPI
- failed
- ecSigningKey
- jobs
- sync.Mutex
- sshAgentStub
- Permissions
- net/http.Request
- log/slog.Logger
- .CreateOrganization
- workspace_run_trigger
- PolicyEvaluation
- runTriggerAPI
- .GetHistoryBefore
- webhook
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- parseContextPatch
- fakeQuerier
- Locker
- .ListOrganizationIDsByGroupNames
- query.go
- Review Focus
- .listVCSRepositories
- Threat model
- Import and export
- fakeStore
- provider-acceptance.sh
- deliver.go
- provider-acceptance
- sharedStub
- Terrakube Compatibility Skill
- NotificationTrigger
- 0016_cli_auth_session.sql
- backup.go
- 0031_federated.sql
- newJWKSServer
- steps
- .SoftDeleteTeamToken
- memStorage
- with
- env
- .CreateRepoWebhookDelivery
- .CreateArchive
- CliAuthSession
- RecordNotificationOutboxParams
- content
- Runbook
- dispatcherWith
- ParsePage
- schedule
- image
- .RecordJobPRComment
- postgres
- 0028_team_token.sql
- RunTriggerEvent
- redis
- GetArchiveRow
- .ListSSHKeySecretsAfter
- .ListVariableSecretsAfter
- ui.go
- 0015_pat.sql
- .UpdateHistoryOutput
- api
- ingress
- Chart.yaml
- values.yaml
- storage
- redis
- env
- .SetJobApprovalTeam
- minio
- .UpdateRepoWebhookDeliveryStatus
- executor
- postgres
- registry
- dispatcherStore
- .streamStepLog
- os.Process
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 400 edges
3. `Queries` - 373 edges
4. `API` - 350 edges
5. `New()` - 213 edges
6. `WriteError()` - 200 edges
7. `stubQuerier` - 197 edges
8. `param()` - 118 edges
9. `ParseFieldsets()` - 111 edges
10. `Executor` - 88 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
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

## Communities (349 total, 131 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (33): WriteResource(), BlockingReason(), configurationVersionResource(), activeRunStatus(), approvalGateStatus(), failedJobStatus(), parseRunID(), runResource() (+25 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (80): actionAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs, policySetParameterAttrs (+72 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - ".applyWorkspaceUpdate"
Cohesion: 0.06
Nodes (13): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+5 more)

### Community 4 - "run"
Cohesion: 0.03
Nodes (100): connect(), main(), run(), main(), run(), main(), run(), formatOldKeys() (+92 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "net/http.ResponseWriter"
Cohesion: 0.09
Nodes (23): Claims, Type, Validator, Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI(), TestExtractToken() (+15 more)

### Community 8 - "clilogin/handler.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "store.WebhookEvent"
Cohesion: 0.07
Nodes (49): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID() (+41 more)

### Community 11 - "federatedStub"
Cohesion: 0.07
Nodes (22): federatedStub, staticVerifier, fakeStore, Service, Store, audiences(), authorized(), claimsMatch() (+14 more)

### Community 12 - "context.Context"
Cohesion: 0.02
Nodes (3): stubQuerier, sharedWebhookProvider(), flowInputs()

### Community 13 - "reliabilityStore"
Cohesion: 0.11
Nodes (3): historyStub, reliabilityStore, GetHistoryByJobReferenceParams

### Community 14 - "jobs"
Cohesion: 0.25
Nodes (7): name, on, pull_request, push, permissions, contents, branches

### Community 15 - "Cipher"
Cohesion: 0.06
Nodes (67): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+59 more)

### Community 16 - "Dispatcher"
Cohesion: 0.14
Nodes (11): channelLabel(), networkCause(), parseRetryAfter(), NewDispatcher(), strPtr(), Configuration, Deliverer, DeliveryMetrics (+3 more)

### Community 18 - "Flags"
Cohesion: 0.27
Nodes (21): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+13 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (77): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+69 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "New"
Cohesion: 0.14
Nodes (21): New(), New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope() (+13 more)

### Community 22 - "notificationSendAPI"
Cohesion: 0.06
Nodes (4): collectionStub, Collection, Item, Reference

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 25 - "newFakeProvider"
Cohesion: 0.14
Nodes (33): TestAzureDiscovery(), TestBitbucketCloudDiscovery(), TestBitbucketRequiresToken(), TestBitbucketServerDiscovery(), appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation() (+25 more)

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
Cohesion: 0.15
Nodes (4): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore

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

### Community 44 - "BuildPayload"
Cohesion: 0.20
Nodes (27): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+19 more)

### Community 45 - "time.Time"
Cohesion: 0.15
Nodes (13): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+5 more)

### Community 46 - "tfe_test.go"
Cohesion: 0.06
Nodes (61): assertContractJSONAPI(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy() (+53 more)

### Community 47 - "idsFrom"
Cohesion: 0.05
Nodes (37): gitConfig, toolsPaths, TestGitSourceDetection(), TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch() (+29 more)

### Community 48 - "Module"
Cohesion: 0.18
Nodes (17): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure(), TestMigrateWebhooksV1ToV2RetriesFailedSync() (+9 more)

### Community 51 - "bitbucket"
Cohesion: 0.12
Nodes (12): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), isDigits(), doJSON(), failed(), ownerAndRepo() (+4 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (201): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+193 more)

### Community 53 - "newService"
Cohesion: 0.19
Nodes (6): stringSlice(), newFakeStore(), fakeStore, Store, CreatePatParams, Pat

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.20
Nodes (17): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+9 more)

### Community 56 - "parser"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 61 - "chart"
Cohesion: 0.22
Nodes (8): if, runs-on, jobs, chart, sbom, name, if, runs-on

### Community 62 - ".fetch"
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 63 - "grantsAPI"
Cohesion: 0.09
Nodes (25): cliBuild, cliRelease, constraintTerm, TestBinarySelection(), assetBuild(), checksum(), cliKind(), compareVersions() (+17 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "Dispatcher"
Cohesion: 0.23
Nodes (6): testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), Store, stubStore, Sweeper

### Community 66 - ".unmarshalOString2ᚕᚖstring"
Cohesion: 0.06
Nodes (13): AccessConnection, AccessEdge, JobConnection, JobEdge, OrganizationConnection, OrganizationEdge, PageInfo, ProjectConnection (+5 more)

### Community 67 - "New"
Cohesion: 0.05
Nodes (45): Deps, EventSource, failingRow, fakeEvents, graphQLResponse, TestIdentityRoundTripsThroughContext(), WithIdentity(), runAuthorizedQuery() (+37 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "New"
Cohesion: 0.20
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 70 - "store.Federated"
Cohesion: 0.07
Nodes (8): captureLogPublisher, fakeQueue, JobQueue, TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff()

### Community 72 - "stubStore"
Cohesion: 0.13
Nodes (3): fakeStore, Store, ListPolicySetsForWorkspaceParams

### Community 73 - "inspect.go"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "Parse"
Cohesion: 0.08
Nodes (9): cancelRunStore, contentIDFromSource(), formatApply(), formatPlan(), jobURL(), policyStatus(), statusIcon(), truncate() (+1 more)

### Community 75 - ".CreateProject"
Cohesion: 0.05
Nodes (6): createTestProject(), createTestWorkspace(), GetProjectByNameParams, MigrateWorkspaceProjectParams, Queries, SetJobPlanArtifactsParams

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Resolver"
Cohesion: 0.14
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 79 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.05
Nodes (35): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+27 more)

### Community 80 - ".CreateNotificationConfiguration"
Cohesion: 0.33
Nodes (5): effectivePort(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (20): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+12 more)

### Community 82 - "hcl_test.go"
Cohesion: 0.07
Nodes (43): envWord, readZipEntry(), zipNames(), backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), blockAttributes() (+35 more)

### Community 83 - "store.SortKey"
Cohesion: 0.18
Nodes (3): CreateRepoWebhookParams, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "store.PolicySet"
Cohesion: 0.15
Nodes (25): Config, S3, Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst(), envInt64() (+17 more)

### Community 88 - "newTestExecutor"
Cohesion: 0.13
Nodes (18): newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown() (+10 more)

### Community 89 - "github.com/aminbenmansour/terrakube-go/internal/store.Project"
Cohesion: 0.17
Nodes (4): artifactStore, CreateHistoryParams, UpdateJobOutputParams, UpdateStepOutputParams

### Community 90 - "newTestService"
Cohesion: 0.13
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 91 - "applyChangesFromLog"
Cohesion: 0.22
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 92 - "Kubernetes"
Cohesion: 0.16
Nodes (10): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+2 more)

### Community 93 - "githubApp"
Cohesion: 0.29
Nodes (4): nextLink(), githubOwnerAndRepo(), github, PullRequestInfo

### Community 94 - "Handler"
Cohesion: 0.28
Nodes (4): ClaimsFromContext(), internalMayRead(), TestInternalMayRead(), Handler

### Community 96 - "store.Access"
Cohesion: 0.18
Nodes (6): fakeAccessTokenStore, captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow()

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "rsql.Node"
Cohesion: 0.06
Nodes (20): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+12 more)

### Community 100 - "Accepted limits in 1.0"
Cohesion: 0.22
Nodes (8): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Security, Upgrade

### Community 101 - "Schedule"
Cohesion: 0.06
Nodes (17): runTriggerStub, scheduleStub, templateStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled() (+9 more)

### Community 102 - "storage.Backend"
Cohesion: 0.07
Nodes (6): ApproveJobParams, CreateJobParams, GetJobByWorkspaceAndTriggerParams, SetJobOverrideSourceParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams

### Community 104 - "store.Job"
Cohesion: 0.07
Nodes (20): jobStub, policySummary, statusQuerier, isCancelledStatus(), captureJobs(), captureSteps(), driftSourceJob(), applyJobVariables() (+12 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 107 - "time.Duration"
Cohesion: 0.05
Nodes (19): cleanupReadCloser, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend, cleanKey() (+11 more)

### Community 115 - "runTriggerAPI"
Cohesion: 0.21
Nodes (14): decodeSecret(), New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 116 - "latestVersion"
Cohesion: 0.27
Nodes (13): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+5 more)

### Community 117 - "steps"
Cohesion: 0.33
Nodes (9): steps, GH_TOKEN, steps, steps, env, id, name, run (+1 more)

### Community 118 - "publish"
Cohesion: 0.25
Nodes (8): dockerfile, service, publish, include, if, runs-on, strategy, matrix

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "store.PolicyOverride"
Cohesion: 0.13
Nodes (11): optional(), providerError(), providerMessage(), bitbucketCloudRepo, bitbucketServerRepo, Branch, BranchPage, Error (+3 more)

### Community 122 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 123 - "New"
Cohesion: 0.10
Nodes (3): policyNotifyStore, scopeIDs(), NotificationConfiguration

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - "fakeStore"
Cohesion: 0.16
Nodes (15): JobQueue, stubJobQueue, fakeQueue, JobQueue, AgentJobsStream(), TestEnqueueJobForAnAgentUsesItsStream(), fakeQueue, JobQueue (+7 more)

### Community 128 - "NewShared"
Cohesion: 0.16
Nodes (22): TestContractDiscoveryAndPing(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery(), TestDiscovery(), TestDiscoveryWithTerraformLogin(), TestRegistryDiscovery() (+14 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.40
Nodes (5): on, push, release, tags, types

### Community 139 - "where_test.go"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 140 - "github.com/aminbenmansour/terrakube-go/internal/store.Organization"
Cohesion: 0.11
Nodes (4): nestedStub, variableStore, CreateVariableParams, UpdateVariableParams

### Community 141 - "with"
Cohesion: 0.11
Nodes (19): with, build-args, cache, cache-from, cache-to, context, file, go-version-file (+11 more)

### Community 142 - "rsql/rsql.go"
Cohesion: 0.09
Nodes (23): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+15 more)

### Community 143 - ".atomicWebhook"
Cohesion: 0.06
Nodes (18): atomicOperation, federatedAttrs, webhookEventAttrs, webhookSyncRef, strValue(), federatedNotBlank(), federatedRequired(), atomicWorkspaceHref() (+10 more)

### Community 147 - "newStubStore"
Cohesion: 0.16
Nodes (40): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+32 more)

### Community 150 - "API"
Cohesion: 0.05
Nodes (36): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON() (+28 more)

### Community 151 - "stubStore"
Cohesion: 0.05
Nodes (11): applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch(), PRApplyLockDescription() (+3 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "memoryBackend"
Cohesion: 0.06
Nodes (3): ComplexityRoot, SetWorkspaceLastJobParams, SoftDeletePatParams

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "failed"
Cohesion: 0.14
Nodes (23): newAzure(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff(), PostPullRequestComment() (+15 more)

### Community 157 - "Event"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 158 - "jobflow_test.go"
Cohesion: 0.10
Nodes (35): jobDestroys(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse(), ParseCommands(), Seed(), TemplateDestroys() (+27 more)

### Community 159 - "BranchPage"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "azure"
Cohesion: 0.15
Nodes (10): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), getJSON(), headerValue(), azure, azureRepo (+2 more)

### Community 163 - "io.ReadCloser"
Cohesion: 0.18
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

### Community 164 - "Review Focus"
Cohesion: 0.18
Nodes (13): NewDispatcher(), strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace() (+5 more)

### Community 165 - "Attr"
Cohesion: 0.15
Nodes (7): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 166 - "registryStub"
Cohesion: 0.13
Nodes (5): filterVersions(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 167 - "graphql/collections.go"
Cohesion: 0.22
Nodes (10): collectionSpec, listArgs, afterString(), loadPage(), OrderBy(), ParseSort(), TestOrderByRendersSQL(), TestParseSort() (+2 more)

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "TeamToken"
Cohesion: 0.12
Nodes (17): decodeSecret(), New(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken() (+9 more)

### Community 170 - "store.Module"
Cohesion: 0.13
Nodes (5): refreshStore, CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 172 - "query.go"
Cohesion: 0.17
Nodes (4): CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 175 - "Threat model"
Cohesion: 0.29
Nodes (6): cachedOutputs, jobContextResponse, noChangePlan, policyEvaluationContext, structuredOutputStatus, terraformOutput

### Community 176 - "assertSameDocumentShape"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 178 - "addDestination"
Cohesion: 0.13
Nodes (17): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+9 more)

### Community 179 - "Metrics"
Cohesion: 0.10
Nodes (7): metricsSource, Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 181 - ".SoftDeletePat"
Cohesion: 0.17
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 190 - "store.PolicySet"
Cohesion: 0.67
Nodes (4): policyViolation, parseOPAResult(), parseViolations(), TestParseOPAResult()

### Community 191 - "authorized"
Cohesion: 0.16
Nodes (4): CreateSteps(), CreateStepParams, GetStepByJobAndNumberParams, UpdateStepStatusParams

### Community 192 - "IssuerKeys"
Cohesion: 0.13
Nodes (9): DexValidator, IssuerKeys, Dex, contains(), stringSlice(), decodeJWKPart(), ecCurve(), jwkKey() (+1 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 195 - ".Exchange"
Cohesion: 0.06
Nodes (19): Exchanger, fakeDex, fakeStore, Service, Store, TokenIssuer, TokenResponse, cliRedirect() (+11 more)

### Community 197 - "fakeStore"
Cohesion: 0.06
Nodes (60): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+52 more)

### Community 198 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 199 - "teamStub"
Cohesion: 0.33
Nodes (7): permissions, permissions, contents, id-token, packages, permissions, permissions

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "failingRow"
Cohesion: 0.21
Nodes (11): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromAccess(), FlagsFromProjectAccess(), stringValue() (+3 more)

### Community 204 - "resolver"
Cohesion: 0.24
Nodes (7): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), Resolve(), TestNormalizeVersion(), resolver

### Community 205 - "ProjectAccess"
Cohesion: 0.24
Nodes (3): contains(), contains(), ProjectAccess

### Community 206 - "time.Duration"
Cohesion: 0.09
Nodes (13): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), requestLogger(), Extract(), Inject(), exportedSpans() (+5 more)

### Community 207 - ".registryOrganization"
Cohesion: 0.23
Nodes (4): providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), stringValue()

### Community 212 - "loadPage"
Cohesion: 0.09
Nodes (7): DB, failingDB, ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule()

### Community 213 - "deliver_test.go"
Cohesion: 0.20
Nodes (17): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+9 more)

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 215 - "doJSON"
Cohesion: 0.19
Nodes (5): splitGitHubRepository(), githubHeaders(), retryableCommitStatus(), githubApp, RunStatus

### Community 217 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 220 - "NewCipher"
Cohesion: 0.11
Nodes (26): Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+18 more)

### Community 222 - "retention/retention_test.go"
Cohesion: 0.33
Nodes (6): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper

### Community 224 - ".getContext"
Cohesion: 0.23
Nodes (7): applyStepStatus(), sanitizeContextDocument(), sanitizeContextNode(), isTerminal(), writeEndEvent(), writeLiveEvent(), liveEvent

### Community 226 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 228 - "run"
Cohesion: 0.08
Nodes (50): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+42 more)

### Community 231 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.07
Nodes (28): Executor, LogPublisher, logSink, policyResult, preparedWorkspace, redactor, jobAddressArguments(), TestJobAddressArguments() (+20 more)

### Community 232 - "registryStub"
Cohesion: 0.10
Nodes (4): missingOrganizationStub, registryStub, emptyRegistryStore(), demoOrganizations()

### Community 233 - "opabinary_test.go"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 234 - "grantsAPI"
Cohesion: 0.29
Nodes (11): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName() (+3 more)

### Community 236 - "ecSigningKey"
Cohesion: 0.31
Nodes (9): signingKey, NewIssuerKeys(), ecSigningKey(), ed25519SigningKey(), newJWKSIssuer(), padded(), rsaSigningKey(), TestIssuerKeysAcceptsEverySupportedAlgorithm() (+1 more)

### Community 237 - "jobs"
Cohesion: 0.33
Nodes (6): runs-on, jobs, image-scan, ui-e2e, runs-on, timeout-minutes

### Community 238 - "sync.Mutex"
Cohesion: 0.18
Nodes (6): versionCache, versionIndex, contextLock(), mutableQuerier, terminalRaceQuerier, commentServer

### Community 240 - "Permissions"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 241 - "net/http.Request"
Cohesion: 0.07
Nodes (10): actionFilter, API, parseActionFilter(), New(), param(), parseList(), strPtr(), unknownCollection() (+2 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.10
Nodes (22): shutdownTelemetryWith(), startScheduler(), waitFor(), Deps, connectionFor(), New(), readStep(), stepOutput() (+14 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 245 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 246 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.16
Nodes (3): Store, sweepStore, WebhookDelivery

### Community 251 - "parseContextPatch"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 254 - "Locker"
Cohesion: 0.32
Nodes (3): Locker, fakeLocker, JobLocker

### Community 256 - "query.go"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 257 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 258 - ".listVCSRepositories"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 259 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 260 - "Import and export"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 261 - "fakeStore"
Cohesion: 0.32
Nodes (3): fakeStore, versionQuerier, PinJobResolvedVersionParams

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 264 - "deliver.go"
Cohesion: 0.20
Nodes (10): Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly(), disallowedDestination(), blockedAddress(), TestBlockedAddressRanges() (+2 more)

### Community 265 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 267 - "Terrakube Compatibility Skill"
Cohesion: 0.10
Nodes (22): isUniqueViolation(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+14 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "backup.go"
Cohesion: 0.09
Nodes (35): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+27 more)

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.09
Nodes (31): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+23 more)

### Community 274 - "steps"
Cohesion: 0.23
Nodes (16): steps, steps, steps, secret-scan, test, steps, runs-on, steps (+8 more)

### Community 276 - "memStorage"
Cohesion: 0.25
Nodes (5): GQL, LC_ALL, ORG_ID, ORG_NAME, load-test.sh script

### Community 277 - "with"
Cohesion: 0.12
Nodes (16): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+8 more)

### Community 278 - "env"
Cohesion: 0.40
Nodes (5): TERRAKUBE_ACCEPTANCE_BINARY, TERRAKUBE_E2E_UI_DIR, UPSTREAM_SHA, UPSTREAM_TAG, env

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 287 - "dispatcherWith"
Cohesion: 0.31
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+2 more)

### Community 288 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 296 - "redis"
Cohesion: 0.16
Nodes (14): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, runs-on, services, env, runs-on, services (+6 more)

### Community 300 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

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

### Community 348 - ".streamStepLog"
Cohesion: 0.15
Nodes (12): compareStreamIDs(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), TestCompareStreamIDs(), TestParseResumeID(), TestWriteDataSplitsMultilineOutput() (+4 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 822 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **131 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `context.Context` to `.applyWorkspaceUpdate`, `run`, `net/http.ResponseWriter`, `NewContext`, `federatedStub`, `context.Context`, `reliabilityStore`, `Dispatcher`, `New`, `New`, `notificationSendAPI`, `authzRequest`, `api/main.go`, `store.Team`, `tfe_test.go`, `webhook/providers.go`, `testing.T`, `newService`, `fakeQuerier`, `generated.go`, `New`, `jwks_test.go`, `stubStore`, `.CreateProject`, `store.SortKey`, `github.com/aminbenmansour/terrakube-go/internal/store.Project`, `Schedule`, `storage.Backend`, `Service`, `store.Job`, `notificationSendAPI`, `New`, `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `store.Address`, `sharedStub`, `tagStub`, `API`, `stubStore`, `memoryBackend`, `BranchPage`, `Attr`, `registryStub`, `TeamToken`, `store.Module`, `backendconfig.go`, `query.go`, `memStorage`, `.Stat`, `Metrics`, `.SoftDeletePat`, `vcsStub`, `authorized`, `.Exchange`, `runBranchRefusal`, `.CreateAccess`, `.CreateNotificationConfiguration`, `Ssh`, `.CreateProjectAccess`, `PolicySet`, `policyStub`, `NewCipher`, `.CreateTeam`, `Dispatcher`, `store.PolicyExemption`, `Agent`, `run`, `PolicyExemption`, `.CreateFederatedClaim`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `registryStub`, `failed`, `sshAgentStub`, `log/slog.Logger`, `.CreateOrganization`, `PolicyEvaluation`, `.GetHistoryBefore`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `store.Content`, `store.History`, `fakeQuerier`, `fakeStore`, `.ListNotificationDeliveriesByWorkspace`, `.SoftDeleteTeamToken`, `.CreateRepoWebhookDelivery`, `.AddNotificationConfigurationTemplate`, `.CreateArchive`, `.DeleteWebhookDelivery`, `CliAuthSession`, `RecordNotificationOutboxParams`, `.RecordJobPRComment`, `.RecordWebhookDelivery`, `RunTriggerEvent`, `GetArchiveRow`, `.ListSSHKeySecretsAfter`, `.ListVariableSecretsAfter`, `.UpdateHistoryOutput`, `.SetJobApprovalTeam`, `.UpdateRepoWebhookDeliveryStatus`, `dispatcherStore`?**
  _High betweenness centrality (0.033) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05683865683865684 - nodes in this community are weakly interconnected._
- **Why does `API` connect `net/http.Request` to `WriteError`, `Attr`, `fakeStore`, `.atomicWebhook`, `.registryOrganization`, `API`, `Deps`, `api/main.go`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.045949455598841275 - nodes in this community are weakly interconnected._
- **Why does `seedPolicyJob()` connect `run` to `storage.Backend`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `store.Job`, `failed`, `.CreateProject`, `log/slog.Logger`, `New`, `testing.T`, `PolicySet`, `memoryBackend`, `policyStub`, `api/main.go`, `authorized`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `.applyWorkspaceUpdate` be split into smaller, more focused modules?**
  _Cohesion score 0.05813953488372093 - nodes in this community are weakly interconnected._