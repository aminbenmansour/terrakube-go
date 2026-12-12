# Graph Report - terrakube-go  (2026-12-12)

## Corpus Check
- 807 files · ~451,393 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 23 file(s) not represented in the graph (top: .graphql 10, (none) 6, .example 1)

## Summary
- 7329 nodes · 35989 edges · 353 communities (202 shown, 151 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 5529 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `aa34db81`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.ResponseWriter
- WriteError
- TFE API /remote/tfe/v2/
- rotateValue
- run
- 0001_core.sql
- logSink
- stubQuerier
- clilogin/handler_test.go
- newFixture
- New
- FederatedClaim
- context.Context
- policyStub
- jobs
- store.Job
- executionContext
- Locker
- Flags
- New
- sqlc Generation Config
- Review Focus
- Item
- upstreamCapture
- store.Action
- ProjectAccess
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
- executionContext
- store.Workspace
- NewShared
- newService
- webhookWriteStub
- newExecutionContext
- Go Module Definition
- fakeDex
- testing.T
- newService
- executor-e2e.sh
- releases_test.go
- graphql/collections.go
- store.Tag
- package.json
- Contributing Guide
- stringPtr
- chart
- store.Organization
- Handler
- dex-config.yaml
- tarGzEntries
- New
- models
- github.com/aminbenmansour/terrakube-go/internal/store.Job
- store.Step
- inspect.go
- runTriggerAPI
- Dispatcher
- sshAgentStub
- organization
- getJSON
- stubStore
- Upstream Elide entities (GraphQL surface)
- deliver_test.go
- auth.Identity
- REST contract, captured from upstream
- Schedule
- pat.py
- Load
- TestSetupExportsOneTraceAcrossAQueueHop
- store.History
- newTestService
- time.Time
- Kubernetes
- Executor
- Handler
- newFakeProvider
- dispatcherStore
- environment
- Resolver
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- Service
- where_test.go
- Security policy
- store.Querier
- fakeQuerier
- Module
- ui-rest-inventory.sh
- ModuleVersion
- fake-terraform.sh
- models_gen.go
- authzRequest
- steps
- publish
- ui-smoke.sh
- Repository
- time.Time
- inspect.go
- parser
- capture.sh
- 0008_action.sql
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- fakeStore
- Event
- compare.sh
- start.sh
- 0024_run_trigger_dispatch.sql
- on
- opabinary_test.go
- backup.go
- with
- NewLayout
- API
- idsFrom
- vcsStub
- newStubStore
- fakeQuerier
- net/http.ResponseWriter
- ListSpec
- 0005_graphql_entities.sql
- sshAgentStub
- 0029_provider_module.sql
- vcs
- bitbucket
- time.Duration
- jobflow_test.go
- Parse
- 0030_policy.sql
- azure
- Dispatcher
- .Query
- store.PolicySet
- Job
- artifacts.go
- TeamToken
- github.com/aminbenmansour/terrakube-go/internal/rsql.Node
- backendconfig.go
- net/http.Handler
- transientError
- Dispatcher
- store.Workspace
- PolicySetParameter
- Metrics
- Threat model
- .resolveImportCommands
- .unmarshalOString2ᚕᚖstring
- policy_evaluation
- address
- newRegistryStub
- .QueryRow
- Version
- .QueryRow
- RSQL filters in SQL — design
- store.WebhookEvent
- Service
- store.Workspacetag
- Link
- Vc
- WorkspaceRunTrigger
- 0009_collection.sql
- PolicySetParameter
- Module
- stubStore
- store.Job
- Ssh
- stubStore
- Ssh
- Vc
- NotificationConfigurationConnection
- Secret key rotation — design
- Secret encryption at rest — design
- vcsStub
- Agent
- ui.go
- Provider
- ValidateActiveStep
- bitbucket
- github.com/vektah/gqlparser/v2/ast.SelectionSet
- Implementation
- resolver
- encryptedStore
- PageInfo
- PolicyAttachment
- PolicySetParameter
- .SoftDeletePat
- store.Access
- SendCommitStatus
- io.ReadCloser
- store.Project
- Parse
- fakeBackend
- listQuery
- AccessConnection
- log/slog.Logger
- OrganizationConnection
- workspace_run_trigger
- TemplateConnection
- WorkspaceTagConnection
- webhook
- github.com/jackc/pgx/v5/pgtype.Timestamptz
- .CreateOrganization
- PolicyEvaluation
- Permissions
- Connection
- registryStub
- DB
- ApplyWorkspaceGrants
- rsql/rsql.go
- ListSpec
- store.Address
- collectionStub
- .ListOrganizationIDsByGroupNames
- ProjectEdge
- 0016_cli_auth_session.sql
- Review Focus
- 0031_federated.sql
- newJWKSServer
- steps
- fakeStore
- with
- .CreateRepoWebhookDelivery
- .ListGlobalVariableSecrets
- .IssueCliAuthCode
- vcsTestAPI
- ResourceIdentifier
- content
- Runbook
- ParsePage
- schedule
- image
- postgres
- 0028_team_token.sql
- .ListMigratedWebhooksNeedingRetry
- redis
- .CountEnabledRunTriggersBySource
- process_other.go
- os/exec.Cmd
- 0015_pat.sql
- api
- ingress
- Chart.yaml
- values.yaml
- storage
- redis
- env
- .FindReusablePlanPRComment
- minio
- .RecordJobPRComment
- executor
- postgres
- registry
- .ListGlobalVariableSecretsAfter
- .ListVCSSecretsAfter
- .UpdateHistoryOutput
- .MigrateWorkspaceProject
- .UpdateRepoWebhookDeliveryStatus
- backup.sh
- restore.sh

## God Nodes (most connected - your core abstractions)
1. `executionContext` - 520 edges
2. `Queries` - 372 edges
3. `API` - 350 edges
4. `New()` - 213 edges
5. `WriteError()` - 200 edges
6. `stubQuerier` - 197 edges
7. `param()` - 118 edges
8. `ParseFieldsets()` - 111 edges
9. `WriteResource()` - 88 edges
10. `stubQuerier` - 87 edges

## Surprising Connections (you probably didn't know these)
- `Command` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Report and verification` --references--> `Rotate()`  [INFERRED]
  docs/superpowers/specs/2026-11-25-secret-key-rotation-design.md → internal/secretstore/rotate.go
- `Task 5: Backfill implementation` --references--> `needsEncryption()`  [INFERRED]
  docs/superpowers/plans/2026-11-25-secret-encryption.md → internal/secretstore/backfill.go
- `Task 2: Serve archived logs from `/tfoutput/v1`` --references--> `New()`  [INFERRED]
  docs/superpowers/plans/2026-11-19-m4-run-artifacts.md → internal/tfoutput/handler.go
- `Upgrade` --references--> `TestUpgradeFromV050()`  [INFERRED]
  docs/helm.md → internal/db/upgrade_test.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Compatibility Review Flow** — _opencode_agents_compat_reviewer_compat_reviewer, _opencode_agents_migration_reviewer_migration_reviewer, _opencode_commands_compat_compat_command, _opencode_skills_terrakube_compat_skill_terrakube_compat, docs_compat_compatibility_contract [EXTRACTED 1.00]
- **Local Verification and Smoke Test Flow** — _opencode_commands_verify_verify_command, _opencode_commands_smoke_smoke_command, _opencode_skills_dev_stack_skill_local_dev_stack, agents_verification_suite, readme_smoke_scripts [INFERRED 0.85]
- **sqlc Schema-to-Store Regeneration Flow** — _opencode_skills_sqlc_workflow_skill_sqlc_workflow, _opencode_commands_generate_generate_command, agents_generated_code_off_limits, agents_append_only_migrations, docs_compat_database_schema_parity [INFERRED 0.95]

## Communities (353 total, 151 thin omitted)

### Community 0 - "net/http.ResponseWriter"
Cohesion: 0.05
Nodes (45): WriteResource(), BlockingReason(), configurationVersionResource(), policyCheckOutput(), evaluationRow(), policyTestAPI(), servePolicy(), softEvaluationRow() (+37 more)

### Community 1 - "WriteError"
Cohesion: 0.05
Nodes (81): actionAttrs, federatedAttrs, federatedClaimAttrs, implementationAttrs, itemAttrs, moduleAttrs, notificationConfigurationAttrs, policySetAttrs (+73 more)

### Community 2 - "TFE API /remote/tfe/v2/"
Cohesion: 0.15
Nodes (13): Terrakube Compatibility Skill, GraphQL UI Requirement, Archive Upload Capability UUID, Terraform Discovery Endpoint, Executor Contract, GraphQL and Subscription UI Contract, Internal Executor JWT, Open Compatibility Questions (+5 more)

### Community 3 - "rotateValue"
Cohesion: 0.11
Nodes (25): Task 3: Rotation scan and re-encryption, backfillGlobalVariables(), backfillNotifications(), backfillSSHKeys(), backfillVariables(), backfillVCS(), encryptIfNeeded(), needsEncryption() (+17 more)

### Community 4 - "run"
Cohesion: 0.04
Nodes (105): main(), run(), connect(), main(), run(), main(), run(), main() (+97 more)

### Community 5 - "0001_core.sql"
Cohesion: 0.12
Nodes (22): history, history_workspace_idx, job, job_organization_idx, job_workspace_idx, step, step_job_idx, tag (+14 more)

### Community 6 - "logSink"
Cohesion: 0.09
Nodes (27): LogPublisher, logSink, policyResult, policyViolation, preparedWorkspace, redactor, jobAddressArguments(), TestJobAddressArguments() (+19 more)

### Community 8 - "clilogin/handler_test.go"
Cohesion: 0.28
Nodes (10): CookieSigner, authorize(), doRequest(), newTestHandler(), TestBrokerCallbackErrorRedirectsToTheCLI(), TestBrokerFullFlow(), TestBrokerRejectsBadRequests(), TestConsentRejectsInvalidDays() (+2 more)

### Community 9 - "newFixture"
Cohesion: 0.11
Nodes (33): decodeSecret(), NewValidator(), Sign(), TestParseRejectsExpiredToken(), TestParseRejectsWrongSecret(), testSecret(), TestSignAndParse(), TestValidatorAlgorithmByKeyLength() (+25 more)

### Community 10 - "New"
Cohesion: 0.07
Nodes (49): matchesConfiguredBranch(), prBranchAllowed(), shortBranch(), TestTerrakubeCommandParsing(), matchBranch(), matchTrigger(), branchFromRef(), deliveryID() (+41 more)

### Community 11 - "FederatedClaim"
Cohesion: 0.05
Nodes (32): federatedStub, DexValidator, IssuerKeys, Dex, fakeStore, Service, Store, contains() (+24 more)

### Community 12 - "context.Context"
Cohesion: 0.03
Nodes (3): stubQuerier, SpanID(), NotificationTrigger

### Community 13 - "policyStub"
Cohesion: 0.07
Nodes (4): policyStub, emptyPolicyStore(), derefString(), policyLibDir()

### Community 14 - "jobs"
Cohesion: 0.18
Nodes (10): jobs, test, name, on, pull_request, push, permissions, contents (+2 more)

### Community 15 - "store.Job"
Cohesion: 0.06
Nodes (67): TestSparseFieldsetsForAnotherTypeOmitAttributes(), TestSparseFieldsetsRestrictAttributes(), newGlobalVarStub(), serveGlobalVar(), TestCreateGlobalVariableHidesASensitiveValue(), TestCreateGlobalVariableRejectsALowercaseCategory(), TestCreateGlobalVariableWithoutAKeyConflicts(), TestDeleteGlobalVariableAnswersNoContent() (+59 more)

### Community 17 - "Locker"
Cohesion: 0.32
Nodes (3): Locker, fakeLocker, JobLocker

### Community 18 - "Flags"
Cohesion: 0.28
Nodes (20): Task 1: Role matrix and permission set, adminOnly(), CanApproveJob(), CanDestroyJob(), CanManageCollection(), CanManageJob(), CanManageModule(), CanManagePolicies() (+12 more)

### Community 19 - "New"
Cohesion: 0.06
Nodes (64): pageMeta, newActionStub(), TestCreateActionRequiresAnIDAndAttributes(), TestCreateActionStoresTheCatalogRow(), TestDeleteAction(), TestGetActionAcceptsSlugID(), TestListActionsFiltersTheDrawerExpression(), TestUpdateActionKeepsOmittedAttributes() (+56 more)

### Community 20 - "sqlc Generation Config"
Cohesion: 0.13
Nodes (14): go, emit_empty_slices, emit_interface, emit_json_tags, emit_pointers_for_null_types, out, package, sql_package (+6 more)

### Community 21 - "Review Focus"
Cohesion: 0.09
Nodes (20): Global Constraints, Review Focus, Secret Key Rotation Implementation Plan, Task 1: Paged secret scan queries, Task 2: Regenerate sqlc, Task 5: Operator documentation, Task 6: Graph, full verification and stacked PRs, Approaches considered (+12 more)

### Community 22 - "Item"
Cohesion: 0.06
Nodes (4): collectionStub, Collection, Item, Reference

### Community 23 - "upstreamCapture"
Cohesion: 0.12
Nodes (27): discoveryStub, upstreamCapture, federatedCaptureStore(), capturePathLastID(), captureRelationshipID(), policyCaptureStore(), captureID(), registryCaptureStore() (+19 more)

### Community 24 - "store.Action"
Cohesion: 0.14
Nodes (4): actionFilter, actionStub, parseActionFilter(), Action

### Community 25 - "ProjectAccess"
Cohesion: 0.25
Nodes (3): fakeAccessTokenStore, contains(), ProjectAccess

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
Nodes (58): agentAttrs, atomicResult, authorizationKey, collectionAttrs, createPATRequest, createTeamTokenRequest, discoveryGroup, discoveryRepositoryPage (+50 more)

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

### Community 45 - "store.Workspace"
Cohesion: 0.07
Nodes (20): Executor, policySummary, applyRefusal(), configuredBranch(), destroyRefusal(), runBranchRefusal(), shortRef(), TestWorkspaceLockExemptsItsOwnPRApplyRun() (+12 more)

### Community 46 - "NewShared"
Cohesion: 0.42
Nodes (12): TestSharedAzurePushStartsRun(), TestSharedBitbucketPushStartsRun(), NewShared(), newSharedStub(), postShared(), sharedSignature(), TestSharedBitbucketMultiChangePushStartsRunPerRef(), TestSharedGitHubBadSignatureIsRejected() (+4 more)

### Community 47 - "newService"
Cohesion: 0.19
Nodes (15): decodeSecret(), New(), dexUser(), newFakeStore(), newService(), TestCreateRejectsNonInteractiveUsersAndBadLifetimes(), TestCreateSignsTheUpstreamToken(), TestCreateWithoutExpiryHasNoExp() (+7 more)

### Community 48 - "webhookWriteStub"
Cohesion: 0.08
Nodes (38): fakeHooks, strValue(), baseWebhookPath(), TestDeletingTheLastMigratedWebhookRemovesTheSharedHook(), TestMigratedWebhookRegistersOneSharedHook(), decodeBody(), fakeGitHub(), TestVCSDiscoveryDeniedWithoutPermission() (+30 more)

### Community 49 - "newExecutionContext"
Cohesion: 0.10
Nodes (3): DirectiveRoot, TestUpstreamUIDocumentsMatchTheSchema(), newExecutionContext()

### Community 52 - "testing.T"
Cohesion: 0.02
Nodes (206): expectPermissions(), serveAccessToken(), serveTeamTokens(), TestAccessTokenCurrentTeams(), TestAccessTokenCurrentTeamsWithoutGroups(), TestAccessTokenOrganizationPermissions(), TestAccessTokenOrganizationPermissionsForTheOwner(), TestAccessTokenOrganizationPermissionsWithoutGroups() (+198 more)

### Community 53 - "newService"
Cohesion: 0.20
Nodes (5): stringSlice(), fakeStore, Store, CreatePatParams, Pat

### Community 54 - "executor-e2e.sh"
Cohesion: 0.73
Nodes (5): fail(), req(), executor-e2e.sh script, status(), wait_for()

### Community 55 - "releases_test.go"
Cohesion: 0.29
Nodes (13): Handler(), get(), newTestHandler(), TestRefetchesAfterTheTTL(), TestRejectsNonGet(), TestReportsUnavailableWithoutACachedCopy(), TestServesAndCachesTheIndex(), TestServesEveryPageOfAPagedIndex() (+5 more)

### Community 56 - "graphql/collections.go"
Cohesion: 0.11
Nodes (23): collectionSpec, listArgs, page, accessEdges(), afterString(), column(), jobEdges(), loadPage() (+15 more)

### Community 57 - "store.Tag"
Cohesion: 0.15
Nodes (4): nestedStub, CreateVariableParams, UpdateVariableParams, Variable

### Community 58 - "package.json"
Cohesion: 0.14
Nodes (9): devDependencies, @playwright/test@^1.56.1, name, private, scripts, test, type, suffix (+1 more)

### Community 59 - "Contributing Guide"
Cohesion: 0.24
Nodes (10): /pr Command, /smoke Command, /verify Command, Local Dev Stack, scripts/dev-services.sh Podman Workflow, PR Description Template, Stacked PRs Workflow, Verification Suite (make check / test-race / build) (+2 more)

### Community 60 - "stringPtr"
Cohesion: 0.06
Nodes (61): assertContractJSONAPI(), TestContractDiscoveryAndPing(), TestContractOrganizationEnvelope(), TestContractWorkspaceAndRunEnvelopes(), Discovery(), discoveryDocument(), LoginBlock(), RegistryDiscovery() (+53 more)

### Community 61 - "chart"
Cohesion: 0.22
Nodes (8): if, runs-on, jobs, chart, sbom, name, if, runs-on

### Community 62 - "store.Organization"
Cohesion: 0.08
Nodes (7): missingOrganizationStub, runTriggerStub, templateStub, newTemplateStub(), TestTemplateJSONAPI(), demoOrganizations(), Template

### Community 63 - "Handler"
Cohesion: 0.32
Nodes (3): internalMayRead(), TestInternalMayRead(), Handler

### Community 64 - "dex-config.yaml"
Cohesion: 0.15
Nodes (12): issuer, oauth2, skipApprovalScreen, staticClients, id, name, redirectURIs, secret (+4 more)

### Community 66 - "tarGzEntries"
Cohesion: 0.23
Nodes (12): archiveLimits, tarEntry, tarGzEntries(), TestExtractTarGzEnforcesEntryLimit(), TestExtractTarGzEnforcesFileSizeLimit(), TestExtractTarGzEnforcesTotalSizeLimit(), TestExtractTarGzRejectsHardlinks(), TestExtractTarGzRejectsSymlinks() (+4 more)

### Community 67 - "New"
Cohesion: 0.09
Nodes (30): Deps, EventSource, runAuthorizedQuery(), TestOrganizationQueryIsScopedToTheCaller(), TestUpstreamUIQueriesExecute(), TestDexTokenIsAcceptedOnGraphQL(), TestSubscriptionAcceptsADexConnectionToken(), NewExecutableSchema() (+22 more)

### Community 68 - "models"
Cohesion: 0.05
Nodes (38): model, exec, filename, package, model, model, model, filename (+30 more)

### Community 69 - "github.com/aminbenmansour/terrakube-go/internal/store.Job"
Cohesion: 0.06
Nodes (21): cancelRunStore, gitConfig, reliabilityStore, TestGitSourceDetection(), isCancelledStatus(), transient(), environmentValue(), scriptBranch() (+13 more)

### Community 70 - "store.Step"
Cohesion: 0.07
Nodes (5): jobStub, captureSteps(), policyStatus(), fakeStore, stubQuerier

### Community 71 - "inspect.go"
Cohesion: 0.14
Nodes (4): globalVarStub, variableStore, flowInputs(), Globalvar

### Community 72 - "runTriggerAPI"
Cohesion: 0.35
Nodes (11): newRunTriggerStub(), runTriggerAPI(), runTriggerBody(), TestCreateRunTriggerDerivesOrganizationAndRelationships(), TestCreateRunTriggerEnforcesFanOutLimit(), TestCreateRunTriggerRejectsCycle(), TestCreateRunTriggerRejectsStructuralViolations(), TestDeleteRunTriggerAndContentTypeQuirk() (+3 more)

### Community 73 - "Dispatcher"
Cohesion: 0.25
Nodes (8): actionIcon(), changeAction(), escapeTableCell(), renderChangesTable(), planChangeFor(), TestChangesTableIsCapped(), TestChangesTableRendersActionsAndSkipsNoOps(), planResourceChange

### Community 76 - "organization"
Cohesion: 0.18
Nodes (11): organization, organization_name_uq, globalvar, globalvar_organization_idx, agent, agent_organization_idx, ssh, ssh_organization_idx (+3 more)

### Community 77 - "getJSON"
Cohesion: 0.14
Nodes (10): githubHeaders(), isDigits(), doJSON(), getJSON(), githubOwnerAndRepo(), headerValue(), github, gitlab (+2 more)

### Community 79 - "Upstream Elide entities (GraphQL surface)"
Cohesion: 0.05
Nodes (36): access (Access), Conventions, GenericAuditFields (shared superclass), job (Job), notification_configuration (NotificationConfiguration), notification_trigger (NotificationTrigger), organization, project (+28 more)

### Community 80 - "deliver_test.go"
Cohesion: 0.07
Nodes (44): newDeliveryStub(), TestNotificationDeliveryHistory(), TestNotificationDeliveryHistoryRejectsABadLimit(), TestNotificationDeliveryHistoryUnknownWorkspace(), TestNotificationDeliveryRetry(), TestNotificationDeliveryRetryRejections(), captureJSONServer(), notificationSendAPI() (+36 more)

### Community 81 - "auth.Identity"
Cohesion: 0.07
Nodes (19): groupVerifier, PATService, stubDexVerifier, stubIdentityVerifier, stubPATService, stubTeamTokens, TeamTokenService, fakeVerifier (+11 more)

### Community 84 - "REST contract, captured from upstream"
Cohesion: 0.22
Nodes (7): How these were captured, REST contract, captured from upstream, Shapes worth copying when implementing an M6 resource, What a live upstream actually does, Adding a case, Capturing the upstream contract, Why a hand-minted PAT

### Community 85 - "Schedule"
Cohesion: 0.11
Nodes (13): scheduleStub, newScheduleAPI(), newScheduleStub(), scheduleBody(), scheduleStr(), TestCreateScheduleCopiesAttributesAndDefaultsEnabled(), TestCreateScheduleRejectsForeignTemplate(), TestDeleteScheduleAndCrossWorkspaceLookup() (+5 more)

### Community 86 - "pat.py"
Cohesion: 0.23
Nodes (3): b64url(), main(), pat_secret()

### Community 87 - "Load"
Cohesion: 0.18
Nodes (19): Task 1: Keyring configuration, env(), envBool(), envFirst(), envInt64(), envList(), Load(), ParseLogLevel() (+11 more)

### Community 88 - "TestSetupExportsOneTraceAcrossAQueueHop"
Cohesion: 0.32
Nodes (6): requestLogger(), exportedSpans(), keys(), serviceName(), TestSetupExportsOneTraceAcrossAQueueHop(), TraceID()

### Community 89 - "store.History"
Cohesion: 0.10
Nodes (5): artifactStore, historyStub, GetHistoryBeforeParams, GetHistoryByJobReferenceParams, stubStore

### Community 90 - "newTestService"
Cohesion: 0.11
Nodes (23): AuthorizeRequest, fakeStore, ChallengeS256(), NewCodeVerifier(), TestNewCodeVerifier(), TestPKCEMatchesTheRFCVector(), TestValidateLoopbackRedirect(), ValidateLoopbackRedirect() (+15 more)

### Community 91 - "time.Time"
Cohesion: 0.22
Nodes (17): buildDiagnostics(), buildPlan(), collectChangedSensitivePaths(), contains(), listValue(), nonNilActions(), normalizeAction(), normalizeResourceSensitivities() (+9 more)

### Community 92 - "Kubernetes"
Cohesion: 0.13
Nodes (13): Export, Import, Import and export, Limitations, PostgreSQL and object storage snapshots, Backup and restore, Images, Install (+5 more)

### Community 93 - "Executor"
Cohesion: 0.20
Nodes (5): strPtr(), DeliveryMetrics, deliveryRecorder, Dispatcher, NotificationOutbox

### Community 94 - "Handler"
Cohesion: 0.09
Nodes (26): Claims, Type, ClaimsFromContext(), Classify(), ExtractToken(), TestClassify(), runnerClaims(), New() (+18 more)

### Community 95 - "newFakeProvider"
Cohesion: 0.15
Nodes (31): TestAzureDiscovery(), TestBitbucketCloudDiscovery(), TestBitbucketRequiresToken(), TestBitbucketServerDiscovery(), appConnection(), appKey(), requireAppJWT(), TestGitHubAppBranchesResolveTheRepositoryInstallation() (+23 more)

### Community 96 - "dispatcherStore"
Cohesion: 0.08
Nodes (5): policyNotifyStore, dispatcherStore, FailStuckNotificationOutboxParams, ReclaimStuckNotificationOutboxParams, RecordNotificationOutboxParams

### Community 98 - "environment"
Cohesion: 0.17
Nodes (12): REACT_APP_AUTHORITY, REACT_APP_CLIENT_ID, REACT_APP_REDIRECT_URI, REACT_APP_REGISTRY_URI, REACT_APP_SCOPE, REACT_APP_TERRAKUBE_API_URL, REACT_APP_TERRAKUBE_VERSION, ui (+4 more)

### Community 99 - "Resolver"
Cohesion: 0.10
Nodes (9): ProjectResolver, Resolver, ResolverRoot, SubscriptionResolver, TestOwnerRule(), streamEvents(), TestJobStatusSubscriptionClosesWithTheClient(), TestJobStatusSubscriptionKeepsOnlyTheRequestedWorkspace() (+1 more)

### Community 104 - "where_test.go"
Cohesion: 0.19
Nodes (12): likePattern(), mustParse(), TestWhereCombinesAndOr(), TestWhereEscapesLikeWildcards(), TestWhereNilNode(), TestWhereOperators(), TestWhereRejectsPredicateWithUnsupportedOperator(), TestWhereRejectsUnknownField() (+4 more)

### Community 105 - "Security policy"
Cohesion: 0.33
Nodes (6): Our own checks, Reporting a vulnerability, Scope, Security policy, Supported versions, Triage and exceptions

### Community 106 - "store.Querier"
Cohesion: 0.03
Nodes (4): replay, createTestWorkspace(), CreateSteps(), Queries

### Community 108 - "Module"
Cohesion: 0.10
Nodes (24): isUniqueViolation(), NewRefresher(), redactURL(), testLogger(), testModule(), TestRefreshAllContinuesAfterOneModuleFails(), TestRefreshModuleAddsNewVersions(), TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest() (+16 more)

### Community 110 - "ModuleVersion"
Cohesion: 0.14
Nodes (8): buildModuleArchive(), moduleArchiveKey(), validGitTag(), zipDirectory(), refreshStore, CreateModuleVersionParams, ModuleVersion, UpdateModuleVersionParams

### Community 115 - "models_gen.go"
Cohesion: 0.11
Nodes (6): ComplexityRoot, ProjectConnection, Query, Subscription, WorkspaceConnection, WorkspaceEdge

### Community 116 - "authzRequest"
Cohesion: 0.21
Nodes (20): authzAPI(), authzRequest(), TestOrganizationListIsScopedToTheCaller(), TestOrganizationPermissionMatrix(), TestProjectGrantOfAnotherOrganizationIsNotFound(), TestWorkspaceGrantAllowsTheWrite(), createRunAPI(), createRunStub() (+12 more)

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

### Community 121 - "time.Time"
Cohesion: 0.14
Nodes (12): policyExemptionAttrs, bucket, limiter, decodeTicketSecret(), SignTicket(), TestTicketRejectsMalformedValues(), TestTicketRoundTrip(), ticketSignature() (+4 more)

### Community 122 - "inspect.go"
Cohesion: 0.05
Nodes (69): envWord, zipNames(), backendConfigName(), splitShellWords(), stripBackendConfigArguments(), TestStripBackendConfigArguments(), BuildPayload(), buildSlack() (+61 more)

### Community 123 - "parser"
Cohesion: 0.17
Nodes (12): ParseRSQL(), TestParseRSQLAcceptsUIExpressions(), TestParseRSQLBooleanStructure(), TestParseRSQLComparisons(), TestParseRSQLEmpty(), TestParseRSQLErrors(), And, Compare (+4 more)

### Community 124 - "capture.sh"
Cohesion: 0.60
Nodes (5): pg(), request(), request_as(), capture.sh script, unauthenticated()

### Community 126 - "github.com/aminbenmansour/terrakube-go/internal/rsql.Node"
Cohesion: 0.22
Nodes (9): Deps, ConsentPage(), ErrorPage(), effectivePort(), New(), originMatches(), writeHTML(), writeJSON() (+1 more)

### Community 127 - "fakeStore"
Cohesion: 0.16
Nodes (13): JobQueue, stubJobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue, fakeQueue, JobQueue (+5 more)

### Community 128 - "Event"
Cohesion: 0.33
Nodes (3): fakeEvents, Bus, Event

### Community 133 - "0024_run_trigger_dispatch.sql"
Cohesion: 0.60
Nodes (4): idx_job_workspace_triggered_by_job_id, idx_run_trigger_event_status_created_date, idx_run_trigger_event_status_last_attempt, run_trigger_event

### Community 135 - "on"
Cohesion: 0.40
Nodes (5): on, push, release, tags, types

### Community 139 - "opabinary_test.go"
Cohesion: 0.29
Nodes (10): normalizeVersion(), cachePath(), newResolver(), TestNormalizeVersion(), TestResolveDownloadsAndCachesTheBinary(), TestResolveFallsBackToGitHubReleases(), TestResolveRejectsAnInvalidVersionBeforeTouchingTheDisk(), TestResolveReportsBothDownloadFailures() (+2 more)

### Community 140 - "backup.go"
Cohesion: 0.10
Nodes (33): Archive, ExportOptions, ImportOptions, Report, TableReport, tableSpec, logReport(), main() (+25 more)

### Community 141 - "with"
Cohesion: 0.11
Nodes (19): with, build-args, cache, cache-from, cache-to, context, file, go-version-file (+11 more)

### Community 142 - "NewLayout"
Cohesion: 0.04
Nodes (79): Config, Storage, Review Focus, Task 1: Archive the final step log, Task 2: Serve archived logs from `/tfoutput/v1`, Task 3: Record the state URL and fail on history errors, Task 4: End-to-end coverage, docs and graph, gitOutput() (+71 more)

### Community 143 - "API"
Cohesion: 0.05
Nodes (20): API, atomicOperation, webhookEventAttrs, webhookSyncRef, jsonList(), atomicWorkspaceHref(), isAtomicRequest(), NewProviderRegistry() (+12 more)

### Community 144 - "idsFrom"
Cohesion: 0.17
Nodes (7): NotificationConfigurationResolver, OrganizationResolver, QueryResolver, WorkspaceResolver, organizationScope(), TestOrganizationScope(), idsFrom()

### Community 146 - "vcsStub"
Cohesion: 0.13
Nodes (5): CreateRepoWebhookParams, RepoWebhook, UpdateRepoWebhookRemoteHookParams, UpdateRepoWebhookVCSParams, sharedStub

### Community 147 - "newStubStore"
Cohesion: 0.17
Nodes (38): newCommentServer(), postGitHubComment(), prTrigger(), TestGitHubApplyCommentByAReaderIsRefused(), TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(), TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(), TestGitHubApplyCommentWhenDisabledPostsNotice(), TestGitHubCommentWithoutPRWorkflowIsIgnored() (+30 more)

### Community 149 - "fakeQuerier"
Cohesion: 0.29
Nodes (16): strptr(), addDestination(), defaultFlowTCL(), int64ptr(), newDispatcherForTest(), newFakeStore(), seedCompletedJob(), TestTickDispatchesWhenSerialIncreased() (+8 more)

### Community 150 - "net/http.ResponseWriter"
Cohesion: 0.07
Nodes (8): New(), param(), parseList(), strPtr(), unknownCollection(), writeInUseConflict(), ParseFieldsets(), WriteCollection()

### Community 151 - "ListSpec"
Cohesion: 0.15
Nodes (3): globToRegex(), matchPaths(), pathRegex()

### Community 152 - "0005_graphql_entities.sql"
Cohesion: 0.31
Nodes (10): access, access_workspace_idx, notification_configuration, notification_configuration_org_workspace_idx, notification_configuration_template, notification_configuration_workspace_idx, notification_trigger, notification_trigger_configuration_idx (+2 more)

### Community 153 - "sshAgentStub"
Cohesion: 0.27
Nodes (13): applyChangesFromLog(), bracketElapsed(), parseApplyLine(), reconcileApplyStatuses(), secondsAfter(), applyTestPlan(), TestApplyChangesFromLogInterruptsACancelledStep(), TestApplyChangesFromLogKeepsProgressElapsed() (+5 more)

### Community 154 - "0029_provider_module.sql"
Cohesion: 0.33
Nodes (10): idx_module_version_module_id, implementation, implementation_version_idx, module, module_organization_idx, module_version, provider, provider_organization_idx (+2 more)

### Community 155 - "vcs"
Cohesion: 0.39
Nodes (6): vcs, vcs_organization_idx, idx_repo_webhook_delivery_status, idx_repo_webhook_repository_url, repo_webhook, repo_webhook_delivery

### Community 156 - "bitbucket"
Cohesion: 0.15
Nodes (4): splitGitHubRepository(), githubApp, provider, PullRequestInfo

### Community 157 - "time.Duration"
Cohesion: 0.11
Nodes (12): waitFor(), fakeQueue, envDuration(), TestWorkspaceLockHoldsTheRun(), defaultRetryDelay(), TestCleanupStaleWorkspaces(), cleanupStaleWorkspaces(), backoff() (+4 more)

### Community 158 - "jobflow_test.go"
Cohesion: 0.14
Nodes (29): jobDestroys(), AppliesWithoutApproval(), DefaultSteps(), IsPlanOnly(), Parse(), Seed(), TemplateDestroys(), encode() (+21 more)

### Community 161 - "0030_policy.sql"
Cohesion: 0.21
Nodes (14): project, project_organization_idx, project_organization_name_lower_idx, tag_organization_name_lower_idx, idx_attachment_policy_set, idx_attachment_tag_id, idx_exemption_org, idx_exemption_ws_rule (+6 more)

### Community 162 - "azure"
Cohesion: 0.20
Nodes (7): azureBranch(), azureRepositoryName(), parseAzureSource(), TestParseAzureSource(), azure, azureRepo, BranchPage

### Community 163 - "Dispatcher"
Cohesion: 0.11
Nodes (5): Dispatcher, fakeStore, Store, ListPolicyDriftCandidatesRow, ListPolicySetsForWorkspaceParams

### Community 164 - ".Query"
Cohesion: 0.05
Nodes (12): CountJobsByStatusRow, DBTX, ListActivePolicyExemptionsParams, ListNotificationSecretsAfterParams, ListNotificationSecretsAfterRow, ListNotificationSecretsRow, ListSSHKeySecretsAfterParams, ListSSHKeySecretsAfterRow (+4 more)

### Community 168 - "artifacts.go"
Cohesion: 0.10
Nodes (22): artifactBundle, artifactMatcher, artifactPattern, artifactExcluded(), artifactGlobMatch(), artifactMatches(), TestArtifactExcludedNames(), TestArtifactGlobMatch() (+14 more)

### Community 169 - "TeamToken"
Cohesion: 0.12
Nodes (11): contains(), decodeSecret(), New(), stringPtr(), stringSlice(), CreateTeamTokenParams, SoftDeleteTeamTokenParams, TeamToken (+3 more)

### Community 172 - "net/http.Handler"
Cohesion: 0.05
Nodes (35): authorization, Task 3: `/access-token/v1` permission endpoints, Deps, handler, NewAccessToken(), writeAccessTokenJSON(), requireUUIDParams(), authorizationFrom() (+27 more)

### Community 175 - "Dispatcher"
Cohesion: 0.09
Nodes (33): TestTerminalStatusCleansUpPlanArtifacts(), strptr(), newCandidate(), newDispatcher(), TestDispatchFailureMarksTheJobFailed(), TestSweepDispatchesAnEligibleWorkspace(), TestSweepSkipsWithoutArchivedPlanJSON(), TestSweepSkipsWithoutPolicies() (+25 more)

### Community 176 - "store.Workspace"
Cohesion: 0.24
Nodes (8): at(), Parse(), parseField(), splitStep(), mustParse(), TestParseMatchesQuartzFields(), TestParseRejectsWhatQuartzRejects(), Cron

### Community 177 - "PolicySetParameter"
Cohesion: 0.29
Nodes (9): dexUser(), newFakeStore(), newService(), TestCreateRequiresMembershipAndAnInteractiveUser(), TestCreateSignsTheUpstreamToken(), TestListAndDeleteAreScopedToTheCallersTeams(), testSecret(), TestVerifyRejectsAnExpiredToken() (+1 more)

### Community 179 - "Metrics"
Cohesion: 0.10
Nodes (7): metricsSource, Deps, fakePinger, fakeStats, Metrics, Pinger, StatsSource

### Community 180 - "Threat model"
Cohesion: 0.16
Nodes (8): graphify Knowledge Graph Workflow, Terrakube Go, Health, Log correlation, Metrics, Observability, Traces, Terrakube Go (Project README)

### Community 183 - ".resolveImportCommands"
Cohesion: 0.12
Nodes (15): TestSanitizeGitURL(), branchTip(), configuredBranchName(), isWebhookVia(), requireCommitOnBranch(), mergeStepInputs(), TestMergeStepInputsKeepsTheImportedKey(), confinedDir() (+7 more)

### Community 184 - ".unmarshalOString2ᚕᚖstring"
Cohesion: 0.23
Nodes (7): nestedDocument, effectivePort(), marshalReleases(), nextPageURL(), sameOrigin(), writeIndex(), source

### Community 185 - "policy_evaluation"
Cohesion: 0.22
Nodes (11): idx_notification_outbox_due, idx_notification_outbox_job, idx_notification_outbox_status_last_attempt, notification_outbox, uk_notification_outbox_run_configuration_status, idx_eval_job, idx_eval_job_step, policy_evaluation (+3 more)

### Community 189 - "newRegistryStub"
Cohesion: 0.14
Nodes (24): providerProtocolHandler(), providerRequest(), TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(), TestProviderRegistryDeniesANonMember(), TestProviderRegistryDownloadAnswersNotFound(), TestProviderRegistryDownloadDescribesThePlatform(), TestProviderRegistryListsVersions(), TestModuleRegistryDetails() (+16 more)

### Community 191 - "Version"
Cohesion: 0.13
Nodes (5): filterVersions(), CreateProviderVersionParams, GetProviderVersionByNumberParams, UpdateProviderVersionParams, Version

### Community 192 - ".QueryRow"
Cohesion: 0.23
Nodes (7): applyStepStatus(), sanitizeContextDocument(), sanitizeContextNode(), isTerminal(), writeEndEvent(), writeLiveEvent(), liveEvent

### Community 193 - "RSQL filters in SQL — design"
Cohesion: 0.20
Nodes (9): Approaches considered, Behavior changes, Design, Goals, Intent, Layering, Non-goals, RSQL filters in SQL — design (+1 more)

### Community 195 - "Service"
Cohesion: 0.09
Nodes (12): Service, Store, TokenResponse, cliRedirect(), decodeGroups(), hashCode(), int32Value(), randomToken() (+4 more)

### Community 197 - "Link"
Cohesion: 0.06
Nodes (60): policySetChildren, actionResource(), parseInclude(), collectionResource(), itemResource(), referenceResource(), federatedClaimResource(), federatedResource() (+52 more)

### Community 199 - "WorkspaceRunTrigger"
Cohesion: 0.33
Nodes (7): permissions, permissions, contents, id-token, packages, permissions, permissions

### Community 201 - "0009_collection.sql"
Cohesion: 0.46
Nodes (7): collection, collection_organization_idx, item, item_collection_idx, reference, reference_collection_idx, reference_workspace_idx

### Community 202 - "PolicySetParameter"
Cohesion: 0.22
Nodes (4): contextLock(), mutableQuerier, terminalRaceQuerier, commentServer

### Community 203 - "Module"
Cohesion: 0.15
Nodes (4): CreateModuleParams, GetModuleByOrganizationAndNameParams, Module, UpdateModuleParams

### Community 206 - "store.Job"
Cohesion: 0.07
Nodes (15): statusQuerier, isCancelledStatus(), captureJobs(), driftSourceJob(), applyJobVariables(), jobVariableArguments(), jobWithVariables(), TestApplyJobVariablesAsArgumentsLeavesTheEnvAlone() (+7 more)

### Community 208 - "stubStore"
Cohesion: 0.29
Nodes (7): applyContextPatch(), parseContextPatch(), protectContextRevisions(), readContextValue(), validateContextPath(), writeContextValue(), contextPatchEntry

### Community 210 - "Ssh"
Cohesion: 0.33
Nodes (6): Accepted risks, Assets, Supply chain, Threat model, Threats and controls, Trust boundaries

### Community 211 - "Vc"
Cohesion: 0.29
Nodes (6): cachedOutputs, jobContextResponse, noChangePlan, policyEvaluationContext, structuredOutputStatus, terraformOutput

### Community 214 - "Secret encryption at rest — design"
Cohesion: 0.14
Nodes (13): Approaches considered, Backfill, Columns, Compatibility and docs, Decisions, Envelope, Goals, Intent (+5 more)

### Community 218 - "ui.go"
Cohesion: 0.29
Nodes (8): envConfig(), exists(), New(), TestNoDirectoryMeansNoHandler(), Get(), Deps, handler, Info

### Community 219 - "Provider"
Cohesion: 0.17
Nodes (4): CreateProviderParams, GetProviderByOrganizationAndNameParams, Provider, UpdateProviderParams

### Community 220 - "ValidateActiveStep"
Cohesion: 0.13
Nodes (3): TestEffectiveStepIDFromJTI(), isActiveStepStatus(), ValidateActiveStep()

### Community 221 - "bitbucket"
Cohesion: 0.21
Nodes (7): azureEventTypes(), bitbucketEvents(), diffPaths(), TestBitbucketDiffPaths(), ownerAndRepo(), bitbucket, WebhookSpec

### Community 224 - "Implementation"
Cohesion: 0.17
Nodes (3): CreateImplementationParams, Implementation, UpdateImplementationParams

### Community 225 - "resolver"
Cohesion: 0.33
Nodes (4): executable(), normalizeArch(), normalizeOS(), resolver

### Community 233 - ".SoftDeletePat"
Cohesion: 0.14
Nodes (4): SetJobApprovalTeamParams, SetJobPlanArtifactsParams, SoftDeletePatParams, UpdateJobOutputParams

### Community 235 - "SendCommitStatus"
Cohesion: 0.20
Nodes (10): retryableCommitStatus(), SendCommitStatus(), StatusDescription(), TestAzureCommitStatus(), TestBitbucketCommitStatusIsUnsupported(), TestGitHubCommitStatus(), TestGitLabCommitStatus(), TestGitLabCommitStatusDoesNotRetryAClientError() (+2 more)

### Community 236 - "io.ReadCloser"
Cohesion: 0.06
Nodes (19): cleanupReadCloser, S3, Global Constraints, M4 run logs and artifacts Implementation Plan, Self-review notes, failingBackend, failingKeyBackend, memoryBackend (+11 more)

### Community 237 - "store.Project"
Cohesion: 0.18
Nodes (6): captureAccessRow(), captureGrantProjects(), captureGrantStore(), captureGrantWorkspaces(), captureProjectAccessRow(), fakeWorkspaceStore

### Community 238 - "Parse"
Cohesion: 0.21
Nodes (13): Parse(), dump(), TestParse(), TestParseRejects(), ptr(), seedWorkspaces(), TestListPageBetween(), TestListPageFilters() (+5 more)

### Community 240 - "listQuery"
Cohesion: 0.17
Nodes (9): listQuery, Global Constraints, Review Focus, RSQL filters in SQL — implementation plan, Self-review, Task 1: RSQL parser, Task 2: Store list builder and resource specs, Task 3: Handler cutover (+1 more)

### Community 242 - "log/slog.Logger"
Cohesion: 0.08
Nodes (25): AccessTokenStore, Deps, Validator, shutdownTelemetryWith(), startScheduler(), formatOldKeys(), logReport(), Deps (+17 more)

### Community 244 - "workspace_run_trigger"
Cohesion: 0.43
Nodes (6): template, template_organization_idx, idx_run_trigger_destination, idx_run_trigger_organization, idx_run_trigger_source_enabled, workspace_run_trigger

### Community 248 - "webhook"
Cohesion: 0.43
Nodes (5): idx_webhook_workspace_id, webhook, webhook_event, webhook_delivery, webhook_delivery_created_idx

### Community 249 - "github.com/jackc/pgx/v5/pgtype.Timestamptz"
Cohesion: 0.14
Nodes (9): strPtr(), testLogger(), TestSweepDeletesPolicyArchivesBeforeTheirRows(), TestSweepKeepsGoingAfterOneTableFails(), TestSweepUsesTheUpstreamRetentionWindows(), Store, Sweeper, sweepStore (+1 more)

### Community 252 - "PolicyEvaluation"
Cohesion: 0.26
Nodes (3): GetPolicyEvaluationByJobAndStepParams, PolicyEvaluation, UpsertPolicyEvaluationParams

### Community 254 - "Permissions"
Cohesion: 0.18
Nodes (10): canApproveJob(), canManageCollection(), canManageModule(), canManagePolicies(), canManageProvider(), canManageTemplate(), canManageVcs(), canManageWorkspace() (+2 more)

### Community 255 - "Connection"
Cohesion: 0.12
Nodes (26): disallowedDestination(), newAzure(), TestAzurePullRequestRead(), DiffFiles(), newBitbucket(), TestBitbucketDiffRejectsForeignHost(), TestBitbucketPullRequestComments(), TestBitbucketPullRequestReadsBranchAndDiff() (+18 more)

### Community 258 - "ApplyWorkspaceGrants"
Cohesion: 0.36
Nodes (10): ApplyProjectGrants(), ApplyWorkspaceGrants(), ResolveProject(), ResolveWorkspace(), TestResolveWorkspaceIgnoresAnotherOrganization(), FlagsFromAccess(), FlagsFromProjectAccess(), stringValue() (+2 more)

### Community 259 - "rsql/rsql.go"
Cohesion: 0.27
Nodes (4): And, Compare, Op, Or

### Community 260 - "ListSpec"
Cohesion: 0.40
Nodes (6): exists(), likePattern(), relate(), Attr, Kind, ListSpec

### Community 264 - "collectionStub"
Cohesion: 0.67
Nodes (6): get(), newUI(), TestDeepLinksServeTheIndex(), TestEnvConfigIsNeverCached(), TestMissingAssetsAreNotFound(), TestServesTheIndexAndAssets()

### Community 270 - "0016_cli_auth_session.sql"
Cohesion: 0.83
Nodes (3): cli_auth_session, cli_auth_session_auth_code_hash_idx, cli_auth_session_expires_at_idx

### Community 271 - "Review Focus"
Cohesion: 0.33
Nodes (5): Global Constraints, RBAC: permission resolution and `/access-token/v1` Implementation Plan, Review Focus, Task 2: Queries for teams, access and project access by name, Task 4: Record the contract

### Community 272 - "0031_federated.sql"
Cohesion: 0.83
Nodes (3): federated, federated_claim, idx_federated_claim_federated

### Community 273 - "newJWKSServer"
Cohesion: 0.12
Nodes (22): jwksServer, dexFixture, oidcServer, NewDexValidator(), dexClaims(), newJWKSServer(), newRSAKey(), signDexToken() (+14 more)

### Community 274 - "steps"
Cohesion: 0.29
Nodes (12): steps, runs-on, steps, steps, image-scan, secret-scan, runs-on, steps (+4 more)

### Community 277 - "with"
Cohesion: 0.17
Nodes (12): with, cache, exit-code, format, go-version-file, ignore-unfixed, image-ref, name (+4 more)

### Community 283 - "vcsTestAPI"
Cohesion: 0.60
Nodes (5): newVCSStub(), TestDeleteVCSFreesItsSharedWebhooks(), TestVCSJSONAPI(), TestVCSWorkspaceLink(), vcsTestAPI()

### Community 284 - "ResourceIdentifier"
Cohesion: 0.40
Nodes (4): RelationshipList(), identifierStringAttribute(), RequestRelationship, ResourceIdentifier

### Community 286 - "Runbook"
Cohesion: 0.20
Nodes (10): A run fails, Every request is 401, Metrics or traces are missing, Notifications are not delivered, Pods stuck in an init container, Readiness fails, Restoring, Runbook (+2 more)

### Community 287 - "ParsePage"
Cohesion: 0.60
Nodes (4): ParsePage(), TestParsePage(), TestParsePageRejectsAnOversizedPage(), TestParsePageRejectsBadOffset()

### Community 290 - "image"
Cohesion: 0.14
Nodes (14): repository, tag, repository, tag, image, api, executor, migrate (+6 more)

### Community 293 - "postgres"
Cohesion: 0.25
Nodes (8): POSTGRES_DB, POSTGRES_HOST_AUTH_METHOD, POSTGRES_USER, env, image, options, ports, postgres

### Community 296 - "redis"
Cohesion: 0.33
Nodes (7): TERRAKUBE_TEST_DATABASE_URL, TERRAKUBE_TEST_REDIS_URL, env, env, runs-on, services, integration

### Community 297 - ".CountEnabledRunTriggersBySource"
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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 761 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **151 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `API` connect `API` to `WriteError`, `Link`, `net/http.Handler`, `ModuleVersion`, `log/slog.Logger`, `net/http.ResponseWriter`, `api/main.go`?**
  _High betweenness centrality (0.033) - this node is a cross-community bridge._
- **What connects `TF_HTTP_PASSWORD`, `TF_HTTP_USERNAME`, `TF_IN_AUTOMATION` to the rest of the system?**
  _11 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.ResponseWriter` be split into smaller, more focused modules?**
  _Cohesion score 0.046632751937984496 - nodes in this community are weakly interconnected._
- **Why does `TestUpgradeFromV050()` connect `run` to `testing.T`, `api/main.go`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `WriteError` be split into smaller, more focused modules?**
  _Cohesion score 0.04634901608230946 - nodes in this community are weakly interconnected._
- **Why does `Upgrade` connect `run` to `Kubernetes`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `TFE API /remote/tfe/v2/` be split into smaller, more focused modules?**
  _Cohesion score 0.14761904761904762 - nodes in this community are weakly interconnected._