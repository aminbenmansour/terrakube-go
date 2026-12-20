// Command api serves the Terrakube JSON:API, the Terraform TFE-compatible
// endpoints and the state backend.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aminbenmansour/terrakube-go/internal/api"
	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/clilogin"
	"github.com/aminbenmansour/terrakube-go/internal/config"
	"github.com/aminbenmansour/terrakube-go/internal/db"
	"github.com/aminbenmansour/terrakube-go/internal/drift"
	"github.com/aminbenmansour/terrakube-go/internal/execution"
	"github.com/aminbenmansour/terrakube-go/internal/federated"
	graphqlapi "github.com/aminbenmansour/terrakube-go/internal/graphql"
	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/jobstatus"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/logging"
	"github.com/aminbenmansour/terrakube-go/internal/logs"
	"github.com/aminbenmansour/terrakube-go/internal/notification"
	"github.com/aminbenmansour/terrakube-go/internal/pat"
	"github.com/aminbenmansour/terrakube-go/internal/prcomment"
	"github.com/aminbenmansour/terrakube-go/internal/queue"
	"github.com/aminbenmansour/terrakube-go/internal/reconciliation"
	"github.com/aminbenmansour/terrakube-go/internal/registry"
	"github.com/aminbenmansour/terrakube-go/internal/releases"
	"github.com/aminbenmansour/terrakube-go/internal/retention"
	"github.com/aminbenmansour/terrakube-go/internal/runtrigger"
	"github.com/aminbenmansour/terrakube-go/internal/schedule"
	"github.com/aminbenmansour/terrakube-go/internal/secretstore"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/teamtoken"
	"github.com/aminbenmansour/terrakube-go/internal/telemetry"
	"github.com/aminbenmansour/terrakube-go/internal/tfe"
	"github.com/aminbenmansour/terrakube-go/internal/tfoutput"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
	"github.com/aminbenmansour/terrakube-go/internal/ui"
	"github.com/aminbenmansour/terrakube-go/internal/wake"
	"github.com/aminbenmansour/terrakube-go/internal/webhook"
	"github.com/aminbenmansour/terrakube-go/internal/workloadidentity"
	"github.com/aminbenmansour/terrakube-go/migrations"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "terrakube-api: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := logging.New(cfg.LogLevel, cfg.Env)
	slog.SetDefault(logger)

	shutdownTelemetry, err := telemetry.Setup(context.Background(), telemetry.Config{
		Endpoint: cfg.OTLPEndpoint,
		Service:  "terrakube-api",
		Env:      cfg.Env,
	})
	if err != nil {
		return err
	}
	defer shutdownTelemetryWith(logger, shutdownTelemetry)

	cipher, err := secretstore.NewCipher(cfg.EncryptionKeys, cfg.EncryptionActiveKey)
	if err != nil {
		return fmt.Errorf("configure secret encryption: %w", err)
	}
	if cipher == nil {
		logger.Warn("secret encryption is disabled: set TERRAKUBE_ENCRYPTION_KEYS")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if cfg.AutoMigrate {
		if err := db.Migrate(ctx, pool, migrations.Files, "."); err != nil {
			return err
		}
		logger.Info("database migrations applied")
		if cipher != nil {
			changed, err := secretstore.Backfill(ctx, store.New(pool), cipher)
			if err != nil {
				return fmt.Errorf("backfill secret encryption: %w", err)
			}
			if changed > 0 {
				logger.Info("encrypted plaintext secrets", "rows", changed)
			}
		}
	}

	q, err := queue.New(cfg.RedisURL)
	if err != nil {
		return err
	}
	defer q.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = q.Ping(pingCtx)
	cancel()
	if err != nil {
		return err
	}

	events, err := jobstatus.NewBus(cfg.RedisURL)
	if err != nil {
		return err
	}
	defer events.Close()

	storeBackend, err := storage.New(ctx, cfg.Storage)
	if err != nil {
		return err
	}
	logger.Info("storage configured", "type", cfg.Storage.Type)

	var internalAuth *internalauth.Validator
	if cfg.InternalTokenSecret == "" {
		logger.Warn("internal token authentication is disabled: set TERRAKUBE_INTERNAL_TOKEN_SECRET to enable /tfstate/v1")
	} else {
		internalAuth, err = internalauth.NewValidator(cfg.InternalTokenSecret)
		if err != nil {
			return fmt.Errorf("configure internal token authentication: %w", err)
		}
	}

	// Every job status update is published so the UI's GraphQL subscriptions
	// see it, whether the change came from the management API or the executor.
	base := store.New(pool)
	querier := jobstatus.Wrap(secretstore.Wrap(base, cipher), events.Publish)
	reconciliationService := reconciliation.NewService(
		reconciliation.NewPGStore(pool, base), events.Publish)

	var verifiers []internalauth.Verifier
	if cfg.DexEnabled {
		verifiers = append(verifiers, internalauth.NewDexValidator(cfg.DexIssuerURL,
			append([]string{cfg.DexClientID}, cfg.DexExtraAudiences...), cfg.DexAudienceValidation))
		logger.Info("dex token validation enabled", "issuer", cfg.DexIssuerURL)
	}
	var pats *pat.Service
	var teamTokens *teamtoken.Service
	var patService api.PATService
	var teamTokenService api.TeamTokenService
	if cfg.PATSecret != "" {
		pats, err = pat.New(querier, cfg.PATSecret, cfg.AdminGroup)
		if err != nil {
			return fmt.Errorf("configure personal access tokens: %w", err)
		}
		patService = pats
		verifiers = append(verifiers, pats)
		// Team tokens share the PAT secret, as upstream does.
		teamTokens, err = teamtoken.New(querier, cfg.PATSecret, cfg.AdminGroup)
		if err != nil {
			return fmt.Errorf("configure team tokens: %w", err)
		}
		teamTokenService = teamTokens
		verifiers = append(verifiers, teamTokens)
		logger.Info("personal and team access tokens enabled")
	}
	// External OIDC tokens are accepted only when a federated credential
	// matches their issuer, audience and claims.
	verifiers = append(verifiers, federated.New(querier))

	metrics := httpapi.NewMetrics()
	handler := httpapi.New(httpapi.Deps{
		Logger:       logger,
		Service:      "api",
		Started:      time.Now(),
		DB:           pool,
		Redis:        q,
		Storage:      storeBackend,
		RateLimit:    cfg.RateLimit,
		RateBurst:    cfg.RateBurst,
		Metrics:      metrics,
		MetricsToken: cfg.MetricsToken,
	})
	apiDeps := api.Deps{
		Store:              querier,
		Lists:              base,
		Logger:             logger,
		PublicURL:          cfg.PublicURL,
		Storage:            storeBackend,
		AuthToken:          cfg.AuthToken,
		Verifiers:          verifiers,
		PATs:               patService,
		AdminGroup:         cfg.AdminGroup,
		CORSOrigins:        cfg.CORSOrigins,
		VCSAllowLocal:      cfg.VCSAllowLocal,
		WebhookV1Disabled:  cfg.WebhookV1Disabled,
		WebhookV1Secret:    cfg.WebhookV1Secret,
		Queue:              q,
		Layout:             tfstate.NewLayout(cfg.Storage.Type),
		Hostname:           cfg.Hostname,
		ImporterAllowedURL: cfg.ImporterAllowedURL,
		RunTriggerLocker:   db.NewLocker(pool),
	}
	handler.Mount(api.MountPrefix, api.New(apiDeps))
	handler.Mount("/importer/tfcloud", api.NewImporter(api.Deps{
		Store:              querier,
		Storage:            storeBackend,
		Layout:             tfstate.NewLayout(cfg.Storage.Type),
		Logger:             logger,
		PublicURL:          cfg.PublicURL,
		Hostname:           cfg.Hostname,
		ImporterAllowedURL: cfg.ImporterAllowedURL,
		AuthToken:          cfg.AuthToken,
		Verifiers:          verifiers,
		CORSOrigins:        cfg.CORSOrigins,
	}))
	handler.Mount("/pat/v1", api.NewPAT(api.Deps{
		Logger:    logger,
		AuthToken: cfg.AuthToken,
		Verifiers: verifiers,
		PATs:      patService,
	}))
	handler.Mount("/access-token/v1", api.NewAccessToken(api.Deps{
		Logger:       logger,
		AuthToken:    cfg.AuthToken,
		Verifiers:    verifiers,
		CORSOrigins:  cfg.CORSOrigins,
		AdminGroup:   cfg.AdminGroup,
		AccessTokens: querier,
		TeamTokens:   teamTokenService,
	}))
	handler.Mount("/notification/v1", api.NewNotification(api.Deps{
		Store:       querier,
		Logger:      logger,
		AuthToken:   cfg.AuthToken,
		Verifiers:   verifiers,
		CORSOrigins: cfg.CORSOrigins,
	}))
	if !cfg.WebhookV1Disabled {
		handler.Mount("/webhook/v1", webhook.New(webhook.Deps{
			Store:              querier,
			Queue:              q,
			Logger:             logger,
			VCSAllowLocal:      cfg.VCSAllowLocal,
			PRBaseBranchFilter: cfg.WebhookPRBaseBranchFilter,
			V1Secret:           cfg.WebhookV1Secret,
		}))
	}
	handler.Mount("/webhook/v2", webhook.NewShared(webhook.Deps{
		Store:              querier,
		Queue:              q,
		Logger:             logger,
		VCSAllowLocal:      cfg.VCSAllowLocal,
		PRBaseBranchFilter: cfg.WebhookPRBaseBranchFilter,
	}))
	handler.Mount("/doc", api.NewDoc(api.Deps{
		Logger:      logger,
		AuthToken:   cfg.AuthToken,
		Verifiers:   verifiers,
		CORSOrigins: cfg.CORSOrigins,
	}))
	handler.Mount("/policy/v1", api.NewPolicyEvaluation(api.Deps{
		Store:       querier,
		Storage:     storeBackend,
		Layout:      tfstate.NewLayout(cfg.Storage.Type),
		Queue:       q,
		Logger:      logger,
		AuthToken:   cfg.AuthToken,
		Verifiers:   verifiers,
		CORSOrigins: cfg.CORSOrigins,
		AdminGroup:  cfg.AdminGroup,
	}))
	handler.Mount("/proxy/v1", api.NewProxy(api.Deps{
		Store:       querier,
		Logger:      logger,
		AuthToken:   cfg.AuthToken,
		Verifiers:   verifiers,
		CORSOrigins: cfg.CORSOrigins,
		AdminGroup:  cfg.AdminGroup,
	}))
	handler.Mount("/admin/v1/scheduler/reconciliation", api.NewReconciliation(api.Deps{
		Logger:         logger,
		AuthToken:      cfg.AuthToken,
		Verifiers:      verifiers,
		InternalAuth:   internalAuth,
		AdminGroup:     cfg.AdminGroup,
		CORSOrigins:    cfg.CORSOrigins,
		Reconciliation: reconciliationService,
	}))
	handler.Mount("/migrate/v1", api.NewMigrate(api.Deps{
		Store:       querier,
		Storage:     storeBackend,
		Layout:      tfstate.NewLayout(cfg.Storage.Type),
		Logger:      logger,
		AuthToken:   cfg.AuthToken,
		Verifiers:   verifiers,
		CORSOrigins: cfg.CORSOrigins,
		AdminGroup:  cfg.AdminGroup,
	}))
	handler.Mount("/registry/v1", api.NewPublicRegistry(api.Deps{
		Logger:      logger,
		AuthToken:   cfg.AuthToken,
		Verifiers:   verifiers,
		CORSOrigins: cfg.CORSOrigins,
	}))
	handler.Mount("/vcs/v1", api.NewVCS(api.Deps{
		Store:       querier,
		Logger:      logger,
		AuthToken:   cfg.AuthToken,
		Verifiers:   verifiers,
		CORSOrigins: cfg.CORSOrigins,
	}))
	handler.Mount("/callback/v1", api.NewCallback(apiDeps))
	if cfg.TerraformLogin {
		if pats == nil {
			return fmt.Errorf("terraform login requires TERRAKUBE_PAT_SECRET")
		}
		if cfg.DexIssuerURL == "" || cfg.DexClientID == "" {
			return fmt.Errorf("terraform login requires TERRAKUBE_DEX_ISSUER_URL and TERRAKUBE_DEX_CLIENT_ID")
		}
		cookieSigner, err := clilogin.NewCookieSigner(cfg.PATSecret)
		if err != nil {
			return fmt.Errorf("configure terraform login: %w", err)
		}
		loginService := clilogin.NewService(querier,
			clilogin.NewDex(cfg.DexIssuerURL, cfg.DexClientID, cfg.PublicURL+"/oauth/callback"),
			pats, cfg.TerraformLoginDefaultDays, cfg.TerraformLoginMaxDays)
		handler.Mount("/oauth", clilogin.New(clilogin.Deps{
			Service:   loginService,
			Cookie:    cookieSigner,
			PublicURL: cfg.PublicURL,
			Logger:    logger,
		}))
		logger.Info("terraform login enabled", "issuer", cfg.DexIssuerURL)
	}
	tfeDeps := tfe.Deps{
		Store:              querier,
		Storage:            storeBackend,
		Queue:              q,
		Layout:             tfstate.NewLayout(cfg.Storage.Type),
		Logger:             logger,
		PublicURL:          cfg.PublicURL,
		AuthToken:          cfg.AuthToken,
		UploadTicketSecret: cfg.UploadTicketSecret,
		InternalAuth:       internalAuth,
		Verifiers:          verifiers,
		AdminGroup:         cfg.AdminGroup,
		DexClientID:        cfg.DexClientID,
		DexIssuerURL:       cfg.DexIssuerURL,
		TerraformLogin:     cfg.TerraformLogin,
	}
	graphqlDeps := graphqlapi.Deps{
		DB:         pool,
		Events:     events,
		Logger:     logger,
		AuthToken:  cfg.AuthToken,
		Verifiers:  verifiers,
		AdminGroup: cfg.AdminGroup,
	}
	// The UI calls these cross-origin when it is served from another host, and
	// browsers enforce CORS on the HTTP query endpoint just like any other.
	cors := httpapi.CORS(cfg.CORSOrigins)
	handler.Mount("/graphql/api/v1", cors(httpapi.LimitBody(jsonapi.MaxBodyBytes)(graphqlapi.New(graphqlDeps))))
	handler.Mount("/subscriptions", cors(graphqlapi.NewSubscriptions(graphqlDeps)))
	handler.Get("/.well-known/terraform.json", tfe.Discovery(tfeDeps))
	workloadIdentity := workloadidentity.New(workloadidentity.Config{
		Hostname:            cfg.Hostname,
		PublicHostname:      cfg.DynamicCredentialHostname,
		Kid:                 cfg.DynamicCredentialID,
		TTL:                 cfg.DynamicCredentialTTL,
		PublicKeyPath:       cfg.DynamicCredentialPublicKeyPath,
		PrivateKeyPath:      cfg.DynamicCredentialPrivateKeyPath,
		VaultConnectTimeout: cfg.DynamicCredentialVaultConnectTimeout,
		VaultReadTimeout:    cfg.DynamicCredentialVaultReadTimeout,
		VaultDeadline:       cfg.DynamicCredentialVaultDeadline,
	}, logger)
	handler.Get("/.well-known/jwks", workloadIdentity.JWKSHandler())
	handler.Get("/.well-known/openid-configuration", workloadIdentity.OpenIDConfigurationHandler())
	handler.Mount("/remote/tfe/v2", tfe.New(tfeDeps))
	jobOutputDeps := tfoutput.Deps{
		Store:        querier,
		Queue:        q,
		Storage:      storeBackend,
		Layout:       tfstate.NewLayout(cfg.Storage.Type),
		Logger:       logger,
		AuthToken:    cfg.AuthToken,
		InternalAuth: internalAuth,
		Verifiers:    verifiers,
		AdminGroup:   cfg.AdminGroup,
		Locker:       db.NewLocker(pool),
	}
	handler.Mount("/tfoutput/v1", tfoutput.New(jobOutputDeps))
	handler.Mount("/context/v1", tfoutput.NewContext(jobOutputDeps))
	handler.Mount("/logs", logs.New(logs.Deps{
		Queue:              q,
		Store:              querier,
		Logger:             logger,
		AuthToken:          cfg.AuthToken,
		InternalAuth:       internalAuth,
		Verifiers:          verifiers,
		RedisMaxLen:        cfg.LogsRedisMaxLen,
		AppendMaxBytes:     cfg.LogsAppendMaxBytes,
		AppendLineMaxBytes: cfg.LogsAppendLineMaxBytes,
	}))
	executionDeps := execution.Deps{
		Store:        querier,
		Logger:       logger,
		AuthToken:    cfg.AuthToken,
		InternalAuth: internalAuth,
		Verifiers:    verifiers,
	}
	handler.Mount("/version/v1", execution.NewVersion(executionDeps))
	handler.Mount("/execution/v1", execution.NewCapabilities(executionDeps))
	handler.Mount("/tfstate/v1", tfstate.New(tfstate.Deps{
		Store:             querier,
		Storage:           storeBackend,
		Logger:            logger,
		Layout:            tfstate.NewLayout(cfg.Storage.Type),
		Auth:              internalAuth,
		AuthToken:         cfg.AuthToken,
		MaxStateSizeBytes: cfg.StateMaxSizeBytes,
		PublicURL:         cfg.PublicURL,
	}))
	handler.Mount("/terraform/modules/v1", api.NewRegistry(api.Deps{
		Store:               querier,
		Logger:              logger,
		PublicURL:           cfg.PublicURL,
		AuthToken:           cfg.AuthToken,
		Verifiers:           verifiers,
		AdminGroup:          cfg.AdminGroup,
		CORSOrigins:         cfg.CORSOrigins,
		Storage:             storeBackend,
		InternalTokenSecret: cfg.InternalTokenSecret,
	}))
	handler.Mount("/terraform/providers/v1", api.NewProviderRegistry(api.Deps{
		Store:       querier,
		Logger:      logger,
		PublicURL:   cfg.PublicURL,
		AuthToken:   cfg.AuthToken,
		Verifiers:   verifiers,
		AdminGroup:  cfg.AdminGroup,
		CORSOrigins: cfg.CORSOrigins,
	}))

	// The workspace form offers the released Terraform/OpenTofu versions, as
	// upstream's TerraformJsonController and TofuJsonController do. The routes
	// are exact so they cannot shadow the provider and module registries.
	releasesDeps := releases.Deps{Client: &http.Client{Timeout: 30 * time.Second}, TTL: cfg.ReleasesCacheTTL, Logger: logger}
	releasesDeps.URL = cfg.TerraformReleasesURL
	handler.Get("/terraform/index.json", releases.Handler(releasesDeps))
	releasesDeps.URL = cfg.TofuReleasesURL
	handler.Get("/tofu/index.json", releases.Handler(releasesDeps))

	// Upstream's RedirectController: a run deep link under /app, including one
	// whose id still carries the old "run-" prefix, lands on the UI's run page.
	handler.Get("/app/{organizationName}/{workspaceName}/runs/{jobId}", ui.AppRedirect(cfg.PublicURL))

	// The UI is mounted last so every API path wins over the catch-all SPA
	// fallback. Serving it from the API keeps it on one origin, which is why no
	// CORS exception is needed.
	if uiHandler := ui.New(ui.Deps{
		Dir:          cfg.UIDir,
		PublicURL:    cfg.PublicURL,
		DexClientID:  cfg.DexClientID,
		DexAuthority: cfg.DexIssuerURL,
		Logger:       logger,
	}); uiHandler != nil {
		handler.Mount("/", uiHandler)
	}

	if cfg.MetricsToken != "" {
		go metrics.Sample(ctx, logger, metricsSource{store: querier, queue: q}, 30*time.Second)
	}
	// Every replica drains the notification outbox; the claim is a conditional
	// update with SKIP LOCKED, so no leader lock is needed.
	notifications := notification.NewDispatcher(querier, notification.NewDeliverer(true), cfg.PublicURL, logger)
	notifications.Metrics = metrics
	go notifications.Run(ctx)
	// The claim is a conditional update with SKIP LOCKED, so every replica can
	// post pull-request results without a leader lock.
	prComments := prcomment.New(querier, storeBackend, tfstate.NewLayout(cfg.Storage.Type),
		cfg.PublicURL, cfg.VCSAllowLocal, logger)
	go prComments.Run(ctx)
	// Finished webhook runs also publish a commit status, as upstream does.
	commitStatuses := prcomment.NewStatus(querier, storeBackend, tfstate.NewLayout(cfg.Storage.Type),
		cfg.PublicURL, cfg.VCSAllowLocal, logger)
	go commitStatuses.Run(ctx)
	// OAuth VCS tokens are renewed before use; upstream schedules a Quartz job
	// per connection, here a leader-locked sweep refreshes whatever is due.
	vcsRefresher := api.NewVCSRefresher(querier, logger, cfg.VCSAllowLocal, cfg.Hostname)
	vcsRefresher.Locker = db.NewLocker(pool)
	go vcsRefresher.Run(ctx)
	if cfg.ModuleRefreshInterval > 0 {
		refresher := registry.NewRefresher(querier, logger)
		refresher.Interval = cfg.ModuleRefreshInterval
		refresher.VCSAllowLocal = cfg.VCSAllowLocal
		go refresher.Run(ctx)
	}
	// Upstream migrates the remaining v1 webhooks to the shared v2 hook in a
	// startup Quartz job; a failed or slow provider call must not delay serving.
	if cfg.WebhookV1Disabled && cfg.WebhookV1MigrationOnStartup {
		go api.MigrateWebhooksV1ToV2(ctx, apiDeps)
	}
	startScheduler(ctx, logger, pool, querier, q, storeBackend, tfstate.NewLayout(cfg.Storage.Type), cfg.RunTriggerDispatch)

	return httpapi.Serve(ctx, logger, cfg.HTTPAddr, handler, cfg.ShutdownTimeout)
}

// metricsSource feeds the job and queue gauges from the database and Redis.
type metricsSource struct {
	store store.Querier
	queue *queue.Queue
}

func (s metricsSource) JobStatusCounts(ctx context.Context) (map[string]int64, error) {
	rows, err := s.store.CountJobsByStatus(ctx)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.Status] = row.Total
	}
	return counts, nil
}

func (s metricsSource) QueueDepth(ctx context.Context) (int64, error) {
	return s.queue.Depth(ctx, queue.JobsStream)
}

// startScheduler runs the workspace dispatcher on the replica holding a
// session-level Postgres advisory lock, so two API instances never queue the
// same tick twice. A replica that cannot take the lock retries; when the
// holder exits, its connection closes and the next replica takes over.
func startScheduler(ctx context.Context, logger *slog.Logger, pool *pgxpool.Pool, st store.Querier, q *queue.Queue, objects storage.Backend, layout tfstate.Layout, runTriggers bool) {
	go func() {
		for ctx.Err() == nil {
			conn, err := pool.Acquire(ctx)
			if err != nil {
				logger.Warn("schedule dispatcher cannot acquire a connection", "error", err)
				if !waitFor(ctx, 30*time.Second) {
					return
				}
				continue
			}
			var locked bool
			if err := conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", db.SchedulerLockKey).Scan(&locked); err != nil || !locked {
				conn.Release()
				if err != nil {
					logger.Warn("schedule dispatcher lock failed", "error", err)
				}
				if !waitFor(ctx, 30*time.Second) {
					return
				}
				continue
			}
			logger.Info("schedule dispatcher active")
			leaderCtx, loseLeadership := context.WithCancel(ctx)
			// The lock lives on this session. When it dies the lock is gone
			// server-side and another replica elects itself, so stop dispatching
			// instead of duplicating every tick until this process restarts.
			// shortcut: detects a dropped session, not an explicit unlock.
			go watchLease(leaderCtx, conn, loseLeadership, logger)
			if runTriggers {
				go runtrigger.NewDispatcher(st, q, logger).Run(leaderCtx)
			} else {
				logger.Warn("run trigger dispatch is disabled; completed runs will not start downstream runs")
			}
			go (&retention.Sweeper{Store: st, Storage: objects, Logger: logger}).Run(leaderCtx)
			go (&wake.Sweeper{Store: st, Queue: q, Logger: logger}).Run(leaderCtx)
			go (&drift.Dispatcher{Store: st, Storage: objects, Layout: layout, Queue: q, Logger: logger}).Run(leaderCtx)
			schedule.NewDispatcher(st, q, logger).Run(leaderCtx)
			loseLeadership()
			conn.Release()
			if ctx.Err() != nil {
				return
			}
			logger.Info("schedule dispatcher standing by for a new lease")
			if !waitFor(ctx, 30*time.Second) {
				return
			}
		}
	}()
}

// watchLease proves the leader's database session still answers. A dropped
// session releases the advisory lock; see startScheduler.
func watchLease(ctx context.Context, conn *pgxpool.Conn, lost context.CancelFunc, logger *slog.Logger) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			var one int
			if err := conn.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil && ctx.Err() == nil {
				logger.Warn("schedule dispatcher lost its database session", "error", err)
				lost()
				return
			}
		}
	}
}

func shutdownTelemetryWith(logger *slog.Logger, shutdown func(context.Context) error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := shutdown(ctx); err != nil {
		logger.Warn("flush traces", "error", err)
	}
}

func waitFor(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
