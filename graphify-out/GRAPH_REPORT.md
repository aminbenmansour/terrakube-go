# Graph Report - terrakube-go  (2026-12-10)

## Corpus Check
- 799 files · ~435,952 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7168 nodes · 35051 edges · 338 communities (194 shown, 144 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5434 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `b0541351`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- Cipher
- NewCipher
- 0001_core.sql
- listQuery
- logSink
- Import
- newFixture
- New
- FederatedClaim
- context.Context
- reliabilityStore
- jobs
- net/http/httptest.ResponseRecorder
- stubQuerier
- Flags
- New
- sqlc Generation Config
- registryStub
- deliver_test.go
- upstreamCapture
- store.Action
- New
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
- NewContext
- collectionStub
- Resolver
- getJSON
- Go Module Definition
- newDispatcher
- testing.T
- newService
- executor-e2e.sh
- executionContext
- graphql/collections.go
- net/http.Handler
- package.json
- Contributing Guide
- tfe_test.go
- store.Step
- fakeStore
- store.Job
- dex-config.yaml
- NewLayout
- Authenticate
- models
- StringOrInt
- .ListPolicySetsForWorkspace
- webhook/providers.go
- runTriggerAPI
- .fetch
- workspaceStub
- organization
- Refresher
- newRegistryStub
- graphql/models.go
- notificationSendAPI
- Deps
- sync.Mutex
- Job
- REST contract, captured from upstream
- Schedule
- pat.py
- rsql.Node
- loadPage
- History
- OrganizationConnection
- plan.go
- Kubernetes
- Import and export
- Handler
- sshAgentStub
- githubApp
- environment
- idsFrom
- vcsStub
- newTestService
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- where.go
- Security policy
- context.Context
- names.go
- ui-rest-inventory.sh
- getJSON
- fake-terraform.sh
- Team
- Collection
- Executor
- CliAuthSession
- .Verify
- ui-smoke.sh
- vcs/vcs.go
- Dispatcher
- hcl.go
- ParseRSQL
- capture.sh
- 0008_action.sql
- .QueryRow
- .EnqueueJob
- store.Organization
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- PolicyExemption
- New
- encryptedStore
- steps
- Globalvar
- .atomicWebhook
- bitbucket
- store.Variable
- fakeQuerier
- newStubStore
- cron.go
- net/http.Request
- stubStore
- 0005_graphql_entities.sql
- webhookWriteStub
- 0029_provider_module.sql
- vcs
- WorkspaceRunTrigger
- queue.Queue
- jobflow_test.go
- PolicySet
- 0030_policy.sql
- inspect.go
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- Module
- Workspacetag
- ui.go
- newFakeProvider
- ModuleVersion
- Version
- transientError
- generated.go
- Event
- dispatcherStore
- PolicyAttachment
- PolicySetParameter
- Metrics
- Threat model
- Provider
- query.go
- teamStub
- policy_evaluation
- address
- renderChangesTable
- grantsAPI
- notification/payload_test.go
- RSQL filters in SQL — design
- Webhook
- Access
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- .GetProject
- ._Job
- 0009_collection.sql
- Load
- PageInfo
- .CreateNotificationConfiguration
- ListSpec
- Workspace
- Dispatcher
- releases_test.go
- RepoWebhook
- policyStub
- fakeBackend
- sharedStub
- Secret encryption at rest — design
- ProjectAccess
- time.Time
- Review Focus
- tarGzEntries
- Tag
- models_gen.go
- AccessConnection
- requireCommitOnBranch
- WorkspaceTagConnection
- ._Project
- NewShared
- Content
- .Query
- cleanKey
- notification/payload.go
- .CreateOrganization
- SendCommitStatus
- NotificationTriggerConnection
- PolicyEvaluation
- storage.Backend
- latestVersion
- io.ReadCloser
- S3
- log/slog.Logger
- workspace_run_trigger
- PolicyOverride
- parser
- io.Reader
- webhook
- Address
- .Deliver
- store.Project
- Observability
- Review Focus
- TempArchive
- .ListOrganizationIDsByGroupNames
- ui_test.go
- clilogin/handler_test.go
- NotificationConfigurationEdge
- ProjectEdge
- WorkspaceEdge
- memStorage
- fakeStore
- failingBackend
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
- .ListMigratedWebhooksNeedingRetry
- with
- ResourceIdentifier
- .OrganizationNameTakenByOther
- .ListGlobalVariableSecretsAfter
- .ListNotificationSecretsAfter
- .ListVariableSecretsAfter
- content
- Runbook
- .ListVCSSecretsAfter
- .UpdateHistoryOutput
- schedule
- image
- actionFilter
- os/exec.Cmd
- postgres
- 0028_team_token.sql
- os.Process
- integration
- executor-e2e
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
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Queries` - 369 edges
3. `API` - 345 edges
4. `New()` - 220 edges
5. `WriteError()` - 199 edges
6. `stubQuerier` - 189 edges
7. `param()` - 117 edges
8. `ParseFieldsets()` - 110 edges
9. `WriteResource()` - 88 edges
10. `stubQuerier` - 87 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go
- `Task 3: `/access-token/v1` permission endpoints` --references--> `Permissions`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go
- `Task 3: Transparent store decorator` --references--> `fakeQuerier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/store_test.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (338 total, 144 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (33): WithIdentity(), BlockingReason(), configurationVersionResource(), policyCheckResource(), servePolicy(), approvalGateStatus(), failedJobStatus(), optionalJSONList() (+25 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (79): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+71 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "Cipher"
Cohesion: 0.19
Nodes (22): formatOldKeys(), logReport(), Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS() (+14 more)

### Community 4 - "NewCipher"
Cohesion: 0.05
Nodes (78): connect(), main(), run(), main(), run(), main(), run(), Locker (+70 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "listQuery"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 7 - "logSink"
Cohesion: 0.16
Nodes (14): policyResult, policyViolation, applyPolicyExemptions(), confinedDir(), derefString(), finalizePolicyResult(), parseOPAResult(), parseViolations() (+6 more)

### Community 8 - "Import"
Cohesion: 0.10
Nodes (33): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+25 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.07
Nodes (45): newAzure(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff(), PostPullRequestComment() (+37 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.07
Nodes (28): federatedStub, IssuerKeys, fakeStore, Service, Store, decodeJWKPart(), NewIssuerKeys(), rsaPublicKey() (+20 more)

### Community 12 - "context.Context"
Cohesion: 0.03
Nodes (4): stubQuerier, SpanID(), withExternalUser(), NotificationTrigger

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (64): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+56 more)

### Community 17 - "stubQuerier"
Cohesion: 0.07
Nodes (3): SetJobAddressesParams, SetJobVariablesParams, stubQuerier

### Community 18 - "Flags"
Cohesion: 0.09
Nodes (46): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canManageCollection(), canManageJob() (+38 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (77): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+69 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "registryStub"
Cohesion: 0.13
Nodes (4): registryStub, CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 22 - "deliver_test.go"
Cohesion: 0.20
Nodes (17): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+9 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 25 - "New"
Cohesion: 0.09
Nodes (25): main(), run(), NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken() (+17 more)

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
Cohesion: 0.16
Nodes (31): TestAzureDiscovery(), TestBitbucketCloudDiscovery(), TestBitbucketRequiresToken(), TestBitbucketServerDiscovery(), appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation() (+23 more)

### Community 45 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 46 - "collectionStub"
Cohesion: 0.06
Nodes (3): collectionStub, Item, Reference

### Community 48 - "Resolver"
Cohesion: 0.10
Nodes (9): ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule(), streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace() (+1 more)

### Community 49 - "getJSON"
Cohesion: 0.17
Nodes (12): azureBranch(), azureEventTypes(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), bitbucketEvents(), doJSON(), failed() (+4 more)

### Community 51 - "newDispatcher"
Cohesion: 0.09
Nodes (32): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling() (+24 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (192): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+184 more)

### Community 53 - "newService"
Cohesion: 0.12
Nodes (9): stringPtr(), stringSlice(), newFakeStore(), fakeStore, Service, Store, CreatePatParams, Pat (+1 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 56 - "graphql/collections.go"
Cohesion: 0.12
Nodes (19): collectionSpec, listArgs, page, accessEdges(), afterString(), column(), jobEdges(), notificationConfigurationEdges() (+11 more)

### Community 57 - "net/http.Handler"
Cohesion: 0.05
Nodes (37): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON() (+29 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "tfe_test.go"
Cohesion: 0.06
Nodes (64): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), evaluationRow(), policyTestAPI(), softEvaluationRow() (+56 more)

### Community 61 - "store.Step"
Cohesion: 0.06
Nodes (7): jobStub, isCancelledStatus(), policyStatus(), stubStore, GetStepByJobAndNumberParams, stubQuerier, stubStore

### Community 62 - "fakeStore"
Cohesion: 0.12
Nodes (18): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+10 more)

### Community 63 - "store.Job"
Cohesion: 0.07
Nodes (29): statusQuerier, ClaimsFromContext(), driftSourceJob(), applyJobVariables(), jobVariableArguments(), jobWithVariables(), TestApplyJobVariablesAsArgumentsLeavesTheEnvAlone(), TestApplyJobVariablesReplacesTheWorkspaceValue() (+21 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.04
Nodes (68): Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, fakeLocker, gitOutput() (+60 more)

### Community 67 - "Authenticate"
Cohesion: 0.07
Nodes (33): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIDocumentsMatchTheSchema(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken() (+25 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "StringOrInt"
Cohesion: 0.11
Nodes (4): ComplexityRoot, NotificationConfigurationConnection, ProjectConnection, WorkspaceConnection

### Community 71 - "webhook/providers.go"
Cohesion: 0.12
Nodes (24): TestTerrakubeCommandParsing(), branchFromRef(), terrakubeCommand(), authorEmail(), azureBranch(), parseAzure(), parseBitbucket(), parseBitbucketDeliveries() (+16 more)

### Community 72 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 74 - ".fetch"
Cohesion: 0.19
Nodes (9): nestedDocument, effectivePort(), originMatches(), effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex() (+1 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Refresher"
Cohesion: 0.21
Nodes (12): NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+4 more)

### Community 78 - "newRegistryStub"
Cohesion: 0.14
Nodes (24): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+16 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 81 - "Deps"
Cohesion: 0.08
Nodes (17): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+9 more)

### Community 82 - "sync.Mutex"
Cohesion: 0.09
Nodes (22): discoveryStub, New(), compareStreamIDs(), New(), outputOf(), parseResumeID(), splitStreamID(), stepOf() (+14 more)

### Community 83 - "Job"
Cohesion: 0.07
Nodes (3): ApproveJobParams, SetJobOverrideSourceParams, UpdateJobPlanChangesParams

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Schedule"
Cohesion: 0.08
Nodes (17): runTriggerStub, scheduleStub, templateStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled() (+9 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "rsql.Node"
Cohesion: 0.11
Nodes (3): And, Or, ListSpec

### Community 88 - "loadPage"
Cohesion: 0.24
Nodes (3): DB, failingDB, loadPage()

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
Nodes (17): Claims, Type, Classify(), ExtractToken(), WithClaims(), runnerClaims(), claimsFromContext(), isActiveStepStatus() (+9 more)

### Community 96 - "githubApp"
Cohesion: 0.10
Nodes (8): splitGitHubRepository(), retryableCommitStatus(), githubOwnerAndRepo(), github, githubApp, Group, provider, RunStatus

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "idsFrom"
Cohesion: 0.17
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 102 - "newTestService"
Cohesion: 0.15
Nodes (21): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+13 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "context.Context"
Cohesion: 0.02
Nodes (8): replay, createTestProject(), Queries, SetGlobalVariableSecretParams, SetNotificationSecretParams, SetSSHKeySecretParams, SetVariableSecretParams, SetVCSSecretsParams

### Community 107 - "names.go"
Cohesion: 0.33
Nodes (8): TestValidateOrganization(), TestValidateProject(), TestValidateWorkspace(), ValidateOrganization(), ValidateProject(), validateRequiredAndLength(), validateSlug(), ValidateWorkspace()

### Community 110 - "getJSON"
Cohesion: 0.20
Nodes (6): githubHeaders(), isDigits(), getJSON(), headerValue(), gitlab, RepositoryPage

### Community 116 - "Executor"
Cohesion: 0.07
Nodes (30): Executor, logSink, policySummary, preparedWorkspace, redactor, captureJobs(), captureSteps(), jobAddressArguments() (+22 more)

### Community 117 - "CliAuthSession"
Cohesion: 0.08
Nodes (14): fakeStore, Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+6 more)

### Community 118 - ".Verify"
Cohesion: 0.13
Nodes (7): DexValidator, Dex, Exchanger, fakeDex, contains(), stringSlice(), SetCliAuthSessionIdentityParams

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "vcs/vcs.go"
Cohesion: 0.13
Nodes (12): baseURL(), optional(), providerError(), providerMessage(), bitbucketCloudRepo, bitbucketServerRepo, Branch, BranchPage (+4 more)

### Community 121 - "Dispatcher"
Cohesion: 0.19
Nodes (5): strPtr(), DeliveryMetrics, deliveryRecorder, Dispatcher, NotificationOutbox

### Community 122 - "hcl.go"
Cohesion: 0.11
Nodes (25): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), blockAttributes(), hexCodePoint(), hexDigit() (+17 more)

### Community 123 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - ".QueryRow"
Cohesion: 0.04
Nodes (4): CreateWebhookEventParams, FindReusablePlanPRCommentParams, GetArchiveRow, UpdateWebhookEventParams

### Community 127 - ".EnqueueJob"
Cohesion: 0.11
Nodes (16): fakeQueue, JobQueue, DefaultSteps(), Seed(), TestSeed(), YamlErrorStep(), fakeQueue, JobQueue (+8 more)

### Community 128 - "store.Organization"
Cohesion: 0.16
Nodes (6): missingOrganizationStub, providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), organizationPermissions(), organizationResource()

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 139 - "New"
Cohesion: 0.29
Nodes (7): Deps, ConsentPage(), ErrorPage(), New(), writeHTML(), writeJSON(), TestConsentPageEscapesAndShowsLimits()

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "Globalvar"
Cohesion: 0.10
Nodes (4): globalVarStub, variableStore, flowInputs(), Globalvar

### Community 143 - ".atomicWebhook"
Cohesion: 0.09
Nodes (10): atomicOperation, webhookEventAttrs, webhookSyncRef, strPtr(), atomicWorkspaceHref(), isAtomicRequest(), vcsConnection(), isWebhookAtomicHref() (+2 more)

### Community 144 - "bitbucket"
Cohesion: 0.18
Nodes (9): disallowedDestination(), diffPaths(), TestBitbucketDiffPaths(), blockedAddress(), TestBlockedAddressRanges(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), ownerAndRepo() (+1 more)

### Community 145 - "store.Variable"
Cohesion: 0.16
Nodes (3): nestedStub, CreateVariableParams, UpdateVariableParams

### Community 147 - "newStubStore"
Cohesion: 0.17
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 149 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 150 - "net/http.Request"
Cohesion: 0.07
Nodes (9): API, New(), param(), parseList(), unknownCollection(), writeInUseConflict(), ParseFieldsets(), WriteCollection() (+1 more)

### Community 151 - "stubStore"
Cohesion: 0.05
Nodes (6): Dispatcher, fakeStore, Store, fakeStore, ListPolicyDriftCandidatesRow, stubStore

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "webhookWriteStub"
Cohesion: 0.18
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 157 - "queue.Queue"
Cohesion: 0.04
Nodes (21): waitFor(), captureLogPublisher, fakeQueue, JobQueue, LogPublisher, TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), isTransient() (+13 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.12
Nodes (27): Parse(), encode(), TestParseReadsCommands(), TestParseReadsIgnoreError(), TestParseReadsRequireSavedPlan(), TestParseReadsScheduleTemplates(), TestParseReadsStepHooks(), TestParseReadsStepInputs() (+19 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "inspect.go"
Cohesion: 0.20
Nodes (17): zipNames(), InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge() (+9 more)

### Community 163 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.16
Nodes (9): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Store, Sweeper, sweepStore (+1 more)

### Community 166 - "Module"
Cohesion: 0.18
Nodes (6): isUniqueViolation(), refreshStore, CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 168 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 169 - "newFakeProvider"
Cohesion: 0.09
Nodes (20): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService() (+12 more)

### Community 171 - "ModuleVersion"
Cohesion: 0.16
Nodes (7): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 172 - "Version"
Cohesion: 0.16
Nodes (5): filterVersions(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 175 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 176 - "dispatcherStore"
Cohesion: 0.14
Nodes (4): dispatcherStore, FailStuckNotificationOutboxParams, ReclaimStuckNotificationOutboxParams, RecordNotificationOutboxParams

### Community 179 - "Metrics"
Cohesion: 0.13
Nodes (4): metricsSource, fakeStats, Metrics, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 181 - "Provider"
Cohesion: 0.19
Nodes (4): CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 183 - "query.go"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 184 - "teamStub"
Cohesion: 0.13
Nodes (3): teamStub, newTeamStub(), TestTeamJSONAPI()

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 190 - "grantsAPI"
Cohesion: 0.18
Nodes (16): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName() (+8 more)

### Community 191 - "notification/payload_test.go"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 195 - "Access"
Cohesion: 0.27
Nodes (4): AccessTokenStore, contains(), contains(), Access

### Community 196 - "github.com/aminbenmansour/terrakube-go/internal/store.Organization"
Cohesion: 0.17
Nodes (3): policyNotifyStore, scopeIDs(), demoOrganizations()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "Load"
Cohesion: 0.16
Nodes (21): Config, Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst(), envInt64(), envList() (+13 more)

### Community 205 - "ListSpec"
Cohesion: 0.26
Nodes (7): exists(), likePattern(), relate(), Compare, Op, Attr, Kind

### Community 207 - "Dispatcher"
Cohesion: 0.26
Nodes (3): backoff(), TestBackoffGrowsAndCaps(), Dispatcher

### Community 208 - "releases_test.go"
Cohesion: 0.17
Nodes (18): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+10 more)

### Community 209 - "RepoWebhook"
Cohesion: 0.19
Nodes (3): CreateRepoWebhookParams, RepoWebhook, UpdateRepoWebhookRemoteHookParams

### Community 213 - "sharedStub"
Cohesion: 0.18
Nodes (4): CreateRepoWebhookDeliveryParams, RepoWebhookDelivery, UpdateRepoWebhookDeliveryStatusParams, sharedStub

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 216 - "time.Time"
Cohesion: 0.26
Nodes (10): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+2 more)

### Community 219 - "Review Focus"
Cohesion: 0.18
Nodes (12): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+4 more)

### Community 220 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 222 - "models_gen.go"
Cohesion: 0.20
Nodes (4): Query, Subscription, TemplateConnection, TemplateEdge

### Community 224 - "requireCommitOnBranch"
Cohesion: 0.16
Nodes (13): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), gitEnv() (+5 more)

### Community 228 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 230 - ".Query"
Cohesion: 0.04
Nodes (9): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsRow, ListNotificationSecretsRow, ListSSHKeySecretsAfterParams, ListSSHKeySecretsAfterRow, ListSSHKeySecretsRow, ListVariableSecretsRow (+1 more)

### Community 232 - "cleanKey"
Cohesion: 0.24
Nodes (4): cleanKey(), pathClean(), TestCleanKey(), Local

### Community 233 - "notification/payload.go"
Cohesion: 0.38
Nodes (11): buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank(), slackStatusColor() (+3 more)

### Community 235 - "SendCommitStatus"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 237 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 238 - "storage.Backend"
Cohesion: 0.18
Nodes (6): Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, Deps, fakePinger, Pinger

### Community 239 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 241 - "S3"
Cohesion: 0.27
Nodes (4): S3, isS3NotFound(), NewS3(), S3

### Community 242 - "log/slog.Logger"
Cohesion: 0.05
Nodes (48): Deps, Validator, shutdownTelemetryWith(), startScheduler(), Deps, JobLocker, TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch() (+40 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "Address"
Cohesion: 0.36
Nodes (3): addressQuerier, Address, CreateAddressParams

### Community 251 - ".Deliver"
Cohesion: 0.22
Nodes (6): channelLabel(), Configuration, networkCause(), parseRetryAfter(), NewDispatcher(), Deps

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 254 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 259 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 264 - "memStorage"
Cohesion: 0.29
Nodes (3): newMemStorage(), memObject, memStorage

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.09
Nodes (32): jwksServer, dexFixture, oidcServer, decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGitHubAppUsesTheStoredAppID(), TestVCSDiscoveryGroups() (+24 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 745 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **144 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `store.Organization`, `WriteError`, `ModuleVersion`, `.atomicWebhook`, `log/slog.Logger`, `net/http.Handler`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Are the 2 inferred relationships involving `store.Querier` (e.g. with `Secret Encryption at Rest Implementation Plan` and `Task 3: Transparent store decorator`) actually correct?**
  _`store.Querier` has 2 INFERRED edges - model-reasoned connections that need verification._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05309734513274336 - nodes in this community are weakly interconnected._
- **Why does `seedPolicyJob()` connect `NewLayout` to `PolicySet`, `NewCipher`, `.CreateOrganization`, `context.Context`, `context.Context`, `Workspace`, `PolicyAttachment`, `log/slog.Logger`, `New`, `testing.T`, `Executor`, `Job`, `stubStore`, `api/main.go`, `store.Job`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.051498780062739634 - nodes in this community are weakly interconnected._
- **Why does `Queries` connect `context.Context` to `Cipher`, `NewCipher`, `FederatedClaim`, `stubQuerier`, `New`, `registryStub`, `store.Action`, `api/main.go`, `collectionStub`, `newService`, `store.Step`, `fakeStore`, `.ListPolicySetsForWorkspace`, `.GetWorkspace`, `workspaceStub`, `Job`, `Schedule`, `rsql.Node`, `History`, `sshAgentStub`, `vcsStub`, `Team`, `Collection`, `CliAuthSession`, `.Verify`, `Dispatcher`, `.QueryRow`, `PolicyExemption`, `Globalvar`, `store.Variable`, `stubStore`, `WorkspaceRunTrigger`, `PolicySet`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `.CreateAccess`, `Module`, `Workspacetag`, `newFakeProvider`, `ModuleVersion`, `Version`, `dispatcherStore`, `PolicyAttachment`, `PolicySetParameter`, `Provider`, `teamStub`, `.CreateProjectAccess`, `Webhook`, `Access`, `.GetProject`, `.CreateNotificationConfiguration`, `Workspace`, `Dispatcher`, `RepoWebhook`, `sharedStub`, `ProjectAccess`, `.CreateSSHKey`, `.CreateVCS`, `Review Focus`, `Tag`, `Content`, `.Query`, `.GetTemplate`, `.CreateOrganization`, `PolicyEvaluation`, `.CreateNotificationTrigger`, `PolicyOverride`, `Address`, `TempArchive`, `.WorkspaceNameTakenByOther`, `fakeStore`, `.ListNotificationDeliveriesByWorkspace`, `.AddNotificationConfigurationTemplate`, `.OrganizationNameTakenByOther`, `.DeleteWebhookDelivery`, `.RecordWebhookDelivery`, `.ListGlobalVariableSecretsAfter`, `.ListNotificationSecretsAfter`, `.ListVariableSecretsAfter`, `.ListVCSSecretsAfter`, `.UpdateHistoryOutput`?**
  _High betweenness centrality (0.012) - this node is a cross-community bridge._