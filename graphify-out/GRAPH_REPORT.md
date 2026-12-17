# Graph Report - terrakube-notif  (2026-12-18)

## Corpus Check
- 828 files · ~497,518 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 25 file(s) not represented in the graph (top: .graphql 10, (none) 8, .example 1)

## Summary
- 7788 nodes · 38011 edges · 296 communities (206 shown, 90 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5715 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `d1e18dc0`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- API
- WriteError
- TFE API /remote/tfe/v2/
- .Query
- NewLayout
- 0001_core.sql
- Handler
- stubQuerier
- clilogin/handler_test.go
- newFixture
- .accept
- executionContext
- stubQuerier
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- jobs
- workspaces_test.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- New
- Flags
- New
- go
- New
- Load
- upstreamCapture
- time.Duration
- logSink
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
- go_pkg_net
- stringPtr
- .scriptEnvironment
- Connection
- github.com/aminbenmansour/terrakube-go
- .headers
- testing.T
- store.Pat
- executor-e2e.sh
- releases_test.go
- net/http.ResponseWriter
- fakeQuerier
- package.json
- Contributing Guide
- plan.go
- jobs
- clilogin/handler.go
- .binaryFor
- dex-config.yaml
- NewContext
- fakeStore
- doJSON
- models
- authzRequest
- addDestination
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- tfstate.Layout
- renderChangesTable
- .streamStepLog
- applyChangesFromLog
- organization
- generated.go
- AccessConnection
- graphql/models.go
- Threat model
- auth.Identity
- hcl.go
- Schedule
- REST contract, captured from upstream
- getJSON
- pat.py
- sync.Mutex
- newTestExecutor
- Permissions
- newTestService
- loadPage
- Upgrading and version support
- newDispatcherFixture
- Handler
- Dispatcher
- resolver
- CliAuthSession
- literal.go
- deliver_test.go
- Accepted limits in 1.x
- runTriggerAPI
- IssuerKeys
- Secret encryption at rest — design
- store.Job
- Querier
- context.Context
- github.com/99designs/gqlgen/graphql.Marshaler
- ui-rest-inventory.sh
- .fetch
- fake-terraform.sh
- process_other.go
- .QueryRow
- newScheduleAPI
- steps
- publish
- ui-smoke.sh
- .liveEvents
- Dispatcher
- notificationSendAPI
- Terrakube Compatibility Skill
- capture.sh
- 0008_action.sql
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- DispatchEvaluation
- NewShared
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- release.yml
- reader
- BuildPayload
- with
- inspect.go
- net/http.Request
- store.Module
- parseContextPatch
- TemplateConnection
- newStubStore
- ui_test.go
- tarGzEntries
- Review Focus
- 0005_graphql_entities.sql
- Security policy
- 0029_provider_module.sql
- vcs
- Repository
- jobContextResponse
- jobflow_test.go
- assertSameDocumentShape
- 0030_policy.sql
- failed
- parseHCLItems
- registryStub
- packagePlanArtifacts
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- store.Globalvar
- New
- transientError
- tagStub
- cron.go
- notification/payload.go
- Terrakube Go (Project README)
- nestedStub
- ._NotificationConfiguration
- policyStub
- notification_outbox
- address
- collectionStub
- newImporterTestServer
- opabinary_test.go
- RSQL filters in SQL — design
- importer_client.go
- sshAgentStub
- 0009_collection.sql
- .Sweep
- WorkspaceTagConnection
- store.Project
- webhookWriteStub
- Dispatcher
- time.Time
- tfcClient
- NewCipher
- federatedStub
- Executor
- models_gen.go
- vcsDiscoveryAPI
- backendconfig.go
- ProjectAccess
- API
- run
- workspace_run_trigger
- webhook
- store.Access
- jobstatus.Event
- vcs/status_test.go
- Kubernetes
- reliabilityStore
- ui.go
- matchPaths
- provider-acceptance.sh
- provider-acceptance
- Cipher
- 0016_cli_auth_session.sql
- store.ListOrganizationRelationshipIDsRow
- 0031_federated.sql
- NewDexValidator
- name
- importerHandler
- load-test.sh
- with
- steps
- content
- Runbook
- dispatcherWith
- store.Address
- schedule
- image
- postgres
- 0028_team_token.sql
- env
- fakeStore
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
- sharedStub
- failingRow
- latestVersion
- backup.sh
- restore.sh
- minio
- vcsTestAPI
- New

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 414 edges
3. `Queries` - 377 edges
4. `API` - 356 edges
5. `New()` - 211 edges
6. `stubQuerier` - 203 edges
7. `WriteError()` - 200 edges
8. `param()` - 118 edges
9. `ParseFieldsets()` - 111 edges
10. `Executor` - 92 edges

## Surprising Connections (you probably didn't know these)
- `Upgrade` --references--> `TestUpgradeFromV050()`  [INFERRED]
  docs/helm.md → internal/db/upgrade_test.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Secret Encryption at Rest Implementation Plan` --references--> `Querier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/store/querier.go
- `Task 3: Transparent store decorator` --references--> `Querier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/store/querier.go
- `Task 2: Serve archived logs from `/tfoutput/v1`` --references--> `Storage`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/config/config.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (296 total, 90 thin omitted)

### Community 0 - "API"
Cohesion: 0.05
Nodes (33): Write(), BlockingReason(), configurationVersionResource(), policyCheckResource(), projectResource(), activeRunStatus(), approvalGateStatus(), failedJobStatus() (+25 more)

### Community 1 - "WriteError"
Cohesion: 0.06
Nodes (57): actionAttrs, federatedAttrs, federatedClaimAttrs, itemAttrs, moduleAttrs, providerAttrs, providerVersionAttrs, teamAttrs (+49 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - ".Query"
Cohesion: 0.04
Nodes (18): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+10 more)

### Community 4 - "NewLayout"
Cohesion: 0.06
Nodes (68): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive(), TestCloneConfigurationChecksOutCommit() (+60 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "Handler"
Cohesion: 0.09
Nodes (27): Claims, Type, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), TestIdentityRoundTripsThroughContext(), WithIdentity() (+19 more)

### Community 7 - "stubQuerier"
Cohesion: 0.03
Nodes (6): importerStubStore, policyNotifyStore, demoOrganizations(), policyCheckOutput(), ListPolicyEvaluationsByJobRow, stubQuerier

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.07
Nodes (47): DecodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+39 more)

### Community 10 - ".accept"
Cohesion: 0.07
Nodes (50): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID() (+42 more)

### Community 12 - "stubQuerier"
Cohesion: 0.02
Nodes (13): actionStub, stubQuerier, sharedWebhookProvider(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow() (+5 more)

### Community 13 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.05
Nodes (19): gitConfig, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), TestGitSourceDetection(), TestWorkspaceLockExemptsItsOwnPRApplyRun() (+11 more)

### Community 14 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 15 - "workspaces_test.go"
Cohesion: 0.07
Nodes (59): policyEvalFixture, newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent(), TestGlobalVariableFromAnotherOrganizationIsNotFound() (+51 more)

### Community 16 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.05
Nodes (21): strPtr(), strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), DeliveryMetrics, deliveryRecorder (+13 more)

### Community 17 - "New"
Cohesion: 0.04
Nodes (56): notificationConfigurationRelationships, policySetChildren, actionResource(), New(), param(), parseInclude(), parseList(), unknownCollection() (+48 more)

### Community 18 - "Flags"
Cohesion: 0.28
Nodes (20): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+12 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (75): pageMeta, parseActionFilter(), TestParseActionFilter(), newTestAPI(), TestCreateOrganizationRequiresName(), TestGetOrganizationNotFound(), TestListOrganizationsJSONAPI(), TestMalformedIDIsBadRequest() (+67 more)

### Community 20 - "go"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "New"
Cohesion: 0.15
Nodes (20): New(), New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope() (+12 more)

### Community 22 - "Load"
Cohesion: 0.14
Nodes (24): Config, Storage, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envInt64Zero() (+16 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.15
Nodes (23): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+15 more)

### Community 24 - "time.Duration"
Cohesion: 0.05
Nodes (29): waitFor(), envDuration(), defaultRetryDelay(), isCancelledStatus(), isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus() (+21 more)

### Community 25 - "logSink"
Cohesion: 0.09
Nodes (20): logSink, policyResult, policySummary, policyViolation, mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey(), TestNilRedactorIsSafe(), applyPolicyExemptions() (+12 more)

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
Nodes (55): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+47 more)

### Community 31 - "store.Team"
Cohesion: 0.10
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
Cohesion: 0.21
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

### Community 45 - "go_pkg_net"
Cohesion: 0.19
Nodes (8): Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly(), disallowedDestination(), blockedAddress(), TestBlockedAddressRanges()

### Community 46 - "stringPtr"
Cohesion: 0.17
Nodes (23): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+15 more)

### Community 47 - ".scriptEnvironment"
Cohesion: 0.09
Nodes (27): preparedWorkspace, toolsPaths, TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeEnvironment() (+19 more)

### Community 49 - "Connection"
Cohesion: 0.09
Nodes (50): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff() (+42 more)

### Community 51 - ".headers"
Cohesion: 0.22
Nodes (6): nextLink(), githubHeaders(), githubOwnerAndRepo(), headerValue(), github, PullRequestInfo

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (213): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+205 more)

### Community 53 - "store.Pat"
Cohesion: 0.11
Nodes (5): stringPtr(), stringSlice(), fakeStore, Service, Store

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.11
Nodes (27): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+19 more)

### Community 56 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (35): implementationAttrs, notificationConfigurationAttrs, policySetAttrs, policySetParameterAttrs, vcsAttrs, strPtr(), federatedNotBlank(), federatedRequired() (+27 more)

### Community 57 - "fakeQuerier"
Cohesion: 0.02
Nodes (9): vcsStub, workspaceStub, variableStore, vcsStub, vcsConnection(), encryptedStore, fakeQuerier, NotificationConfiguration (+1 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "plan.go"
Cohesion: 0.20
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 61 - "jobs"
Cohesion: 0.14
Nodes (17): if, permissions, runs-on, if, permissions, runs-on, jobs, chart (+9 more)

### Community 62 - "clilogin/handler.go"
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 63 - ".binaryFor"
Cohesion: 0.09
Nodes (25): cliBuild, cliRelease, constraintTerm, TestBinarySelection(), assetBuild(), checksum(), cliKind(), compareVersions() (+17 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 66 - "fakeStore"
Cohesion: 0.08
Nodes (6): runTriggerStub, templateStub, newTemplateStub(), TestTemplateJSONAPI(), fakeStore, fakeStore

### Community 67 - "doJSON"
Cohesion: 0.25
Nodes (5): isDigits(), retryableCommitStatus(), doJSON(), gitlab, RunStatus

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "authzRequest"
Cohesion: 0.18
Nodes (21): discoveryStub, authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI() (+13 more)

### Community 70 - "addDestination"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 71 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.06
Nodes (20): EvaluationStore, cancelRunStore, captureJobs(), failEvaluationJob(), applyJobVariables(), jobWithVariables(), TestApplyJobVariablesAsArgumentsLeavesTheEnvAlone(), TestApplyJobVariablesReplacesTheWorkspaceValue() (+12 more)

### Community 72 - "tfstate.Layout"
Cohesion: 0.17
Nodes (5): Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - ".streamStepLog"
Cohesion: 0.15
Nodes (12): compareStreamIDs(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), TestCompareStreamIDs(), TestParseResumeID(), TestWriteDataSplitsMultilineOutput() (+4 more)

### Community 75 - "applyChangesFromLog"
Cohesion: 0.27
Nodes (13): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+5 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "generated.go"
Cohesion: 0.03
Nodes (32): ComplexityRoot, DirectiveRoot, NotificationConfigurationResolver, OrganizationResolver, page, ProjectResolver, QueryResolver, Resolver (+24 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (15): groupVerifier, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, fakeVerifier, fakeDex, fakeIssuer (+7 more)

### Community 82 - "hcl.go"
Cohesion: 0.17
Nodes (18): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+10 more)

### Community 83 - "Schedule"
Cohesion: 0.17
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "getJSON"
Cohesion: 0.13
Nodes (11): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), getJSON(), azure, azureRepo, Branch (+3 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "sync.Mutex"
Cohesion: 0.18
Nodes (6): versionCache, versionIndex, contextLock(), mutableQuerier, terminalRaceQuerier, commentServer

### Community 88 - "newTestExecutor"
Cohesion: 0.12
Nodes (20): fakeQueue, newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestWorkspaceLockHoldsTheRun(), TestAckDeletesTheJobMessage() (+12 more)

### Community 89 - "Permissions"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 90 - "newTestService"
Cohesion: 0.15
Nodes (20): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+12 more)

### Community 91 - "loadPage"
Cohesion: 0.16
Nodes (7): collectionSpec, DB, failingDB, listArgs, afterString(), loadPage(), parsePage()

### Community 92 - "Upgrading and version support"
Cohesion: 0.14
Nodes (12): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+4 more)

### Community 93 - "newDispatcherFixture"
Cohesion: 0.29
Nodes (10): strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace(), TestTickSkipsLockedWorkspaceAndUnparseableCron() (+2 more)

### Community 94 - "Handler"
Cohesion: 0.21
Nodes (6): ClaimsFromContext(), internalMayRead(), TestInternalMayRead(), sanitizeContextDocument(), sanitizeContextNode(), Handler

### Community 96 - "resolver"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 97 - "CliAuthSession"
Cohesion: 0.06
Nodes (18): Exchanger, fakeStore, Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups() (+10 more)

### Community 98 - "literal.go"
Cohesion: 0.14
Nodes (17): Literal, TestWriteRunVariablesFileIsSortedPrivateAndReplaced(), writeRunVariablesFile(), Parse(), removeIndentation(), TestParseAcceptsTheHCLForms(), TestParseDecodesEscapes(), TestParseDecodesHeredocs() (+9 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.28
Nodes (15): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+7 more)

### Community 100 - "Accepted limits in 1.x"
Cohesion: 0.22
Nodes (8): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Security, Upgrade

### Community 101 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 102 - "IssuerKeys"
Cohesion: 0.11
Nodes (9): DexValidator, IssuerKeys, Dex, contains(), stringSlice(), decodeJWKPart(), ecCurve(), jwkKey() (+1 more)

### Community 103 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 104 - "store.Job"
Cohesion: 0.07
Nodes (12): AccessTokenStore, jobStub, statusQuerier, isCancelledStatus(), environmentMap(), driftSourceJob(), policyStatus(), Publisher (+4 more)

### Community 106 - "Querier"
Cohesion: 0.01
Nodes (11): replay, CreateSteps(), MigrateWorkspaceProjectParams, Querier, Queries, RecordJobPRCommentParams, SetJobApprovalTeamParams, SetJobPlanArtifactsParams (+3 more)

### Community 107 - "context.Context"
Cohesion: 0.02
Nodes (39): cleanupReadCloser, importerStubStorage, missingOrganizationStub, S3, Locker, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes (+31 more)

### Community 110 - ".fetch"
Cohesion: 0.20
Nodes (9): nestedDocument, importerPort(), sameOrigin(), effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex() (+1 more)

### Community 114 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 115 - ".QueryRow"
Cohesion: 0.02
Nodes (11): CreatePolicyOverrideParams, GetHistoryBeforeParams, GetJobByWorkspaceAndTriggerParams, GetPolicyEvaluationByJobAndStepParams, GetProjectByNameParams, PolicyEvaluation, SetJobPRDetailsParams, SetPolicyEvaluationStatusParams (+3 more)

### Community 116 - "newScheduleAPI"
Cohesion: 0.36
Nodes (9): newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup(), TestListAndUpdateSchedule() (+1 more)

### Community 117 - "steps"
Cohesion: 0.31
Nodes (11): steps, steps, GH_TOKEN, SSH_KEY, steps, steps, env, id (+3 more)

### Community 118 - "publish"
Cohesion: 0.22
Nodes (9): dockerfile, service, publish, include, if, needs, runs-on, strategy (+1 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - ".liveEvents"
Cohesion: 0.31
Nodes (6): applyStepStatus(), isTerminal(), TestIsTerminal(), writeEndEvent(), writeLiveEvent(), liveEvent

### Community 122 - "notificationSendAPI"
Cohesion: 0.13
Nodes (24): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+16 more)

### Community 123 - "Terrakube Compatibility Skill"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.03
Nodes (19): actionFilter, listQuery, stubLists, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser (+11 more)

### Community 127 - "DispatchEvaluation"
Cohesion: 0.14
Nodes (19): JobQueue, stubJobQueue, EvaluationRequest, fakeQueue, JobQueue, DispatchEvaluation(), strptr(), AgentJobsStream() (+11 more)

### Community 128 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "release.yml"
Cohesion: 0.25
Nodes (7): name, on, push, release, permissions, tags, types

### Community 140 - "BuildPayload"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 141 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 142 - "inspect.go"
Cohesion: 0.21
Nodes (17): zipNames(), InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge() (+9 more)

### Community 143 - "net/http.Request"
Cohesion: 0.08
Nodes (13): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), webhookEventResource() (+5 more)

### Community 144 - "store.Module"
Cohesion: 0.10
Nodes (10): providerWarnings(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), validRegistryIdentifier(), validRegistryVersion(), zipDirectory(), organizationPermissions() (+2 more)

### Community 145 - "parseContextPatch"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 147 - "newStubStore"
Cohesion: 0.15
Nodes (41): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+33 more)

### Community 149 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 150 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 151 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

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

### Community 157 - "jobContextResponse"
Cohesion: 0.33
Nodes (6): cachedOutputs, jobContextResponse, noChangePlan, policyEvaluationContext, structuredOutputStatus, terraformOutput

### Community 158 - "jobflow_test.go"
Cohesion: 0.10
Nodes (35): jobDestroys(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse(), ParseCommands(), Seed(), TemplateDestroys() (+27 more)

### Community 159 - "assertSameDocumentShape"
Cohesion: 1.00
Nodes (3): assertSameDocumentShape(), assertSameResourceShape(), sortedKeys()

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "failed"
Cohesion: 0.09
Nodes (17): azureEventTypes(), bitbucketEvents(), diffPaths(), newBitbucket(), TestBitbucketDiffPaths(), splitGitHubRepository(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint() (+9 more)

### Community 165 - "registryStub"
Cohesion: 0.09
Nodes (3): registryStub, filterVersions(), emptyRegistryStore()

### Community 168 - "packagePlanArtifacts"
Cohesion: 0.10
Nodes (22): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+14 more)

### Community 169 - "github.com/aminbenmansour/terrakube-go/internal/auth.Identity"
Cohesion: 0.07
Nodes (18): staticVerifier, contains(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService() (+10 more)

### Community 171 - "New"
Cohesion: 0.10
Nodes (20): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+12 more)

### Community 174 - "tagStub"
Cohesion: 0.05
Nodes (8): tagStub, parseWorkspaceQuery(), matchesTagFilters(), And, Or, parser, tagFilter, workspaceQuery

### Community 176 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 178 - "notification/payload.go"
Cohesion: 0.38
Nodes (10): buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank(), slackStatusColor() (+2 more)

### Community 180 - "Terrakube Go (Project README)"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 181 - "nestedStub"
Cohesion: 0.20
Nodes (11): nestedStub, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newNestedStub(), serveNested(), TestNestedVariableCreateUsesTheWorkspaceInThePath(), TestNestedVariableDeleteRemovesOnlyThatVariable(), TestNestedVariableFromAnotherWorkspaceIsNotFound() (+3 more)

### Community 184 - "policyStub"
Cohesion: 0.05
Nodes (10): policyStub, emptyPolicyStore(), CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, UpdatePolicyExemptionParams (+2 more)

### Community 185 - "notification_outbox"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 190 - "newImporterTestServer"
Cohesion: 0.17
Nodes (24): roundTripFunc, newImporterHandler(), doImporterRequest(), newImporterStubStore(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates(), TestImporterForbiddenMessages() (+16 more)

### Community 191 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 204 - ".Sweep"
Cohesion: 0.43
Nodes (4): testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), Sweeper

### Community 211 - "store.Project"
Cohesion: 0.21
Nodes (12): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromAccess(), FlagsFromProjectAccess(), FlagsFromTeam() (+4 more)

### Community 212 - "webhookWriteStub"
Cohesion: 0.18
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 214 - "Dispatcher"
Cohesion: 0.10
Nodes (3): Dispatcher, fakeStore, Store

### Community 219 - "time.Time"
Cohesion: 0.20
Nodes (13): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+5 more)

### Community 220 - "tfcClient"
Cohesion: 0.13
Nodes (12): importerSensitiveVariable, importerWorkspaceRequest, tfcClient, normalizeStateText(), derefString(), importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning() (+4 more)

### Community 228 - "NewCipher"
Cohesion: 0.04
Nodes (105): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect(), logReport() (+97 more)

### Community 230 - "federatedStub"
Cohesion: 0.06
Nodes (22): federatedStub, fakeStore, Service, Store, audiences(), authorized(), claimsMatch(), claimValueMatches() (+14 more)

### Community 231 - "Executor"
Cohesion: 0.09
Nodes (23): Executor, LogPublisher, redactor, captureSteps(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), TestLogSinkSplitsLinesAndKeepsTail() (+15 more)

### Community 232 - "models_gen.go"
Cohesion: 0.06
Nodes (11): JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, OrganizationConnection, OrganizationEdge, PageInfo, ProjectAccessConnection (+3 more)

### Community 233 - "vcsDiscoveryAPI"
Cohesion: 0.39
Nodes (9): decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGitHubAppUsesTheStoredAppID(), TestVCSDiscoveryGroups(), TestVCSDiscoveryRejectsBadRequests(), TestVCSDiscoveryRepositoriesAndBranches(), TestVCSDiscoveryTestConnection() (+1 more)

### Community 236 - "backendconfig.go"
Cohesion: 0.43
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 241 - "API"
Cohesion: 0.05
Nodes (37): API, authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod() (+29 more)

### Community 242 - "run"
Cohesion: 0.05
Nodes (48): Deps, metricsSource, PATService, TeamTokenService, Validator, main(), run(), shutdownTelemetryWith() (+40 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 253 - "jobstatus.Event"
Cohesion: 0.26
Nodes (4): busEvents, StatusEvents, fakeEvents, Bus

### Community 256 - "vcs/status_test.go"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 258 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 259 - "reliabilityStore"
Cohesion: 0.06
Nodes (7): historyStub, artifactStore, historyStub, reliabilityStore, GetArchiveRow, GetHistoryByJobReferenceParams, stubStore

### Community 260 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 261 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 265 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 266 - "Cipher"
Cohesion: 0.04
Nodes (64): formatOldKeys(), logReport(), main(), run(), Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes (+56 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "NewDexValidator"
Cohesion: 0.08
Nodes (33): jwksServer, signingKey, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey() (+25 more)

### Community 274 - "name"
Cohesion: 0.19
Nodes (16): steps, runs-on, steps, runs-on, steps, image-scan, integration, secret-scan (+8 more)

### Community 275 - "importerHandler"
Cohesion: 0.30
Nodes (6): importerHandler, importerBlockedIP(), requireTFCHeaders(), writeImporterJSON(), writeImporterPlain(), writeImporterRateLimit()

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

### Community 287 - "dispatcherWith"
Cohesion: 0.31
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+2 more)

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 293 - "postgres"
Cohesion: 0.13
Nodes (16): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, runs-on, services, services, executor-e2e, env (+8 more)

### Community 296 - "env"
Cohesion: 0.67
Nodes (4): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env

### Community 300 - "fakeStore"
Cohesion: 0.32
Nodes (3): fakeStore, versionQuerier, PinJobResolvedVersionParams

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

### Community 352 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 361 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 367 - "vcsTestAPI"
Cohesion: 0.60
Nodes (5): newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 371 - "New"
Cohesion: 0.08
Nodes (31): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIDocumentsMatchTheSchema(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken() (+23 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 833 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **90 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `reliabilityStore`, `.Query`, `Handler`, `stubQuerier`, `Cipher`, `stubQuerier`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `store.Module`, `New`, `New`, `go_pkg_context`, `store.Team`, `store.Address`, `.UpdateModuleVersion`, `registryStub`, `github.com/aminbenmansour/terrakube-go/internal/auth.Identity`, `store.Globalvar`, `fakeStore`, `newRegistryStub`, `tagStub`, `stringPtr`, `.GetWorkspace`, `testing.T`, `nestedStub`, `store.Pat`, `policyStub`, `fakeQuerier`, `collectionStub`, `NewContext`, `fakeStore`, `sshAgentStub`, `github.com/aminbenmansour/terrakube-go/internal/store.Job`, `Schedule`, `store.WebhookEvent`, `Dispatcher`, `newTestExecutor`, `Webhook`, `Access`, `CliAuthSession`, `NotificationConfiguration`, `ProjectAccess`, `NewCipher`, `federatedStub`, `Executor`, `store.Job`, `context.Context`, `vcsTestAPI`, `API`, `run`, `New`, `.QueryRow`, `notificationSendAPI`, `Step`, `github.com/aminbenmansour/terrakube-go/internal/rsql.Node`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `API` be split into smaller, more focused modules?**
  _Cohesion score 0.05404551201011378 - nodes in this community are weakly interconnected._
- **Why does `API` connect `API` to `WriteError`, `net/http.Request`, `store.Module`, `New`, `run`, `net/http.ResponseWriter`, `fakeQuerier`, `go_pkg_context`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.05903866248693835 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `NewCipher` to `Kubernetes`, `testing.T`, `go_pkg_context`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `.Query` be split into smaller, more focused modules?**
  _Cohesion score 0.04326923076923077 - nodes in this community are weakly interconnected._