# Graph Report - terrakube-workload  (2026-12-19)

## Corpus Check
- 840 files · ~521,943 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 25 file(s) not represented in the graph (top: .graphql 10, (none) 8, .example 1)

## Summary
- 8068 nodes · 39506 edges · 325 communities (222 shown, 103 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5874 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `42b2cfb1`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.Request
- .Query
- TFE API /remote/tfe/v2/
- Load
- tagStub
- 0001_core.sql
- net/http.ResponseWriter
- stubQuerier
- clilogin/handler_test.go
- newFixture
- .accept
- executionContext
- context.Context
- webhook/providers.go
- jobs
- net/http/httptest.ResponseRecorder
- NewCipher
- WriteError
- Flags
- New
- go
- fakeQuerier
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- upstreamCapture
- time.Duration
- time.Time
- dev-services.sh
- api
- environment
- postgres
- go_pkg_context
- store.Team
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
- Job
- tfe_test.go
- hcl.go
- retention/retention_test.go
- vcs.Connection
- github.com/aminbenmansour/terrakube-go
- BuildPayload
- testing.T
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- executor-e2e.sh
- releases_test.go
- addDestination
- Handler
- package.json
- Contributing Guide
- plan.go
- jobs
- Dispatcher
- .installVersion
- dex-config.yaml
- github.com/aminbenmansour/terrakube-go/internal/store.Step
- github.com/99designs/gqlgen/graphql.Marshaler
- models
- authzRequest
- stubStore
- Handler
- sync.Mutex
- renderChangesTable
- .runApply
- ApplyWorkspaceGrants
- organization
- Queries
- graphql/models.go
- .fetch
- auth.Identity
- literal.go
- generated.go
- REST contract, captured from upstream
- getJSON
- pat.py
- dispatcherWith
- newTestExecutor
- Permissions
- Threat model
- Upgrading and version support
- registryStub
- grantsAPI
- newTestService
- NewPublicRegistry
- fakeStore
- tarGzEntries
- deliver_test.go
- Accepted limits in 1.x
- ui.go
- ecSigningKey
- Secret encryption at rest — design
- .importImporterWorkspace
- policyStub
- ._Organization
- net/http.Handler
- ui-rest-inventory.sh
- Import
- fake-terraform.sh
- process_other.go
- tfcClient
- .updateWorkspaceRelationship
- steps
- publish
- ui-smoke.sh
- Metrics
- failingRow
- notificationSendAPI
- Terrakube Compatibility Skill
- capture.sh
- 0008_action.sql
- ListSpec
- .EnqueueJob
- NewShared
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- release.yml
- store.Organization
- inspect.go
- with
- Review Focus
- github.com/aminbenmansour/terrakube-go/internal/store.Webhook
- github.com/aminbenmansour/terrakube-go/internal/jsonapi.Resource
- fakeQueue
- New
- newStubStore
- fakeAccessTokenStore
- loadPage
- Cipher
- 0005_graphql_entities.sql
- Security policy
- 0029_provider_module.sql
- vcs
- Repository
- store.Querier
- jobflow_test.go
- CliAuthSession
- 0030_policy.sql
- failed
- Dispatcher
- store.Action
- store.Job
- ._Project
- packagePlanArtifacts
- store.TeamToken
- telemetry.go
- NewLayout
- transientError
- public_registry_test.go
- .CreateRepoWebhookDelivery
- cron_test.go
- store.Schedule
- vcsTestAPI
- Terrakube Go (Project README)
- io.Reader
- ResourceIdentifier
- webhookWriteStub
- templateTestAPI
- notification_outbox
- address
- newImporterTestServer
- .streamStepLog
- federatedStub
- RSQL filters in SQL — design
- importer_client.go
- store.PolicySet
- reader
- azure
- 0009_collection.sql
- Parse
- .QueryRow
- .runScriptList
- .GetProject
- newService
- applyChangesFromLog
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- listQuery
- parseHCLItems
- notification/payload.go
- latestVersion
- store.PolicyOverride
- NewContext
- importerHandler
- PolicyEvaluation
- store.Address
- store.Module
- rsql/rsql.go
- .listVCSRepositories
- store.ModuleVersion
- go_pkg_unicode
- .liveEvents
- parseContextPatch
- ui_test.go
- relationshipRows
- net/http.Header
- store.WebhookEvent
- jobContextResponse
- .appendLogs
- JSON:API 1.0 Conventions
- netguard_test.go
- New
- log/slog.Logger
- reliabilityStore
- workspace_run_trigger
- runBranchRefusal
- parseActionFilter
- webhook
- resolver
- jobstatus.Event
- collectionStub
- vcs/status_test.go
- Kubernetes
- IssuerKeys
- provider-acceptance.sh
- Dex
- provider-acceptance
- githubApp
- 0016_cli_auth_session.sql
- 0031_federated.sql
- crypto/rsa.PrivateKey
- name
- load-test.sh
- with
- steps
- Dispatcher
- Locker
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
- .Sweep
- Refresher
- workloadidentity_test.go
- backup.sh
- restore.sh
- minio
- 0045_github_app_token.sql
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Queries` - 377 edges
3. `API` - 359 edges
4. `New()` - 211 edges
5. `stubQuerier` - 205 edges
6. `WriteError()` - 205 edges
7. `param()` - 118 edges
8. `ParseFieldsets()` - 111 edges
9. `Executor` - 102 edges
10. `WriteResource()` - 88 edges

## Surprising Connections (you probably didn't know these)
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 4: `rotatekeys` command` --references--> `Load()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-key-rotation.md → internal/config/config.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go
- `RBAC: permission resolution and `/access-token/v1` Implementation Plan` --references--> `Flags`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (325 total, 103 thin omitted)

### Community 0 - "net/http.Request"
Cohesion: 0.05
Nodes (41): BlockingReason(), configurationVersionResource(), organizationPermissions(), organizationResource(), derefString(), policyCheckResource(), policyOverrideResource(), parseWorkspaceQuery() (+33 more)

### Community 1 - ".Query"
Cohesion: 0.04
Nodes (18): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+10 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - "Load"
Cohesion: 0.10
Nodes (31): Config, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, Task 1: Keyring configuration (+23 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (9): API, New(), param(), parseList(), unknownCollection(), withAuthorization(), federatedNotBlank(), ParseFieldsets() (+1 more)

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.05
Nodes (67): DecodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+59 more)

### Community 10 - ".accept"
Cohesion: 0.09
Nodes (38): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID() (+30 more)

### Community 12 - "context.Context"
Cohesion: 0.01
Nodes (21): actionFilter, importerStubStore, nestedStub, sshAgentStub, stubLists, stubQuerier, templateStub, unknownAttrStub (+13 more)

### Community 13 - "webhook/providers.go"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 14 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (72): atomicFailureContainer, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts() (+64 more)

### Community 16 - "NewCipher"
Cohesion: 0.04
Nodes (81): connect(), main(), run(), main(), run(), main(), run(), formatOldKeys() (+73 more)

### Community 17 - "WriteError"
Cohesion: 0.05
Nodes (88): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+80 more)

### Community 18 - "Flags"
Cohesion: 0.23
Nodes (24): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+16 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (68): pageMeta, newTestAPI(), TestCreateOrganizationRequiresName(), TestGetOrganizationNotFound(), TestListOrganizationsJSONAPI(), TestMalformedIDIsBadRequest(), TestMountPrefixDoesNotConfuseTheIDCheck(), TestOversizedBodyIsRefused() (+60 more)

### Community 20 - "go"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "fakeQuerier"
Cohesion: 0.05
Nodes (5): globalVarStub, policyNotifyStore, vcsStub, encryptedStore, fakeQuerier

### Community 22 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.11
Nodes (16): EvaluationRequest, EvaluationStore, captureJobs(), DispatchEvaluation(), failEvaluationJob(), strptr(), applyJobVariables(), jobRunVariables() (+8 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "time.Duration"
Cohesion: 0.07
Nodes (12): waitFor(), blockingLogPublisher, captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), defaultRetryDelay() (+4 more)

### Community 25 - "time.Time"
Cohesion: 0.13
Nodes (16): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+8 more)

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
Nodes (60): agentAttrs, atomicErrorContainer, atomicErrorItem, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest (+52 more)

### Community 31 - "store.Team"
Cohesion: 0.17
Nodes (4): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore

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

### Community 45 - "Job"
Cohesion: 0.06
Nodes (3): GetJobByWorkspaceAndTriggerParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams

### Community 46 - "tfe_test.go"
Cohesion: 0.06
Nodes (71): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+63 more)

### Community 47 - "hcl.go"
Cohesion: 0.17
Nodes (18): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+10 more)

### Community 48 - "retention/retention_test.go"
Cohesion: 0.27
Nodes (7): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper, sweepStorage

### Community 49 - "vcs.Connection"
Cohesion: 0.08
Nodes (54): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+46 more)

### Community 51 - "BuildPayload"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (198): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+190 more)

### Community 53 - "github.com/aminbenmansour/terrakube-go/internal/auth.Identity"
Cohesion: 0.09
Nodes (9): staticVerifier, stringPtr(), stringSlice(), newFakeStore(), staticVerifier, fakeStore, Service, Store (+1 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.20
Nodes (17): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+9 more)

### Community 56 - "addDestination"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 57 - "Handler"
Cohesion: 0.14
Nodes (15): Claims, Type, Classify(), TestClassify(), TestEffectiveStepIDFromJTI(), claimsFromContext(), isExternalUser(), withClaims() (+7 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.24
Nodes (10): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+2 more)

### Community 60 - "plan.go"
Cohesion: 0.20
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 61 - "jobs"
Cohesion: 0.14
Nodes (17): if, permissions, runs-on, if, permissions, runs-on, jobs, chart (+9 more)

### Community 62 - "Dispatcher"
Cohesion: 0.09
Nodes (15): connectionFor(), formatApply(), formatPlan(), jobURL(), policyStatus(), statusIcon(), strValue(), summary() (+7 more)

### Community 63 - ".installVersion"
Cohesion: 0.11
Nodes (23): cliBuild, cliRelease, constraintTerm, assetBuild(), checksum(), compareVersions(), constraintTerms(), download() (+15 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "github.com/aminbenmansour/terrakube-go/internal/store.Step"
Cohesion: 0.07
Nodes (4): captureSteps(), stepStore, dispatcherStore, fakeStore

### Community 67 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.03
Nodes (17): AccessConnection, AccessEdge, JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, NotificationTriggerConnection, NotificationTriggerEdge (+9 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "authzRequest"
Cohesion: 0.17
Nodes (27): discoveryStub, authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), jobVarsBody() (+19 more)

### Community 71 - "Handler"
Cohesion: 0.21
Nodes (6): ClaimsFromContext(), internalMayRead(), TestInternalMayRead(), sanitizeContextDocument(), sanitizeContextNode(), Handler

### Community 72 - "sync.Mutex"
Cohesion: 0.10
Nodes (7): cancelRunStore, versionCache, versionIndex, contextLock(), mutableQuerier, terminalRaceQuerier, commentServer

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - ".runApply"
Cohesion: 0.13
Nodes (18): redactor, jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), TestLogSinkSplitsLinesAndKeepsTail(), TestLogSinkBatchesOneWriteIntoOneEntry(), TestLogSinkDoesNotHoldTheLockWhilePublishing(), TestLogSinkRedactsSecrets() (+10 more)

### Community 75 - "ApplyWorkspaceGrants"
Cohesion: 0.25
Nodes (8): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, fakeWorkspaceStore, WorkspaceStore

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 78 - "Queries"
Cohesion: 0.02
Nodes (8): createTestProject(), MigrateWorkspaceProjectParams, Queries, SetJobApprovalTeamParams, SetJobPlanArtifactsParams, UpdateJobOutputParams, UpdateRepoWebhookDeliveryStatusParams, UpdateWorkspacePolicyComplianceParams

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - ".fetch"
Cohesion: 0.15
Nodes (11): nestedDocument, importerPort(), sameOrigin(), effectivePort(), originMatches(), effectivePort(), marshalReleases(), nextPageURL() (+3 more)

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (16): groupVerifier, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, fakeVerifier, fakeIssuer, TokenIssuer (+8 more)

### Community 82 - "literal.go"
Cohesion: 0.16
Nodes (15): Literal, TestWriteRunVariablesFileIsSortedPrivateAndReplaced(), writeRunVariablesFile(), Parse(), removeIndentation(), TestParseAcceptsTheHCLForms(), TestParseDecodesEscapes(), TestParseDecodesHeredocs() (+7 more)

### Community 83 - "generated.go"
Cohesion: 0.03
Nodes (27): ComplexityRoot, DirectiveRoot, NotificationConfigurationResolver, OrganizationResolver, page, ProjectConnection, ProjectEdge, ProjectResolver (+19 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "getJSON"
Cohesion: 0.15
Nodes (7): getJSON(), ownerAndRepo(), bitbucket, Branch, BranchPage, Group, RepositoryPage

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "dispatcherWith"
Cohesion: 0.31
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+2 more)

### Community 88 - "newTestExecutor"
Cohesion: 0.13
Nodes (18): newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestWorkspaceLockHoldsTheRun(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds() (+10 more)

### Community 90 - "Permissions"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 91 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 92 - "Upgrading and version support"
Cohesion: 0.14
Nodes (12): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+4 more)

### Community 94 - "grantsAPI"
Cohesion: 0.18
Nodes (17): doGrant(), grantsAPI(), TestGrantsRejectUnknownAttributes(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults() (+9 more)

### Community 95 - "newTestService"
Cohesion: 0.13
Nodes (22): AuthorizeRequest, fakeStore, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+14 more)

### Community 97 - "fakeStore"
Cohesion: 0.13
Nodes (3): fakeStore, Store, ListPolicySetsForWorkspaceParams

### Community 98 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.18
Nodes (18): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+10 more)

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

### Community 106 - "policyStub"
Cohesion: 0.04
Nodes (11): policyStub, emptyPolicyStore(), CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, UpdatePolicyAttachmentParams (+3 more)

### Community 108 - "net/http.Handler"
Cohesion: 0.05
Nodes (46): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, handler, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams() (+38 more)

### Community 110 - "Import"
Cohesion: 0.10
Nodes (33): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+25 more)

### Community 114 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 117 - "steps"
Cohesion: 0.31
Nodes (11): steps, steps, GH_TOKEN, SSH_KEY, steps, steps, env, id (+3 more)

### Community 118 - "publish"
Cohesion: 0.22
Nodes (9): dockerfile, service, publish, include, if, needs, runs-on, strategy (+1 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Metrics"
Cohesion: 0.10
Nodes (7): metricsSource, Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource

### Community 122 - "notificationSendAPI"
Cohesion: 0.13
Nodes (25): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+17 more)

### Community 123 - "Terrakube Compatibility Skill"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "ListSpec"
Cohesion: 0.27
Nodes (6): exists(), likePattern(), relate(), Attr, Kind, ListSpec

### Community 127 - ".EnqueueJob"
Cohesion: 0.15
Nodes (16): JobQueue, stubJobQueue, fakeQueue, JobQueue, AgentJobsStream(), TestEnqueueJobForAnAgentUsesItsStream(), fakeQueue, JobQueue (+8 more)

### Community 128 - "NewShared"
Cohesion: 0.23
Nodes (13): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+5 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "release.yml"
Cohesion: 0.25
Nodes (7): name, on, push, release, permissions, tags, types

### Community 139 - "store.Organization"
Cohesion: 0.18
Nodes (5): missingOrganizationStub, providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), stringValue()

### Community 140 - "inspect.go"
Cohesion: 0.21
Nodes (17): zipNames(), InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge() (+9 more)

### Community 141 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 142 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 143 - "github.com/aminbenmansour/terrakube-go/internal/store.Webhook"
Cohesion: 0.09
Nodes (9): atomicOperation, webhookSyncRef, atomicOperationCode(), atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), webhookResource() (+1 more)

### Community 144 - "github.com/aminbenmansour/terrakube-go/internal/jsonapi.Resource"
Cohesion: 0.06
Nodes (56): notificationConfigurationRelationships, policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource() (+48 more)

### Community 145 - "fakeQueue"
Cohesion: 0.33
Nodes (4): fakeQueue, publishedBatch, Queue, StreamEntry

### Community 146 - "New"
Cohesion: 0.24
Nodes (7): Deps, ConsentPage(), ErrorPage(), New(), writeHTML(), writeJSON(), TestConsentPageEscapesAndShowsLimits()

### Community 147 - "newStubStore"
Cohesion: 0.14
Nodes (42): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+34 more)

### Community 149 - "fakeAccessTokenStore"
Cohesion: 0.31
Nodes (3): fakeAccessTokenStore, contains(), contains()

### Community 150 - "loadPage"
Cohesion: 0.16
Nodes (7): collectionSpec, DB, failingDB, listArgs, afterString(), loadPage(), parsePage()

### Community 151 - "Cipher"
Cohesion: 0.05
Nodes (58): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+50 more)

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

### Community 157 - "store.Querier"
Cohesion: 0.03
Nodes (3): fakeStore, CreateSteps(), PinJobResolvedVersionParams

### Community 158 - "jobflow_test.go"
Cohesion: 0.08
Nodes (44): jobDestroys(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse(), ParseCommands(), Seed(), TemplateDestroys() (+36 more)

### Community 159 - "CliAuthSession"
Cohesion: 0.08
Nodes (13): Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value(), randomToken() (+5 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "failed"
Cohesion: 0.21
Nodes (10): diffPaths(), TestBitbucketDiffPaths(), isDigits(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), doJSON(), failed(), providerError() (+2 more)

### Community 166 - "store.Job"
Cohesion: 0.06
Nodes (23): AccessTokenStore, jobStub, logSink, policyResult, policySummary, policyViolation, statusQuerier, isCancelledStatus() (+15 more)

### Community 168 - "packagePlanArtifacts"
Cohesion: 0.10
Nodes (22): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+14 more)

### Community 169 - "store.TeamToken"
Cohesion: 0.08
Nodes (15): contains(), New(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken() (+7 more)

### Community 170 - "telemetry.go"
Cohesion: 0.11
Nodes (13): requestLogger(), collectorURL(), Extract(), Setup(), SpanID(), exportedSpans(), keys(), serviceName() (+5 more)

### Community 171 - "NewLayout"
Cohesion: 0.05
Nodes (82): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive(), TestCloneConfigurationChecksOutCommit() (+74 more)

### Community 174 - "public_registry_test.go"
Cohesion: 0.52
Nodes (6): registryRequest(), TestPublicRegistryMapsUpstreamOutageToBadGateway(), TestPublicRegistryPassesThroughProviderCalls(), TestPublicRegistryRequiresAuthentication(), TestPublicRegistrySearchModulesPassesThrough(), TestPublicRegistrySearchTransformsProviders()

### Community 176 - "cron_test.go"
Cohesion: 0.24
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 177 - "store.Schedule"
Cohesion: 0.08
Nodes (25): runTriggerStub, scheduleStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit() (+17 more)

### Community 179 - "vcsTestAPI"
Cohesion: 0.60
Nodes (5): newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 180 - "Terrakube Go (Project README)"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 181 - "io.Reader"
Cohesion: 0.04
Nodes (22): cleanupReadCloser, importerStubStorage, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend (+14 more)

### Community 182 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 183 - "webhookWriteStub"
Cohesion: 0.16
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 184 - "templateTestAPI"
Cohesion: 0.67
Nodes (4): newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI(), TestTemplateRejectsUnknownAttributes()

### Community 185 - "notification_outbox"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 190 - "newImporterTestServer"
Cohesion: 0.18
Nodes (23): roundTripFunc, newImporterHandler(), doImporterRequest(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates(), TestImporterForbiddenMessages(), TestImporterImportNoStateAndNoCollections() (+15 more)

### Community 191 - ".streamStepLog"
Cohesion: 0.15
Nodes (14): compareStreamIDs(), isTerminal(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey(), TestCompareStreamIDs() (+6 more)

### Community 192 - "federatedStub"
Cohesion: 0.06
Nodes (22): federatedStub, fakeStore, Service, Store, audiences(), authorized(), claimsMatch(), claimValueMatches() (+14 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 195 - "store.PolicySet"
Cohesion: 0.15
Nodes (6): mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey(), confinedDir(), derefString(), policyLibDir(), TestConfinedDir()

### Community 198 - "azure"
Cohesion: 0.19
Nodes (9): azureBranch(), azureEventTypes(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), bitbucketEvents(), azure, azureRepo (+1 more)

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 203 - "Parse"
Cohesion: 0.35
Nodes (5): Parse(), dump(), TestParse(), TestParseRejects(), parser

### Community 204 - ".QueryRow"
Cohesion: 0.02
Nodes (5): CreateRepoWebhookParams, GetArchiveRow, GetHistoryBeforeParams, RunTriggerEvent, UpdateRepoWebhookRemoteHookParams

### Community 205 - ".runScriptList"
Cohesion: 0.12
Nodes (17): preparedWorkspace, toolsPaths, TestSanitizeGitURL(), baseEnvironment(), mergeEnvironment(), scriptBranch(), scriptSource(), bashToolsPath() (+9 more)

### Community 208 - "newService"
Cohesion: 0.23
Nodes (13): New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership(), TestInstanceOwnerCanRevokeAnyToken() (+5 more)

### Community 209 - "applyChangesFromLog"
Cohesion: 0.27
Nodes (13): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+5 more)

### Community 210 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.06
Nodes (16): channelLabel(), networkCause(), parseRetryAfter(), NewDispatcher(), strPtr(), Configuration, DeliveryMetrics, deliveryRecorder (+8 more)

### Community 211 - "listQuery"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 215 - "notification/payload.go"
Cohesion: 0.38
Nodes (10): buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank(), slackStatusColor() (+2 more)

### Community 216 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 218 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 220 - "importerHandler"
Cohesion: 0.20
Nodes (10): importerHandler, importerSensitiveVariable, importerWorkspaceRequest, importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning(), importerStateError(), importerTagError() (+2 more)

### Community 221 - "PolicyEvaluation"
Cohesion: 0.31
Nodes (4): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetPolicyEvaluationStatusParams, UpsertPolicyEvaluationParams

### Community 226 - ".listVCSRepositories"
Cohesion: 0.42
Nodes (3): discoveryPage(), vcsConnection(), writeRawJSON()

### Community 227 - "store.ModuleVersion"
Cohesion: 0.22
Nodes (5): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), UpdateModuleVersionParams

### Community 230 - "go_pkg_unicode"
Cohesion: 0.43
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 231 - ".liveEvents"
Cohesion: 0.38
Nodes (4): applyStepStatus(), writeEndEvent(), writeLiveEvent(), liveEvent

### Community 232 - "parseContextPatch"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 233 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 235 - "net/http.Header"
Cohesion: 0.22
Nodes (6): atomicErrorWriter, atomicErrorDetails(), newAtomicErrorWriter(), writeAtomicFailure(), githubHeaders(), headerValue()

### Community 236 - "store.WebhookEvent"
Cohesion: 0.33
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 237 - "jobContextResponse"
Cohesion: 0.33
Nodes (6): cachedOutputs, jobContextResponse, noChangePlan, policyEvaluationContext, structuredOutputStatus, terraformOutput

### Community 238 - ".appendLogs"
Cohesion: 0.50
Nodes (3): capLine(), writeOK(), handler

### Community 240 - "netguard_test.go"
Cohesion: 0.18
Nodes (9): normalizeStateText(), importerBlockedIP(), Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly(), blockedAddress() (+1 more)

### Community 241 - "New"
Cohesion: 0.09
Nodes (28): runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema(), runQuery(), TestAuthenticationIsRequiredWhenConfigured() (+20 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.10
Nodes (26): Deps, PATService, policyEvalFixture, replay, TeamTokenService, Validator, shutdownTelemetryWith(), startScheduler() (+18 more)

### Community 243 - "reliabilityStore"
Cohesion: 0.07
Nodes (8): historyStub, artifactStore, historyStub, reliabilityStore, isCancelledStatus(), TestHandleGivesUpAfterMaxAttempts(), GetHistoryByJobReferenceParams, stubStore

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 245 - "runBranchRefusal"
Cohesion: 1.00
Nodes (3): configuredBranch(), runBranchRefusal(), shortRef()

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 252 - "resolver"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 253 - "jobstatus.Event"
Cohesion: 0.22
Nodes (4): busEvents, StatusEvents, fakeEvents, Bus

### Community 256 - "vcs/status_test.go"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 258 - "Kubernetes"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 260 - "IssuerKeys"
Cohesion: 0.16
Nodes (8): DexValidator, IssuerKeys, contains(), stringSlice(), decodeJWKPart(), ecCurve(), jwkKey(), rsaPublicKey()

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 264 - "Dex"
Cohesion: 0.16
Nodes (4): Dex, Exchanger, fakeDex, SetCliAuthSessionIdentityParams

### Community 265 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 269 - "githubApp"
Cohesion: 0.09
Nodes (9): nextLink(), splitGitHubRepository(), retryableCommitStatus(), githubOwnerAndRepo(), github, githubApp, provider, PullRequestInfo (+1 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "crypto/rsa.PrivateKey"
Cohesion: 0.13
Nodes (21): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+13 more)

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

### Community 282 - "Locker"
Cohesion: 0.22
Nodes (4): Locker, fakeLocker, JobLocker, recordingLocker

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

### Community 348 - ".Sweep"
Cohesion: 0.23
Nodes (6): testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), Store, stubStore, Sweeper

### Community 352 - "Refresher"
Cohesion: 0.11
Nodes (24): gitEnv(), redactURL(), setEnv(), shellQuote(), sshGitEnv(), stringOrEmpty(), gitEnvValue(), stringPtr() (+16 more)

### Community 357 - "workloadidentity_test.go"
Cohesion: 0.11
Nodes (39): awsSessionTags(), extractVaultToken(), loadPrivateKey(), loadPublicKey(), New(), pemOrRawDER(), sanitizeTag(), contains() (+31 more)

### Community 361 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 373 - "0045_github_app_token.sql"
Cohesion: 0.83
Nodes (3): github_app_token, index_app_id_installation_id, index_app_id_owner

### Community 383 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.05
Nodes (42): Executor, gitConfig, applyRefusal(), destroyRefusal(), TestGitSourceDetection(), branchTip(), configuredBranchName(), isWebhookVia() (+34 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 841 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **103 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `TestUpgradeFromV050()` connect `NewCipher` to `testing.T`, `go_pkg_context`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.Request` be split into smaller, more focused modules?**
  _Cohesion score 0.05455063381284717 - nodes in this community are weakly interconnected._
- **Why does `Upgrade` connect `NewCipher` to `Kubernetes`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `.Query` be split into smaller, more focused modules?**
  _Cohesion score 0.03561076604554866 - nodes in this community are weakly interconnected._
- **Why does `Kubernetes` connect `Kubernetes` to `NewCipher`, `Upgrading and version support`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `Load` be split into smaller, more focused modules?**
  _Cohesion score 0.10252100840336134 - nodes in this community are weakly interconnected._