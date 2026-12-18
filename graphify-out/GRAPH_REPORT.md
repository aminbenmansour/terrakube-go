# Graph Report - terrakube-unknown5  (2026-12-18)

## Corpus Check
- 831 files · ~503,518 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 25 file(s) not represented in the graph (top: .graphql 10, (none) 8, .example 1)

## Summary
- 7878 nodes · 38380 edges · 307 communities (225 shown, 82 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5771 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `deb2d525`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.Request
- rsql/rsql.go
- TFE API /remote/tfe/v2/
- NewPool
- unknownAttrStub
- 0001_core.sql
- net/http.Handler
- stubQuerier
- clilogin/handler_test.go
- newFixture
- .accept
- executionContext
- stubQuerier
- webhook/providers.go
- jobs
- net/http/httptest.ResponseRecorder
- store.Organization
- net/http.ResponseWriter
- Flags
- New
- go
- store.Ssh
- Dispatcher
- upstreamCapture
- time.Duration
- time.Time
- dev-services.sh
- api
- environment
- postgres
- go_pkg_context
- github.com/aminbenmansour/terrakube-go/internal/store.Team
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
- logSink
- stringPtr
- inspect.go
- Load
- Connection
- github.com/aminbenmansour/terrakube-go
- BuildPayload
- testing.T
- newService
- executor-e2e.sh
- releases_test.go
- WriteError
- stubStore
- package.json
- Contributing Guide
- plan.go
- jobs
- clilogin/handler.go
- sync.Mutex
- dex-config.yaml
- addDestination
- importerStubStore
- generated.go
- models
- authzRequest
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- .streamStepLog
- nestedStub
- renderChangesTable
- tfstate.Layout
- store.Action
- organization
- models_gen.go
- github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook
- graphql/models.go
- githubApp
- auth.Identity
- hcl.go
- REST contract, captured from upstream
- getJSON
- pat.py
- grantsAPI
- queue_test.go
- reader
- newTestService
- fakeStore
- Upgrading and version support
- io.Reader
- NewContext
- Resolver
- resolver
- CliAuthSession
- literal.go
- deliver_test.go
- Accepted limits in 1.x
- loadPage
- IssuerKeys
- Secret encryption at rest — design
- Handler
- .handle
- context.Context
- parseHCLItems
- Handler
- ui-rest-inventory.sh
- .fetch
- fake-terraform.sh
- os/exec.Cmd
- tfcClient
- telemetry.go
- steps
- publish
- ui-smoke.sh
- Metrics
- failingRow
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
- ApplyWorkspaceGrants
- .getContext
- with
- applyChangesFromLog
- .atomicWorkspace
- Link
- bitbucket
- .headers
- newStubStore
- fakeAccessTokenStore
- tarGzEntries
- NewPublicRegistry
- 0005_graphql_entities.sql
- Security policy
- 0029_provider_module.sql
- vcs
- Repository
- registryStub
- jobflow_test.go
- .Verify
- 0030_policy.sql
- failed
- Dispatcher
- .acceptShared
- store.Job
- fakeQuerier
- packagePlanArtifacts
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- Locker
- run
- streamEvents
- transientError
- query.go
- Permissions
- cron.go
- runTriggerAPI
- Threat model
- Sweeper
- Terrakube Go (Project README)
- store.Schedule
- newExecutionContext
- webhookWriteStub
- policyStub
- notification_outbox
- address
- backendconfig.go
- newImporterTestServer
- net/http.Client
- federatedStub
- RSQL filters in SQL — design
- importer_client.go
- Secret key rotation — design
- newService
- Dispatcher
- azure
- matchTrigger
- 0009_collection.sql
- branchRestrictionRefusal
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- .listVCSRepositories
- webhook/payload.go
- BranchPage
- .scriptEnvironment
- .ListOrganizationIDsByGroupNames
- Review Focus
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- sharedStub
- parseContextPatch
- jobContextResponse
- Review Focus
- WebhookSpec
- vcsStub
- templateTestAPI
- Cipher
- os.Process
- importerHandler
- RunStatus
- ResourceIdentifier
- TestModuleRegistryServesZipFromGitTag
- runBranchRefusal
- ContextLockKey
- NewLayout
- ui.go
- net/http.Header
- .importImporterWorkspace
- New
- log/slog.Logger
- workspace_run_trigger
- webhook
- jobstatus.Event
- vcs/status_test.go
- Kubernetes
- reliabilityStore
- provider-acceptance.sh
- provider-acceptance
- 0016_cli_auth_session.sql
- 0031_federated.sql
- NewDexValidator
- name
- load-test.sh
- with
- steps
- .QueryRow
- JSON:API 1.0 Conventions
- content
- Runbook
- dispatcherWith
- schedule
- image
- postgres
- 0028_team_token.sql
- env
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
- backup.sh
- restore.sh
- minio
- 0045_github_app_token.sql
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Queries` - 377 edges
3. `API` - 359 edges
4. `New()` - 212 edges
5. `stubQuerier` - 203 edges
6. `WriteError()` - 203 edges
7. `param()` - 118 edges
8. `ParseFieldsets()` - 111 edges
9. `Executor` - 92 edges
10. `WriteResource()` - 88 edges

## Surprising Connections (you probably didn't know these)
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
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

## Communities (307 total, 82 thin omitted)

### Community 0 - "net/http.Request"
Cohesion: 0.06
Nodes (33): BlockingReason(), configurationVersionResource(), activeRunStatus(), approvalGateStatus(), failedJobStatus(), optionalJSONList(), parseRunID(), runResource() (+25 more)

### Community 1 - "rsql/rsql.go"
Cohesion: 0.24
Nodes (3): And, Or, parser

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - "NewPool"
Cohesion: 0.05
Nodes (62): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect() (+54 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "net/http.Handler"
Cohesion: 0.05
Nodes (39): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON() (+31 more)

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.06
Nodes (53): DecodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+45 more)

### Community 10 - ".accept"
Cohesion: 0.22
Nodes (12): trimDedupe(), applyPRWorkflow(), connectionFor(), filtersOnPaths(), inlineCode(), resolveDiffFiles(), singleLineName(), strValue() (+4 more)

### Community 11 - "executionContext"
Cohesion: 0.02
Nodes (8): AccessEdge, executionContext, JobEdge, NotificationConfigurationEdge, NotificationTriggerEdge, OrganizationEdge, ProjectEdge, WorkspaceEdge

### Community 12 - "stubQuerier"
Cohesion: 0.02
Nodes (7): stubQuerier, sharedWebhookProvider(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow()

### Community 13 - "webhook/providers.go"
Cohesion: 0.20
Nodes (14): authorEmail(), parseBitbucket(), parseBitbucketDeliveries(), TestBitbucketMultiChangePushFansOut(), azurePayload, azureRepository, azureUser, bitbucketPayload (+6 more)

### Community 14 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.05
Nodes (78): atomicFailureContainer, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts() (+70 more)

### Community 16 - "store.Organization"
Cohesion: 0.12
Nodes (7): missingOrganizationStub, providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), stringValue(), organizationPermissions(), organizationResource()

### Community 17 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (9): API, New(), param(), parseList(), unknownCollection(), writeInUseConflict(), ParseFieldsets(), WriteCollection() (+1 more)

### Community 18 - "Flags"
Cohesion: 0.23
Nodes (24): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+16 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (73): pageMeta, parseActionFilter(), TestParseActionFilter(), newTestAPI(), TestCreateOrganizationRequiresName(), TestGetOrganizationNotFound(), TestListOrganizationsJSONAPI(), TestMalformedIDIsBadRequest() (+65 more)

### Community 20 - "go"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 22 - "Dispatcher"
Cohesion: 0.13
Nodes (3): Dispatcher, fakeStore, Store

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "time.Duration"
Cohesion: 0.08
Nodes (10): blockingLogPublisher, captureLogPublisher, fakeQueue, JobQueue, envDuration(), defaultRetryDelay(), waitOrDone(), TestCleanupStaleWorkspaces() (+2 more)

### Community 25 - "time.Time"
Cohesion: 0.17
Nodes (10): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), backoff(), TestBackoffGrowsAndCaps() (+2 more)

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
Nodes (57): agentAttrs, atomicErrorContainer, atomicErrorItem, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest (+49 more)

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
Cohesion: 0.12
Nodes (28): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+20 more)

### Community 45 - "logSink"
Cohesion: 0.10
Nodes (16): logSink, policyResult, policyViolation, redactor, applyPolicyExemptions(), confinedDir(), derefString(), finalizePolicyResult() (+8 more)

### Community 46 - "stringPtr"
Cohesion: 0.11
Nodes (33): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+25 more)

### Community 47 - "inspect.go"
Cohesion: 0.25
Nodes (16): InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge(), TestInspectRootModuleListsOnlyItsOwnFiles() (+8 more)

### Community 48 - "Load"
Cohesion: 0.11
Nodes (29): main(), run(), Config, Storage, Task 2: Serve archived logs from `/tfoutput/v1`, Task 1: Keyring configuration, Task 4: `rotatekeys` command, env() (+21 more)

### Community 49 - "Connection"
Cohesion: 0.05
Nodes (83): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), TestAzureRemoveWebhookIgnoresMissingSubscription(), TestAzureWebhookSubscriptions(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery() (+75 more)

### Community 51 - "BuildPayload"
Cohesion: 0.20
Nodes (26): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+18 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (206): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+198 more)

### Community 53 - "newService"
Cohesion: 0.09
Nodes (19): New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken() (+11 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.20
Nodes (17): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+9 more)

### Community 56 - "WriteError"
Cohesion: 0.04
Nodes (83): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+75 more)

### Community 57 - "stubStore"
Cohesion: 0.09
Nodes (4): policyStatus(), stubStore, ListPolicyEvaluationsByJobRow, stubStore

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.24
Nodes (10): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+2 more)

### Community 60 - "plan.go"
Cohesion: 0.20
Nodes (18): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+10 more)

### Community 61 - "jobs"
Cohesion: 0.14
Nodes (17): if, permissions, runs-on, if, permissions, runs-on, jobs, chart (+9 more)

### Community 62 - "clilogin/handler.go"
Cohesion: 0.24
Nodes (8): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON()

### Community 63 - "sync.Mutex"
Cohesion: 0.07
Nodes (29): cliBuild, cliRelease, constraintTerm, versionCache, versionIndex, assetBuild(), checksum(), compareVersions() (+21 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "addDestination"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 67 - "generated.go"
Cohesion: 0.14
Nodes (3): DirectiveRoot, Document(), TestUpstreamUIDocumentsMatchTheSchema()

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "authzRequest"
Cohesion: 0.18
Nodes (21): discoveryStub, authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI() (+13 more)

### Community 70 - "github.com/aminbenmansour/terrakube-go/internal/store.Organization"
Cohesion: 0.10
Nodes (4): templateStub, policyNotifyStore, scopeIDs(), demoOrganizations()

### Community 71 - ".streamStepLog"
Cohesion: 0.15
Nodes (13): compareStreamIDs(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey(), TestCompareStreamIDs(), TestParseResumeID() (+5 more)

### Community 72 - "nestedStub"
Cohesion: 0.11
Nodes (4): nestedStub, variableStore, relationshipRows(), flowInputs()

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "tfstate.Layout"
Cohesion: 0.18
Nodes (4): Review Focus, Task 1: Archive the final step log, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "models_gen.go"
Cohesion: 0.05
Nodes (34): AccessConnection, ComplexityRoot, JobConnection, NotificationConfigurationConnection, NotificationConfigurationResolver, NotificationTriggerConnection, OrganizationConnection, OrganizationResolver (+26 more)

### Community 78 - "github.com/aminbenmansour/terrakube-go/internal/store.RepoWebhook"
Cohesion: 0.13
Nodes (3): CreateRepoWebhookParams, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "githubApp"
Cohesion: 0.13
Nodes (4): splitGitHubRepository(), githubApp, provider, PullRequestInfo

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (17): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+9 more)

### Community 82 - "hcl.go"
Cohesion: 0.17
Nodes (18): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+10 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "getJSON"
Cohesion: 0.31
Nodes (3): getJSON(), Group, RepositoryPage

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "grantsAPI"
Cohesion: 0.27
Nodes (12): doGrant(), grantsAPI(), TestGrantsRejectUnknownAttributes(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults() (+4 more)

### Community 88 - "queue_test.go"
Cohesion: 0.08
Nodes (27): LogPublisher, newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestWorkspaceLockHoldsTheRun(), TestAckDeletesTheJobMessage() (+19 more)

### Community 90 - "newTestService"
Cohesion: 0.19
Nodes (17): AuthorizeRequest, ChallengeS256(), TestPKCEMatchesTheRFCVector(), VerifyS256(), NewService(), codeFromLocation(), newFakeStore(), newTestService() (+9 more)

### Community 92 - "Upgrading and version support"
Cohesion: 0.14
Nodes (12): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+4 more)

### Community 93 - "io.Reader"
Cohesion: 0.04
Nodes (22): cleanupReadCloser, importerStubStorage, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend (+14 more)

### Community 94 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 95 - "Resolver"
Cohesion: 0.16
Nodes (4): ProjectResolver, Resolver, ResolverRoot, TestOwnerRule()

### Community 96 - "resolver"
Cohesion: 0.24
Nodes (7): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), Resolve(), TestNormalizeVersion(), resolver

### Community 97 - "CliAuthSession"
Cohesion: 0.07
Nodes (15): fakeStore, Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+7 more)

### Community 98 - "literal.go"
Cohesion: 0.16
Nodes (15): Literal, TestWriteRunVariablesFileIsSortedPrivateAndReplaced(), writeRunVariablesFile(), Parse(), removeIndentation(), TestParseAcceptsTheHCLForms(), TestParseDecodesEscapes(), TestParseDecodesHeredocs() (+7 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.18
Nodes (18): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+10 more)

### Community 100 - "Accepted limits in 1.x"
Cohesion: 0.25
Nodes (7): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Upgrade

### Community 101 - "loadPage"
Cohesion: 0.16
Nodes (7): collectionSpec, DB, failingDB, listArgs, afterString(), loadPage(), parsePage()

### Community 102 - "IssuerKeys"
Cohesion: 0.11
Nodes (18): IssuerKeys, signingKey, Service, Store, decodeJWKPart(), ecCurve(), jwkKey(), NewIssuerKeys() (+10 more)

### Community 103 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 104 - "Handler"
Cohesion: 0.28
Nodes (4): ClaimsFromContext(), internalMayRead(), TestInternalMayRead(), Handler

### Community 105 - ".handle"
Cohesion: 0.24
Nodes (3): isTransient(), parseAttempt(), Inject()

### Community 106 - "context.Context"
Cohesion: 0.01
Nodes (63): tagStub, main(), run(), fakeStore, versionQuerier, fakePinger, createTestProject(), createTestWorkspace() (+55 more)

### Community 108 - "Handler"
Cohesion: 0.10
Nodes (23): Claims, Type, TestIdentityRoundTripsThroughContext(), WithIdentity(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI() (+15 more)

### Community 110 - ".fetch"
Cohesion: 0.27
Nodes (7): importerPort(), sameOrigin(), effectivePort(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 116 - "telemetry.go"
Cohesion: 0.11
Nodes (13): requestLogger(), collectorURL(), Extract(), Setup(), SpanID(), exportedSpans(), keys(), serviceName() (+5 more)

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
Cohesion: 0.12
Nodes (6): metricsSource, Deps, fakeStats, Metrics, Pinger, StatsSource

### Community 122 - "notificationSendAPI"
Cohesion: 0.13
Nodes (25): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+17 more)

### Community 123 - "Terrakube Compatibility Skill"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.05
Nodes (16): listQuery, stubLists, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs (+8 more)

### Community 127 - "DispatchEvaluation"
Cohesion: 0.13
Nodes (17): JobQueue, stubJobQueue, EvaluationRequest, fakeQueue, JobQueue, DispatchEvaluation(), strptr(), fakeQueue (+9 more)

### Community 128 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "release.yml"
Cohesion: 0.25
Nodes (7): name, on, push, release, permissions, tags, types

### Community 139 - "ApplyWorkspaceGrants"
Cohesion: 0.25
Nodes (8): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, fakeWorkspaceStore, WorkspaceStore

### Community 140 - ".getContext"
Cohesion: 0.23
Nodes (7): applyStepStatus(), sanitizeContextDocument(), sanitizeContextNode(), isTerminal(), writeEndEvent(), writeLiveEvent(), liveEvent

### Community 141 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 142 - "applyChangesFromLog"
Cohesion: 0.31
Nodes (12): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+4 more)

### Community 143 - ".atomicWorkspace"
Cohesion: 0.10
Nodes (8): atomicOperation, webhookSyncRef, atomicOperationCode(), atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), NormalizeRepository()

### Community 144 - "Link"
Cohesion: 0.06
Nodes (57): notificationConfigurationRelationships, policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource() (+49 more)

### Community 145 - "bitbucket"
Cohesion: 0.32
Nodes (4): diffPaths(), TestBitbucketDiffPaths(), ownerAndRepo(), bitbucket

### Community 146 - ".headers"
Cohesion: 0.36
Nodes (3): nextLink(), githubOwnerAndRepo(), github

### Community 147 - "newStubStore"
Cohesion: 0.14
Nodes (42): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+34 more)

### Community 150 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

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

### Community 157 - "registryStub"
Cohesion: 0.03
Nodes (13): registryStub, filterVersions(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), emptyRegistryStore(), refreshStore (+5 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.10
Nodes (35): jobDestroys(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse(), ParseCommands(), Seed(), TemplateDestroys() (+27 more)

### Community 159 - ".Verify"
Cohesion: 0.14
Nodes (6): DexValidator, Dex, Exchanger, fakeDex, contains(), stringSlice()

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "failed"
Cohesion: 0.30
Nodes (6): isDigits(), doJSON(), failed(), providerError(), Error, gitlab

### Community 163 - "Dispatcher"
Cohesion: 0.20
Nodes (11): strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace(), TestTickSkipsLockedWorkspaceAndUnparseableCron() (+3 more)

### Community 164 - ".acceptShared"
Cohesion: 0.24
Nodes (11): TestTerrakubeCommandParsing(), branchFromRef(), nonEmptyPtr(), terrakubeCommand(), azureBranch(), parseAzure(), parseGitHub(), parseGitLab() (+3 more)

### Community 166 - "store.Job"
Cohesion: 0.04
Nodes (14): AccessTokenStore, jobStub, workspaceStub, policySummary, statusQuerier, isCancelledStatus(), environmentMap(), driftSourceJob() (+6 more)

### Community 167 - "fakeQuerier"
Cohesion: 0.06
Nodes (4): globalVarStub, vcsStub, encryptedStore, fakeQuerier

### Community 168 - "packagePlanArtifacts"
Cohesion: 0.09
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "github.com/aminbenmansour/terrakube-go/internal/auth.Identity"
Cohesion: 0.10
Nodes (9): staticVerifier, contains(), New(), stringPtr(), stringSlice(), fakeStore, Service, Store (+1 more)

### Community 170 - "Locker"
Cohesion: 0.22
Nodes (4): Locker, fakeLocker, JobLocker, recordingLocker

### Community 171 - "run"
Cohesion: 0.05
Nodes (48): main(), run(), NewCodeVerifier(), TestConsentPageEscapesAndShowsLimits(), TestNewCodeVerifier(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), New() (+40 more)

### Community 172 - "streamEvents"
Cohesion: 0.24
Nodes (5): SubscriptionResolver, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 174 - "query.go"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 175 - "Permissions"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 176 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 177 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 178 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 179 - "Sweeper"
Cohesion: 0.33
Nodes (6): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper

### Community 180 - "Terrakube Go (Project README)"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 181 - "store.Schedule"
Cohesion: 0.10
Nodes (14): runTriggerStub, scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate() (+6 more)

### Community 183 - "webhookWriteStub"
Cohesion: 0.16
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 184 - "policyStub"
Cohesion: 0.04
Nodes (12): policyStub, emptyPolicyStore(), CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, ListPolicySetsForWorkspaceParams (+4 more)

### Community 185 - "notification_outbox"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "backendconfig.go"
Cohesion: 0.53
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 190 - "newImporterTestServer"
Cohesion: 0.18
Nodes (23): roundTripFunc, newImporterHandler(), doImporterRequest(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates(), TestImporterForbiddenMessages(), TestImporterImportNoStateAndNoCollections() (+15 more)

### Community 191 - "net/http.Client"
Cohesion: 0.16
Nodes (7): normalizeStateText(), importerBlockedIP(), Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly()

### Community 192 - "federatedStub"
Cohesion: 0.08
Nodes (9): federatedStub, fakeStore, authorized(), claimsMatch(), claimValueMatches(), CreateFederatedClaimParams, CreateFederatedParams, UpdateFederatedClaimParams (+1 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 195 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 196 - "newService"
Cohesion: 0.29
Nodes (9): dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret(), TestVerifyRejectsAnExpiredToken() (+1 more)

### Community 197 - "Dispatcher"
Cohesion: 0.14
Nodes (10): channelLabel(), networkCause(), parseRetryAfter(), NewDispatcher(), strPtr(), Configuration, DeliveryMetrics, deliveryRecorder (+2 more)

### Community 198 - "azure"
Cohesion: 0.34
Nodes (4): azureBranch(), parseAzureSource(), azure, azureRepo

### Community 199 - "matchTrigger"
Cohesion: 0.33
Nodes (5): globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "branchRestrictionRefusal"
Cohesion: 0.29
Nodes (8): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), branchRestrictionRefusal(), firstConfiguredBranch(), runSource

### Community 203 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.08
Nodes (20): EvaluationStore, cancelRunStore, captureJobs(), failEvaluationJob(), TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch(), applyJobVariables(), jobRunVariables() (+12 more)

### Community 204 - ".listVCSRepositories"
Cohesion: 0.42
Nodes (3): discoveryPage(), vcsConnection(), writeRawJSON()

### Community 205 - "webhook/payload.go"
Cohesion: 0.25
Nodes (5): deliveryID(), runActor(), TestRunActorNormalizesTheProviderActor(), viaFor(), stringPtr()

### Community 206 - "BranchPage"
Cohesion: 0.33
Nodes (4): azureRepositoryName(), TestParseAzureSource(), Branch, BranchPage

### Community 207 - ".scriptEnvironment"
Cohesion: 0.06
Nodes (34): gitConfig, preparedWorkspace, toolsPaths, TestGitSourceDetection(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch() (+26 more)

### Community 209 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 210 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.03
Nodes (8): collectionStub, addressQuerier, Store, sweepStore, CreateRepoWebhookDeliveryParams, RepoWebhookDelivery, RunTriggerEvent, WebhookDelivery

### Community 212 - "parseContextPatch"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 213 - "jobContextResponse"
Cohesion: 0.29
Nodes (6): cachedOutputs, jobContextResponse, noChangePlan, policyEvaluationContext, structuredOutputStatus, terraformOutput

### Community 214 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 215 - "WebhookSpec"
Cohesion: 0.53
Nodes (3): azureEventTypes(), bitbucketEvents(), WebhookSpec

### Community 216 - "vcsStub"
Cohesion: 0.09
Nodes (6): vcsStub, newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 217 - "templateTestAPI"
Cohesion: 0.67
Nodes (4): newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI(), TestTemplateRejectsUnknownAttributes()

### Community 218 - "Cipher"
Cohesion: 0.11
Nodes (34): formatOldKeys(), logReport(), Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator (+26 more)

### Community 220 - "importerHandler"
Cohesion: 0.23
Nodes (10): importerHandler, importerSensitiveVariable, importerWorkspaceRequest, importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning(), importerStateError(), importerTagError() (+2 more)

### Community 222 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 224 - "TestModuleRegistryServesZipFromGitTag"
Cohesion: 0.50
Nodes (3): readZipEntry(), TestModuleRegistryServesZipFromGitTag(), zipNames()

### Community 225 - "runBranchRefusal"
Cohesion: 1.00
Nodes (3): configuredBranch(), runBranchRefusal(), shortRef()

### Community 226 - "ContextLockKey"
Cohesion: 0.67
Nodes (3): ContextLockKey(), RunTriggerLockKey(), TestContextLockKeyDoesNotCollideWithTheJobKey()

### Community 228 - "NewLayout"
Cohesion: 0.06
Nodes (70): main(), run(), gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource() (+62 more)

### Community 232 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 235 - "net/http.Header"
Cohesion: 0.22
Nodes (6): atomicErrorWriter, atomicErrorDetails(), newAtomicErrorWriter(), writeAtomicFailure(), githubHeaders(), headerValue()

### Community 236 - ".importImporterWorkspace"
Cohesion: 0.49
Nodes (4): requireTFCHeaders(), writeImporterJSON(), writeImporterPlain(), writeImporterRateLimit()

### Community 241 - "New"
Cohesion: 0.08
Nodes (34): Deps, EventSource, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller() (+26 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.08
Nodes (28): Deps, policyEvalFixture, replay, Validator, shutdownTelemetryWith(), startScheduler(), waitFor(), watchLease() (+20 more)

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
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 259 - "reliabilityStore"
Cohesion: 0.08
Nodes (6): historyStub, artifactStore, historyStub, reliabilityStore, GetHistoryByJobReferenceParams, stubStore

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 265 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "NewDexValidator"
Cohesion: 0.09
Nodes (31): jwksServer, dexFixture, oidcServer, decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGitHubAppUsesTheStoredAppID(), TestVCSDiscoveryGroups() (+23 more)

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

### Community 279 - ".QueryRow"
Cohesion: 0.02
Nodes (11): teamStub, CreatePolicyOverrideParams, GetArchiveRow, GetHistoryBeforeParams, GetJobByWorkspaceAndTriggerParams, GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetJobPRDetailsParams (+3 more)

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
Cohesion: 0.21
Nodes (6): testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), Store, stubStore, Sweeper

### Community 352 - "Refresher"
Cohesion: 0.10
Nodes (23): NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+15 more)

### Community 361 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 373 - "0045_github_app_token.sql"
Cohesion: 0.83
Nodes (3): github_app_token, index_app_id_installation_id, index_app_id_owner

### Community 383 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.08
Nodes (19): Executor, applyRefusal(), destroyRefusal(), captureSteps(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), isCancelledStatus() (+11 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 842 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **82 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.ResponseWriter` to `net/http.Handler`, `.listVCSRepositories`, `.atomicWorkspace`, `Link`, `store.Organization`, `log/slog.Logger`, `NewPublicRegistry`, `WriteError`, `go_pkg_context`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.Request` be split into smaller, more focused modules?**
  _Cohesion score 0.059892541087231355 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `NewPool` to `testing.T`, `go_pkg_context`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `NewPool` be split into smaller, more focused modules?**
  _Cohesion score 0.05217391304347826 - nodes in this community are weakly interconnected._
- **Why does `Upgrade` connect `NewPool` to `Kubernetes`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `unknownAttrStub` be split into smaller, more focused modules?**
  _Cohesion score 0.06262626262626263 - nodes in this community are weakly interconnected._