# Graph Report - terrakube-mi  (2026-12-20)

## Corpus Check
- 865 files · ~545,863 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 25 file(s) not represented in the graph (top: .graphql 10, (none) 8, .example 1)

## Summary
- 8111 nodes · 44051 edges · 362 communities (246 shown, 116 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 6329 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `d9ff0225`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- api/main.go
- context.Context
- testing.T
- store.Querier
- executionContext
- Vc
- net/http.ResponseWriter
- net/http.Request
- run
- store.Module
- New
- Resolver
- WriteResource
- Workspacetag
- Executor
- Resource
- github.com/99designs/gqlgen/graphql.Marshaler
- RepoWebhook
- Handler
- PolicySet
- NotificationTriggerConnection
- tfe_test.go
- Collection
- History
- Team
- storage.Backend
- net/http/httptest.ResponseRecorder
- New
- time.Duration
- Connection
- net/http.Handler
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- store.Job
- workloadidentity_test.go
- fakeStore
- crypto/rsa.PrivateKey
- CliAuthSession
- webhook/providers.go
- Flags
- .Query
- api/reconciliation_test.go
- githubApp
- notificationSendAPI
- NewService
- newStubStore
- FederatedClaim
- Job
- Refresher
- fakeStore
- models
- strValue
- Identity
- Import
- .prepareWorkspace
- Handler
- Secret encryption at rest — design
- .EnqueueJob
- Management API — `/api/v1`
- stubQuerier
- Node
- failed
- azure
- importerHandler
- Load
- .binaryFor
- authzRequest
- TeamToken
- upstreamCapture
- jobflow_test.go
- newRegistryStub
- 0001_core.sql
- workspaceStub
- ._Project
- runTriggerAPI
- artifacts_bundle_test.go
- newImporterTestServer
- Pat
- time.Time
- New
- Queries
- io.Reader
- with
- ._Template
- importerHandler
- importer_client.go
- .Stat
- clilogin/handler.go
- Tag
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
- ._WorkspaceTag
- Compatibility contract
- jobflow.Step
- literal.go
- ListSpec
- clilogin/handler_test.go
- sync.Mutex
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
- Task 2: Store list builder and resource specs
- Service
- RSQL filters in SQL — design
- postgres
- name
- bitbucket
- 0030_policy.sql
- proxyTestAPI
- pat.py
- package.json
- New
- organization
- go
- .Verify
- image
- store.Globalvar
- Secret key rotation — design
- steps
- provider-acceptance
- resolver
- newService
- notification_outbox
- parseHCLItems
- NewShared
- dev-services.sh
- dex-config.yaml
- .Sweep
- jobs
- ui.go
- NewPublicRegistry
- graphql/models.go
- models_gen.go
- releases_test.go
- Parse
- newFakeProvider
- Variable
- api
- Organization
- steps
- generated.go
- Version
- 0005_graphql_entities.sql
- 0029_provider_module.sql
- Terrakube Go — agent guide
- net/http.Header
- sshAgentStub
- store.Ssh
- Contributing
- env
- ingress
- Runbook
- Dispatcher
- encryptedStore
- opabinary_test.go
- PolicyExemption
- Repository
- parser
- Chart.yaml
- values.yaml
- storage
- redis
- Import and export
- Observability
- REST contract, captured from upstream
- query.go
- publish
- Template
- store.Workspace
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
- backendconfig.go
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- bashToolsPath
- workspace_run_trigger
- webhook
- smoke.sh
- healthcheck
- executor
- postgres
- registry
- Threat model
- SortKey
- ModuleVersion
- idsFrom
- Provider
- page
- executor-e2e.sh
- ui-smoke.sh
- capture.sh
- Security policy
- Action
- depends_on
- minio
- redis
- Federated
- Schedule
- 0024_run_trigger_dispatch.sql
- sqlc workflow
- Stacked PRs
- Terrakube compatibility
- tfe-smoke.sh
- Implementation
- env
- Dispatcher
- fakeQuerier
- 0016_cli_auth_session.sql
- 0031_federated.sql
- 0045_github_app_token.sql
- Local dev stack
- Collection
- transientError
- Project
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
- unknownAttrStub
- PolicySetParameter
- webhook/providers.go
- PolicyAttachment
- .Get
- commentFixture
- grantsAPI
- .ListStepsByJob
- policyStub
- .CreateProjectAccess
- Content
- .GetProject
- PolicyEvaluation
- .CreateAccess
- dispatcherStore
- registryStub
- callbackAPI
- renderChangesTable
- .CreateNotificationTrigger
- .ListOrganizations
- fakeStore
- TempArchive
- ListOrganizationRelationshipIDsRow
- WorkspaceNameTakenParams
- Address
- branchRestrictionRefusal
- ListNotificationDeliveriesByWorkspaceRow
- .IssueCliAuthCode
- jobAddressArguments
- ResourceIdentifier
- .SoftDeletePat
- .CreateRepoWebhookDelivery
- .SoftDeleteTeamToken
- metricsSource
- authorized
- FailStuckNotificationOutboxParams
- .ReclaimStuckNotificationOutbox
- .FindReusablePlanPRComment
- .RecordJobPRComment
- .ListSSHKeySecretsAfter
- .ListVCSSecretsAfter
- discoveryStub
- .AddNotificationConfigurationTemplate
- .MigrateWorkspaceProject
- .SetJobPlanArtifacts
- .SetVariableSecret
- .SetVCSSecrets

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Queries` - 386 edges
3. `API` - 371 edges
4. `New()` - 233 edges
5. `WriteError()` - 207 edges
6. `stubQuerier` - 205 edges
7. `param()` - 119 edges
8. `ParseFieldsets()` - 111 edges
9. `Executor` - 102 edges
10. `stubQuerier` - 87 edges

## Surprising Connections (you probably didn't know these)
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 2: Serve archived logs from `/tfoutput/v1`` --references--> `Storage`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/config/config.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go
- `Task 3: `/access-token/v1` permission endpoints` --references--> `Permissions`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go

## Import Cycles
- None detected.

## Communities (362 total, 116 thin omitted)

### Community 0 - "api/main.go"
Cohesion: 0.10
Nodes (63): agentAttrs, atomicErrorContainer, atomicErrorItem, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest (+55 more)

### Community 1 - "context.Context"
Cohesion: 0.04
Nodes (5): stubQuerier, defaultAzureManagedIdentityToken(), CreateOrganizationParams, NotificationTrigger, UpdateAccessParams

### Community 2 - "testing.T"
Cohesion: 0.01
Nodes (248): stubIdentityVerifier, archiveLimits, tarEntry, expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups() (+240 more)

### Community 3 - "store.Querier"
Cohesion: 0.02
Nodes (9): replay, NewPGStore(), PGStore, DeleteWebhookDeliveryParams, RecordWebhookDeliveryParams, SetGlobalVariableSecretParams, SetJobApprovalTeamParams, SetNotificationSecretParams (+1 more)

### Community 5 - "Vc"
Cohesion: 0.09
Nodes (8): callbackStub, refreshStub, vcsStub, vcsStub, CreateVCSParams, UpdateVCSParams, UpdateVCSTokenParams, Vc

### Community 6 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (86): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+78 more)

### Community 7 - "net/http.Request"
Cohesion: 0.06
Nodes (11): API, New(), param(), parseList(), unknownCollection(), withAuthorization(), providerWarnings(), validRegistryIdentifier() (+3 more)

### Community 8 - "run"
Cohesion: 0.02
Nodes (154): main(), run(), shutdownTelemetryWith(), startScheduler(), watchLease(), connect(), main(), run() (+146 more)

### Community 9 - "store.Module"
Cohesion: 0.12
Nodes (4): refreshStore, CreateModuleParams, GetModuleByOrganizationAndNameParams, UpdateModuleParams

### Community 10 - "New"
Cohesion: 0.04
Nodes (119): migratePath(), migrateRequest(), migrateTestAPI(), newMigrateStub(), TestMigrateFailureResponses(), TestMigrateIgnoresStorageFailures(), TestMigrateOwnerMalformedIDIsServerError(), TestMigratePermissionRules() (+111 more)

### Community 11 - "Resolver"
Cohesion: 0.07
Nodes (11): DB, failingDB, ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule(), streamEvents() (+3 more)

### Community 12 - "WriteResource"
Cohesion: 0.06
Nodes (33): writePolicyEvaluationError(), writePolicyEvaluationJSON(), capLine(), writeOK(), BlockingReason(), writeIndex(), configurationVersionResource(), approvalGateStatus() (+25 more)

### Community 13 - "Workspacetag"
Cohesion: 0.11
Nodes (4): tagStub, CreateWorkspaceTagParams, UpdateWorkspaceTagValueParams, Workspacetag

### Community 14 - "Executor"
Cohesion: 0.05
Nodes (43): Executor, logSink, policyResult, policySummary, policyViolation, preparedWorkspace, redactor, toolsPaths (+35 more)

### Community 15 - "Resource"
Cohesion: 0.06
Nodes (63): notificationConfigurationRelationships, policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource() (+55 more)

### Community 16 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.07
Nodes (3): AccessConnection, AccessEdge, ProjectEdge

### Community 17 - "RepoWebhook"
Cohesion: 0.09
Nodes (6): CreateRepoWebhookParams, RepoWebhook, UpdateRepoWebhookDeliveryStatusParams, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams, sharedStub

### Community 18 - "Handler"
Cohesion: 0.12
Nodes (18): Claims, Type, ClaimsFromContext(), Classify(), TestClassify(), TestEffectiveStepIDFromJTI(), runnerClaims(), claimsFromContext() (+10 more)

### Community 19 - "PolicySet"
Cohesion: 0.13
Nodes (3): ListPolicySetsForWorkspaceParams, PolicySet, UpdatePolicySetParams

### Community 21 - "tfe_test.go"
Cohesion: 0.06
Nodes (69): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow() (+61 more)

### Community 22 - "Collection"
Cohesion: 0.07
Nodes (6): collectionStub, CreateItemParams, CreateReferenceParams, Item, Reference, UpdateItemParams

### Community 23 - "History"
Cohesion: 0.05
Nodes (12): historyStub, artifactStore, historyStub, CreateHistoryParams, GetArchiveRow, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History (+4 more)

### Community 24 - "Team"
Cohesion: 0.10
Nodes (9): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore, OrganizationStore, CreateTeamParams, ListTeamsByOrganizationAndNamesParams, Team (+1 more)

### Community 25 - "storage.Backend"
Cohesion: 0.04
Nodes (35): AccessTokenStore, Deps, policyEvalFixture, Validator, Verifier, Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus (+27 more)

### Community 26 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.05
Nodes (73): atomicFailureContainer, nestedStub, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory() (+65 more)

### Community 27 - "New"
Cohesion: 0.05
Nodes (83): pageMeta, parseActionFilter(), newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression() (+75 more)

### Community 28 - "time.Duration"
Cohesion: 0.05
Nodes (24): waitFor(), blockingLogPublisher, captureLogPublisher, fakeQueue, JobQueue, LogPublisher, defaultRetryDelay(), parseAttempt() (+16 more)

### Community 29 - "Connection"
Cohesion: 0.07
Nodes (52): TestAzureManagedIdentityDiscoveryStaysUnsupported(), TestAzureManagedIdentityMintFailureIsReported(), TestAzureManagedIdentityMintsForProviderOperations(), withAzureManagedIdentityToken(), newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles() (+44 more)

### Community 30 - "net/http.Handler"
Cohesion: 0.03
Nodes (59): authorization, proxyHandler, proxyVar, Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON() (+51 more)

### Community 31 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.18
Nodes (4): Store, sweepStore, GithubAppToken, WebhookDelivery

### Community 32 - "store.Job"
Cohesion: 0.06
Nodes (25): EvaluationStore, cancelRunStore, reliabilityStore, statusQuerier, isCancelledStatus(), captureJobs(), failEvaluationJob(), driftSourceJob() (+17 more)

### Community 34 - "workloadidentity_test.go"
Cohesion: 0.09
Nodes (43): decodeJWKPart(), ecCurve(), jwkKey(), rsaPublicKey(), awsSessionTags(), extractVaultToken(), loadPrivateKey(), loadPublicKey() (+35 more)

### Community 35 - "fakeStore"
Cohesion: 0.10
Nodes (7): Dispatcher, fakeStore, Store, fakeStore, CreateStepParams, ListPolicyDriftCandidatesRow, SetWorkspaceLastJobParams

### Community 36 - "crypto/rsa.PrivateKey"
Cohesion: 0.08
Nodes (41): jwksServer, signingKey, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey() (+33 more)

### Community 37 - "CliAuthSession"
Cohesion: 0.08
Nodes (14): Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+6 more)

### Community 38 - "webhook/providers.go"
Cohesion: 0.09
Nodes (34): prBranchAllowed(), TestPullRequestBranchAllowed(), TestTerrakubeCommandParsing(), globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex() (+26 more)

### Community 39 - "Flags"
Cohesion: 0.06
Nodes (58): fakeAccessTokenStore, Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, contains() (+50 more)

### Community 40 - ".Query"
Cohesion: 0.05
Nodes (13): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+5 more)

### Community 41 - "api/reconciliation_test.go"
Cohesion: 0.08
Nodes (47): newReconciliationRouter(), reconciliationRequest(), reconciliationSecret(), TestReconciliationAccessControl(), TestReconciliationAccessControlWhenAuthenticationIsUnconfigured(), TestReconciliationApplyJobIDFilterSemantics(), TestReconciliationApplyMapsErrorsTo500(), TestReconciliationApplyRejectsMalformedJSON() (+39 more)

### Community 42 - "githubApp"
Cohesion: 0.09
Nodes (9): nextLink(), splitGitHubRepository(), githubOwnerAndRepo(), Branch, BranchPage, github, githubApp, provider (+1 more)

### Community 43 - "notificationSendAPI"
Cohesion: 0.08
Nodes (41): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+33 more)

### Community 44 - "NewService"
Cohesion: 0.10
Nodes (29): ReconciliationService, stubReconciliation, allStepsDoneOK(), Derive(), hasStepStatus(), isTerminalJobStatus(), newMemStore(), outcomePtr() (+21 more)

### Community 45 - "newStubStore"
Cohesion: 0.13
Nodes (45): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+37 more)

### Community 46 - "FederatedClaim"
Cohesion: 0.16
Nodes (4): federatedStub, CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 47 - "Job"
Cohesion: 0.07
Nodes (5): ApproveJobParams, GetJobByWorkspaceAndTriggerParams, SetJobOverrideSourceParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams

### Community 48 - "Refresher"
Cohesion: 0.08
Nodes (37): TestModuleRefreshMintsAzureManagedIdentityToken(), TestModuleRefreshReportsAzureManagedIdentityMintFailure(), gitEnv(), redactURL(), setEnv(), shellQuote(), sshGitEnv(), stringOrEmpty() (+29 more)

### Community 49 - "fakeStore"
Cohesion: 0.09
Nodes (5): fakeStore, CreateRunTriggerParams, RecordRunTriggerEventParams, UpdateRunTriggerParams, WorkspaceRunTrigger

### Community 50 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 51 - "strValue"
Cohesion: 0.08
Nodes (17): atomicOperation, webhookEventAttrs, webhookSyncRef, strPtr(), strValue(), atomicOperationCode(), atomicWorkspaceHref(), isAtomicRequest() (+9 more)

### Community 52 - "Identity"
Cohesion: 0.07
Nodes (24): groupVerifier, PATService, stubDexVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier, Identity (+16 more)

### Community 53 - "Import"
Cohesion: 0.10
Nodes (35): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+27 more)

### Community 54 - ".prepareWorkspace"
Cohesion: 0.09
Nodes (24): gitConfig, TestGitSourceDetection(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), transient(), setEnvironment() (+16 more)

### Community 55 - "Handler"
Cohesion: 0.05
Nodes (39): recordingLocker, applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), contextLock(), parseContextPatch(), protectContextRevisions() (+31 more)

### Community 57 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 58 - ".EnqueueJob"
Cohesion: 0.14
Nodes (17): JobQueue, stubJobQueue, EvaluationRequest, fakeQueue, JobQueue, DispatchEvaluation(), fakeQueue, JobQueue (+9 more)

### Community 59 - "Management API — `/api/v1`"
Cohesion: 0.08
Nodes (25): rewriteTransport, Executor contract, Implemented resources, Management API — `/api/v1`, Permission enforcement, Personal access tokens — `/pat/v1`, Pull-request comment commands, Team permissions — `/access-token/v1` (+17 more)

### Community 60 - "stubQuerier"
Cohesion: 0.10
Nodes (6): policyCheckOutput(), CreatePolicyOverrideParams, PolicyOverride, SetJobAddressesParams, UpdateWorkspacePolicyComplianceParams, stubQuerier

### Community 61 - "Node"
Cohesion: 0.14
Nodes (4): actionFilter, stubLists, Node, Lister

### Community 62 - "failed"
Cohesion: 0.19
Nodes (25): diffPaths(), TestBitbucketDiffPaths(), azureOAuthToken(), bitbucketOAuthToken(), decodeOAuthToken(), ExchangeOAuthCode(), githubOAuthToken(), gitlabOAuthToken() (+17 more)

### Community 63 - "azure"
Cohesion: 0.17
Nodes (9): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), getJSON(), azure, azureRepo, Group (+1 more)

### Community 64 - "importerHandler"
Cohesion: 0.13
Nodes (12): importerSensitiveVariable, importerWorkspaceRequest, tfcClient, normalizeStateText(), derefString(), importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning() (+4 more)

### Community 65 - "Load"
Cohesion: 0.12
Nodes (30): Config, S3, Storage, Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst() (+22 more)

### Community 66 - ".binaryFor"
Cohesion: 0.10
Nodes (25): cliBuild, cliRelease, constraintTerm, versionCache, versionIndex, assetBuild(), checksum(), compareVersions() (+17 more)

### Community 67 - "authzRequest"
Cohesion: 0.18
Nodes (26): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), jobVarsBody(), TestCreateRunJobVariablesRequireManageWorkspace() (+18 more)

### Community 68 - "TeamToken"
Cohesion: 0.12
Nodes (14): stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret() (+6 more)

### Community 69 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 70 - "jobflow_test.go"
Cohesion: 0.11
Nodes (34): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+26 more)

### Community 71 - "newRegistryStub"
Cohesion: 0.12
Nodes (26): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+18 more)

### Community 72 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 73 - "workspaceStub"
Cohesion: 0.07
Nodes (4): workspaceStub, CreateWorkspaceParams, UpdateWorkspaceParams, WorkspaceNameTakenByOtherParams

### Community 75 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 76 - "artifacts_bundle_test.go"
Cohesion: 0.10
Nodes (22): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+14 more)

### Community 77 - "newImporterTestServer"
Cohesion: 0.20
Nodes (23): NewImporter(), newImporterHandler(), doImporterRequest(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates(), TestImporterForbiddenMessages(), TestImporterImportNoStateAndNoCollections() (+15 more)

### Community 78 - "Pat"
Cohesion: 0.20
Nodes (5): stringSlice(), fakeStore, Store, CreatePatParams, Pat

### Community 79 - "time.Time"
Cohesion: 0.15
Nodes (16): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+8 more)

### Community 80 - "New"
Cohesion: 0.26
Nodes (14): New(), discardLogger(), logsBody(), mounted(), postLogs(), TestAppendLogsAcceptsAnEmptyRequestAndRejectsMalformedJSON(), TestAppendLogsCapsEachLineAtTheConfiguredBytes(), TestAppendLogsRejectsBodiesOverTheLimit() (+6 more)

### Community 81 - "Queries"
Cohesion: 0.04
Nodes (12): createTestProject(), createTestWorkspace(), seedPolicyJob(), CountEnabledRunTriggersBySourceParams, CreateWebhookEventParams, CreateWebhookParams, GetWorkspaceByNameParams, NotificationOutboxExistsForWorkspaceParams (+4 more)

### Community 82 - "io.Reader"
Cohesion: 0.09
Nodes (10): importerStubStorage, failingBackend, failingKeyBackend, memoryBackend, newImporterStubStorage(), newMemStorage(), fakeBackend, logBackend (+2 more)

### Community 83 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 85 - "importerHandler"
Cohesion: 0.20
Nodes (9): importerHandler, importerBlockedIP(), requireTFCHeaders(), writeImporterJSON(), writeImporterPlain(), writeImporterRateLimit(), DisallowedDestination(), blockedAddress() (+1 more)

### Community 86 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 87 - ".Stat"
Cohesion: 0.11
Nodes (9): recordingMover, cleanKey(), TestCleanKey(), cleanFolderPrefix(), isS3NotFound(), s3CopySource(), Local, Object (+1 more)

### Community 88 - "clilogin/handler.go"
Cohesion: 0.15
Nodes (15): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+7 more)

### Community 89 - "Tag"
Cohesion: 0.12
Nodes (6): importerStubStore, newImporterStubStore(), CreateTagParams, GetTagByNameParams, Tag, UpdateTagParams

### Community 90 - "hcl.go"
Cohesion: 0.38
Nodes (4): hexCodePoint(), hexDigit(), unescapeHCL(), hclBlock

### Community 92 - "VCSRefresher"
Cohesion: 0.29
Nodes (3): VCSRefresher, Locker, oauthCallbackURL()

### Community 93 - "newTestService"
Cohesion: 0.13
Nodes (22): AuthorizeRequest, fakeStore, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+14 more)

### Community 94 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.17
Nodes (11): access (Access), GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project, project_access (ProjectAccess) (+3 more)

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
Cohesion: 0.13
Nodes (29): blockAttributes(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation(), TestQuotedHeredocMarkerStillEndsTheHeredoc(), TestStringsWithTemplatesAndEscapesDoNotBreakNesting() (+21 more)

### Community 99 - "Accepted limits in 1.x"
Cohesion: 0.11
Nodes (16): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Upgrade, Connection shape (+8 more)

### Community 100 - "newTestExecutor"
Cohesion: 0.12
Nodes (18): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestWorkspaceLockHoldsTheRun(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor() (+10 more)

### Community 102 - "plan.go"
Cohesion: 0.19
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 104 - "Compatibility contract"
Cohesion: 0.13
Nodes (14): Compatibility contract, Compatibility tests, Database, Discovery, Dynamic credentials — workload identity, Executor logs — `/tfoutput/v1`, Live log ingestion — `/logs`, Open questions (+6 more)

### Community 105 - "jobflow.Step"
Cohesion: 0.20
Nodes (9): CreateSteps(), DefaultSteps(), Seed(), TestSeed(), TypeForStep(), YamlErrorStep(), ImportCommands, ScheduleTemplate (+1 more)

### Community 106 - "literal.go"
Cohesion: 0.14
Nodes (17): Literal, TestWriteRunVariablesFileIsSortedPrivateAndReplaced(), writeRunVariablesFile(), Parse(), removeIndentation(), TestParseAcceptsTheHCLForms(), TestParseDecodesEscapes(), TestParseDecodesHeredocs() (+9 more)

### Community 107 - "ListSpec"
Cohesion: 0.21
Nodes (6): exists(), likePattern(), relate(), Attr, Kind, ListSpec

### Community 108 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 109 - "sync.Mutex"
Cohesion: 0.20
Nodes (7): busEvents, StatusEvents, fakeEvents, TestPGStoreReconcileConcurrentCallsApplyOnce(), Bus, Event, recordingPublisher

### Community 110 - "with"
Cohesion: 0.12
Nodes (17): with, bun-version, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref (+9 more)

### Community 111 - "jobs"
Cohesion: 0.14
Nodes (17): if, permissions, runs-on, if, permissions, runs-on, jobs, chart (+9 more)

### Community 112 - "Metrics"
Cohesion: 0.09
Nodes (8): Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource, DeliveryMetrics, deliveryRecorder

### Community 114 - "loadPage"
Cohesion: 0.43
Nodes (5): collectionSpec, listArgs, afterString(), loadPage(), parsePage()

### Community 115 - "notification/payload.go"
Cohesion: 0.38
Nodes (11): buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank(), slackStatusColor() (+3 more)

### Community 116 - "deliver_test.go"
Cohesion: 0.20
Nodes (17): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+9 more)

### Community 117 - "notification/payload_test.go"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 118 - "addDestination"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 119 - "applyChangesFromLog"
Cohesion: 0.21
Nodes (16): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+8 more)

### Community 120 - "Task 2: Store list builder and resource specs"
Cohesion: 0.14
Nodes (12): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+4 more)

### Community 121 - "Service"
Cohesion: 0.36
Nodes (3): Service, Store, audiences()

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

### Community 130 - "New"
Cohesion: 0.12
Nodes (24): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema() (+16 more)

### Community 131 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 132 - "go"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 133 - ".Verify"
Cohesion: 0.13
Nodes (7): DexValidator, IssuerKeys, Dex, Exchanger, fakeDex, contains(), stringSlice()

### Community 134 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 135 - "store.Globalvar"
Cohesion: 0.12
Nodes (4): globalVarStub, flowInputs(), CreateGlobalVariableParams, UpdateGlobalVariableParams

### Community 136 - "Secret key rotation — design"
Cohesion: 0.25
Nodes (7): Approaches considered, Compatibility and docs, Goals, Intent, Non-goals, Secret key rotation — design, Tests

### Community 137 - "steps"
Cohesion: 0.18
Nodes (14): steps, SSH_KEY, TERRAKUBE_ACCEPTANCE_BINARY, TERRAKUBE_E2E_UI_DIR, UPSTREAM_SHA, UPSTREAM_TAG, ui-e2e, steps (+6 more)

### Community 138 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 139 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 140 - "newService"
Cohesion: 0.21
Nodes (14): New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 141 - "notification_outbox"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 144 - "NewShared"
Cohesion: 0.37
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 145 - "dev-services.sh"
Cohesion: 0.28
Nodes (10): container_exists(), down(), ensure_network(), ensure_volume(), dev-services.sh script, status(), up(), wipe() (+2 more)

### Community 146 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 147 - ".Sweep"
Cohesion: 0.23
Nodes (6): testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), Store, stubStore, Sweeper

### Community 148 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 149 - "ui.go"
Cohesion: 0.20
Nodes (14): envConfig(), exists(), New(), get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound() (+6 more)

### Community 151 - "graphql/models.go"
Cohesion: 0.10
Nodes (16): UI contract, Conventions, Access, Job, JobStatusEvent, NotificationConfiguration, NotificationTrigger, Organization (+8 more)

### Community 152 - "models_gen.go"
Cohesion: 0.07
Nodes (10): ComplexityRoot, NotificationConfigurationConnection, OrganizationConnection, OrganizationEdge, OrganizationResolver, PageInfo, ProjectConnection, Query (+2 more)

### Community 153 - "releases_test.go"
Cohesion: 0.36
Nodes (11): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+3 more)

### Community 154 - "Parse"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 155 - "newFakeProvider"
Cohesion: 0.19
Nodes (26): TestGitHubAppCommentReactionUsesInstallationToken(), appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+18 more)

### Community 156 - "Variable"
Cohesion: 0.13
Nodes (5): proxyStub, variableStore, CreateVariableParams, UpdateVariableParams, Variable

### Community 157 - "api"
Cohesion: 0.22
Nodes (11): api, affinity, nodeSelector, replicaCount, resources, service, tolerations, service (+3 more)

### Community 158 - "Organization"
Cohesion: 0.10
Nodes (7): migrateStub, missingOrganizationStub, policyNotifyStore, demoOrganizations(), InsertNotificationOutboxParams, MigrateWorkspaceParams, Organization

### Community 159 - "steps"
Cohesion: 0.31
Nodes (11): steps, steps, GH_TOKEN, SSH_KEY, steps, steps, env, id (+3 more)

### Community 160 - "generated.go"
Cohesion: 0.09
Nodes (4): DirectiveRoot, Document(), TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 161 - "Version"
Cohesion: 0.13
Nodes (5): filterVersions(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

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
Cohesion: 0.22
Nodes (6): atomicErrorWriter, atomicErrorDetails(), newAtomicErrorWriter(), writeAtomicFailure(), githubHeaders(), headerValue()

### Community 166 - "sshAgentStub"
Cohesion: 0.12
Nodes (3): sshAgentStub, Agent, CreateAgentParams

### Community 167 - "store.Ssh"
Cohesion: 0.13
Nodes (3): workspaceAuthStore, CreateSSHKeyParams, UpdateSSHKeyParams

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

### Community 172 - "Dispatcher"
Cohesion: 0.15
Nodes (4): Dispatcher, FailStuckRunTriggerEventsParams, ReclaimStuckRunTriggerEventsParams, RunTriggerEvent

### Community 174 - "opabinary_test.go"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 175 - "PolicyExemption"
Cohesion: 0.14
Nodes (4): CreatePolicyExemptionParams, ListActivePolicyExemptionsParams, PolicyExemption, UpdatePolicyExemptionParams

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
Cohesion: 0.40
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 183 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 184 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 185 - "query.go"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 186 - "publish"
Cohesion: 0.22
Nodes (9): dockerfile, service, publish, include, if, needs, runs-on, strategy (+1 more)

### Community 187 - "Template"
Cohesion: 0.13
Nodes (4): templateStub, CreateTemplateParams, Template, UpdateTemplateParams

### Community 188 - "store.Workspace"
Cohesion: 0.04
Nodes (25): jobStub, runTriggerStub, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), TestWorkspaceLockExemptsItsOwnPRApplyRun() (+17 more)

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

### Community 205 - "backendconfig.go"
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
Cohesion: 0.25
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 217 - "ModuleVersion"
Cohesion: 0.13
Nodes (7): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 218 - "idsFrom"
Cohesion: 0.23
Nodes (6): NotificationConfigurationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 219 - "Provider"
Cohesion: 0.16
Nodes (4): CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 220 - "page"
Cohesion: 0.15
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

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

### Community 225 - "Action"
Cohesion: 0.16
Nodes (4): actionStub, Action, CreateActionParams, UpdateActionParams

### Community 226 - "depends_on"
Cohesion: 0.40
Nodes (5): depends_on, postgres, redis, condition, condition

### Community 227 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 228 - "redis"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, redis

### Community 230 - "Federated"
Cohesion: 0.18
Nodes (4): fakeStore, CreateFederatedParams, Federated, UpdateFederatedParams

### Community 231 - "Schedule"
Cohesion: 0.19
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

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

### Community 237 - "Implementation"
Cohesion: 0.17
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 238 - "env"
Cohesion: 0.67
Nodes (4): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env

### Community 239 - "Dispatcher"
Cohesion: 0.25
Nodes (4): backoff(), strPtr(), Dispatcher, NotificationOutbox

### Community 240 - "fakeQuerier"
Cohesion: 0.13
Nodes (4): fakeQuerier, CreateNotificationConfigurationParams, SetJobVariablesParams, UpdateNotificationConfigurationParams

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

### Community 245 - "Collection"
Cohesion: 0.18
Nodes (3): Collection, CreateCollectionParams, UpdateCollectionParams

### Community 247 - "Project"
Cohesion: 0.16
Nodes (3): dynamicStore, CreateProjectParams, Project

### Community 314 - "unknownAttrStub"
Cohesion: 0.12
Nodes (3): unknownAttrStub, UpdateOrganizationParams, UpdateProjectParams

### Community 315 - "PolicySetParameter"
Cohesion: 0.19
Nodes (3): CreatePolicySetParameterParams, PolicySetParameter, UpdatePolicySetParameterParams

### Community 316 - "webhook/providers.go"
Cohesion: 0.19
Nodes (13): authorEmail(), azureBranch(), trimDedupe(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest (+5 more)

### Community 317 - "PolicyAttachment"
Cohesion: 0.19
Nodes (3): CreatePolicyAttachmentParams, PolicyAttachment, UpdatePolicyAttachmentParams

### Community 319 - "commentFixture"
Cohesion: 0.23
Nodes (14): New(), commentFixture(), newCommentAPI(), runTick(), TestCommentIncludesChangesTableFromPlanJSON(), TestCompletionReactionForCommandComment(), TestNoCompletionReactionWithoutCommandComment(), TestPolicySummary() (+6 more)

### Community 321 - "grantsAPI"
Cohesion: 0.27
Nodes (12): doGrant(), grantsAPI(), TestGrantsRejectUnknownAttributes(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults() (+4 more)

### Community 323 - "policyStub"
Cohesion: 0.18
Nodes (3): policyStub, emptyPolicyStore(), CreatePolicySetParams

### Community 325 - "Content"
Cohesion: 0.27
Nodes (3): Content, CreateContentParams, UpdateContentStatusParams

### Community 327 - "PolicyEvaluation"
Cohesion: 0.31
Nodes (4): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetPolicyEvaluationStatusParams, UpsertPolicyEvaluationParams

### Community 331 - "callbackAPI"
Cohesion: 0.36
Nodes (9): callbackAPI(), callbackServer(), TestVCSOAuthCallbackFallsBackToVCSIDAndStoresGitLabRefresh(), TestVCSOAuthCallbackGitHubRedirectsAndStoresToken(), TestVCSOAuthCallbackMissingCode(), TestVCSOAuthCallbackProviderFailureMarksError(), TestVCSOAuthCallbackUnknownConnection(), TestVCSOAuthCallbackUnsupportedTypeCompletes() (+1 more)

### Community 332 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 335 - "fakeStore"
Cohesion: 0.32
Nodes (3): fakeStore, versionQuerier, PinJobResolvedVersionParams

### Community 339 - "Address"
Cohesion: 0.48
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 340 - "branchRestrictionRefusal"
Cohesion: 0.33
Nodes (7): matchesConfiguredBranch(), shortBranch(), TestMatchesConfiguredBranch(), branchRestrictionRefusal(), firstConfiguredBranch(), sourceOf(), runSource

### Community 343 - "jobAddressArguments"
Cohesion: 0.40
Nodes (3): jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows()

### Community 344 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 349 - "authorized"
Cohesion: 0.67
Nodes (3): authorized(), claimsMatch(), claimValueMatches()

## Knowledge Gaps
- **14 isolated node(s):** `GQL`, `LC_ALL`, `ORG_ID`, `ORG_NAME`, `LC_ALL` (+9 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 787 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **116 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `api/main.go`, `net/http.ResponseWriter`, `WriteResource`, `Resource`, `strValue`, `NewPublicRegistry`, `storage.Backend`, `net/http.Handler`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `store.Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`store.Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `GQL`, `LC_ALL`, `ORG_ID` to the rest of the system?**
  _14 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `api/main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.10200364298724955 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `run` to `api/main.go`, `testing.T`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `context.Context` be split into smaller, more focused modules?**
  _Cohesion score 0.036813186813186814 - nodes in this community are weakly interconnected._
- **Why does `Upgrade` connect `run` to `Kubernetes`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._