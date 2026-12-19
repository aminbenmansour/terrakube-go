# Graph Report - terrakube-go  (2026-12-19)

## Corpus Check
- 853 files · ~535,960 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 24 file(s) not represented in the graph (top: .graphql 10, (none) 7, .example 1)

## Summary
- 8176 nodes · 40726 edges · 304 communities (219 shown, 85 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5989 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `0c1457f0`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- .Query
- run
- 0001_core.sql
- Handler
- unknownAttrStub
- clilogin/handler.go
- newFixture
- .accept
- stubQuerier
- github.com/aminbenmansour/terrakube-go/internal/store.Vc
- jobs
- Cipher
- NewCipher
- net/http.Request
- Flags
- New
- sqlc Generation Config
- New
- sync.Mutex
- upstreamCapture
- Executor
- Dispatcher
- Local Dev Services Script
- Compose Build Configuration
- Compose Environment Settings
- Postgres Compose Service
- api/main.go
- .ListTeamsByOrganizationAndNames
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
- newRegistryStub
- .QueryRow
- nestedStub
- .privateExtensionVariables
- sshAgentStub
- github_app_test.go
- Go Module Definition
- generated.go
- testing.T
- Pat
- executor-e2e.sh
- tfe_test.go
- API
- store.Variable
- package.json
- Contributing Guide
- idsFrom
- jobs
- .resolveImportCommands
- grantsAPI
- dex-config.yaml
- generated.go
- fakeStore
- backup.go
- models
- New
- store.Globalvar
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- store.Organization
- inspect.go
- .Verify
- organization
- StringOrInt
- context.Context
- graphql/models.go
- Threat model
- auth.Identity
- BuildPayload
- loadPage
- REST contract, captured from upstream
- getJSON
- pat.py
- Secret key rotation — design
- newTestExecutor
- newService
- newTestService
- loadPage
- Upgrading and version support
- Action
- Handler
- .unmarshalOString2ᚕᚖstring
- resolver
- Service
- literal.go
- deliver_test.go
- Accepted limits in 1.0
- runTriggerAPI
- releases_test.go
- Secret encryption at rest — design
- store.Job
- github.com/aminbenmansour/terrakube-go/internal/store.Workspacetag
- store.Querier
- Handler
- github.com/99designs/gqlgen/graphql.Marshaler
- ui-rest-inventory.sh
- releases.go
- fake-terraform.sh
- process_other.go
- Job
- store.WorkspaceRunTrigger
- steps
- publish
- ui-smoke.sh
- .___Field
- PolicySetParameter
- notificationSendAPI
- .___Directive
- capture.sh
- 0008_action.sql
- listQuery
- fakeStore
- NewShared
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- reader
- New
- with
- inspect_test.go
- .syncWebhook
- store.Module
- tfcClient
- ._Template
- newStubStore
- Resolver
- Resolver
- TestSetupExportsOneTraceAcrossAQueueHop
- 0005_graphql_entities.sql
- PolicyAttachment
- 0029_provider_module.sql
- vcs
- Repository
- jobflow_test.go
- Service
- 0030_policy.sql
- parseHCLItems
- registryStub
- jobflow.Step
- jsonapi.RequestData
- artifacts.go
- TeamToken
- io.ReadCloser
- New
- transientError
- newService
- page
- assertSameDocumentShape
- .WorkspaceNameTaken
- notification/payload.go
- Metrics
- Threat model
- memStorage
- writePermissionDenied
- .marshalOBoolean2bool
- Local
- policy_evaluation
- address
- S3
- newImporterTestServer
- streamEvents
- Locker
- RSQL filters in SQL — design
- importer_client.go
- CliAuthSession
- jobVariableArguments
- .ListOrganizationIDsByGroupNames
- bitbucket
- .PublishCapped
- 0009_collection.sql
- branchRestrictionRefusal
- Agent
- ui_test.go
- Federated
- relationshipRows
- New
- dispatcherStore
- encryptedStore
- memoryBackend
- matchPaths
- store.WebhookEvent
- TestContentIDFromSource
- authorized
- parseResumeID
- newDispatcher
- .Decrypt
- Dispatcher
- importerHandler
- github.com/aminbenmansour/terrakube-go/internal/store.Template
- backendconfig.go
- Service
- PolicyExemption
- IdentityFromContext
- log/slog.Logger
- History
- workspace_run_trigger
- webhook
- store.Access
- Event
- NotificationConfigurationConnection
- vcs/status_test.go
- .listVCSRepositories
- New
- provider-acceptance.sh
- provider-acceptance
- PolicyEvaluation
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
- memStorage
- with
- steps
- content
- Runbook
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
- stubQuerier
- Refresher
- .WorkspaceNameTaken
- backup.sh
- restore.sh
- minio
- .CountEnabledRunTriggersBySource
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Queries` - 381 edges
3. `API` - 366 edges
4. `New()` - 209 edges
5. `stubQuerier` - 205 edges
6. `WriteError()` - 205 edges
7. `param()` - 119 edges
8. `ParseFieldsets()` - 111 edges
9. `Executor` - 102 edges
10. `WriteResource()` - 88 edges

## Surprising Connections (you probably didn't know these)
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go
- `RBAC: permission resolution and `/access-token/v1` Implementation Plan` --references--> `Flags`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go
- `Task 3: `/access-token/v1` permission endpoints` --references--> `Permissions`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (304 total, 85 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (39): federatedNotBlank(), TestRestrictKeepsOnlyTheRequestedFields(), Write(), BlockingReason(), configurationVersionResource(), organizationPermissions(), organizationResource(), derefString() (+31 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - ".Query"
Cohesion: 0.15
Nodes (24): Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envInt64Zero(), envList(), Load() (+16 more)

### Community 4 - "run"
Cohesion: 0.06
Nodes (10): actionFilter, listQuery, stubLists, Task 3: Handler cutover, exists(), likePattern(), relate(), Attr (+2 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "Handler"
Cohesion: 0.05
Nodes (14): API, authorization, New(), param(), parseList(), unknownCollection(), authorizationFrom(), isWriteMethod() (+6 more)

### Community 7 - "unknownAttrStub"
Cohesion: 0.27
Nodes (3): policyCheckOutput(), CreatePolicyOverrideParams, PolicyOverride

### Community 8 - "clilogin/handler.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.08
Nodes (46): NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength(), activeJob() (+38 more)

### Community 10 - ".accept"
Cohesion: 0.06
Nodes (55): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), TestTerrakubeCommandParsing(), globToRegex(), matchBranch() (+47 more)

### Community 12 - "stubQuerier"
Cohesion: 0.01
Nodes (36): historyStub, importerStubStore, migrateStub, missingOrganizationStub, nestedStub, sshAgentStub, stubQuerier, templateStub (+28 more)

### Community 13 - "github.com/aminbenmansour/terrakube-go/internal/store.Vc"
Cohesion: 0.05
Nodes (16): applyRefusal(), destroyRefusal(), formatApply(), formatPlan(), statusIcon(), truncate(), testLogger(), TestSweepSkipsARunItCannotRoute() (+8 more)

### Community 14 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 15 - "Cipher"
Cohesion: 0.05
Nodes (73): atomicFailureContainer, jobStub, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory() (+65 more)

### Community 16 - "NewCipher"
Cohesion: 0.16
Nodes (31): TestBackfillEncryptsPlaintextRows(), NewCipher(), TestCipherEmptyAndPlaintext(), TestCipherKeyring(), TestCipherRejectsBadConfiguration(), TestCipherRejectsWrongColumnAndKey(), TestCipherRoundTrip(), testKey() (+23 more)

### Community 17 - "net/http.Request"
Cohesion: 0.05
Nodes (77): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+69 more)

### Community 18 - "Flags"
Cohesion: 0.28
Nodes (20): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+12 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (75): pageMeta, parseActionFilter(), TestParseActionFilter(), newTestAPI(), TestCreateOrganizationRequiresName(), TestGetOrganizationNotFound(), TestListOrganizationsJSONAPI(), TestMalformedIDIsBadRequest() (+67 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "New"
Cohesion: 0.05
Nodes (14): tagStub, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph (+6 more)

### Community 22 - "sync.Mutex"
Cohesion: 0.07
Nodes (17): cancelRunStore, reliabilityStore, captureJobs(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), isCancelledStatus(), stringPointer(), workspaceBlocksDispatch(), applyJobVariables() (+9 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "Executor"
Cohesion: 0.06
Nodes (14): waitFor(), blockingLogPublisher, captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), defaultRetryDelay() (+6 more)

### Community 25 - "Dispatcher"
Cohesion: 0.12
Nodes (17): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+9 more)

### Community 26 - "Local Dev Services Script"
Cohesion: 0.28
Nodes (10): container_exists(), down(), ensure_network(), ensure_volume(), dev-services.sh script, status(), up(), wipe() (+2 more)

### Community 27 - "Compose Build Configuration"
Cohesion: 0.25
Nodes (8): build, ports, profiles, SERVICE, args, context, dockerfile, api

### Community 28 - "Compose Environment Settings"
Cohesion: 0.25
Nodes (8): environment, TERRAKUBE_DATABASE_URL, TERRAKUBE_ENV, TERRAKUBE_LOG_LEVEL, TERRAKUBE_PUBLIC_URL, TERRAKUBE_REDIS_URL, TERRAKUBE_STORAGE_LOCAL_PATH, TERRAKUBE_STORAGE_TYPE

### Community 29 - "Postgres Compose Service"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, environment, image, ports, volumes, postgres

### Community 30 - "api/main.go"
Cohesion: 0.09
Nodes (60): agentAttrs, atomicErrorContainer, atomicErrorItem, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest (+52 more)

### Community 31 - ".ListTeamsByOrganizationAndNames"
Cohesion: 0.14
Nodes (5): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore, Team

### Community 32 - "config.yaml"
Cohesion: 0.10
Nodes (20): enablePasswordDB, issuer, oauth2, skipApprovalScreen, staticClients, id, name, public (+12 more)

### Community 33 - "OpenTofu State Conformance"
Cohesion: 0.25
Nodes (6): tofu-state-conformance.sh script, TF_HTTP_PASSWORD, TF_HTTP_USERNAME, TF_IN_AUTOMATION, TF_LOG, TF_LOG_PATH

### Community 34 - "Compose Project Definition"
Cohesion: 0.29
Nodes (6): name, services, volumes, minio-data, postgres-data, redis-data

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

### Community 44 - "newRegistryStub"
Cohesion: 0.12
Nodes (26): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+18 more)

### Community 45 - ".QueryRow"
Cohesion: 0.03
Nodes (8): Content, GetJobByWorkspaceAndTriggerParams, GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetJobPRDetailsParams, SetPolicyEvaluationStatusParams, UpdateJobPlanChangesParams, UpsertPolicyEvaluationParams

### Community 46 - "nestedStub"
Cohesion: 0.30
Nodes (13): evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved(), TestOverridePolicyCheck() (+5 more)

### Community 47 - ".privateExtensionVariables"
Cohesion: 0.17
Nodes (18): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+10 more)

### Community 48 - "sshAgentStub"
Cohesion: 0.05
Nodes (19): policyStatus(), CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow (+11 more)

### Community 49 - "github_app_test.go"
Cohesion: 0.09
Nodes (37): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+29 more)

### Community 51 - "generated.go"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 52 - "testing.T"
Cohesion: 0.01
Nodes (253): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+245 more)

### Community 53 - "Pat"
Cohesion: 0.09
Nodes (10): staticVerifier, stringPtr(), stringSlice(), timePtr(), staticVerifier, fakeStore, Service, Store (+2 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "tfe_test.go"
Cohesion: 0.09
Nodes (32): NewCodeVerifier(), TestConsentPageEscapesAndShowsLimits(), TestNewCodeVerifier(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), Handler(), get(), newTestHandler() (+24 more)

### Community 56 - "API"
Cohesion: 0.15
Nodes (16): addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+8 more)

### Community 57 - "store.Variable"
Cohesion: 0.03
Nodes (16): callbackStub, proxyStub, refreshStub, VCSRefresher, Locker, policyNotifyStore, vcsStub, oauthCallbackURL() (+8 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.24
Nodes (10): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+2 more)

### Community 60 - "idsFrom"
Cohesion: 0.22
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 61 - "jobs"
Cohesion: 0.14
Nodes (17): if, permissions, runs-on, if, permissions, runs-on, jobs, chart (+9 more)

### Community 62 - ".resolveImportCommands"
Cohesion: 0.07
Nodes (29): gitConfig, TestGitSourceDetection(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), ptr(), TestContentIDFromSource() (+21 more)

### Community 63 - "grantsAPI"
Cohesion: 0.07
Nodes (27): cliBuild, cliRelease, constraintTerm, versionCache, versionIndex, assetBuild(), checksum(), cliKind() (+19 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "generated.go"
Cohesion: 0.17
Nodes (31): writeJSON(), NewVCSRefresher(), TestVCSRefresherMarksErrorWithoutLeakingSecrets(), TestVCSRefresherRenewsDueToken(), diffPaths(), TestBitbucketDiffPaths(), azureOAuthToken(), bitbucketOAuthToken() (+23 more)

### Community 66 - "fakeStore"
Cohesion: 0.10
Nodes (12): isTerminalStatus(), isTransient(), parseAttempt(), requestLogger(), Extract(), Inject(), exportedSpans(), keys() (+4 more)

### Community 67 - "backup.go"
Cohesion: 0.03
Nodes (18): JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, NotificationTriggerConnection, NotificationTriggerEdge, OrganizationConnection, OrganizationEdge (+10 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "New"
Cohesion: 0.17
Nodes (27): discoveryStub, authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), jobVarsBody() (+19 more)

### Community 70 - "store.Globalvar"
Cohesion: 0.08
Nodes (28): Claims, Type, WithIdentity(), ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI() (+20 more)

### Community 71 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.08
Nodes (23): logSink, policyResult, policySummary, policyViolation, redactor, statusQuerier, isCancelledStatus(), environmentMap() (+15 more)

### Community 72 - "store.Organization"
Cohesion: 0.15
Nodes (28): ReactToPullRequestComment(), TestGitHubAppCommentReactionUsesInstallationToken(), TestGitHubCommentReactions(), TestGitLabCommentReactions(), TestProvidersWithoutCommentReactionsDoNothing(), TestUnsupportedCommentReactionIsRefused(), appConnection(), appKey() (+20 more)

### Community 73 - "inspect.go"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 75 - ".Verify"
Cohesion: 0.19
Nodes (13): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromAccess(), FlagsFromProjectAccess(), FlagsFromTeam() (+5 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "StringOrInt"
Cohesion: 0.13
Nodes (4): createTestWorkspace(), CreateWorkspaceParams, GetWorkspaceByNameParams, SetWorkspaceLockParams

### Community 78 - "context.Context"
Cohesion: 0.02
Nodes (7): createTestProject(), CreateSteps(), MigrateWorkspaceProjectParams, Queries, SetJobApprovalTeamParams, SetJobPlanArtifactsParams, UpdateWorkspacePolicyComplianceParams

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "Threat model"
Cohesion: 0.27
Nodes (7): importerPort(), sameOrigin(), effectivePort(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 81 - "auth.Identity"
Cohesion: 0.09
Nodes (15): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+7 more)

### Community 82 - "BuildPayload"
Cohesion: 0.15
Nodes (15): Literal, TestWriteRunVariablesFileIsSortedPrivateAndReplaced(), writeRunVariablesFile(), Parse(), removeIndentation(), TestParseAcceptsTheHCLForms(), TestParseDecodesEscapes(), TestParseDecodesHeredocs() (+7 more)

### Community 83 - "loadPage"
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

### Community 87 - "Secret key rotation — design"
Cohesion: 0.24
Nodes (8): proxyHTTPClient(), Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly(), blockedAddress(), TestBlockedAddressRanges()

### Community 88 - "newTestExecutor"
Cohesion: 0.13
Nodes (19): newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestWorkspaceLockHoldsTheRun(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds() (+11 more)

### Community 90 - "newTestService"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 91 - "loadPage"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 92 - "Upgrading and version support"
Cohesion: 0.14
Nodes (12): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+4 more)

### Community 93 - "Action"
Cohesion: 0.03
Nodes (14): registryStub, buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), emptyRegistryStore(), CreateModuleParams, GetModuleByOrganizationAndNameParams (+6 more)

### Community 94 - "Handler"
Cohesion: 0.19
Nodes (7): connectionFor(), jobURL(), strValue(), summary(), TestSummaryPatterns(), Dispatcher, StatusDispatcher

### Community 95 - ".unmarshalOString2ᚕᚖstring"
Cohesion: 0.16
Nodes (18): AuthorizeRequest, fakeStore, ChallengeS256(), TestPKCEMatchesTheRFCVector(), VerifyS256(), NewService(), codeFromLocation(), newFakeStore() (+10 more)

### Community 96 - "resolver"
Cohesion: 0.12
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 97 - "Service"
Cohesion: 0.06
Nodes (10): runTriggerStub, EvaluationRequest, EvaluationStore, fakeStore, Store, DispatchEvaluation(), failEvaluationJob(), strptr() (+2 more)

### Community 98 - "literal.go"
Cohesion: 0.22
Nodes (15): rewriteTransport, roundTripFunc, proxyRequest(), proxyStubQuerier(), proxyTestAPI(), TestProxyAllowsProjectAccessAndRejectsMissingWorkspace(), TestProxyBlocksSensitiveVariableInURL(), TestProxyBlocksSSRFDestination() (+7 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.25
Nodes (16): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+8 more)

### Community 100 - "Accepted limits in 1.0"
Cohesion: 0.25
Nodes (7): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Upgrade

### Community 101 - "runTriggerAPI"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 102 - "releases_test.go"
Cohesion: 0.18
Nodes (14): signingKey, decodeJWKPart(), ecCurve(), jwkKey(), NewIssuerKeys(), rsaPublicKey(), ecSigningKey(), ed25519SigningKey() (+6 more)

### Community 103 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 104 - "store.Job"
Cohesion: 0.24
Nodes (8): importerHandler, importerBlockedIP(), requireTFCHeaders(), writeImporterJSON(), writeImporterPlain(), writeImporterRateLimit(), NewDispatcher(), Deliverer

### Community 105 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspacetag"
Cohesion: 0.05
Nodes (59): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+51 more)

### Community 106 - "store.Querier"
Cohesion: 0.04
Nodes (16): policyStub, emptyPolicyStore(), CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, ListPolicySetsForWorkspaceParams (+8 more)

### Community 107 - "Handler"
Cohesion: 0.19
Nodes (9): applyContextPatch(), contextLock(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry (+1 more)

### Community 108 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.05
Nodes (38): main(), run(), Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams() (+30 more)

### Community 110 - "releases.go"
Cohesion: 0.12
Nodes (33): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+25 more)

### Community 114 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 115 - "Job"
Cohesion: 0.14
Nodes (12): importerSensitiveVariable, importerWorkspaceRequest, tfcClient, normalizeStateText(), derefString(), importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning() (+4 more)

### Community 116 - "store.WorkspaceRunTrigger"
Cohesion: 0.12
Nodes (6): metricsSource, Deps, fakeStats, Metrics, Pinger, StatsSource

### Community 117 - "steps"
Cohesion: 0.31
Nodes (11): steps, steps, GH_TOKEN, SSH_KEY, steps, steps, env, id (+3 more)

### Community 118 - "publish"
Cohesion: 0.22
Nodes (9): dockerfile, service, publish, include, if, needs, runs-on, strategy (+1 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - ".___Field"
Cohesion: 0.20
Nodes (11): strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace(), TestTickSkipsLockedWorkspaceAndUnparseableCron() (+3 more)

### Community 122 - "notificationSendAPI"
Cohesion: 0.13
Nodes (25): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+17 more)

### Community 123 - ".___Directive"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - "fakeStore"
Cohesion: 0.15
Nodes (16): JobQueue, stubJobQueue, fakeQueue, JobQueue, AgentJobsStream(), TestEnqueueJobForAnAgentUsesItsStream(), fakeQueue, JobQueue (+8 more)

### Community 128 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.25
Nodes (7): name, on, push, release, permissions, tags, types

### Community 139 - "reader"
Cohesion: 0.12
Nodes (8): Config, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, Layout, PrefixMove

### Community 140 - "New"
Cohesion: 0.13
Nodes (18): New(), compareStreamIDs(), New(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey() (+10 more)

### Community 141 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 142 - "inspect_test.go"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 143 - ".syncWebhook"
Cohesion: 0.09
Nodes (9): atomicOperation, webhookSyncRef, atomicOperationCode(), atomicWorkspaceHref(), isAtomicRequest(), vcsConnection(), isWebhookAtomicHref(), parseWebhookHref() (+1 more)

### Community 144 - "store.Module"
Cohesion: 0.07
Nodes (52): notificationConfigurationRelationships, policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource() (+44 more)

### Community 145 - "tfcClient"
Cohesion: 0.18
Nodes (8): awsSessionTags(), extractVaultToken(), loadPrivateKey(), loadPublicKey(), pemOrRawDER(), sanitizeTag(), Job, Service

### Community 146 - "._Template"
Cohesion: 0.24
Nodes (8): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON()

### Community 147 - "newStubStore"
Cohesion: 0.14
Nodes (43): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+35 more)

### Community 149 - "Resolver"
Cohesion: 0.33
Nodes (3): contains(), contains(), Access

### Community 150 - "Resolver"
Cohesion: 0.03
Nodes (40): collectionSpec, ComplexityRoot, DB, DirectiveRoot, failingDB, listArgs, NotificationConfigurationResolver, OrganizationResolver (+32 more)

### Community 151 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.26
Nodes (15): InspectModule(), rawAttribute(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge(), TestInspectRootModuleListsOnlyItsOwnFiles(), TestInspectSubmoduleIncludesNestedFiles() (+7 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "PolicyAttachment"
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

### Community 158 - "jobflow_test.go"
Cohesion: 0.09
Nodes (38): configuredBranch(), jobDestroys(), runBranchRefusal(), shortRef(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse() (+30 more)

### Community 159 - "Service"
Cohesion: 0.08
Nodes (14): Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+6 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "TeamToken"
Cohesion: 0.12
Nodes (6): contains(), stringPtr(), TeamToken, fakeStore, Service, Store

### Community 171 - "New"
Cohesion: 0.03
Nodes (124): connect(), main(), run(), main(), run(), formatOldKeys(), logReport(), main() (+116 more)

### Community 174 - "newService"
Cohesion: 0.17
Nodes (8): applyStepStatus(), sanitizeContextDocument(), sanitizeContextNode(), isTerminal(), writeEndEvent(), writeLiveEvent(), liveEvent, terminalRaceQuerier

### Community 175 - "page"
Cohesion: 0.27
Nodes (7): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper, sweepStorage

### Community 176 - "assertSameDocumentShape"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 177 - ".WorkspaceNameTaken"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 178 - "notification/payload.go"
Cohesion: 0.27
Nodes (12): doGrant(), grantsAPI(), TestGrantsRejectUnknownAttributes(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults() (+4 more)

### Community 179 - "Metrics"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 181 - "memStorage"
Cohesion: 0.04
Nodes (22): cleanupReadCloser, recordingMover, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend (+14 more)

### Community 182 - "writePermissionDenied"
Cohesion: 0.05
Nodes (34): nestedDocument, proxyHandler, proxyVar, permissionDeniedDetail(), writePermissionDenied(), parseJobVariables(), jsonList(), writeMigrateJSON() (+26 more)

### Community 183 - ".marshalOBoolean2bool"
Cohesion: 0.16
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "S3"
Cohesion: 0.27
Nodes (13): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+5 more)

### Community 190 - "newImporterTestServer"
Cohesion: 0.19
Nodes (25): importerStubStorage, newImporterHandler(), doImporterRequest(), newImporterStubStorage(), newImporterStubStore(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates() (+17 more)

### Community 192 - "Locker"
Cohesion: 0.12
Nodes (3): federatedStub, fakeStore, Store

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 195 - "CliAuthSession"
Cohesion: 0.31
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+2 more)

### Community 197 - ".ListOrganizationIDsByGroupNames"
Cohesion: 0.08
Nodes (8): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhook, RepoWebhookDelivery, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams, sharedStub

### Community 198 - "bitbucket"
Cohesion: 0.09
Nodes (12): azureBranch(), azureEventTypes(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), bitbucketEvents(), splitGitHubRepository(), azure (+4 more)

### Community 199 - ".PublishCapped"
Cohesion: 0.22
Nodes (6): mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey(), confinedDir(), derefString(), policyLibDir(), TestConfinedDir()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 203 - "Agent"
Cohesion: 0.26
Nodes (3): And, Or, parser

### Community 205 - "ui_test.go"
Cohesion: 0.20
Nodes (12): preparedWorkspace, toolsPaths, scriptBranch(), scriptSource(), bashToolsPath(), groovyClasspath(), sourceDirectories(), sourceFiles() (+4 more)

### Community 206 - "Federated"
Cohesion: 0.27
Nodes (6): Service, audiences(), authorized(), claimsMatch(), claimValueMatches(), numericClaim()

### Community 208 - "New"
Cohesion: 0.06
Nodes (43): main(), run(), DecodeSecret(), NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests() (+35 more)

### Community 209 - "dispatcherStore"
Cohesion: 0.33
Nodes (4): fakeQueue, publishedBatch, Queue, StreamEntry

### Community 210 - "encryptedStore"
Cohesion: 0.06
Nodes (14): strPtr(), DeliveryMetrics, deliveryRecorder, Dispatcher, Store, sweepStore, FailStuckNotificationOutboxParams, GithubAppToken (+6 more)

### Community 212 - "matchPaths"
Cohesion: 0.32
Nodes (3): fakeStore, versionQuerier, PinJobResolvedVersionParams

### Community 214 - "TestContentIDFromSource"
Cohesion: 0.29
Nodes (6): cachedOutputs, jobContextResponse, noChangePlan, policyEvaluationContext, structuredOutputStatus, terraformOutput

### Community 215 - "authorized"
Cohesion: 0.22
Nodes (14): channelLabel(), networkCause(), parseRetryAfter(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload() (+6 more)

### Community 216 - "parseResumeID"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 217 - "newDispatcher"
Cohesion: 0.39
Nodes (7): newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling()

### Community 218 - ".Decrypt"
Cohesion: 0.16
Nodes (4): Dex, Exchanger, fakeDex, SetCliAuthSessionIdentityParams

### Community 220 - "importerHandler"
Cohesion: 0.29
Nodes (3): fakeLocker, JobLocker, recordingLocker

### Community 221 - "github.com/aminbenmansour/terrakube-go/internal/store.Template"
Cohesion: 0.67
Nodes (4): newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI(), TestTemplateRejectsUnknownAttributes()

### Community 230 - "backendconfig.go"
Cohesion: 0.53
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 235 - "Service"
Cohesion: 0.22
Nodes (6): atomicErrorWriter, atomicErrorDetails(), newAtomicErrorWriter(), writeAtomicFailure(), githubHeaders(), headerValue()

### Community 241 - "IdentityFromContext"
Cohesion: 0.06
Nodes (44): Deps, EventSource, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller() (+36 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.11
Nodes (23): Deps, policyEvalFixture, replay, Validator, shutdownTelemetryWith(), startScheduler(), watchLease(), Deps (+15 more)

### Community 243 - "History"
Cohesion: 0.09
Nodes (6): artifactStore, historyStub, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History, UpdateJobOutputParams

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 252 - "store.Access"
Cohesion: 0.24
Nodes (7): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), Resolve(), TestNormalizeVersion(), resolver

### Community 253 - "Event"
Cohesion: 0.22
Nodes (4): busEvents, StatusEvents, fakeEvents, Bus

### Community 255 - "NotificationConfigurationConnection"
Cohesion: 0.06
Nodes (4): collectionStub, Collection, Item, Reference

### Community 256 - "vcs/status_test.go"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 258 - ".listVCSRepositories"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 260 - "New"
Cohesion: 0.23
Nodes (4): DexValidator, IssuerKeys, contains(), stringSlice()

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 265 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 269 - "PolicyEvaluation"
Cohesion: 0.14
Nodes (9): nextLink(), isDigits(), retryableCommitStatus(), doJSON(), githubOwnerAndRepo(), github, gitlab, PullRequestInfo (+1 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.06
Nodes (50): jwksServer, dexFixture, oidcServer, callbackAPI(), callbackServer(), TestVCSOAuthCallbackFallsBackToVCSIDAndStoresGitLabRefresh(), TestVCSOAuthCallbackGitHubRedirectsAndStoresToken(), TestVCSOAuthCallbackMissingCode() (+42 more)

### Community 274 - "steps"
Cohesion: 0.19
Nodes (16): steps, runs-on, steps, runs-on, steps, image-scan, integration, secret-scan (+8 more)

### Community 276 - "memStorage"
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

### Community 300 - "fakeStore"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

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

### Community 352 - "Refresher"
Cohesion: 0.11
Nodes (23): gitEnv(), redactURL(), setEnv(), shellQuote(), sshGitEnv(), stringOrEmpty(), gitEnvValue(), stringPtr() (+15 more)

### Community 357 - ".WorkspaceNameTaken"
Cohesion: 0.21
Nodes (30): New(), contains(), discardLogger(), envValue(), envValueOK(), mustMarshalPKCS8(), newKeyPair(), parseToken() (+22 more)

### Community 361 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 373 - ".CountEnabledRunTriggersBySource"
Cohesion: 0.83
Nodes (3): github_app_token, index_app_id_installation_id, index_app_id_owner

### Community 383 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.12
Nodes (13): Executor, captureSteps(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), newRedactor(), baseEnvironment(), mergeEnvironment() (+5 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 829 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **85 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `Handler` to `.Verify`, `github.com/99designs/gqlgen/graphql.Marshaler`, `.syncWebhook`, `relationshipRows`, `net/http.Request`, `store.Module`, `log/slog.Logger`, `writePermissionDenied`, `api/main.go`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.053312008529921365 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `New` to `testing.T`, `api/main.go`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.03235440517670483 - nodes in this community are weakly interconnected._
- **Why does `Upgrade` connect `New` to `.listVCSRepositories`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `run` be split into smaller, more focused modules?**
  _Cohesion score 0.05569620253164557 - nodes in this community are weakly interconnected._