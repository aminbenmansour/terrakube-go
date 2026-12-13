# Graph Report - terrakube-go  (2026-12-13)

## Corpus Check
- 821 files · ~466,200 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7603 nodes · 36903 edges · 358 communities (219 shown, 139 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5618 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `23432a0c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- ResourceIdentifier
- run
- 0001_core.sql
- net/http.ResponseWriter
- NewContext
- clilogin/handler.go
- newFixture
- store.WebhookEvent
- store.Federated
- stubQuerier
- reliabilityStore
- jobs
- Cipher
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- Flags
- New
- sqlc Generation Config
- New
- notificationSendAPI
- upstreamCapture
- authzRequest
- newFakeProvider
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
- time.Time
- tfe_test.go
- writePermissionDenied
- Module
- Go Module Definition
- failed
- testing.T
- Pat
- executor-e2e.sh
- releases_test.go
- ParseRSQL
- fakeQuerier
- package.json
- Contributing Guide
- chart
- .fetch
- grantsAPI
- dex-config.yaml
- Dispatcher
- ._Organization
- New
- models
- New
- store.Globalvar
- fakeStore
- inspect.go
- .CreateProject
- organization
- graphql/collections.go
- Upstream Elide entities (GraphQL surface)
- Item
- auth.Identity
- hcl_test.go
- store.SortKey
- REST contract, captured from upstream
- azure
- pat.py
- store.PolicySet
- newTestExecutor
- store.History
- newTestService
- plan.go
- Kubernetes
- Service
- nestedStub
- executionContext
- store.Access
- environment
- Accepted limits in 1.0
- store.Template
- .headers
- store.Job
- Security policy
- Querier
- context.Context
- ._NotificationConfiguration
- ui-rest-inventory.sh
- plan.go
- fake-terraform.sh
- process_other.go
- runTriggerAPI
- inspect_test.go
- steps
- publish
- ui-smoke.sh
- store.PolicyOverride
- .streamStepLog
- notificationSendAPI
- policyNotifyStore
- capture.sh
- 0008_action.sql
- .CreateWebhookEvent
- fakeStore
- NewShared
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- ._NotificationConfiguration
- fakeQuerier
- with
- rsql/rsql.go
- .atomicWebhook
- store.Address
- newStubStore
- tagStub
- writePermissionDenied
- stubStore
- 0005_graphql_entities.sql
- 0029_provider_module.sql
- vcs
- ProjectAccessConnection
- Event
- jobflow_test.go
- TemplateConnection
- 0030_policy.sql
- getJSON
- store.PolicyOverride
- sync.Mutex
- ListSpec
- registryStub
- loadPage
- artifacts.go
- TeamToken
- parseContextPatch
- transientError
- policyStub
- assertSameDocumentShape
- addDestination
- Metrics
- Threat model
- webhook/providers.go
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- policy_evaluation
- address
- .CreateProject
- logSink
- CreateSteps
- .Verify
- RSQL filters in SQL — design
- matchPaths
- CliAuthSession
- PolicySetParameter
- fakeStore
- tarGzEntries
- teamStub
- 0009_collection.sql
- failingRow
- resolver
- fakeBackend
- telemetry_test.go
- net/http.Handler
- Ssh
- ProjectAccess
- Resolver
- deliver_test.go
- Secret encryption at rest — design
- ListSpec
- Secret key rotation — design
- policyStub
- Dispatcher
- Cipher
- latestVersion
- IssuerKeys
- New
- Agent
- NewCipher
- PolicyExemption
- federatedStub
- github.com/aminbenmansour/terrakube-go/internal/store.Step
- missingOrganizationStub
- opabinary_test.go
- grantsAPI
- failed
- ecSigningKey
- jobs
- newService
- sshAgentStub
- Permissions
- net/http.Request
- log/slog.Logger
- workspace_run_trigger
- PolicyEvaluation
- branchRestrictionRefusal
- parser
- webhook
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- store.History
- Event
- Locker
- .ListOrganizationIDsByGroupNames
- vcs/status_test.go
- Review Focus
- .listVCSRepositories
- Threat model
- Import and export
- fakeStore
- provider-acceptance.sh
- Review Focus
- provider-acceptance
- sharedStub
- Terrakube Compatibility Skill
- 0016_cli_auth_session.sql
- backup.go
- 0031_federated.sql
- newJWKSServer
- steps
- memStorage
- with
- env
- .CreateRepoWebhookDelivery
- .CreateArchive
- bashToolsPath
- CliAuthSession
- dispatcherStore
- content
- Runbook
- dispatcherWith
- ParsePage
- schedule
- image
- .RecordJobPRComment
- .Deliver
- postgres
- 0028_team_token.sql
- RunTriggerEvent
- redis
- jwkKey
- 0015_pat.sql
- .UpdateHistoryOutput
- api
- ingress
- Chart.yaml
- values.yaml
- storage
- redis
- env
- listQuery
- minio
- .UpdateRepoWebhookDeliveryStatus
- executor
- postgres
- registry
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- .TrackNotificationDelivery
- .node
- .ListMigratedWebhooksNeedingRetry
- Handler
- .Ping
- authorized
- runBranchRefusal
- failingRow
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 401 edges
3. `Queries` - 374 edges
4. `API` - 352 edges
5. `New()` - 212 edges
6. `WriteError()` - 200 edges
7. `stubQuerier` - 198 edges
8. `param()` - 118 edges
9. `ParseFieldsets()` - 111 edges
10. `WriteResource()` - 88 edges

## Surprising Connections (you probably didn't know these)
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Secret Encryption at Rest Implementation Plan` --references--> `Querier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/store/querier.go
- `Task 3: Transparent store decorator` --references--> `Querier`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/store/querier.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (358 total, 139 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (44): RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), Write(), WriteResource(), BlockingReason(), configurationVersionResource(), parseWorkspaceQuery() (+36 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (79): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+71 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - "ResourceIdentifier"
Cohesion: 0.05
Nodes (17): CountJobsByStatusRow, DBTX, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow (+9 more)

### Community 4 - "run"
Cohesion: 0.05
Nodes (67): Config, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, gitOutput() (+59 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "net/http.ResponseWriter"
Cohesion: 0.09
Nodes (14): writePlainJSON(), registryLimit(), discoveryPage(), writeRawJSON(), workspaceUpdateParams(), RelationshipIdentifier(), isExternalUser(), matchesMD5() (+6 more)

### Community 8 - "clilogin/handler.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "store.WebhookEvent"
Cohesion: 0.09
Nodes (41): TestAzurePullRequestRead(), DiffFiles(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff(), PostPullRequestComment(), PullRequest(), UpdatePullRequestComment() (+33 more)

### Community 11 - "store.Federated"
Cohesion: 0.18
Nodes (3): fakeStore, CreateFederatedParams, UpdateFederatedParams

### Community 12 - "stubQuerier"
Cohesion: 0.03
Nodes (4): stubQuerier, flowInputs(), SpanID(), NotificationTrigger

### Community 13 - "reliabilityStore"
Cohesion: 0.07
Nodes (7): cancelRunStore, reliabilityStore, isCancelledStatus(), contextLock(), mutableQuerier, terminalRaceQuerier, commentServer

### Community 14 - "jobs"
Cohesion: 0.25
Nodes (7): name, on, pull_request, push, permissions, contents, branches

### Community 15 - "Cipher"
Cohesion: 0.06
Nodes (67): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+59 more)

### Community 16 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.31
Nodes (3): strPtr(), Dispatcher, NotificationOutbox

### Community 18 - "Flags"
Cohesion: 0.28
Nodes (20): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+12 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (79): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+71 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "New"
Cohesion: 0.14
Nodes (21): New(), New(), streamKey(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope() (+13 more)

### Community 22 - "notificationSendAPI"
Cohesion: 0.06
Nodes (3): collectionStub, Collection, Reference

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "authzRequest"
Cohesion: 0.14
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "newFakeProvider"
Cohesion: 0.14
Nodes (33): TestAzureDiscovery(), TestBitbucketCloudDiscovery(), TestBitbucketRequiresToken(), TestBitbucketServerDiscovery(), appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation() (+25 more)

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
Nodes (62): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+54 more)

### Community 31 - "store.Team"
Cohesion: 0.11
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
Cohesion: 0.08
Nodes (37): TestTerminalStatusCleansUpPlanArtifacts(), providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions() (+29 more)

### Community 45 - "time.Time"
Cohesion: 0.12
Nodes (20): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+12 more)

### Community 46 - "tfe_test.go"
Cohesion: 0.05
Nodes (71): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+63 more)

### Community 47 - "writePermissionDenied"
Cohesion: 0.08
Nodes (24): gitConfig, TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey() (+16 more)

### Community 48 - "Module"
Cohesion: 0.18
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 51 - "failed"
Cohesion: 0.10
Nodes (13): nextLink(), splitGitHubRepository(), isDigits(), retryableCommitStatus(), doJSON(), failed(), githubOwnerAndRepo(), github (+5 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (179): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+171 more)

### Community 53 - "Pat"
Cohesion: 0.15
Nodes (7): stringSlice(), newFakeStore(), fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.36
Nodes (11): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+3 more)

### Community 56 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 61 - "chart"
Cohesion: 0.22
Nodes (8): if, runs-on, jobs, chart, sbom, name, if, runs-on

### Community 62 - ".fetch"
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 63 - "grantsAPI"
Cohesion: 0.10
Nodes (25): cliBuild, cliRelease, constraintTerm, versionCache, versionIndex, assetBuild(), checksum(), compareVersions() (+17 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "Dispatcher"
Cohesion: 0.43
Nodes (4): testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), Sweeper

### Community 66 - "._Organization"
Cohesion: 0.04
Nodes (16): AccessConnection, AccessEdge, JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, NotificationTriggerConnection, NotificationTriggerEdge (+8 more)

### Community 67 - "New"
Cohesion: 0.09
Nodes (27): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIDocumentsMatchTheSchema(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken() (+19 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "New"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 70 - "store.Globalvar"
Cohesion: 0.07
Nodes (9): captureLogPublisher, fakeQueue, JobQueue, envDuration(), TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces() (+1 more)

### Community 72 - "fakeStore"
Cohesion: 0.06
Nodes (7): Dispatcher, fakeStore, Store, fakeStore, fakeStore, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 73 - "inspect.go"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "graphql/collections.go"
Cohesion: 0.17
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 79 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 81 - "auth.Identity"
Cohesion: 0.07
Nodes (19): Deps, groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService (+11 more)

### Community 82 - "hcl_test.go"
Cohesion: 0.07
Nodes (52): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack(), buildTeams() (+44 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "azure"
Cohesion: 0.22
Nodes (7): azureBranch(), azureEventTypes(), parseAzureSource(), bitbucketEvents(), azure, azureRepo, WebhookSpec

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "store.PolicySet"
Cohesion: 0.16
Nodes (21): Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envInt64Zero(), envList(), Load() (+13 more)

### Community 88 - "newTestExecutor"
Cohesion: 0.13
Nodes (18): newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown() (+10 more)

### Community 89 - "store.History"
Cohesion: 0.09
Nodes (7): artifactStore, historyStub, CreateHistoryParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, UpdateJobOutputParams, UpdateStepOutputParams

### Community 90 - "newTestService"
Cohesion: 0.14
Nodes (22): AuthorizeRequest, TokenIssuer, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+14 more)

### Community 91 - "plan.go"
Cohesion: 0.10
Nodes (36): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+28 more)

### Community 92 - "Kubernetes"
Cohesion: 0.16
Nodes (10): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+2 more)

### Community 93 - "Service"
Cohesion: 0.16
Nodes (9): Service, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value(), randomToken(), sanitizeName() (+1 more)

### Community 94 - "nestedStub"
Cohesion: 0.18
Nodes (3): nestedStub, relationshipRows(), ListOrganizationRelationshipIDsRow

### Community 96 - "store.Access"
Cohesion: 0.31
Nodes (3): fakeAccessTokenStore, contains(), contains()

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 100 - "Accepted limits in 1.0"
Cohesion: 0.22
Nodes (8): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Security, Upgrade

### Community 101 - "store.Template"
Cohesion: 0.06
Nodes (28): runTriggerStub, scheduleStub, templateStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit() (+20 more)

### Community 102 - ".headers"
Cohesion: 0.05
Nodes (7): CreateJobParams, FindReusablePlanPRCommentParams, GetJobByWorkspaceAndTriggerParams, OrganizationNameTakenByOtherParams, SetJobOverrideSourceParams, SetJobPRDetailsParams, UpdateJobPlanChangesParams

### Community 104 - "store.Job"
Cohesion: 0.04
Nodes (22): AccessTokenStore, jobStub, workspaceStub, statusQuerier, isCancelledStatus(), driftSourceJob(), applyJobVariables(), jobVariableArguments() (+14 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "Querier"
Cohesion: 0.02
Nodes (6): replay, MigrateWorkspaceProjectParams, Querier, Queries, SetJobApprovalTeamParams, SetJobPlanArtifactsParams

### Community 107 - "context.Context"
Cohesion: 0.06
Nodes (19): cleanupReadCloser, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend (+11 more)

### Community 114 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 115 - "runTriggerAPI"
Cohesion: 0.21
Nodes (14): decodeSecret(), New(), dexUser(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 116 - "inspect_test.go"
Cohesion: 0.26
Nodes (13): zipNames(), InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge() (+5 more)

### Community 117 - "steps"
Cohesion: 0.33
Nodes (9): steps, GH_TOKEN, steps, steps, env, id, name, run (+1 more)

### Community 118 - "publish"
Cohesion: 0.25
Nodes (8): dockerfile, service, publish, include, if, runs-on, strategy, matrix

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "store.PolicyOverride"
Cohesion: 0.11
Nodes (14): azureRepositoryName(), TestParseAzureSource(), baseURL(), optional(), providerError(), providerMessage(), bitbucketCloudRepo, bitbucketServerRepo (+6 more)

### Community 121 - ".streamStepLog"
Cohesion: 0.13
Nodes (3): ProjectAccessConnection, ProjectAccessEdge, ProjectEdge

### Community 122 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 127 - "fakeStore"
Cohesion: 0.17
Nodes (14): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue (+6 more)

### Community 128 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.40
Nodes (5): on, push, release, tags, types

### Community 139 - "._NotificationConfiguration"
Cohesion: 0.19
Nodes (12): likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField() (+4 more)

### Community 141 - "with"
Cohesion: 0.11
Nodes (19): with, build-args, cache, cache-from, cache-to, context, file, go-version-file (+11 more)

### Community 142 - "rsql/rsql.go"
Cohesion: 0.07
Nodes (34): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+26 more)

### Community 143 - ".atomicWebhook"
Cohesion: 0.09
Nodes (10): atomicOperation, webhookEventAttrs, webhookSyncRef, strPtr(), atomicWorkspaceHref(), isAtomicRequest(), vcsConnection(), isWebhookAtomicHref() (+2 more)

### Community 147 - "newStubStore"
Cohesion: 0.16
Nodes (40): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+32 more)

### Community 150 - "writePermissionDenied"
Cohesion: 0.09
Nodes (12): authorization, writeAccessTokenJSON(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail(), writePermissionDenied(), findTriggerPath(), formatTriggerPath() (+4 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "ProjectAccessConnection"
Cohesion: 0.12
Nodes (16): newAzure(), newBitbucket(), newGitHubApp(), parseGitHubAppKey(), Permission(), TestBitbucketRepositoryPermissionReadsOnlyTheAuthor(), TestBitbucketRepositoryPermissionRefusesAnUnfilteredPage(), TestGitHubRepositoryPermission() (+8 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.10
Nodes (35): jobDestroys(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse(), ParseCommands(), Seed(), TemplateDestroys() (+27 more)

### Community 159 - "TemplateConnection"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "getJSON"
Cohesion: 0.15
Nodes (9): diffPaths(), TestBitbucketDiffPaths(), githubHeaders(), getJSON(), ownerAndRepo(), headerValue(), bitbucket, Group (+1 more)

### Community 163 - "store.PolicyOverride"
Cohesion: 0.11
Nodes (22): collectionSpec, listArgs, page, accessEdges(), afterString(), column(), jobEdges(), notificationConfigurationEdges() (+14 more)

### Community 164 - "sync.Mutex"
Cohesion: 0.18
Nodes (13): NewDispatcher(), strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace() (+5 more)

### Community 165 - "ListSpec"
Cohesion: 0.11
Nodes (6): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, CreateModuleVersionParams

### Community 166 - "registryStub"
Cohesion: 0.10
Nodes (3): registryStub, filterVersions(), emptyRegistryStore()

### Community 167 - "loadPage"
Cohesion: 0.24
Nodes (3): DB, failingDB, loadPage()

### Community 168 - "artifacts.go"
Cohesion: 0.09
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "TeamToken"
Cohesion: 0.12
Nodes (11): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken (+3 more)

### Community 174 - "policyStub"
Cohesion: 0.09
Nodes (4): policyStub, emptyPolicyStore(), derefString(), policyLibDir()

### Community 176 - "assertSameDocumentShape"
Cohesion: 0.24
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 178 - "addDestination"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 179 - "Metrics"
Cohesion: 0.12
Nodes (6): metricsSource, Deps, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 183 - "webhook/providers.go"
Cohesion: 0.23
Nodes (11): azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef, githubCommit (+3 more)

### Community 184 - "github.com/aminbenmansour/terrakube-go/internal/store.Organization"
Cohesion: 0.08
Nodes (3): vcsStub, demoOrganizations(), UpdateRepoWebhookVCSParams

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - ".CreateProject"
Cohesion: 0.12
Nodes (3): ComplexityRoot, ProjectConnection, WorkspaceConnection

### Community 190 - "logSink"
Cohesion: 0.10
Nodes (23): LogPublisher, logSink, policyResult, policySummary, policyViolation, redactor, environmentMap(), TestLogSinkSplitsLinesAndKeepsTail() (+15 more)

### Community 191 - "CreateSteps"
Cohesion: 0.16
Nodes (4): CreateSteps(), CreateStepParams, GetStepByJobAndNumberParams, UpdateStepStatusParams

### Community 192 - ".Verify"
Cohesion: 0.15
Nodes (6): DexValidator, Dex, Exchanger, fakeDex, contains(), stringSlice()

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 195 - "CliAuthSession"
Cohesion: 0.10
Nodes (6): fakeStore, Store, CliAuthSession, CreateCliAuthSessionParams, IssueCliAuthCodeParams, SetCliAuthSessionIdentityParams

### Community 197 - "fakeStore"
Cohesion: 0.08
Nodes (51): policySetChildren, actionResource(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource(), globalVarResource() (+43 more)

### Community 198 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 199 - "teamStub"
Cohesion: 0.33
Nodes (7): permissions, permissions, contents, id-token, packages, permissions, permissions

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "failingRow"
Cohesion: 0.31
Nodes (11): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromAccess(), FlagsFromProjectAccess(), FlagsFromTeam() (+3 more)

### Community 204 - "resolver"
Cohesion: 0.22
Nodes (7): executable(), normalizeArch(), normalizeOS(), Resolve(), Handler(), resolver, Deps

### Community 206 - "telemetry_test.go"
Cohesion: 0.09
Nodes (13): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), requestLogger(), Extract(), Inject(), exportedSpans() (+5 more)

### Community 207 - "net/http.Handler"
Cohesion: 0.05
Nodes (48): Claims, Type, main(), run(), Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken() (+40 more)

### Community 211 - "ProjectAccess"
Cohesion: 0.10
Nodes (6): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), ProjectAccess

### Community 212 - "Resolver"
Cohesion: 0.10
Nodes (9): ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule(), streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace() (+1 more)

### Community 213 - "deliver_test.go"
Cohesion: 0.11
Nodes (25): Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly(), deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects() (+17 more)

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 215 - "ListSpec"
Cohesion: 0.25
Nodes (8): exists(), likePattern(), relate(), Compare, Op, Attr, Kind, ListSpec

### Community 217 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 219 - "Dispatcher"
Cohesion: 0.32
Nodes (3): backoff(), TestBackoffGrowsAndCaps(), Dispatcher

### Community 220 - "Cipher"
Cohesion: 0.08
Nodes (38): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+30 more)

### Community 223 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 225 - "IssuerKeys"
Cohesion: 0.31
Nodes (4): IssuerKeys, Service, Store, audiences()

### Community 226 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 228 - "NewCipher"
Cohesion: 0.05
Nodes (86): Archive, ExportOptions, connect(), runExport(), writeArchive(), main(), run(), main() (+78 more)

### Community 230 - "federatedStub"
Cohesion: 0.14
Nodes (3): federatedStub, CreateFederatedClaimParams, UpdateFederatedClaimParams

### Community 231 - "github.com/aminbenmansour/terrakube-go/internal/store.Step"
Cohesion: 0.07
Nodes (28): Executor, preparedWorkspace, toolsPaths, applyRefusal(), destroyRefusal(), captureJobs(), captureSteps(), jobAddressArguments() (+20 more)

### Community 233 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 234 - "grantsAPI"
Cohesion: 0.29
Nodes (11): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName() (+3 more)

### Community 236 - "ecSigningKey"
Cohesion: 0.31
Nodes (9): signingKey, NewIssuerKeys(), ecSigningKey(), ed25519SigningKey(), newJWKSIssuer(), padded(), rsaSigningKey(), TestIssuerKeysAcceptsEverySupportedAlgorithm() (+1 more)

### Community 237 - "jobs"
Cohesion: 0.33
Nodes (6): runs-on, jobs, image-scan, ui-e2e, runs-on, timeout-minutes

### Community 238 - "newService"
Cohesion: 0.29
Nodes (9): dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret(), TestVerifyRejectsAnExpiredToken() (+1 more)

### Community 240 - "Permissions"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 241 - "net/http.Request"
Cohesion: 0.06
Nodes (12): API, New(), param(), parseInclude(), parseList(), unknownCollection(), withAuthorization(), projectAccessResource() (+4 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.11
Nodes (19): Validator, shutdownTelemetryWith(), startScheduler(), waitFor(), Deps, connectionFor(), jobURL(), New() (+11 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 245 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 246 - "branchRestrictionRefusal"
Cohesion: 0.29
Nodes (8): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestMatchesConfiguredBranch(), TestPullRequestBranchAllowed(), branchRestrictionRefusal(), firstConfiguredBranch(), runSource

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.16
Nodes (3): Store, sweepStore, WebhookDelivery

### Community 253 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 254 - "Locker"
Cohesion: 0.32
Nodes (3): Locker, fakeLocker, JobLocker

### Community 256 - "vcs/status_test.go"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 257 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 258 - ".listVCSRepositories"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 259 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 260 - "Import and export"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 261 - "fakeStore"
Cohesion: 0.32
Nodes (3): fakeStore, versionQuerier, PinJobResolvedVersionParams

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
Cohesion: 0.19
Nodes (13): isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+5 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "backup.go"
Cohesion: 0.08
Nodes (24): nestedDocument, ImportOptions, Report, TableReport, tableSpec, logReport(), main(), readArchive() (+16 more)

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.12
Nodes (22): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+14 more)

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

### Community 282 - "bashToolsPath"
Cohesion: 0.38
Nodes (7): bashToolsPath(), groovyClasspath(), sourceDirectories(), sourceFiles(), TestBashToolsPathAddsScriptsAndToolsTree(), TestGroovyClasspathAddsEverySourceDirectory(), uniqueStrings()

### Community 284 - "dispatcherStore"
Cohesion: 0.16
Nodes (3): dispatcherStore, FailStuckNotificationOutboxParams, RecordNotificationOutboxParams

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 287 - "dispatcherWith"
Cohesion: 0.31
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+2 more)

### Community 288 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 292 - ".Deliver"
Cohesion: 0.29
Nodes (6): channelLabel(), networkCause(), parseRetryAfter(), NewDispatcher(), Configuration, Deliverer

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 296 - "redis"
Cohesion: 0.16
Nodes (14): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, runs-on, services, env, runs-on, services (+6 more)

### Community 299 - "jwkKey"
Cohesion: 0.40
Nodes (4): decodeJWKPart(), ecCurve(), jwkKey(), rsaPublicKey()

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

### Community 348 - "Handler"
Cohesion: 0.07
Nodes (30): ContextLockKey(), RunTriggerLockKey(), TestContextLockKeyDoesNotCollideWithTheJobKey(), applyStepStatus(), applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue() (+22 more)

### Community 350 - "authorized"
Cohesion: 0.67
Nodes (3): authorized(), claimsMatch(), claimValueMatches()

### Community 353 - "runBranchRefusal"
Cohesion: 1.00
Nodes (3): configuredBranch(), runBranchRefusal(), shortRef()

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 832 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **139 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `ResourceIdentifier`, `run`, `NewContext`, `store.Federated`, `stubQuerier`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `New`, `New`, `notificationSendAPI`, `authzRequest`, `api/main.go`, `store.Team`, `newRegistryStub`, `tfe_test.go`, `models_gen.go`, `testing.T`, `Pat`, `fakeQuerier`, `newExecutionContext`, `jwks_test.go`, `fakeStore`, `.CreateProject`, `Item`, `store.SortKey`, `store.History`, `nestedStub`, `.CreateProviderVersion`, `store.Template`, `.headers`, `github.com/aminbenmansour/terrakube-go/internal/auth.Identity`, `store.Job`, `notificationSendAPI`, `policyNotifyStore`, `fakeQuerier`, `store.Address`, `tagStub`, `.WorkspaceNameTaken`, `TemplateConnection`, `ListSpec`, `registryStub`, `TeamToken`, `Module`, `parseContextPatch`, `query.go`, `policyStub`, `.ApproveJob`, `Metrics`, `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `CreateSteps`, `CliAuthSession`, `PolicySetParameter`, `net/http.Handler`, `.CreateAccess`, `.CreateNotificationConfiguration`, `Ssh`, `ProjectAccess`, `PolicySet`, `policyStub`, `Cipher`, `.CreateTemplate`, `Implementation`, `Agent`, `NewCipher`, `PolicyExemption`, `federatedStub`, `github.com/aminbenmansour/terrakube-go/internal/store.Step`, `failed`, `sshAgentStub`, `log/slog.Logger`, `.CountEnabledRunTriggersBySource`, `PolicyEvaluation`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `.QueryRow`, `store.History`, `fakeStore`, `.ListNotificationDeliveriesByWorkspace`, `Terrakube Compatibility Skill`, `.CreateRepoWebhookDelivery`, `.GetVariable`, `.CreateArchive`, `CliAuthSession`, `dispatcherStore`, `.RecordJobPRComment`, `.Deliver`, `RunTriggerEvent`, `.ListModuleVersions`, `.UpdateHistoryOutput`, `.UpdateRepoWebhookDeliveryStatus`, `.WorkspaceNameTakenByOther`, `.NotificationOutboxExistsForWorkspace`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.048502912884433 - nodes in this community are weakly interconnected._
- **Why does `API` connect `net/http.Request` to `WriteError`, `fakeStore`, `net/http.ResponseWriter`, `ListSpec`, `net/http.Handler`, `.atomicWebhook`, `auth.Identity`, `writePermissionDenied`, `api/main.go`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.04934640522875817 - nodes in this community are weakly interconnected._
- **Why does `Queries` connect `Querier` to `ResourceIdentifier`, `NewContext`, `store.Federated`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `New`, `notificationSendAPI`, `authzRequest`, `api/main.go`, `store.Team`, `models_gen.go`, `Pat`, `newExecutionContext`, `jwks_test.go`, `fakeStore`, `.CreateProject`, `Item`, `store.SortKey`, `store.History`, `nestedStub`, `store.Access`, `.CreateProviderVersion`, `rsql.Node`, `store.Template`, `.headers`, `github.com/aminbenmansour/terrakube-go/internal/auth.Identity`, `store.Job`, `fakeQuerier`, `store.Address`, `tagStub`, `.WorkspaceNameTaken`, `ListSpec`, `registryStub`, `TeamToken`, `Module`, `parseContextPatch`, `query.go`, `policyStub`, `store.SortKey`, `.ApproveJob`, `matchPaths`, `github.com/aminbenmansour/terrakube-go/internal/store.Organization`, `CreateSteps`, `CliAuthSession`, `PolicySetParameter`, `.CreateAccess`, `.CreateNotificationConfiguration`, `Ssh`, `ProjectAccess`, `PolicySet`, `policyStub`, `Cipher`, `.CreateTemplate`, `Implementation`, `Agent`, `NewCipher`, `PolicyExemption`, `federatedStub`, `failed`, `.CountEnabledRunTriggersBySource`, `PolicyEvaluation`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `.QueryRow`, `store.History`, `fakeStore`, `.ListNotificationDeliveriesByWorkspace`, `.CreateRepoWebhookDelivery`, `.GetVariable`, `.CreateArchive`, `CliAuthSession`, `dispatcherStore`, `.RecordJobPRComment`, `RunTriggerEvent`, `.ListModuleVersions`, `.UpdateHistoryOutput`, `.UpdateRepoWebhookDeliveryStatus`, `.WorkspaceNameTakenByOther`, `.NotificationOutboxExistsForWorkspace`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `ResourceIdentifier` be split into smaller, more focused modules?**
  _Cohesion score 0.04821802935010482 - nodes in this community are weakly interconnected._