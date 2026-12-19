# Graph Report - terrakube-migrate  (2026-12-19)

## Corpus Check
- 860 files · ~542,597 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 25 file(s) not represented in the graph (top: .graphql 10, (none) 8, .example 1)

## Summary
- 8251 nodes · 41337 edges · 308 communities (224 shown, 84 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 6042 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a5b5290e`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- executionContext
- TFE API /remote/tfe/v2/
- Load
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- 0001_core.sql
- net/http.Request
- stubQuerier
- clilogin/handler_test.go
- newFixture
- .accept
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- stubQuerier
- stubStore
- jobs
- net/http/httptest.ResponseRecorder
- NewCipher
- WriteError
- Flags
- New
- go
- tagStub
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- upstreamCapture
- time.Duration
- time.Time
- dev-services.sh
- api
- environment
- postgres
- go_pkg_context
- Team
- config.yaml
- tofu-state-conformance.sh
- services
- healthcheck
- depends_on
- Compatibility Contract
- redis
- M4 run logs and artifacts — design
- smoke.sh
- tfe-smoke.sh
- state-smoke.sh
- newRegistryStub
- importerStubStore
- tfe_test.go
- hcl.go
- metricsSource
- vcs.Connection
- github.com/aminbenmansour/terrakube-go
- BuildPayload
- testing.T
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- executor-e2e.sh
- releases_test.go
- fakeStore
- encryptedStore
- package.json
- Contributing Guide
- plan.go
- jobs
- transient
- sync.Mutex
- dex-config.yaml
- failed
- .handle
- github.com/99designs/gqlgen/graphql.Marshaler
- models
- authzRequest
- Handler
- Job
- vcs/comments_test.go
- renderChangesTable
- NewService
- ApplyWorkspaceGrants
- organization
- unknownAttrStub
- context.Context
- graphql/models.go
- net/url.URL
- auth.Identity
- literal.go
- NewContext
- REST contract, captured from upstream
- getJSON
- pat.py
- netguard_test.go
- newTestExecutor
- generated.go
- Permissions
- Threat model
- Upgrading and version support
- registryStub
- sshAgentStub
- newTestService
- Schedule
- fakeStore
- proxyTestAPI
- deliver_test.go
- Accepted limits in 1.x
- ui.go
- ecSigningKey
- Secret encryption at rest — design
- .importImporterWorkspace
- Cipher
- policyStub
- Handler
- net/http.Handler
- ui-rest-inventory.sh
- backup.go
- fake-terraform.sh
- os/exec.Cmd
- tfcClient
- Metrics
- steps
- publish
- ui-smoke.sh
- Dispatcher
- failingRow
- notificationSendAPI
- Terrakube Compatibility Skill
- capture.sh
- 0008_action.sql
- github.com/aminbenmansour/terrakube-go/internal/store.Vc
- .EnqueueJob
- NewShared
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- release.yml
- Layout
- New
- with
- Review Focus
- github.com/aminbenmansour/terrakube-go/internal/store.Webhook
- github.com/aminbenmansour/terrakube-go/internal/jsonapi.Resource
- fakeQuerier
- clilogin/handler.go
- newStubStore
- .ListAccessByWorkspaceAndNames
- generated.go
- inspect.go
- 0005_graphql_entities.sql
- Security policy
- 0029_provider_module.sql
- vcs
- Repository
- logSink
- jobflow_test.go
- CliAuthSession
- 0030_policy.sql
- environmentValue
- Vc
- Action
- ProjectAccess
- Rotate
- Ssh
- artifacts_bundle_test.go
- TeamToken
- WebhookEvent
- NewLayout
- .registryOrganization
- transientError
- Federated
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- cron.go
- runTriggerAPI
- webhook/providers.go
- tarGzEntries
- Terrakube Go (Project README)
- io.Reader
- jsonapi.RequestData
- webhookWriteStub
- Address
- notification_outbox
- address
- newService
- newImporterTestServer
- doJSON
- FederatedClaim
- RSQL filters in SQL — design
- importer_client.go
- dispatcherWith
- reader
- importerHandler
- azure
- .resolveImportCommands
- 0009_collection.sql
- github.com/aminbenmansour/terrakube-go/internal/store.Template
- rsql/rsql.go
- Review Focus
- bashToolsPath
- Service
- .updateWorkspaceRelationship
- New
- fakeQueue
- Dispatcher
- NewPublicRegistry
- tfcClient
- parseHCLItems
- New
- .listVCSRepositories
- Review Focus
- newDispatcher
- Dex
- Dispatcher
- VCSRefresher
- templateTestAPI
- Review Focus
- Attr
- relationshipRows
- policyNotifyStore
- os.Process
- backendconfig.go
- net/http.Header
- JSON:API 1.0 Conventions
- New
- log/slog.Logger
- History
- workspace_run_trigger
- webhook
- resolver
- jobstatus.Event
- collectionStub
- vcs/status_test.go
- Kubernetes
- provider-acceptance.sh
- provider-acceptance
- doJSON
- 0016_cli_auth_session.sql
- 0031_federated.sql
- crypto/rsa.PrivateKey
- name
- load-test.sh
- with
- steps
- content
- Runbook
- schedule
- image
- postgres
- 0028_team_token.sql
- env
- opabinary_test.go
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
- .GetWorkspace
- .RefreshAll
- workloadidentity_test.go
- backup.sh
- restore.sh
- minio
- 0045_github_app_token.sql
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 421 edges
3. `Queries` - 383 edges
4. `API` - 369 edges
5. `New()` - 211 edges
6. `WriteError()` - 207 edges
7. `stubQuerier` - 205 edges
8. `param()` - 119 edges
9. `ParseFieldsets()` - 111 edges
10. `Executor` - 102 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Secret Encryption at Rest Implementation Plan` --references--> `Querier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/store/querier.go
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

## Communities (308 total, 84 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (27): BlockingReason(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), parseRunID(), stepStatusTFE(), stepStatusValue(), runVariableNames() (+19 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - "Load"
Cohesion: 0.13
Nodes (25): Config, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envInt64Zero(), envList() (+17 more)

### Community 4 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.06
Nodes (8): listQuery, stubLists, Task 3: Handler cutover, collectionSpec, listArgs, afterString(), parsePage(), ListSpec

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "net/http.Request"
Cohesion: 0.07
Nodes (9): API, New(), param(), parseList(), unknownCollection(), federatedNotBlank(), writeReconciliationJSON(), ParseFieldsets() (+1 more)

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.07
Nodes (50): newReconciliationRouter(), reconciliationRequest(), reconciliationSecret(), TestReconciliationAccessControl(), TestReconciliationAccessControlWhenAuthenticationIsUnconfigured(), TestReconciliationApplyJobIDFilterSemantics(), TestReconciliationApplyMapsErrorsTo500(), TestReconciliationApplyRejectsMalformedJSON() (+42 more)

### Community 10 - ".accept"
Cohesion: 0.08
Nodes (40): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID() (+32 more)

### Community 11 - "github.com/aminbenmansour/terrakube-go/internal/store.Organization"
Cohesion: 0.06
Nodes (7): nestedStub, dynamicStore, variableStore, workspaceAuthStore, scopeIDs(), demoOrganizations(), flowInputs()

### Community 12 - "stubQuerier"
Cohesion: 0.02
Nodes (8): stubQuerier, sharedWebhookProvider(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), Webhook

### Community 14 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.05
Nodes (77): atomicFailureContainer, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts() (+69 more)

### Community 16 - "NewCipher"
Cohesion: 0.14
Nodes (34): importArchive(), readFixture(), restrictToOrganization(), testCipher(), TestExportImportRoundTripsSecrets(), TestExportRedactsSecrets(), TestImportDryRunReportsMissingReference(), TestImportFixtureIsIdempotent() (+26 more)

### Community 17 - "WriteError"
Cohesion: 0.05
Nodes (81): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+73 more)

### Community 18 - "Flags"
Cohesion: 0.28
Nodes (20): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+12 more)

### Community 19 - "New"
Cohesion: 0.06
Nodes (69): pageMeta, newTestAPI(), TestCreateOrganizationRequiresName(), TestGetOrganizationNotFound(), TestListOrganizationsJSONAPI(), TestMalformedIDIsBadRequest(), TestMountPrefixDoesNotConfuseTheIDCheck(), TestOversizedBodyIsRefused() (+61 more)

### Community 20 - "go"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "tagStub"
Cohesion: 0.06
Nodes (7): tagStub, parseWorkspaceQuery(), matchesTagFilters(), Tag, Workspacetag, tagFilter, workspaceQuery

### Community 22 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.05
Nodes (24): cancelRunStore, reliabilityStore, captureJobs(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), ptr(), TestContentIDFromSource(), TestFirstFolder(), workspaceBlocksDispatch() (+16 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "time.Duration"
Cohesion: 0.06
Nodes (13): blockingLogPublisher, captureLogPublisher, fakeQueue, JobQueue, LogPublisher, fakePinger, Pinger, envDuration() (+5 more)

### Community 25 - "time.Time"
Cohesion: 0.16
Nodes (12): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+4 more)

### Community 26 - "dev-services.sh"
Cohesion: 0.28
Nodes (10): container_exists(), down(), ensure_network(), ensure_volume(), dev-services.sh script, status(), up(), wipe() (+2 more)

### Community 27 - "api"
Cohesion: 0.25
Nodes (8): build, ports, profiles, SERVICE, args, context, dockerfile, api

### Community 28 - "environment"
Cohesion: 0.25
Nodes (8): environment, TERRAKUBE_DATABASE_URL, TERRAKUBE_ENV, TERRAKUBE_LOG_LEVEL, TERRAKUBE_PUBLIC_URL, TERRAKUBE_REDIS_URL, TERRAKUBE_STORAGE_LOCAL_PATH, TERRAKUBE_STORAGE_TYPE

### Community 29 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, environment, image, ports, volumes, postgres

### Community 30 - "go_pkg_context"
Cohesion: 0.09
Nodes (61): agentAttrs, atomicErrorContainer, atomicErrorItem, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest (+53 more)

### Community 31 - "Team"
Cohesion: 0.11
Nodes (7): teamStub, contains(), newTeamStub(), TestTeamJSONAPI(), contains(), fakeOrganizationStore, Team

### Community 32 - "config.yaml"
Cohesion: 0.10
Nodes (20): enablePasswordDB, issuer, oauth2, skipApprovalScreen, staticClients, id, name, public (+12 more)

### Community 33 - "tofu-state-conformance.sh"
Cohesion: 0.25
Nodes (6): tofu-state-conformance.sh script, TF_HTTP_PASSWORD, TF_HTTP_USERNAME, TF_IN_AUTOMATION, TF_LOG, TF_LOG_PATH

### Community 34 - "services"
Cohesion: 0.29
Nodes (6): name, services, volumes, minio-data, postgres-data, redis-data

### Community 35 - "healthcheck"
Cohesion: 0.53
Nodes (6): interval, retries, test, timeout, healthcheck, healthcheck

### Community 36 - "depends_on"
Cohesion: 0.40
Nodes (5): depends_on, postgres, redis, condition, condition

### Community 37 - "Compatibility Contract"
Cohesion: 0.24
Nodes (8): Compatibility Reviewer Subagent, Migration Reviewer Subagent, /compat Command, /generate Command, sqlc Workflow, Compatibility Contract, Management API /api/v1 (Elide JSON:API), RSQL Filter Conventions

### Community 38 - "redis"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, redis

### Community 39 - "M4 run logs and artifacts — design"
Cohesion: 0.25
Nodes (7): Approaches considered, Decisions, Goals, Intent, M4 run logs and artifacts — design, Non-goals, What is left to the builder

### Community 40 - "smoke.sh"
Cohesion: 0.48
Nodes (5): expect_status(), gql_query(), req(), smoke.sh script, status()

### Community 41 - "tfe-smoke.sh"
Cohesion: 0.70
Nodes (4): expect_status(), req(), tfe-smoke.sh script, status()

### Community 44 - "newRegistryStub"
Cohesion: 0.14
Nodes (24): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+16 more)

### Community 46 - "tfe_test.go"
Cohesion: 0.06
Nodes (72): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+64 more)

### Community 47 - "hcl.go"
Cohesion: 0.19
Nodes (18): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+10 more)

### Community 48 - "metricsSource"
Cohesion: 0.21
Nodes (4): metricsSource, fakeStats, StatsSource, CountJobsByStatusRow

### Community 49 - "vcs.Connection"
Cohesion: 0.08
Nodes (54): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+46 more)

### Community 51 - "BuildPayload"
Cohesion: 0.20
Nodes (26): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+18 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (216): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+208 more)

### Community 53 - "github.com/aminbenmansour/terrakube-go/internal/auth.Identity"
Cohesion: 0.11
Nodes (9): staticVerifier, stringPtr(), stringSlice(), staticVerifier, fakeStore, Service, Store, Pat (+1 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.21
Nodes (16): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+8 more)

### Community 56 - "fakeStore"
Cohesion: 0.27
Nodes (17): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+9 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.24
Nodes (10): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+2 more)

### Community 60 - "plan.go"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 61 - "jobs"
Cohesion: 0.14
Nodes (17): if, permissions, runs-on, if, permissions, runs-on, jobs, chart (+9 more)

### Community 62 - "transient"
Cohesion: 0.12
Nodes (16): gitConfig, TestGitSourceDetection(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), transient(), stringValue() (+8 more)

### Community 63 - "sync.Mutex"
Cohesion: 0.07
Nodes (28): cliBuild, cliRelease, constraintTerm, versionCache, versionIndex, assetBuild(), checksum(), compareVersions() (+20 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "failed"
Cohesion: 0.17
Nodes (31): writeJSON(), NewVCSRefresher(), TestVCSRefresherMarksErrorWithoutLeakingSecrets(), TestVCSRefresherRenewsDueToken(), diffPaths(), TestBitbucketDiffPaths(), azureOAuthToken(), bitbucketOAuthToken() (+23 more)

### Community 66 - ".handle"
Cohesion: 0.11
Nodes (11): isTransient(), parseAttempt(), requestLogger(), Extract(), Inject(), exportedSpans(), keys(), serviceName() (+3 more)

### Community 67 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.03
Nodes (22): AccessConnection, AccessEdge, JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, NotificationTriggerConnection, NotificationTriggerEdge (+14 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "authzRequest"
Cohesion: 0.17
Nodes (27): discoveryStub, authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), jobVarsBody() (+19 more)

### Community 70 - "Handler"
Cohesion: 0.06
Nodes (38): Claims, Type, Task 3: `/access-token/v1` permission endpoints, Deps, handler, writeReconciliationUnauthorized(), Authenticate(), TestAuthenticatePrefersTheDevelopmentToken() (+30 more)

### Community 71 - "Job"
Cohesion: 0.04
Nodes (18): jobStub, workspaceStub, policySummary, statusQuerier, isCancelledStatus(), driftSourceJob(), Publisher, publishingStore (+10 more)

### Community 72 - "vcs/comments_test.go"
Cohesion: 0.43
Nodes (6): ReactToPullRequestComment(), TestGitHubCommentReactions(), TestGitLabCommentReactions(), TestProvidersWithoutCommentReactionsDoNothing(), TestUnsupportedCommentReactionIsRefused(), reactionRequest

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "NewService"
Cohesion: 0.09
Nodes (31): ReconciliationService, stubReconciliation, allStepsDoneOK(), Derive(), hasStepStatus(), isTerminalJobStatus(), newMemStore(), outcomePtr() (+23 more)

### Community 75 - "ApplyWorkspaceGrants"
Cohesion: 0.19
Nodes (13): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromAccess(), FlagsFromProjectAccess(), FlagsFromTeam() (+5 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "unknownAttrStub"
Cohesion: 0.07
Nodes (4): actionFilter, unknownAttrStub, parseActionFilter(), TestParseActionFilter()

### Community 78 - "context.Context"
Cohesion: 0.01
Nodes (71): globalVarStub, fakeStore, versionQuerier, createTestProject(), createTestWorkspace(), NewPGStore(), createRawVariable(), createRawVariableWithID() (+63 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "net/url.URL"
Cohesion: 0.18
Nodes (8): rewriteTransport, importerPort(), sameOrigin(), effectivePort(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (17): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+9 more)

### Community 82 - "literal.go"
Cohesion: 0.16
Nodes (15): Literal, TestWriteRunVariablesFileIsSortedPrivateAndReplaced(), writeRunVariablesFile(), Parse(), removeIndentation(), TestParseAcceptsTheHCLForms(), TestParseDecodesEscapes(), TestParseDecodesHeredocs() (+7 more)

### Community 83 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "getJSON"
Cohesion: 0.15
Nodes (7): getJSON(), ownerAndRepo(), bitbucket, Branch, BranchPage, Group, RepositoryPage

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "netguard_test.go"
Cohesion: 0.25
Nodes (7): proxyHTTPClient(), Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly(), Deps

### Community 88 - "newTestExecutor"
Cohesion: 0.12
Nodes (19): newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestWorkspaceLockHoldsTheRun(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds() (+11 more)

### Community 89 - "generated.go"
Cohesion: 0.08
Nodes (6): DirectiveRoot, Document(), TestUpstreamUIDocumentsMatchTheSchema(), NewExecutableSchema(), newExecutionContext(), TestSchemaLoads()

### Community 90 - "Permissions"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 91 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 92 - "Upgrading and version support"
Cohesion: 0.14
Nodes (12): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+4 more)

### Community 93 - "registryStub"
Cohesion: 0.03
Nodes (16): registryStub, buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), emptyRegistryStore(), CreateModuleParams, CreateModuleVersionParams (+8 more)

### Community 94 - "sshAgentStub"
Cohesion: 0.10
Nodes (3): sshAgentStub, refreshStore, Agent

### Community 95 - "newTestService"
Cohesion: 0.14
Nodes (21): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+13 more)

### Community 96 - "Schedule"
Cohesion: 0.16
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 97 - "fakeStore"
Cohesion: 0.08
Nodes (5): runTriggerStub, fakeStore, fakeStore, CreateStepParams, Template

### Community 98 - "proxyTestAPI"
Cohesion: 0.30
Nodes (14): roundTripFunc, proxyRequest(), proxyStubQuerier(), proxyTestAPI(), TestProxyAllowsProjectAccessAndRejectsMissingWorkspace(), TestProxyBlocksSensitiveVariableInURL(), TestProxyBlocksSSRFDestination(), TestProxyDoesNotFollowRedirects() (+6 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.28
Nodes (15): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+7 more)

### Community 100 - "Accepted limits in 1.x"
Cohesion: 0.25
Nodes (7): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Upgrade

### Community 101 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 102 - "ecSigningKey"
Cohesion: 0.29
Nodes (10): signingKey, NewIssuerKeys(), ecSigningKey(), ed25519SigningKey(), newJWKSIssuer(), padded(), rsaSigningKey(), TestIssuerKeysAcceptsEverySupportedAlgorithm() (+2 more)

### Community 103 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 104 - ".importImporterWorkspace"
Cohesion: 0.49
Nodes (4): requireTFCHeaders(), writeImporterJSON(), writeImporterPlain(), writeImporterRateLimit()

### Community 105 - "Cipher"
Cohesion: 0.19
Nodes (22): formatOldKeys(), logReport(), Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS() (+14 more)

### Community 106 - "policyStub"
Cohesion: 0.03
Nodes (29): policyStub, emptyPolicyStore(), policyStatus(), CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, DBTX (+21 more)

### Community 107 - "Handler"
Cohesion: 0.07
Nodes (30): ClaimsFromContext(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue() (+22 more)

### Community 108 - "net/http.Handler"
Cohesion: 0.05
Nodes (46): authorization, proxyHandler, proxyVar, main(), run(), NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams() (+38 more)

### Community 110 - "backup.go"
Cohesion: 0.13
Nodes (24): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect() (+16 more)

### Community 115 - "tfcClient"
Cohesion: 0.20
Nodes (9): importerSensitiveVariable, importerWorkspaceRequest, importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning(), importerStateError(), importerTagError(), importerVariableError() (+1 more)

### Community 117 - "steps"
Cohesion: 0.31
Nodes (11): steps, steps, GH_TOKEN, SSH_KEY, steps, steps, env, id (+3 more)

### Community 118 - "publish"
Cohesion: 0.22
Nodes (9): dockerfile, service, publish, include, if, needs, runs-on, strategy (+1 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Dispatcher"
Cohesion: 0.18
Nodes (12): CreateSteps(), strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace() (+4 more)

### Community 122 - "notificationSendAPI"
Cohesion: 0.13
Nodes (25): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+17 more)

### Community 123 - "Terrakube Compatibility Skill"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "github.com/aminbenmansour/terrakube-go/internal/store.Vc"
Cohesion: 0.11
Nodes (4): vcsStub, stringOrEmpty(), vcsGitUsername(), withGitConfig()

### Community 127 - ".EnqueueJob"
Cohesion: 0.14
Nodes (19): JobQueue, stubJobQueue, EvaluationRequest, EvaluationStore, fakeQueue, JobQueue, DispatchEvaluation(), failEvaluationJob() (+11 more)

### Community 128 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "release.yml"
Cohesion: 0.25
Nodes (7): name, on, push, release, permissions, tags, types

### Community 139 - "Layout"
Cohesion: 0.12
Nodes (10): Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph (+2 more)

### Community 140 - "New"
Cohesion: 0.09
Nodes (35): New(), discardLogger(), logsBody(), mounted(), postLogs(), TestAppendLogsAcceptsAnEmptyRequestAndRejectsMalformedJSON(), TestAppendLogsCapsEachLineAtTheConfiguredBytes(), TestAppendLogsRejectsBodiesOverTheLimit() (+27 more)

### Community 141 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 142 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 143 - "github.com/aminbenmansour/terrakube-go/internal/store.Webhook"
Cohesion: 0.09
Nodes (10): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicOperationCode(), atomicWorkspaceHref(), isAtomicRequest(), vcsConnection(), isWebhookAtomicHref() (+2 more)

### Community 144 - "github.com/aminbenmansour/terrakube-go/internal/jsonapi.Resource"
Cohesion: 0.05
Nodes (62): notificationConfigurationRelationships, policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource() (+54 more)

### Community 146 - "clilogin/handler.go"
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 147 - "newStubStore"
Cohesion: 0.14
Nodes (43): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+35 more)

### Community 150 - "generated.go"
Cohesion: 0.04
Nodes (25): ComplexityRoot, DB, failingDB, NotificationConfigurationResolver, OrganizationResolver, page, ProjectResolver, QueryResolver (+17 more)

### Community 151 - "inspect.go"
Cohesion: 0.21
Nodes (17): zipNames(), InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge() (+9 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 157 - "logSink"
Cohesion: 0.15
Nodes (14): logSink, policyResult, policyViolation, redactor, environmentMap(), TestNilRedactorIsSafe(), applyPolicyExemptions(), finalizePolicyResult() (+6 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.10
Nodes (36): configuredBranch(), jobDestroys(), runBranchRefusal(), shortRef(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse() (+28 more)

### Community 159 - "CliAuthSession"
Cohesion: 0.08
Nodes (14): fakeStore, Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+6 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "environmentValue"
Cohesion: 0.13
Nodes (25): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestCloneConfigurationChecksOutCommit(), TestCloneConfigurationFromLocalRepository(), TestRequireCommitOnBranch(), decodeJWTClaims() (+17 more)

### Community 163 - "Vc"
Cohesion: 0.16
Nodes (7): callbackStub, refreshStub, vcsStub, CreateVCSParams, UpdateVCSParams, UpdateVCSTokenParams, Vc

### Community 166 - "Rotate"
Cohesion: 0.12
Nodes (21): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+13 more)

### Community 168 - "artifacts_bundle_test.go"
Cohesion: 0.10
Nodes (22): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+14 more)

### Community 169 - "TeamToken"
Cohesion: 0.10
Nodes (17): contains(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser() (+9 more)

### Community 170 - "WebhookEvent"
Cohesion: 0.14
Nodes (4): globToRegex(), matchPaths(), pathRegex(), WebhookEvent

### Community 171 - "NewLayout"
Cohesion: 0.04
Nodes (108): main(), run(), main(), run(), main(), run(), main(), run() (+100 more)

### Community 172 - ".registryOrganization"
Cohesion: 0.23
Nodes (4): providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), stringValue()

### Community 174 - "Federated"
Cohesion: 0.24
Nodes (4): fakeStore, CreateFederatedParams, Federated, UpdateFederatedParams

### Community 175 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.14
Nodes (13): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), pgtypeTime(), Store, Sweeper (+5 more)

### Community 176 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 177 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 178 - "webhook/providers.go"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 179 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 180 - "Terrakube Go (Project README)"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 181 - "io.Reader"
Cohesion: 0.05
Nodes (18): cleanupReadCloser, importerStubStorage, recordingMover, failingBackend, failingKeyBackend, memoryBackend, newImporterStubStorage(), cleanKey() (+10 more)

### Community 182 - "jsonapi.RequestData"
Cohesion: 0.25
Nodes (9): DecodeAttributes(), RelationshipIdentifiers(), RelationshipList(), identifierStringAttribute(), validateTagBindings(), workspaceTagBindings(), RequestRelationship, ResourceIdentifier (+1 more)

### Community 183 - "webhookWriteStub"
Cohesion: 0.16
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 185 - "notification_outbox"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "newService"
Cohesion: 0.21
Nodes (14): New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 190 - "newImporterTestServer"
Cohesion: 0.21
Nodes (23): newImporterHandler(), doImporterRequest(), newImporterStubStore(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates(), TestImporterForbiddenMessages(), TestImporterImportNoStateAndNoCollections() (+15 more)

### Community 191 - "doJSON"
Cohesion: 0.38
Nodes (3): isDigits(), doJSON(), gitlab

### Community 192 - "FederatedClaim"
Cohesion: 0.18
Nodes (5): federatedStub, Store, CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 195 - "dispatcherWith"
Cohesion: 0.31
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+2 more)

### Community 197 - "importerHandler"
Cohesion: 0.22
Nodes (6): importerHandler, normalizeStateText(), importerBlockedIP(), DisallowedDestination(), blockedAddress(), TestBlockedAddressRanges()

### Community 198 - "azure"
Cohesion: 0.16
Nodes (9): azureBranch(), azureEventTypes(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), bitbucketEvents(), azure, azureRepo (+1 more)

### Community 199 - ".resolveImportCommands"
Cohesion: 0.16
Nodes (9): TestSanitizeGitURL(), mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey(), confinedDir(), derefString(), policyLibDir(), TestConfinedDir(), scriptSource() (+1 more)

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 203 - "rsql/rsql.go"
Cohesion: 0.18
Nodes (7): Parse(), dump(), TestParse(), TestParseRejects(), And, Or, parser

### Community 204 - "Review Focus"
Cohesion: 0.18
Nodes (12): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+4 more)

### Community 205 - "bashToolsPath"
Cohesion: 0.38
Nodes (7): bashToolsPath(), groovyClasspath(), sourceDirectories(), sourceFiles(), TestBashToolsPathAddsScriptsAndToolsTree(), TestGroovyClasspathAddsEverySourceDirectory(), uniqueStrings()

### Community 206 - "Service"
Cohesion: 0.31
Nodes (5): Service, audiences(), authorized(), claimsMatch(), claimValueMatches()

### Community 208 - "New"
Cohesion: 0.09
Nodes (23): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+15 more)

### Community 209 - "fakeQueue"
Cohesion: 0.33
Nodes (4): fakeQueue, publishedBatch, Queue, StreamEntry

### Community 210 - "Dispatcher"
Cohesion: 0.11
Nodes (12): channelLabel(), networkCause(), parseRetryAfter(), NewDispatcher(), strPtr(), blockedDelivery(), Configuration, DeliveryError (+4 more)

### Community 214 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 216 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 217 - "newDispatcher"
Cohesion: 0.33
Nodes (8): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling()

### Community 218 - "Dex"
Cohesion: 0.11
Nodes (8): DexValidator, IssuerKeys, Dex, Exchanger, fakeDex, contains(), stringSlice(), SetCliAuthSessionIdentityParams

### Community 219 - "Dispatcher"
Cohesion: 0.14
Nodes (4): Dispatcher, fakeStore, Store, SetWorkspaceLastJobParams

### Community 220 - "VCSRefresher"
Cohesion: 0.16
Nodes (6): VCSRefresher, Locker, fakeLocker, JobLocker, recordingLocker, oauthCallbackURL()

### Community 221 - "templateTestAPI"
Cohesion: 0.67
Nodes (4): newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI(), TestTemplateRejectsUnknownAttributes()

### Community 222 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 223 - "Attr"
Cohesion: 0.43
Nodes (5): exists(), likePattern(), relate(), Attr, Kind

### Community 230 - "backendconfig.go"
Cohesion: 0.43
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 235 - "net/http.Header"
Cohesion: 0.22
Nodes (6): atomicErrorWriter, atomicErrorDetails(), newAtomicErrorWriter(), writeAtomicFailure(), githubHeaders(), headerValue()

### Community 241 - "New"
Cohesion: 0.10
Nodes (28): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), runQuery() (+20 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.07
Nodes (34): Deps, policyEvalFixture, replay, shutdownTelemetryWith(), startScheduler(), waitFor(), watchLease(), Deps (+26 more)

### Community 243 - "History"
Cohesion: 0.11
Nodes (6): artifactStore, historyStub, CreateHistoryParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 252 - "resolver"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 253 - "jobstatus.Event"
Cohesion: 0.24
Nodes (4): busEvents, StatusEvents, fakeEvents, Bus

### Community 255 - "collectionStub"
Cohesion: 0.04
Nodes (7): collectionStub, migrateStub, missingOrganizationStub, Collection, Item, MigrateWorkspaceParams, Reference

### Community 256 - "vcs/status_test.go"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 258 - "Kubernetes"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 265 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 269 - "doJSON"
Cohesion: 0.10
Nodes (9): nextLink(), splitGitHubRepository(), retryableCommitStatus(), githubOwnerAndRepo(), github, githubApp, provider, PullRequestInfo (+1 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "crypto/rsa.PrivateKey"
Cohesion: 0.09
Nodes (31): jwksServer, dexFixture, oidcServer, callbackAPI(), callbackServer(), TestVCSOAuthCallbackFallsBackToVCSIDAndStoresGitLabRefresh(), TestVCSOAuthCallbackGitHubRedirectsAndStoresToken(), TestVCSOAuthCallbackMissingCode() (+23 more)

### Community 274 - "name"
Cohesion: 0.19
Nodes (16): steps, runs-on, steps, runs-on, steps, image-scan, integration, secret-scan (+8 more)

### Community 276 - "load-test.sh"
Cohesion: 0.25
Nodes (5): GQL, LC_ALL, ORG_ID, ORG_NAME, load-test.sh script

### Community 277 - "with"
Cohesion: 0.12
Nodes (17): with, bun-version, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref (+9 more)

### Community 278 - "steps"
Cohesion: 0.18
Nodes (14): steps, SSH_KEY, TERRAKUBE_ACCEPTANCE_BINARY, TERRAKUBE_E2E_UI_DIR, UPSTREAM_SHA, UPSTREAM_TAG, ui-e2e, steps (+6 more)

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 293 - "postgres"
Cohesion: 0.13
Nodes (16): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, runs-on, services, services, executor-e2e, env (+8 more)

### Community 296 - "env"
Cohesion: 0.67
Nodes (4): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env

### Community 300 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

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
Cohesion: 0.20
Nodes (10): env, TERRAKUBE_CORS_ORIGINS, TERRAKUBE_ENV, TERRAKUBE_HOSTNAME, TERRAKUBE_IMPORTER_ALLOWED_URL, TERRAKUBE_LOG_LEVEL, TERRAKUBE_MODULE_REFRESH_INTERVAL, TERRAKUBE_OTLP_ENDPOINT (+2 more)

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

### Community 348 - ".GetWorkspace"
Cohesion: 0.14
Nodes (7): AccessTokenStore, testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), Store, stubStore, Sweeper

### Community 352 - ".RefreshAll"
Cohesion: 0.08
Nodes (32): gitEnv(), redactURL(), setEnv(), shellQuote(), sshGitEnv(), gitEnvValue(), stringPtr(), testLogger() (+24 more)

### Community 357 - "workloadidentity_test.go"
Cohesion: 0.09
Nodes (43): decodeJWKPart(), ecCurve(), jwkKey(), rsaPublicKey(), awsSessionTags(), extractVaultToken(), loadPrivateKey(), loadPublicKey() (+35 more)

### Community 361 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 373 - "0045_github_app_token.sql"
Cohesion: 0.83
Nodes (3): github_app_token, index_app_id_installation_id, index_app_id_owner

### Community 383 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.07
Nodes (32): Executor, preparedWorkspace, toolsPaths, applyRefusal(), destroyRefusal(), captureSteps(), jobAddressArguments(), TestJobAddressArguments() (+24 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 815 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **84 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `context.Context` to `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `New`, `stubStore`, `NewCipher`, `crypto/rsa.PrivateKey`, `fakeQuerier`, `tagStub`, `github.com/aminbenmansour/terrakube-go/internal/store.Job`, `go_pkg_context`, `Team`, `CliAuthSession`, `Vc`, `Action`, `Ssh`, `TeamToken`, `WebhookEvent`, `newRegistryStub`, `importerStubStore`, `tfe_test.go`, `Federated`, `metricsSource`, `testing.T`, `github.com/aminbenmansour/terrakube-go/internal/auth.Identity`, `Address`, `encryptedStore`, `FederatedClaim`, `failed`, `Handler`, `Job`, `Review Focus`, `Dispatcher`, `NewContext`, `newTestExecutor`, `Dex`, `Dispatcher`, `VCSRefresher`, `registryStub`, `sshAgentStub`, `Schedule`, `policyNotifyStore`, `proxyTestAPI`, `fakeStore`, `policyStub`, `net/http.Handler`, `New`, `log/slog.Logger`, `History`, `Dispatcher`, `notificationSendAPI`, `github.com/aminbenmansour/terrakube-go/internal/store.Vc`, `collectionStub`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.06666666666666667 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `NewLayout` to `testing.T`, `go_pkg_context`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `executionContext` be split into smaller, more focused modules?**
  _Cohesion score 0.02468847352024922 - nodes in this community are weakly interconnected._
- **Why does `Upgrade` connect `NewLayout` to `Kubernetes`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `Load` be split into smaller, more focused modules?**
  _Cohesion score 0.1330049261083744 - nodes in this community are weakly interconnected._