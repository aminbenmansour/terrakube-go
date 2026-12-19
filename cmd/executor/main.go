// Command executor runs Terraform/OpenTofu jobs from the Redis queue and
// exposes health endpoints.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aminbenmansour/terrakube-go/internal/config"
	"github.com/aminbenmansour/terrakube-go/internal/db"
	"github.com/aminbenmansour/terrakube-go/internal/executor"
	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/jobstatus"
	"github.com/aminbenmansour/terrakube-go/internal/logging"
	"github.com/aminbenmansour/terrakube-go/internal/queue"
	"github.com/aminbenmansour/terrakube-go/internal/secretstore"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/telemetry"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
	"github.com/aminbenmansour/terrakube-go/internal/workloadidentity"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "terrakube-executor: %v\n", err)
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
		Service:  "terrakube-executor",
		Env:      cfg.Env,
	})
	if err != nil {
		return err
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownTelemetry(shutdownCtx); err != nil {
			logger.Warn("flush traces", "error", err)
		}
	}()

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

	runner := executor.New(executor.Deps{
		Store:                jobstatus.Wrap(secretstore.Wrap(store.New(pool), cipher), events.Publish),
		Storage:              storeBackend,
		Queue:                q,
		Locker:               db.NewLocker(pool),
		Layout:               tfstate.NewLayout(cfg.Storage.Type),
		Logger:               logger,
		PublicURL:            cfg.PublicURL,
		InternalTokenSecret:  cfg.InternalTokenSecret,
		Binary:               cfg.ExecutorBinary,
		OPA:                  cfg.ExecutorOPA,
		Groovy:               cfg.ExecutorGroovy,
		ToolsRepository:      cfg.ExecutorToolsRepository,
		ToolsBranch:          cfg.ExecutorToolsBranch,
		VCSAllowLocal:        cfg.VCSAllowLocal,
		WorkDir:              cfg.ExecutorWorkDir,
		JobTimeout:           cfg.ExecutorJobTimeout,
		TerraformReleasesURL: cfg.TerraformReleasesURL,
		TofuReleasesURL:      cfg.TofuReleasesURL,
		VersionDir:           cfg.ExecutorVersionDir,
		AgentID:              cfg.ExecutorAgentID,
		StatusEvents:         events,
		WorkloadIdentity:     workloadIdentity,
	})

	go func() {
		if err := runner.Run(ctx); err != nil && ctx.Err() == nil {
			logger.Error("executor stopped", "error", err)
			stop()
		}
	}()

	logger.Info("executor started", "storage", cfg.Storage.Type)

	handler := httpapi.New(httpapi.Deps{
		Logger:       logger,
		Service:      "executor",
		Started:      time.Now(),
		DB:           pool,
		Redis:        q,
		Storage:      storeBackend,
		RateLimit:    cfg.RateLimit,
		RateBurst:    cfg.RateBurst,
		Metrics:      httpapi.NewMetrics(),
		MetricsToken: cfg.MetricsToken,
	})

	return httpapi.Serve(ctx, logger, cfg.ExecutorHTTPAddr, handler, cfg.ShutdownTimeout)
}
