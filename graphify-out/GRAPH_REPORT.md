# Graph Report - terrakube-go  (2026-12-19)

## Corpus Check
- 854 files · ~536,807 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 24 file(s) not represented in the graph (top: .graphql 10, (none) 7, .example 1)

## Summary
- 8177 nodes · 40799 edges · 300 communities (219 shown, 81 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 6001 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `c04c7bcf`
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
- unknownAttrStub
- clilogin/handler.go
- newFixture
- .accept
- importerStubStore
- stubQuerier
- github.com/aminbenmansour/terrakube-go/internal/store.Vc
- jobs
- Cipher
- NewCipher
- net/http.Request
- Flags
- New
- sqlc Generation Config
- New
- sync.Mutex
- upstreamCapture
- Executor
- Dispatcher
- Local Dev Services Script
- Compose Build Configuration
- Compose Environment Settings
- Postgres Compose Service
- api/main.go
- .ListTeamsByOrganizationAndNames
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
- .QueryRow
- nestedStub
- .privateExtensionVariables
- sshAgentStub
- github_app_test.go
- Go Module Definition
- generated.go
- testing.T
- Pat
- executor-e2e.sh
- tfe_test.go
- API
- store.Variable
- package.json
- Contributing Guide
- idsFrom
- jobs
- .resolveImportCommands
- grantsAPI
- dex-config.yaml
- generated.go
- fakeStore
- backup.go
- models
- New
- store.Globalvar
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- store.Organization
- inspect.go
- github.com/aminbenmansour/terrakube-go/internal/store.Organization
- .Verify
- organization
- context.Context
- graphql/models.go
- Threat model
- auth.Identity
- BuildPayload
- loadPage
- REST contract, captured from upstream
- getJSON
- pat.py
- Secret key rotation — design
- newTestExecutor
- newService
- newTestService
- loadPage
- Upgrading and version support
- Action
- Handler
- .unmarshalOString2ᚕᚖstring
- resolver
- Service
- literal.go
- deliver_test.go
- Accepted limits in 1.0
- runTriggerAPI
- releases_test.go
- Secret encryption at rest — design
- store.Job
- store.Querier
- Handler
- github.com/99designs/gqlgen/graphql.Marshaler
- ui-rest-inventory.sh
- releases.go
- fake-terraform.sh
- process_other.go
- Job
- store.WorkspaceRunTrigger
- steps
- publish
- ui-smoke.sh
- .___Field
- PolicySetParameter
- notificationSendAPI
- .___Directive
- capture.sh
- 0008_action.sql
- listQuery
- fakeStore
- NewShared
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- reader
- New
- with
- inspect_test.go
- .syncWebhook
- store.Module
- tfcClient
- ._Template
- newStubStore
- Resolver
- Resolver
- TestSetupExportsOneTraceAcrossAQueueHop
- 0005_graphql_entities.sql
- PolicyAttachment
- 0029_provider_module.sql
- vcs
- Repository
- .Sweep
- jobflow_test.go
- Service
- 0030_policy.sql
- io.Reader
- page
- parseHCLItems
- registryStub
- jobflow.Step
- jsonapi.RequestData
- artifacts.go
- TeamToken
- io.ReadCloser
- New
- New
- transientError
- newService
- page
- assertSameDocumentShape
- .WorkspaceNameTaken
- notification/payload.go
- Metrics
- Threat model
- memStorage
- writePermissionDenied
- .marshalOBoolean2bool
- Local
- policy_evaluation
- address
- S3
- newImporterTestServer
- streamEvents
- Locker
- RSQL filters in SQL — design
- importer_client.go
- CliAuthSession
- jobVariableArguments
- .ListOrganizationIDsByGroupNames
- bitbucket
- .PublishCapped
- 0009_collection.sql
- branchRestrictionRefusal
- Agent
- .Stat
- ui_test.go
- Federated
- relationshipRows
- New
- dispatcherStore
- encryptedStore
- memoryBackend
- matchPaths
- store.WebhookEvent
- TestContentIDFromSource
- authorized
- parseResumeID
- .Decrypt
- importerHandler
- github.com/aminbenmansour/terrakube-go/internal/store.Template
- Service
- PolicyExemption
- IdentityFromContext
- log/slog.Logger
- workspace_run_trigger
- webhook
- store.Access
- Event
- NotificationConfigurationConnection
- vcs/status_test.go
- .listVCSRepositories
- New
- provider-acceptance.sh
- provider-acceptance
- PolicyEvaluation
- 0016_cli_auth_session.sql
- 0031_federated.sql
- newJWKSServer
- steps
- memStorage
- with
- steps
- content
- Runbook
- schedule
- image
- postgres
- 0028_team_token.sql
- env
- fakeStore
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
- stubQuerier
- Refresher
- .WorkspaceNameTaken
- backup.sh
- restore.sh
- minio
- .CountEnabledRunTriggersBySource
- github.com/aminbenmansour/terrakube-go/internal/store.Workspace

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Querier` - 418 edges
3. `Queries` - 381 edges
4. `API` - 366 edges
5. `New()` - 211 edges
6. `stubQuerier` - 205 edges
7. `WriteError()` - 205 edges
8. `param()` - 119 edges
9. `ParseFieldsets()` - 111 edges
10. `Executor` - 102 edges

## Surprising Connections (you probably didn't know these)
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go
- `RBAC: permission resolution and `/access-token/v1` Implementation Plan` --references--> `Flags`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go
- `Task 3: `/access-token/v1` permission endpoints` --references--> `Permissions`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go
- `Store boundary` --references--> `Cipher`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-encryption-design.md → internal/secretstore/cipher.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (300 total, 81 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (31): RelationshipIdentifier(), BlockingReason(), configurationVersionResource(), parseWorkspaceQuery(), approvalGateStatus(), failedJobStatus(), parseRunID(), stepStatusTFE() (+23 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.23
Nodes (9): Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, Internal Executor JWT, State Backend /tfstate/v1, State Storage Key Layout, TFE API /remote/tfe/v2/, Milestone Roadmap (M0-M6) (+1 more)

### Community 3 - ".Query"
Cohesion: 0.13
Nodes (26): Config, Task 2: Serve archived logs from `/tfoutput/v1`, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envInt64Zero() (+18 more)

### Community 4 - "run"
Cohesion: 0.06
Nodes (7): stubLists, exists(), likePattern(), relate(), Attr, Kind, ListSpec

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "Handler"
Cohesion: 0.07
Nodes (8): API, New(), param(), parseList(), unknownCollection(), federatedNotBlank(), ParseFieldsets(), WriteCollection()

### Community 8 - "clilogin/handler.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): DecodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - ".accept"
Cohesion: 0.07
Nodes (45): prBranchAllowed(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID(), nonEmptyPtr(), runActor() (+37 more)

### Community 12 - "stubQuerier"
Cohesion: 0.02
Nodes (6): stubQuerier, captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow()

### Community 13 - "github.com/aminbenmansour/terrakube-go/internal/store.Vc"
Cohesion: 0.06
Nodes (10): stringValue(), vcsConnection(), policyStatus(), stringOrEmpty(), vcsGitUsername(), withGitConfig(), RepositoryToken(), TestRepositoryTokenReturnsTheStoredToken() (+2 more)

### Community 14 - "jobs"
Cohesion: 0.17
Nodes (11): runs-on, timeout-minutes, jobs, console-e2e, name, on, pull_request, push (+3 more)

### Community 15 - "Cipher"
Cohesion: 0.06
Nodes (72): atomicFailureContainer, TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts() (+64 more)

### Community 16 - "NewCipher"
Cohesion: 0.04
Nodes (101): main(), run(), main(), run(), main(), run(), formatOldKeys(), logReport() (+93 more)

### Community 17 - "net/http.Request"
Cohesion: 0.05
Nodes (76): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+68 more)

### Community 18 - "Flags"
Cohesion: 0.31
Nodes (18): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+10 more)

### Community 19 - "New"
Cohesion: 0.05
Nodes (77): pageMeta, parseActionFilter(), TestParseActionFilter(), newTestAPI(), TestCreateOrganizationRequiresName(), TestGetOrganizationNotFound(), TestListOrganizationsJSONAPI(), TestMalformedIDIsBadRequest() (+69 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 22 - "sync.Mutex"
Cohesion: 0.05
Nodes (11): historyStub, artifactStore, cancelRunStore, historyStub, reliabilityStore, versionCache, versionIndex, GetHistoryByJobReferenceParams (+3 more)

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "Executor"
Cohesion: 0.07
Nodes (13): waitFor(), fakeQueue, JobQueue, envDuration(), TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), waitOrDone(), TestCleanupStaleWorkspaces() (+5 more)

### Community 25 - "Dispatcher"
Cohesion: 0.29
Nodes (4): backoff(), strptr(), TestBackoffGrowsAndCaps(), Dispatcher

### Community 26 - "Local Dev Services Script"
Cohesion: 0.28
Nodes (10): container_exists(), down(), ensure_network(), ensure_volume(), dev-services.sh script, status(), up(), wipe() (+2 more)

### Community 27 - "Compose Build Configuration"
Cohesion: 0.25
Nodes (8): build, ports, profiles, SERVICE, args, context, dockerfile, api

### Community 28 - "Compose Environment Settings"
Cohesion: 0.25
Nodes (8): environment, TERRAKUBE_DATABASE_URL, TERRAKUBE_ENV, TERRAKUBE_LOG_LEVEL, TERRAKUBE_PUBLIC_URL, TERRAKUBE_REDIS_URL, TERRAKUBE_STORAGE_LOCAL_PATH, TERRAKUBE_STORAGE_TYPE

### Community 29 - "Postgres Compose Service"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, environment, image, ports, volumes, postgres

### Community 30 - "api/main.go"
Cohesion: 0.09
Nodes (61): agentAttrs, atomicErrorContainer, atomicErrorItem, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest (+53 more)

### Community 31 - ".ListTeamsByOrganizationAndNames"
Cohesion: 0.11
Nodes (6): AccessTokenStore, teamStub, contains(), newTeamStub(), TestTeamJSONAPI(), contains()

### Community 32 - "config.yaml"
Cohesion: 0.10
Nodes (20): enablePasswordDB, issuer, oauth2, skipApprovalScreen, staticClients, id, name, public (+12 more)

### Community 33 - "OpenTofu State Conformance"
Cohesion: 0.25
Nodes (6): tofu-state-conformance.sh script, TF_HTTP_PASSWORD, TF_HTTP_USERNAME, TF_IN_AUTOMATION, TF_LOG, TF_LOG_PATH

### Community 34 - "Compose Project Definition"
Cohesion: 0.29
Nodes (6): name, services, volumes, minio-data, postgres-data, redis-data

### Community 35 - "Compose Healthchecks"
Cohesion: 0.53
Nodes (6): interval, retries, test, timeout, healthcheck, healthcheck

### Community 36 - "Compose Service Dependencies"
Cohesion: 0.40
Nodes (5): depends_on, postgres, redis, condition, condition

### Community 37 - "Compatibility Contract"
Cohesion: 0.24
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
Cohesion: 0.11
Nodes (30): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+22 more)

### Community 45 - ".QueryRow"
Cohesion: 0.02
Nodes (12): globalVarStub, migrateStub, policyCheckOutput(), GetJobByWorkspaceAndTriggerParams, GetPolicyEvaluationByJobAndStepParams, Globalvar, MigrateWorkspaceParams, PolicyEvaluation (+4 more)

### Community 46 - "nestedStub"
Cohesion: 0.09
Nodes (5): nestedStub, dynamicStore, variableStore, workspaceAuthStore, flowInputs()

### Community 47 - ".privateExtensionVariables"
Cohesion: 0.16
Nodes (18): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+10 more)

### Community 49 - "github_app_test.go"
Cohesion: 0.07
Nodes (44): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments() (+36 more)

### Community 51 - "generated.go"
Cohesion: 0.09
Nodes (4): DirectiveRoot, Document(), TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 52 - "testing.T"
Cohesion: 0.01
Nodes (230): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+222 more)

### Community 53 - "Pat"
Cohesion: 0.10
Nodes (9): staticVerifier, stringPtr(), stringSlice(), staticVerifier, fakeStore, Service, Store, Pat (+1 more)

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "tfe_test.go"
Cohesion: 0.05
Nodes (79): NewCodeVerifier(), TestConsentPageEscapesAndShowsLimits(), TestNewCodeVerifier(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect(), assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope() (+71 more)

### Community 56 - "API"
Cohesion: 0.08
Nodes (19): runTriggerStub, addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+11 more)

### Community 57 - "store.Variable"
Cohesion: 0.03
Nodes (16): callbackStub, proxyStub, refreshStub, VCSRefresher, Locker, policyNotifyStore, vcsStub, oauthCallbackURL() (+8 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.24
Nodes (10): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+2 more)

### Community 60 - "idsFrom"
Cohesion: 0.17
Nodes (4): organizationScope(), TestOrganizationScope(), idsFrom(), projectEdges()

### Community 61 - "jobs"
Cohesion: 0.14
Nodes (17): if, permissions, runs-on, if, permissions, runs-on, jobs, chart (+9 more)

### Community 62 - ".resolveImportCommands"
Cohesion: 0.08
Nodes (27): gitConfig, toolsPaths, TestGitSourceDetection(), TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch() (+19 more)

### Community 63 - "grantsAPI"
Cohesion: 0.11
Nodes (23): cliBuild, cliRelease, constraintTerm, assetBuild(), checksum(), compareVersions(), constraintTerms(), download() (+15 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 65 - "generated.go"
Cohesion: 0.11
Nodes (46): writeJSON(), NewVCSRefresher(), TestVCSRefresherMarksErrorWithoutLeakingSecrets(), TestVCSRefresherRenewsDueToken(), TestGitHubAppCommentReactionUsesInstallationToken(), appConnection(), appKey(), requireAppJWT() (+38 more)

### Community 66 - "fakeStore"
Cohesion: 0.10
Nodes (13): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), requestLogger(), Extract(), Inject(), exportedSpans() (+5 more)

### Community 67 - "backup.go"
Cohesion: 0.02
Nodes (24): AccessConnection, AccessEdge, ComplexityRoot, JobConnection, JobEdge, NotificationConfigurationConnection, NotificationConfigurationEdge, NotificationTriggerConnection (+16 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "New"
Cohesion: 0.17
Nodes (27): discoveryStub, authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), jobVarsBody() (+19 more)

### Community 70 - "store.Globalvar"
Cohesion: 0.11
Nodes (18): Claims, Type, ClaimsFromContext(), Classify(), runnerClaims(), outputOf(), stepOf(), writeData() (+10 more)

### Community 71 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.09
Nodes (24): LogPublisher, logSink, policyResult, policySummary, policyViolation, redactor, environmentMap(), TestLogSinkSplitsLinesAndKeepsTail() (+16 more)

### Community 72 - "store.Organization"
Cohesion: 0.16
Nodes (7): missingOrganizationStub, providerWarnings(), validRegistryIdentifier(), validRegistryVersion(), stringValue(), organizationPermissions(), organizationResource()

### Community 73 - "inspect.go"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 75 - ".Verify"
Cohesion: 0.17
Nodes (13): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromAccess(), FlagsFromProjectAccess(), FlagsFromTeam() (+5 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 78 - "context.Context"
Cohesion: 0.01
Nodes (101): vcsStub, fakeStore, Store, Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope (+93 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "Threat model"
Cohesion: 0.18
Nodes (8): rewriteTransport, importerPort(), sameOrigin(), effectivePort(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 81 - "auth.Identity"
Cohesion: 0.08
Nodes (17): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+9 more)

### Community 82 - "BuildPayload"
Cohesion: 0.06
Nodes (52): envWord, Literal, reader, backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), TestWriteRunVariablesFileIsSortedPrivateAndReplaced() (+44 more)

### Community 83 - "loadPage"
Cohesion: 0.16
Nodes (7): collectionSpec, DB, failingDB, listArgs, afterString(), loadPage(), parsePage()

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "getJSON"
Cohesion: 0.14
Nodes (10): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), getJSON(), azure, azureRepo, BranchPage (+2 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Secret key rotation — design"
Cohesion: 0.29
Nodes (6): proxyHTTPClient(), Dial(), stubResolver(), TestDialPinsTheResolvedAddress(), TestDialRefusesAnAddressThePolicyBlocks(), TestDialUsesAnIPLiteralDirectly()

### Community 88 - "newTestExecutor"
Cohesion: 0.13
Nodes (17): newFakeLocker(), TestHandleReleasesTheJobLock(), TestHandleSkipsAJobHeldByAnotherExecutor(), TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown() (+9 more)

### Community 89 - "newService"
Cohesion: 0.21
Nodes (14): New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp(), TestDeleteEnforcesOwnership() (+6 more)

### Community 90 - "newTestService"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 91 - "loadPage"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 92 - "Upgrading and version support"
Cohesion: 0.14
Nodes (12): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Support matrix, Upgrade from v0.5.0, Upgrade from v1.0.0 (+4 more)

### Community 93 - "Action"
Cohesion: 0.03
Nodes (16): registryStub, buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), emptyRegistryStore(), CreateModuleParams, CreateModuleVersionParams (+8 more)

### Community 94 - "Handler"
Cohesion: 0.13
Nodes (14): TestWorkspaceLockExemptsItsOwnPRApplyRun(), workspaceBlocksDispatch(), connectionFor(), formatApply(), formatPlan(), jobURL(), statusIcon(), strValue() (+6 more)

### Community 95 - ".unmarshalOString2ᚕᚖstring"
Cohesion: 0.19
Nodes (17): AuthorizeRequest, ChallengeS256(), TestPKCEMatchesTheRFCVector(), VerifyS256(), NewService(), codeFromLocation(), newFakeStore(), newTestService() (+9 more)

### Community 96 - "resolver"
Cohesion: 0.16
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 97 - "Service"
Cohesion: 0.07
Nodes (11): Dispatcher, EvaluationRequest, EvaluationStore, fakeStore, Store, DispatchEvaluation(), failEvaluationJob(), strptr() (+3 more)

### Community 98 - "literal.go"
Cohesion: 0.30
Nodes (14): roundTripFunc, proxyRequest(), proxyStubQuerier(), proxyTestAPI(), TestProxyAllowsProjectAccessAndRejectsMissingWorkspace(), TestProxyBlocksSensitiveVariableInURL(), TestProxyBlocksSSRFDestination(), TestProxyDoesNotFollowRedirects() (+6 more)

### Community 99 - "deliver_test.go"
Cohesion: 0.25
Nodes (16): deliveryError(), stringPtr(), TestDeliverDoesNotFollowRedirects(), testDeliverer(), TestDeliverIgnoresMalformedRetryAfter(), TestDeliverNetworkErrorIsRetryableAndHidesTheURL(), TestDeliverParsesHTTPDateRetryAfter(), TestDeliverPostsPayload() (+8 more)

### Community 100 - "Accepted limits in 1.0"
Cohesion: 0.25
Nodes (7): Accepted limits in 1.x, API shape, Authentication, Executor and VCS, Operations, Resource fields, Upgrade

### Community 101 - "runTriggerAPI"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 102 - "releases_test.go"
Cohesion: 0.29
Nodes (13): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+5 more)

### Community 103 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 104 - "store.Job"
Cohesion: 0.25
Nodes (8): importerHandler, importerBlockedIP(), requireTFCHeaders(), writeImporterJSON(), writeImporterPlain(), writeImporterRateLimit(), blockedAddress(), TestBlockedAddressRanges()

### Community 106 - "store.Querier"
Cohesion: 0.04
Nodes (14): policyStub, emptyPolicyStore(), CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, PolicyAttachment (+6 more)

### Community 107 - "Handler"
Cohesion: 0.05
Nodes (54): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+46 more)

### Community 108 - "github.com/99designs/gqlgen/graphql.Marshaler"
Cohesion: 0.05
Nodes (46): main(), run(), Task 3: `/access-token/v1` permission endpoints, handler, NewAccessToken(), requireUUIDParams(), NewDoc(), NewImporter() (+38 more)

### Community 110 - "releases.go"
Cohesion: 0.13
Nodes (24): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect() (+16 more)

### Community 114 - "process_other.go"
Cohesion: 0.25
Nodes (4): configureProcessGroup(), killProcessGroup(), configureProcessGroup(), killProcessGroup()

### Community 115 - "Job"
Cohesion: 0.14
Nodes (12): importerSensitiveVariable, importerWorkspaceRequest, tfcClient, normalizeStateText(), derefString(), importerEscapeHTML(), importerCollectionsLinkError(), importerJSONStateWarning() (+4 more)

### Community 116 - "store.WorkspaceRunTrigger"
Cohesion: 0.11
Nodes (5): fakeStats, Metrics, StatsSource, DeliveryMetrics, deliveryRecorder

### Community 117 - "steps"
Cohesion: 0.31
Nodes (11): steps, steps, GH_TOKEN, SSH_KEY, steps, steps, env, id (+3 more)

### Community 118 - "publish"
Cohesion: 0.22
Nodes (9): dockerfile, service, publish, include, if, needs, runs-on, strategy (+1 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - ".___Field"
Cohesion: 0.20
Nodes (11): strptr(), derefName(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSeedsTheTemplateFlow(), TestTickSkipsDeletedWorkspace(), TestTickSkipsLockedWorkspaceAndUnparseableCron() (+3 more)

### Community 122 - "notificationSendAPI"
Cohesion: 0.13
Nodes (25): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+17 more)

### Community 123 - ".___Directive"
Cohesion: 0.33
Nodes (4): Terrakube Compatibility Skill, GraphQL UI Requirement, GraphQL and Subscription UI Contract, Open Compatibility Questions

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "listQuery"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 127 - "fakeStore"
Cohesion: 0.16
Nodes (14): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue (+6 more)

### Community 128 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.25
Nodes (7): name, on, push, release, permissions, tags, types

### Community 139 - "reader"
Cohesion: 0.13
Nodes (7): Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 4: End-to-end coverage, docs and graph, PrefixMove

### Community 140 - "New"
Cohesion: 0.18
Nodes (19): New(), discardLogger(), logsBody(), mounted(), postLogs(), TestAppendLogsAcceptsAnEmptyRequestAndRejectsMalformedJSON(), TestAppendLogsCapsEachLineAtTheConfiguredBytes(), TestAppendLogsRejectsBodiesOverTheLimit() (+11 more)

### Community 141 - "with"
Cohesion: 0.09
Nodes (23): with, build-args, bun-version, cache, cache-from, cache-to, context, file (+15 more)

### Community 142 - "inspect_test.go"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 143 - ".syncWebhook"
Cohesion: 0.08
Nodes (11): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicOperationCode(), atomicWorkspaceHref(), isAtomicRequest(), sharedWebhookProvider(), vcsConnection() (+3 more)

### Community 144 - "store.Module"
Cohesion: 0.05
Nodes (60): notificationConfigurationRelationships, policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource() (+52 more)

### Community 145 - "tfcClient"
Cohesion: 0.17
Nodes (9): awsSessionTags(), extractVaultToken(), loadPrivateKey(), loadPublicKey(), pemOrRawDER(), sanitizeTag(), Config, Job (+1 more)

### Community 146 - "._Template"
Cohesion: 0.24
Nodes (8): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON()

### Community 147 - "newStubStore"
Cohesion: 0.14
Nodes (43): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+35 more)

### Community 150 - "Resolver"
Cohesion: 0.14
Nodes (8): NotificationConfigurationResolver, OrganizationResolver, ProjectResolver, QueryResolver, Resolver, ResolverRoot, WorkspaceResolver, TestOwnerRule()

### Community 151 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.21
Nodes (17): zipNames(), InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge() (+9 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "PolicyAttachment"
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

### Community 157 - ".Sweep"
Cohesion: 0.23
Nodes (6): testLogger(), TestSweepSkipsARunItCannotRoute(), TestSweepWakesADecidedRunOnItsAgentStream(), Store, stubStore, Sweeper

### Community 158 - "jobflow_test.go"
Cohesion: 0.16
Nodes (27): configuredBranch(), jobDestroys(), runBranchRefusal(), shortRef(), AppliesWithoutApproval(), IsPlanOnly(), Parse(), TemplateDestroys() (+19 more)

### Community 159 - "Service"
Cohesion: 0.16
Nodes (9): Service, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value(), randomToken(), sanitizeName() (+1 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 163 - "page"
Cohesion: 0.29
Nodes (9): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), templateEdges(), workspaceEdges() (+1 more)

### Community 166 - "jobflow.Step"
Cohesion: 0.21
Nodes (9): DefaultSteps(), ParseCommands(), Seed(), TestParseCommands(), TestSeed(), YamlErrorStep(), commandYAML, ImportCommands (+1 more)

### Community 167 - "jsonapi.RequestData"
Cohesion: 0.23
Nodes (10): DecodeAttributes(), RelationshipIdentifiers(), RelationshipList(), TestRelationshipIdentifiers(), identifierStringAttribute(), validateTagBindings(), workspaceTagBindings(), RequestRelationship (+2 more)

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (22): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+14 more)

### Community 169 - "TeamToken"
Cohesion: 0.13
Nodes (8): contains(), New(), stringPtr(), stringSlice(), TeamToken, fakeStore, Service, Store

### Community 171 - "New"
Cohesion: 0.03
Nodes (108): Task 3: Record the state URL and fail on history errors, busEvents, migratePath(), migrateRequest(), migrateTestAPI(), newMigrateStub(), TestMigrateFailureResponses(), TestMigrateIgnoresStorageFailures() (+100 more)

### Community 172 - "New"
Cohesion: 0.40
Nodes (10): New(), credential(), newOIDCServer(), stringPtr(), TestVerifyCollectsEveryMatchingCredential(), TestVerifyMatchesAnyAudienceAndCollectionClaims(), TestVerifyRejectsABadSignature(), TestVerifyRejectsUnknownOrMismatchedCredentials() (+2 more)

### Community 174 - "newService"
Cohesion: 0.29
Nodes (9): dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret(), TestVerifyRejectsAnExpiredToken() (+1 more)

### Community 175 - "page"
Cohesion: 0.17
Nodes (13): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), strPtr(), testLogger() (+5 more)

### Community 176 - "assertSameDocumentShape"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 177 - ".WorkspaceNameTaken"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 178 - "notification/payload.go"
Cohesion: 0.27
Nodes (12): doGrant(), grantsAPI(), TestGrantsRejectUnknownAttributes(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestProjectNestedInOrganizationIsEditable(), TestWorkspaceAccessCreateDefaults() (+4 more)

### Community 179 - "Metrics"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 181 - "memStorage"
Cohesion: 0.10
Nodes (8): importerStubStorage, failingBackend, newImporterStubStorage(), newMemStorage(), fakeBackend, logBackend, memObject, memStorage

### Community 182 - "writePermissionDenied"
Cohesion: 0.06
Nodes (24): authorization, proxyHandler, proxyVar, writeAccessTokenJSON(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail(), withAuthorization() (+16 more)

### Community 183 - ".marshalOBoolean2bool"
Cohesion: 0.15
Nodes (18): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), MigrateWebhooksV1ToV2(), TestMigrateWebhooksV1ToV2MarksAndCleansUp(), TestMigrateWebhooksV1ToV2RecordsSyncFailure() (+10 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "S3"
Cohesion: 0.25
Nodes (5): cleanKey(), TestCleanKey(), cleanFolderPrefix(), s3CopySource(), S3

### Community 190 - "newImporterTestServer"
Cohesion: 0.23
Nodes (22): newImporterHandler(), doImporterRequest(), newImporterTestServer(), TestImporterCrossOriginRedirectDropsAuthorization(), TestImporterFinalRateLimitPropagates(), TestImporterForbiddenMessages(), TestImporterImportNoStateAndNoCollections(), TestImporterImportWorkspaceEndToEnd() (+14 more)

### Community 191 - "streamEvents"
Cohesion: 0.28
Nodes (5): SubscriptionResolver, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 192 - "Locker"
Cohesion: 0.22
Nodes (5): federatedStub, fakeStore, CreateFederatedClaimParams, FederatedClaim, UpdateFederatedClaimParams

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "importer_client.go"
Cohesion: 0.13
Nodes (19): importerHTTPError, importerRateLimitError, importerSensitiveVariablePreview, importerVarsetSummary, tfcMeta, tfcPagination, tfcStateAttributes, tfcStateVersion (+11 more)

### Community 195 - "CliAuthSession"
Cohesion: 0.31
Nodes (10): dispatcherWith(), newDispatcherFixture(), TestDispatcherDeliversAStoredPolicyPayload(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures() (+2 more)

### Community 196 - "jobVariableArguments"
Cohesion: 0.39
Nodes (9): applyJobVariables(), jobRunVariables(), jobVariableArguments(), jobWithVariables(), TestApplyJobVariablesAsArgumentsLeavesTheEnvAlone(), TestApplyJobVariablesReplacesTheWorkspaceValue(), TestJobVariableArgumentsKeepStructuredValuesOutOfVar(), TestJobVariablesIgnorePlainJobsAndBrokenValues() (+1 more)

### Community 198 - "bitbucket"
Cohesion: 0.18
Nodes (9): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), ownerAndRepo(), bitbucket (+1 more)

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "branchRestrictionRefusal"
Cohesion: 0.32
Nodes (7): matchesConfiguredBranch(), shortBranch(), branchRestrictionRefusal(), firstConfiguredBranch(), planOnlyTemplate(), TestPlanOnlyTemplate(), runSource

### Community 203 - "Agent"
Cohesion: 0.24
Nodes (3): And, Or, parser

### Community 205 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 206 - "Federated"
Cohesion: 0.16
Nodes (6): Service, Store, audiences(), CreateFederatedParams, Federated, UpdateFederatedParams

### Community 208 - "New"
Cohesion: 0.10
Nodes (20): NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken(), TestSampleRefreshesGauges(), key() (+12 more)

### Community 209 - "dispatcherStore"
Cohesion: 0.33
Nodes (4): fakeQueue, publishedBatch, Queue, StreamEntry

### Community 210 - "encryptedStore"
Cohesion: 0.05
Nodes (15): addressQuerier, strPtr(), Dispatcher, dispatcherStore, Store, sweepStore, CreateRepoWebhookDeliveryParams, FailStuckNotificationOutboxParams (+7 more)

### Community 212 - "matchPaths"
Cohesion: 0.50
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 214 - "TestContentIDFromSource"
Cohesion: 0.50
Nodes (4): ptr(), TestContentIDFromSource(), TestFirstFolder(), firstFolder()

### Community 215 - "authorized"
Cohesion: 0.67
Nodes (3): authorized(), claimsMatch(), claimValueMatches()

### Community 216 - "parseResumeID"
Cohesion: 0.67
Nodes (3): parseResumeID(), TestParseResumeID(), validStreamID()

### Community 218 - ".Decrypt"
Cohesion: 0.23
Nodes (3): Dex, Exchanger, fakeDex

### Community 220 - "importerHandler"
Cohesion: 0.29
Nodes (3): fakeLocker, JobLocker, recordingLocker

### Community 221 - "github.com/aminbenmansour/terrakube-go/internal/store.Template"
Cohesion: 0.17
Nodes (5): templateStub, newTemplateStub(), templateTestAPI(), TestTemplateJSONAPI(), TestTemplateRejectsUnknownAttributes()

### Community 235 - "Service"
Cohesion: 0.22
Nodes (6): atomicErrorWriter, atomicErrorDetails(), newAtomicErrorWriter(), writeAtomicFailure(), githubHeaders(), headerValue()

### Community 241 - "IdentityFromContext"
Cohesion: 0.09
Nodes (30): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema() (+22 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.08
Nodes (30): Deps, metricsSource, policyEvalFixture, replay, Validator, shutdownTelemetryWith(), startScheduler(), watchLease() (+22 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 252 - "store.Access"
Cohesion: 0.26
Nodes (6): executable(), normalizeArch(), normalizeOS(), normalizeVersion(), TestNormalizeVersion(), resolver

### Community 253 - "Event"
Cohesion: 0.24
Nodes (3): StatusEvents, fakeEvents, Bus

### Community 255 - "NotificationConfigurationConnection"
Cohesion: 0.05
Nodes (4): collectionStub, Collection, Item, Reference

### Community 256 - "vcs/status_test.go"
Cohesion: 0.42
Nodes (8): SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError(), TestGitLabCommitStatusRetriesTransientErrors()

### Community 258 - ".listVCSRepositories"
Cohesion: 0.25
Nodes (8): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Verified

### Community 260 - "New"
Cohesion: 0.16
Nodes (8): DexValidator, IssuerKeys, contains(), stringSlice(), decodeJWKPart(), ecCurve(), jwkKey(), rsaPublicKey()

### Community 263 - "provider-acceptance.sh"
Cohesion: 0.29
Nodes (6): LC_ALL, provider-acceptance.sh script, terraform_run(), TERRAKUBE_ENDPOINT, TERRAKUBE_TOKEN, TF_IN_AUTOMATION

### Community 265 - "provider-acceptance"
Cohesion: 0.14
Nodes (14): TERRAKUBE_AUTH_TOKEN, TERRAKUBE_DATABASE_URL, TERRAKUBE_REDIS_URL, binary, setup, version, provider-acceptance, include (+6 more)

### Community 269 - "PolicyEvaluation"
Cohesion: 0.09
Nodes (13): nextLink(), splitGitHubRepository(), isDigits(), retryableCommitStatus(), doJSON(), failed(), githubOwnerAndRepo(), github (+5 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.09
Nodes (32): jwksServer, signingKey, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey() (+24 more)

### Community 274 - "steps"
Cohesion: 0.19
Nodes (16): steps, runs-on, steps, runs-on, steps, image-scan, integration, secret-scan (+8 more)

### Community 276 - "memStorage"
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

### Community 300 - "fakeStore"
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

### Community 348 - "stubQuerier"
Cohesion: 0.04
Nodes (9): jobStub, workspaceStub, statusQuerier, isCancelledStatus(), driftSourceJob(), stubQuerier, stubQuerier, workspaceWithTags (+1 more)

### Community 352 - "Refresher"
Cohesion: 0.08
Nodes (32): gitEnv(), redactURL(), setEnv(), shellQuote(), sshGitEnv(), gitEnvValue(), stringPtr(), testLogger() (+24 more)

### Community 357 - ".WorkspaceNameTaken"
Cohesion: 0.22
Nodes (30): New(), contains(), discardLogger(), envValue(), envValueOK(), mustMarshalPKCS8(), newKeyPair(), numericClaim() (+22 more)

### Community 361 - "minio"
Cohesion: 0.40
Nodes (5): command, image, ports, volumes, minio

### Community 373 - ".CountEnabledRunTriggersBySource"
Cohesion: 0.83
Nodes (3): github_app_token, index_app_id_installation_id, index_app_id_owner

### Community 383 - "github.com/aminbenmansour/terrakube-go/internal/store.Workspace"
Cohesion: 0.07
Nodes (37): Executor, preparedWorkspace, applyRefusal(), destroyRefusal(), captureJobs(), captureSteps(), jobAddressArguments(), TestJobAddressArguments() (+29 more)

## Knowledge Gaps
- **19 isolated node(s):** `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN`, `TF_IN_AUTOMATION`, `GQL` (+14 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 826 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **81 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `Handler` to `store.Organization`, `.Verify`, `github.com/99designs/gqlgen/graphql.Marshaler`, `.syncWebhook`, `store.Module`, `net/http.Request`, `log/slog.Logger`, `writePermissionDenied`, `.marshalOBoolean2bool`, `Action`, `api/main.go`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **What connects `LC_ALL`, `TERRAKUBE_ENDPOINT`, `TERRAKUBE_TOKEN` to the rest of the system?**
  _19 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.062385321100917435 - nodes in this community are weakly interconnected._
- **Why does `Querier` connect `context.Context` to `github.com/aminbenmansour/terrakube-go/internal/store.Workspace`, `importerStubStore`, `github.com/aminbenmansour/terrakube-go/internal/store.Vc`, `NewCipher`, `New`, `sync.Mutex`, `api/main.go`, `.ListTeamsByOrganizationAndNames`, `parseHCLItems`, `TeamToken`, `New`, `newRegistryStub`, `.QueryRow`, `nestedStub`, `sshAgentStub`, `testing.T`, `Pat`, `tfe_test.go`, `store.Variable`, `Locker`, `generated.go`, `StringOrInt`, `Federated`, `encryptedStore`, `newTestExecutor`, `stubQuerier`, `Action`, `Handler`, `resolver`, `Service`, `literal.go`, `store.Querier`, `github.com/99designs/gqlgen/graphql.Marshaler`, `IdentityFromContext`, `log/slog.Logger`, `notificationSendAPI`, `NotificationConfigurationConnection`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.02529524260168372 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `NewCipher` to `testing.T`, `api/main.go`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `.Query` be split into smaller, more focused modules?**
  _Cohesion score 0.12643678160919541 - nodes in this community are weakly interconnected._