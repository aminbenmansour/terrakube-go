# Graph Report - terrakube-go  (2026-12-12)

## Corpus Check
- 808 files · ~452,341 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7340 nodes · 36005 edges · 260 communities (187 shown, 73 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5531 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `6791f5c3`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- Cipher
- net/http.Handler
- 0001_core.sql
- store.Workspace
- policyStub
- Import
- newFixture
- New
- FederatedClaim
- context.Context
- stubStore
- jobs
- Cipher
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- newTestExecutor
- Flags
- New
- sqlc Generation Config
- newRegistryStub
- Handler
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
- time.Time
- NewCipher
- NewShared
- newService
- webhookWriteStub
- newExecutionContext
- Go Module Definition
- NewPublicRegistry
- testing.T
- newService
- executor-e2e.sh
- releases_test.go
- vcsStub
- github.com/99designs/gqlgen/graphql.Marshaler
- package.json
- Contributing Guide
- stringPtr
- chart
- store.Organization
- github.com/aminbenmansour/terrakube-go/internal/store.Step
- dex-config.yaml
- executionContext
- run
- NewContext
- models
- sync.Mutex
- .EnqueueJob
- TemplateConnection
- runTriggerAPI
- Dispatcher
- Kubernetes
- NewPool
- organization
- Rotate
- deliver_test.go
- Upstream Elide entities (GraphQL surface)
- notificationSendAPI
- auth.Identity
- IssuerKeys
- ._NotificationConfiguration
- REST contract, captured from upstream
- .CreateProject
- pat.py
- Dex
- TestSetupExportsOneTraceAcrossAQueueHop
- store.History
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- plan.go
- Migrate
- Refresher
- Handler
- webhook/providers.go
- getJSON
- models_gen.go
- environment
- graphql/collections.go
- parser
- NewLocker
- Review Focus
- Security policy
- store.Querier
- encryptedStore
- opabinary_test.go
- ui-rest-inventory.sh
- registryStub
- fake-terraform.sh
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- .evaluatePolicySet
- authzRequest
- steps
- publish
- ui-smoke.sh
- Repository
- dispatcherStore
- BuildPayload
- ParseRSQL
- capture.sh
- 0008_action.sql
- Review Focus
- fakeStore
- streamEvents
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- Review Focus
- contents
- with
- Threat model
- net/http.ResponseWriter
- JSON:API 1.0 Conventions
- .QueryRow
- newStubStore
- net/http.Request
- 0005_graphql_entities.sql
- 0029_provider_module.sql
- vcs
- getJSON
- jobflow_test.go
- 0030_policy.sql
- failed
- Ssh
- fakeStore
- artifacts.go
- TeamToken
- Locker
- store.PolicyExemption
- transientError
- Dispatcher
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- .runApply
- Metrics
- Threat model
- Workspace
- policy_evaluation
- address
- CliAuthSession
- New
- RSQL filters in SQL — design
- CliAuthSession
- store.Job
- .QueryRow
- 0009_collection.sql
- jobflow.Step
- ListSpec
- grantsAPI
- pathRegex
- store.Workspace
- Secret encryption at rest — design
- ui.go
- WorkspaceTagConnection
- streamEvents
- resolver
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- Connection
- workspace_run_trigger
- webhook
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- Permissions
- Connection
- .___EnumValue
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
- with
- .UpdateStepOutput
- content
- Runbook
- schedule
- image
- postgres
- 0028_team_token.sql
- redis
- executor-e2e
- process_other.go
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
- .ListVariableSecretsAfter
- backup.sh
- restore.sh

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
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Upgrade` --references--> `TestUpgradeFromV050()`  [INFERRED]
  docs/helm.md → internal/db/upgrade_test.go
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

## Communities (260 total, 73 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (36): Write(), WriteResource(), BlockingReason(), configurationVersionResource(), policyCheckResource(), servePolicy(), projectResource(), approvalGateStatus() (+28 more)

### Community 1 - "WriteError"
Cohesion: 0.04
Nodes (85): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+77 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "Cipher"
Cohesion: 0.06
Nodes (67): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+59 more)

### Community 4 - "net/http.Handler"
Cohesion: 0.03
Nodes (106): main(), run(), main(), run(), Deps, handler, Deps, EventSource (+98 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "store.Workspace"
Cohesion: 0.07
Nodes (22): Executor, logSink, policySummary, preparedWorkspace, redactor, captureSteps(), jobAddressArguments(), TestJobAddressArguments() (+14 more)

### Community 7 - "policyStub"
Cohesion: 0.04
Nodes (6): policyStub, emptyPolicyStore(), ListActivePolicyExemptionsParams, ListPolicySetsForWorkspaceParams, PolicyAttachment, PolicySetParameter

### Community 8 - "Import"
Cohesion: 0.14
Nodes (23): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+15 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.08
Nodes (33): prBranchAllowed(), TestTerrakubeCommandParsing(), matchBranch(), matchPaths(), matchTrigger(), branchFromRef(), deliveryID(), nonEmptyPtr() (+25 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.10
Nodes (11): federatedStub, fakeStore, authorized(), claimsMatch(), claimValueMatches(), CreateFederatedClaimParams, CreateFederatedParams, Federated (+3 more)

### Community 13 - "stubStore"
Cohesion: 0.08
Nodes (14): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail(), writePermissionDenied() (+6 more)

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "Cipher"
Cohesion: 0.12
Nodes (25): Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+17 more)

### Community 16 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.10
Nodes (4): listQuery, stubLists, Task 3: Handler cutover, scopeIDs()

### Community 17 - "newTestExecutor"
Cohesion: 0.15
Nodes (17): newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown() (+9 more)

### Community 18 - "Flags"
Cohesion: 0.11
Nodes (39): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canApproveJob(), canManageCollection() (+31 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (76): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+68 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "newRegistryStub"
Cohesion: 0.12
Nodes (26): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+18 more)

### Community 22 - "Handler"
Cohesion: 0.24
Nodes (8): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON()

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 25 - "store.Team"
Cohesion: 0.08
Nodes (6): teamStub, newTeamStub(), teamTestAPI(), TestTeamJSONAPI(), fakeOrganizationStore, OrganizationStore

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

### Community 44 - "time.Time"
Cohesion: 0.11
Nodes (17): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+9 more)

### Community 45 - "NewCipher"
Cohesion: 0.23
Nodes (22): TestBackfillEncryptsPlaintextRows(), NewCipher(), TestCipherEmptyAndPlaintext(), TestCipherKeyring(), TestCipherRejectsBadConfiguration(), TestCipherRejectsWrongColumnAndKey(), TestCipherRoundTrip(), testKey() (+14 more)

### Community 46 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 47 - "newService"
Cohesion: 0.21
Nodes (14): decodeSecret(), New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 48 - "webhookWriteStub"
Cohesion: 0.18
Nodes (17): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure(), TestMigrateWebhooksV1ToV2RetriesFailedSync() (+9 more)

### Community 51 - "NewPublicRegistry"
Cohesion: 0.11
Nodes (22): Deps, metricsSource, Validator, shutdownTelemetryWith(), startScheduler(), Deps, Resolve(), jobURL() (+14 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (171): archiveLimits, tarEntry, expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions() (+163 more)

### Community 53 - "newService"
Cohesion: 0.15
Nodes (7): stringSlice(), newFakeStore(), fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.20
Nodes (17): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+9 more)

### Community 57 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.33
Nodes (5): effectivePort(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.24
Nodes (10): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+2 more)

### Community 60 - "stringPtr"
Cohesion: 0.05
Nodes (70): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+62 more)

### Community 61 - "chart"
Cohesion: 0.22
Nodes (8): if, runs-on, jobs, chart, sbom, name, if, runs-on

### Community 62 - "store.Organization"
Cohesion: 0.06
Nodes (11): waitFor(), captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), TestWorkspaceLockHoldsTheRun(), defaultRetryDelay() (+3 more)

### Community 63 - "github.com/aminbenmansour/terrakube-go/internal/store.Step"
Cohesion: 0.07
Nodes (30): ClaimsFromContext(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue() (+22 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "run"
Cohesion: 0.07
Nodes (60): main(), run(), gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource() (+52 more)

### Community 67 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "sync.Mutex"
Cohesion: 0.22
Nodes (4): contextLock(), mutableQuerier, terminalRaceQuerier, commentServer

### Community 70 - ".EnqueueJob"
Cohesion: 0.17
Nodes (3): Dispatcher, seedPolicyJob(), ListPolicyDriftCandidatesRow

### Community 71 - "TemplateConnection"
Cohesion: 0.32
Nodes (3): Locker, fakeLocker, JobLocker

### Community 72 - "runTriggerAPI"
Cohesion: 0.14
Nodes (22): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+14 more)

### Community 73 - "Dispatcher"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "Kubernetes"
Cohesion: 0.13
Nodes (13): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Backup and restore, Images, Install (+5 more)

### Community 75 - "NewPool"
Cohesion: 0.18
Nodes (18): connect(), main(), run(), Task 4: `rotatekeys` command, importArchive(), readFixture(), restrictToOrganization(), testCipher() (+10 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Rotate"
Cohesion: 0.15
Nodes (20): formatOldKeys(), logReport(), main(), run(), Command, Decisions, Operator sequence, Per-value action (+12 more)

### Community 78 - "deliver_test.go"
Cohesion: 0.19
Nodes (18): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+10 more)

### Community 79 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 81 - "auth.Identity"
Cohesion: 0.07
Nodes (21): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+13 more)

### Community 82 - "IssuerKeys"
Cohesion: 0.10
Nodes (21): DexValidator, IssuerKeys, Dex, Service, Store, contains(), stringSlice(), decodeJWKPart() (+13 more)

### Community 83 - "._NotificationConfiguration"
Cohesion: 0.06
Nodes (8): nestedStub, encryptedStore, fakeQuerier, CreateVariableParams, NotificationConfiguration, UpdateVariableParams, Variable, Vc

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Dex"
Cohesion: 0.16
Nodes (22): Config, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envInt64Zero(), envList() (+14 more)

### Community 88 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.10
Nodes (11): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), Extract(), Inject(), exportedSpans(), keys() (+3 more)

### Community 89 - "store.History"
Cohesion: 0.07
Nodes (8): artifactStore, historyStub, reliabilityStore, isCancelledStatus(), GetHistoryBeforeParams, GetHistoryByJobReferenceParams, stubQuerier, stubStore

### Community 90 - "github.com/vektah/gqlparser/v2/ast.SelectionSet"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 91 - "plan.go"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 92 - "Migrate"
Cohesion: 0.22
Nodes (8): Upgrade, appliedVersions(), applyMigration(), Migrate(), path(), migrationsUpTo(), TestUpgradeFromV050(), withSearchPath()

### Community 93 - "Refresher"
Cohesion: 0.21
Nodes (12): NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+4 more)

### Community 94 - "Handler"
Cohesion: 0.12
Nodes (18): Claims, Type, Classify(), TestClassify(), TestEffectiveStepIDFromJTI(), runnerClaims(), claimsFromContext(), isActiveStepStatus() (+10 more)

### Community 95 - "webhook/providers.go"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 96 - "getJSON"
Cohesion: 0.11
Nodes (8): splitGitHubRepository(), githubOwnerAndRepo(), Branch, BranchPage, github, githubApp, provider, PullRequestInfo

### Community 97 - "models_gen.go"
Cohesion: 0.03
Nodes (20): AccessConnection, AccessEdge, JobConnection, JobEdge, NotificationConfigurationEdge, NotificationTriggerConnection, NotificationTriggerEdge, OrganizationConnection (+12 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "graphql/collections.go"
Cohesion: 0.03
Nodes (34): ComplexityRoot, DB, DirectiveRoot, failingDB, NotificationConfigurationConnection, NotificationConfigurationResolver, OrganizationResolver, page (+26 more)

### Community 100 - "parser"
Cohesion: 0.32
Nodes (3): And, Or, parser

### Community 101 - "NewLocker"
Cohesion: 0.32
Nodes (8): ContextLockKey(), NewLocker(), RunTriggerLockKey(), TestContextLockKeyDoesNotCollideWithTheJobKey(), TestLockerAllowsDifferentJobs(), TestLockerExcludesASecondHolder(), TestLockWaitsForTheKey(), testPool()

### Community 104 - "Review Focus"
Cohesion: 0.18
Nodes (12): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+4 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "store.Querier"
Cohesion: 0.01
Nodes (38): replay, tagStub, fakeStore, fakePinger, createTestWorkspace(), SpanID(), fakeBackend, Agent (+30 more)

### Community 107 - "encryptedStore"
Cohesion: 0.12
Nodes (4): globalVarStub, variableStore, flowInputs(), Globalvar

### Community 108 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 110 - "registryStub"
Cohesion: 0.03
Nodes (40): missingOrganizationStub, registryStub, filterVersions(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), emptyRegistryStore() (+32 more)

### Community 115 - ".evaluatePolicySet"
Cohesion: 0.29
Nodes (10): policyResult, policyViolation, applyPolicyExemptions(), finalizePolicyResult(), parseOPAResult(), parseViolations(), policySink(), TestFinalizePolicyResult() (+2 more)

### Community 116 - "authzRequest"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 117 - "steps"
Cohesion: 0.33
Nodes (9): steps, GH_TOKEN, steps, steps, env, id, name, run (+1 more)

### Community 118 - "publish"
Cohesion: 0.25
Nodes (8): dockerfile, service, publish, include, if, runs-on, strategy, matrix

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 121 - "dispatcherStore"
Cohesion: 0.07
Nodes (16): channelLabel(), Configuration, networkCause(), parseRetryAfter(), NewDispatcher(), strPtr(), blockedDelivery(), DeliveryError (+8 more)

### Community 122 - "BuildPayload"
Cohesion: 0.05
Nodes (67): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+59 more)

### Community 123 - "ParseRSQL"
Cohesion: 0.07
Nodes (36): collectionSpec, listArgs, afterString(), column(), predicate(), ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure() (+28 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 127 - "fakeStore"
Cohesion: 0.13
Nodes (14): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, Dispatcher, fakeQueue (+6 more)

### Community 128 - "streamEvents"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.40
Nodes (5): on, push, release, tags, types

### Community 139 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 140 - "contents"
Cohesion: 0.33
Nodes (7): permissions, permissions, contents, id-token, packages, permissions, permissions

### Community 141 - "with"
Cohesion: 0.11
Nodes (19): with, build-args, cache, cache-from, cache-to, context, file, go-version-file (+11 more)

### Community 142 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 143 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (18): atomicOperation, webhookEventAttrs, webhookSyncRef, strPtr(), strValue(), atomicWorkspaceHref(), isAtomicRequest(), registryLimit() (+10 more)

### Community 146 - ".QueryRow"
Cohesion: 0.02
Nodes (22): actionFilter, actionStub, scheduleStub, parseActionFilter(), Action, CreateOrganizationParams, CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams (+14 more)

### Community 147 - "newStubStore"
Cohesion: 0.17
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 150 - "net/http.Request"
Cohesion: 0.06
Nodes (11): API, New(), param(), parseList(), unknownCollection(), withAuthorization(), providerWarnings(), validRegistryIdentifier() (+3 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "getJSON"
Cohesion: 0.14
Nodes (11): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), githubHeaders(), getJSON(), headerValue(), azure (+3 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.19
Nodes (23): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+15 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "failed"
Cohesion: 0.17
Nodes (13): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), doJSON(), failed() (+5 more)

### Community 167 - "fakeStore"
Cohesion: 0.06
Nodes (5): fakeStore, Store, CreateSteps(), fakeStore, fakeStore

### Community 168 - "artifacts.go"
Cohesion: 0.09
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "TeamToken"
Cohesion: 0.11
Nodes (15): stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret() (+7 more)

### Community 170 - "Locker"
Cohesion: 0.06
Nodes (17): fakeAccessTokenStore, contains(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), ApplyProjectGrants() (+9 more)

### Community 175 - "Dispatcher"
Cohesion: 0.09
Nodes (33): TestTerminalStatusCleansUpPlanArtifacts(), strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies() (+25 more)

### Community 176 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.08
Nodes (10): cancelRunStore, connectionFor(), formatApply(), formatPlan(), policyStatus(), statusIcon(), strValue(), truncate() (+2 more)

### Community 178 - ".runApply"
Cohesion: 0.11
Nodes (5): templateStub, newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI(), Template

### Community 179 - "Metrics"
Cohesion: 0.13
Nodes (5): Deps, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 182 - "Workspace"
Cohesion: 0.26
Nodes (4): isDigits(), retryableCommitStatus(), gitlab, RunStatus

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 191 - "CliAuthSession"
Cohesion: 0.06
Nodes (19): Exchanger, fakeDex, fakeStore, Service, Store, TokenIssuer, TokenResponse, cliRedirect() (+11 more)

### Community 192 - "New"
Cohesion: 0.12
Nodes (23): Storage, Task 2: Serve archived logs from `/tfoutput/v1`, New(), New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput() (+15 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 195 - "CliAuthSession"
Cohesion: 0.13
Nodes (21): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestConsentPageEscapesAndShowsLimits(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+13 more)

### Community 196 - "store.Job"
Cohesion: 0.05
Nodes (16): jobStub, statusQuerier, isCancelledStatus(), captureJobs(), driftSourceJob(), applyJobVariables(), jobVariableArguments(), jobWithVariables() (+8 more)

### Community 199 - ".QueryRow"
Cohesion: 0.05
Nodes (4): collectionStub, Collection, Item, Reference

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 203 - "jobflow.Step"
Cohesion: 0.07
Nodes (29): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeStepInputs() (+21 more)

### Community 205 - "ListSpec"
Cohesion: 0.21
Nodes (8): exists(), likePattern(), relate(), Compare, Op, Attr, Kind, ListSpec

### Community 206 - "grantsAPI"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 208 - "store.Workspace"
Cohesion: 0.06
Nodes (12): AccessTokenStore, workspaceStub, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), TestWorkspaceLockExemptsItsOwnPRApplyRun() (+4 more)

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 218 - "ui.go"
Cohesion: 0.20
Nodes (14): envConfig(), exists(), New(), get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound() (+6 more)

### Community 223 - "WorkspaceTagConnection"
Cohesion: 0.25
Nodes (7): Approaches considered, Compatibility and docs, Goals, Intent, Non-goals, Secret key rotation — design, Tests

### Community 224 - "streamEvents"
Cohesion: 0.05
Nodes (23): cleanupReadCloser, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 3: Record the state URL and fail on history errors (+15 more)

### Community 225 - "resolver"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 226 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.12
Nodes (10): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Store, Sweeper, sweepStorage (+2 more)

### Community 235 - "Connection"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 254 - "Permissions"
Cohesion: 0.32
Nodes (7): matchesConfiguredBranch(), shortBranch(), branchRestrictionRefusal(), firstConfiguredBranch(), planOnlyTemplate(), TestPlanOnlyTemplate(), runSource

### Community 255 - "Connection"
Cohesion: 0.13
Nodes (29): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+21 more)

### Community 257 - ".___EnumValue"
Cohesion: 0.24
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.08
Nodes (43): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+35 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+4 more)

### Community 281 - ".UpdateStepOutput"
Cohesion: 0.25
Nodes (5): GQL, LC_ALL, ORG_ID, ORG_NAME, load-test.sh script

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 296 - "redis"
Cohesion: 0.33
Nodes (7): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env, runs-on, services, integration

### Community 297 - "executor-e2e"
Cohesion: 0.29
Nodes (7): runs-on, services, executor-e2e, image, options, ports, redis

### Community 298 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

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
- **15 isolated node(s):** `GQL`, `LC_ALL`, `ORG_ID`, `ORG_NAME`, `TF_HTTP_PASSWORD` (+10 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 768 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **73 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `WriteError`, `net/http.Handler`, `stubStore`, `net/http.ResponseWriter`, `NewPublicRegistry`, `api/main.go`, `store.Team`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **What connects `GQL`, `LC_ALL`, `ORG_ID` to the rest of the system?**
  _15 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05614543114543115 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `net/http.Request` to `WriteError`, `net/http.Handler`, `runTriggerAPI`, `stubStore`, `net/http.ResponseWriter`, `notificationSendAPI`, `.runApply`, `NewPublicRegistry`, `authzRequest`, `testing.T`, `newRegistryStub`, `store.Team`, `api/main.go`, `store.Team`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.043220634367375395 - nodes in this community are weakly interconnected._
- **Why does `rawVariable()` connect `Rotate` to `store.Querier`, `testing.T`, `api/main.go`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._