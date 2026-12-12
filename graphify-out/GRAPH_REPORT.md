# Graph Report - terrakube-go  (2026-12-12)

## Corpus Check
- 808 files · ~452,242 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7338 nodes · 36005 edges · 268 communities (198 shown, 70 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5537 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `e7113cdb`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- models_gen.go
- writePermissionDenied
- 0001_core.sql
- Claims
- policyStub
- Import
- newFixture
- New
- FederatedClaim
- stubQuerier
- BuildPayload
- jobs
- Cipher
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- newTestExecutor
- Flags
- New
- sqlc Generation Config
- inspect.go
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
- webhook/providers.go
- Executor
- NewShared
- notificationSendAPI
- config.go
- github.com/aminbenmansour/terrakube-go/internal/store.Step
- Go Module Definition
- azure
- testing.T
- newService
- executor-e2e.sh
- releases_test.go
- vcsStub
- github.com/99designs/gqlgen/graphql.Marshaler
- package.json
- Contributing Guide
- tfe_test.go
- chart
- store.Organization
- github.com/aminbenmansour/terrakube-go/internal/store.Step
- dex-config.yaml
- executionContext
- run
- New
- models
- reliabilityStore
- fakeStore
- context.Context
- runTriggerAPI
- Dispatcher
- dispatcherStore
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- organization
- Variable
- hcl.go
- Upstream Elide entities (GraphQL surface)
- notificationSendAPI
- auth.Identity
- IssuerKeys
- New
- REST contract, captured from upstream
- Template
- pat.py
- Dex
- telemetry_test.go
- plan.go
- Federated
- plan.go
- Kubernetes
- .streamStepLog
- Handler
- store.Access
- sync.Mutex
- vcs/status_test.go
- environment
- ModuleVersion
- registryStub
- NewLocker
- Review Focus
- backendconfig.go
- Review Focus
- Security policy
- context.Context
- Vc
- Module
- ui-rest-inventory.sh
- contents
- fake-terraform.sh
- Threat model
- hcl.go
- workspaceStub
- steps
- publish
- ui-smoke.sh
- Repository
- time.Time
- hcl_test.go
- ParseRSQL
- capture.sh
- 0008_action.sql
- store.Workspace
- fakeStore
- streamEvents
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- store.Tag
- names.go
- with
- store.PolicyExemption
- net/http.ResponseWriter
- store.Job
- authorized
- vcsStub
- newStubStore
- .IssueCliAuthCode
- 0005_graphql_entities.sql
- fakeQuerier
- 0029_provider_module.sql
- vcs
- getJSON
- jobflow_test.go
- 0030_policy.sql
- getJSON
- policyNotifyStore
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- NewLayout
- artifacts.go
- TeamToken
- ListSpec
- transientError
- Dispatcher
- Provider
- Metrics
- Threat model
- .QueryRow
- policy_evaluation
- address
- RSQL filters in SQL — design
- CliAuthSession
- .CreateNotificationConfiguration
- 0009_collection.sql
- Dispatcher
- .resolveImportCommands
- parser
- grantsAPI
- Refresher
- registryStub
- Secret encryption at rest — design
- ui.go
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- Resolver
- resolver
- NotificationTriggerConnection
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- go_pkg_reflect
- failed
- io.Reader
- PolicyEvaluation
- log/slog.Logger
- workspace_run_trigger
- store.SetWorkspaceLastJobParams
- webhook
- Connection
- canonicalVersions
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
- ApplyWorkspaceGrants
- with
- githubApp
- Dex
- .WorkspaceNameTakenByOther
- content
- Runbook
- schedule
- image
- postgres
- 0028_team_token.sql
- redis
- .CreateTag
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
- .SetJobPRDetails
- backup.sh
- restore.sh
- .SetJobPlanArtifacts

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Queries` - 372 edges
3. `API` - 350 edges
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
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Upgrade` --references--> `TestUpgradeFromV050()`  [INFERRED]
  docs/helm.md → internal/db/upgrade_test.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (268 total, 70 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (31): BlockingReason(), configurationVersionResource(), policyCheckResource(), approvalGateStatus(), failedJobStatus(), optionalJSONList(), parseRunID(), stepStatusTFE() (+23 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (69): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+61 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "models_gen.go"
Cohesion: 0.11
Nodes (26): formatOldKeys(), logReport(), Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS() (+18 more)

### Community 4 - "writePermissionDenied"
Cohesion: 0.07
Nodes (18): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), authorizationFrom(), permissionDeniedDetail(), writePermissionDenied(), jobIsTerminal() (+10 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "Claims"
Cohesion: 0.09
Nodes (29): Claims, Type, Deps, handler, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier() (+21 more)

### Community 7 - "policyStub"
Cohesion: 0.04
Nodes (5): policyStub, emptyPolicyStore(), ListActivePolicyExemptionsParams, PolicyAttachment, PolicySetParameter

### Community 8 - "Import"
Cohesion: 0.09
Nodes (35): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+27 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.08
Nodes (28): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex() (+20 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.18
Nodes (5): federatedStub, Store, CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 12 - "stubQuerier"
Cohesion: 0.03
Nodes (6): listQuery, stubLists, stubQuerier, Task 3: Handler cutover, scopeIDs(), NotificationTrigger

### Community 13 - "BuildPayload"
Cohesion: 0.20
Nodes (27): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+19 more)

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "Cipher"
Cohesion: 0.06
Nodes (67): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+59 more)

### Community 16 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.11
Nodes (3): globalVarStub, flowInputs(), Globalvar

### Community 17 - "newTestExecutor"
Cohesion: 0.10
Nodes (20): Locker, fakeLocker, JobLocker, newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs() (+12 more)

### Community 18 - "Flags"
Cohesion: 0.11
Nodes (39): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canApproveJob(), canManageCollection() (+31 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (77): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+69 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "inspect.go"
Cohesion: 0.14
Nodes (24): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+16 more)

### Community 22 - "Handler"
Cohesion: 0.05
Nodes (4): collectionStub, Collection, Item, Reference

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "clilogin/handler_test.go"
Cohesion: 0.13
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "store.Team"
Cohesion: 0.09
Nodes (4): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore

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

### Community 31 - "store.Team"
Cohesion: 0.06
Nodes (59): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+51 more)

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

### Community 44 - "webhook/providers.go"
Cohesion: 0.14
Nodes (23): TestTerrakubeCommandParsing(), branchFromRef(), terrakubeCommand(), authorEmail(), azureBranch(), parseAzure(), parseBitbucket(), parseBitbucketDeliveries() (+15 more)

### Community 45 - "Executor"
Cohesion: 0.05
Nodes (44): Executor, LogPublisher, logSink, policyResult, policySummary, policyViolation, preparedWorkspace, redactor (+36 more)

### Community 46 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 47 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 48 - "config.go"
Cohesion: 0.18
Nodes (17): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure(), TestMigrateWebhooksV1ToV2RetriesFailedSync() (+9 more)

### Community 49 - "github.com/aminbenmansour/terrakube-go/internal/store.Step"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 51 - "azure"
Cohesion: 0.22
Nodes (7): azureBranch(), azureEventTypes(), parseAzureSource(), bitbucketEvents(), azure, azureRepo, WebhookSpec

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (190): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+182 more)

### Community 53 - "newService"
Cohesion: 0.18
Nodes (6): newFakeStore(), fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.20
Nodes (17): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+9 more)

### Community 56 - "vcsStub"
Cohesion: 0.18
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

### Community 57 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.02
Nodes (23): AccessConnection, AccessEdge, ComplexityRoot, JobConnection, JobEdge, NotificationConfigurationEdge, NotificationTriggerConnection, NotificationTriggerEdge (+15 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.24
Nodes (10): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+2 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.06
Nodes (70): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+62 more)

### Community 61 - "chart"
Cohesion: 0.22
Nodes (8): if, runs-on, jobs, chart, sbom, name, if, runs-on

### Community 62 - "store.Organization"
Cohesion: 0.07
Nodes (10): waitFor(), captureLogPublisher, fakeQueue, JobQueue, envDuration(), TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), TestCleanupStaleWorkspaces() (+2 more)

### Community 63 - "github.com/aminbenmansour/terrakube-go/internal/store.Step"
Cohesion: 0.12
Nodes (14): applyStepStatus(), applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), sanitizeContextDocument(), sanitizeContextNode(), validateContextPath() (+6 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "run"
Cohesion: 0.03
Nodes (110): main(), run(), connect(), main(), run(), main(), run(), main() (+102 more)

### Community 67 - "New"
Cohesion: 0.12
Nodes (23): Deps, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema(), runQuery() (+15 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 70 - "fakeStore"
Cohesion: 0.14
Nodes (13): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue (+5 more)

### Community 71 - "context.Context"
Cohesion: 0.14
Nodes (21): AuthorizeRequest, fakeStore, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+13 more)

### Community 72 - "runTriggerAPI"
Cohesion: 0.18
Nodes (19): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+11 more)

### Community 73 - "Dispatcher"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "dispatcherStore"
Cohesion: 0.09
Nodes (9): strPtr(), DeliveryMetrics, deliveryRecorder, Dispatcher, dispatcherStore, FailStuckNotificationOutboxParams, NotificationOutbox, ReclaimStuckNotificationOutboxParams (+1 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Variable"
Cohesion: 0.13
Nodes (5): nestedStub, variableStore, CreateVariableParams, UpdateVariableParams, Variable

### Community 78 - "hcl.go"
Cohesion: 0.24
Nodes (6): hexCodePoint(), hexDigit(), parseHCLItems(), unescapeHCL(), hclBlock, hclCursor

### Community 79 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "notificationSendAPI"
Cohesion: 0.10
Nodes (26): channelLabel(), Configuration, networkCause(), NewDeliverer(), parseRetryAfter(), deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects() (+18 more)

### Community 81 - "auth.Identity"
Cohesion: 0.07
Nodes (20): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+12 more)

### Community 82 - "IssuerKeys"
Cohesion: 0.18
Nodes (9): DexValidator, IssuerKeys, Service, contains(), stringSlice(), decodeJWKPart(), NewIssuerKeys(), rsaPublicKey() (+1 more)

### Community 83 - "New"
Cohesion: 0.14
Nodes (21): New(), New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope() (+13 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Template"
Cohesion: 0.10
Nodes (7): runTriggerStub, templateStub, runTriggerRBACAPI(), TestNonOwnerCannotRepointRunTrigger(), newTemplateStub(), TestTemplateJSONAPI(), Template

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Dex"
Cohesion: 0.15
Nodes (21): Config, Storage, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envList() (+13 more)

### Community 88 - "telemetry_test.go"
Cohesion: 0.19
Nodes (9): TestEnqueueJobCarriesTheActiveTrace(), collectorURL(), Setup(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TestSetupWithoutEndpointKeepsTheNoopProvider() (+1 more)

### Community 89 - "plan.go"
Cohesion: 0.20
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 90 - "Federated"
Cohesion: 0.22
Nodes (4): fakeStore, CreateFederatedParams, Federated, UpdateFederatedParams

### Community 91 - "plan.go"
Cohesion: 0.17
Nodes (19): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+11 more)

### Community 92 - "Kubernetes"
Cohesion: 0.13
Nodes (13): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Backup and restore, Images, Install (+5 more)

### Community 93 - ".streamStepLog"
Cohesion: 0.15
Nodes (13): compareStreamIDs(), isTerminal(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), TestCompareStreamIDs(), TestParseResumeID() (+5 more)

### Community 94 - "Handler"
Cohesion: 0.21
Nodes (7): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), sharedIDsContain(), Handler

### Community 95 - "store.Access"
Cohesion: 0.08
Nodes (17): AccessTokenStore, fakeAccessTokenStore, contains(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow() (+9 more)

### Community 96 - "sync.Mutex"
Cohesion: 0.22
Nodes (4): contextLock(), mutableQuerier, terminalRaceQuerier, commentServer

### Community 97 - "vcs/status_test.go"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "ModuleVersion"
Cohesion: 0.17
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 100 - "registryStub"
Cohesion: 0.03
Nodes (31): registryStub, filterVersions(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), isUniqueViolation(), compareNumeric() (+23 more)

### Community 101 - "NewLocker"
Cohesion: 0.12
Nodes (5): scheduleStub, Dispatcher, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 102 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 103 - "backendconfig.go"
Cohesion: 0.43
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 104 - "Review Focus"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "context.Context"
Cohesion: 0.01
Nodes (58): missingOrganizationStub, replay, fakeStore, addressQuerier, fakeStats, StatsSource, createTestWorkspace(), demoOrganizations() (+50 more)

### Community 108 - "Module"
Cohesion: 0.21
Nodes (12): NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+4 more)

### Community 110 - "contents"
Cohesion: 0.33
Nodes (7): permissions, permissions, contents, id-token, packages, permissions, permissions

### Community 114 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 115 - "hcl.go"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 116 - "workspaceStub"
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

### Community 121 - "time.Time"
Cohesion: 0.12
Nodes (15): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+7 more)

### Community 122 - "hcl_test.go"
Cohesion: 0.10
Nodes (31): zipNames(), blockAttributes(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation(), TestQuotedHeredocMarkerStillEndsTheHeredoc() (+23 more)

### Community 123 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "store.Workspace"
Cohesion: 0.04
Nodes (12): workspaceStub, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch() (+4 more)

### Community 127 - "fakeStore"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 128 - "streamEvents"
Cohesion: 0.29
Nodes (4): EventSource, fakeEvents, Bus, Event

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.40
Nodes (5): on, push, release, tags, types

### Community 139 - "store.Tag"
Cohesion: 0.04
Nodes (5): tagStub, parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 140 - "names.go"
Cohesion: 0.60
Nodes (5): ValidateOrganization(), ValidateProject(), validateRequiredAndLength(), validateSlug(), ValidateWorkspace()

### Community 141 - "with"
Cohesion: 0.11
Nodes (19): with, build-args, cache, cache-from, cache-to, context, file, go-version-file (+11 more)

### Community 142 - "store.PolicyExemption"
Cohesion: 0.17
Nodes (6): Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, seedPolicyJob()

### Community 143 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (22): atomicOperation, vcsAttrs, webhookEventAttrs, webhookSyncRef, strValue(), atomicWorkspaceHref(), isAtomicRequest(), NewPublicRegistry() (+14 more)

### Community 144 - "store.Job"
Cohesion: 0.04
Nodes (21): jobStub, statusQuerier, isCancelledStatus(), captureJobs(), captureSteps(), driftSourceJob(), applyJobVariables(), jobVariableArguments() (+13 more)

### Community 145 - "authorized"
Cohesion: 0.67
Nodes (3): authorized(), claimsMatch(), claimValueMatches()

### Community 146 - "vcsStub"
Cohesion: 0.06
Nodes (4): vcsStub, stubStore, UpdateRepoWebhookVCSParams, stubStore

### Community 147 - "newStubStore"
Cohesion: 0.17
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 151 - ".IssueCliAuthCode"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "fakeQuerier"
Cohesion: 0.09
Nodes (3): fakeQuerier, Ssh, Vc

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "getJSON"
Cohesion: 0.12
Nodes (9): isDigits(), retryableCommitStatus(), doJSON(), githubOwnerAndRepo(), github, gitlab, provider, PullRequestInfo (+1 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.14
Nodes (29): jobDestroys(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse(), Seed(), TemplateDestroys(), encode() (+21 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "getJSON"
Cohesion: 0.18
Nodes (7): githubHeaders(), getJSON(), ownerAndRepo(), headerValue(), bitbucket, Group, RepositoryPage

### Community 165 - "github.com/aminbenmansour/terrakube-go/internal/auth.Identity"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 166 - "NewLayout"
Cohesion: 0.06
Nodes (70): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive(), TestCloneConfigurationChecksOutCommit() (+62 more)

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "TeamToken"
Cohesion: 0.11
Nodes (16): contains(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams() (+8 more)

### Community 172 - "ListSpec"
Cohesion: 0.05
Nodes (20): API, New(), param(), parseList(), strPtr(), unknownCollection(), isWriteMethod(), withAuthorization() (+12 more)

### Community 175 - "Dispatcher"
Cohesion: 0.09
Nodes (33): TestTerminalStatusCleansUpPlanArtifacts(), strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies() (+25 more)

### Community 179 - "Metrics"
Cohesion: 0.14
Nodes (4): Deps, fakePinger, Metrics, Pinger

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 184 - ".QueryRow"
Cohesion: 0.02
Nodes (15): artifactStore, historyStub, createTestProject(), policyCheckOutput(), CreateOrganizationParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, GetJobByWorkspaceAndTriggerParams (+7 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 195 - "CliAuthSession"
Cohesion: 0.08
Nodes (16): Exchanger, Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode() (+8 more)

### Community 198 - ".CreateNotificationConfiguration"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "Dispatcher"
Cohesion: 0.12
Nodes (5): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 203 - ".resolveImportCommands"
Cohesion: 0.08
Nodes (22): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeStepInputs() (+14 more)

### Community 206 - "grantsAPI"
Cohesion: 0.29
Nodes (11): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName() (+3 more)

### Community 211 - "Refresher"
Cohesion: 0.12
Nodes (7): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), Extract(), Inject(), carrier

### Community 212 - "registryStub"
Cohesion: 0.33
Nodes (5): effectivePort(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 218 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 219 - "github.com/aminbenmansour/terrakube-go/internal/store.Organization"
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 224 - "Resolver"
Cohesion: 0.10
Nodes (9): ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule(), streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace() (+1 more)

### Community 225 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 230 - "NotificationTriggerConnection"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 232 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.13
Nodes (9): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Store, Sweeper, sweepStore (+1 more)

### Community 233 - "go_pkg_reflect"
Cohesion: 0.10
Nodes (16): collectionSpec, DB, failingDB, listArgs, afterString(), loadPage(), ParsePage(), TestParsePage() (+8 more)

### Community 235 - "failed"
Cohesion: 0.11
Nodes (36): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), diffPaths(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffPaths() (+28 more)

### Community 236 - "io.Reader"
Cohesion: 0.06
Nodes (19): cleanupReadCloser, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend (+11 more)

### Community 241 - "PolicyEvaluation"
Cohesion: 0.29
Nodes (6): RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 242 - "log/slog.Logger"
Cohesion: 0.08
Nodes (28): Deps, metricsSource, Validator, shutdownTelemetryWith(), startScheduler(), Deps, requestLogger(), Resolve() (+20 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 247 - "store.SetWorkspaceLastJobParams"
Cohesion: 0.22
Nodes (8): Accepted limits in 1.0, API shape, Authentication, Executor and VCS, Operations, Resource fields, Security, Upgrade

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 255 - "Connection"
Cohesion: 0.22
Nodes (20): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+12 more)

### Community 263 - "canonicalVersions"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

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

### Community 275 - "ApplyWorkspaceGrants"
Cohesion: 0.33
Nodes (6): canonicalVersions(), isSemver(), normalizeTag(), TestCanonicalVersionsSkipsCollisions(), TestNormalizeTag(), versionRef

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - "githubApp"
Cohesion: 0.17
Nodes (6): azureRepositoryName(), TestParseAzureSource(), splitGitHubRepository(), Branch, BranchPage, githubApp

### Community 279 - "Dex"
Cohesion: 0.15
Nodes (3): Dex, fakeDex, SetCliAuthSessionIdentityParams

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

### Community 297 - ".CreateTag"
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
- **11 isolated node(s):** `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION`, `TF_LOG`, `TF_LOG_PATH` (+6 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 769 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **70 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `ListSpec` to `WriteError`, `writePermissionDenied`, `net/http.ResponseWriter`, `log/slog.Logger`, `api/main.go`, `store.Team`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.062385321100917435 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `run` to `testing.T`, `api/main.go`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.04883049110054981 - nodes in this community are weakly interconnected._
- **Why does `Upgrade` connect `run` to `Kubernetes`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._