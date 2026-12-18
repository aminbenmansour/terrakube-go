# Graph Report - terrakube-unknown2  (2026-12-18)

## Corpus Check
- 831 files · ~502,011 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 25 file(s) not represented in the graph (top: .graphql 10, (none) 8, .example 1)

## Summary
- 7861 nodes · 38323 edges · 312 communities (217 shown, 95 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5755 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `cb5ff7f6`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.Request
- ListSpec
- TFE API /remote/tfe/v2/
- Import
- .CreateProvider
- 0001_core.sql
- net/http.ResponseWriter
- stubQuerier
- clilogin/handler_test.go
- newFixture
- Connection
- github.com/99designs/gqlgen/graphql.CollectedField
- context.Context
- Queries
- jobs
- net/http/httptest.ResponseRecorder
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- API
- Flags
- New
- go
- webhook/providers.go
- stubStore
- upstreamCapture
- .handle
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
- netguard_test.go
- stringPtr
- deliver.go
- Load
- vcs/vcs.go
- github.com/aminbenmansour/terrakube-go
- importerStubStore
- testing.T
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- executor-e2e.sh
- releases_test.go
- WriteError
- tfstate.Layout
- package.json
- Contributing Guide
- plan.go
- jobs
- clilogin/handler.go
- .binaryFor
- dex-config.yaml
- github.com/aminbenmansour/terrakube-go/internal/store.Step
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- telemetry.go
- models
- authzRequest
- loadPage
- store.Job
- .Query
- renderChangesTable
- encryptedStore
- github_app_test.go
- organization
- idsFrom
- net/http.Handler
- Upstream Elide entities (GraphQL surface)
- githubApp
- auth.Identity
- hcl.go
- CliAuthSession
- REST contract, captured from upstream
- bitbucket
- pat.py
- resolver
- newTestExecutor
- .Sweep
- newTestService
- loadPage
- Upgrading and version support
- io.Reader
- NewPublicRegistry
- vcsStub
- resolver
- CliAuthSession
- literal.go
- deliver_test.go
- Accepted limits in 1.x
- runTriggerAPI
- IssuerKeys
- Secret encryption at rest — design
- store.Querier
- telemetry_test.go
- StringOrInt
- ui-rest-inventory.sh
- .fetch
- fake-terraform.sh
- process_other.go
- store.PolicyOverride
- NewCipher
- steps
- publish
- ui-smoke.sh
- Metrics
- Schedule
- notificationSendAPI
- Terrakube Compatibility Skill
- capture.sh
- 0008_action.sql
- stubLists
- DispatchEvaluation
- sharedStub
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- release.yml
- PolicyEvaluation
- with
- inspect.go
- github.com/aminbenmansour/terrakube-go/internal/store.Webhook
- Link
- .updateWorkspaceRelationship
- newService
- newStubStore
- branchRestrictionRefusal
- tarGzEntries
- github.com/aminbenmansour/terrakube-go/internal/store.Project
- 0005_graphql_entities.sql
- Security policy
- 0029_provider_module.sql
- vcs
- Repository
- .GetWorkspace
- jobflow_test.go
- Dex
- 0030_policy.sql
- failed
- store.Organization
- newDispatcher
- store.Workspace
- sshAgentStub
- packagePlanArtifacts
- store.TeamToken
- New
- importerHandler
- transientError
- tagStub
- .GetProject
- cron.go
- dispatcherStore
- Module
- Terrakube Go (Project README)
- webhookWriteStub
- PolicySet
- policyStub
- notification_outbox
- address
- Dex
- newImporterTestServer
- .childFields___InputValue
- RSQL filters in SQL — design
- importer_client.go
- Secret key rotation — design
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- Dispatcher
- getJSON
- public_registry_test.go
- 0009_collection.sql
- queue_test.go
- ui_test.go
- Observability
- .scriptEnvironment
- jwkKey
- .CreateRepoWebhookDelivery
- store.WorkspaceRunTrigger
- sharedStub
- vcsTestAPI
- templateTestAPI
- .CreatePolicySetParameter
- .importState
- ecSigningKey
- NewLayout
- federatedStub
- Agent
- Tag
- backendconfig.go
- graphql_test.go
- log/slog.Logger
- workspace_run_trigger
- opabinary_test.go
- webhook
- jobstatus.Event
- vcs/status_test.go
- Kubernetes
- github.com/aminbenmansour/terrakube-go/internal/store.History
- .CreateNotificationTrigger
- provider-acceptance.sh
- Dispatcher
- provider-acceptance
- 0016_cli_auth_session.sql
- 0031_federated.sql
- NewDexValidator
- name
- .Decrypt
- load-test.sh
- with
- steps
- ModuleVersion
- fakeStore
- JSON:API 1.0 Conventions
- content
- Runbook
- dispatcherWith
- branchRestrictionRefusal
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
- store.Workspace
- .UpdateJobOutput
- Refresher
- backup.sh
- restore.sh
- minio
- 0045_github_app_token.sql
- Executor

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

## Communities (312 total, 95 thin omitted)

### Community 0 - "net/http.Request"
Cohesion: 0.05
Nodes (41): isAtomicRequest(), RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), BlockingReason(), configurationVersionResource(), parseWorkspaceQuery(), approvalGateStatus() (+33 more)

### Community 1 - "ListSpec"
Cohesion: 0.16
Nodes (8): exists(), likePattern(), relate(), And, Or, parser, Attr, Kind

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - "Import"
Cohesion: 0.07
Nodes (45): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect() (+37 more)

### Community 4 - ".CreateProvider"
Cohesion: 0.19
Nodes (10): TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch(), connectionFor(), formatApply(), formatPlan(), statusIcon(), strValue(), truncate() (+2 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "net/http.ResponseWriter"
Cohesion: 0.04
Nodes (47): authorization, main(), run(), main(), run(), Task 3: `/access-token/v1` permission endpoints, handler, NewAccessToken() (+39 more)

### Community 7 - "stubQuerier"
Cohesion: 0.05
Nodes (4): policyStatus(), stubStore, ListPolicyEvaluationsByJobRow, stubQuerier

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.07
Nodes (49): DecodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+41 more)

### Community 10 - "Connection"
Cohesion: 0.08
Nodes (31): TestTerrakubeCommandParsing(), globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID() (+23 more)

### Community 12 - "context.Context"
Cohesion: 0.01
Nodes (30): actionStub, importerStubStore, missingOrganizationStub, nestedStub, sshAgentStub, stubQuerier, templateStub, unknownAttrStub (+22 more)

### Community 13 - "Queries"
Cohesion: 0.18
Nodes (15): authorEmail(), parseBitbucket(), parseBitbucketDeliveries(), TestBitbucketMultiChangePushFansOut(), trimDedupe(), azurePayload, azureRepository, azureUser (+7 more)

### Community 14 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.05
Nodes (73): atomicFailureContainer, policyEvalFixture, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory() (+65 more)

### Community 17 - "API"
Cohesion: 0.06
Nodes (30): API, stringOr(), New(), param(), parseList(), unknownCollection(), federatedNotBlank(), federatedRequired() (+22 more)

### Community 18 - "Flags"
Cohesion: 0.28
Nodes (20): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+12 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (73): pageMeta, parseActionFilter(), TestParseActionFilter(), newTestAPI(), TestCreateOrganizationRequiresName(), TestGetOrganizationNotFound(), TestListOrganizationsJSONAPI(), TestMalformedIDIsBadRequest() (+65 more)

### Community 20 - "go"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "webhook/providers.go"
Cohesion: 0.03
Nodes (23): AccessConnection, AccessEdge, JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, NotificationTriggerConnection, NotificationTriggerEdge (+15 more)

### Community 22 - "stubStore"
Cohesion: 0.10
Nodes (3): EvaluationStore, failEvaluationJob(), stubStore

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - ".handle"
Cohesion: 0.07
Nodes (21): waitFor(), Executor, envDuration(), defaultRetryDelay(), isCancelledStatus(), isTerminalStatus(), isTransient(), parseAttempt() (+13 more)

### Community 25 - "logSink"
Cohesion: 0.09
Nodes (19): LogPublisher, logSink, policyResult, policySummary, policyViolation, redactor, environmentMap(), applyPolicyExemptions() (+11 more)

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
Cohesion: 0.10
Nodes (58): agentAttrs, atomicErrorContainer, atomicErrorItem, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest (+50 more)

### Community 31 - "store.Team"
Cohesion: 0.18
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

### Community 45 - "netguard_test.go"
Cohesion: 0.22
Nodes (4): normalizeStateText(), importerBlockedIP(), blockedAddress(), TestBlockedAddressRanges()

### Community 46 - "stringPtr"
Cohesion: 0.18
Nodes (22): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+14 more)

### Community 47 - "deliver.go"
Cohesion: 0.19
Nodes (10): Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly(), channelLabel(), networkCause(), NewDeliverer() (+2 more)

### Community 48 - "Load"
Cohesion: 0.17
Nodes (22): Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envInt64Zero(), envList(), Load() (+14 more)

### Community 49 - "vcs/vcs.go"
Cohesion: 0.11
Nodes (34): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+26 more)

### Community 51 - "importerStubStore"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 52 - "testing.T"
Cohesion: 0.01
Nodes (227): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+219 more)

### Community 53 - "github.com/aminbenmansour/terrakube-go/internal/auth.Identity"
Cohesion: 0.11
Nodes (5): stringPtr(), stringSlice(), fakeStore, Service, Store

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.14
Nodes (23): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+15 more)

### Community 56 - "WriteError"
Cohesion: 0.05
Nodes (60): actionAttrs, atomicOperation, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs (+52 more)

### Community 57 - "tfstate.Layout"
Cohesion: 0.14
Nodes (7): Config, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph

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
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 63 - ".binaryFor"
Cohesion: 0.11
Nodes (23): cliBuild, cliRelease, constraintTerm, assetBuild(), checksum(), compareVersions(), constraintTerms(), download() (+15 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "github.com/aminbenmansour/terrakube-go/internal/store.Step"
Cohesion: 0.06
Nodes (6): fakeStore, Store, captureSteps(), fakeStore, fakeStore, stubStore

### Community 66 - "github.com/vektah/gqlparser/v2/ast.SelectionSet"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 67 - "telemetry.go"
Cohesion: 0.14
Nodes (7): collectorURL(), Extract(), Setup(), SpanID(), TestSetupWithoutEndpointKeepsTheNoopProvider(), carrier, Config

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "authzRequest"
Cohesion: 0.18
Nodes (21): discoveryStub, authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI() (+13 more)

### Community 70 - "loadPage"
Cohesion: 0.16
Nodes (7): collectionSpec, DB, failingDB, listArgs, afterString(), loadPage(), parsePage()

### Community 71 - "store.Job"
Cohesion: 0.04
Nodes (48): recordingLocker, versionCache, versionIndex, statusQuerier, isCancelledStatus(), ClaimsFromContext(), driftSourceJob(), New() (+40 more)

### Community 72 - ".Query"
Cohesion: 0.03
Nodes (20): CountJobsByStatusRow, CreatePolicySetParams, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow (+12 more)

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 75 - "github_app_test.go"
Cohesion: 0.15
Nodes (27): ReactToPullRequestComment(), TestGitHubAppCommentReactionUsesInstallationToken(), TestGitHubCommentReactions(), TestGitLabCommentReactions(), TestProvidersWithoutCommentReactionsDoNothing(), TestUnsupportedCommentReactionIsRefused(), appConnection(), appKey() (+19 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "idsFrom"
Cohesion: 0.03
Nodes (29): ComplexityRoot, DirectiveRoot, NotificationConfigurationResolver, OrganizationResolver, page, ProjectResolver, QueryResolver, Resolver (+21 more)

### Community 78 - "net/http.Handler"
Cohesion: 0.22
Nodes (13): dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership(), TestInstanceOwnerCanRevokeAnyToken() (+5 more)

### Community 79 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "githubApp"
Cohesion: 0.21
Nodes (4): nextLink(), splitGitHubRepository(), githubApp, PullRequestInfo

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (17): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+9 more)

### Community 82 - "hcl.go"
Cohesion: 0.17
Nodes (18): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+10 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "bitbucket"
Cohesion: 0.26
Nodes (4): ownerAndRepo(), bitbucket, Branch, BranchPage

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 88 - "newTestExecutor"
Cohesion: 0.12
Nodes (20): fakeQueue, newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestWorkspaceLockHoldsTheRun(), TestAckDeletesTheJobMessage() (+12 more)

### Community 89 - ".Sweep"
Cohesion: 0.23
Nodes (6): testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), Store, stubStore, Sweeper

### Community 90 - "newTestService"
Cohesion: 0.13
Nodes (22): AuthorizeRequest, fakeStore, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+14 more)

### Community 91 - "loadPage"
Cohesion: 0.38
Nodes (10): buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank(), slackStatusColor() (+2 more)

### Community 92 - "Upgrading and version support"
Cohesion: 0.14
Nodes (12): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+4 more)

### Community 93 - "io.Reader"
Cohesion: 0.04
Nodes (23): cleanupReadCloser, importerStubStorage, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend (+15 more)

### Community 95 - "vcsStub"
Cohesion: 0.14
Nodes (3): CreateRepoWebhookParams, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams

### Community 96 - "resolver"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

### Community 97 - "CliAuthSession"
Cohesion: 0.08
Nodes (13): Service, Store, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+5 more)

### Community 98 - "literal.go"
Cohesion: 0.16
Nodes (15): Literal, TestWriteRunVariablesFileIsSortedPrivateAndReplaced(), writeRunVariablesFile(), Parse(), removeIndentation(), TestParseAcceptsTheHCLForms(), TestParseDecodesEscapes(), TestParseDecodesHeredocs() (+7 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.18
Nodes (18): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+10 more)

### Community 100 - "Accepted limits in 1.x"
Cohesion: 0.25
Nodes (7): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Upgrade

### Community 101 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 102 - "IssuerKeys"
Cohesion: 0.23
Nodes (4): DexValidator, IssuerKeys, contains(), stringSlice()

### Community 103 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 106 - "store.Querier"
Cohesion: 0.02
Nodes (8): createTestProject(), CreateSteps(), MigrateWorkspaceProjectParams, Queries, SetJobApprovalTeamParams, SetJobPlanArtifactsParams, UpdateRepoWebhookDeliveryStatusParams, UpdateWorkspacePolicyComplianceParams

### Community 107 - "telemetry_test.go"
Cohesion: 0.24
Nodes (6): requestLogger(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TraceID()

### Community 108 - "StringOrInt"
Cohesion: 0.10
Nodes (20): Claims, Type, Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI(), TestExtractToken(), WithClaims() (+12 more)

### Community 110 - ".fetch"
Cohesion: 0.27
Nodes (7): importerPort(), sameOrigin(), effectivePort(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 114 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 116 - "NewCipher"
Cohesion: 0.16
Nodes (31): TestBackfillEncryptsPlaintextRows(), NewCipher(), TestCipherEmptyAndPlaintext(), TestCipherKeyring(), TestCipherRejectsBadConfiguration(), TestCipherRejectsWrongColumnAndKey(), TestCipherRoundTrip(), testKey() (+23 more)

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
Cohesion: 0.14
Nodes (3): fakeStats, Metrics, StatsSource

### Community 122 - "notificationSendAPI"
Cohesion: 0.13
Nodes (25): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+17 more)

### Community 123 - "Terrakube Compatibility Skill"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "stubLists"
Cohesion: 0.06
Nodes (12): actionFilter, listQuery, stubLists, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser (+4 more)

### Community 127 - "DispatchEvaluation"
Cohesion: 0.15
Nodes (17): JobQueue, stubJobQueue, EvaluationRequest, fakeQueue, JobQueue, DispatchEvaluation(), AgentJobsStream(), fakeQueue (+9 more)

### Community 128 - "sharedStub"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "release.yml"
Cohesion: 0.25
Nodes (7): name, on, push, release, permissions, tags, types

### Community 139 - "PolicyEvaluation"
Cohesion: 0.31
Nodes (4): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetPolicyEvaluationStatusParams, UpsertPolicyEvaluationParams

### Community 141 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 142 - "inspect.go"
Cohesion: 0.21
Nodes (17): zipNames(), InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge() (+9 more)

### Community 143 - "github.com/aminbenmansour/terrakube-go/internal/store.Webhook"
Cohesion: 0.14
Nodes (6): strPtr(), strValue(), discoveryPage(), vcsConnection(), writeRawJSON(), NormalizeRepository()

### Community 144 - "Link"
Cohesion: 0.06
Nodes (62): notificationConfigurationRelationships, policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource() (+54 more)

### Community 146 - "newService"
Cohesion: 0.29
Nodes (9): dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret(), TestVerifyRejectsAnExpiredToken() (+1 more)

### Community 147 - "newStubStore"
Cohesion: 0.14
Nodes (42): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+34 more)

### Community 149 - "branchRestrictionRefusal"
Cohesion: 0.29
Nodes (8): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), branchRestrictionRefusal(), firstConfiguredBranch(), runSource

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

### Community 157 - ".GetWorkspace"
Cohesion: 0.03
Nodes (12): registryStub, filterVersions(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), emptyRegistryStore(), refreshStore (+4 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.10
Nodes (35): jobDestroys(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse(), ParseCommands(), Seed(), TemplateDestroys() (+27 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "failed"
Cohesion: 0.10
Nodes (17): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), githubHeaders(), isDigits(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint() (+9 more)

### Community 163 - "store.Organization"
Cohesion: 0.23
Nodes (4): providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), stringValue()

### Community 164 - "newDispatcher"
Cohesion: 0.33
Nodes (8): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling()

### Community 166 - "store.Workspace"
Cohesion: 0.06
Nodes (5): jobStub, runTriggerStub, workspaceStub, workspaceWithTags, stubQuerier

### Community 167 - "sshAgentStub"
Cohesion: 0.03
Nodes (4): policyNotifyStore, vcsStub, encryptedStore, fakeQuerier

### Community 168 - "packagePlanArtifacts"
Cohesion: 0.10
Nodes (22): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+14 more)

### Community 169 - "store.TeamToken"
Cohesion: 0.09
Nodes (9): staticVerifier, contains(), New(), stringPtr(), stringSlice(), fakeStore, Service, Store (+1 more)

### Community 171 - "New"
Cohesion: 0.09
Nodes (23): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+15 more)

### Community 172 - "importerHandler"
Cohesion: 0.21
Nodes (12): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromAccess(), FlagsFromProjectAccess(), FlagsFromTeam() (+4 more)

### Community 176 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 180 - "Terrakube Go (Project README)"
Cohesion: 0.16
Nodes (9): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries (+1 more)

### Community 181 - "webhookWriteStub"
Cohesion: 0.12
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 183 - "PolicySet"
Cohesion: 0.16
Nodes (17): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure(), TestMigrateWebhooksV1ToV2RetriesFailedSync() (+9 more)

### Community 184 - "policyStub"
Cohesion: 0.05
Nodes (9): policyStub, emptyPolicyStore(), CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, ListActivePolicyExemptionsParams, UpdatePolicyAttachmentParams, UpdatePolicyExemptionParams (+1 more)

### Community 185 - "notification_outbox"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "Dex"
Cohesion: 0.43
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 190 - "newImporterTestServer"
Cohesion: 0.18
Nodes (23): roundTripFunc, newImporterHandler(), doImporterRequest(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates(), TestImporterForbiddenMessages(), TestImporterImportNoStateAndNoCollections() (+15 more)

### Community 192 - ".childFields___InputValue"
Cohesion: 0.15
Nodes (3): federatedStub, CreateFederatedClaimParams, UpdateFederatedClaimParams

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 195 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 196 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 1.00
Nodes (3): configuredBranch(), runBranchRefusal(), shortRef()

### Community 197 - "Dispatcher"
Cohesion: 0.04
Nodes (31): policyExemptionAttrs, bucket, limiter, NewDispatcher(), strPtr(), decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues() (+23 more)

### Community 198 - "getJSON"
Cohesion: 0.16
Nodes (9): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), getJSON(), azure, azureRepo, Group (+1 more)

### Community 199 - "public_registry_test.go"
Cohesion: 0.52
Nodes (6): registryRequest(), TestPublicRegistryMapsUpstreamOutageToBadGateway(), TestPublicRegistryPassesThroughProviderCalls(), TestPublicRegistryRequiresAuthentication(), TestPublicRegistrySearchModulesPassesThrough(), TestPublicRegistrySearchTransformsProviders()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 203 - "queue_test.go"
Cohesion: 0.52
Nodes (6): TestDeleteRemovesAMessage(), TestDepthCountsStreamEntries(), TestEnqueueJobCarriesTheActiveTrace(), TestEnqueueJobForAnAgentUsesItsStream(), TestHeadStreamReturnsTheOldestEntries(), testQueue()

### Community 204 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 205 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 207 - ".scriptEnvironment"
Cohesion: 0.08
Nodes (30): gitConfig, preparedWorkspace, toolsPaths, TestGitSourceDetection(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch() (+22 more)

### Community 208 - "jwkKey"
Cohesion: 0.40
Nodes (4): decodeJWKPart(), ecCurve(), jwkKey(), rsaPublicKey()

### Community 213 - "vcsTestAPI"
Cohesion: 0.60
Nodes (5): newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 214 - "templateTestAPI"
Cohesion: 0.67
Nodes (4): newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI(), TestTemplateRejectsUnknownAttributes()

### Community 218 - ".CreatePolicySetParameter"
Cohesion: 0.06
Nodes (51): formatOldKeys(), logReport(), main(), run(), Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes (+43 more)

### Community 220 - ".importState"
Cohesion: 0.15
Nodes (12): importerHandler, importerSensitiveVariable, importerWorkspaceRequest, tfcClient, derefString(), importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning() (+4 more)

### Community 222 - "ecSigningKey"
Cohesion: 0.29
Nodes (10): signingKey, NewIssuerKeys(), ecSigningKey(), ed25519SigningKey(), newJWKSIssuer(), padded(), rsaSigningKey(), TestIssuerKeysAcceptsEverySupportedAlgorithm() (+2 more)

### Community 228 - "NewLayout"
Cohesion: 0.03
Nodes (116): main(), run(), main(), run(), busEvents, NewPool(), appliedVersions(), applyMigration() (+108 more)

### Community 230 - "federatedStub"
Cohesion: 0.18
Nodes (3): fakeStore, CreateFederatedParams, UpdateFederatedParams

### Community 232 - "Agent"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 235 - "Tag"
Cohesion: 0.29
Nodes (4): atomicErrorWriter, atomicErrorDetails(), newAtomicErrorWriter(), writeAtomicFailure()

### Community 236 - "backendconfig.go"
Cohesion: 0.49
Nodes (4): requireTFCHeaders(), writeImporterJSON(), writeImporterPlain(), writeImporterRateLimit()

### Community 241 - "graphql_test.go"
Cohesion: 0.07
Nodes (35): Deps, EventSource, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller() (+27 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.07
Nodes (28): AccessTokenStore, Deps, metricsSource, replay, Validator, shutdownTelemetryWith(), startScheduler(), watchLease() (+20 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 245 - "opabinary_test.go"
Cohesion: 0.31
Nodes (3): fakeAccessTokenStore, contains(), contains()

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 253 - "jobstatus.Event"
Cohesion: 0.29
Nodes (3): StatusEvents, fakeEvents, Bus

### Community 256 - "vcs/status_test.go"
Cohesion: 0.22
Nodes (10): retryableCommitStatus(), SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError() (+2 more)

### Community 258 - "Kubernetes"
Cohesion: 0.15
Nodes (12): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+4 more)

### Community 259 - "github.com/aminbenmansour/terrakube-go/internal/store.History"
Cohesion: 0.10
Nodes (5): historyStub, artifactStore, historyStub, reliabilityStore, GetHistoryByJobReferenceParams

### Community 262 - ".CreateNotificationTrigger"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 264 - "Dispatcher"
Cohesion: 0.33
Nodes (9): derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization() (+1 more)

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
Cohesion: 0.12
Nodes (22): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+14 more)

### Community 274 - "name"
Cohesion: 0.19
Nodes (16): steps, runs-on, steps, runs-on, steps, image-scan, integration, secret-scan (+8 more)

### Community 275 - ".Decrypt"
Cohesion: 0.27
Nodes (6): Service, Store, audiences(), authorized(), claimsMatch(), claimValueMatches()

### Community 276 - "load-test.sh"
Cohesion: 0.25
Nodes (5): GQL, LC_ALL, ORG_ID, ORG_NAME, load-test.sh script

### Community 277 - "with"
Cohesion: 0.12
Nodes (17): with, bun-version, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref (+9 more)

### Community 278 - "steps"
Cohesion: 0.18
Nodes (14): steps, SSH_KEY, TERRAKUBE_ACCEPTANCE_BINARY, TERRAKUBE_E2E_UI_DIR, UPSTREAM_SHA, UPSTREAM_TAG, ui-e2e, steps (+6 more)

### Community 279 - "ModuleVersion"
Cohesion: 0.02
Nodes (5): GetArchiveRow, GetHistoryBeforeParams, GetJobByWorkspaceAndTriggerParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams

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

### Community 351 - ".UpdateJobOutput"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 352 - "Refresher"
Cohesion: 0.11
Nodes (22): redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails(), TestRefreshModuleSkipsCollidingVersions() (+14 more)

### Community 361 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 373 - "0045_github_app_token.sql"
Cohesion: 0.83
Nodes (3): github_app_token, index_app_id_installation_id, index_app_id_owner

### Community 383 - "Executor"
Cohesion: 0.08
Nodes (25): cancelRunStore, applyRefusal(), destroyRefusal(), captureJobs(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), TestLogSinkRedactsSecrets() (+17 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 840 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **95 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `API` to `net/http.Request`, `store.Organization`, `net/http.ResponseWriter`, `github.com/aminbenmansour/terrakube-go/internal/store.Webhook`, `Link`, `.updateWorkspaceRelationship`, `log/slog.Logger`, `go_pkg_context`, `WriteError`, `.GetWorkspace`, `NewPublicRegistry`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.Request` be split into smaller, more focused modules?**
  _Cohesion score 0.05127196433254655 - nodes in this community are weakly interconnected._
- **Why does `Queries` connect `store.Querier` to `stubQuerier`, `M4 run logs and artifacts Implementation Plan`, `PolicyEvaluation`, `context.Context`, `New`, `stubStore`, `ModuleVersion`, `fakeStore`, `.GetWorkspace`, `go_pkg_context`, `store.Team`, `branchRestrictionRefusal`, `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `sshAgentStub`, `store.TeamToken`, `tagStub`, `.GetProject`, `dispatcherStore`, `Module`, `Webhook`, `github.com/aminbenmansour/terrakube-go/internal/auth.Identity`, `webhookWriteStub`, `policyStub`, `.childFields___InputValue`, `github.com/aminbenmansour/terrakube-go/internal/store.Step`, `Dispatcher`, `.Query`, `Access`, `importerStubStorage`, `.CreateRepoWebhookDelivery`, `store.WorkspaceRunTrigger`, `CliAuthSession`, `Ssh`, `.CreatePolicySetParameter`, `store.Workspace`, `vcsStub`, `CliAuthSession`, `OrganizationConnection`, `NewLayout`, `federatedStub`, `grantsAPI`, `store.Agent`, `.CreateTemplate`, `log/slog.Logger`, `store.PolicyOverride`, `NewCipher`, `opabinary_test.go`, `ProjectAccess`, `stubLists`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `Import` be split into smaller, more focused modules?**
  _Cohesion score 0.0726764500349406 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `Kubernetes` to `testing.T`, `NewLayout`, `go_pkg_context`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `0001_core.sql` be split into smaller, more focused modules?**
  _Cohesion score 0.1225071225071225 - nodes in this community are weakly interconnected._