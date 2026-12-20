# Graph Report - terrakube-go  (2026-12-20)

## Corpus Check
- 854 files · ~537,580 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 24 file(s) not represented in the graph (top: .graphql 10, (none) 7, .example 1)

## Summary
- 7994 nodes · 43230 edges · 311 communities (219 shown, 92 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 6259 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `4321a45c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- api/main.go
- Querier
- context.Context
- net/http.ResponseWriter
- executionContext
- testing.T
- WriteError
- Vc
- registryStub
- fakeStore
- net/http.Handler
- stubQuerier
- net/http.Request
- generated.go
- New
- Workspace
- policyStub
- Resource
- .QueryRow
- New
- NewCipher
- Connection
- tfe_test.go
- io.Reader
- History
- net/http/httptest.ResponseRecorder
- Variable
- Team
- Node
- deliver_test.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- failed
- Webhook
- Step
- Handler
- Flags
- newFixture
- log/slog.Logger
- time.Duration
- models_gen.go
- NewContext
- FederatedClaim
- newStubStore
- webhookWriteStub
- clilogin/handler_test.go
- .EnqueueJob
- Handler
- CliAuthSession
- New
- Job
- .scriptEnvironment
- models
- newFakeProvider
- newRegistryStub
- jobflow_test.go
- plan.go
- Executor
- time.Time
- workloadidentity_test.go
- .binaryFor
- importerHandler
- getJSON
- Load
- authzRequest
- proxyTestAPI
- upstreamCapture
- azure
- Metrics
- 0001_core.sql
- backup.go
- logSink
- .prepareWorkspace
- ._NotificationConfiguration
- ._Organization
- newImporterTestServer
- .publish
- .packagePlanArtifactsForStep
- Service
- Identity
- Management API — `/api/v1`
- with
- Pat
- TeamToken
- Action
- importer_client.go
- Schedule
- newTestExecutor
- hcl.go
- runTriggerAPI
- config.yaml
- vcs/oauth.go
- crypto/rsa.PrivateKey
- ui_test.go
- literal.go
- releases.go
- VCSRefresher
- Service
- .Verify
- Compatibility contract
- with
- jobs
- reader
- notification/payload_test.go
- addDestination
- clilogin/handler.go
- postgres
- name
- 0030_policy.sql
- IssuerKeys
- pat.py
- StringOrInt
- package.json
- webhook/providers.go
- resolver
- .RefreshAll
- organization
- go
- Service
- image
- Secret encryption at rest — design
- Secret key rotation — design
- steps
- provider-acceptance
- commentFixture
- notification_outbox
- net/http.Client
- stubPATService
- ecSigningKey
- Accepted limits in 1.x
- NotificationConfigurationConnection
- WorkspaceConnection
- grantsAPI
- parseHCLItems
- dev-services.sh
- dex-config.yaml
- Upstream Elide entities (GraphQL surface)
- Event
- sync.Mutex
- jobs
- graphql/models.go
- loadPage
- JobConnection
- TemplateConnection
- notification/payload.go
- githubApp
- net/http.Header
- .importImporterWorkspace
- api
- New
- steps
- TestSetupExportsOneTraceAcrossAQueueHop
- Sweeper
- newService
- 0005_graphql_entities.sql
- 0029_provider_module.sql
- Terrakube Go — agent guide
- .updateWorkspaceRelationship
- .registryGet
- Contributing
- env
- ingress
- Runbook
- Task 2: Store list builder and resource specs
- newExecutionContext
- Repository
- Deps
- parser
- Chart.yaml
- values.yaml
- storage
- redis
- M4 run logs and artifacts Implementation Plan
- RSQL filters in SQL — design
- Threat model
- REST contract, captured from upstream
- Address
- publish
- names.go
- Service
- renderChangesTable
- ListSpec
- .listVCSRepositories
- .serve
- api
- environment
- postgres
- Kubernetes
- M4 run logs and artifacts — design
- release.yml
- Attr
- SendCommitStatus
- 0009_collection.sql
- vcs
- Terrakube Go
- load-test.sh
- provider-acceptance.sh
- tofu-state-conformance.sh
- services
- minio
- And
- Upgrading and version support
- workspace_run_trigger
- webhook
- smoke.sh
- .createJob
- healthcheck
- executor
- postgres
- registry
- Observability
- backendconfig.go
- vcsTestAPI
- executor-e2e.sh
- ui-smoke.sh
- capture.sh
- Security policy
- depends_on
- minio
- redis
- Import and export
- .Query
- ResourceIdentifier
- .appendLogs
- 0024_run_trigger_dispatch.sql
- sqlc workflow
- Stacked PRs
- Terrakube compatibility
- tfe-smoke.sh
- .triggerPolicyEvaluation
- env
- matchPaths
- 0016_cli_auth_session.sql
- 0031_federated.sql
- 0045_github_app_token.sql
- Local dev stack
- ModuleDetails
- transientError
- os/exec.Cmd
- os.Process
- runBranchRefusal
- content
- schedule
- 0028_team_token.sql
- address
- state-smoke.sh
- compare.sh
- fake-terraform.sh
- failingRow
- 0008_action.sql
- 0015_pat.sql
- backup.sh
- restore.sh
- ui-rest-inventory.sh
- start.sh
- github.com/aminbenmansour/terrakube-go

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 446 edges
3. `Queries` - 384 edges
4. `API` - 368 edges
5. `New()` - 233 edges
6. `stubQuerier` - 205 edges
7. `WriteError()` - 205 edges
8. `Job` - 184 edges
9. `Workspace` - 180 edges
10. `param()` - 119 edges

## Surprising Connections (you probably didn't know these)
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Terraform Cloud importer — `/importer/tfcloud`` --references--> `Layout`  [INFERRED]
  docs/compat.md → internal/tfstate/layout.go
- `Task 3: `/access-token/v1` permission endpoints` --references--> `IdentityFromContext()`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/auth/identity.go

## Import Cycles
- None detected.

## Communities (311 total, 92 thin omitted)

### Community 0 - "api/main.go"
Cohesion: 0.10
Nodes (64): agentAttrs, atomicErrorContainer, atomicErrorItem, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest (+56 more)

### Community 1 - "Querier"
Cohesion: 0.01
Nodes (79): metricsSource, replay, formatOldKeys(), logReport(), Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes (+71 more)

### Community 2 - "context.Context"
Cohesion: 0.02
Nodes (33): collectionStub, discoveryStub, jobStub, stubQuerier, OrganizationStore, Agent, ApproveJobParams, Collection (+25 more)

### Community 3 - "net/http.ResponseWriter"
Cohesion: 0.04
Nodes (29): API, authorization, writeAccessTokenJSON(), New(), param(), parseList(), unknownCollection(), authorizationFrom() (+21 more)

### Community 5 - "testing.T"
Cohesion: 0.02
Nodes (192): archiveLimits, tarEntry, expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions() (+184 more)

### Community 6 - "WriteError"
Cohesion: 0.05
Nodes (80): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+72 more)

### Community 7 - "Vc"
Cohesion: 0.03
Nodes (23): callbackStub, refreshStub, sshAgentStub, vcsStub, policyNotifyStore, vcsStub, setEnv(), shellQuote() (+15 more)

### Community 8 - "registryStub"
Cohesion: 0.03
Nodes (30): registryStub, buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), gitEnv(), NewRefresher(), stringOrEmpty() (+22 more)

### Community 9 - "fakeStore"
Cohesion: 0.03
Nodes (28): runTriggerStub, templateStub, EvaluationRequest, EvaluationStore, fakeStore, Store, isCancelledStatus(), DispatchEvaluation() (+20 more)

### Community 10 - "net/http.Handler"
Cohesion: 0.03
Nodes (102): main(), run(), main(), run(), Task 3: `/access-token/v1` permission endpoints, handler, NewAccessToken(), TestAccessTokenWithoutStore() (+94 more)

### Community 11 - "stubQuerier"
Cohesion: 0.03
Nodes (22): tagStub, unknownAttrStub, Content, CreateArchiveParams, CreateContentParams, CreatePolicyOverrideParams, CreateProjectParams, CreateTagParams (+14 more)

### Community 13 - "net/http.Request"
Cohesion: 0.06
Nodes (36): writeJSON(), BlockingReason(), writeIndex(), configurationVersionResource(), parseWorkspaceQuery(), approvalGateStatus(), failedJobStatus(), optionalJSONList() (+28 more)

### Community 14 - "generated.go"
Cohesion: 0.04
Nodes (30): ComplexityRoot, DirectiveRoot, NotificationConfigurationResolver, OrganizationResolver, page, ProjectConnection, ProjectEdge, ProjectResolver (+22 more)

### Community 15 - "New"
Cohesion: 0.04
Nodes (111): migrateStub, migratePath(), migrateRequest(), migrateTestAPI(), newMigrateStub(), TestMigrateFailureResponses(), TestMigrateIgnoresStorageFailures(), TestMigrateOwnerMalformedIDIsServerError() (+103 more)

### Community 16 - "Workspace"
Cohesion: 0.03
Nodes (20): AccessTokenStore, importerStubStore, missingOrganizationStub, workspaceStub, createTestWorkspace(), demoOrganizations(), stubStore, CreateRepoWebhookDeliveryParams (+12 more)

### Community 17 - "policyStub"
Cohesion: 0.04
Nodes (16): policySetChildren, policyStub, CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, ListPolicySetsForWorkspaceParams (+8 more)

### Community 18 - "Resource"
Cohesion: 0.06
Nodes (60): notificationConfigurationRelationships, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), globalVarResource(), accessResource() (+52 more)

### Community 19 - ".QueryRow"
Cohesion: 0.04
Nodes (16): CountEnabledRunTriggersBySourceParams, CreateAccessParams, CreateNotificationTriggerParams, CreateOrganizationParams, CreateProjectAccessParams, FindReusablePlanPRCommentParams, GetPolicyEvaluationByJobAndStepParams, GetStepByJobAndNumberParams (+8 more)

### Community 20 - "New"
Cohesion: 0.05
Nodes (83): pageMeta, parseActionFilter(), newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression() (+75 more)

### Community 21 - "NewCipher"
Cohesion: 0.05
Nodes (77): connect(), main(), run(), main(), run(), main(), run(), Upgrade (+69 more)

### Community 22 - "Connection"
Cohesion: 0.05
Nodes (67): TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff(), PostPullRequestComment(), PullRequest() (+59 more)

### Community 23 - "tfe_test.go"
Cohesion: 0.05
Nodes (76): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+68 more)

### Community 24 - "io.Reader"
Cohesion: 0.05
Nodes (24): cleanupReadCloser, importerStubStorage, recordingMover, S3, failingBackend, failingKeyBackend, memoryBackend, newImporterStubStorage() (+16 more)

### Community 25 - "History"
Cohesion: 0.04
Nodes (16): historyStub, artifactStore, cancelRunStore, historyStub, reliabilityStore, CreateHistoryParams, GetArchiveRow, GetHistoryBeforeParams (+8 more)

### Community 26 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (64): atomicFailureContainer, policyEvalFixture, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newJobStub(), serveJob(), serveJobWithQueue(), TestApprovalDecisionWakesTheRun() (+56 more)

### Community 27 - "Variable"
Cohesion: 0.05
Nodes (14): globalVarStub, nestedStub, proxyStub, dynamicStore, variableStore, workspaceAuthStore, relationshipRows(), CreateGlobalVariableParams (+6 more)

### Community 28 - "Team"
Cohesion: 0.07
Nodes (19): fakeAccessTokenStore, teamStub, contains(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow() (+11 more)

### Community 29 - "Node"
Cohesion: 0.08
Nodes (8): listQuery, stubLists, Self-review, Task 3: Handler cutover, scopeIDs(), Node, Lister, SortKey

### Community 30 - "deliver_test.go"
Cohesion: 0.06
Nodes (55): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+47 more)

### Community 31 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.07
Nodes (12): backoff(), strPtr(), Dispatcher, dispatcherStore, Store, sweepStore, FailStuckNotificationOutboxParams, GithubAppToken (+4 more)

### Community 32 - "failed"
Cohesion: 0.09
Nodes (17): bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), nextLink(), isDigits(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), doJSON() (+9 more)

### Community 33 - "Webhook"
Cohesion: 0.09
Nodes (14): atomicOperation, webhookEventAttrs, webhookSyncRef, strValue(), atomicOperationCode(), atomicWorkspaceHref(), isAtomicRequest(), sharedWebhookProvider() (+6 more)

### Community 34 - "Step"
Cohesion: 0.09
Nodes (27): redactor, captureSteps(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), isCancelledStatus(), TestRedactorPrefersLongestValue(), TestRedactorReplacesSensitiveValues() (+19 more)

### Community 35 - "Handler"
Cohesion: 0.07
Nodes (31): ClaimsFromContext(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue() (+23 more)

### Community 36 - "Flags"
Cohesion: 0.09
Nodes (45): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canApproveJob(), canManageCollection() (+37 more)

### Community 37 - "newFixture"
Cohesion: 0.08
Nodes (46): NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength(), activeJob() (+38 more)

### Community 38 - "log/slog.Logger"
Cohesion: 0.08
Nodes (24): Deps, PATService, Validator, Verifier, shutdownTelemetryWith(), startScheduler(), waitFor(), watchLease() (+16 more)

### Community 39 - "time.Duration"
Cohesion: 0.07
Nodes (16): blockingLogPublisher, captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), defaultRetryDelay(), waitOrDone() (+8 more)

### Community 40 - "models_gen.go"
Cohesion: 0.08
Nodes (9): AccessConnection, AccessEdge, PageInfo, ProjectAccessConnection, ProjectAccessEdge, Query, Subscription, WorkspaceTagConnection (+1 more)

### Community 41 - "NewContext"
Cohesion: 0.07
Nodes (46): New(), TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication() (+38 more)

### Community 42 - "FederatedClaim"
Cohesion: 0.09
Nodes (8): federatedStub, fakeStore, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 43 - "newStubStore"
Cohesion: 0.14
Nodes (42): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+34 more)

### Community 44 - "webhookWriteStub"
Cohesion: 0.06
Nodes (36): fakeHooks, dexFixture, oidcServer, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), callbackAPI(), callbackServer() (+28 more)

### Community 45 - "clilogin/handler_test.go"
Cohesion: 0.10
Nodes (31): AuthorizeRequest, CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests() (+23 more)

### Community 46 - ".EnqueueJob"
Cohesion: 0.11
Nodes (19): JobQueue, stubJobQueue, fakeQueue, JobQueue, testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), fakeQueue (+11 more)

### Community 47 - "Handler"
Cohesion: 0.13
Nodes (17): Claims, Type, Classify(), TestClassify(), TestEffectiveStepIDFromJTI(), claimsFromContext(), isActiveStepStatus(), isExternalUser() (+9 more)

### Community 48 - "CliAuthSession"
Cohesion: 0.09
Nodes (7): fakeStore, Store, cliRedirect(), CliAuthSession, CreateCliAuthSessionParams, IssueCliAuthCodeParams, SetCliAuthSessionIdentityParams

### Community 49 - "New"
Cohesion: 0.08
Nodes (32): Verified against a live upstream (2026-11-20), Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIDocumentsMatchTheSchema(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL() (+24 more)

### Community 50 - "Job"
Cohesion: 0.09
Nodes (27): gitConfig, policySummary, statusQuerier, captureJobs(), TestGitSourceDetection(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), driftSourceJob(), TestContentIDFromSource() (+19 more)

### Community 51 - ".scriptEnvironment"
Cohesion: 0.07
Nodes (29): preparedWorkspace, toolsPaths, TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeStepInputs() (+21 more)

### Community 52 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 53 - "newFakeProvider"
Cohesion: 0.13
Nodes (39): TestAzureDiscovery(), TestBitbucketCloudDiscovery(), TestBitbucketRequiresToken(), TestBitbucketServerDiscovery(), TestBitbucketServerWithoutRESTPath(), TestGitHubAppCommentReactionUsesInstallationToken(), appConnection(), appKey() (+31 more)

### Community 54 - "newRegistryStub"
Cohesion: 0.09
Nodes (36): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+28 more)

### Community 55 - "jobflow_test.go"
Cohesion: 0.11
Nodes (36): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+28 more)

### Community 56 - "plan.go"
Cohesion: 0.10
Nodes (34): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+26 more)

### Community 57 - "Executor"
Cohesion: 0.13
Nodes (7): Executor, isTerminalStatus(), isTransient(), parseAttempt(), stringPointer(), TestIsTerminalStatus(), Inject()

### Community 59 - "time.Time"
Cohesion: 0.09
Nodes (23): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+15 more)

### Community 60 - "workloadidentity_test.go"
Cohesion: 0.20
Nodes (30): New(), contains(), discardLogger(), envValue(), envValueOK(), mustMarshalPKCS8(), newKeyPair(), numericClaim() (+22 more)

### Community 61 - ".binaryFor"
Cohesion: 0.09
Nodes (25): cliBuild, cliRelease, constraintTerm, TestBinarySelection(), assetBuild(), checksum(), cliKind(), compareVersions() (+17 more)

### Community 62 - "importerHandler"
Cohesion: 0.15
Nodes (12): importerHandler, importerSensitiveVariable, importerWorkspaceRequest, tfcClient, derefString(), importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning() (+4 more)

### Community 63 - "getJSON"
Cohesion: 0.15
Nodes (7): getJSON(), ownerAndRepo(), bitbucket, Branch, BranchPage, Group, RepositoryPage

### Community 64 - "Load"
Cohesion: 0.13
Nodes (27): Config, Storage, Task 2: Serve archived logs from `/tfoutput/v1`, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64() (+19 more)

### Community 65 - "authzRequest"
Cohesion: 0.18
Nodes (26): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), jobVarsBody(), TestCreateRunJobVariablesRequireManageWorkspace() (+18 more)

### Community 66 - "proxyTestAPI"
Cohesion: 0.13
Nodes (22): rewriteTransport, roundTripFunc, NewProxy(), proxyHTTPClient(), proxyRequest(), proxyStubQuerier(), proxyTestAPI(), TestProxyAllowsProjectAccessAndRejectsMissingWorkspace() (+14 more)

### Community 67 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 68 - "azure"
Cohesion: 0.15
Nodes (11): azureBranch(), azureEventTypes(), azureRepositoryName(), newAzure(), parseAzureSource(), TestParseAzureSource(), retryableCommitStatus(), azure (+3 more)

### Community 69 - "Metrics"
Cohesion: 0.09
Nodes (8): Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource, DeliveryMetrics, deliveryRecorder

### Community 70 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 71 - "backup.go"
Cohesion: 0.15
Nodes (22): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+14 more)

### Community 72 - "logSink"
Cohesion: 0.13
Nodes (15): logSink, policyResult, policyViolation, TestExtractArtifactBundleRejectsTraversal(), TestPackagePlanArtifacts(), extractArtifactBundle(), TestNilRedactorIsSafe(), applyPolicyExemptions() (+7 more)

### Community 73 - ".prepareWorkspace"
Cohesion: 0.13
Nodes (15): transient(), setEnvironment(), stringValue(), TestPrivateExtensionVariablesReadAnOAuthToken(), TestPrivateExtensionVariablesSkipAStandaloneConnectionWithoutAToolsRepository(), vcsConnection(), TestVCSAuthHeaderMappings(), flowInputs() (+7 more)

### Community 76 - "newImporterTestServer"
Cohesion: 0.19
Nodes (24): NewImporter(), newImporterHandler(), doImporterRequest(), newImporterStubStore(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates(), TestImporterForbiddenMessages() (+16 more)

### Community 77 - ".publish"
Cohesion: 0.15
Nodes (12): connectionFor(), formatApply(), formatPlan(), jobURL(), policyStatus(), statusIcon(), strValue(), summary() (+4 more)

### Community 78 - ".packagePlanArtifactsForStep"
Cohesion: 0.10
Nodes (23): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+15 more)

### Community 79 - "Service"
Cohesion: 0.13
Nodes (13): decodeJWKPart(), ecCurve(), jwkKey(), rsaPublicKey(), awsSessionTags(), extractVaultToken(), loadPrivateKey(), loadPublicKey() (+5 more)

### Community 80 - "Identity"
Cohesion: 0.11
Nodes (12): groupVerifier, stubDexVerifier, stubIdentityVerifier, fakeVerifier, Identity, fakeIssuer, staticVerifier, groupVerifier (+4 more)

### Community 81 - "Management API — `/api/v1`"
Cohesion: 0.09
Nodes (23): Implemented resources, Management API — `/api/v1`, Permission enforcement, Personal access tokens — `/pat/v1`, Pull-request comment commands, Team permissions — `/access-token/v1`, Team tokens — `/access-token/v1/teams`, VCS OAuth callback — `/callback/v1` (+15 more)

### Community 82 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 83 - "Pat"
Cohesion: 0.17
Nodes (5): fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 84 - "TeamToken"
Cohesion: 0.17
Nodes (5): CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore, Store

### Community 85 - "Action"
Cohesion: 0.16
Nodes (5): actionFilter, actionStub, Action, CreateActionParams, UpdateActionParams

### Community 86 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 87 - "Schedule"
Cohesion: 0.16
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 88 - "newTestExecutor"
Cohesion: 0.13
Nodes (16): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestWorkspaceLockHoldsTheRun(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor() (+8 more)

### Community 89 - "hcl.go"
Cohesion: 0.17
Nodes (18): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+10 more)

### Community 90 - "runTriggerAPI"
Cohesion: 0.16
Nodes (21): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations() (+13 more)

### Community 91 - "config.yaml"
Cohesion: 0.10
Nodes (20): enablePasswordDB, issuer, oauth2, skipApprovalScreen, staticClients, id, name, public (+12 more)

### Community 92 - "vcs/oauth.go"
Cohesion: 0.32
Nodes (18): azureOAuthToken(), bitbucketOAuthToken(), decodeOAuthToken(), ExchangeOAuthCode(), githubOAuthToken(), gitlabOAuthToken(), oauthBase(), oauthDo() (+10 more)

### Community 93 - "crypto/rsa.PrivateKey"
Cohesion: 0.26
Nodes (14): jwksServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken(), TestDexValidatorAcceptsAValidToken(), TestDexValidatorAudienceValidationIsOptIn() (+6 more)

### Community 94 - "ui_test.go"
Cohesion: 0.20
Nodes (14): envConfig(), exists(), New(), get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound() (+6 more)

### Community 95 - "literal.go"
Cohesion: 0.15
Nodes (15): Literal, TestWriteRunVariablesFileIsSortedPrivateAndReplaced(), writeRunVariablesFile(), Parse(), removeIndentation(), TestParseAcceptsTheHCLForms(), TestParseDecodesEscapes(), TestParseDecodesHeredocs() (+7 more)

### Community 96 - "releases.go"
Cohesion: 0.18
Nodes (13): Terraform login — `/oauth`, Webhook receiver — `/webhook/v1`, importerPort(), sameOrigin(), effectivePort(), Handler(), marshalReleases(), nextPageURL() (+5 more)

### Community 97 - "VCSRefresher"
Cohesion: 0.16
Nodes (6): VCSRefresher, Locker, fakeLocker, JobLocker, recordingLocker, oauthCallbackURL()

### Community 99 - "Service"
Cohesion: 0.18
Nodes (4): TeamTokenService, contains(), stringPtr(), Service

### Community 100 - ".Verify"
Cohesion: 0.16
Nodes (6): DexValidator, Dex, Exchanger, fakeDex, contains(), stringSlice()

### Community 101 - "Compatibility contract"
Cohesion: 0.12
Nodes (16): Compatibility contract, Compatibility tests, Database, Discovery, Dynamic credentials — workload identity, Executor contract, Executor logs — `/tfoutput/v1`, Live log ingestion — `/logs` (+8 more)

### Community 102 - "with"
Cohesion: 0.12
Nodes (17): with, bun-version, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref (+9 more)

### Community 103 - "jobs"
Cohesion: 0.14
Nodes (17): if, permissions, runs-on, if, permissions, runs-on, jobs, chart (+9 more)

### Community 105 - "notification/payload_test.go"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 106 - "addDestination"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 107 - "clilogin/handler.go"
Cohesion: 0.24
Nodes (8): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON()

### Community 108 - "postgres"
Cohesion: 0.13
Nodes (16): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, runs-on, services, services, executor-e2e, env (+8 more)

### Community 109 - "name"
Cohesion: 0.19
Nodes (16): steps, runs-on, steps, runs-on, steps, image-scan, integration, secret-scan (+8 more)

### Community 110 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 111 - "IssuerKeys"
Cohesion: 0.21
Nodes (6): IssuerKeys, Service, audiences(), authorized(), claimsMatch(), claimValueMatches()

### Community 112 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 113 - "StringOrInt"
Cohesion: 0.13
Nodes (11): UI contract, Conventions, Connection shape, Entity and relationship surface, Filter expressions the UI generates, Other contracts observed, Sort strings, Upstream UI GraphQL operations (+3 more)

### Community 114 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 115 - "webhook/providers.go"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 116 - "resolver"
Cohesion: 0.24
Nodes (7): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), Resolve(), TestNormalizeVersion(), resolver

### Community 117 - ".RefreshAll"
Cohesion: 0.32
Nodes (14): redactURL(), gitEnvValue(), stringPtr(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+6 more)

### Community 118 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 119 - "go"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 120 - "Service"
Cohesion: 0.16
Nodes (10): Service, TokenIssuer, TokenResponse, decodeGroups(), hashCode(), int32Value(), NewService(), randomToken() (+2 more)

### Community 121 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 122 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 123 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 124 - "steps"
Cohesion: 0.18
Nodes (14): steps, SSH_KEY, TERRAKUBE_ACCEPTANCE_BINARY, TERRAKUBE_E2E_UI_DIR, UPSTREAM_SHA, UPSTREAM_TAG, ui-e2e, steps (+6 more)

### Community 125 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 126 - "commentFixture"
Cohesion: 0.23
Nodes (14): New(), commentFixture(), newCommentAPI(), runTick(), TestCommentIncludesChangesTableFromPlanJSON(), TestCompletionReactionForCommandComment(), TestNoCompletionReactionWithoutCommandComment(), TestPolicySummary() (+6 more)

### Community 127 - "notification_outbox"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 128 - "net/http.Client"
Cohesion: 0.18
Nodes (5): proxyHandler, normalizeStateText(), importerBlockedIP(), blockedAddress(), TestBlockedAddressRanges()

### Community 129 - "stubPATService"
Cohesion: 0.27
Nodes (5): stubPATService, stubTeamTokens, timePtr(), Token, Token

### Community 130 - "ecSigningKey"
Cohesion: 0.27
Nodes (11): signingKey, writeJSON(), NewIssuerKeys(), ecSigningKey(), ed25519SigningKey(), newJWKSIssuer(), padded(), rsaSigningKey() (+3 more)

### Community 131 - "Accepted limits in 1.x"
Cohesion: 0.15
Nodes (10): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Upgrade, Measured route surface (+2 more)

### Community 134 - "grantsAPI"
Cohesion: 0.27
Nodes (12): doGrant(), grantsAPI(), TestGrantsRejectUnknownAttributes(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults() (+4 more)

### Community 136 - "dev-services.sh"
Cohesion: 0.28
Nodes (10): container_exists(), down(), ensure_network(), ensure_volume(), dev-services.sh script, status(), up(), wipe() (+2 more)

### Community 137 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 138 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.17
Nodes (11): access (Access), GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project, project_access (ProjectAccess) (+3 more)

### Community 139 - "Event"
Cohesion: 0.29
Nodes (4): busEvents, fakeEvents, Bus, Event

### Community 140 - "sync.Mutex"
Cohesion: 0.18
Nodes (6): versionCache, versionIndex, contextLock(), mutableQuerier, terminalRaceQuerier, commentServer

### Community 141 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 142 - "graphql/models.go"
Cohesion: 0.17
Nodes (11): Access, Job, JobStatusEvent, NotificationConfiguration, NotificationTrigger, Organization, Project, ProjectAccess (+3 more)

### Community 143 - "loadPage"
Cohesion: 0.24
Nodes (6): collectionSpec, DB, listArgs, afterString(), loadPage(), parsePage()

### Community 146 - "notification/payload.go"
Cohesion: 0.38
Nodes (11): buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank(), slackStatusColor() (+3 more)

### Community 148 - "net/http.Header"
Cohesion: 0.22
Nodes (6): atomicErrorWriter, atomicErrorDetails(), newAtomicErrorWriter(), writeAtomicFailure(), githubHeaders(), headerValue()

### Community 149 - ".importImporterWorkspace"
Cohesion: 0.49
Nodes (4): requireTFCHeaders(), writeImporterJSON(), writeImporterPlain(), writeImporterRateLimit()

### Community 150 - "api"
Cohesion: 0.22
Nodes (11): api, affinity, nodeSelector, replicaCount, resources, service, tolerations, service (+3 more)

### Community 151 - "New"
Cohesion: 0.35
Nodes (11): Store, New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature() (+3 more)

### Community 152 - "steps"
Cohesion: 0.31
Nodes (11): steps, steps, GH_TOKEN, SSH_KEY, steps, steps, env, id (+3 more)

### Community 153 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.22
Nodes (6): Extract(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), carrier

### Community 154 - "Sweeper"
Cohesion: 0.33
Nodes (6): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper

### Community 155 - "newService"
Cohesion: 0.25
Nodes (10): stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret() (+2 more)

### Community 156 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 157 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 158 - "Terrakube Go — agent guide"
Cohesion: 0.20
Nodes (9): Commands, Compatibility gotchas, Git and PRs, graphify, Layout, Non-negotiables, Terrakube Go — agent guide, Verification details (+1 more)

### Community 161 - "Contributing"
Cohesion: 0.20
Nodes (9): Browser end-to-end test, Checks, Commits and pull requests, Compatibility, Contributing, Executor integration test, Generated code, License (+1 more)

### Community 162 - "env"
Cohesion: 0.20
Nodes (10): env, TERRAKUBE_CORS_ORIGINS, TERRAKUBE_ENV, TERRAKUBE_HOSTNAME, TERRAKUBE_IMPORTER_ALLOWED_URL, TERRAKUBE_LOG_LEVEL, TERRAKUBE_MODULE_REFRESH_INTERVAL, TERRAKUBE_OTLP_ENDPOINT (+2 more)

### Community 163 - "ingress"
Cohesion: 0.20
Nodes (10): host, paths, ingress, annotations, className, enabled, hosts, tls (+2 more)

### Community 164 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 165 - "Task 2: Store list builder and resource specs"
Cohesion: 0.22
Nodes (8): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph, Compare, Op

### Community 167 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 168 - "Deps"
Cohesion: 0.29
Nodes (5): Deps, fakeQueue, publishedBatch, Queue, StreamEntry

### Community 170 - "Chart.yaml"
Cohesion: 0.22
Nodes (8): apiVersion, appVersion, description, home, name, sources, type, version

### Community 171 - "values.yaml"
Cohesion: 0.22
Nodes (8): dex, audienceValidation, clientID, enabled, issuerURL, existingSecret, fullnameOverride, nameOverride

### Community 172 - "storage"
Cohesion: 0.22
Nodes (9): size, storageClass, endpoint, region, usePathStyle, storage, local, s3 (+1 more)

### Community 173 - "redis"
Cohesion: 0.28
Nodes (9): persistence, size, storageClass, persistence, redis, enabled, image, persistence (+1 more)

### Community 174 - "M4 run logs and artifacts Implementation Plan"
Cohesion: 0.25
Nodes (7): Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph

### Community 175 - "RSQL filters in SQL — design"
Cohesion: 0.22
Nodes (8): Approaches considered, Behavior changes, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design, Test plan

### Community 176 - "Threat model"
Cohesion: 0.25
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 177 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 178 - "Address"
Cohesion: 0.36
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 179 - "publish"
Cohesion: 0.22
Nodes (9): dockerfile, service, publish, include, if, needs, runs-on, strategy (+1 more)

### Community 180 - "names.go"
Cohesion: 0.33
Nodes (8): TestValidateOrganization(), TestValidateProject(), TestValidateWorkspace(), ValidateOrganization(), ValidateProject(), validateRequiredAndLength(), validateSlug(), ValidateWorkspace()

### Community 181 - "Service"
Cohesion: 0.31
Nodes (3): stringPtr(), stringSlice(), Service

### Community 182 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 185 - ".serve"
Cohesion: 0.36
Nodes (7): proxyVar, interpolateProxyBody(), proxyPostMediaType(), replaceVars(), replaceVarsInURL(), TestInterpolateProxyBody(), writeProxyText()

### Community 186 - "api"
Cohesion: 0.25
Nodes (8): build, ports, profiles, SERVICE, args, context, dockerfile, api

### Community 187 - "environment"
Cohesion: 0.25
Nodes (8): environment, TERRAKUBE_DATABASE_URL, TERRAKUBE_ENV, TERRAKUBE_LOG_LEVEL, TERRAKUBE_PUBLIC_URL, TERRAKUBE_REDIS_URL, TERRAKUBE_STORAGE_LOCAL_PATH, TERRAKUBE_STORAGE_TYPE

### Community 188 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, environment, image, ports, volumes, postgres

### Community 189 - "Kubernetes"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 190 - "M4 run logs and artifacts — design"
Cohesion: 0.25
Nodes (7): Approaches considered, Decisions, Goals, Intent, M4 run logs and artifacts — design, Non-goals, What is left to the builder

### Community 191 - "release.yml"
Cohesion: 0.25
Nodes (7): name, on, push, release, permissions, tags, types

### Community 192 - "Attr"
Cohesion: 0.43
Nodes (5): exists(), likePattern(), relate(), Attr, Kind

### Community 193 - "SendCommitStatus"
Cohesion: 0.32
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 194 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 195 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 196 - "Terrakube Go"
Cohesion: 0.25
Nodes (8): Compatibility notes, Configuration, Developing, Quick start, Repository layout, Requirements, Roadmap, Terrakube Go

### Community 197 - "load-test.sh"
Cohesion: 0.25
Nodes (5): GQL, LC_ALL, ORG_ID, ORG_NAME, load-test.sh script

### Community 198 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 199 - "tofu-state-conformance.sh"
Cohesion: 0.25
Nodes (6): tofu-state-conformance.sh script, TF_HTTP_PASSWORD, TF_HTTP_USERNAME, TF_IN_AUTOMATION, TF_LOG, TF_LOG_PATH

### Community 200 - "services"
Cohesion: 0.29
Nodes (6): name, services, volumes, minio-data, postgres-data, redis-data

### Community 201 - "minio"
Cohesion: 0.29
Nodes (7): minio, bucket, bucketInitImage, createBucket, enabled, image, resources

### Community 202 - "And"
Cohesion: 0.33
Nodes (3): Design, And, Or

### Community 203 - "Upgrading and version support"
Cohesion: 0.29
Nodes (7): Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0, Upgrade from v1.3.0, Upgrade from v1.4.0, Upgrading and version support, Versioning

### Community 205 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 206 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 207 - "smoke.sh"
Cohesion: 0.48
Nodes (5): expect_status(), gql_query(), req(), smoke.sh script, status()

### Community 208 - ".createJob"
Cohesion: 0.33
Nodes (4): parseJobVariables(), applyRefusal(), destroyRefusal(), jsonList()

### Community 209 - "healthcheck"
Cohesion: 0.53
Nodes (6): interval, retries, test, timeout, healthcheck, healthcheck

### Community 210 - "executor"
Cohesion: 0.33
Nodes (6): executor, affinity, nodeSelector, replicaCount, resources, tolerations

### Community 211 - "postgres"
Cohesion: 0.33
Nodes (6): postgres, database, enabled, image, resources, user

### Community 212 - "registry"
Cohesion: 0.33
Nodes (6): registry, affinity, nodeSelector, replicaCount, resources, tolerations

### Community 213 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 214 - "backendconfig.go"
Cohesion: 0.53
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 215 - "vcsTestAPI"
Cohesion: 0.53
Nodes (6): newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSIncludeWorkspace(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 216 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 217 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 218 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 219 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 220 - "depends_on"
Cohesion: 0.40
Nodes (5): depends_on, postgres, redis, condition, condition

### Community 221 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 222 - "redis"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, redis

### Community 223 - "Import and export"
Cohesion: 0.40
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 225 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 226 - ".appendLogs"
Cohesion: 0.50
Nodes (3): capLine(), writeOK(), handler

### Community 227 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 228 - "sqlc workflow"
Cohesion: 0.40
Nodes (4): Rules, sqlc workflow, Steps, Verification

### Community 229 - "Stacked PRs"
Cohesion: 0.40
Nodes (4): PR template, Rules, Stacked PRs, Workflow

### Community 230 - "Terrakube compatibility"
Cohesion: 0.40
Nodes (4): Checklist, Known discrepancies, Terrakube compatibility, Workflow

### Community 231 - "tfe-smoke.sh"
Cohesion: 0.70
Nodes (4): expect_status(), req(), tfe-smoke.sh script, status()

### Community 234 - "env"
Cohesion: 0.67
Nodes (4): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env

### Community 235 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 236 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 237 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 238 - "0045_github_app_token.sql"
Cohesion: 0.83
Nodes (3): github_app_token, index_app_id_installation_id, index_app_id_owner

### Community 239 - "Local dev stack"
Cohesion: 0.50
Nodes (3): Local dev stack, Notes, Ports and images

### Community 240 - "ModuleDetails"
Cohesion: 0.50
Nodes (4): ModuleDetails, ModuleOutput, ModuleResource, ModuleVariable

### Community 244 - "runBranchRefusal"
Cohesion: 1.00
Nodes (3): configuredBranch(), runBranchRefusal(), shortRef()

## Knowledge Gaps
- **14 isolated node(s):** `github.com/aminbenmansour/terrakube-go`, `LC_ALL`, `ORG_NAME`, `ORG_ID`, `GQL` (+9 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 780 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **92 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.ResponseWriter` to `.registryGet`, `Webhook`, `api/main.go`, `WriteError`, `log/slog.Logger`, `.triggerPolicyEvaluation`, `registryStub`, `net/http.Handler`, `net/http.Request`, `.createJob`, `Resource`, `.listVCSRepositories`, `.updateWorkspaceRelationship`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/aminbenmansour/terrakube-go`, `LC_ALL`, `ORG_NAME` to the rest of the system?**
  _14 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `api/main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1028753337440953 - nodes in this community are weakly interconnected._
- **Why does `Querier` connect `Querier` to `api/main.go`, `context.Context`, `testing.T`, `Vc`, `registryStub`, `fakeStore`, `net/http.Handler`, `stubQuerier`, `New`, `Workspace`, `policyStub`, `.QueryRow`, `New`, `NewCipher`, `tfe_test.go`, `History`, `Variable`, `Team`, `deliver_test.go`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `Step`, `log/slog.Logger`, `Deps`, `NewContext`, `FederatedClaim`, `webhookWriteStub`, `.EnqueueJob`, `Handler`, `CliAuthSession`, `New`, `Address`, `Job`, `newRegistryStub`, `time.Time`, `proxyTestAPI`, `.publish`, `Pat`, `TeamToken`, `Action`, `Schedule`, `vcsTestAPI`, `newTestExecutor`, `VCSRefresher`, `commentFixture`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `Querier` be split into smaller, more focused modules?**
  _Cohesion score 0.013117438006628599 - nodes in this community are weakly interconnected._
- **Why does `Workspace` connect `Workspace` to `api/main.go`, `context.Context`, `net/http.ResponseWriter`, `WriteError`, `Vc`, `fakeStore`, `stubQuerier`, `net/http.Request`, `New`, `policyStub`, `Resource`, `New`, `Connection`, `History`, `net/http/httptest.ResponseRecorder`, `Variable`, `Team`, `Node`, `.updateWorkspaceRelationship`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `Webhook`, `Step`, `Flags`, `newStubStore`, `Job`, `.scriptEnvironment`, `Executor`, `.binaryFor`, `authzRequest`, `upstreamCapture`, `logSink`, `.prepareWorkspace`, `.publish`, `.packagePlanArtifactsForStep`, `.createJob`, `Schedule`, `.triggerPolicyEvaluation`, `runBranchRefusal`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._