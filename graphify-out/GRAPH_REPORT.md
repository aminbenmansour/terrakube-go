# Graph Report - terrakube-proxy  (2026-12-19)

## Corpus Check
- 849 files · ~531,031 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 25 file(s) not represented in the graph (top: .graphql 10, (none) 8, .example 1)

## Summary
- 8142 nodes · 40357 edges · 305 communities (224 shown, 81 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5945 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1d91ee94`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.Request
- unknownAttrStub
- TFE API /remote/tfe/v2/
- Load
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- 0001_core.sql
- net/http.ResponseWriter
- stubQuerier
- clilogin/handler_test.go
- newFixture
- .accept
- .unmarshalOString2ᚕᚖstring
- stubQuerier
- importerStubStore
- jobs
- net/http/httptest.ResponseRecorder
- run
- New
- Flags
- New
- go
- tagStub
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- upstreamCapture
- time.Duration
- time.Time
- dev-services.sh
- api
- environment
- postgres
- go_pkg_context
- Team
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
- PolicyEvaluation
- tfe_test.go
- hcl_test.go
- Claims
- failed
- github.com/aminbenmansour/terrakube-go
- BuildPayload
- testing.T
- Pat
- executor-e2e.sh
- releases_test.go
- fakeStore
- Vc
- package.json
- Contributing Guide
- plan.go
- jobs
- nestedStub
- sync.Mutex
- dex-config.yaml
- vcs/oauth.go
- github.com/aminbenmansour/terrakube-go/internal/store.Vc
- executionContext
- models
- authzRequest
- Handler
- Job
- newFakeProvider
- renderChangesTable
- OrganizationResolver
- ApplyWorkspaceGrants
- organization
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- context.Context
- graphql/models.go
- net/url.URL
- auth.Identity
- literal.go
- idsFrom
- REST contract, captured from upstream
- bitbucket
- pat.py
- net/http.Client
- newTestExecutor
- generated.go
- Permissions
- Threat model
- Upgrading and version support
- registryStub
- github.com/aminbenmansour/terrakube-go/internal/store.Template
- newTestService
- Schedule
- Dispatcher
- proxyTestAPI
- deliver_test.go
- Accepted limits in 1.x
- ui.go
- ecSigningKey
- Secret encryption at rest — design
- .importImporterWorkspace
- Secret key rotation — design
- policyStub
- Handler
- API
- ui-rest-inventory.sh
- backup.go
- fake-terraform.sh
- process_other.go
- importerHandler
- Metrics
- steps
- publish
- ui-smoke.sh
- storage.Backend
- failingRow
- notificationSendAPI
- Terrakube Compatibility Skill
- capture.sh
- 0008_action.sql
- New
- .EnqueueJob
- NewShared
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- release.yml
- tfstate.Layout
- .streamStepLog
- with
- Review Focus
- github.com/aminbenmansour/terrakube-go/internal/store.Webhook
- github.com/aminbenmansour/terrakube-go/internal/jsonapi.Resource
- New
- clilogin/handler.go
- newStubStore
- fakeAccessTokenStore
- Resolver
- rotateValue
- 0005_graphql_entities.sql
- Security policy
- 0029_provider_module.sql
- vcs
- Repository
- fakeBackend
- jobflow_test.go
- CliAuthSession
- 0030_policy.sql
- getJSON
- Action
- ProjectAccess
- page
- streamEvents
- packagePlanArtifacts
- github.com/aminbenmansour/terrakube-go/internal/auth.Identity
- tfcClient
- NewLayout
- Cipher
- transientError
- .getContext
- Review Focus
- cron.go
- runTriggerAPI
- grantsAPI
- importArchive
- Terrakube Go (Project README)
- S3
- .applyWorkspaceUpdate
- webhookWriteStub
- jobAddressArguments
- notification_outbox
- address
- applyChangesFromLog
- newImporterTestServer
- io.ReadCloser
- FederatedClaim
- RSQL filters in SQL — design
- importer_client.go
- .serve
- reader
- sharedStub
- azure
- newService
- 0009_collection.sql
- io.Reader
- Parse
- Deps
- bashToolsPath
- Local
- hcl.go
- newService
- NotificationConfigurationResolver
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- listQuery
- memStorage
- parseHCLItems
- jobContextResponse
- notification/payload.go
- latestVersion
- importerStubStorage
- .SetCliAuthSessionIdentity
- .appendLogs
- .Deliver
- go_pkg_unicode
- ui_test.go
- relationshipRows
- net/http.Header
- JSON:API 1.0 Conventions
- New
- log/slog.Logger
- History
- workspace_run_trigger
- webhook
- resolver
- jobstatus.Event
- collectionStub
- SendCommitStatus
- Kubernetes
- IssuerKeys
- provider-acceptance.sh
- provider-acceptance
- githubApp
- 0016_cli_auth_session.sql
- 0031_federated.sql
- crypto/rsa.PrivateKey
- name
- load-test.sh
- with
- steps
- content
- Runbook
- schedule
- image
- postgres
- 0028_team_token.sql
- env
- opabinary_test.go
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
- .GetWorkspace
- Refresher
- workloadidentity_test.go
- backup.sh
- restore.sh
- minio
- 0045_github_app_token.sql
- Executor

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 412 edges
3. `Queries` - 380 edges
4. `API` - 361 edges
5. `New()` - 211 edges
6. `stubQuerier` - 205 edges
7. `WriteError()` - 205 edges
8. `param()` - 119 edges
9. `ParseFieldsets()` - 111 edges
10. `Executor` - 102 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 2: Serve archived logs from `/tfoutput/v1`` --references--> `Storage`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/config/config.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (305 total, 81 thin omitted)

### Community 0 - "net/http.Request"
Cohesion: 0.06
Nodes (34): BlockingReason(), configurationVersionResource(), policyCheckResource(), parseWorkspaceQuery(), approvalGateStatus(), failedJobStatus(), optionalJSONList(), parseRunID() (+26 more)

### Community 1 - "unknownAttrStub"
Cohesion: 0.06
Nodes (4): actionFilter, unknownAttrStub, parseActionFilter(), TestParseActionFilter()

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - "Load"
Cohesion: 0.13
Nodes (26): Config, Storage, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envInt64Zero() (+18 more)

### Community 4 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.06
Nodes (7): stubLists, exists(), likePattern(), relate(), Attr, Kind, ListSpec

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (28): implementationAttrs, notificationConfigurationAttrs, vcsAttrs, param(), parseList(), federatedResource(), projectAccessResource(), int64Ptr() (+20 more)

### Community 7 - "stubQuerier"
Cohesion: 0.05
Nodes (4): historyStub, policyCheckOutput(), PolicyOverride, stubQuerier

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.06
Nodes (52): DecodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+44 more)

### Community 10 - ".accept"
Cohesion: 0.05
Nodes (59): TestAzurePullRequestRead(), DiffFiles(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), PostPullRequestComment(), matchesConfiguredBranch(), prBranchAllowed(), shortBranch() (+51 more)

### Community 11 - ".unmarshalOString2ᚕᚖstring"
Cohesion: 0.12
Nodes (3): ComplexityRoot, ProjectConnection, WorkspaceConnection

### Community 12 - "stubQuerier"
Cohesion: 0.02
Nodes (8): stubQuerier, sharedWebhookProvider(), captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), Item

### Community 14 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (72): atomicFailureContainer, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts() (+64 more)

### Community 16 - "run"
Cohesion: 0.03
Nodes (115): main(), run(), connect(), main(), run(), main(), run(), main() (+107 more)

### Community 17 - "New"
Cohesion: 0.07
Nodes (48): federatedAttrs, federatedClaimAttrs, itemAttrs, moduleAttrs, policySetAttrs, policySetParameterAttrs, providerAttrs, providerVersionAttrs (+40 more)

### Community 18 - "Flags"
Cohesion: 0.24
Nodes (23): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+15 more)

### Community 19 - "New"
Cohesion: 0.06
Nodes (68): pageMeta, newTestAPI(), TestCreateOrganizationRequiresName(), TestGetOrganizationNotFound(), TestListOrganizationsJSONAPI(), TestMalformedIDIsBadRequest(), TestMountPrefixDoesNotConfuseTheIDCheck(), TestOversizedBodyIsRefused() (+60 more)

### Community 20 - "go"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "tagStub"
Cohesion: 0.05
Nodes (5): missingOrganizationStub, tagStub, Organization, Tag, Workspacetag

### Community 22 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.03
Nodes (41): EvaluationRequest, EvaluationStore, cancelRunStore, gitConfig, reliabilityStore, applyRefusal(), configuredBranch(), destroyRefusal() (+33 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "time.Duration"
Cohesion: 0.04
Nodes (24): waitFor(), blockingLogPublisher, captureLogPublisher, fakeQueue, JobQueue, envDuration(), defaultRetryDelay(), isTransient() (+16 more)

### Community 25 - "time.Time"
Cohesion: 0.09
Nodes (24): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+16 more)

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
Nodes (64): agentAttrs, atomicErrorContainer, atomicErrorItem, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest (+56 more)

### Community 31 - "Team"
Cohesion: 0.10
Nodes (7): teamStub, contains(), newTeamStub(), TestTeamJSONAPI(), contains(), fakeOrganizationStore, Team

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

### Community 45 - "PolicyEvaluation"
Cohesion: 0.31
Nodes (4): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetPolicyEvaluationStatusParams, UpsertPolicyEvaluationParams

### Community 46 - "tfe_test.go"
Cohesion: 0.05
Nodes (71): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+63 more)

### Community 47 - "hcl_test.go"
Cohesion: 0.13
Nodes (27): zipNames(), blockAttributes(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation(), TestQuotedHeredocMarkerStillEndsTheHeredoc() (+19 more)

### Community 48 - "Claims"
Cohesion: 0.10
Nodes (24): Claims, Type, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), TestIdentityRoundTripsThroughContext(), WithIdentity() (+16 more)

### Community 49 - "failed"
Cohesion: 0.09
Nodes (40): newAzure(), TestAzureDiscovery(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketPullRequestReadsBranchAndDiff(), TestBitbucketRequiresToken(), TestBitbucketServerDiscovery(), TestBitbucketServerWithoutRESTPath() (+32 more)

### Community 51 - "BuildPayload"
Cohesion: 0.38
Nodes (16): BuildPayload(), array(), decodePayload(), object(), TestBuildPayloadEveryChannelAndStyle(), TestBuildPayloadUnknownChannel(), TestSlackDetailedOmitsAbsentLinks(), TestSlackDetailedPayload() (+8 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (216): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+208 more)

### Community 53 - "Pat"
Cohesion: 0.13
Nodes (6): stringPtr(), stringSlice(), fakeStore, Service, Store, Pat

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.29
Nodes (13): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+5 more)

### Community 56 - "fakeStore"
Cohesion: 0.12
Nodes (17): addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+9 more)

### Community 57 - "Vc"
Cohesion: 0.02
Nodes (22): callbackStub, globalVarStub, proxyStub, refreshStub, sshAgentStub, VCSRefresher, Locker, policyNotifyStore (+14 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.24
Nodes (10): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+2 more)

### Community 60 - "plan.go"
Cohesion: 0.19
Nodes (19): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+11 more)

### Community 61 - "jobs"
Cohesion: 0.14
Nodes (17): if, permissions, runs-on, if, permissions, runs-on, jobs, chart (+9 more)

### Community 62 - "nestedStub"
Cohesion: 0.08
Nodes (5): nestedStub, dynamicStore, variableStore, workspaceAuthStore, flowInputs()

### Community 63 - "sync.Mutex"
Cohesion: 0.04
Nodes (38): cliBuild, cliRelease, constraintTerm, fakeLocker, JobLocker, recordingLocker, versionCache, versionIndex (+30 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "vcs/oauth.go"
Cohesion: 0.26
Nodes (22): writeJSON(), azureOAuthToken(), bitbucketOAuthToken(), decodeOAuthToken(), ExchangeOAuthCode(), githubOAuthToken(), gitlabOAuthToken(), oauthBase() (+14 more)

### Community 67 - "executionContext"
Cohesion: 0.02
Nodes (22): AccessConnection, AccessEdge, executionContext, JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, NotificationTriggerConnection (+14 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "authzRequest"
Cohesion: 0.17
Nodes (27): discoveryStub, authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), jobVarsBody() (+19 more)

### Community 70 - "Handler"
Cohesion: 0.21
Nodes (7): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), sharedIDsContain(), Handler

### Community 71 - "Job"
Cohesion: 0.05
Nodes (11): jobStub, workspaceStub, statusQuerier, isCancelledStatus(), driftSourceJob(), Publisher, publishingStore, stubQuerier (+3 more)

### Community 72 - "newFakeProvider"
Cohesion: 0.21
Nodes (22): TestGitHubAppCommentReactionUsesInstallationToken(), appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+14 more)

### Community 73 - "renderChangesTable"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "OrganizationResolver"
Cohesion: 0.24
Nodes (3): OrganizationResolver, ProjectResolver, ResolverRoot

### Community 75 - "ApplyWorkspaceGrants"
Cohesion: 0.22
Nodes (10): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromProjectAccess(), Access, fakeWorkspaceStore (+2 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 78 - "context.Context"
Cohesion: 0.01
Nodes (51): createTestProject(), createTestWorkspace(), SpanID(), OrganizationStore, Agent, Content, CountJobsByStatusRow, CreatePolicyOverrideParams (+43 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "net/url.URL"
Cohesion: 0.24
Nodes (8): importerPort(), sameOrigin(), effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (17): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+9 more)

### Community 82 - "literal.go"
Cohesion: 0.16
Nodes (15): Literal, TestWriteRunVariablesFileIsSortedPrivateAndReplaced(), writeRunVariablesFile(), Parse(), removeIndentation(), TestParseAcceptsTheHCLForms(), TestParseDecodesEscapes(), TestParseDecodesHeredocs() (+7 more)

### Community 83 - "idsFrom"
Cohesion: 0.20
Nodes (5): QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "bitbucket"
Cohesion: 0.21
Nodes (7): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), ownerAndRepo(), bitbucket, WebhookSpec

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "net/http.Client"
Cohesion: 0.13
Nodes (12): normalizeStateText(), importerBlockedIP(), proxyHTTPClient(), Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly() (+4 more)

### Community 88 - "newTestExecutor"
Cohesion: 0.12
Nodes (19): newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestWorkspaceLockHoldsTheRun(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds() (+11 more)

### Community 89 - "generated.go"
Cohesion: 0.09
Nodes (4): DirectiveRoot, Document(), TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 90 - "Permissions"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 91 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 92 - "Upgrading and version support"
Cohesion: 0.14
Nodes (12): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+4 more)

### Community 93 - "registryStub"
Cohesion: 0.03
Nodes (16): registryStub, buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), emptyRegistryStore(), CreateModuleParams, CreateModuleVersionParams (+8 more)

### Community 95 - "newTestService"
Cohesion: 0.14
Nodes (21): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+13 more)

### Community 96 - "Schedule"
Cohesion: 0.18
Nodes (4): scheduleStub, CreateScheduleParams, Schedule, UpdateScheduleParams

### Community 97 - "Dispatcher"
Cohesion: 0.08
Nodes (5): Dispatcher, fakeStore, Store, CreateSteps(), ListPolicySetsForWorkspaceParams

### Community 98 - "proxyTestAPI"
Cohesion: 0.22
Nodes (15): rewriteTransport, roundTripFunc, proxyRequest(), proxyStubQuerier(), proxyTestAPI(), TestProxyAllowsProjectAccessAndRejectsMissingWorkspace(), TestProxyBlocksSensitiveVariableInURL(), TestProxyBlocksSSRFDestination() (+7 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.12
Nodes (29): NewDeliverer(), deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter() (+21 more)

### Community 100 - "Accepted limits in 1.x"
Cohesion: 0.25
Nodes (7): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Upgrade

### Community 101 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 102 - "ecSigningKey"
Cohesion: 0.18
Nodes (14): signingKey, decodeJWKPart(), ecCurve(), jwkKey(), NewIssuerKeys(), rsaPublicKey(), ecSigningKey(), ed25519SigningKey() (+6 more)

### Community 103 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 104 - ".importImporterWorkspace"
Cohesion: 0.49
Nodes (4): requireTFCHeaders(), writeImporterJSON(), writeImporterPlain(), writeImporterRateLimit()

### Community 105 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 106 - "policyStub"
Cohesion: 0.05
Nodes (15): policyStub, emptyPolicyStore(), CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, PolicyAttachment (+7 more)

### Community 107 - "Handler"
Cohesion: 0.20
Nodes (8): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry, Handler

### Community 108 - "API"
Cohesion: 0.04
Nodes (42): API, authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod() (+34 more)

### Community 110 - "backup.go"
Cohesion: 0.15
Nodes (22): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+14 more)

### Community 114 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 115 - "importerHandler"
Cohesion: 0.23
Nodes (10): importerHandler, importerSensitiveVariable, importerWorkspaceRequest, importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning(), importerStateError(), importerTagError() (+2 more)

### Community 116 - "Metrics"
Cohesion: 0.14
Nodes (4): metricsSource, fakeStats, Metrics, StatsSource

### Community 117 - "steps"
Cohesion: 0.31
Nodes (11): steps, steps, GH_TOKEN, SSH_KEY, steps, steps, env, id (+3 more)

### Community 118 - "publish"
Cohesion: 0.22
Nodes (9): dockerfile, service, publish, include, if, needs, runs-on, strategy (+1 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "storage.Backend"
Cohesion: 0.18
Nodes (6): Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, Deps, fakePinger, Pinger

### Community 122 - "notificationSendAPI"
Cohesion: 0.13
Nodes (25): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+17 more)

### Community 123 - "Terrakube Compatibility Skill"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 127 - ".EnqueueJob"
Cohesion: 0.10
Nodes (22): JobQueue, stubJobQueue, fakeQueue, JobQueue, AgentJobsStream(), TestEnqueueJobForAnAgentUsesItsStream(), testLogger(), TestSweepSkipsARunItCannotRoute() (+14 more)

### Community 128 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "release.yml"
Cohesion: 0.25
Nodes (7): name, on, push, release, permissions, tags, types

### Community 139 - "tfstate.Layout"
Cohesion: 0.17
Nodes (5): Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph

### Community 140 - ".streamStepLog"
Cohesion: 0.15
Nodes (12): compareStreamIDs(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), TestCompareStreamIDs(), TestParseResumeID(), TestWriteDataSplitsMultilineOutput() (+4 more)

### Community 141 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 142 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 143 - "github.com/aminbenmansour/terrakube-go/internal/store.Webhook"
Cohesion: 0.08
Nodes (10): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicOperationCode(), atomicWorkspaceHref(), isAtomicRequest(), vcsConnection(), isWebhookAtomicHref() (+2 more)

### Community 144 - "github.com/aminbenmansour/terrakube-go/internal/jsonapi.Resource"
Cohesion: 0.06
Nodes (57): notificationConfigurationRelationships, policySetChildren, parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), globalVarResource() (+49 more)

### Community 145 - "New"
Cohesion: 0.26
Nodes (14): New(), discardLogger(), logsBody(), mounted(), postLogs(), TestAppendLogsAcceptsAnEmptyRequestAndRejectsMalformedJSON(), TestAppendLogsCapsEachLineAtTheConfiguredBytes(), TestAppendLogsRejectsBodiesOverTheLimit() (+6 more)

### Community 146 - "clilogin/handler.go"
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 147 - "newStubStore"
Cohesion: 0.14
Nodes (42): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+34 more)

### Community 150 - "Resolver"
Cohesion: 0.12
Nodes (9): collectionSpec, DB, failingDB, listArgs, Resolver, TestOwnerRule(), afterString(), loadPage() (+1 more)

### Community 151 - "rotateValue"
Cohesion: 0.33
Nodes (13): formatOldKeys(), logReport(), envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue() (+5 more)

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

### Community 158 - "jobflow_test.go"
Cohesion: 0.10
Nodes (35): jobDestroys(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse(), ParseCommands(), Seed(), TemplateDestroys() (+27 more)

### Community 159 - "CliAuthSession"
Cohesion: 0.08
Nodes (14): fakeStore, Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+6 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "getJSON"
Cohesion: 0.23
Nodes (5): isDigits(), doJSON(), getJSON(), gitlab, RepositoryPage

### Community 166 - "page"
Cohesion: 0.24
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

### Community 167 - "streamEvents"
Cohesion: 0.24
Nodes (5): SubscriptionResolver, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 168 - "packagePlanArtifacts"
Cohesion: 0.09
Nodes (25): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+17 more)

### Community 169 - "github.com/aminbenmansour/terrakube-go/internal/auth.Identity"
Cohesion: 0.11
Nodes (10): staticVerifier, contains(), stringPtr(), newFakeStore(), staticVerifier, TeamToken, fakeStore, Service (+2 more)

### Community 171 - "NewLayout"
Cohesion: 0.03
Nodes (109): archiveLimits, tarEntry, gitOutput(), initGitRepo(), requireGit(), tarGzEntries(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive() (+101 more)

### Community 172 - "Cipher"
Cohesion: 0.32
Nodes (9): Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+1 more)

### Community 174 - ".getContext"
Cohesion: 0.22
Nodes (8): applyStepStatus(), sanitizeContextDocument(), sanitizeContextNode(), isTerminal(), TestIsTerminal(), writeEndEvent(), writeLiveEvent(), liveEvent

### Community 175 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 176 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 177 - "runTriggerAPI"
Cohesion: 0.14
Nodes (22): runTriggerStub, newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), runTriggerRBACAPI(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle() (+14 more)

### Community 178 - "grantsAPI"
Cohesion: 0.27
Nodes (12): doGrant(), grantsAPI(), TestGrantsRejectUnknownAttributes(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults() (+4 more)

### Community 179 - "importArchive"
Cohesion: 0.31
Nodes (12): importArchive(), readFixture(), restrictToOrganization(), testCipher(), TestExportImportRoundTripsSecrets(), TestExportRedactsSecrets(), TestImportDryRunReportsMissingReference(), TestImportFixtureIsIdempotent() (+4 more)

### Community 180 - "Terrakube Go (Project README)"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 181 - "S3"
Cohesion: 0.13
Nodes (7): S3, failingBackend, cleanKey(), TestCleanKey(), isS3NotFound(), NewS3(), S3

### Community 182 - ".applyWorkspaceUpdate"
Cohesion: 0.08
Nodes (26): actionAttrs, decodeActionAttrs(), addedSharedIDs(), splitSharedIDs(), workspaceLinks(), workspaceUpdateParams(), DecodeAttributes(), RelationshipID() (+18 more)

### Community 183 - "webhookWriteStub"
Cohesion: 0.16
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 184 - "jobAddressArguments"
Cohesion: 0.21
Nodes (5): addressQuerier, jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), Address

### Community 185 - "notification_outbox"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "applyChangesFromLog"
Cohesion: 0.32
Nodes (11): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+3 more)

### Community 190 - "newImporterTestServer"
Cohesion: 0.23
Nodes (22): newImporterHandler(), doImporterRequest(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates(), TestImporterForbiddenMessages(), TestImporterImportNoStateAndNoCollections(), TestImporterImportWorkspaceEndToEnd() (+14 more)

### Community 192 - "FederatedClaim"
Cohesion: 0.09
Nodes (11): federatedStub, fakeStore, Service, Store, audiences(), CreateFederatedClaimParams, CreateFederatedParams, Federated (+3 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 195 - ".serve"
Cohesion: 0.31
Nodes (8): proxyHandler, proxyVar, interpolateProxyBody(), proxyPostMediaType(), replaceVars(), replaceVarsInURL(), TestInterpolateProxyBody(), writeProxyText()

### Community 197 - "sharedStub"
Cohesion: 0.24
Nodes (3): CreateRepoWebhookDeliveryParams, RepoWebhookDelivery, sharedStub

### Community 198 - "azure"
Cohesion: 0.16
Nodes (8): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), azure, azureRepo, Branch, BranchPage

### Community 199 - "newService"
Cohesion: 0.29
Nodes (9): stringSlice(), dexUser(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret(), TestVerifyRejectsAnExpiredToken() (+1 more)

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 203 - "Parse"
Cohesion: 0.18
Nodes (7): Parse(), dump(), TestParse(), TestParseRejects(), And, Or, parser

### Community 204 - "Deps"
Cohesion: 0.39
Nodes (6): Deps, handler, NewCapabilities(), NewVersion(), TestCapabilities(), writeJSON()

### Community 205 - "bashToolsPath"
Cohesion: 0.38
Nodes (7): bashToolsPath(), groovyClasspath(), sourceDirectories(), sourceFiles(), TestBashToolsPathAddsScriptsAndToolsTree(), TestGroovyClasspathAddsEverySourceDirectory(), uniqueStrings()

### Community 207 - "hcl.go"
Cohesion: 0.38
Nodes (4): hexCodePoint(), hexDigit(), unescapeHCL(), hclBlock

### Community 208 - "newService"
Cohesion: 0.22
Nodes (13): dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership(), TestInstanceOwnerCanRevokeAnyToken() (+5 more)

### Community 210 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.07
Nodes (15): strPtr(), pgtypeTime(), DeliveryMetrics, deliveryRecorder, Dispatcher, dispatcherStore, Store, sweepStore (+7 more)

### Community 211 - "listQuery"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 212 - "memStorage"
Cohesion: 0.29
Nodes (3): newMemStorage(), memObject, memStorage

### Community 214 - "jobContextResponse"
Cohesion: 0.29
Nodes (6): cachedOutputs, jobContextResponse, noChangePlan, policyEvaluationContext, structuredOutputStatus, terraformOutput

### Community 215 - "notification/payload.go"
Cohesion: 0.38
Nodes (10): buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank(), slackStatusColor() (+2 more)

### Community 216 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 219 - ".appendLogs"
Cohesion: 0.50
Nodes (3): capLine(), writeOK(), handler

### Community 220 - ".Deliver"
Cohesion: 0.40
Nodes (4): channelLabel(), networkCause(), parseRetryAfter(), Configuration

### Community 230 - "go_pkg_unicode"
Cohesion: 0.43
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 233 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 235 - "net/http.Header"
Cohesion: 0.24
Nodes (5): atomicErrorWriter, atomicErrorDetails(), newAtomicErrorWriter(), writeAtomicFailure(), githubHeaders()

### Community 241 - "New"
Cohesion: 0.12
Nodes (24): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema() (+16 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.05
Nodes (43): Deps, policyEvalFixture, replay, Validator, shutdownTelemetryWith(), startScheduler(), watchLease(), Deps (+35 more)

### Community 243 - "History"
Cohesion: 0.11
Nodes (7): fakeStore, artifactStore, historyStub, versionQuerier, GetHistoryByJobReferenceParams, History, PinJobResolvedVersionParams

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 252 - "resolver"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 253 - "jobstatus.Event"
Cohesion: 0.22
Nodes (4): busEvents, StatusEvents, fakeEvents, Bus

### Community 255 - "collectionStub"
Cohesion: 0.09
Nodes (3): collectionStub, Collection, Reference

### Community 256 - "SendCommitStatus"
Cohesion: 0.32
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 258 - "Kubernetes"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 260 - "IssuerKeys"
Cohesion: 0.12
Nodes (7): DexValidator, IssuerKeys, Dex, Exchanger, fakeDex, contains(), stringSlice()

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 265 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 269 - "githubApp"
Cohesion: 0.09
Nodes (10): nextLink(), splitGitHubRepository(), retryableCommitStatus(), githubOwnerAndRepo(), github, githubApp, Group, provider (+2 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "crypto/rsa.PrivateKey"
Cohesion: 0.13
Nodes (22): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+14 more)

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

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 293 - "postgres"
Cohesion: 0.13
Nodes (16): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, runs-on, services, services, executor-e2e, env (+8 more)

### Community 296 - "env"
Cohesion: 0.67
Nodes (4): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env

### Community 300 - "opabinary_test.go"
Cohesion: 0.38
Nodes (8): cachePath(), newResolver(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures(), TestResolveRestoresFromObjectStorage(), TestResolveUsesTheLocalCache()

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
Cohesion: 0.10
Nodes (22): gitEnv(), redactURL(), stringOrEmpty(), gitEnvValue(), stringPtr(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails() (+14 more)

### Community 357 - "workloadidentity_test.go"
Cohesion: 0.10
Nodes (42): authorized(), claimsMatch(), claimValueMatches(), awsSessionTags(), extractVaultToken(), loadPrivateKey(), loadPublicKey(), New() (+34 more)

### Community 361 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 373 - "0045_github_app_token.sql"
Cohesion: 0.83
Nodes (3): github_app_token, index_app_id_installation_id, index_app_id_owner

### Community 383 - "Executor"
Cohesion: 0.04
Nodes (62): Executor, LogPublisher, logSink, policyResult, policySummary, policyViolation, preparedWorkspace, redactor (+54 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 837 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **81 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `TestUpgradeFromV050()` connect `run` to `testing.T`, `go_pkg_context`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.Request` be split into smaller, more focused modules?**
  _Cohesion score 0.058020989505247374 - nodes in this community are weakly interconnected._
- **Why does `API` connect `API` to `net/http.ResponseWriter`, `github.com/aminbenmansour/terrakube-go/internal/store.Webhook`, `github.com/aminbenmansour/terrakube-go/internal/jsonapi.Resource`, `New`, `log/slog.Logger`, `.applyWorkspaceUpdate`, `go_pkg_context`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `unknownAttrStub` be split into smaller, more focused modules?**
  _Cohesion score 0.05757575757575758 - nodes in this community are weakly interconnected._
- **Why does `Upgrade` connect `run` to `Kubernetes`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `Load` be split into smaller, more focused modules?**
  _Cohesion score 0.1330049261083744 - nodes in this community are weakly interconnected._