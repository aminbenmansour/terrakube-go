# Graph Report - terrakube-go  (2026-12-11)

## Corpus Check
- 806 files · ~448,106 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7296 nodes · 35743 edges · 348 communities (206 shown, 142 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5529 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `5b569629`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- New
- TFE API /remote/tfe/v2/
- rotateValue
- NewCipher
- 0001_core.sql
- graphql/collections.go
- Workspace
- clilogin/handler_test.go
- newFixture
- New
- FederatedClaim
- stubQuerier
- seedPolicyJob
- jobs
- net/http/httptest.ResponseRecorder
- executionContext
- TempArchive
- Flags
- New
- sqlc Generation Config
- webhook/providers.go
- collectionStub
- upstreamCapture
- store.Action
- Team
- Local Dev Services Script
- Compose Build Configuration
- Compose Environment Settings
- Postgres Compose Service
- api/main.go
- Link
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
- Connection
- Job
- newService
- getJSON
- Go Module Definition
- newDispatcher
- testing.T
- newService
- executor-e2e.sh
- .ListOrganizationIDsByGroupNames
- ParsePage
- net/http.Handler
- package.json
- Contributing Guide
- tfe_test.go
- time.Duration
- JobConnection
- Handler
- dex-config.yaml
- run
- graphql_test.go
- models
- cancelRunStore
- Dispatcher
- Layout
- runTriggerAPI
- renderChangesTable
- newRegistryStub
- captureGrantStore
- organization
- IssuerKeys
- time.Time
- graphql/models.go
- notificationSendAPI
- auth.Identity
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- generated.go
- REST contract, captured from upstream
- Schedule
- pat.py
- Load
- .handle
- History
- WorkspaceRunTrigger
- plan.go
- Kubernetes
- Import and export
- Handler
- Variable
- failed
- environment
- idsFrom
- sshAgentStub
- newTestService
- Ssh
- where_test.go
- Security policy
- context.Context
- Vc
- Module
- ui-rest-inventory.sh
- Version
- fake-terraform.sh
- Access
- Import
- authzRequest
- CliAuthSession
- ui-smoke.sh
- Repository
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- hcl.go
- ParseRSQL
- capture.sh
- 0008_action.sql
- graphql/collections.go
- .EnqueueJob
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- PolicyExemption
- .listVCSRepositories
- with
- NewContext
- .atomicWebhook
- Webhook
- store.Globalvar
- vcsStub
- newStubStore
- cron.go
- net/http.ResponseWriter
- 0005_graphql_entities.sql
- ListSpec
- 0029_provider_module.sql
- vcs
- bitbucket
- jobflow_test.go
- Provider
- 0030_policy.sql
- getJSON
- encryptedStore
- Refresher
- UpdateJobStatusParams
- artifacts.go
- TeamToken
- PolicyAttachment
- Implementation
- fakeQuerier
- transientError
- Workspacetag
- dispatcherStore
- PolicySetParameter
- newTestExecutor
- Metrics
- Threat model
- ModuleVersion
- addDestination
- clilogin/handler.go
- Dispatcher
- policy_evaluation
- address
- BuildPayload
- .QueryRow
- deliver_test.go
- RSQL filters in SQL — design
- ProjectAccess
- CliAuthSession
- listQuery
- NotificationConfigurationConnection
- .GetProject
- Secret key rotation — design
- 0009_collection.sql
- fakeBackend
- StringOrInt
- rsql.Node
- Workspace
- RunTriggerEvent
- releases_test.go
- github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook
- policyStub
- Review Focus
- OrganizationConnection
- WorkspaceConnection
- Secret encryption at rest — design
- Agent
- ui.go
- AccessConnection
- tarGzEntries
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- TemplateConnection
- WorkspaceTagConnection
- requireCommitOnBranch
- resolver
- notification/payload.go
- ._Project
- NewShared
- Content
- .Query
- Cipher
- Resolver
- Permissions
- SendCommitStatus
- io.ReadCloser
- PolicyEvaluation
- Sweeper
- Review Focus
- S3
- names.go
- log/slog.Logger
- workspace_run_trigger
- PolicyOverride
- Project
- io.Reader
- webhook
- Address
- parser
- cleanKey
- PageInfo
- Observability
- branchRestrictionRefusal
- vcs/ssrf.go
- applyJobVariables
- memStorage
- backfillVCS
- fakeStore
- .Stat
- canonicalVersions
- Local
- NotificationTrigger
- ui_test.go
- Review Focus
- .TryLock
- policyNotifyStore
- 0016_cli_auth_session.sql
- .CreateRepoWebhookDelivery
- 0031_federated.sql
- newJWKSServer
- steps
- with
- workspaceTagBindings
- storage.Backend
- .TrackNotificationDelivery
- .Deliver
- .SoftDeleteTeamToken
- content
- Runbook
- schedule
- image
- .ListVCSSecretsAfter
- .RecordJobPRComment
- postgres
- 0028_team_token.sql
- .UpdateStepOutput
- integration
- executor-e2e
- os.Process
- os/exec.Cmd
- parseResumeID
- 0015_pat.sql
- .SetGlobalVariableSecret
- api
- ingress
- Chart.yaml
- values.yaml
- storage
- redis
- env
- .MigrateWorkspaceProject
- minio
- .SetNotificationSecret
- executor
- postgres
- registry
- .SetSSHKeySecret
- .SetVariableSecret
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 416 edges
3. `Queries` - 372 edges
4. `API` - 349 edges
5. `New()` - 221 edges
6. `WriteError()` - 200 edges
7. `stubQuerier` - 197 edges
8. `Job` - 140 edges
9. `param()` - 118 edges
10. `Workspace` - 113 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 2: Serve archived logs from `/tfoutput/v1`` --references--> `Storage`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/config/config.go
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

## Communities (348 total, 142 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (33): BlockingReason(), writeIndex(), configurationVersionResource(), projectResource(), parseWorkspaceQuery(), approvalGateStatus(), failedJobStatus(), optionalJSONList() (+25 more)

### Community 1 - "New"
Cohesion: 0.05
Nodes (75): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+67 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "rotateValue"
Cohesion: 0.33
Nodes (13): formatOldKeys(), logReport(), envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue() (+5 more)

### Community 4 - "NewCipher"
Cohesion: 0.09
Nodes (49): main(), run(), Locker, importArchive(), readFixture(), testCipher(), TestExportImportRoundTripsSecrets(), TestExportRedactsSecrets() (+41 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "graphql/collections.go"
Cohesion: 0.22
Nodes (10): collectionSpec, listArgs, afterString(), loadPage(), OrderBy(), ParseSort(), TestOrderByRendersSQL(), TestParseSort() (+2 more)

### Community 7 - "Workspace"
Cohesion: 0.02
Nodes (21): missingOrganizationStub, nestedStub, runTriggerStub, workspaceStub, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal() (+13 more)

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.08
Nodes (35): TestAzurePullRequestRead(), DiffFiles(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff(), PostPullRequestComment(), PullRequest(), UpdatePullRequestComment() (+27 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.07
Nodes (25): federatedStub, fakeStore, Service, Store, NewIssuerKeys(), audiences(), authorized(), claimsMatch() (+17 more)

### Community 13 - "seedPolicyJob"
Cohesion: 0.08
Nodes (4): GetJobByWorkspaceAndTriggerParams, SetJobOverrideSourceParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.05
Nodes (68): jobStub, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts() (+60 more)

### Community 18 - "Flags"
Cohesion: 0.23
Nodes (24): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+16 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (77): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+69 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "webhook/providers.go"
Cohesion: 0.12
Nodes (24): TestTerrakubeCommandParsing(), branchFromRef(), terrakubeCommand(), authorEmail(), azureBranch(), parseAzure(), parseBitbucket(), parseBitbucketDeliveries() (+16 more)

### Community 22 - "collectionStub"
Cohesion: 0.06
Nodes (4): collectionStub, Collection, Item, Reference

### Community 23 - "upstreamCapture"
Cohesion: 0.07
Nodes (45): discoveryStub, fakeHooks, upstreamCapture, strValue(), federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore() (+37 more)

### Community 24 - "store.Action"
Cohesion: 0.14
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "Team"
Cohesion: 0.11
Nodes (5): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore, Team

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
Nodes (59): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+51 more)

### Community 31 - "Link"
Cohesion: 0.06
Nodes (59): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), globalVarResource(), accessResource() (+51 more)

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

### Community 44 - "Connection"
Cohesion: 0.10
Nodes (41): newAzure(), TestAzureDiscovery(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketRequiresToken(), TestBitbucketServerDiscovery(), appConnection(), appKey() (+33 more)

### Community 45 - "Job"
Cohesion: 0.06
Nodes (44): Executor, logSink, policyResult, policySummary, policyViolation, preparedWorkspace, redactor, captureJobs() (+36 more)

### Community 47 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 49 - "getJSON"
Cohesion: 0.20
Nodes (7): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), azure, azureRepo, BranchPage

### Community 51 - "newDispatcher"
Cohesion: 0.10
Nodes (30): fakeQueue, strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies() (+22 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (190): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+182 more)

### Community 53 - "newService"
Cohesion: 0.16
Nodes (6): stringSlice(), fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 56 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 57 - "net/http.Handler"
Cohesion: 0.04
Nodes (53): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON() (+45 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.06
Nodes (65): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), evaluationRow(), policyTestAPI(), servePolicy() (+57 more)

### Community 61 - "time.Duration"
Cohesion: 0.07
Nodes (4): captureLogPublisher, JobQueue, LogPublisher, fakePinger

### Community 63 - "Handler"
Cohesion: 0.09
Nodes (22): staticVerifier, ClaimsFromContext(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch(), contextLock(), parseContextPatch() (+14 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "run"
Cohesion: 0.06
Nodes (70): appliedVersions(), applyMigration(), Migrate(), path(), gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource() (+62 more)

### Community 67 - "graphql_test.go"
Cohesion: 0.06
Nodes (43): Deps, EventSource, failingRow, fakeEvents, graphQLResponse, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), streamEvents() (+35 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "cancelRunStore"
Cohesion: 0.08
Nodes (9): cancelRunStore, effectivePort(), nextPageURL(), sameOrigin(), Deps, source, mutableQuerier, terminalRaceQuerier (+1 more)

### Community 70 - "Dispatcher"
Cohesion: 0.06
Nodes (9): Dispatcher, fakeStore, Store, fakeStore, CreateJobParams, CreateStepParams, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams (+1 more)

### Community 71 - "Layout"
Cohesion: 0.09
Nodes (9): Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, seedPolicyJob(), CreateSteps(), GetStepByJobAndNumberParams (+1 more)

### Community 72 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "newRegistryStub"
Cohesion: 0.11
Nodes (29): TestTerminalStatusCleansUpPlanArtifacts(), providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions() (+21 more)

### Community 75 - "captureGrantStore"
Cohesion: 0.40
Nodes (5): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow()

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "IssuerKeys"
Cohesion: 0.11
Nodes (8): DexValidator, IssuerKeys, Dex, fakeDex, contains(), stringSlice(), decodeJWKPart(), rsaPublicKey()

### Community 78 - "time.Time"
Cohesion: 0.09
Nodes (21): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), DefaultSteps(), Seed() (+13 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (35): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+27 more)

### Community 80 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (19): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+11 more)

### Community 83 - "generated.go"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Schedule"
Cohesion: 0.10
Nodes (8): scheduleStub, templateStub, newTemplateStub(), TestTemplateJSONAPI(), CreateScheduleParams, Schedule, Template, UpdateScheduleParams

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Load"
Cohesion: 0.06
Nodes (48): main(), run(), main(), run(), main(), run(), Config, Storage (+40 more)

### Community 88 - ".handle"
Cohesion: 0.05
Nodes (25): waitFor(), fakeQueue, envDuration(), TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), isTerminalStatus(), isTransient(), parseAttempt() (+17 more)

### Community 89 - "History"
Cohesion: 0.07
Nodes (9): artifactStore, historyStub, reliabilityStore, policyStatus(), CreateHistoryParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History (+1 more)

### Community 91 - "plan.go"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.13
Nodes (17): Claims, Type, Classify(), TestClassify(), TestEffectiveStepIDFromJTI(), claimsFromContext(), isActiveStepStatus(), isExternalUser() (+9 more)

### Community 95 - "Variable"
Cohesion: 0.18
Nodes (4): variableStore, CreateVariableParams, UpdateVariableParams, Variable

### Community 96 - "failed"
Cohesion: 0.13
Nodes (8): newGitHubApp(), splitGitHubRepository(), failed(), githubOwnerAndRepo(), github, githubApp, provider, PullRequestInfo

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "idsFrom"
Cohesion: 0.14
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 102 - "newTestService"
Cohesion: 0.13
Nodes (21): AuthorizeRequest, fakeStore, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+13 more)

### Community 104 - "where_test.go"
Cohesion: 0.17
Nodes (15): column(), predicate(), likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators() (+7 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "context.Context"
Cohesion: 0.03
Nodes (8): replay, Querier, Queries, SetJobApprovalTeamParams, SetJobPlanArtifactsParams, UpdateHistoryOutputParams, UpdateJobOutputParams, UpdateRepoWebhookDeliveryStatusParams

### Community 108 - "Module"
Cohesion: 0.16
Nodes (5): refreshStore, CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 110 - "Version"
Cohesion: 0.16
Nodes (5): filterVersions(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 114 - "Access"
Cohesion: 0.25
Nodes (3): fakeAccessTokenStore, contains(), Access

### Community 115 - "Import"
Cohesion: 0.10
Nodes (26): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect() (+18 more)

### Community 116 - "authzRequest"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 117 - "CliAuthSession"
Cohesion: 0.08
Nodes (15): Exchanger, Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode() (+7 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 121 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.17
Nodes (3): Store, sweepStore, WebhookDelivery

### Community 122 - "hcl.go"
Cohesion: 0.07
Nodes (42): envWord, zipNames(), backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), blockAttributes(), hexCodePoint() (+34 more)

### Community 123 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "graphql/collections.go"
Cohesion: 0.18
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

### Community 127 - ".EnqueueJob"
Cohesion: 0.23
Nodes (8): JobQueue, stubJobQueue, JobQueue, fakeQueue, JobQueue, JobQueue, JobQueue, stubJobQueue

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 139 - ".listVCSRepositories"
Cohesion: 0.42
Nodes (3): discoveryPage(), vcsConnection(), writeRawJSON()

### Community 141 - "with"
Cohesion: 0.05
Nodes (46): GH_TOKEN, dockerfile, service, jobs, publish, sbom, include, name (+38 more)

### Community 142 - "NewContext"
Cohesion: 0.13
Nodes (26): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+18 more)

### Community 143 - ".atomicWebhook"
Cohesion: 0.08
Nodes (9): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), sharedWebhookProvider(), isWebhookAtomicHref(), parseWebhookHref() (+1 more)

### Community 144 - "Webhook"
Cohesion: 0.12
Nodes (3): CreateWebhookParams, UpdateWebhookParams, Webhook

### Community 145 - "store.Globalvar"
Cohesion: 0.16
Nodes (3): globalVarStub, flowInputs(), Globalvar

### Community 147 - "newStubStore"
Cohesion: 0.15
Nodes (41): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+33 more)

### Community 149 - "cron.go"
Cohesion: 0.24
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 150 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (16): API, New(), param(), parseList(), unknownCollection(), intValue(), federatedClaimResource(), federatedResource() (+8 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "ListSpec"
Cohesion: 0.15
Nodes (10): exists(), likePattern(), relate(), And, Compare, Op, Or, Attr (+2 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "bitbucket"
Cohesion: 0.21
Nodes (7): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), ownerAndRepo(), bitbucket, WebhookSpec

### Community 158 - "jobflow_test.go"
Cohesion: 0.18
Nodes (24): jobDestroys(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys(), encode(), TestAppliesWithoutApproval(), TestIsPlanOnly() (+16 more)

### Community 159 - "Provider"
Cohesion: 0.22
Nodes (4): CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "getJSON"
Cohesion: 0.17
Nodes (8): githubHeaders(), isDigits(), doJSON(), getJSON(), headerValue(), gitlab, Group, RepositoryPage

### Community 166 - "Refresher"
Cohesion: 0.19
Nodes (13): isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+5 more)

### Community 167 - "UpdateJobStatusParams"
Cohesion: 0.16
Nodes (6): statusQuerier, isCancelledStatus(), Publisher, publishingStore, stubQuerier, UpdateJobStatusParams

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "TeamToken"
Cohesion: 0.11
Nodes (17): decodeSecret(), New(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken() (+9 more)

### Community 171 - "Implementation"
Cohesion: 0.14
Nodes (4): registryStub, CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 175 - "dispatcherStore"
Cohesion: 0.13
Nodes (4): dispatcherStore, FailStuckNotificationOutboxParams, ReclaimStuckNotificationOutboxParams, RecordNotificationOutboxParams

### Community 178 - "newTestExecutor"
Cohesion: 0.17
Nodes (14): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+6 more)

### Community 179 - "Metrics"
Cohesion: 0.12
Nodes (6): metricsSource, Deps, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 181 - "ModuleVersion"
Cohesion: 0.19
Nodes (7): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 182 - "addDestination"
Cohesion: 0.18
Nodes (16): addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+8 more)

### Community 183 - "clilogin/handler.go"
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 184 - "Dispatcher"
Cohesion: 0.26
Nodes (4): NewDispatcher(), strPtr(), Dispatcher, NotificationOutbox

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "BuildPayload"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 190 - ".QueryRow"
Cohesion: 0.04
Nodes (5): CreateOrganizationParams, FindReusablePlanPRCommentParams, GetArchiveRow, OrganizationNameTakenByOtherParams, UpdateOrganizationParams

### Community 191 - "deliver_test.go"
Cohesion: 0.28
Nodes (15): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+7 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 196 - "listQuery"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 199 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (14): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+6 more)

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 203 - "StringOrInt"
Cohesion: 0.14
Nodes (3): ComplexityRoot, ProjectConnection, ProjectEdge

### Community 208 - "releases_test.go"
Cohesion: 0.23
Nodes (14): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+6 more)

### Community 209 - "github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook"
Cohesion: 0.13
Nodes (4): CreateRepoWebhookParams, RepoWebhook, UpdateRepoWebhookRemoteHookParams, sharedStub

### Community 211 - "Review Focus"
Cohesion: 0.18
Nodes (12): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+4 more)

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 218 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 219 - "AccessConnection"
Cohesion: 0.20
Nodes (4): AccessConnection, AccessEdge, Query, Subscription

### Community 220 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 224 - "requireCommitOnBranch"
Cohesion: 0.15
Nodes (13): gitConfig, TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), contentIDFromSource(), gitEnv() (+5 more)

### Community 225 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 226 - "notification/payload.go"
Cohesion: 0.38
Nodes (11): buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank(), slackStatusColor() (+3 more)

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 230 - ".Query"
Cohesion: 0.04
Nodes (14): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+6 more)

### Community 231 - "Cipher"
Cohesion: 0.40
Nodes (8): Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), encryptIfNeeded(), needsEncryption(), Cipher

### Community 233 - "Resolver"
Cohesion: 0.09
Nodes (7): DB, failingDB, ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule()

### Community 234 - "Permissions"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 235 - "SendCommitStatus"
Cohesion: 0.20
Nodes (10): retryableCommitStatus(), SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError() (+2 more)

### Community 237 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 238 - "Sweeper"
Cohesion: 0.33
Nodes (6): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper

### Community 239 - "Review Focus"
Cohesion: 0.20
Nodes (8): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 4: `rotatekeys` command, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 240 - "S3"
Cohesion: 0.20
Nodes (4): S3, failingBackend, NewS3(), S3

### Community 241 - "names.go"
Cohesion: 0.28
Nodes (8): TestValidateOrganization(), TestValidateProject(), TestValidateWorkspace(), ValidateOrganization(), ValidateProject(), validateRequiredAndLength(), validateSlug(), ValidateWorkspace()

### Community 242 - "log/slog.Logger"
Cohesion: 0.05
Nodes (42): AccessTokenStore, Deps, Validator, shutdownTelemetryWith(), startScheduler(), Deps, Resolve(), connectionFor() (+34 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 246 - "Project"
Cohesion: 0.21
Nodes (9): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, fakeWorkspaceStore, WorkspaceStore (+1 more)

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "Address"
Cohesion: 0.33
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 251 - "cleanKey"
Cohesion: 0.33
Nodes (3): cleanKey(), pathClean(), TestCleanKey()

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 254 - "branchRestrictionRefusal"
Cohesion: 0.32
Nodes (7): matchesConfiguredBranch(), shortBranch(), branchRestrictionRefusal(), firstConfiguredBranch(), planOnlyTemplate(), TestPlanOnlyTemplate(), runSource

### Community 255 - "vcs/ssrf.go"
Cohesion: 0.33
Nodes (5): disallowedDestination(), blockedAddress(), TestBlockedAddressRanges(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint()

### Community 256 - "applyJobVariables"
Cohesion: 0.48
Nodes (7): applyJobVariables(), jobVariableArguments(), jobWithVariables(), TestApplyJobVariablesAsArgumentsLeavesTheEnvAlone(), TestApplyJobVariablesReplacesTheWorkspaceValue(), TestJobVariablesIgnorePlainJobsAndBrokenValues(), variablesFromJob()

### Community 257 - "memStorage"
Cohesion: 0.29
Nodes (3): newMemStorage(), memObject, memStorage

### Community 258 - "backfillVCS"
Cohesion: 0.38
Nodes (3): backfillVCS(), ListVCSSecretsRow, SetVCSSecretsParams

### Community 261 - "canonicalVersions"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 264 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 265 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.12
Nodes (22): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+14 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - "workspaceTagBindings"
Cohesion: 0.25
Nodes (7): RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), TestRelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 280 - "storage.Backend"
Cohesion: 0.40
Nodes (3): Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes

### Community 283 - ".Deliver"
Cohesion: 0.40
Nodes (4): channelLabel(), Configuration, networkCause(), parseRetryAfter()

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 296 - "integration"
Cohesion: 0.33
Nodes (7): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env, runs-on, services, integration

### Community 297 - "executor-e2e"
Cohesion: 0.29
Nodes (7): runs-on, services, executor-e2e, image, options, ports, redis

### Community 300 - "parseResumeID"
Cohesion: 0.67
Nodes (3): parseResumeID(), TestParseResumeID(), validStreamID()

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 757 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **142 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.ResponseWriter` to `New`, `.listVCSRepositories`, `.atomicWebhook`, `log/slog.Logger`, `ModuleVersion`, `net/http.Handler`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.049) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.0646900269541779 - nodes in this community are weakly interconnected._
- **Why does `Querier` connect `context.Context` to `NewCipher`, `Workspace`, `New`, `FederatedClaim`, `stubQuerier`, `seedPolicyJob`, `net/http/httptest.ResponseRecorder`, `TempArchive`, `New`, `collectionStub`, `store.Action`, `Team`, `api/main.go`, `Job`, `testing.T`, `newService`, `.ListOrganizationIDsByGroupNames`, `net/http.Handler`, `tfe_test.go`, `graphql_test.go`, `cancelRunStore`, `Dispatcher`, `Layout`, `newRegistryStub`, `time.Time`, `notificationSendAPI`, `Schedule`, `History`, `WorkspaceRunTrigger`, `Handler`, `Variable`, `sshAgentStub`, `Ssh`, `Vc`, `Module`, `Version`, `CliAuthSession`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `PolicyExemption`, `NewContext`, `Webhook`, `store.Globalvar`, `vcsStub`, `newStubStore`, `.FailStuckRunTriggerEvents`, `PolicySet`, `Provider`, `encryptedStore`, `.CreateAccess`, `Refresher`, `UpdateJobStatusParams`, `TeamToken`, `PolicyAttachment`, `Implementation`, `fakeQuerier`, `Workspacetag`, `dispatcherStore`, `PolicySetParameter`, `newTestExecutor`, `Metrics`, `ModuleVersion`, `addDestination`, `Dispatcher`, `.QueryRow`, `.CreateProjectAccess`, `CliAuthSession`, `.GetProject`, `.CreateNotificationConfiguration`, `rsql.Node`, `Workspace`, `RunTriggerEvent`, `github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook`, `policyStub`, `Review Focus`, `Agent`, `Content`, `.Query`, `PolicyEvaluation`, `log/slog.Logger`, `.CreateNotificationTrigger`, `PolicyOverride`, `Address`, `backfillVCS`, `fakeStore`, `policyNotifyStore`, `.CreateRepoWebhookDelivery`, `.AddNotificationConfigurationTemplate`, `.ListNotificationDeliveriesByWorkspace`, `.UpdatePolicySet`, `.RecordWebhookDelivery`, `.SoftDeleteTeamToken`, `.UpdateWorkspacePolicyCompliance`, `.DeleteWebhookDelivery`, `.ListVCSSecretsAfter`, `.RecordJobPRComment`, `.UpdateStepOutput`, `.SetGlobalVariableSecret`, `.MigrateWorkspaceProject`, `.SetNotificationSecret`, `.SetSSHKeySecret`, `.SetVariableSecret`?**
  _High betweenness centrality (0.046) - this node is a cross-community bridge._
- **Should `New` be split into smaller, more focused modules?**
  _Cohesion score 0.047554016485392384 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `net/http.ResponseWriter` to `New`, `runTriggerAPI`, `newRegistryStub`, `.atomicWebhook`, `notificationSendAPI`, `log/slog.Logger`, `authzRequest`, `testing.T`, `upstreamCapture`, `net/http.Handler`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.020) - this node is a cross-community bridge._