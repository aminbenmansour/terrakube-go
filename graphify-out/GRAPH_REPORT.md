# Graph Report - terrakube-unknown4  (2026-12-18)

## Corpus Check
- 831 files · ~503,012 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 25 file(s) not represented in the graph (top: .graphql 10, (none) 8, .example 1)

## Summary
- 7873 nodes · 38360 edges · 311 communities (211 shown, 100 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5767 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `2495213f`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- Parse
- TFE API /remote/tfe/v2/
- Secret encryption at rest — design
- Flags
- 0001_core.sql
- net/http.Handler
- Cipher
- clilogin/handler_test.go
- newFixture
- .accept
- executionContext
- context.Context
- stubQuerier
- jobs
- net/http/httptest.ResponseRecorder
- store.Organization
- net/http.Request
- Flags
- New
- go
- .CreateWorkspace
- fakeStore
- upstreamCapture
- ._Project
- resolver
- dev-services.sh
- api
- environment
- postgres
- go_pkg_context
- logSink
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
- netguard_test.go
- stringPtr
- inspect.go
- Load
- Connection
- github.com/aminbenmansour/terrakube-go
- BuildPayload
- testing.T
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- executor-e2e.sh
- releases_test.go
- WriteError
- stubStore
- package.json
- Contributing Guide
- plan.go
- jobs
- clilogin/handler.go
- .installVersion
- dex-config.yaml
- jobVariableArguments
- newFakeProvider
- .getDoc
- models
- authzRequest
- store.Module
- Handler
- .Query
- renderChangesTable
- tfstate.Layout
- ._Template
- organization
- generated.go
- net/http.Handler
- graphql/models.go
- time.Duration
- auth.Identity
- hcl.go
- REST contract, captured from upstream
- getJSON
- pat.py
- grantsAPI
- newTestExecutor
- reader
- newTestService
- Upgrading and version support
- io.Reader
- Service
- resolver
- CliAuthSession
- literal.go
- deliver_test.go
- Accepted limits in 1.x
- newService
- IssuerKeys
- .CreateTeam
- store.Querier
- parseHCLItems
- .CreateVCS
- ui-rest-inventory.sh
- .fetch
- fake-terraform.sh
- os/exec.Cmd
- Job
- NewCipher
- steps
- publish
- ui-smoke.sh
- Metrics
- store.Schedule
- notificationSendAPI
- Terrakube Compatibility Skill
- capture.sh
- 0008_action.sql
- store.WorkspaceRunTrigger
- .EnqueueJob
- fakeAccessTokenStore
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- release.yml
- reader
- AccessConnection
- with
- inspect.go
- github.com/aminbenmansour/terrakube-go/internal/store.Webhook
- Link
- newStubStore
- notification/payload.go
- tarGzEntries
- latestVersion
- 0005_graphql_entities.sql
- Security policy
- 0029_provider_module.sql
- vcs
- Repository
- registryStub
- jobflow_test.go
- workspaceTagBindings
- 0030_policy.sql
- failed
- newDispatcherFixture
- parseHCLItems
- globalVarStub
- .ListProjectAccessByProjectAndNames
- packagePlanArtifacts
- store.TeamToken
- query.go
- New
- ModuleVersion
- transientError
- tagStub
- .CreateProject
- cron.go
- Permissions
- store.Address
- Terrakube Go (Project README)
- webhookWriteStub
- .CreateWebhookEvent
- Service
- policyStub
- notification_outbox
- address
- .Verify
- newImporterTestServer
- importerHandler
- .ListOrganizationIDsByGroupNames
- RSQL filters in SQL — design
- importer_client.go
- Secret key rotation — design
- Review Focus
- bitbucket
- .CreateRepoWebhookDelivery
- 0009_collection.sql
- jobVariableArguments
- newDispatcher
- .Exchange
- NotificationConfiguration
- .CreateRepoWebhookDelivery
- collectionStub
- sharedStub
- dispatcherStore
- .IssueCliAuthCode
- .UpdateJobOutput
- vcsTestAPI
- templateTestAPI
- Cipher
- os.Process
- importerHandler
- ecSigningKey
- NewLayout
- store.Federated
- ui.go
- net/http.Header
- backendconfig.go
- failingRow
- log/slog.Logger
- workspace_run_trigger
- webhook
- jobstatus.Event
- SendCommitStatus
- Kubernetes
- reliabilityStore
- provider-acceptance.sh
- Dispatcher
- provider-acceptance
- 0016_cli_auth_session.sql
- 0031_federated.sql
- NewDexValidator
- name
- Service
- load-test.sh
- with
- steps
- .QueryRow
- fakeStore
- JSON:API 1.0 Conventions
- content
- Runbook
- dispatcherWith
- store.Address
- schedule
- image
- New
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
- store.Job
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

## Communities (311 total, 100 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (36): RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), BlockingReason(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), parseRunID() (+28 more)

### Community 1 - "Parse"
Cohesion: 0.09
Nodes (23): parseActionFilter(), TestParseActionFilter(), Parse(), dump(), TestParse(), TestParseRejects(), exists(), likePattern() (+15 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - "Secret encryption at rest — design"
Cohesion: 0.11
Nodes (30): Archive, ExportOptions, ImportOptions, Report, TableReport, logReport(), main(), readArchive() (+22 more)

### Community 4 - "Flags"
Cohesion: 0.06
Nodes (3): GetJobByWorkspaceAndTriggerParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "net/http.Handler"
Cohesion: 0.04
Nodes (45): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, handler, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams() (+37 more)

### Community 7 - "Cipher"
Cohesion: 0.04
Nodes (3): workspaceStub, policyCheckOutput(), stubQuerier

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): DecodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - ".accept"
Cohesion: 0.09
Nodes (37): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID() (+29 more)

### Community 12 - "context.Context"
Cohesion: 0.01
Nodes (16): actionStub, importerStubStore, nestedStub, stubQuerier, templateStub, unknownAttrStub, vcsStub, variableStore (+8 more)

### Community 13 - "stubQuerier"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 14 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.05
Nodes (73): atomicFailureContainer, policyEvalFixture, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory() (+65 more)

### Community 16 - "store.Organization"
Cohesion: 0.12
Nodes (6): missingOrganizationStub, providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), organizationPermissions(), organizationResource()

### Community 17 - "net/http.Request"
Cohesion: 0.07
Nodes (7): API, New(), param(), parseList(), unknownCollection(), ParseFieldsets(), WriteCollection()

### Community 18 - "Flags"
Cohesion: 0.06
Nodes (50): fakeAccessTokenStore, Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, contains() (+42 more)

### Community 19 - "New"
Cohesion: 0.07
Nodes (58): pageMeta, newTestAPI(), TestCreateOrganizationRequiresName(), TestGetOrganizationNotFound(), TestListOrganizationsJSONAPI(), TestMalformedIDIsBadRequest(), TestMountPrefixDoesNotConfuseTheIDCheck(), TestOversizedBodyIsRefused() (+50 more)

### Community 20 - "go"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - ".CreateWorkspace"
Cohesion: 0.03
Nodes (18): JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, NotificationTriggerConnection, NotificationTriggerEdge, OrganizationConnection, OrganizationEdge (+10 more)

### Community 22 - "fakeStore"
Cohesion: 0.06
Nodes (9): Dispatcher, EvaluationRequest, EvaluationStore, fakeStore, Store, DispatchEvaluation(), failEvaluationJob(), strptr() (+1 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "._Project"
Cohesion: 0.04
Nodes (25): waitFor(), blockingLogPublisher, captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), defaultRetryDelay() (+17 more)

### Community 25 - "resolver"
Cohesion: 0.18
Nodes (9): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), strptr(), pgtypeTime() (+1 more)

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
Nodes (59): agentAttrs, atomicErrorContainer, atomicErrorItem, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest (+51 more)

### Community 31 - "logSink"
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

### Community 45 - "netguard_test.go"
Cohesion: 0.27
Nodes (7): Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly(), blockedAddress(), TestBlockedAddressRanges()

### Community 46 - "stringPtr"
Cohesion: 0.17
Nodes (23): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+15 more)

### Community 47 - "inspect.go"
Cohesion: 0.18
Nodes (19): readZipEntry(), TestModuleRegistryServesZipFromGitTag(), zipNames(), InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip() (+11 more)

### Community 48 - "Load"
Cohesion: 0.16
Nodes (22): Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envInt64Zero(), envList(), Load() (+14 more)

### Community 49 - "Connection"
Cohesion: 0.11
Nodes (35): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+27 more)

### Community 51 - "BuildPayload"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 52 - "testing.T"
Cohesion: 0.01
Nodes (238): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+230 more)

### Community 53 - "github.com/aminbenmansour/terrakube-go/internal/auth.Identity"
Cohesion: 0.09
Nodes (8): staticVerifier, stringPtr(), stringSlice(), newFakeStore(), fakeStore, Service, Store, userVerifier

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.14
Nodes (23): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+15 more)

### Community 56 - "WriteError"
Cohesion: 0.04
Nodes (85): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+77 more)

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

### Community 62 - "clilogin/handler.go"
Cohesion: 0.24
Nodes (8): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON()

### Community 63 - ".installVersion"
Cohesion: 0.11
Nodes (23): cliBuild, cliRelease, constraintTerm, assetBuild(), checksum(), compareVersions(), constraintTerms(), download() (+15 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "jobVariableArguments"
Cohesion: 0.10
Nodes (17): runTriggerStub, addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+9 more)

### Community 66 - "newFakeProvider"
Cohesion: 0.23
Nodes (21): TestGitHubAppCommentReactionUsesInstallationToken(), appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+13 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "authzRequest"
Cohesion: 0.18
Nodes (21): discoveryStub, authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI() (+13 more)

### Community 70 - "store.Module"
Cohesion: 0.16
Nodes (7): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, GetModuleByOrganizationAndNameParams, UpdateModuleParams

### Community 71 - "Handler"
Cohesion: 0.05
Nodes (42): versionCache, versionIndex, ClaimsFromContext(), New(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), applyContextPatch() (+34 more)

### Community 72 - ".Query"
Cohesion: 0.03
Nodes (20): metricsSource, policyStatus(), CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams (+12 more)

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "tfstate.Layout"
Cohesion: 0.14
Nodes (7): Config, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "generated.go"
Cohesion: 0.03
Nodes (33): collectionSpec, ComplexityRoot, DB, DirectiveRoot, EventSource, failingDB, listArgs, NotificationConfigurationResolver (+25 more)

### Community 78 - "net/http.Handler"
Cohesion: 0.17
Nodes (15): newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope(), TestGetStepLogRequiresToken(), TestGetStepLogReturnsArchivedOutput(), TestGetStepLogWithoutOutputIsNotFound() (+7 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "time.Duration"
Cohesion: 0.16
Nodes (4): splitGitHubRepository(), githubHeaders(), githubApp, PullRequestInfo

### Community 81 - "auth.Identity"
Cohesion: 0.09
Nodes (15): groupVerifier, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, fakeVerifier, fakeIssuer, TokenIssuer (+7 more)

### Community 82 - "hcl.go"
Cohesion: 0.17
Nodes (18): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+10 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "getJSON"
Cohesion: 0.18
Nodes (6): nextLink(), getJSON(), githubOwnerAndRepo(), github, Group, RepositoryPage

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "grantsAPI"
Cohesion: 0.18
Nodes (17): doGrant(), grantsAPI(), TestGrantsRejectUnknownAttributes(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults() (+9 more)

### Community 88 - "newTestExecutor"
Cohesion: 0.08
Nodes (24): fakeLocker, JobLocker, recordingLocker, newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs() (+16 more)

### Community 90 - "newTestService"
Cohesion: 0.14
Nodes (22): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestConsentPageEscapesAndShowsLimits(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+14 more)

### Community 92 - "Upgrading and version support"
Cohesion: 0.14
Nodes (12): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+4 more)

### Community 93 - "io.Reader"
Cohesion: 0.04
Nodes (21): cleanupReadCloser, importerStubStorage, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend (+13 more)

### Community 94 - "Service"
Cohesion: 0.24
Nodes (5): Service, cliRedirect(), hashCode(), randomToken(), sanitizeName()

### Community 96 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 97 - "CliAuthSession"
Cohesion: 0.18
Nodes (4): fakeStore, Store, CliAuthSession, CreateCliAuthSessionParams

### Community 98 - "literal.go"
Cohesion: 0.16
Nodes (15): Literal, TestWriteRunVariablesFileIsSortedPrivateAndReplaced(), writeRunVariablesFile(), Parse(), removeIndentation(), TestParseAcceptsTheHCLForms(), TestParseDecodesEscapes(), TestParseDecodesHeredocs() (+7 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.18
Nodes (18): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+10 more)

### Community 100 - "Accepted limits in 1.x"
Cohesion: 0.25
Nodes (7): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Upgrade

### Community 101 - "newService"
Cohesion: 0.23
Nodes (13): New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership(), TestInstanceOwnerCanRevokeAnyToken() (+5 more)

### Community 102 - "IssuerKeys"
Cohesion: 0.23
Nodes (5): IssuerKeys, decodeJWKPart(), ecCurve(), jwkKey(), rsaPublicKey()

### Community 103 - ".CreateTeam"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 106 - "store.Querier"
Cohesion: 0.02
Nodes (8): createTestProject(), MigrateWorkspaceProjectParams, Queries, SetJobApprovalTeamParams, SetJobPlanArtifactsParams, UpdatePolicyAttachmentParams, UpdateRepoWebhookDeliveryStatusParams, UpdateWorkspacePolicyComplianceParams

### Community 108 - ".CreateVCS"
Cohesion: 0.15
Nodes (14): Claims, Type, Classify(), claimsFromContext(), isActiveStepStatus(), isExternalUser(), ValidateActiveStep(), withClaims() (+6 more)

### Community 110 - ".fetch"
Cohesion: 0.20
Nodes (9): nestedDocument, importerPort(), sameOrigin(), effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex() (+1 more)

### Community 115 - "Job"
Cohesion: 0.22
Nodes (4): importerSensitiveVariable, importerWorkspaceRequest, tfcClient, derefString()

### Community 116 - "NewCipher"
Cohesion: 0.05
Nodes (80): connect(), main(), run(), main(), run(), main(), run(), main() (+72 more)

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
Cohesion: 0.11
Nodes (6): Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource

### Community 122 - "notificationSendAPI"
Cohesion: 0.13
Nodes (25): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+17 more)

### Community 123 - "Terrakube Compatibility Skill"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "store.WorkspaceRunTrigger"
Cohesion: 0.09
Nodes (5): actionFilter, listQuery, stubLists, Task 3: Handler cutover, ListSpec

### Community 127 - ".EnqueueJob"
Cohesion: 0.11
Nodes (19): JobQueue, stubJobQueue, fakeQueue, JobQueue, testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), fakeQueue (+11 more)

### Community 128 - "fakeAccessTokenStore"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "release.yml"
Cohesion: 0.25
Nodes (7): name, on, push, release, permissions, tags, types

### Community 139 - "reader"
Cohesion: 0.31
Nodes (4): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetPolicyEvaluationStatusParams, UpsertPolicyEvaluationParams

### Community 141 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 142 - "inspect.go"
Cohesion: 0.26
Nodes (12): commentFixture(), newCommentAPI(), runTick(), TestCommentIncludesChangesTableFromPlanJSON(), TestCompletionReactionForCommandComment(), TestNoCompletionReactionWithoutCommandComment(), TestPolicySummary(), TestPublishApplyComment() (+4 more)

### Community 143 - "github.com/aminbenmansour/terrakube-go/internal/store.Webhook"
Cohesion: 0.07
Nodes (15): atomicOperation, webhookEventAttrs, webhookSyncRef, strPtr(), strValue(), atomicOperationCode(), atomicWorkspaceHref(), isAtomicRequest() (+7 more)

### Community 144 - "Link"
Cohesion: 0.06
Nodes (59): notificationConfigurationRelationships, policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource() (+51 more)

### Community 147 - "newStubStore"
Cohesion: 0.13
Nodes (44): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+36 more)

### Community 149 - "notification/payload.go"
Cohesion: 0.38
Nodes (10): buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank(), slackStatusColor() (+2 more)

### Community 150 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 151 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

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
Cohesion: 0.08
Nodes (5): registryStub, filterVersions(), emptyRegistryStore(), CreateModuleParams, UpdateModuleVersionParams

### Community 158 - "jobflow_test.go"
Cohesion: 0.16
Nodes (27): configuredBranch(), jobDestroys(), runBranchRefusal(), shortRef(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys() (+19 more)

### Community 159 - "workspaceTagBindings"
Cohesion: 0.14
Nodes (6): DexValidator, Dex, Exchanger, fakeDex, contains(), stringSlice()

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "failed"
Cohesion: 0.11
Nodes (14): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), isDigits(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), doJSON() (+6 more)

### Community 163 - "newDispatcherFixture"
Cohesion: 0.29
Nodes (10): strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace(), TestTickSkipsLockedWorkspaceAndUnparseableCron() (+2 more)

### Community 164 - "parseHCLItems"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 166 - "globalVarStub"
Cohesion: 0.05
Nodes (27): AccessTokenStore, jobStub, logSink, policyResult, policySummary, policyViolation, redactor, statusQuerier (+19 more)

### Community 167 - ".ListProjectAccessByProjectAndNames"
Cohesion: 0.05
Nodes (5): sshAgentStub, policyNotifyStore, vcsStub, encryptedStore, fakeQuerier

### Community 168 - "packagePlanArtifacts"
Cohesion: 0.09
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "store.TeamToken"
Cohesion: 0.08
Nodes (16): contains(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser() (+8 more)

### Community 170 - "query.go"
Cohesion: 0.38
Nodes (7): bashToolsPath(), groovyClasspath(), sourceDirectories(), sourceFiles(), TestBashToolsPathAddsScriptsAndToolsTree(), TestGroovyClasspathAddsEverySourceDirectory(), uniqueStrings()

### Community 171 - "New"
Cohesion: 0.10
Nodes (20): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+12 more)

### Community 174 - "tagStub"
Cohesion: 0.05
Nodes (5): tagStub, parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 176 - "cron.go"
Cohesion: 0.24
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 178 - "store.Address"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 180 - "Terrakube Go (Project README)"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 181 - "webhookWriteStub"
Cohesion: 0.11
Nodes (12): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+4 more)

### Community 183 - "Service"
Cohesion: 0.16
Nodes (17): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure(), TestMigrateWebhooksV1ToV2RetriesFailedSync() (+9 more)

### Community 184 - "policyStub"
Cohesion: 0.04
Nodes (10): policyStub, emptyPolicyStore(), CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, ListPolicySetsForWorkspaceParams (+2 more)

### Community 185 - "notification_outbox"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - ".Verify"
Cohesion: 0.43
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 190 - "newImporterTestServer"
Cohesion: 0.20
Nodes (24): roundTripFunc, newImporterHandler(), doImporterRequest(), newImporterStubStorage(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates(), TestImporterForbiddenMessages() (+16 more)

### Community 192 - ".ListOrganizationIDsByGroupNames"
Cohesion: 0.18
Nodes (3): federatedStub, CreateFederatedClaimParams, UpdateFederatedClaimParams

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 195 - "Secret key rotation — design"
Cohesion: 0.09
Nodes (20): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs, Approaches considered (+12 more)

### Community 197 - "Review Focus"
Cohesion: 0.05
Nodes (24): channelLabel(), networkCause(), parseRetryAfter(), backoff(), NewDispatcher(), strPtr(), strPtr(), testLogger() (+16 more)

### Community 198 - "bitbucket"
Cohesion: 0.19
Nodes (8): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), azure, azureRepo, Branch, BranchPage

### Community 199 - ".CreateRepoWebhookDelivery"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 203 - "jobVariableArguments"
Cohesion: 0.39
Nodes (9): applyJobVariables(), jobRunVariables(), jobVariableArguments(), jobWithVariables(), TestApplyJobVariablesAsArgumentsLeavesTheEnvAlone(), TestApplyJobVariablesReplacesTheWorkspaceValue(), TestJobVariableArgumentsKeepStructuredValuesOutOfVar(), TestJobVariablesIgnorePlainJobsAndBrokenValues() (+1 more)

### Community 204 - "newDispatcher"
Cohesion: 0.39
Nodes (7): newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling()

### Community 205 - ".Exchange"
Cohesion: 0.29
Nodes (4): TokenResponse, decodeGroups(), int32Value(), stringValue()

### Community 207 - "NotificationConfiguration"
Cohesion: 0.09
Nodes (21): gitConfig, TestGitSourceDetection(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey() (+13 more)

### Community 216 - "vcsTestAPI"
Cohesion: 0.60
Nodes (5): newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 217 - "templateTestAPI"
Cohesion: 0.67
Nodes (4): newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI(), TestTemplateRejectsUnknownAttributes()

### Community 218 - "Cipher"
Cohesion: 0.07
Nodes (39): tableSpec, Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries (+31 more)

### Community 220 - "importerHandler"
Cohesion: 0.18
Nodes (8): normalizeStateText(), importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning(), importerStateError(), importerTagError(), importerVariableError(), importerWorkspaceCreationError()

### Community 222 - "ecSigningKey"
Cohesion: 0.29
Nodes (10): signingKey, NewIssuerKeys(), ecSigningKey(), ed25519SigningKey(), newJWKSIssuer(), padded(), rsaSigningKey(), TestIssuerKeysAcceptsEverySupportedAlgorithm() (+2 more)

### Community 228 - "NewLayout"
Cohesion: 0.04
Nodes (100): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive(), TestCloneConfigurationChecksOutCommit() (+92 more)

### Community 230 - "store.Federated"
Cohesion: 0.18
Nodes (4): fakeStore, Store, CreateFederatedParams, UpdateFederatedParams

### Community 232 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 235 - "net/http.Header"
Cohesion: 0.24
Nodes (5): atomicErrorWriter, atomicErrorDetails(), newAtomicErrorWriter(), writeAtomicFailure(), headerValue()

### Community 236 - "backendconfig.go"
Cohesion: 0.49
Nodes (4): requireTFCHeaders(), writeImporterJSON(), writeImporterPlain(), writeImporterRateLimit()

### Community 241 - "failingRow"
Cohesion: 0.08
Nodes (29): runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIDocumentsMatchTheSchema(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema(), runQuery() (+21 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.07
Nodes (33): Deps, PATService, replay, TeamTokenService, Validator, shutdownTelemetryWith(), startScheduler(), watchLease() (+25 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 253 - "jobstatus.Event"
Cohesion: 0.26
Nodes (4): busEvents, StatusEvents, fakeEvents, Bus

### Community 256 - "SendCommitStatus"
Cohesion: 0.23
Nodes (10): retryableCommitStatus(), SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError() (+2 more)

### Community 258 - "Kubernetes"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 259 - "reliabilityStore"
Cohesion: 0.07
Nodes (6): historyStub, artifactStore, cancelRunStore, historyStub, reliabilityStore, GetHistoryByJobReferenceParams

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 264 - "Dispatcher"
Cohesion: 0.14
Nodes (11): CreateSteps(), DefaultSteps(), ParseCommands(), Seed(), TestParseCommands(), TestSeed(), YamlErrorStep(), commandYAML (+3 more)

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

### Community 275 - "Service"
Cohesion: 0.31
Nodes (5): Service, audiences(), authorized(), claimsMatch(), claimValueMatches()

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
Cohesion: 0.03
Nodes (6): CreatePolicyOverrideParams, CreateRepoWebhookParams, GetArchiveRow, GetHistoryBeforeParams, UpdatePolicySetParameterParams, UpdateRepoWebhookRemoteHookParams

### Community 283 - "fakeStore"
Cohesion: 0.32
Nodes (3): fakeStore, versionQuerier, PinJobResolvedVersionParams

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 287 - "dispatcherWith"
Cohesion: 0.31
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+2 more)

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 291 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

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

### Community 352 - "Refresher"
Cohesion: 0.20
Nodes (11): redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails(), TestRefreshModuleSkipsCollidingVersions() (+3 more)

### Community 361 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 373 - "0045_github_app_token.sql"
Cohesion: 0.83
Nodes (3): github_app_token, index_app_id_installation_id, index_app_id_owner

### Community 383 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.06
Nodes (34): Executor, preparedWorkspace, toolsPaths, applyRefusal(), destroyRefusal(), captureJobs(), captureSteps(), jobAddressArguments() (+26 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 841 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **100 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `.getDoc`, `net/http.Handler`, `store.Module`, `github.com/aminbenmansour/terrakube-go/internal/store.Webhook`, `Link`, `store.Organization`, `log/slog.Logger`, `WriteError`, `go_pkg_context`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05941845764854614 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `NewCipher` to `testing.T`, `go_pkg_context`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `Parse` be split into smaller, more focused modules?**
  _Cohesion score 0.08973172987974098 - nodes in this community are weakly interconnected._
- **Why does `Upgrade` connect `NewCipher` to `Kubernetes`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `Secret encryption at rest — design` be split into smaller, more focused modules?**
  _Cohesion score 0.11174242424242424 - nodes in this community are weakly interconnected._