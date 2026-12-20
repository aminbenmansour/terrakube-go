# Graph Report - terrakube-migrate  (2026-12-20)

## Corpus Check
- 861 files · ~544,183 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 25 file(s) not represented in the graph (top: .graphql 10, (none) 8, .example 1)

## Summary
- 8088 nodes · 43883 edges · 314 communities (225 shown, 89 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 6309 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `32636c00`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- api/main.go
- context.Context
- testing.T
- Querier
- executionContext
- Vc
- WriteError
- API
- net/http.Handler
- registryStub
- New
- generated.go
- net/http.Request
- stubQuerier
- Workspace
- ParseFieldsets
- .QueryRow
- net/http.ResponseWriter
- policyStub
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- tfe_test.go
- Organization
- History
- Team
- Job
- net/http/httptest.ResponseRecorder
- New
- time.Duration
- Connection
- writePermissionDenied
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- workspaceStub
- .Query
- workloadidentity_test.go
- stubStore
- crypto/rsa.PrivateKey
- CliAuthSession
- .accept
- Flags
- NewContext
- api/reconciliation_test.go
- githubApp
- notificationSendAPI
- NewService
- newStubStore
- FederatedClaim
- NewCipher
- log/slog.Logger
- stubStore
- models
- strValue
- Identity
- backup.go
- .prepareWorkspace
- Handler
- New
- .EnqueueJob
- Management API — `/api/v1`
- Project
- Service
- failed
- getJSON
- tfcClient
- Load
- .installVersion
- authzRequest
- TeamToken
- upstreamCapture
- jobflow_test.go
- newRegistryStub
- 0001_core.sql
- Node
- ._Project
- runTriggerAPI
- packagePlanArtifacts
- newImporterTestServer
- Pat
- time.Time
- sync.Mutex
- Globalvar
- .Put
- with
- Dispatcher
- importerHandler
- importer_client.go
- Schedule
- clilogin/handler.go
- telemetry.go
- hcl.go
- VCSRefresher
- newTestService
- Upstream Elide entities (GraphQL surface)
- config.yaml
- doJSON
- webhookWriteStub
- inspect.go
- Accepted limits in 1.x
- newTestExecutor
- ._Job
- plan.go
- SortKey
- Compatibility contract
- .resolveImportCommands
- literal.go
- ListSpec
- clilogin/handler_test.go
- Event
- with
- jobs
- Metrics
- reader
- loadPage
- notification/payload.go
- deliver_test.go
- notification/payload_test.go
- addDestination
- applyChangesFromLog
- listQuery
- IssuerKeys
- RSQL filters in SQL — design
- postgres
- name
- bitbucket
- 0030_policy.sql
- proxyTestAPI
- pat.py
- package.json
- webhook/providers.go
- organization
- go
- .registryOrganization
- image
- Secret encryption at rest — design
- Secret key rotation — design
- steps
- provider-acceptance
- resolver
- Parse
- notification_outbox
- metricsSource
- parseHCLItems
- NewShared
- dev-services.sh
- dex-config.yaml
- S3
- jobs
- ui.go
- io.Reader
- graphql/models.go
- NotificationConfigurationConnection
- releases_test.go
- cron.go
- .Get
- .serve
- api
- New
- steps
- latestVersion
- newDispatcherFixture
- 0005_graphql_entities.sql
- 0029_provider_module.sql
- Terrakube Go — agent guide
- net/http.Header
- .Stat
- Local
- Contributing
- env
- ingress
- Runbook
- newExecutionContext
- opabinary_test.go
- newService
- Repository
- parser
- Chart.yaml
- values.yaml
- storage
- redis
- Import and export
- Observability
- REST contract, captured from upstream
- Address
- publish
- renderChangesTable
- api
- environment
- postgres
- Kubernetes
- M4 run logs and artifacts — design
- release.yml
- process_other.go
- 0009_collection.sql
- vcs
- Terrakube Go
- load-test.sh
- provider-acceptance.sh
- tofu-state-conformance.sh
- services
- minio
- Upgrading and version support
- go_pkg_unicode
- WorkspaceEdge
- bashToolsPath
- workspace_run_trigger
- webhook
- smoke.sh
- healthcheck
- executor
- postgres
- registry
- Threat model
- DispatchEvaluation
- memoryBackend
- vcsTestAPI
- names.go
- Dispatcher
- executor-e2e.sh
- ui-smoke.sh
- capture.sh
- Security policy
- actionFilter
- depends_on
- minio
- redis
- TestUpgradeFromV050
- withRunVariablesFile
- ResourceIdentifier
- 0024_run_trigger_dispatch.sql
- sqlc workflow
- Stacked PRs
- Terrakube compatibility
- tfe-smoke.sh
- .ListOrganizations
- env
- matchPaths
- templateTestAPI
- 0016_cli_auth_session.sql
- 0031_federated.sql
- 0045_github_app_token.sql
- Local dev stack
- discoveryStub
- transientError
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
2. `Querier` - 454 edges
3. `Queries` - 386 edges
4. `API` - 371 edges
5. `New()` - 233 edges
6. `WriteError()` - 207 edges
7. `stubQuerier` - 205 edges
8. `Job` - 194 edges
9. `Workspace` - 180 edges
10. `param()` - 119 edges

## Surprising Connections (you probably didn't know these)
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go
- `Verified against a live upstream (2026-11-20)` --references--> `Wrap()`  [INFERRED]
  docs/compat.md → internal/jobstatus/jobstatus.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go

## Import Cycles
- None detected.

## Communities (314 total, 89 thin omitted)

### Community 0 - "api/main.go"
Cohesion: 0.11
Nodes (64): agentAttrs, atomicErrorContainer, atomicErrorItem, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest (+56 more)

### Community 1 - "context.Context"
Cohesion: 0.02
Nodes (30): actionStub, stubQuerier, templateStub, cancelRunStore, fakePinger, OrganizationStore, fakeStore, Action (+22 more)

### Community 2 - "testing.T"
Cohesion: 0.01
Nodes (244): archiveLimits, tarEntry, expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions() (+236 more)

### Community 3 - "Querier"
Cohesion: 0.02
Nodes (70): replay, startScheduler(), waitFor(), watchLease(), Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes (+62 more)

### Community 5 - "Vc"
Cohesion: 0.03
Nodes (26): callbackStub, nestedStub, proxyStub, refreshStub, sshAgentStub, vcsStub, vcsStub, workspaceAuthStore (+18 more)

### Community 6 - "WriteError"
Cohesion: 0.05
Nodes (82): actionAttrs, atomicOperation, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs (+74 more)

### Community 7 - "API"
Cohesion: 0.06
Nodes (6): API, New(), param(), parseList(), unknownCollection(), WriteCollection()

### Community 8 - "net/http.Handler"
Cohesion: 0.03
Nodes (112): Verifier, main(), run(), connect(), main(), run(), main(), run() (+104 more)

### Community 9 - "registryStub"
Cohesion: 0.03
Nodes (28): registryStub, buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), gitEnv(), setEnv(), shellQuote() (+20 more)

### Community 10 - "New"
Cohesion: 0.04
Nodes (120): migratePath(), migrateRequest(), migrateTestAPI(), newMigrateStub(), TestMigrateFailureResponses(), TestMigrateIgnoresStorageFailures(), TestMigrateOwnerMalformedIDIsServerError(), TestMigratePermissionRules() (+112 more)

### Community 11 - "generated.go"
Cohesion: 0.03
Nodes (32): ComplexityRoot, DirectiveRoot, NotificationConfigurationResolver, OrganizationResolver, page, ProjectConnection, ProjectResolver, QueryResolver (+24 more)

### Community 12 - "net/http.Request"
Cohesion: 0.06
Nodes (36): BlockingReason(), configurationVersionResource(), parseWorkspaceQuery(), approvalGateStatus(), failedJobStatus(), optionalJSONList(), parseRunID(), stepStatusTFE() (+28 more)

### Community 13 - "stubQuerier"
Cohesion: 0.03
Nodes (19): tagStub, unknownAttrStub, Content, CreateArchiveParams, CreateContentParams, CreatePolicyOverrideParams, CreateTagParams, CreateWorkspaceTagParams (+11 more)

### Community 14 - "Workspace"
Cohesion: 0.06
Nodes (44): Executor, logSink, policyResult, policySummary, policyViolation, preparedWorkspace, redactor, toolsPaths (+36 more)

### Community 15 - "ParseFieldsets"
Cohesion: 0.05
Nodes (64): notificationConfigurationRelationships, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+56 more)

### Community 17 - ".QueryRow"
Cohesion: 0.03
Nodes (19): CountEnabledRunTriggersBySourceParams, CreateProjectAccessParams, CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, GetPolicyEvaluationByJobAndStepParams, GetStepByJobAndNumberParams, NotificationOutboxExistsForWorkspaceParams, OrganizationNameTakenByOtherParams (+11 more)

### Community 18 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (34): Claims, Type, writeMigrateJSON(), writePolicyEvaluationError(), writePolicyEvaluationJSON(), registryLimit(), writeReconciliationJSON(), writeReconciliationUnauthorized() (+26 more)

### Community 19 - "policyStub"
Cohesion: 0.04
Nodes (16): policySetChildren, policyStub, CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, ListPolicySetsForWorkspaceParams (+8 more)

### Community 20 - "github.com/vektah/gqlparser/v2/ast.SelectionSet"
Cohesion: 0.05
Nodes (13): AccessConnection, AccessEdge, NotificationTriggerConnection, NotificationTriggerEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query (+5 more)

### Community 21 - "tfe_test.go"
Cohesion: 0.05
Nodes (75): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+67 more)

### Community 22 - "Organization"
Cohesion: 0.04
Nodes (17): collectionStub, importerStubStore, migrateStub, missingOrganizationStub, policyNotifyStore, demoOrganizations(), Collection, CreateCollectionParams (+9 more)

### Community 23 - "History"
Cohesion: 0.04
Nodes (17): historyStub, artifactStore, historyStub, reliabilityStore, statusQuerier, isCancelledStatus(), publishingStore, stubQuerier (+9 more)

### Community 24 - "Team"
Cohesion: 0.06
Nodes (22): AccessTokenStore, Deps, fakeAccessTokenStore, teamStub, contains(), captureAccessRow(), captureGrantProjects(), captureGrantStore() (+14 more)

### Community 25 - "Job"
Cohesion: 0.05
Nodes (41): policyEvalFixture, Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph (+33 more)

### Community 26 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (66): atomicFailureContainer, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newJobStub(), serveJob(), serveJobWithQueue(), TestApprovalDecisionWakesTheRun(), TestCancelledJobCannotBeMovedOn() (+58 more)

### Community 27 - "New"
Cohesion: 0.06
Nodes (68): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+60 more)

### Community 28 - "time.Duration"
Cohesion: 0.05
Nodes (21): blockingLogPublisher, captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), defaultRetryDelay(), isTransient() (+13 more)

### Community 29 - "Connection"
Cohesion: 0.07
Nodes (67): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+59 more)

### Community 30 - "writePermissionDenied"
Cohesion: 0.07
Nodes (16): authorization, webhookEventAttrs, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+8 more)

### Community 31 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.06
Nodes (15): NewDispatcher(), strPtr(), Deliverer, Dispatcher, dispatcherStore, Store, sweepStore, FailStuckNotificationOutboxParams (+7 more)

### Community 32 - "workspaceStub"
Cohesion: 0.04
Nodes (8): workspaceStub, createTestWorkspace(), seedPolicyJob(), CreateWorkspaceParams, GetWorkspaceByNameParams, UpdateWorkspaceParams, WorkspaceNameTakenByOtherParams, WorkspaceNameTakenParams

### Community 33 - ".Query"
Cohesion: 0.05
Nodes (7): relationshipRows(), ApproveJobParams, GetJobByWorkspaceAndTriggerParams, ListOrganizationRelationshipIDsRow, SetJobOverrideSourceParams, SetJobVariablesParams, UpdateJobPlanChangesParams

### Community 34 - "workloadidentity_test.go"
Cohesion: 0.09
Nodes (43): decodeJWKPart(), ecCurve(), jwkKey(), rsaPublicKey(), awsSessionTags(), extractVaultToken(), loadPrivateKey(), loadPublicKey() (+35 more)

### Community 35 - "stubStore"
Cohesion: 0.07
Nodes (10): fakeStore, Store, CreateSteps(), fakeStore, CreateJobParams, CreateStepParams, ListPolicyDriftCandidatesRow, SetJobPRDetailsParams (+2 more)

### Community 36 - "crypto/rsa.PrivateKey"
Cohesion: 0.07
Nodes (44): jwksServer, signingKey, dexFixture, oidcServer, callbackAPI(), callbackServer(), TestVCSOAuthCallbackFallsBackToVCSIDAndStoresGitLabRefresh(), TestVCSOAuthCallbackGitHubRedirectsAndStoresToken() (+36 more)

### Community 37 - "CliAuthSession"
Cohesion: 0.07
Nodes (16): AuthorizeRequest, fakeStore, Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode() (+8 more)

### Community 38 - ".accept"
Cohesion: 0.09
Nodes (40): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger() (+32 more)

### Community 39 - "Flags"
Cohesion: 0.09
Nodes (45): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canApproveJob(), canManageCollection() (+37 more)

### Community 40 - "NewContext"
Cohesion: 0.06
Nodes (48): Handler(), TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication() (+40 more)

### Community 41 - "api/reconciliation_test.go"
Cohesion: 0.09
Nodes (46): newReconciliationRouter(), reconciliationRequest(), reconciliationSecret(), TestReconciliationAccessControl(), TestReconciliationAccessControlWhenAuthenticationIsUnconfigured(), TestReconciliationApplyJobIDFilterSemantics(), TestReconciliationApplyMapsErrorsTo500(), TestReconciliationApplyRejectsMalformedJSON() (+38 more)

### Community 42 - "githubApp"
Cohesion: 0.09
Nodes (10): nextLink(), splitGitHubRepository(), githubHeaders(), githubOwnerAndRepo(), Branch, BranchPage, github, githubApp (+2 more)

### Community 43 - "notificationSendAPI"
Cohesion: 0.07
Nodes (42): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+34 more)

### Community 44 - "NewService"
Cohesion: 0.09
Nodes (30): ReconciliationService, stubReconciliation, allStepsDoneOK(), Derive(), hasStepStatus(), isTerminalJobStatus(), newMemStore(), outcomePtr() (+22 more)

### Community 45 - "newStubStore"
Cohesion: 0.14
Nodes (42): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+34 more)

### Community 46 - "FederatedClaim"
Cohesion: 0.09
Nodes (8): federatedStub, fakeStore, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 47 - "NewCipher"
Cohesion: 0.11
Nodes (40): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 4: `rotatekeys` command, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs (+32 more)

### Community 48 - "log/slog.Logger"
Cohesion: 0.10
Nodes (24): shutdownTelemetryWith(), Dispatcher, NewRefresher(), redactURL(), gitEnvValue(), stringPtr(), testLogger(), testModule() (+16 more)

### Community 49 - "stubStore"
Cohesion: 0.06
Nodes (7): jobStub, stubStore, FindReusablePlanPRCommentParams, ListPolicyEvaluationsByJobRow, RecordJobPRCommentParams, SetWorkspaceLockParams, stubQuerier

### Community 50 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 51 - "strValue"
Cohesion: 0.10
Nodes (11): webhookSyncRef, strPtr(), strValue(), isAtomicRequest(), sharedWebhookProvider(), vcsConnection(), validVCSEnum(), vcsEnumOrDefault() (+3 more)

### Community 52 - "Identity"
Cohesion: 0.07
Nodes (17): groupVerifier, stubDexVerifier, stubIdentityVerifier, DexValidator, fakeVerifier, Identity, Dex, Exchanger (+9 more)

### Community 53 - "backup.go"
Cohesion: 0.12
Nodes (33): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+25 more)

### Community 54 - ".prepareWorkspace"
Cohesion: 0.09
Nodes (22): gitConfig, TestGitSourceDetection(), transient(), setEnvironment(), stringValue(), toolsGitEnv(), vcsConnection(), TestVCSAuthHeaderMappings() (+14 more)

### Community 55 - "Handler"
Cohesion: 0.11
Nodes (18): ClaimsFromContext(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue() (+10 more)

### Community 57 - "New"
Cohesion: 0.10
Nodes (28): Deps, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema(), runQuery() (+20 more)

### Community 58 - ".EnqueueJob"
Cohesion: 0.13
Nodes (15): JobQueue, stubJobQueue, fakeQueue, NewDispatcher(), fakeQueue, JobQueue, fakeQueue, JobQueue (+7 more)

### Community 59 - "Management API — `/api/v1`"
Cohesion: 0.07
Nodes (25): nestedDocument, rewriteTransport, Implemented resources, Management API — `/api/v1`, Permission enforcement, Personal access tokens — `/pat/v1`, Pull-request comment commands, Team permissions — `/access-token/v1` (+17 more)

### Community 60 - "Project"
Cohesion: 0.09
Nodes (6): dynamicStore, createTestProject(), CreateProjectParams, GetProjectByNameParams, Project, UpdateProjectParams

### Community 61 - "Service"
Cohesion: 0.12
Nodes (10): PATService, stubPATService, stubTeamTokens, TeamTokenService, stringPtr(), timePtr(), timePtr(), Service (+2 more)

### Community 62 - "failed"
Cohesion: 0.17
Nodes (27): diffPaths(), TestBitbucketDiffPaths(), azureOAuthToken(), bitbucketOAuthToken(), decodeOAuthToken(), ExchangeOAuthCode(), githubOAuthToken(), gitlabOAuthToken() (+19 more)

### Community 63 - "getJSON"
Cohesion: 0.16
Nodes (9): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), getJSON(), azure, azureRepo, Group (+1 more)

### Community 64 - "tfcClient"
Cohesion: 0.14
Nodes (12): importerSensitiveVariable, importerWorkspaceRequest, tfcClient, normalizeStateText(), derefString(), importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning() (+4 more)

### Community 65 - "Load"
Cohesion: 0.13
Nodes (27): Config, Storage, Task 2: Serve archived logs from `/tfoutput/v1`, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64() (+19 more)

### Community 66 - ".installVersion"
Cohesion: 0.10
Nodes (25): cliBuild, cliRelease, constraintTerm, versionCache, versionIndex, assetBuild(), checksum(), compareVersions() (+17 more)

### Community 67 - "authzRequest"
Cohesion: 0.18
Nodes (26): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), jobVarsBody(), TestCreateRunJobVariablesRequireManageWorkspace() (+18 more)

### Community 68 - "TeamToken"
Cohesion: 0.14
Nodes (10): contains(), New(), stringPtr(), stringSlice(), CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore (+2 more)

### Community 69 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 70 - "jobflow_test.go"
Cohesion: 0.16
Nodes (26): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+18 more)

### Community 71 - "newRegistryStub"
Cohesion: 0.13
Nodes (26): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+18 more)

### Community 72 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 74 - "._Project"
Cohesion: 0.13
Nodes (3): ProjectAccessConnection, ProjectAccessEdge, ProjectEdge

### Community 75 - "runTriggerAPI"
Cohesion: 0.14
Nodes (22): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+14 more)

### Community 76 - "packagePlanArtifacts"
Cohesion: 0.09
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 77 - "newImporterTestServer"
Cohesion: 0.19
Nodes (24): NewImporter(), newImporterHandler(), doImporterRequest(), newImporterStubStore(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates(), TestImporterForbiddenMessages() (+16 more)

### Community 78 - "Pat"
Cohesion: 0.16
Nodes (6): stringSlice(), fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 79 - "time.Time"
Cohesion: 0.15
Nodes (16): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+8 more)

### Community 80 - "sync.Mutex"
Cohesion: 0.10
Nodes (11): Validator, contextLock(), Deps, fakeQueue, publishedBatch, Queue, StreamEntry, Deps (+3 more)

### Community 81 - "Globalvar"
Cohesion: 0.15
Nodes (5): globalVarStub, variableStore, CreateGlobalVariableParams, Globalvar, UpdateGlobalVariableParams

### Community 82 - ".Put"
Cohesion: 0.11
Nodes (5): importerStubStorage, failingBackend, newImporterStubStorage(), fakeBackend, logBackend

### Community 83 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 84 - "Dispatcher"
Cohesion: 0.15
Nodes (4): Dispatcher, FailStuckRunTriggerEventsParams, ReclaimStuckRunTriggerEventsParams, RunTriggerEvent

### Community 85 - "importerHandler"
Cohesion: 0.24
Nodes (6): importerHandler, importerBlockedIP(), requireTFCHeaders(), writeImporterJSON(), writeImporterPlain(), writeImporterRateLimit()

### Community 86 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 87 - "Schedule"
Cohesion: 0.16
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 88 - "clilogin/handler.go"
Cohesion: 0.15
Nodes (13): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+5 more)

### Community 89 - "telemetry.go"
Cohesion: 0.12
Nodes (11): collectorURL(), Extract(), Setup(), SpanID(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop() (+3 more)

### Community 90 - "hcl.go"
Cohesion: 0.17
Nodes (18): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+10 more)

### Community 92 - "VCSRefresher"
Cohesion: 0.13
Nodes (8): VCSRefresher, Locker, Deps, fakeLocker, JobLocker, recordingLocker, StatusEvents, oauthCallbackURL()

### Community 93 - "newTestService"
Cohesion: 0.16
Nodes (18): fakeIssuer, TokenIssuer, ChallengeS256(), TestPKCEMatchesTheRFCVector(), VerifyS256(), NewService(), codeFromLocation(), newFakeStore() (+10 more)

### Community 94 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.10
Nodes (16): UI contract, access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization (+8 more)

### Community 95 - "config.yaml"
Cohesion: 0.10
Nodes (20): enablePasswordDB, issuer, oauth2, skipApprovalScreen, staticClients, id, name, public (+12 more)

### Community 96 - "doJSON"
Cohesion: 0.24
Nodes (5): isDigits(), retryableCommitStatus(), doJSON(), gitlab, RunStatus

### Community 97 - "webhookWriteStub"
Cohesion: 0.15
Nodes (17): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure(), TestMigrateWebhooksV1ToV2RetriesFailedSync() (+9 more)

### Community 98 - "inspect.go"
Cohesion: 0.21
Nodes (17): zipNames(), InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge() (+9 more)

### Community 99 - "Accepted limits in 1.x"
Cohesion: 0.11
Nodes (16): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Upgrade, Connection shape (+8 more)

### Community 100 - "newTestExecutor"
Cohesion: 0.15
Nodes (15): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestWorkspaceLockHoldsTheRun(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor() (+7 more)

### Community 102 - "plan.go"
Cohesion: 0.19
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 104 - "Compatibility contract"
Cohesion: 0.11
Nodes (17): Compatibility contract, Compatibility tests, Database, Discovery, Dynamic credentials — workload identity, Executor contract, Executor logs — `/tfoutput/v1`, Live log ingestion — `/logs` (+9 more)

### Community 105 - ".resolveImportCommands"
Cohesion: 0.12
Nodes (13): branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey(), confinedDir(), derefString() (+5 more)

### Community 106 - "literal.go"
Cohesion: 0.16
Nodes (15): Literal, TestWriteRunVariablesFileIsSortedPrivateAndReplaced(), writeRunVariablesFile(), Parse(), removeIndentation(), TestParseAcceptsTheHCLForms(), TestParseDecodesEscapes(), TestParseDecodesHeredocs() (+7 more)

### Community 107 - "ListSpec"
Cohesion: 0.21
Nodes (6): exists(), likePattern(), relate(), Attr, Kind, ListSpec

### Community 108 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 109 - "Event"
Cohesion: 0.20
Nodes (7): busEvents, EventSource, fakeEvents, TestPGStoreReconcileConcurrentCallsApplyOnce(), Bus, Event, recordingPublisher

### Community 110 - "with"
Cohesion: 0.12
Nodes (17): with, bun-version, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref (+9 more)

### Community 111 - "jobs"
Cohesion: 0.14
Nodes (17): if, permissions, runs-on, if, permissions, runs-on, jobs, chart (+9 more)

### Community 112 - "Metrics"
Cohesion: 0.13
Nodes (5): Deps, Metrics, Pinger, DeliveryMetrics, deliveryRecorder

### Community 114 - "loadPage"
Cohesion: 0.16
Nodes (7): collectionSpec, DB, failingDB, listArgs, afterString(), loadPage(), parsePage()

### Community 115 - "notification/payload.go"
Cohesion: 0.22
Nodes (15): channelLabel(), Configuration, networkCause(), parseRetryAfter(), buildSlack(), buildTeams(), buildWebhook(), capitalize() (+7 more)

### Community 116 - "deliver_test.go"
Cohesion: 0.25
Nodes (16): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+8 more)

### Community 117 - "notification/payload_test.go"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 118 - "addDestination"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 119 - "applyChangesFromLog"
Cohesion: 0.21
Nodes (16): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+8 more)

### Community 120 - "listQuery"
Cohesion: 0.14
Nodes (12): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+4 more)

### Community 121 - "IssuerKeys"
Cohesion: 0.20
Nodes (6): IssuerKeys, Service, audiences(), authorized(), claimsMatch(), claimValueMatches()

### Community 122 - "RSQL filters in SQL — design"
Cohesion: 0.13
Nodes (11): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+3 more)

### Community 123 - "postgres"
Cohesion: 0.13
Nodes (16): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, runs-on, services, services, executor-e2e, env (+8 more)

### Community 124 - "name"
Cohesion: 0.19
Nodes (16): steps, runs-on, steps, runs-on, steps, image-scan, integration, secret-scan (+8 more)

### Community 125 - "bitbucket"
Cohesion: 0.27
Nodes (5): azureEventTypes(), bitbucketEvents(), ownerAndRepo(), bitbucket, WebhookSpec

### Community 126 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 127 - "proxyTestAPI"
Cohesion: 0.30
Nodes (14): roundTripFunc, proxyRequest(), proxyStubQuerier(), proxyTestAPI(), TestProxyAllowsProjectAccessAndRejectsMissingWorkspace(), TestProxyBlocksSensitiveVariableInURL(), TestProxyBlocksSSRFDestination(), TestProxyDoesNotFollowRedirects() (+6 more)

### Community 128 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 129 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 130 - "webhook/providers.go"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 131 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 132 - "go"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 133 - ".registryOrganization"
Cohesion: 0.23
Nodes (3): providerWarnings(), validRegistryIdentifier(), validRegistryVersion()

### Community 134 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 135 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 136 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 137 - "steps"
Cohesion: 0.18
Nodes (14): steps, SSH_KEY, TERRAKUBE_ACCEPTANCE_BINARY, TERRAKUBE_E2E_UI_DIR, UPSTREAM_SHA, UPSTREAM_TAG, ui-e2e, steps (+6 more)

### Community 138 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 139 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 140 - "Parse"
Cohesion: 0.23
Nodes (13): Parse(), dump(), TestParse(), TestParseRejects(), ptr(), seedWorkspaces(), TestListPageBetween(), TestListPageFilters() (+5 more)

### Community 141 - "notification_outbox"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 142 - "metricsSource"
Cohesion: 0.19
Nodes (4): metricsSource, fakeStats, StatsSource, CountJobsByStatusRow

### Community 144 - "NewShared"
Cohesion: 0.37
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 145 - "dev-services.sh"
Cohesion: 0.28
Nodes (10): container_exists(), down(), ensure_network(), ensure_volume(), dev-services.sh script, status(), up(), wipe() (+2 more)

### Community 146 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 147 - "S3"
Cohesion: 0.20
Nodes (8): S3, cleanKey(), TestCleanKey(), cleanFolderPrefix(), NewS3(), s3CopySource(), TestS3MovePrefixCopiesAllPages(), S3

### Community 148 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 149 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 150 - "io.Reader"
Cohesion: 0.21
Nodes (5): newMemStorage(), fakeStorage, fixture, memObject, memStorage

### Community 151 - "graphql/models.go"
Cohesion: 0.17
Nodes (11): Access, Job, JobStatusEvent, NotificationConfiguration, NotificationTrigger, Organization, Project, ProjectAccess (+3 more)

### Community 153 - "releases_test.go"
Cohesion: 0.36
Nodes (11): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+3 more)

### Community 154 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 156 - ".serve"
Cohesion: 0.27
Nodes (8): proxyHandler, proxyVar, interpolateProxyBody(), proxyPostMediaType(), replaceVars(), replaceVarsInURL(), TestInterpolateProxyBody(), writeProxyText()

### Community 157 - "api"
Cohesion: 0.22
Nodes (11): api, affinity, nodeSelector, replicaCount, resources, service, tolerations, service (+3 more)

### Community 158 - "New"
Cohesion: 0.35
Nodes (11): Store, New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature() (+3 more)

### Community 159 - "steps"
Cohesion: 0.31
Nodes (11): steps, steps, GH_TOKEN, SSH_KEY, steps, steps, env, id (+3 more)

### Community 160 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 161 - "newDispatcherFixture"
Cohesion: 0.29
Nodes (10): strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace(), TestTickSkipsLockedWorkspaceAndUnparseableCron() (+2 more)

### Community 162 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 163 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 164 - "Terrakube Go — agent guide"
Cohesion: 0.20
Nodes (9): Commands, Compatibility gotchas, Git and PRs, graphify, Layout, Non-negotiables, Terrakube Go — agent guide, Verification details (+1 more)

### Community 165 - "net/http.Header"
Cohesion: 0.24
Nodes (5): atomicErrorWriter, atomicErrorDetails(), newAtomicErrorWriter(), writeAtomicFailure(), headerValue()

### Community 168 - "Contributing"
Cohesion: 0.20
Nodes (9): Browser end-to-end test, Checks, Commits and pull requests, Compatibility, Contributing, Executor integration test, Generated code, License (+1 more)

### Community 169 - "env"
Cohesion: 0.20
Nodes (10): env, TERRAKUBE_CORS_ORIGINS, TERRAKUBE_ENV, TERRAKUBE_HOSTNAME, TERRAKUBE_IMPORTER_ALLOWED_URL, TERRAKUBE_LOG_LEVEL, TERRAKUBE_MODULE_REFRESH_INTERVAL, TERRAKUBE_OTLP_ENDPOINT (+2 more)

### Community 170 - "ingress"
Cohesion: 0.20
Nodes (10): host, paths, ingress, annotations, className, enabled, hosts, tls (+2 more)

### Community 171 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 174 - "opabinary_test.go"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 175 - "newService"
Cohesion: 0.29
Nodes (9): dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret(), TestVerifyRejectsAnExpiredToken() (+1 more)

### Community 176 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 178 - "Chart.yaml"
Cohesion: 0.22
Nodes (8): apiVersion, appVersion, description, home, name, sources, type, version

### Community 179 - "values.yaml"
Cohesion: 0.22
Nodes (8): dex, audienceValidation, clientID, enabled, issuerURL, existingSecret, fullnameOverride, nameOverride

### Community 180 - "storage"
Cohesion: 0.22
Nodes (9): size, storageClass, endpoint, region, usePathStyle, storage, local, s3 (+1 more)

### Community 181 - "redis"
Cohesion: 0.28
Nodes (9): persistence, size, storageClass, persistence, redis, enabled, image, persistence (+1 more)

### Community 182 - "Import and export"
Cohesion: 0.28
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 183 - "Observability"
Cohesion: 0.25
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 184 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 185 - "Address"
Cohesion: 0.36
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 186 - "publish"
Cohesion: 0.22
Nodes (9): dockerfile, service, publish, include, if, needs, runs-on, strategy (+1 more)

### Community 188 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 189 - "api"
Cohesion: 0.25
Nodes (8): build, ports, profiles, SERVICE, args, context, dockerfile, api

### Community 190 - "environment"
Cohesion: 0.25
Nodes (8): environment, TERRAKUBE_DATABASE_URL, TERRAKUBE_ENV, TERRAKUBE_LOG_LEVEL, TERRAKUBE_PUBLIC_URL, TERRAKUBE_REDIS_URL, TERRAKUBE_STORAGE_LOCAL_PATH, TERRAKUBE_STORAGE_TYPE

### Community 191 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, environment, image, ports, volumes, postgres

### Community 192 - "Kubernetes"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 193 - "M4 run logs and artifacts — design"
Cohesion: 0.25
Nodes (7): Approaches considered, Decisions, Goals, Intent, M4 run logs and artifacts — design, Non-goals, What is left to the builder

### Community 194 - "release.yml"
Cohesion: 0.25
Nodes (7): name, on, push, release, permissions, tags, types

### Community 195 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 196 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 197 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 198 - "Terrakube Go"
Cohesion: 0.25
Nodes (8): Compatibility notes, Configuration, Developing, Quick start, Repository layout, Requirements, Roadmap, Terrakube Go

### Community 199 - "load-test.sh"
Cohesion: 0.25
Nodes (5): GQL, LC_ALL, ORG_ID, ORG_NAME, load-test.sh script

### Community 200 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 201 - "tofu-state-conformance.sh"
Cohesion: 0.25
Nodes (6): tofu-state-conformance.sh script, TF_HTTP_PASSWORD, TF_HTTP_USERNAME, TF_IN_AUTOMATION, TF_LOG, TF_LOG_PATH

### Community 202 - "services"
Cohesion: 0.29
Nodes (6): name, services, volumes, minio-data, postgres-data, redis-data

### Community 203 - "minio"
Cohesion: 0.29
Nodes (7): minio, bucket, bucketInitImage, createBucket, enabled, image, resources

### Community 204 - "Upgrading and version support"
Cohesion: 0.29
Nodes (7): Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0, Upgrade from v1.3.0, Upgrade from v1.4.0, Upgrading and version support, Versioning

### Community 205 - "go_pkg_unicode"
Cohesion: 0.43
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 207 - "bashToolsPath"
Cohesion: 0.38
Nodes (7): bashToolsPath(), groovyClasspath(), sourceDirectories(), sourceFiles(), TestBashToolsPathAddsScriptsAndToolsTree(), TestGroovyClasspathAddsEverySourceDirectory(), uniqueStrings()

### Community 208 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 209 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 210 - "smoke.sh"
Cohesion: 0.48
Nodes (5): expect_status(), gql_query(), req(), smoke.sh script, status()

### Community 211 - "healthcheck"
Cohesion: 0.53
Nodes (6): interval, retries, test, timeout, healthcheck, healthcheck

### Community 212 - "executor"
Cohesion: 0.33
Nodes (6): executor, affinity, nodeSelector, replicaCount, resources, tolerations

### Community 213 - "postgres"
Cohesion: 0.33
Nodes (6): postgres, database, enabled, image, resources, user

### Community 214 - "registry"
Cohesion: 0.33
Nodes (6): registry, affinity, nodeSelector, replicaCount, resources, tolerations

### Community 215 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 216 - "DispatchEvaluation"
Cohesion: 0.47
Nodes (5): EvaluationRequest, EvaluationStore, JobQueue, DispatchEvaluation(), failEvaluationJob()

### Community 218 - "vcsTestAPI"
Cohesion: 0.53
Nodes (6): newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSIncludeWorkspace(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 219 - "names.go"
Cohesion: 0.60
Nodes (5): ValidateOrganization(), ValidateProject(), validateRequiredAndLength(), validateSlug(), ValidateWorkspace()

### Community 221 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 222 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 223 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 224 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 225 - "actionFilter"
Cohesion: 0.50
Nodes (3): actionFilter, parseActionFilter(), TestParseActionFilter()

### Community 226 - "depends_on"
Cohesion: 0.40
Nodes (5): depends_on, postgres, redis, condition, condition

### Community 227 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 228 - "redis"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, redis

### Community 229 - "TestUpgradeFromV050"
Cohesion: 0.40
Nodes (4): Upgrade, migrationsUpTo(), TestUpgradeFromV050(), withSearchPath()

### Community 230 - "withRunVariablesFile"
Cohesion: 0.40
Nodes (5): addRunVariablesArgument(), lastEnvironmentValue(), TestRunVariablesFileArgumentQuotesThePath(), TestWithRunVariablesFileAppendsToExistingCommandArguments(), withRunVariablesFile()

### Community 231 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 232 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 233 - "sqlc workflow"
Cohesion: 0.40
Nodes (4): Rules, sqlc workflow, Steps, Verification

### Community 234 - "Stacked PRs"
Cohesion: 0.40
Nodes (4): PR template, Rules, Stacked PRs, Workflow

### Community 235 - "Terrakube compatibility"
Cohesion: 0.40
Nodes (4): Checklist, Known discrepancies, Terrakube compatibility, Workflow

### Community 236 - "tfe-smoke.sh"
Cohesion: 0.70
Nodes (4): expect_status(), req(), tfe-smoke.sh script, status()

### Community 238 - "env"
Cohesion: 0.67
Nodes (4): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env

### Community 239 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 240 - "templateTestAPI"
Cohesion: 0.67
Nodes (4): newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI(), TestTemplateRejectsUnknownAttributes()

### Community 241 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 242 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 243 - "0045_github_app_token.sql"
Cohesion: 0.83
Nodes (3): github_app_token, index_app_id_installation_id, index_app_id_owner

### Community 244 - "Local dev stack"
Cohesion: 0.50
Nodes (3): Local dev stack, Notes, Ports and images

### Community 247 - "runBranchRefusal"
Cohesion: 1.00
Nodes (3): configuredBranch(), runBranchRefusal(), shortRef()

## Knowledge Gaps
- **14 isolated node(s):** `github.com/aminbenmansour/terrakube-go`, `LC_ALL`, `ORG_NAME`, `ORG_ID`, `GQL` (+9 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 784 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **89 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `api/main.go`, `context.Context`, `testing.T`, `Vc`, `net/http.Handler`, `registryStub`, `New`, `net/http.Request`, `stubQuerier`, `metricsSource`, `Workspace`, `.QueryRow`, `net/http.ResponseWriter`, `policyStub`, `tfe_test.go`, `Organization`, `History`, `Team`, `Job`, `net/http/httptest.ResponseRecorder`, `New`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `workspaceStub`, `.Query`, `stubStore`, `crypto/rsa.PrivateKey`, `CliAuthSession`, `NewContext`, `notificationSendAPI`, `FederatedClaim`, `NewCipher`, `log/slog.Logger`, `stubStore`, `Address`, `New`, `.EnqueueJob`, `Project`, `TeamToken`, `newRegistryStub`, `Pat`, `sync.Mutex`, `Globalvar`, `Dispatcher`, `Schedule`, `vcsTestAPI`, `VCSRefresher`, `Dispatcher`, `newTestExecutor`, `templateTestAPI`, `proxyTestAPI`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/aminbenmansour/terrakube-go`, `LC_ALL`, `ORG_NAME` to the rest of the system?**
  _14 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `api/main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.10543413039430033 - nodes in this community are weakly interconnected._
- **Why does `Queries` connect `Querier` to `api/main.go`, `context.Context`, `Vc`, `registryStub`, `Parse`, `stubQuerier`, `metricsSource`, `.QueryRow`, `policyStub`, `Organization`, `History`, `Team`, `New`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `workspaceStub`, `.Query`, `stubStore`, `CliAuthSession`, `FederatedClaim`, `NewCipher`, `stubStore`, `Address`, `Project`, `TeamToken`, `Node`, `Pat`, `Globalvar`, `Dispatcher`, `Schedule`, `SortKey`, `ListSpec`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `context.Context` be split into smaller, more focused modules?**
  _Cohesion score 0.01549946676146463 - nodes in this community are weakly interconnected._
- **Why does `API` connect `API` to `api/main.go`, `.registryOrganization`, `WriteError`, `net/http.Handler`, `registryStub`, `ParseFieldsets`, `net/http.ResponseWriter`, `strValue`, `Team`, `writePermissionDenied`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._