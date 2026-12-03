# Graph Report - terrakube-go  (2026-12-04)

## Corpus Check
- 710 files · ~356,617 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 6022 nodes · 29472 edges · 251 communities (181 shown, 70 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 4667 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `aa2b3aed`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- hcl.go
- io.Reader
- 0001_core.sql
- collectionStub
- backup.go
- Handler
- newFixture
- New
- inspect.go
- Executor
- jobs
- net/http/httptest.ResponseRecorder
- Vc
- History
- Flags
- newTestAPI
- sqlc Generation Config
- models_gen.go
- New
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- net/http.Request
- payload_test.go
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
- fakeStore
- newRegistryStub
- logSink
- store.ProjectAccess
- Service
- doJSON
- Go Module Definition
- time.Duration
- testing.T
- Pat
- executor-e2e.sh
- federatedStub
- .updateWorkspaceRelationship
- NewCipher
- package.json
- Contributing Guide
- servePolicy
- context.Context
- github.com/99designs/gqlgen/graphql.Marshaler
- Tag
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- Load
- Refresher
- ParseRSQL
- .build
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- graphql/collections.go
- where_test.go
- organization
- Claims
- vcs/vcs.go
- graphql/models.go
- .acquireConfiguration
- Deps
- Secret encryption at rest — design
- Cipher
- REST contract, captured from upstream
- store.Project
- pat.py
- Resolver
- PolicyEvaluation
- upstreamCapture
- store.Access
- ResourceIdentifier
- Kubernetes
- Import and export
- generated.go
- CliAuthSession
- releases_test.go
- parseHCLItems
- environment
- cron.go
- Event
- newTestService
- OrganizationConnection
- TemplateConnection
- Security policy
- newService
- ParsePage
- Globalvar
- ui-rest-inventory.sh
- Permissions
- fake-terraform.sh
- Authenticate
- where.go
- Review Focus
- Schedule
- dispatcherWith
- Rotate
- New
- ui-smoke.sh
- ApplyWorkspaceGrants
- NotificationConfigurationConnection
- authzAPI
- ParseRSQL
- capture.sh
- 0008_action.sql
- ui_test.go
- Review Focus
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- stubPATService
- Template
- steps
- DexValidator
- Job
- newDispatcherFixture
- github_test.go
- API
- rotateValue
- 0005_graphql_entities.sql
- 0029_provider_module.sql
- addDestination
- ui.go
- stubQuerier
- 0030_policy.sql
- runTriggerAPI
- ._Project
- registryStub
- webhook_test.go
- policyStub
- net/http.Handler
- notificationSendAPI
- WorkspaceTagConnection
- Metrics
- transientError
- tarGzEntries
- grantsAPI
- Threat model
- parser
- .server
- stubQuerier
- policy_evaluation
- .PublishCapped
- RSQL filters in SQL — design
- Ssh
- Deps
- 0009_collection.sql
- Secret key rotation — design
- store.Step
- .SetGlobalVariableSecret
- .SetNotificationSecret
- Repository
- .SetSSHKeySecret
- TeamToken
- .SetVariableSecret
- workspace_run_trigger
- webhook
- notification_outbox
- Observability
- loadPage
- M4 run logs and artifacts Implementation Plan
- clilogin/handler_test.go
- Review Focus
- 0016_cli_auth_session.sql
- New
- 0031_federated.sql
- newJWKSServer
- steps
- Team
- getJSON
- with
- Queries
- New
- newTestExecutor
- content
- Runbook
- schedule
- image
- postgres
- 0028_team_token.sql
- integration
- executor-e2e
- stubQuerier
- 0015_pat.sql
- Querier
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
2. `Querier` - 372 edges
3. `Queries` - 335 edges
4. `API` - 321 edges
5. `New()` - 223 edges
6. `WriteError()` - 193 edges
7. `stubQuerier` - 171 edges
8. `param()` - 117 edges
9. `ParseFieldsets()` - 110 edges
10. `Job` - 92 edges

## Surprising Connections (you probably didn't know these)
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go
- `Connection shape` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/ui-operations.md → internal/graphql/models.go
- `RBAC: permission resolution and `/access-token/v1` Implementation Plan` --references--> `Flags`  [INFERRED]
  docs/superpowers/plans/2026-11-24-rbac-permission-resolution.md → internal/rbac/rbac.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (251 total, 70 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.06
Nodes (28): runTriggerStub, runTriggerRBACAPI(), BlockingReason(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), parseRunID(), stepStatusTFE() (+20 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (75): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+67 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "hcl.go"
Cohesion: 0.16
Nodes (18): blockAttributes(), hexCodePoint(), hexDigit(), leadingWhitespace(), TestAcceptsUnquotedAndMixedBlockLabels(), TestBlockAttributesReadRawValuesAndIgnoreNestedBlocks(), TestDeepNestingIsRejected(), TestIndentedHeredocKeepsRelativeIndentation() (+10 more)

### Community 4 - "io.Reader"
Cohesion: 0.06
Nodes (13): cleanupReadCloser, S3, failingBackend, failingKeyBackend, memoryBackend, cleanKey(), pathClean(), TestCleanKey() (+5 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.11
Nodes (25): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, project, project_organization_idx, step (+17 more)

### Community 6 - "collectionStub"
Cohesion: 0.06
Nodes (9): collectionStub, Collection, CreateCollectionParams, CreateItemParams, CreateReferenceParams, Item, Reference, UpdateCollectionParams (+1 more)

### Community 7 - "backup.go"
Cohesion: 0.11
Nodes (34): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport() (+26 more)

### Community 8 - "Handler"
Cohesion: 0.21
Nodes (7): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), sharedIDsContain(), Handler

### Community 9 - "newFixture"
Cohesion: 0.13
Nodes (26): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+18 more)

### Community 10 - "New"
Cohesion: 0.10
Nodes (23): globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID(), nonEmptyPtr() (+15 more)

### Community 11 - "inspect.go"
Cohesion: 0.20
Nodes (17): zipNames(), InspectModule(), rawAttribute(), readZipEntry(), submoduleNames(), moduleZip(), TestInspectReadmeMatchesAnyCaseAndIsNullWhenMissing(), TestInspectRejectsArchivesWhoseExtractedTextIsTooLarge() (+9 more)

### Community 13 - "Executor"
Cohesion: 0.10
Nodes (11): Executor, preparedWorkspace, isCancelledStatus(), isTerminalStatus(), isTransient(), parseAttempt(), stringPointer(), TestBinarySelection() (+3 more)

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (59): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+51 more)

### Community 16 - "Vc"
Cohesion: 0.04
Nodes (17): nestedStub, vcsStub, newVCSStub(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI(), encryptedStore, fakeQuerier (+9 more)

### Community 17 - "History"
Cohesion: 0.17
Nodes (6): artifactStore, historyStub, CreateHistoryParams, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, History

### Community 18 - "Flags"
Cohesion: 0.23
Nodes (24): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+16 more)

### Community 19 - "newTestAPI"
Cohesion: 0.05
Nodes (68): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+60 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "models_gen.go"
Cohesion: 0.08
Nodes (9): AccessConnection, AccessEdge, JobConnection, JobEdge, NotificationTriggerConnection, NotificationTriggerEdge, PageInfo, Query (+1 more)

### Community 22 - "New"
Cohesion: 0.11
Nodes (18): ClaimsFromContext(), NewContext(), compareStreamIDs(), isTerminal(), New(), outputOf(), parseResumeID(), splitStreamID() (+10 more)

### Community 23 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.05
Nodes (18): policyExemptionAttrs, bucket, limiter, strPtr(), pgtypeTime(), Dispatcher, dispatcherStore, Dispatcher (+10 more)

### Community 24 - "net/http.Request"
Cohesion: 0.13
Nodes (9): atomicOperation, webhookEventAttrs, webhookSyncRef, strValue(), atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref() (+1 more)

### Community 25 - "payload_test.go"
Cohesion: 0.20
Nodes (27): BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank(), nullIfBlank() (+19 more)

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
Cohesion: 0.10
Nodes (63): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+55 more)

### Community 31 - "Link"
Cohesion: 0.07
Nodes (61): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+53 more)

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

### Community 44 - "fakeStore"
Cohesion: 0.07
Nodes (6): fakeStore, fakeStore, CreateJobParams, CreateStepParams, SetWorkspaceLastJobParams, stubStore

### Community 45 - "newRegistryStub"
Cohesion: 0.09
Nodes (34): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+26 more)

### Community 46 - "logSink"
Cohesion: 0.12
Nodes (16): logSink, policyResult, policySummary, policyViolation, applyPolicyExemptions(), confinedDir(), derefString(), finalizePolicyResult() (+8 more)

### Community 48 - "Service"
Cohesion: 0.16
Nodes (9): Service, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value(), randomToken(), sanitizeName() (+1 more)

### Community 49 - "doJSON"
Cohesion: 0.20
Nodes (10): TestValidateEndpointRefusesInternalAddresses(), validateEndpoint(), doJSON(), failed(), providerError(), providerMessage(), githubOwnerAndRepo(), Error (+2 more)

### Community 51 - "time.Duration"
Cohesion: 0.09
Nodes (10): waitFor(), fakeQueue, JobQueue, defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff(), backoff() (+2 more)

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (168): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+160 more)

### Community 53 - "Pat"
Cohesion: 0.17
Nodes (5): fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "federatedStub"
Cohesion: 0.10
Nodes (7): federatedStub, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 57 - "NewCipher"
Cohesion: 0.09
Nodes (48): connect(), main(), run(), main(), run(), main(), run(), Locker (+40 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "servePolicy"
Cohesion: 0.13
Nodes (26): TestContractWorkspaceAndRunEnvelopes(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck(), TestOverrideLetsTheRunBeApproved() (+18 more)

### Community 61 - "context.Context"
Cohesion: 0.02
Nodes (19): discoveryStub, Store, fakeLocker, JobLocker, SubscriptionResolver, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace() (+11 more)

### Community 63 - "Tag"
Cohesion: 0.05
Nodes (12): tagStub, parseWorkspaceQuery(), matchesTagFilters(), CreateTagParams, CreateWorkspaceTagParams, GetTagByNameParams, Tag, UpdateTagParams (+4 more)

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.06
Nodes (66): Storage, Task 2: Serve archived logs from `/tfoutput/v1`, redactor, gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive() (+58 more)

### Community 67 - "Authenticate"
Cohesion: 0.10
Nodes (28): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), runQuery() (+20 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "Load"
Cohesion: 0.16
Nodes (21): Config, Task 1: Keyring configuration, env(), envBool(), envDuration(), envFirst(), envInt64(), envList() (+13 more)

### Community 70 - "Refresher"
Cohesion: 0.11
Nodes (23): isUniqueViolation(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(), TestRefreshModuleLeavesVersionsAloneWhenRemoteFails() (+15 more)

### Community 71 - "ParseRSQL"
Cohesion: 0.24
Nodes (6): And, Compare, Node, Op, Or, parser

### Community 72 - ".build"
Cohesion: 0.18
Nodes (12): collectionSpec, listArgs, afterString(), column(), predicate(), OrderBy(), ParseSort(), TestOrderByRendersSQL() (+4 more)

### Community 73 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.05
Nodes (25): listQuery, stubLists, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs (+17 more)

### Community 74 - "graphql/collections.go"
Cohesion: 0.18
Nodes (10): page, accessEdges(), jobEdges(), notificationConfigurationEdges(), notificationTriggerEdges(), projectAccessEdges(), projectEdges(), templateEdges() (+2 more)

### Community 75 - "where_test.go"
Cohesion: 0.38
Nodes (10): mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField(), TestWhereRendersCorrelatedPredicates() (+2 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "Claims"
Cohesion: 0.13
Nodes (17): Claims, Type, TestIdentityRoundTripsThroughContext(), WithIdentity(), Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI() (+9 more)

### Community 78 - "vcs/vcs.go"
Cohesion: 0.27
Nodes (15): TestGitHubConnectionsWithoutAToken(), TestGitLabConnectionWithoutAToken(), TestGitLabDiscovery(), TestProviderForRefusesALoopbackAPIURL(), baseURL(), Branches(), Test(), Groups() (+7 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - ".acquireConfiguration"
Cohesion: 0.16
Nodes (10): gitConfig, TestGitSourceDetection(), TestSanitizeGitURL(), contentIDFromSource(), gitEnv(), gitSource(), isConfigurationTarball(), normalizeGitURL() (+2 more)

### Community 81 - "Deps"
Cohesion: 0.08
Nodes (16): groupVerifier, stubDexVerifier, stubIdentityVerifier, fakeVerifier, Identity, fakeIssuer, groupVerifier, stubDexVerifier (+8 more)

### Community 82 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 83 - "Cipher"
Cohesion: 0.40
Nodes (8): Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), encryptIfNeeded(), needsEncryption(), Cipher

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "store.Project"
Cohesion: 0.18
Nodes (6): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), fakeWorkspaceStore

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Resolver"
Cohesion: 0.06
Nodes (13): ComplexityRoot, NotificationConfigurationResolver, OrganizationResolver, ProjectConnection, ProjectEdge, ProjectResolver, QueryResolver, Resolver (+5 more)

### Community 88 - "PolicyEvaluation"
Cohesion: 0.31
Nodes (4): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetPolicyEvaluationStatusParams, UpsertPolicyEvaluationParams

### Community 89 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 91 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "generated.go"
Cohesion: 0.09
Nodes (5): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), NewExecutableSchema(), newExecutionContext(), TestSchemaLoads()

### Community 96 - "releases_test.go"
Cohesion: 0.40
Nodes (8): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesTheLastCopyWhenTheUpstreamFails()

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "cron.go"
Cohesion: 0.27
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 100 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 101 - "newTestService"
Cohesion: 0.13
Nodes (23): AuthorizeRequest, fakeStore, TokenIssuer, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect() (+15 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "newService"
Cohesion: 0.23
Nodes (11): decodeSecret(), New(), stringSlice(), dexUser(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams() (+3 more)

### Community 107 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 108 - "Globalvar"
Cohesion: 0.13
Nodes (5): globalVarStub, variableStore, CreateGlobalVariableParams, Globalvar, UpdateGlobalVariableParams

### Community 110 - "Permissions"
Cohesion: 0.18
Nodes (10): canManageCollection(), canManageJob(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 112 - "Authenticate"
Cohesion: 0.24
Nodes (9): AccessTokenStore, Deps, PATService, TeamTokenService, Verifier, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials() (+1 more)

### Community 114 - "Review Focus"
Cohesion: 0.20
Nodes (8): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 4: `rotatekeys` command, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 115 - "Schedule"
Cohesion: 0.09
Nodes (14): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+6 more)

### Community 116 - "dispatcherWith"
Cohesion: 0.33
Nodes (9): dispatcherWith(), newDispatcherFixture(), TestDispatcherFailsAfterMaxAttempts(), TestDispatcherFailsPermanentRejection(), TestDispatcherIncludesTheFailureSummary(), TestDispatcherRecordsDeliveryOutcome(), TestDispatcherRetriesTransientFailures(), TestDispatcherSendsAndRecordsSuccess() (+1 more)

### Community 117 - "Rotate"
Cohesion: 0.33
Nodes (7): Command, Decisions, Operator sequence, Per-value action, Report and verification, Scan, Rotate()

### Community 118 - "New"
Cohesion: 0.09
Nodes (25): main(), run(), NewMetrics(), requireMetricsToken(), TestMetricsDisabledWithoutToken(), TestMetricsRecordsNotificationDeliveries(), TestMetricsRecordsRequests(), TestMetricsRequiresToken() (+17 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 120 - "ApplyWorkspaceGrants"
Cohesion: 0.14
Nodes (8): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, OrganizationStore, WorkspaceStore

### Community 122 - "authzAPI"
Cohesion: 0.43
Nodes (6): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite()

### Community 123 - "ParseRSQL"
Cohesion: 0.48
Nodes (6): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors()

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "ui_test.go"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 127 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 137 - "stubPATService"
Cohesion: 0.24
Nodes (6): stubPATService, stubTeamTokens, timePtr(), timePtr(), Token, Token

### Community 139 - "Template"
Cohesion: 0.13
Nodes (4): templateStub, CreateTemplateParams, Template, UpdateTemplateParams

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 145 - "DexValidator"
Cohesion: 0.10
Nodes (11): DexValidator, Dex, Exchanger, fakeDex, contains(), decodeJWKPart(), rsaPublicKey(), stringSlice() (+3 more)

### Community 146 - "Job"
Cohesion: 0.08
Nodes (11): jobStub, cancelRunStore, reliabilityStore, statusQuerier, captureJobs(), Publisher, publishingStore, stubQuerier (+3 more)

### Community 147 - "newDispatcherFixture"
Cohesion: 0.08
Nodes (24): requestLogger(), strptr(), newDispatcherFixture(), TestTickFiresOncePerMatchingSecond(), TestTickMarksAJobFailedWhenItCannotBeQueued(), TestTickSkipsLockedWorkspaceAndUnparseableCron(), TestTickUsesTheTemplateOfTheWorkspaceOrganization(), tickAt() (+16 more)

### Community 149 - "github_test.go"
Cohesion: 0.44
Nodes (8): githubRoutes(), TestBranchesGitHub(), TestGroupsGitHub(), TestRepositoriesGitHub(), TestTestConnection(), newFakeProvider(), TestRejectedCredentialIsAUseful4xx(), writeJSON()

### Community 150 - "API"
Cohesion: 0.07
Nodes (10): API, New(), param(), parseList(), unknownCollection(), providerWarnings(), validRegistryIdentifier(), validRegistryVersion() (+2 more)

### Community 151 - "rotateValue"
Cohesion: 0.33
Nodes (13): formatOldKeys(), logReport(), envelopeKey(), rotateGlobalVariables(), rotateNotifications(), rotatePtr(), rotateSSHKeys(), rotateValue() (+5 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.24
Nodes (12): vcs, vcs_organization_idx, idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version (+4 more)

### Community 157 - "addDestination"
Cohesion: 0.33
Nodes (15): strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased(), TestTickIgnoresPlanOnlyRun() (+7 more)

### Community 158 - "ui.go"
Cohesion: 0.28
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 159 - "stubQuerier"
Cohesion: 0.03
Nodes (16): actionFilter, actionStub, stubQuerier, parseActionFilter(), Action, CreateActionParams, CreateRunTriggerParams, CreateWebhookEventParams (+8 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.35
Nodes (10): idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule, idx_policy_param_set, idx_policy_set_org, policy_attachment, policy_exemption (+2 more)

### Community 162 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 164 - "registryStub"
Cohesion: 0.03
Nodes (25): missingOrganizationStub, registryStub, filterVersions(), buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), demoOrganizations() (+17 more)

### Community 165 - "webhook_test.go"
Cohesion: 0.36
Nodes (10): DeleteWebhook(), SyncWebhook(), newHookServer(), TestDeleteWebhookTreats404AsRemoved(), TestGitHubWebhookCreate(), TestGitHubWebhookUpdateAndDelete(), TestGitLabWebhookCreate(), TestGitLabWebhookDelete() (+2 more)

### Community 166 - "policyStub"
Cohesion: 0.04
Nodes (15): policyStub, CreatePolicyAttachmentParams, CreatePolicyExemptionParams, CreatePolicySetParameterParams, CreatePolicySetParams, ListActivePolicyExemptionsParams, ListPolicySetsForWorkspaceParams, PolicyAttachment (+7 more)

### Community 167 - "net/http.Handler"
Cohesion: 0.05
Nodes (30): authorization, main(), run(), Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom() (+22 more)

### Community 168 - "notificationSendAPI"
Cohesion: 0.06
Nodes (49): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+41 more)

### Community 172 - "Metrics"
Cohesion: 0.11
Nodes (6): metricsSource, fakeStats, Metrics, StatsSource, DeliveryMetrics, deliveryRecorder

### Community 176 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 177 - "grantsAPI"
Cohesion: 0.31
Nodes (10): doGrant(), grantsAPI(), TestProjectAccessCreateAllowsMissingName(), TestProjectAccessDelete(), TestProjectAccessRejectsAnotherOrganization(), TestWorkspaceAccessCreateDefaults(), TestWorkspaceAccessCreateEmptyName(), TestWorkspaceAccessCreateWithoutNameConflicts() (+2 more)

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 183 - ".server"
Cohesion: 0.33
Nodes (7): fakeHooks, TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook(), TestWebhookEventTemplateOutsideOrganizationIsRejected(), webhookWriteStub()

### Community 185 - "policy_evaluation"
Cohesion: 0.70
Nodes (4): idx_eval_job, idx_eval_job_step, policy_evaluation, policy_override

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 199 - "Ssh"
Cohesion: 0.04
Nodes (11): sshAgentStub, workspaceStub, Agent, CreateAgentParams, CreateSSHKeyParams, CreateWorkspaceParams, GetWorkspaceByNameParams, SetWorkspaceLockParams (+3 more)

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 204 - "Secret key rotation — design"
Cohesion: 0.25
Nodes (7): Approaches considered, Compatibility and docs, Goals, Intent, Non-goals, Secret key rotation — design, Tests

### Community 218 - "store.Step"
Cohesion: 0.13
Nodes (5): captureSteps(), GetArchiveRow, GetStepByJobAndNumberParams, UpdateStepStatusParams, stubStore

### Community 229 - "Repository"
Cohesion: 0.40
Nodes (4): optional(), githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 231 - "TeamToken"
Cohesion: 0.16
Nodes (6): newFakeStore(), CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken, fakeStore, Store

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 250 - "notification_outbox"
Cohesion: 0.60
Nodes (5): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 254 - "loadPage"
Cohesion: 0.24
Nodes (3): DB, failingDB, loadPage()

### Community 257 - "M4 run logs and artifacts Implementation Plan"
Cohesion: 0.25
Nodes (7): Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 261 - "Review Focus"
Cohesion: 0.18
Nodes (12): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 2: Cipher and envelope, Task 3: Transparent store decorator, Task 4: Backfill queries, Task 5: Backfill implementation (+4 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "New"
Cohesion: 0.49
Nodes (11): New(), githubSignature(), newStubStore(), post(), TestBranchAndPathMustMatchTheTrigger(), TestGitHubBadOrMissingSignatureIsRejected(), TestGitHubPushStartsRun(), TestGitLabPushRequiresTheToken() (+3 more)

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.11
Nodes (28): jwksServer, dexFixture, decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission(), TestVCSDiscoveryGroups(), TestVCSDiscoveryRejectsBadRequests(), TestVCSDiscoveryRepositoriesAndBranches() (+20 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "Team"
Cohesion: 0.14
Nodes (6): teamStub, newTeamStub(), TestTeamJSONAPI(), fakeOrganizationStore, CreateTeamParams, UpdateTeamParams

### Community 276 - "getJSON"
Cohesion: 0.23
Nodes (5): getJSON(), github, Group, provider, RepositoryPage

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version, ignore-unfixed, image-ref, name (+4 more)

### Community 278 - "Queries"
Cohesion: 0.03
Nodes (24): backfillVCS(), CountJobsByStatusRow, CreateAccessParams, CreateNotificationTriggerParams, CreateProjectAccessParams, ListGlobalVariableSecretsAfterParams, ListGlobalVariableSecretsAfterRow, ListGlobalVariableSecretsRow (+16 more)

### Community 279 - "New"
Cohesion: 0.21
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 284 - "newTestExecutor"
Cohesion: 0.20
Nodes (13): TestHandleWithoutALockerRunsTheJob(), TestReclaimStaleHandlesClaimedJobs(), TestAckDeletesTheJobMessage(), TestHandleDropsLiveLogsWhenTheJobEnds(), TestHandleKeepsLiveLogsOnShutdown(), jobMessage(), newTestExecutor(), TestHandleAcksTerminalJob() (+5 more)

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

### Community 299 - "stubQuerier"
Cohesion: 0.08
Nodes (10): policyCheckOutput(), Content, CreateArchiveParams, CreateContentParams, CreatePolicyOverrideParams, PolicyOverride, TempArchive, UpdateContentStatusParams (+2 more)

### Community 305 - "Querier"
Cohesion: 0.03
Nodes (30): replay, Validator, shutdownTelemetryWith(), startScheduler(), Deps, Deps, seedPolicyJob(), NewDispatcher() (+22 more)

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 606 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **70 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `Querier` to `Review Focus`, `collectionStub`, `Template`, `Vc`, `History`, `Job`, `Team`, `newTestAPI`, `Queries`, `github.com/jackc/pgx/v5/pgtype.Timestamptz`, `newTestExecutor`, `api/main.go`, `stubQuerier`, `registryStub`, `policyStub`, `net/http.Handler`, `notificationSendAPI`, `stubQuerier`, `Metrics`, `newRegistryStub`, `fakeStore`, `store.ProjectAccess`, `testing.T`, `Pat`, `federatedStub`, `stubQuerier`, `NewCipher`, `servePolicy`, `context.Context`, `Tag`, `Authenticate`, `Refresher`, `Ssh`, `Claims`, `PolicyEvaluation`, `store.Step`, `store.Access`, `CliAuthSession`, `.SetGlobalVariableSecret`, `.SetNotificationSecret`, `.SetSSHKeySecret`, `TeamToken`, `.SetVariableSecret`, `Globalvar`, `Authenticate`, `Schedule`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.06371976647206005 - nodes in this community are weakly interconnected._
- **Why does `API` connect `API` to `net/http.ResponseWriter`, `WriteError`, `registryStub`, `net/http.Handler`, `Authenticate`, `net/http.Request`, `.updateWorkspaceRelationship`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.054173576561636266 - nodes in this community are weakly interconnected._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._
- **Should `io.Reader` be split into smaller, more focused modules?**
  _Cohesion score 0.06262626262626263 - nodes in this community are weakly interconnected._