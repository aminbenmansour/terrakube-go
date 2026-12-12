// Command registry serves the private module and provider registry protocol,
// the public registry proxy and the registry host's Terraform discovery
// document, for deployments that route the upstream `terrakube-registry` host
// to a separate service.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aminbenmansour/terrakube-go/internal/api"
	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/config"
	"github.com/aminbenmansour/terrakube-go/internal/db"
	"github.com/aminbenmansour/terrakube-go/internal/federated"
	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/logging"
	"github.com/aminbenmansour/terrakube-go/internal/pat"
	"github.com/aminbenmansour/terrakube-go/internal/secretstore"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/teamtoken"
	"github.com/aminbenmansour/terrakube-go/internal/telemetry"
	"github.com/aminbenmansour/terrakube-go/internal/tfe"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "terrakube-registry: %v\n", err)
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
		Service:  "terrakube-registry",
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

	storeBackend, err := storage.New(ctx, cfg.Storage)
	if err != nil {
		return err
	}
	logger.Info("storage configured", "type", cfg.Storage.Type)

	querier := secretstore.Wrap(store.New(pool), cipher)

	var verifiers []internalauth.Verifier
	if cfg.DexEnabled {
		verifiers = append(verifiers, internalauth.NewDexValidator(cfg.DexIssuerURL,
			append([]string{cfg.DexClientID}, cfg.DexExtraAudiences...), cfg.DexAudienceValidation))
		logger.Info("dex token validation enabled", "issuer", cfg.DexIssuerURL)
	}
	if cfg.PATSecret != "" {
		pats, err := pat.New(querier, cfg.PATSecret, cfg.AdminGroup)
		if err != nil {
			return fmt.Errorf("configure personal access tokens: %w", err)
		}
		verifiers = append(verifiers, pats)
		teamTokens, err := teamtoken.New(querier, cfg.PATSecret, cfg.AdminGroup)
		if err != nil {
			return fmt.Errorf("configure team tokens: %w", err)
		}
		verifiers = append(verifiers, teamTokens)
		logger.Info("personal and team access tokens enabled")
	}
	verifiers = append(verifiers, federated.New(querier))

	deps := api.Deps{
		Store:               querier,
		Logger:              logger,
		PublicURL:           cfg.PublicURL,
		AuthToken:           cfg.AuthToken,
		Verifiers:           verifiers,
		AdminGroup:          cfg.AdminGroup,
		CORSOrigins:         cfg.CORSOrigins,
		Storage:             storeBackend,
		InternalTokenSecret: cfg.InternalTokenSecret,
	}

	handler := httpapi.New(httpapi.Deps{
		Logger:       logger,
		Service:      "registry",
		Started:      time.Now(),
		DB:           pool,
		Storage:      storeBackend,
		RateLimit:    cfg.RateLimit,
		RateBurst:    cfg.RateBurst,
		Metrics:      httpapi.NewMetrics(),
		MetricsToken: cfg.MetricsToken,
	})
	handler.Get("/.well-known/terraform.json", tfe.RegistryDiscovery(tfe.Deps{
		PublicURL:      cfg.PublicURL,
		DexClientID:    cfg.DexClientID,
		DexIssuerURL:   cfg.DexIssuerURL,
		TerraformLogin: cfg.TerraformLogin,
	}))
	handler.Mount("/registry/v1", api.NewPublicRegistry(deps))
	handler.Mount("/terraform/modules/v1", api.NewRegistry(deps))
	handler.Mount("/terraform/providers/v1", api.NewProviderRegistry(deps))

	logger.Info("registry started", "addr", cfg.RegistryHTTPAddr)
	return httpapi.Serve(ctx, logger, cfg.RegistryHTTPAddr, handler, cfg.ShutdownTimeout)
}
