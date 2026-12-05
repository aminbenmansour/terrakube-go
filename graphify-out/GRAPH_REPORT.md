# Graph Report - terrakube-go  (2026-12-05)

## Corpus Check
- 754 files · ~395,916 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 6608 nodes · 32554 edges · 340 communities (206 shown, 134 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 5171 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `72294496`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- collectionStub
- NewCipher
- 0001_core.sql
- plan.go
- Handler
- stubStore
- newFixture
- New
- Workspace
- store.Job
- jobs
- net/http/httptest.ResponseRecorder
- Ssh
- store.Step
- Flags
- newTestAPI
- sqlc Generation Config
- clilogin/handler.go
- streamEvents
- upstreamCapture
- time.Time
- graphql/collections.go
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
- memStorage
- newRegistryStub
- ._Project
- .CreateAccess
- doJSON
- Go Module Definition
- time.Duration
- testing.T
- Pat
- executor-e2e.sh
- FederatedClaim
- Job
- Cipher
- package.json
- Contributing Guide
- servePolicy
- context.Context
- ._NotificationConfiguration
- stubQuerier
- dex-config.yaml
- executionContext
- NewLayout
- Authenticate
- models
- run
- logSink
- ParseRSQL
- ._NotificationConfiguration
- Secret encryption at rest — design
- stubStore
- organization
- idsFrom
- vcs/vcs.go
- graphql/models.go
- github.com/99designs/gqlgen/graphql.Marshaler
- Deps
- backup.go
- Dispatcher
- REST contract, captured from upstream
- NewContext
- pat.py
- where_test.go
- store.Template
- models_gen.go
- payload_test.go
- ModuleVersion
- Kubernetes
- Import and export
- Handler
- RepoWebhook
- log/slog.Logger
- Dispatcher
- environment
- .Exec
- Event
- github.com/aminbenmansour/terrakube-go/internal/storage.Backend
- newTestService
- .CreateProjectAccess
- latestVersion
- Security policy
- newService
- Service
- Globalvar
- ui-rest-inventory.sh
- registryStub
- fake-terraform.sh
- ProjectAccess
- webhook_test.go
- deliver_test.go
- webhook/providers.go
- ui-smoke.sh
- Access
- newDispatcher
- CliAuthSession
- TestSetupExportsOneTraceAcrossAQueueHop
- capture.sh
- 0008_action.sql
- ListSpec
- rsql.Node
- Vc
- compare.sh
- start.sh
- job
- NotificationConfigurationConnection
- NewShared
- Module
- steps
- IssuerKeys
- .server
- Variable
- encryptedStore
- releases_test.go
- newStubStore
- github_app_test.go
- API
- opabinary_test.go
- 0005_graphql_entities.sql
- CreateWorkspaceParams
- 0029_provider_module.sql
- vcs
- ApplyWorkspaceGrants
- Load
- ui.go
- .listVCSRepositories
- 0030_policy.sql
- Review Focus
- runTriggerAPI
- Workspace
- fakeStore
- PolicyExemption
- Action
- net/http.Handler
- stubQuerier
- Version
- .SetCliAuthSessionIdentity
- Metrics
- transientError
- Resolver
- .cloneConfiguration
- tarGzEntries
- Project
- ResourceIdentifier
- ParsePage
- Threat model
- generated.go
- parser
- DeliveryError
- Claims
- policy_evaluation
- Implementation
- Collection
- PolicySet
- Job
- .streamStepLog
- .Query
- applyChangesFromLog
- RSQL filters in SQL — design
- azure
- Item
- PolicySetParameter
- WebhookEvent
- .CreateProject
- fakeStore
- .handle
- 0009_collection.sql
- PolicyOverride
- Organization
- PolicyAttachment
- stubStore
- Agent
- .QueryRow
- Secret key rotation — design
- listQuery
- Dispatcher
- AccessConnection
- WorkspaceTagConnection
- policyStub
- Store
- .CreateOrganization
- Content
- fakeQuerier
- stubQuerier
- io.Reader
- PolicyEvaluation
- .notifyPolicyViolations
- cleanKey
- .CreateNotificationTrigger
- io.ReadCloser
- startScheduler
- Repository
- renderChangesTable
- TeamToken
- .PublishCapped
- .Stat
- github.com/aminbenmansour/terrakube-go/internal/storage.Backend
- query.go
- parseContextPatch
- .ListNotificationDeliveriesByWorkspace
- UpdateStepOutputParams
- .UpdateJobOutput
- logBackend
- .AddNotificationConfigurationTemplate
- .CreateWebhook
- workspace_run_trigger
- blockedAddress
- .Ping
- webhook
- vcsTestAPI
- notification_outbox
- .RecordJobPRComment
- Observability
- FailStuckRunTriggerEventsParams
- .ReclaimStuckRunTriggerEvents
- .ApproveJob
- .ListGlobalVariableSecretsAfter
- .ListNotificationSecretsAfter
- .ListSSHKeySecretsAfter
- clilogin/handler_test.go
- .ListVariableSecretsAfter
- .ListVCSSecretsAfter
- .SetJobOverrideSource
- .UpdateHistoryOutput
- .UpdateRepoWebhookDeliveryStatus
- actionFilter
- discoveryStub
- .ListGlobalVariableSecrets
- .ListNotificationSecrets
- 0016_cli_auth_session.sql
- .ListSSHKeySecrets
- 0031_federated.sql
- newJWKSServer
- steps
- Team
- getJSON
- with
- .ListVCSSecrets
- content
- Runbook
- schedule
- image
- postgres
- 0028_team_token.sql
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
2. `Querier` - 391 edges
3. `Queries` - 353 edges
4. `API` - 325 edges
5. `New()` - 220 edges
6. `WriteError()` - 193 edges
7. `stubQuerier` - 177 edges
8. `Workspace` - 117 edges
9. `param()` - 117 edges
10. `ParseFieldsets()` - 110 edges

## Surprising Connections (you probably didn't know these)
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 3: Record the state URL and fail on history errors` --references--> `TestArchiveHistory()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/executor/executor_test.go
- `Conventions` --references--> `StringOrInt`  [INFERRED]
  docs/upstream/graphql-entities.md → internal/graphql/models.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (340 total, 134 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.08
Nodes (20): BlockingReason(), configurationVersionResource(), approvalGateStatus(), failedJobStatus(), parseRunID(), stepStatusTFE(), stepStatusValue(), decodeStateAttribute() (+12 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (75): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+67 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "collectionStub"
Cohesion: 0.13
Nodes (3): collectionStub, CreateReferenceParams, Reference

### Community 4 - "NewCipher"
Cohesion: 0.10
Nodes (40): Global Constraints, Review Focus, Secret Encryption at Rest Implementation Plan, Self-Review Notes, Task 4: Backfill queries, Task 5: Backfill implementation, Task 6: Wiring and round-trip test, Task 7: Documentation and graph (+32 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.15
Nodes (19): history, history_workspace_idx, project, project_organization_idx, tag, tag_org_name_uq, variable, variable_workspace_idx (+11 more)

### Community 6 - "plan.go"
Cohesion: 0.20
Nodes (18): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+10 more)

### Community 7 - "Handler"
Cohesion: 0.21
Nodes (8): isExternalUser(), matchesMD5(), New(), newUUID(), pathIDs(), sharedIDsContain(), Deps, Handler

### Community 8 - "stubStore"
Cohesion: 0.16
Nodes (5): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 9 - "newFixture"
Cohesion: 0.07
Nodes (43): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+35 more)

### Community 10 - "New"
Cohesion: 0.13
Nodes (26): TestTerrakubeCommandParsing(), globToRegex(), matchBranch(), matchPaths(), matchTrigger(), pathRegex(), branchFromRef(), deliveryID() (+18 more)

### Community 11 - "Workspace"
Cohesion: 0.09
Nodes (9): atomicOperation, webhookEventAttrs, webhookSyncRef, atomicWorkspaceHref(), isAtomicRequest(), isWebhookAtomicHref(), parseWebhookHref(), webhookEventResource() (+1 more)

### Community 13 - "store.Job"
Cohesion: 0.16
Nodes (6): Executor, driftSourceJob(), isCancelledStatus(), stringPointer(), TestBinarySelection(), baseEnvironment()

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.07
Nodes (54): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+46 more)

### Community 16 - "Ssh"
Cohesion: 0.10
Nodes (4): sshAgentStub, CreateSSHKeyParams, Ssh, UpdateSSHKeyParams

### Community 17 - "store.Step"
Cohesion: 0.10
Nodes (4): captureSteps(), fakeStore, GetStepByJobAndNumberParams, UpdateStepStatusParams

### Community 18 - "Flags"
Cohesion: 0.11
Nodes (39): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 1: Role matrix and permission set, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract, canManageCollection(), canManageJob() (+31 more)

### Community 19 - "newTestAPI"
Cohesion: 0.05
Nodes (69): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+61 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "clilogin/handler.go"
Cohesion: 0.18
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 22 - "streamEvents"
Cohesion: 0.19
Nodes (5): SubscriptionResolver, streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace(), TestSubscriptionsNeedAnEventSource()

### Community 23 - "upstreamCapture"
Cohesion: 0.13
Nodes (26): upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore(), registryProviderStore() (+18 more)

### Community 24 - "time.Time"
Cohesion: 0.13
Nodes (19): policyExemptionAttrs, bucket, limiter, newLimiter(), TestLimiterAllowsBurstThenRefills(), TestLimiterDropsIdleBuckets(), decodeTicketSecret(), SignTicket() (+11 more)

### Community 25 - "graphql/collections.go"
Cohesion: 0.11
Nodes (21): collectionSpec, listArgs, page, accessEdges(), afterString(), column(), jobEdges(), notificationConfigurationEdges() (+13 more)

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

### Community 31 - "Link"
Cohesion: 0.07
Nodes (59): actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource(), globalVarResource() (+51 more)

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

### Community 44 - "memStorage"
Cohesion: 0.13
Nodes (7): S3, failingBackend, NewS3(), newMemStorage(), S3, memObject, memStorage

### Community 45 - "newRegistryStub"
Cohesion: 0.12
Nodes (25): NewProviderRegistry(), providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions() (+17 more)

### Community 49 - "doJSON"
Cohesion: 0.11
Nodes (12): bitbucketEvents(), splitGitHubRepository(), githubHeaders(), doJSON(), githubOwnerAndRepo(), headerValue(), github, githubApp (+4 more)

### Community 51 - "time.Duration"
Cohesion: 0.10
Nodes (6): fakeQueue, JobQueue, envDuration(), defaultRetryDelay(), backoff(), TestBackoffGrowsAndCaps()

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (165): redactor, expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner() (+157 more)

### Community 53 - "Pat"
Cohesion: 0.16
Nodes (6): stringSlice(), fakeStore, Store, CreatePatParams, Pat, SoftDeletePatParams

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "FederatedClaim"
Cohesion: 0.10
Nodes (8): federatedStub, fakeStore, CreateFederatedClaimParams, CreateFederatedParams, Federated, FederatedClaim, UpdateFederatedClaimParams, UpdateFederatedParams

### Community 56 - "Job"
Cohesion: 0.11
Nodes (6): cancelRunStore, reliabilityStore, statusQuerier, captureJobs(), publishingStore, stubQuerier

### Community 57 - "Cipher"
Cohesion: 0.11
Nodes (27): Task 3: Rotation scan and re-encryption, Task 4: `rotatekeys` command, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded() (+19 more)

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.20
Nodes (12): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+4 more)

### Community 60 - "servePolicy"
Cohesion: 0.14
Nodes (26): TestContractWorkspaceAndRunEnvelopes(), policyCheckOutput(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow(), TestApplyRunBlockedByPolicy(), TestGetPolicyCheck() (+18 more)

### Community 63 - "stubQuerier"
Cohesion: 0.06
Nodes (8): tagStub, CreateTagParams, CreateWorkspaceTagParams, GetTagByNameParams, Tag, UpdateTagParams, UpdateWorkspaceTagValueParams, Workspacetag

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "NewLayout"
Cohesion: 0.05
Nodes (69): gitOutput(), initGitRepo(), requireGit(), TestAcquireConfigurationClonesGitSource(), TestAcquireConfigurationExtractsUploadedArchive(), TestAcquireConfigurationFailsWithoutSource(), TestAcquireConfigurationRejectsInvalidArchive(), TestCloneConfigurationChecksOutCommit() (+61 more)

### Community 67 - "Authenticate"
Cohesion: 0.08
Nodes (31): Deps, EventSource, Authenticate(), TestAuthenticatePrefersTheDevelopmentToken(), TestAuthenticateRejectsMissingOrUnknownCredentials(), TestAuthenticateTriesEachVerifier(), TestIdentityRoundTripsThroughContext(), WithIdentity() (+23 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "run"
Cohesion: 0.04
Nodes (75): main(), run(), main(), run(), main(), run(), main(), run() (+67 more)

### Community 70 - "logSink"
Cohesion: 0.22
Nodes (9): logSink, policyResult, policySummary, policyViolation, applyPolicyExemptions(), finalizePolicyResult(), parseOPAResult(), parseViolations() (+1 more)

### Community 71 - "ParseRSQL"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 74 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "idsFrom"
Cohesion: 0.11
Nodes (9): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, ResolverRoot, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom() (+1 more)

### Community 78 - "vcs/vcs.go"
Cohesion: 0.11
Nodes (36): newAzure(), TestAzureDiscovery(), TestAzurePullRequestRead(), DiffFiles(), diffPaths(), newBitbucket(), TestBitbucketCloudDiscovery(), TestBitbucketDiffPaths() (+28 more)

### Community 79 - "graphql/models.go"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 81 - "Deps"
Cohesion: 0.08
Nodes (22): AccessTokenStore, Deps, groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens (+14 more)

### Community 82 - "backup.go"
Cohesion: 0.14
Nodes (23): nestedDocument, Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, connect() (+15 more)

### Community 83 - "Dispatcher"
Cohesion: 0.06
Nodes (12): policyNotifyStore, backoff(), strPtr(), Dispatcher, dispatcherStore, Store, sweepStore, FailStuckNotificationOutboxParams (+4 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "NewContext"
Cohesion: 0.16
Nodes (22): TestContextServesDerivedApplyOutput(), TestContextSkipsApplyOutputWhileRunning(), NewContext(), contextHandler(), getContext(), TestContextRejectsUserOutsideOrganization(), TestContextRequiresAuthentication(), TestContextReturnsStoredPolicyEvaluation() (+14 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "where_test.go"
Cohesion: 0.19
Nodes (12): likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField() (+4 more)

### Community 88 - "store.Template"
Cohesion: 0.07
Nodes (8): runTriggerStub, scheduleStub, templateStub, CreateScheduleParams, CreateTemplateParams, Schedule, UpdateScheduleParams, UpdateTemplateParams

### Community 89 - "models_gen.go"
Cohesion: 0.06
Nodes (10): ComplexityRoot, JobConnection, JobEdge, OrganizationConnection, OrganizationEdge, PageInfo, Query, Subscription (+2 more)

### Community 90 - "payload_test.go"
Cohesion: 0.06
Nodes (64): zipNames(), BuildPayload(), buildSlack(), buildTeams(), buildWebhook(), capitalize(), marshalPayload(), notBlank() (+56 more)

### Community 91 - "ModuleVersion"
Cohesion: 0.16
Nodes (5): isUniqueViolation(), refreshStore, CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 92 - "Kubernetes"
Cohesion: 0.22
Nodes (9): Backup and restore, Images, Install, Kubernetes, Migrations, Secret, Uninstall, Upgrade (+1 more)

### Community 93 - "Import and export"
Cohesion: 0.29
Nodes (5): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots

### Community 94 - "Handler"
Cohesion: 0.13
Nodes (13): ClaimsFromContext(), applyStepStatus(), internalMayRead(), TestInternalMayRead(), contextLock(), sanitizeContextDocument(), sanitizeContextNode(), writeEndEvent() (+5 more)

### Community 95 - "RepoWebhook"
Cohesion: 0.13
Nodes (5): CreateRepoWebhookDeliveryParams, CreateRepoWebhookParams, RepoWebhookDelivery, UpdateRepoWebhookRemoteHookParams, sharedStub

### Community 96 - "log/slog.Logger"
Cohesion: 0.04
Nodes (43): shutdownTelemetryWith(), formatOldKeys(), logReport(), Global Constraints, M4 run logs and artifacts Implementation Plan, Review Focus, Self-review notes, Task 1: Archive the final step log (+35 more)

### Community 97 - "Dispatcher"
Cohesion: 0.07
Nodes (39): fakeQueue, JobQueue, strptr(), addDestination(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob() (+31 more)

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 100 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 101 - "github.com/aminbenmansour/terrakube-go/internal/storage.Backend"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 102 - "newTestService"
Cohesion: 0.10
Nodes (23): AuthorizeRequest, Exchanger, fakeDex, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect() (+15 more)

### Community 104 - "latestVersion"
Cohesion: 0.18
Nodes (11): canonicalVersions(), compareNumeric(), comparePrerelease(), compareSemver(), isSemver(), latestVersion(), normalizeTag(), TestCanonicalVersionsSkipsCollisions() (+3 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 107 - "Service"
Cohesion: 0.15
Nodes (10): Service, TokenIssuer, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value(), randomToken() (+2 more)

### Community 108 - "Globalvar"
Cohesion: 0.13
Nodes (5): globalVarStub, variableStore, CreateGlobalVariableParams, Globalvar, UpdateGlobalVariableParams

### Community 110 - "registryStub"
Cohesion: 0.12
Nodes (5): registryStub, CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 113 - "ProjectAccess"
Cohesion: 0.25
Nodes (3): fakeAccessTokenStore, contains(), ProjectAccess

### Community 114 - "webhook_test.go"
Cohesion: 0.24
Nodes (11): TestAzureRemoveWebhookIgnoresMissingSubscription(), TestAzureWebhookSubscriptions(), DeleteWebhook(), SyncWebhook(), newHookServer(), TestDeleteWebhookTreats404AsRemoved(), TestGitHubWebhookCreate(), TestGitHubWebhookUpdateAndDelete() (+3 more)

### Community 116 - "deliver_test.go"
Cohesion: 0.07
Nodes (45): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+37 more)

### Community 118 - "webhook/providers.go"
Cohesion: 0.21
Nodes (12): authorEmail(), azureBranch(), azurePayload, azureRepository, azureUser, bitbucketPayload, bitbucketPullRequest, bitbucketRef (+4 more)

### Community 119 - "ui-smoke.sh"
Cohesion: 0.60
Nodes (5): body(), fail(), header(), ui-smoke.sh script, status()

### Community 121 - "newDispatcher"
Cohesion: 0.13
Nodes (22): strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies(), TestSweepStopsAtTheActiveCeiling() (+14 more)

### Community 122 - "CliAuthSession"
Cohesion: 0.28
Nodes (3): fakeStore, CliAuthSession, CreateCliAuthSessionParams

### Community 123 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.19
Nodes (7): Extract(), Inject(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), carrier

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "ListSpec"
Cohesion: 0.14
Nodes (10): exists(), likePattern(), relate(), And, Compare, Op, Or, Attr (+2 more)

### Community 127 - "rsql.Node"
Cohesion: 0.07
Nodes (4): stubLists, Lister, Queries, WorkspaceRunTrigger

### Community 128 - "Vc"
Cohesion: 0.12
Nodes (4): vcsStub, CreateVCSParams, UpdateVCSParams, Vc

### Community 133 - "job"
Cohesion: 0.27
Nodes (8): job, job_organization_idx, job_workspace_idx, idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event, job_pr_comment_pending_idx

### Community 139 - "NewShared"
Cohesion: 0.44
Nodes (11): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedGitHubBadSignatureIsRejected(), TestSharedGitHubPushStartsRunInMigratedWorkspace() (+3 more)

### Community 140 - "Module"
Cohesion: 0.12
Nodes (8): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 141 - "steps"
Cohesion: 0.11
Nodes (18): GH_TOKEN, jobs, sbom, name, on, release, permissions, contents (+10 more)

### Community 142 - "IssuerKeys"
Cohesion: 0.08
Nodes (18): DexValidator, IssuerKeys, Dex, Service, Store, contains(), stringSlice(), decodeJWKPart() (+10 more)

### Community 143 - ".server"
Cohesion: 0.26
Nodes (10): fakeHooks, baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), TestAtomicWebhookInvalidTriggerChangesNothing(), TestAtomicWebhookSaveRegistersFinalTriggers(), TestCreateWebhookEventRegistersProvider(), TestDeleteWebhookRemovesProviderHook() (+2 more)

### Community 144 - "Variable"
Cohesion: 0.13
Nodes (4): nestedStub, CreateVariableParams, UpdateVariableParams, Variable

### Community 145 - "encryptedStore"
Cohesion: 0.16
Nodes (3): Task 2: Cipher and envelope, encryptedStore, NotificationConfiguration

### Community 146 - "releases_test.go"
Cohesion: 0.22
Nodes (13): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesTheLastCopyWhenTheUpstreamFails() (+5 more)

### Community 147 - "newStubStore"
Cohesion: 0.22
Nodes (25): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored(), TestGitHubNonCommandCommentIsIgnored(), TestGitHubPlanCommentStartsPRRun() (+17 more)

### Community 149 - "github_app_test.go"
Cohesion: 0.23
Nodes (20): appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation(), TestGitHubAppGroupsListsInstallations(), TestGitHubAppRejectsAnUnusableConnection(), TestGitHubAppRepositoriesExchangesTheInstallationToken(), TestGitHubAppRepositorySearchFiltersOneProviderPage() (+12 more)

### Community 150 - "API"
Cohesion: 0.07
Nodes (10): API, New(), param(), parseList(), unknownCollection(), providerWarnings(), validRegistryIdentifier(), validRegistryVersion() (+2 more)

### Community 151 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "CreateWorkspaceParams"
Cohesion: 0.15
Nodes (3): replay, GetWorkspaceByNameParams, Querier

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "ApplyWorkspaceGrants"
Cohesion: 0.52
Nodes (7): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), Access, WorkspaceStore

### Community 157 - "Load"
Cohesion: 0.14
Nodes (22): Config, Storage, Task 2: Serve archived logs from `/tfoutput/v1`, Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64() (+14 more)

### Community 158 - "ui.go"
Cohesion: 0.20
Nodes (14): envConfig(), exists(), New(), get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound() (+6 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.35
Nodes (10): idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule, idx_policy_param_set, idx_policy_set_org, policy_attachment, policy_exemption (+2 more)

### Community 162 - "Review Focus"
Cohesion: 0.25
Nodes (7): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs

### Community 163 - "runTriggerAPI"
Cohesion: 0.17
Nodes (20): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+12 more)

### Community 164 - "Workspace"
Cohesion: 0.13
Nodes (5): workspaceStub, CreateWorkspaceParams, UpdateWorkspaceParams, Workspace, workspaceWithTags

### Community 165 - "fakeStore"
Cohesion: 0.07
Nodes (12): artifactStore, historyStub, NewDispatcher(), Dispatcher, JobQueue, CreateHistoryParams, GetArchiveRow, GetHistoryBeforeParams (+4 more)

### Community 166 - "PolicyExemption"
Cohesion: 0.15
Nodes (4): CreatePolicyExemptionParams, ListActivePolicyExemptionsParams, PolicyExemption, UpdatePolicyExemptionParams

### Community 168 - "net/http.Handler"
Cohesion: 0.06
Nodes (25): authorization, Task 3: `/access-token/v1` permission endpoints, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom(), isWriteMethod(), permissionDeniedDetail() (+17 more)

### Community 169 - "stubQuerier"
Cohesion: 0.11
Nodes (3): jobStub, UpdateWorkspacePolicyComplianceParams, stubQuerier

### Community 170 - "Version"
Cohesion: 0.14
Nodes (4): CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 172 - "Metrics"
Cohesion: 0.12
Nodes (5): fakeStats, Metrics, StatsSource, DeliveryMetrics, deliveryRecorder

### Community 174 - "Resolver"
Cohesion: 0.14
Nodes (6): DB, failingDB, ProjectResolver, Resolver, TestOwnerRule(), loadPage()

### Community 175 - ".cloneConfiguration"
Cohesion: 0.13
Nodes (12): gitConfig, preparedWorkspace, TestGitSourceDetection(), TestSanitizeGitURL(), transient(), contentIDFromSource(), gitEnv(), gitSource() (+4 more)

### Community 176 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 177 - "Project"
Cohesion: 0.16
Nodes (7): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), fakeWorkspaceStore, Project

### Community 178 - "ResourceIdentifier"
Cohesion: 0.28
Nodes (8): RelationshipIdentifiers(), RelationshipList(), identifierStringAttribute(), validateTagBindings(), workspaceTagBindings(), RequestRelationship, ResourceIdentifier, tagBindingInput

### Community 179 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 180 - "Threat model"
Cohesion: 0.18
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Accepted risks, Assets, Threat model, Threats and controls, Trust boundaries, Terrakube Go (Project README)

### Community 184 - "Claims"
Cohesion: 0.13
Nodes (14): Claims, Type, Validator, Classify(), ExtractToken(), TestClassify(), TestEffectiveStepIDFromJTI(), TestExtractToken() (+6 more)

### Community 185 - "policy_evaluation"
Cohesion: 0.21
Nodes (9): step, step_job_idx, step_job_number_idx, idx_eval_job, idx_eval_job_step, policy_evaluation, policy_override, idx_notification_outbox_status_created_date (+1 more)

### Community 186 - "Implementation"
Cohesion: 0.17
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 187 - "Collection"
Cohesion: 0.18
Nodes (3): Collection, CreateCollectionParams, UpdateCollectionParams

### Community 190 - ".streamStepLog"
Cohesion: 0.15
Nodes (14): compareStreamIDs(), isTerminal(), outputOf(), parseResumeID(), splitStreamID(), stepOf(), streamKey(), TestCompareStreamIDs() (+6 more)

### Community 192 - "applyChangesFromLog"
Cohesion: 0.21
Nodes (16): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+8 more)

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 194 - "azure"
Cohesion: 0.27
Nodes (7): azureBranch(), azureEventTypes(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), azure, azureRepo

### Community 195 - "Item"
Cohesion: 0.20
Nodes (3): CreateItemParams, Item, UpdateItemParams

### Community 196 - "PolicySetParameter"
Cohesion: 0.19
Nodes (4): policySetChildren, CreatePolicySetParameterParams, PolicySetParameter, UpdatePolicySetParameterParams

### Community 197 - "WebhookEvent"
Cohesion: 0.19
Nodes (3): CreateWebhookEventParams, UpdateWebhookEventParams, WebhookEvent

### Community 198 - ".CreateProject"
Cohesion: 0.18
Nodes (3): CreateProjectParams, GetProjectByNameParams, UpdateProjectParams

### Community 200 - ".handle"
Cohesion: 0.14
Nodes (6): isTerminalStatus(), isTransient(), parseAttempt(), TestIsTerminalStatus(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces()

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "PolicyOverride"
Cohesion: 0.18
Nodes (4): CreateArchiveParams, CreatePolicyOverrideParams, PolicyOverride, TempArchive

### Community 203 - "Organization"
Cohesion: 0.15
Nodes (4): missingOrganizationStub, scopeIDs(), demoOrganizations(), Organization

### Community 204 - "PolicyAttachment"
Cohesion: 0.21
Nodes (3): CreatePolicyAttachmentParams, PolicyAttachment, UpdatePolicyAttachmentParams

### Community 208 - "Secret key rotation — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Command, Compatibility and docs, Decisions, Goals, Intent, Non-goals, Operator sequence (+5 more)

### Community 209 - "listQuery"
Cohesion: 0.17
Nodes (10): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+2 more)

### Community 210 - "Dispatcher"
Cohesion: 0.17
Nodes (10): connectionFor(), formatApply(), formatPlan(), statusIcon(), strValue(), summary(), TestSummaryPatterns(), truncate() (+2 more)

### Community 213 - "policyStub"
Cohesion: 0.20
Nodes (3): policyStub, seedPolicyJob(), CreatePolicySetParams

### Community 216 - "Content"
Cohesion: 0.27
Nodes (3): Content, CreateContentParams, UpdateContentStatusParams

### Community 217 - "fakeQuerier"
Cohesion: 0.24
Nodes (4): Task 3: Transparent store decorator, fakeQuerier, CreateNotificationConfigurationParams, UpdateNotificationConfigurationParams

### Community 220 - "PolicyEvaluation"
Cohesion: 0.31
Nodes (4): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, SetPolicyEvaluationStatusParams, UpsertPolicyEvaluationParams

### Community 221 - ".notifyPolicyViolations"
Cohesion: 0.31
Nodes (4): confinedDir(), derefString(), policyLibDir(), TestConfinedDir()

### Community 224 - "cleanKey"
Cohesion: 0.33
Nodes (4): cleanKey(), pathClean(), TestCleanKey(), Local

### Community 227 - "startScheduler"
Cohesion: 0.25
Nodes (3): metricsSource, startScheduler(), waitFor()

### Community 229 - "Repository"
Cohesion: 0.24
Nodes (6): optional(), bitbucketCloudRepo, bitbucketServerRepo, githubRepositoryJSON, gitlabProjectJSON, Repository

### Community 230 - "renderChangesTable"
Cohesion: 0.29
Nodes (7): actionIcon(), changeAction(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 231 - "TeamToken"
Cohesion: 0.09
Nodes (20): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), dexUser(), newFakeStore(), newService() (+12 more)

### Community 234 - "github.com/aminbenmansour/terrakube-go/internal/storage.Backend"
Cohesion: 0.29
Nodes (3): Resolve(), fakeStorage, sweepStorage

### Community 235 - "query.go"
Cohesion: 0.38
Nodes (4): parseWorkspaceQuery(), matchesTagFilters(), tagFilter, workspaceQuery

### Community 236 - "parseContextPatch"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 246 - "blockedAddress"
Cohesion: 0.50
Nodes (3): disallowedDestination(), blockedAddress(), TestBlockedAddressRanges()

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "vcsTestAPI"
Cohesion: 0.67
Nodes (4): newVCSStub(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 250 - "notification_outbox"
Cohesion: 0.60
Nodes (5): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status

### Community 253 - "Observability"
Cohesion: 0.33
Nodes (5): Health, Log correlation, Metrics, Observability, Traces

### Community 260 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.09
Nodes (33): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+25 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 275 - "Team"
Cohesion: 0.06
Nodes (8): teamStub, policyStatus(), fakeOrganizationStore, OrganizationStore, CreateTeamParams, Team, UpdateTeamParams, stubQuerier

### Community 276 - "getJSON"
Cohesion: 0.16
Nodes (7): getJSON(), ownerAndRepo(), bitbucket, Branch, BranchPage, Group, RepositoryPage

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version, ignore-unfixed, image-ref, name (+4 more)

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 640 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **134 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Querier` connect `CreateWorkspaceParams` to `collectionStub`, `NewCipher`, `Handler`, `stubStore`, `Ssh`, `store.Step`, `newTestAPI`, `api/main.go`, `newRegistryStub`, `.CreateAccess`, `testing.T`, `Pat`, `FederatedClaim`, `Job`, `Cipher`, `servePolicy`, `context.Context`, `stubQuerier`, `NewLayout`, `run`, `stubStore`, `Deps`, `Dispatcher`, `NewContext`, `store.Template`, `ModuleVersion`, `RepoWebhook`, `log/slog.Logger`, `Dispatcher`, `.Exec`, `.CreateProjectAccess`, `Globalvar`, `registryStub`, `.fire`, `deliver_test.go`, `CliAuthSession`, `rsql.Node`, `Vc`, `Module`, `Variable`, `encryptedStore`, `Workspace`, `fakeStore`, `PolicyExemption`, `Action`, `net/http.Handler`, `stubQuerier`, `Version`, `.SetCliAuthSessionIdentity`, `Claims`, `Implementation`, `Collection`, `PolicySet`, `Job`, `.Query`, `Item`, `PolicySetParameter`, `WebhookEvent`, `.CreateProject`, `fakeStore`, `PolicyOverride`, `PolicyAttachment`, `stubStore`, `Agent`, `.QueryRow`, `Dispatcher`, `policyStub`, `Store`, `.CreateOrganization`, `Content`, `fakeQuerier`, `stubQuerier`, `PolicyEvaluation`, `.UpdateNotificationConfiguration`, `.CreateNotificationTrigger`, `startScheduler`, `TeamToken`, `.ListNotificationDeliveriesByWorkspace`, `UpdateStepOutputParams`, `.CountEnabledRunTriggersBySource`, `.UpdateJobOutput`, `.AddNotificationConfigurationTemplate`, `.CreateWebhook`, `.FailCliAuthSession`, `vcsTestAPI`, `.RecordJobPRComment`, `.RecordWebhookDelivery`, `FailStuckRunTriggerEventsParams`, `.ReclaimStuckRunTriggerEvents`, `.ApproveJob`, `.ListGlobalVariableSecretsAfter`, `.ListNotificationSecretsAfter`, `.ListSSHKeySecretsAfter`, `.ListVariableSecretsAfter`, `.ListVCSSecretsAfter`, `.SetJobOverrideSource`, `.UpdateHistoryOutput`, `.UpdateRepoWebhookDeliveryStatus`, `.ListGlobalVariableSecrets`, `.ListNotificationSecrets`, `.ListSSHKeySecrets`, `Team`, `.ListVCSSecrets`, `.DeleteAccess`, `.DeleteExpiredCliAuthSessions`, `.DeleteImplementation`, `.DeleteNotificationConfiguration`, `.DeleteNotificationTrigger`, `.DeletePolicySet`, `.DeleteProject`, `.DeleteProjectAccess`, `.DeleteRepoWebhook`, `.DeleteTag`, `.DeleteVCS`, `.PruneWebhookDeliveries`, `.RearmNotificationOutbox`, `.StampPatLastUsed`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.07603092783505154 - nodes in this community are weakly interconnected._
- **Why does `API` connect `API` to `.listVCSRepositories`, `WriteError`, `net/http.Handler`, `Workspace`, `Module`, `Deps`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.040) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.052941176470588235 - nodes in this community are weakly interconnected._
- **Why does `New()` connect `API` to `WriteError`, `runTriggerAPI`, `run`, `net/http.Handler`, `Workspace`, `newRegistryStub`, `.server`, `Deps`, `testing.T`, `deliver_test.go`, `upstreamCapture`, `vcsTestAPI`, `api/main.go`, `Link`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._