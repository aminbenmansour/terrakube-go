# Graph Report - terrakube-go  (2026-12-17)

## Corpus Check
- 819 files · ~481,637 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7573 nodes · 36998 edges · 278 communities (186 shown, 92 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5616 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `0784945a`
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
- stubQuerier
- clilogin/handler.go
- newFixture
- .accept
- logSink
- context.Context
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- jobs
- Cipher
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- getJSON
- Flags
- New
- sqlc Generation Config
- New
- ._Organization
- upstreamCapture
- telemetry.go
- IssuerKeys
- Local Dev Services Script
- Compose Build Configuration
- Compose Environment Settings
- Postgres Compose Service
- api/main.go
- store.Team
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
- .GetProject
- tfe_test.go
- .resolveImportCommands
- Module
- github_app_test.go
- Go Module Definition
- githubApp
- testing.T
- Pat
- executor-e2e.sh
- releases_test.go
- NewPublicRegistry
- fakeQuerier
- package.json
- Contributing Guide
- plan.go
- chart
- .fetch
- grantsAPI
- dex-config.yaml
- ._NotificationConfiguration
- Schedule
- graphql_test.go
- models
- New
- store.Globalvar
- store.Organization
- fakeStore
- inspect.go
- RepoWebhook
- CreateSteps
- organization
- generated.go
- History
- Upstream Elide entities (GraphQL surface)
- Threat model
- auth.Identity
- hcl.go
- CliAuthSession
- REST contract, captured from upstream
- failed
- pat.py
- Secret key rotation — design
- newTestExecutor
- runBranchRefusal
- newTestService
- parseHCLItems
- Kubernetes
- Vc
- executionContext
- opabinary_test.go
- BranchPage
- environment
- .SetCliAuthSessionIdentity
- Accepted limits in 1.0
- runTriggerAPI
- .UpdateJobOutput
- .UpdateStepOutput
- store.Workspace
- Security policy
- store.Querier
- io.Reader
- ResourceIdentifier
- ui-rest-inventory.sh
- missingOrganizationStub
- fake-terraform.sh
- os/exec.Cmd
- writeLiveEvent
- ui_test.go
- steps
- publish
- ui-smoke.sh
- Repository
- failingRow
- notificationSendAPI
- capture.sh
- 0008_action.sql
- fakeStore
- NewShared
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- Cipher
- github.com/99designs/gqlgen/graphql.Marshaler
- with
- ui.go
- .syncWebhook
- store.Address
- newStubStore
- writePermissionDenied
- 0005_graphql_entities.sql
- policyStub
- 0029_provider_module.sql
- vcs
- Connection
- jobflow_test.go
- TemplateConnection
- 0030_policy.sql
- bitbucket
- sync.Mutex
- registryStub
- .GetWorkspace
- artifacts.go
- TeamToken
- transientError
- tagStub
- assertSameDocumentShape
- addDestination
- Metrics
- Threat model
- policy_evaluation
- address
- .QueryRow
- RSQL filters in SQL — design
- Service
- fakeStore
- teamStub
- 0009_collection.sql
- IssuerKeys
- ListSpec
- time.Time
- New
- run
- federatedStub
- github.com/aminbenmansour/terrakube-go/internal/store.Step
- jobs
- net/http.Request
- log/slog.Logger
- workspace_run_trigger
- webhook
- Event
- vcs/status_test.go
- PolicyEvaluation
- .listVCSRepositories
- Import and export
- matchPaths
- provider-acceptance.sh
- Review Focus
- provider-acceptance
- store.PolicyOverride
- Terrakube Compatibility Skill
- 0016_cli_auth_session.sql
- backup.go
- 0031_federated.sql
- newJWKSServer
- steps
- memStorage
- with
- env
- store.PolicyOverride
- content
- Runbook
- dispatcherStore
- schedule
- image
- .CreateNotificationTrigger
- postgres
- 0028_team_token.sql
- fakeStore
- redis
- ListOrganizationRelationshipIDsRow
- .CreateArchive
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
- store.Job
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 410 edges
3. `Queries` - 375 edges
4. `API` - 353 edges
5. `New()` - 212 edges
6. `WriteError()` - 200 edges
7. `stubQuerier` - 198 edges
8. `param()` - 118 edges
9. `ParseFieldsets()` - 111 edges
10. `Executor` - 92 edges

## Surprising Connections (you probably didn't know these)
- `Self-review` --references--> `SortKey`  [INFERRED]
  docs/superpowers/plans/2026-11-25-rsql-sql-filters.md → internal/store/list.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Secret Encryption at Rest Implementation Plan` --references--> `Querier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/store/querier.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (278 total, 92 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (35): registryLimit(), BlockingReason(), configurationVersionResource(), parseWorkspaceQuery(), approvalGateStatus(), failedJobStatus(), parseRunID(), stepStatusTFE() (+27 more)

### Community 1 - "WriteError"
Cohesion: 0.04
Nodes (85): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+77 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - ".Query"
Cohesion: 0.05
Nodes (17): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+9 more)

### Community 4 - "run"
Cohesion: 0.05
Nodes (86): archiveLimits, tarEntry, gitOutput(), initGitRepo(), requireGit(), tarGzEntries(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive() (+78 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "Handler"
Cohesion: 0.08
Nodes (29): Claims, Type, Validator, Deps, handler, Authenticate(), TestIdentityRoundTripsThroughContext(), WithIdentity() (+21 more)

### Community 8 - "clilogin/handler.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.07
Nodes (45): DecodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+37 more)

### Community 10 - ".accept"
Cohesion: 0.07
Nodes (49): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID() (+41 more)

### Community 11 - "logSink"
Cohesion: 0.15
Nodes (15): logSink, policyResult, policySummary, policyViolation, redactor, environmentMap(), TestNilRedactorIsSafe(), applyPolicyExemptions() (+7 more)

### Community 12 - "context.Context"
Cohesion: 0.01
Nodes (30): actionFilter, actionStub, collectionStub, listQuery, nestedStub, stubLists, stubQuerier, Task 3: Handler cutover (+22 more)

### Community 13 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.06
Nodes (14): historyStub, artifactStore, cancelRunStore, historyStub, reliabilityStore, versionCache, versionIndex, contextLock() (+6 more)

### Community 14 - "jobs"
Cohesion: 0.25
Nodes (7): name, on, pull_request, push, permissions, contents, branches

### Community 15 - "Cipher"
Cohesion: 0.07
Nodes (58): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newJobStub(), serveJob(), serveJobWithQueue(), TestApprovalDecisionWakesTheRun(), TestCancelledJobCannotBeMovedOn(), TestJobApprovalIsBlockedByPolicy() (+50 more)

### Community 16 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.06
Nodes (14): strPtr(), DeliveryMetrics, deliveryRecorder, Dispatcher, Store, sweepStore, CreateRepoWebhookDeliveryParams, FailStuckNotificationOutboxParams (+6 more)

### Community 17 - "getJSON"
Cohesion: 0.17
Nodes (8): githubHeaders(), isDigits(), doJSON(), getJSON(), headerValue(), gitlab, Group, RepositoryPage

### Community 18 - "Flags"
Cohesion: 0.06
Nodes (51): fakeAccessTokenStore, Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, contains() (+43 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (72): pageMeta, parseActionFilter(), TestParseActionFilter(), newTestAPI(), TestCreateOrganizationRequiresName(), TestGetOrganizationNotFound(), TestListOrganizationsJSONAPI(), TestMalformedIDIsBadRequest() (+64 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "New"
Cohesion: 0.07
Nodes (29): Config, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, New() (+21 more)

### Community 22 - "._Organization"
Cohesion: 0.10
Nodes (4): NotificationConfigurationConnection, NotificationConfigurationEdge, OrganizationConnection, OrganizationEdge

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "telemetry.go"
Cohesion: 0.09
Nodes (19): requestLogger(), TestDeleteRemovesAMessage(), TestDepthCountsStreamEntries(), TestEnqueueJobCarriesTheActiveTrace(), TestEnqueueJobForAnAgentUsesItsStream(), TestHeadStreamReturnsTheOldestEntries(), testQueue(), collectorURL() (+11 more)

### Community 25 - "IssuerKeys"
Cohesion: 0.17
Nodes (14): signingKey, decodeJWKPart(), ecCurve(), jwkKey(), NewIssuerKeys(), rsaPublicKey(), ecSigningKey(), ed25519SigningKey() (+6 more)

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
Nodes (63): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+55 more)

### Community 31 - "store.Team"
Cohesion: 0.10
Nodes (4): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore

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

### Community 44 - "newRegistryStub"
Cohesion: 0.06
Nodes (45): TestTerminalStatusCleansUpPlanArtifacts(), providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions() (+37 more)

### Community 46 - "tfe_test.go"
Cohesion: 0.05
Nodes (69): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+61 more)

### Community 47 - ".resolveImportCommands"
Cohesion: 0.11
Nodes (17): gitConfig, TestGitSourceDetection(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey() (+9 more)

### Community 48 - "Module"
Cohesion: 0.18
Nodes (17): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure(), TestMigrateWebhooksV1ToV2RetriesFailedSync() (+9 more)

### Community 49 - "github_app_test.go"
Cohesion: 0.19
Nodes (21): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+13 more)

### Community 51 - "githubApp"
Cohesion: 0.12
Nodes (9): nextLink(), splitGitHubRepository(), retryableCommitStatus(), githubOwnerAndRepo(), github, githubApp, provider, PullRequestInfo (+1 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (193): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+185 more)

### Community 53 - "Pat"
Cohesion: 0.10
Nodes (6): stringPtr(), stringSlice(), newFakeStore(), fakeStore, Service, Store

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.20
Nodes (17): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+9 more)

### Community 56 - "NewPublicRegistry"
Cohesion: 0.22
Nodes (13): NewDoc(), TestDocRequiresBearerToken(), NewPublicRegistry(), registryRequest(), TestPublicRegistryMapsUpstreamOutageToBadGateway(), TestPublicRegistryPassesThroughProviderCalls(), TestPublicRegistryRequiresAuthentication(), TestPublicRegistrySearchModulesPassesThrough() (+5 more)

### Community 57 - "fakeQuerier"
Cohesion: 0.03
Nodes (16): globalVarStub, sshAgentStub, vcsStub, policyNotifyStore, vcsStub, newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSJSONAPI() (+8 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "plan.go"
Cohesion: 0.10
Nodes (35): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+27 more)

### Community 61 - "chart"
Cohesion: 0.22
Nodes (8): if, runs-on, jobs, chart, sbom, name, if, runs-on

### Community 62 - ".fetch"
Cohesion: 0.24
Nodes (8): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON()

### Community 63 - "grantsAPI"
Cohesion: 0.11
Nodes (23): cliBuild, cliRelease, constraintTerm, assetBuild(), checksum(), compareVersions(), constraintTerms(), download() (+15 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "Schedule"
Cohesion: 0.18
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 67 - "graphql_test.go"
Cohesion: 0.10
Nodes (25): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIDocumentsMatchTheSchema(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken() (+17 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "New"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 70 - "store.Globalvar"
Cohesion: 0.06
Nodes (16): waitFor(), blockingLogPublisher, captureLogPublisher, fakeQueue, JobQueue, LogPublisher, envDuration(), defaultRetryDelay() (+8 more)

### Community 71 - "store.Organization"
Cohesion: 0.21
Nodes (6): providerWarnings(), NewRegistry(), validRegistryIdentifier(), validRegistryVersion(), organizationPermissions(), organizationResource()

### Community 72 - "fakeStore"
Cohesion: 0.04
Nodes (11): runTriggerStub, templateStub, Dispatcher, fakeStore, Store, newTemplateStub(), TestTemplateJSONAPI(), fakeStore (+3 more)

### Community 73 - "inspect.go"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "RepoWebhook"
Cohesion: 0.16
Nodes (3): CreateRepoWebhookParams, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams

### Community 75 - "CreateSteps"
Cohesion: 0.16
Nodes (3): CreateSteps(), CreateStepParams, GetStepByJobAndNumberParams

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "generated.go"
Cohesion: 0.03
Nodes (39): collectionSpec, ComplexityRoot, DB, DirectiveRoot, failingDB, listArgs, NotificationConfigurationResolver, OrganizationResolver (+31 more)

### Community 79 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 81 - "auth.Identity"
Cohesion: 0.09
Nodes (16): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+8 more)

### Community 82 - "hcl.go"
Cohesion: 0.11
Nodes (29): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+21 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "failed"
Cohesion: 0.20
Nodes (8): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), failed(), azure, azureRepo, Error

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 88 - "newTestExecutor"
Cohesion: 0.08
Nodes (24): Locker, fakeLocker, JobLocker, recordingLocker, newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob() (+16 more)

### Community 89 - "runBranchRefusal"
Cohesion: 1.00
Nodes (3): configuredBranch(), runBranchRefusal(), shortRef()

### Community 90 - "newTestService"
Cohesion: 0.08
Nodes (25): AuthorizeRequest, fakeStore, Store, ChallengeS256(), NewCodeVerifier(), TestConsentPageEscapesAndShowsLimits(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector() (+17 more)

### Community 92 - "Kubernetes"
Cohesion: 0.16
Nodes (10): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+2 more)

### Community 96 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 100 - "Accepted limits in 1.0"
Cohesion: 0.22
Nodes (8): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Security, Upgrade

### Community 101 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 104 - "store.Workspace"
Cohesion: 0.07
Nodes (5): jobStub, workspaceStub, policyStatus(), workspaceWithTags, stubQuerier

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "store.Querier"
Cohesion: 0.02
Nodes (10): replay, createTestProject(), MigrateWorkspaceProjectParams, Querier, Queries, RecordJobPRCommentParams, SetJobApprovalTeamParams, SetJobPlanArtifactsParams (+2 more)

### Community 107 - "io.Reader"
Cohesion: 0.04
Nodes (20): cleanupReadCloser, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend (+12 more)

### Community 108 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 114 - "os/exec.Cmd"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 116 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 117 - "steps"
Cohesion: 0.33
Nodes (9): steps, GH_TOKEN, steps, steps, env, id, name, run (+1 more)

### Community 118 - "publish"
Cohesion: 0.25
Nodes (8): dockerfile, service, publish, include, if, runs-on, strategy, matrix

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 122 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - "fakeStore"
Cohesion: 0.14
Nodes (15): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue (+7 more)

### Community 128 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.40
Nodes (5): on, push, release, tags, types

### Community 139 - "Cipher"
Cohesion: 0.07
Nodes (39): formatOldKeys(), logReport(), Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator (+31 more)

### Community 140 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.03
Nodes (15): AccessConnection, AccessEdge, JobConnection, JobEdge, PageInfo, ProjectAccessConnection, ProjectAccessEdge, ProjectConnection (+7 more)

### Community 141 - "with"
Cohesion: 0.11
Nodes (19): with, build-args, cache, cache-from, cache-to, context, file, go-version-file (+11 more)

### Community 142 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 143 - ".syncWebhook"
Cohesion: 0.08
Nodes (12): atomicOperation, webhookEventAttrs, webhookSyncRef, strPtr(), strValue(), atomicWorkspaceHref(), isAtomicRequest(), vcsConnection() (+4 more)

### Community 147 - "newStubStore"
Cohesion: 0.15
Nodes (41): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+33 more)

### Community 150 - "writePermissionDenied"
Cohesion: 0.06
Nodes (24): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+16 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "policyStub"
Cohesion: 0.03
Nodes (5): policyStub, emptyPolicyStore(), ListActivePolicyExemptionsParams, PolicyAttachment, PolicySetParameter

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "Connection"
Cohesion: 0.12
Nodes (32): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+24 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.10
Nodes (35): jobDestroys(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse(), ParseCommands(), Seed(), TemplateDestroys() (+27 more)

### Community 159 - "TemplateConnection"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "bitbucket"
Cohesion: 0.18
Nodes (9): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), ownerAndRepo(), bitbucket (+1 more)

### Community 164 - "sync.Mutex"
Cohesion: 0.20
Nodes (11): strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace(), TestTickSkipsLockedWorkspaceAndUnparseableCron() (+3 more)

### Community 165 - "registryStub"
Cohesion: 0.02
Nodes (21): registryStub, filterVersions(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), emptyRegistryStore(), isUniqueViolation() (+13 more)

### Community 168 - "artifacts.go"
Cohesion: 0.09
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "TeamToken"
Cohesion: 0.07
Nodes (18): staticVerifier, contains(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService() (+10 more)

### Community 176 - "assertSameDocumentShape"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 178 - "addDestination"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 179 - "Metrics"
Cohesion: 0.10
Nodes (6): Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - ".QueryRow"
Cohesion: 0.02
Nodes (12): seedPolicyJob(), ApproveJobParams, CreateJobParams, FindReusablePlanPRCommentParams, GetArchiveRow, GetJobByWorkspaceAndTriggerParams, OrganizationNameTakenByOtherParams, SetJobOverrideSourceParams (+4 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 195 - "Service"
Cohesion: 0.10
Nodes (12): Exchanger, fakeDex, Service, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode() (+4 more)

### Community 197 - "fakeStore"
Cohesion: 0.06
Nodes (59): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+51 more)

### Community 199 - "teamStub"
Cohesion: 0.33
Nodes (7): permissions, permissions, contents, id-token, packages, permissions, permissions

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 204 - "IssuerKeys"
Cohesion: 0.12
Nodes (9): DexValidator, IssuerKeys, Dex, contains(), stringSlice(), executable(), normalizeArch(), normalizeOS() (+1 more)

### Community 215 - "ListSpec"
Cohesion: 0.15
Nodes (8): exists(), likePattern(), relate(), And, Or, parser, Attr, Kind

### Community 219 - "time.Time"
Cohesion: 0.11
Nodes (16): policyExemptionAttrs, bucket, limiter, strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows() (+8 more)

### Community 226 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 228 - "run"
Cohesion: 0.03
Nodes (127): main(), run(), shutdownTelemetryWith(), connect(), main(), run(), main(), run() (+119 more)

### Community 230 - "federatedStub"
Cohesion: 0.07
Nodes (12): federatedStub, fakeStore, Service, Store, audiences(), authorized(), claimsMatch(), claimValueMatches() (+4 more)

### Community 231 - "github.com/aminbenmansour/terrakube-go/internal/store.Step"
Cohesion: 0.05
Nodes (36): Executor, preparedWorkspace, toolsPaths, applyRefusal(), destroyRefusal(), captureJobs(), captureSteps(), jobAddressArguments() (+28 more)

### Community 237 - "jobs"
Cohesion: 0.33
Nodes (6): runs-on, jobs, image-scan, ui-e2e, runs-on, timeout-minutes

### Community 241 - "net/http.Request"
Cohesion: 0.07
Nodes (9): API, New(), param(), parseList(), unknownCollection(), writeInUseConflict(), ParseFieldsets(), WriteCollection() (+1 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.08
Nodes (27): AccessTokenStore, Deps, metricsSource, startScheduler(), watchLease(), Deps, Resolve(), connectionFor() (+19 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 253 - "Event"
Cohesion: 0.26
Nodes (5): busEvents, StatusEvents, fakeEvents, Bus, Event

### Community 256 - "vcs/status_test.go"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 257 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 258 - ".listVCSRepositories"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 260 - "Import and export"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 261 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 264 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 4: Docs and graph

### Community 265 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 267 - "Terrakube Compatibility Skill"
Cohesion: 0.21
Nodes (12): NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+4 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "backup.go"
Cohesion: 0.06
Nodes (41): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+33 more)

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.12
Nodes (23): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+15 more)

### Community 274 - "steps"
Cohesion: 0.23
Nodes (16): steps, steps, steps, secret-scan, test, steps, runs-on, steps (+8 more)

### Community 276 - "memStorage"
Cohesion: 0.25
Nodes (5): GQL, LC_ALL, ORG_ID, ORG_NAME, load-test.sh script

### Community 277 - "with"
Cohesion: 0.12
Nodes (16): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+8 more)

### Community 278 - "env"
Cohesion: 0.40
Nodes (5): TERRAKUBE_ACCEPTANCE_BINARY, TERRAKUBE_E2E_UI_DIR, UPSTREAM_SHA, UPSTREAM_TAG, env

### Community 282 - "store.PolicyOverride"
Cohesion: 0.38
Nodes (7): bashToolsPath(), groovyClasspath(), sourceDirectories(), sourceFiles(), TestBashToolsPathAddsScriptsAndToolsTree(), TestGroovyClasspathAddsEverySourceDirectory(), uniqueStrings()

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 287 - "dispatcherStore"
Cohesion: 0.31
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+2 more)

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 292 - ".CreateNotificationTrigger"
Cohesion: 0.06
Nodes (63): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), Dial(), stubResolver(), TestDialPinsTheResolvedAddress() (+55 more)

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 295 - "fakeStore"
Cohesion: 0.32
Nodes (3): fakeStore, versionQuerier, PinJobResolvedVersionParams

### Community 296 - "redis"
Cohesion: 0.16
Nodes (14): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, runs-on, services, env, runs-on, services (+6 more)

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

### Community 348 - "store.Job"
Cohesion: 0.05
Nodes (40): statusQuerier, isCancelledStatus(), ClaimsFromContext(), driftSourceJob(), applyJobVariables(), jobVariableArguments(), jobWithVariables(), TestApplyJobVariablesAsArgumentsLeavesTheEnvAlone() (+32 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 829 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **92 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `net/http.Request` to `net/http.ResponseWriter`, `WriteError`, `fakeStore`, `registryStub`, `store.Organization`, `.syncWebhook`, `log/slog.Logger`, `writePermissionDenied`, `Vc`, `api/main.go`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05135483870967742 - nodes in this community are weakly interconnected._
- **Why does `Querier` connect `store.Querier` to `PolicyEvaluation`, `.Query`, `run`, `Handler`, `store.PolicyOverride`, `Cipher`, `context.Context`, `github.com/aminbenmansour/terrakube-go/internal/store.Job`, `Terrakube Compatibility Skill`, `store.Address`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `New`, `New`, `writePermissionDenied`, `policyStub`, `.CreateNotificationTrigger`, `api/main.go`, `store.Team`, `TemplateConnection`, `.CreateNotificationTrigger`, `registryStub`, `.GetWorkspace`, `fakeStore`, `TeamToken`, `ListOrganizationRelationshipIDsRow`, `.CreateArchive`, `newRegistryStub`, `.GetProject`, `tagStub`, `tfe_test.go`, `testing.T`, `Pat`, `fakeQuerier`, `.QueryRow`, `Schedule`, `fakeStore`, `RepoWebhook`, `CreateSteps`, `History`, `CliAuthSession`, `Access`, `newTestExecutor`, `newTestService`, `store.Job`, `store.Variable`, `Access`, `NotificationConfiguration`, `run`, `Webhook`, `federatedStub`, `github.com/aminbenmansour/terrakube-go/internal/store.Step`, `store.Workspace`, `.SetCliAuthSessionIdentity`, `.CreateTemplate`, `.UpdateJobOutput`, `.UpdateStepOutput`, `log/slog.Logger`, `.CreateContent`, `notificationSendAPI`, `store.WorkspaceRunTrigger`, `fakeStore`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.043930089749645726 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `run` to `testing.T`, `api/main.go`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `.Query` be split into smaller, more focused modules?**
  _Cohesion score 0.053061224489795916 - nodes in this community are weakly interconnected._