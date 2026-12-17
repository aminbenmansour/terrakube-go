# Graph Report - terrakube-go  (2026-12-17)

## Corpus Check
- 821 files · ~483,245 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7597 nodes · 37222 edges · 281 communities (211 shown, 70 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5632 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `73d9c1ce`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- rotateValue
- run
- 0001_core.sql
- Handler
- stubQuerier
- clilogin/handler.go
- newFixture
- .accept
- logSink
- stubQuerier
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace
- jobs
- Cipher
- Dispatcher
- getJSON
- Flags
- New
- sqlc Generation Config
- New
- config.go
- upstreamCapture
- TestSetupExportsOneTraceAcrossAQueueHop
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
- deliver.go
- newTestAPIWithQueue
- Executor
- importArchive
- github_app_test.go
- Go Module Definition
- githubApp
- testing.T
- Pat
- executor-e2e.sh
- releases_test.go
- net/http.Request
- fakeQuerier
- package.json
- Contributing Guide
- plan.go
- chart
- .fetch
- grantsAPI
- dex-config.yaml
- generated.go
- Schedule
- graphql_test.go
- models
- New
- store.Globalvar
- github.com/aminbenmansour/terrakube-go/internal/storage.Backend
- fakeStore
- inspect.go
- store.Federated
- .Verify
- organization
- StringOrInt
- CreateHistoryParams
- Upstream Elide entities (GraphQL surface)
- Threat model
- auth.Identity
- hcl.go
- webhook/providers.go
- REST contract, captured from upstream
- failed
- pat.py
- Secret key rotation — design
- newTestExecutor
- Resolver
- newTestService
- loadPage
- Kubernetes
- Action
- .streamStepLog
- executionContext
- opabinary_test.go
- memStorage
- environment
- deliver_test.go
- Accepted limits in 1.0
- runTriggerAPI
- sync.Mutex
- Secret encryption at rest — design
- store.Workspace
- Security policy
- context.Context
- storage.Backend
- ResourceIdentifier
- ui-rest-inventory.sh
- releases.go
- fake-terraform.sh
- os/exec.Cmd
- .getContext
- ui_test.go
- steps
- publish
- ui-smoke.sh
- retention/retention_test.go
- failingRow
- notificationSendAPI
- applyChangesFromLog
- capture.sh
- 0008_action.sql
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- fakeStore
- NewShared
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- .Sweep
- io.ReadCloser
- with
- ui.go
- .syncWebhook
- github.com/aminbenmansour/terrakube-go/internal/store.Project
- github.com/aminbenmansour/terrakube-go/internal/store.Globalvar
- Dispatcher
- newStubStore
- streamEvents
- tarGzEntries
- io.Reader
- 0005_graphql_entities.sql
- policyStub
- 0029_provider_module.sql
- vcs
- vcs/vcs.go
- vcsDiscoveryAPI
- jobflow_test.go
- newDispatcher
- 0030_policy.sql
- bitbucket
- Attr
- sync.Mutex
- registryStub
- Local
- backendconfig.go
- artifacts.go
- TeamToken
- parseContextPatch
- jobContextResponse
- jwkKey
- transientError
- tagStub
- vcsTestAPI
- assertSameDocumentShape
- addDestination
- Metrics
- Threat model
- policy_evaluation
- address
- store.Organization
- RSQL filters in SQL — design
- CliAuthSession
- fakeStore
- teamStub
- 0009_collection.sql
- resolver
- ProjectAccess
- ListSpec
- time.Time
- New
- run
- federatedStub
- github.com/aminbenmansour/terrakube-go/internal/store.Step
- jobs
- API
- Dispatcher
- workspace_run_trigger
- webhook
- Event
- vcs/status_test.go
- .listVCSRepositories
- Import and export
- matchPaths
- provider-acceptance.sh
- Review Focus
- provider-acceptance
- log/slog.Logger
- 0016_cli_auth_session.sql
- backup.go
- 0031_federated.sql
- newJWKSServer
- steps
- memStorage
- with
- env
- .scriptEnvironment
- content
- Runbook
- dispatcherStore
- schedule
- image
- BuildPayload
- postgres
- 0028_team_token.sql
- redis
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
- Handler
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 412 edges
3. `API` - 355 edges
4. `New()` - 212 edges
5. `stubQuerier` - 201 edges
6. `WriteError()` - 200 edges
7. `param()` - 118 edges
8. `ParseFieldsets()` - 111 edges
9. `Executor` - 92 edges
10. `WriteResource()` - 88 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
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

## Communities (281 total, 70 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (36): federatedNotBlank(), Write(), BlockingReason(), configurationVersionResource(), policyCheckResource(), projectResource(), activeRunStatus(), approvalGateStatus() (+28 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (74): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+66 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - "rotateValue"
Cohesion: 0.10
Nodes (22): Task 3: Rotation scan and re-encryption, envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue(), rotateVariables() (+14 more)

### Community 4 - "run"
Cohesion: 0.03
Nodes (114): watchLease(), Task 3: Record the state URL and fail on history errors, appliedVersions(), applyMigration(), Migrate(), path(), gitOutput(), initGitRepo() (+106 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "Handler"
Cohesion: 0.05
Nodes (48): Claims, Type, Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), requireUUIDParams(), NewDoc() (+40 more)

### Community 7 - "stubQuerier"
Cohesion: 0.04
Nodes (4): cancelRunStore, captureJobs(), CreateJobParams, stubQuerier

### Community 8 - "clilogin/handler.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.07
Nodes (46): DecodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+38 more)

### Community 10 - ".accept"
Cohesion: 0.08
Nodes (45): TestAzurePullRequestRead(), DiffFiles(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff(), PostPullRequestComment(), PullRequest(), UpdatePullRequestComment() (+37 more)

### Community 11 - "logSink"
Cohesion: 0.16
Nodes (13): logSink, policyResult, policyViolation, redactor, TestNilRedactorIsSafe(), applyPolicyExemptions(), finalizePolicyResult(), parseOPAResult() (+5 more)

### Community 12 - "stubQuerier"
Cohesion: 0.02
Nodes (5): stubQuerier, sharedWebhookProvider(), Agent, NotificationTrigger, UpdateRepoWebhookVCSParams

### Community 13 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.03
Nodes (11): historyStub, nestedStub, vcsStub, reliabilityStore, applyRefusal(), destroyRefusal(), demoOrganizations(), dispatcherStore (+3 more)

### Community 14 - "jobs"
Cohesion: 0.25
Nodes (7): name, on, pull_request, push, permissions, contents, branches

### Community 15 - "Cipher"
Cohesion: 0.06
Nodes (67): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+59 more)

### Community 16 - "Dispatcher"
Cohesion: 0.20
Nodes (5): strPtr(), DeliveryMetrics, deliveryRecorder, Dispatcher, NotificationOutbox

### Community 17 - "getJSON"
Cohesion: 0.20
Nodes (7): githubHeaders(), isDigits(), doJSON(), getJSON(), headerValue(), gitlab, RepositoryPage

### Community 18 - "Flags"
Cohesion: 0.11
Nodes (39): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canApproveJob(), canManageCollection() (+31 more)

### Community 19 - "New"
Cohesion: 0.06
Nodes (66): pageMeta, newTestAPI(), TestCreateOrganizationRequiresName(), TestGetOrganizationNotFound(), TestListOrganizationsJSONAPI(), TestMalformedIDIsBadRequest(), TestMountPrefixDoesNotConfuseTheIDCheck(), TestOversizedBodyIsRefused() (+58 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "New"
Cohesion: 0.10
Nodes (22): New(), New(), newHandler(), stringPtr(), TestGetStepLogFallsBackToInlineOutput(), TestGetStepLogPrefersArchivedObject(), TestGetStepLogRejectsWrongScope(), TestGetStepLogRequiresToken() (+14 more)

### Community 22 - "config.go"
Cohesion: 0.08
Nodes (30): Config, S3, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 4: End-to-end coverage, docs and graph, Task 1: Keyring configuration (+22 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.18
Nodes (8): requestLogger(), Extract(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TraceID(), carrier

### Community 25 - "IssuerKeys"
Cohesion: 0.29
Nodes (10): signingKey, NewIssuerKeys(), ecSigningKey(), ed25519SigningKey(), newJWKSIssuer(), padded(), rsaSigningKey(), TestIssuerKeysAcceptsEverySupportedAlgorithm() (+2 more)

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

### Community 31 - "store.Team"
Cohesion: 0.12
Nodes (5): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore, OrganizationStore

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
Cohesion: 0.14
Nodes (24): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+16 more)

### Community 45 - "deliver.go"
Cohesion: 0.12
Nodes (16): Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly(), channelLabel(), networkCause(), NewDeliverer() (+8 more)

### Community 46 - "newTestAPIWithQueue"
Cohesion: 0.14
Nodes (25): assertContractJSONAPI(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy() (+17 more)

### Community 47 - "Executor"
Cohesion: 0.07
Nodes (24): Executor, gitConfig, TestGitSourceDetection(), isCancelledStatus(), isTerminalStatus(), isTransient(), parseAttempt(), stringPointer() (+16 more)

### Community 48 - "importArchive"
Cohesion: 0.14
Nodes (21): Locker, importArchive(), readFixture(), restrictToOrganization(), testCipher(), TestExportImportRoundTripsSecrets(), TestExportRedactsSecrets(), TestImportDryRunReportsMissingReference() (+13 more)

### Community 49 - "github_app_test.go"
Cohesion: 0.13
Nodes (34): TestAzureDiscovery(), TestBitbucketCloudDiscovery(), TestBitbucketRequiresToken(), TestBitbucketServerDiscovery(), appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation() (+26 more)

### Community 51 - "githubApp"
Cohesion: 0.11
Nodes (11): nextLink(), newGitHubApp(), parseGitHubAppKey(), splitGitHubRepository(), failed(), githubOwnerAndRepo(), github, githubApp (+3 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (209): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+201 more)

### Community 53 - "Pat"
Cohesion: 0.10
Nodes (8): staticVerifier, stringPtr(), stringSlice(), newFakeStore(), fakeStore, Service, Store, userVerifier

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.42
Nodes (10): get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+2 more)

### Community 56 - "net/http.Request"
Cohesion: 0.06
Nodes (16): projectAccessResource(), atomicWorkspaceHref(), isAtomicRequest(), NewPublicRegistry(), registryLimit(), addedSharedIDs(), splitSharedIDs(), workspaceLinks() (+8 more)

### Community 57 - "fakeQuerier"
Cohesion: 0.03
Nodes (8): Task 2: Cipher and envelope, policyNotifyStore, vcsStub, encryptedStore, fakeQuerier, NotificationConfiguration, Ssh, Vc

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "plan.go"
Cohesion: 0.22
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 61 - "chart"
Cohesion: 0.22
Nodes (8): if, runs-on, jobs, chart, sbom, name, if, runs-on

### Community 62 - ".fetch"
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 63 - "grantsAPI"
Cohesion: 0.08
Nodes (27): cliBuild, cliRelease, constraintTerm, versionCache, versionIndex, TestBinarySelection(), assetBuild(), checksum() (+19 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "generated.go"
Cohesion: 0.09
Nodes (4): DirectiveRoot, Document(), TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 66 - "Schedule"
Cohesion: 0.16
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 67 - "graphql_test.go"
Cohesion: 0.11
Nodes (26): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema() (+18 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "New"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

### Community 70 - "store.Globalvar"
Cohesion: 0.08
Nodes (10): blockingLogPublisher, captureLogPublisher, fakeQueue, JobQueue, LogPublisher, defaultRetryDelay(), waitOrDone(), TestCleanupStaleWorkspaces() (+2 more)

### Community 71 - "github.com/aminbenmansour/terrakube-go/internal/storage.Backend"
Cohesion: 0.14
Nodes (17): policyEvalFixture, Validator, startScheduler(), waitFor(), New(), commentFixture(), newCommentAPI(), runTick() (+9 more)

### Community 72 - "fakeStore"
Cohesion: 0.05
Nodes (9): runTriggerStub, templateStub, fakeStore, Store, newTemplateStub(), TestTemplateJSONAPI(), fakeStore, fakeStore (+1 more)

### Community 73 - "inspect.go"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 74 - "store.Federated"
Cohesion: 0.16
Nodes (4): fakeStore, Store, CreateFederatedParams, UpdateFederatedParams

### Community 75 - ".Verify"
Cohesion: 0.15
Nodes (6): DexValidator, Dex, Exchanger, fakeDex, contains(), stringSlice()

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "StringOrInt"
Cohesion: 0.08
Nodes (20): ComplexityRoot, NotificationConfigurationResolver, OrganizationResolver, page, ProjectConnection, ProjectResolver, QueryResolver, WorkspaceConnection (+12 more)

### Community 78 - "CreateHistoryParams"
Cohesion: 0.12
Nodes (5): artifactStore, historyStub, CreateHistoryParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams

### Community 79 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "Threat model"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (17): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+9 more)

### Community 82 - "hcl.go"
Cohesion: 0.08
Nodes (37): zipNames(), blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), parseHCLItems(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks() (+29 more)

### Community 83 - "webhook/providers.go"
Cohesion: 0.18
Nodes (15): authorEmail(), azureBranch(), parseBitbucket(), parseBitbucketDeliveries(), TestBitbucketMultiChangePushFansOut(), azurePayload, azureRepository, azureUser (+7 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "failed"
Cohesion: 0.19
Nodes (8): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), azure, azureRepo, Branch, BranchPage

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Secret key rotation — design"
Cohesion: 0.09
Nodes (20): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs, Approaches considered (+12 more)

### Community 88 - "newTestExecutor"
Cohesion: 0.08
Nodes (24): Deps, fakeLocker, JobLocker, recordingLocker, StatusEvents, newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor() (+16 more)

### Community 89 - "Resolver"
Cohesion: 0.16
Nodes (3): Resolver, ResolverRoot, TestOwnerRule()

### Community 90 - "newTestService"
Cohesion: 0.14
Nodes (21): AuthorizeRequest, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), VerifyS256() (+13 more)

### Community 91 - "loadPage"
Cohesion: 0.16
Nodes (7): collectionSpec, DB, failingDB, listArgs, afterString(), loadPage(), parsePage()

### Community 92 - "Kubernetes"
Cohesion: 0.16
Nodes (10): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+2 more)

### Community 93 - "Action"
Cohesion: 0.21
Nodes (3): actionFilter, actionStub, Action

### Community 94 - ".streamStepLog"
Cohesion: 0.15
Nodes (13): compareStreamIDs(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey(), TestCompareStreamIDs(), TestParseResumeID() (+5 more)

### Community 95 - "executionContext"
Cohesion: 0.02
Nodes (22): AccessConnection, AccessEdge, executionContext, JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, NotificationTriggerConnection (+14 more)

### Community 96 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 97 - "memStorage"
Cohesion: 0.12
Nodes (4): newMemStorage(), logBackend, memObject, memStorage

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.28
Nodes (15): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+7 more)

### Community 100 - "Accepted limits in 1.0"
Cohesion: 0.22
Nodes (8): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Security, Upgrade

### Community 101 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 102 - "sync.Mutex"
Cohesion: 0.22
Nodes (5): IssuerKeys, Service, audiences(), contextLock(), commentServer

### Community 103 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 104 - "store.Workspace"
Cohesion: 0.04
Nodes (25): jobStub, workspaceStub, policySummary, statusQuerier, isCancelledStatus(), environmentMap(), branchTip(), configuredBranchName() (+17 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "context.Context"
Cohesion: 0.01
Nodes (62): globalVarStub, replay, sshAgentStub, fakeStore, versionQuerier, createTestProject(), createTestWorkspace(), CreateSteps() (+54 more)

### Community 107 - "storage.Backend"
Cohesion: 0.11
Nodes (9): Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, memoryBackend, cleanKey(), TestCleanKey(), isS3NotFound() (+1 more)

### Community 108 - "ResourceIdentifier"
Cohesion: 0.29
Nodes (6): RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 110 - "releases.go"
Cohesion: 0.27
Nodes (9): effectivePort(), Handler(), marshalReleases(), nextPageURL(), sameOrigin(), withGithubPerPage(), writeIndex(), Deps (+1 more)

### Community 114 - "os/exec.Cmd"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 115 - ".getContext"
Cohesion: 0.23
Nodes (7): applyStepStatus(), sanitizeContextDocument(), sanitizeContextNode(), isTerminal(), writeEndEvent(), writeLiveEvent(), liveEvent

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

### Community 120 - "retention/retention_test.go"
Cohesion: 0.27
Nodes (7): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Sweeper, sweepStorage

### Community 122 - "notificationSendAPI"
Cohesion: 0.14
Nodes (23): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+15 more)

### Community 123 - "applyChangesFromLog"
Cohesion: 0.27
Nodes (13): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+5 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.08
Nodes (3): stubLists, scopeIDs(), ListSpec

### Community 127 - "fakeStore"
Cohesion: 0.11
Nodes (21): JobQueue, stubJobQueue, EvaluationRequest, EvaluationStore, fakeQueue, JobQueue, DispatchEvaluation(), failEvaluationJob() (+13 more)

### Community 128 - "NewShared"
Cohesion: 0.16
Nodes (22): TestContractDiscoveryAndPing(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery(), TestDiscovery(), TestDiscoveryWithTerraformLogin(), TestRegistryDiscovery() (+14 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.40
Nodes (5): on, push, release, tags, types

### Community 139 - ".Sweep"
Cohesion: 0.23
Nodes (6): testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), Store, stubStore, Sweeper

### Community 141 - "with"
Cohesion: 0.11
Nodes (19): with, build-args, cache, cache-from, cache-to, context, file, go-version-file (+11 more)

### Community 142 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 143 - ".syncWebhook"
Cohesion: 0.09
Nodes (8): atomicOperation, webhookEventAttrs, webhookSyncRef, strPtr(), strValue(), isWebhookAtomicHref(), parseWebhookHref(), NormalizeRepository()

### Community 144 - "github.com/aminbenmansour/terrakube-go/internal/store.Project"
Cohesion: 0.17
Nodes (5): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow()

### Community 147 - "newStubStore"
Cohesion: 0.15
Nodes (42): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+34 more)

### Community 149 - "streamEvents"
Cohesion: 0.24
Nodes (5): SubscriptionResolver, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 150 - "tarGzEntries"
Cohesion: 0.29
Nodes (10): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+2 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "policyStub"
Cohesion: 0.03
Nodes (13): policyStub, addressQuerier, emptyPolicyStore(), Store, sweepStore, CreateRepoWebhookDeliveryParams, IssueCliAuthCodeParams, ListActivePolicyExemptionsParams (+5 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "vcs/vcs.go"
Cohesion: 0.10
Nodes (19): newAzure(), newBitbucket(), TestProviderForRefusesALoopbackAPIURL(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), baseURL(), optional(), providerError() (+11 more)

### Community 157 - "vcsDiscoveryAPI"
Cohesion: 0.39
Nodes (9): decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGitHubAppUsesTheStoredAppID(), TestVCSDiscoveryGroups(), TestVCSDiscoveryRejectsBadRequests(), TestVCSDiscoveryRepositoriesAndBranches(), TestVCSDiscoveryTestConnection() (+1 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.10
Nodes (36): configuredBranch(), jobDestroys(), runBranchRefusal(), shortRef(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse() (+28 more)

### Community 159 - "newDispatcher"
Cohesion: 0.33
Nodes (8): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling()

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "bitbucket"
Cohesion: 0.21
Nodes (7): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), ownerAndRepo(), bitbucket, WebhookSpec

### Community 163 - "Attr"
Cohesion: 0.43
Nodes (5): exists(), likePattern(), relate(), Attr, Kind

### Community 164 - "sync.Mutex"
Cohesion: 0.20
Nodes (11): strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace(), TestTickSkipsLockedWorkspaceAndUnparseableCron() (+3 more)

### Community 165 - "registryStub"
Cohesion: 0.03
Nodes (11): registryStub, relationshipRows(), filterVersions(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), emptyRegistryStore() (+3 more)

### Community 167 - "backendconfig.go"
Cohesion: 0.43
Nodes (5): envWord, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments()

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (22): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+14 more)

### Community 169 - "TeamToken"
Cohesion: 0.08
Nodes (16): contains(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser() (+8 more)

### Community 170 - "parseContextPatch"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 171 - "jobContextResponse"
Cohesion: 0.29
Nodes (6): cachedOutputs, jobContextResponse, noChangePlan, policyEvaluationContext, structuredOutputStatus, terraformOutput

### Community 172 - "jwkKey"
Cohesion: 0.40
Nodes (4): decodeJWKPart(), ecCurve(), jwkKey(), rsaPublicKey()

### Community 174 - "tagStub"
Cohesion: 0.06
Nodes (5): tagStub, parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 175 - "vcsTestAPI"
Cohesion: 0.60
Nodes (5): newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 176 - "assertSameDocumentShape"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 178 - "addDestination"
Cohesion: 0.33
Nodes (15): addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+7 more)

### Community 179 - "Metrics"
Cohesion: 0.10
Nodes (7): metricsSource, Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "store.Organization"
Cohesion: 0.05
Nodes (5): collectionStub, missingOrganizationStub, Collection, Item, Reference

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 195 - "CliAuthSession"
Cohesion: 0.08
Nodes (14): fakeStore, Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value() (+6 more)

### Community 197 - "fakeStore"
Cohesion: 0.05
Nodes (53): policySetChildren, parseInclude(), parseList(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+45 more)

### Community 199 - "teamStub"
Cohesion: 0.33
Nodes (7): permissions, permissions, contents, id-token, packages, permissions, permissions

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 204 - "resolver"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 211 - "ProjectAccess"
Cohesion: 0.09
Nodes (14): AccessTokenStore, Deps, fakeAccessTokenStore, contains(), ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace() (+6 more)

### Community 215 - "ListSpec"
Cohesion: 0.16
Nodes (9): parseActionFilter(), TestParseActionFilter(), Parse(), dump(), TestParse(), TestParseRejects(), And, Or (+1 more)

### Community 219 - "time.Time"
Cohesion: 0.12
Nodes (17): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+9 more)

### Community 226 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 228 - "run"
Cohesion: 0.04
Nodes (94): main(), run(), connect(), main(), run(), main(), run(), main() (+86 more)

### Community 230 - "federatedStub"
Cohesion: 0.17
Nodes (6): federatedStub, authorized(), claimsMatch(), claimValueMatches(), CreateFederatedClaimParams, UpdateFederatedClaimParams

### Community 231 - "github.com/aminbenmansour/terrakube-go/internal/store.Step"
Cohesion: 0.13
Nodes (8): captureSteps(), jobAddressArguments(), TestJobAddressArguments(), TestJobAddressArgumentsWithoutRows(), TestRedactorPrefersLongestValue(), TestRedactorReplacesSensitiveValues(), newRedactor(), baseEnvironment()

### Community 237 - "jobs"
Cohesion: 0.33
Nodes (6): runs-on, jobs, image-scan, ui-e2e, runs-on, timeout-minutes

### Community 241 - "API"
Cohesion: 0.05
Nodes (19): API, authorization, writeAccessTokenJSON(), param(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail(), withAuthorization() (+11 more)

### Community 242 - "Dispatcher"
Cohesion: 0.13
Nodes (16): TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch(), connectionFor(), formatApply(), formatPlan(), jobURL(), readStep(), statusIcon() (+8 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 253 - "Event"
Cohesion: 0.29
Nodes (3): busEvents, fakeEvents, Bus

### Community 256 - "vcs/status_test.go"
Cohesion: 0.20
Nodes (10): retryableCommitStatus(), SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError() (+2 more)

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
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 265 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 267 - "log/slog.Logger"
Cohesion: 0.09
Nodes (27): shutdownTelemetryWith(), formatOldKeys(), logReport(), isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule() (+19 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "backup.go"
Cohesion: 0.15
Nodes (22): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+14 more)

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.07
Nodes (39): fakeHooks, jwksServer, dexFixture, oidcServer, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2() (+31 more)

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

### Community 282 - ".scriptEnvironment"
Cohesion: 0.11
Nodes (21): preparedWorkspace, toolsPaths, TestSanitizeGitURL(), mergeEnvironment(), environmentValue(), scriptBranch(), scriptSource(), bashToolsPath() (+13 more)

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 287 - "dispatcherStore"
Cohesion: 0.31
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+2 more)

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 292 - "BuildPayload"
Cohesion: 0.20
Nodes (27): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+19 more)

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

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

### Community 348 - "Handler"
Cohesion: 0.32
Nodes (3): internalMayRead(), TestInternalMayRead(), Handler

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 832 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **70 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `context.Context` to `rotateValue`, `run`, `Handler`, `stubQuerier`, `log/slog.Logger`, `stubQuerier`, `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `Dispatcher`, `github.com/aminbenmansour/terrakube-go/internal/store.Globalvar`, `Dispatcher`, `New`, `New`, `policyStub`, `api/main.go`, `store.Team`, `registryStub`, `TeamToken`, `newRegistryStub`, `deliver.go`, `tagStub`, `vcsTestAPI`, `newTestAPIWithQueue`, `Metrics`, `testing.T`, `Pat`, `fakeQuerier`, `store.Organization`, `Schedule`, `CliAuthSession`, `github.com/aminbenmansour/terrakube-go/internal/storage.Backend`, `fakeStore`, `store.Federated`, `CreateHistoryParams`, `ProjectAccess`, `newTestExecutor`, `Action`, `Access`, `run`, `federatedStub`, `github.com/aminbenmansour/terrakube-go/internal/store.Step`, `store.Workspace`, `Dispatcher`, `.CreateContent`, `notificationSendAPI`, `fakeStore`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.05791335101679929 - nodes in this community are weakly interconnected._
- **Why does `API` connect `API` to `WriteError`, `fakeStore`, `Handler`, `registryStub`, `.syncWebhook`, `ProjectAccess`, `net/http.Request`, `api/main.go`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.0485573971761817 - nodes in this community are weakly interconnected._
- **Why does `API` connect `net/http.ResponseWriter` to `api/main.go`, `github.com/aminbenmansour/terrakube-go/internal/storage.Backend`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `rotateValue` be split into smaller, more focused modules?**
  _Cohesion score 0.10420168067226891 - nodes in this community are weakly interconnected._