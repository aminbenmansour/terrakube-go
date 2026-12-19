// Package config loads the runtime configuration for every Terrakube Go
// binary from the environment.
//
// Terrakube Go aims to be deployment-compatible with the upstream Java
// implementation, so where an upstream environment variable exists we accept
// it as an alias for our TERRAKUBE_* name.
package config

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	StorageTypeLocal = "local"
	StorageTypeS3    = "s3"
)

// Config is the configuration shared by the api, executor and registry
// binaries. Individual binaries only read the fields they need.
type Config struct {
	Env                 string
	PublicURL           string
	LogLevel            slog.Level
	DatabaseURL         string
	AutoMigrate         bool
	RedisURL            string
	AuthToken           string
	InternalTokenSecret string
	UploadTicketSecret  string
	// PATSecret signs personal access tokens; empty leaves /pat/v1 disabled.
	PATSecret string
	// EncryptionKeys is the comma-separated id:base64key keyring for secret
	// columns. Empty disables encryption outside production.
	EncryptionKeys string
	// EncryptionActiveKey selects the key used for new ciphertext. Empty uses
	// the first key in the ring.
	EncryptionActiveKey string
	// AdminGroup is the group (or email) allowed to act as instance owner,
	// upstream's io.terrakube.owner.
	AdminGroup        string
	StateMaxSizeBytes int64
	// LogsRedisMaxLen is the approximate cap on a job's live log Redis stream,
	// upstream's io.terrakube.logs.redis-max-len.
	LogsRedisMaxLen int64
	// LogsAppendMaxBytes rejects a /logs batch over this byte cost (96 bytes
	// per line plus its UTF-8 text); zero disables the check, upstream's
	// io.terrakube.logs.append-max-bytes.
	LogsAppendMaxBytes int64
	// LogsAppendLineMaxBytes cuts a line kept in the live stream; zero keeps it
	// whole, upstream's io.terrakube.logs.append-line-max-bytes.
	LogsAppendLineMaxBytes int
	// DynamicCredentialHostname overrides the host in the workload identity
	// issuer URL, upstream's io.terrakube.dynamic.credentials.hostname. Empty
	// uses Hostname.
	DynamicCredentialHostname string
	// DynamicCredentialID is the kid of the workload identity JWKS key,
	// upstream's io.terrakube.dynamic.credentials.kid.
	DynamicCredentialID string
	// DynamicCredentialTTL is how long a workload identity JWT lives,
	// upstream's io.terrakube.dynamic.credentials.ttl (minutes).
	DynamicCredentialTTL time.Duration
	// DynamicCredentialPublicKeyPath and DynamicCredentialPrivateKeyPath are the
	// PEM keys for the workload identity JWKS and token signing.
	DynamicCredentialPublicKeyPath  string
	DynamicCredentialPrivateKeyPath string
	// DynamicCredentialVaultConnectTimeout, DynamicCredentialVaultReadTimeout
	// and DynamicCredentialVaultDeadline bound a Vault JWT login.
	DynamicCredentialVaultConnectTimeout time.Duration
	DynamicCredentialVaultReadTimeout    time.Duration
	DynamicCredentialVaultDeadline       time.Duration
	ShutdownTimeout                      time.Duration
	DexClientID                          string
	DexIssuerURL                         string
	// DexEnabled accepts Dex JWTs as bearer credentials. Off by default so a
	// development stack with no identity provider keeps working.
	DexEnabled bool
	// DexAudienceValidation opts into checking aud, as upstream does.
	DexAudienceValidation bool
	DexExtraAudiences     []string
	TerraformLogin        bool
	// TerraformLoginDefaultDays and MaxDays bound the token lifetime the CLI
	// consent page offers.
	TerraformLoginDefaultDays int
	TerraformLoginMaxDays     int
	// UIDir is the built upstream React UI to serve at /. Empty disables it.
	UIDir string
	// TerraformReleasesURL and TofuReleasesURL are the version indexes the UI
	// reads when it creates a workspace.
	TerraformReleasesURL string
	TofuReleasesURL      string
	// ReleasesCacheTTL is how long a fetched release index is reused.
	ReleasesCacheTTL time.Duration
	// CORSOrigins restricts browser access to the management API. Empty allows
	// any origin, matching the behaviour before this was configurable.
	CORSOrigins []string
	// RateLimit caps requests per second per caller; zero disables it.
	RateLimit int
	// RateBurst is the token bucket size; zero uses RateLimit.
	RateBurst int
	// Hostname is the public host (optionally with port) used in imported state
	// output URLs, upstream's io.terrakube.hostname. Empty falls back to the
	// host of PublicURL.
	Hostname string
	// ImporterAllowedURL is the comma-separated allowlist for the Terraform
	// Cloud importer's X-TFC-Url header, upstream's
	// io.terrakube.importer.allowedUrl.
	ImporterAllowedURL string
	// VCSAllowLocal permits VCS API URLs on loopback or link-local addresses.
	// Off by default so a connection cannot reach cloud metadata or a service
	// on the API host; development stacks with a local provider set it.
	VCSAllowLocal bool
	// RunTriggerDispatch starts the worker that turns a completed run into
	// downstream runs. Off stops new dependent runs without touching the
	// configured edges; upstream's io.terrakube.run-trigger.event-worker-enabled.
	RunTriggerDispatch bool
	// WebhookPRBaseBranchFilter routes a pull request only to workspaces whose
	// configured branch it targets, as upstream's
	// io.terrakube.webhook.pr-base-branch-filter does when enabled.
	WebhookPRBaseBranchFilter bool
	// WebhookV1Disabled answers 404 on /webhook/v1 and forces new shared-provider
	// webhooks to v2; upstream's io.terrakube.webhook.v1.disabled.
	WebhookV1Disabled bool
	// WebhookV1Secret replaces base64(workspace id) as the /webhook/v1 secret.
	// Empty keeps upstream's derivation, which makes the workspace id a
	// credential; setting one secret for every v1 hook closes that.
	WebhookV1Secret string
	// WebhookV1MigrationOnStartup migrates remaining v1 webhooks to the shared
	// v2 hook at startup. Only runs while WebhookV1Disabled is set; upstream's
	// io.terrakube.webhook.v1.migration-on-startup.
	WebhookV1MigrationOnStartup bool
	// MetricsToken guards /metrics. Empty leaves the endpoint disabled.
	MetricsToken string
	// OTLPEndpoint is the OTLP/HTTP collector URL for traces. Empty disables
	// tracing; OTEL_EXPORTER_OTLP_ENDPOINT is accepted as an alias.
	OTLPEndpoint string

	HTTPAddr         string
	ExecutorHTTPAddr string
	RegistryHTTPAddr string

	// ExecutorBinary overrides the Terraform/OpenTofu binary. When empty the
	// executor uses the workspace IaC type and falls back to tofu.
	ExecutorBinary string
	// ExecutorWorkDir is the parent directory for job workspaces.
	ExecutorWorkDir string
	// ExecutorOPA overrides the Open Policy Agent binary used for policy
	// evaluation. Empty resolves the policy set's opa_version, falling back to
	// "opa" on PATH.
	ExecutorOPA string
	// ExecutorGroovy overrides the Groovy launcher used for GROOVY scripts.
	// Empty falls back to "groovy" on PATH, which the executor image provides.
	ExecutorGroovy string
	// ExecutorToolsRepository is the Git repository cloned per job into
	// .terrakube/toolsRepository and added to the Groovy classpath and Bash
	// PATH, so the built-in tool templates can import their classes. Empty
	// disables the clone.
	ExecutorToolsRepository string
	// ExecutorToolsBranch is the branch of the tools repository. Empty clones
	// the repository's default branch.
	ExecutorToolsBranch string
	// ExecutorJobTimeout bounds a single job. Zero disables the timeout.
	ExecutorJobTimeout time.Duration
	// ExecutorVersionDir caches CLI releases the executor installs to satisfy
	// a workspace's version constraint. Empty uses the user cache directory.
	ExecutorVersionDir string
	// ExecutorAgentID runs this executor as that self-hosted agent: it takes
	// only the agent's jobs. Empty runs jobs from the shared queue.
	ExecutorAgentID string
	// ModuleRefreshInterval is how often the API re-reads module git tags.
	// Zero disables the poller.
	ModuleRefreshInterval time.Duration

	Storage Storage
}

// Storage configures where state, run logs and uploaded configuration live.
type Storage struct {
	Type      string
	LocalPath string
	S3        S3
}

// S3 holds the settings for an S3-compatible object store (AWS, MinIO, ...).
type S3 struct {
	Bucket          string
	Region          string
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	UsePathStyle    bool
}

// Load reads configuration from the environment, applying development-friendly
// defaults so that `go run ./cmd/api` works against the compose stack.
func Load() (Config, error) {
	level, err := ParseLogLevel(env("TERRAKUBE_LOG_LEVEL", "info"))
	if err != nil {
		return Config{}, err
	}

	publicURL := strings.TrimRight(env("TERRAKUBE_PUBLIC_URL", "http://localhost:8080"), "/")
	hostname := envFirst([]string{"TERRAKUBE_HOSTNAME", "TerrakubeHostname", "IO_TERRAKUBE_HOSTNAME"}, "")
	if hostname == "" {
		hostname = "localhost:8080"
		if parsed, err := url.Parse(publicURL); err == nil && parsed.Host != "" {
			hostname = parsed.Host
		}
	}
	cfg := Config{
		Env:                                  env("TERRAKUBE_ENV", "dev"),
		PublicURL:                            publicURL,
		Hostname:                             hostname,
		ImporterAllowedURL:                   envFirst([]string{"TERRAKUBE_IMPORTER_ALLOWED_URL", "ImporterAllowedUrl", "IO_TERRAKUBE_IMPORTER_ALLOWEDURL"}, "https://app.terraform.io"),
		LogLevel:                             level,
		DatabaseURL:                          envFirst([]string{"TERRAKUBE_DATABASE_URL", "DATABASE_URL"}, "postgres://terrakube@localhost:5432/terrakube?sslmode=disable"),
		AutoMigrate:                          envBool("TERRAKUBE_AUTO_MIGRATE", true),
		RedisURL:                             envFirst([]string{"TERRAKUBE_REDIS_URL", "REDIS_URL"}, "redis://localhost:6379/0"),
		AuthToken:                            env("TERRAKUBE_AUTH_TOKEN", ""),
		InternalTokenSecret:                  envFirst([]string{"TERRAKUBE_INTERNAL_TOKEN_SECRET", "IO_TERRAKUBE_TOKEN_INTERNAL"}, ""),
		UploadTicketSecret:                   env("TERRAKUBE_UPLOAD_TICKET_SECRET", ""),
		PATSecret:                            env("TERRAKUBE_PAT_SECRET", ""),
		EncryptionKeys:                       env("TERRAKUBE_ENCRYPTION_KEYS", ""),
		EncryptionActiveKey:                  env("TERRAKUBE_ENCRYPTION_ACTIVE_KEY", ""),
		AdminGroup:                           env("TERRAKUBE_ADMIN_GROUP", "TERRAKUBE_ADMIN"),
		StateMaxSizeBytes:                    envInt64([]string{"TERRAKUBE_STATE_MAX_SIZE_BYTES", "IO_TERRAKUBE_STATE_MAX_SIZE_BYTES"}, 104857600),
		LogsRedisMaxLen:                      envInt64Zero([]string{"TERRAKUBE_LOGS_REDIS_MAX_LEN", "LogsRedisMaxLen"}, 200000),
		LogsAppendMaxBytes:                   envInt64Zero([]string{"TERRAKUBE_LOGS_APPEND_MAX_BYTES", "LogsAppendMaxBytes"}, 4194304),
		LogsAppendLineMaxBytes:               int(envInt64Zero([]string{"TERRAKUBE_LOGS_APPEND_LINE_MAX_BYTES", "LogsAppendLineMaxBytes"}, 65536)),
		DynamicCredentialHostname:            envFirst([]string{"TERRAKUBE_DYNAMIC_CREDENTIAL_HOSTNAME", "DynamicCredentialHostname"}, ""),
		DynamicCredentialID:                  envFirst([]string{"TERRAKUBE_DYNAMIC_CREDENTIAL_ID", "DynamicCredentialId"}, "03446895-220d-47e1-9564-4eeaa3691b42"),
		DynamicCredentialTTL:                 time.Duration(envInt64Zero([]string{"TERRAKUBE_DYNAMIC_CREDENTIAL_TTL_MINUTES", "DynamicCredentialTtl"}, 30)) * time.Minute,
		DynamicCredentialPublicKeyPath:       envFirst([]string{"TERRAKUBE_DYNAMIC_CREDENTIAL_PUBLIC_KEY_PATH", "DynamicCredentialPublicKeyPath"}, ""),
		DynamicCredentialPrivateKeyPath:      envFirst([]string{"TERRAKUBE_DYNAMIC_CREDENTIAL_PRIVATE_KEY_PATH", "DynamicCredentialPrivateKeyPath"}, ""),
		DynamicCredentialVaultConnectTimeout: time.Duration(envInt64Zero([]string{"TERRAKUBE_DYNAMIC_CREDENTIAL_VAULT_CONNECT_TIMEOUT_SECONDS", "DynamicCredentialVaultConnectTimeoutSeconds"}, 3)) * time.Second,
		DynamicCredentialVaultReadTimeout:    time.Duration(envInt64Zero([]string{"TERRAKUBE_DYNAMIC_CREDENTIAL_VAULT_READ_TIMEOUT_SECONDS", "DynamicCredentialVaultReadTimeoutSeconds"}, 10)) * time.Second,
		DynamicCredentialVaultDeadline:       time.Duration(envInt64Zero([]string{"TERRAKUBE_DYNAMIC_CREDENTIAL_VAULT_DEADLINE_SECONDS", "DynamicCredentialVaultDeadlineSeconds"}, 20)) * time.Second,
		ShutdownTimeout:                      envDuration("TERRAKUBE_SHUTDOWN_TIMEOUT", 15*time.Second),
		DexClientID:                          env("TERRAKUBE_DEX_CLIENT_ID", "terrakube"),
		DexIssuerURL:                         strings.TrimRight(env("TERRAKUBE_DEX_ISSUER_URL", "http://localhost:5556/dex"), "/"),
		DexEnabled:                           envBool("TERRAKUBE_DEX_ENABLED", false),
		DexAudienceValidation:                envBool("TERRAKUBE_DEX_AUDIENCE_VALIDATION", false),
		DexExtraAudiences:                    envList("TERRAKUBE_DEX_EXTRA_AUDIENCES"),
		TerraformLogin:                       envBool("TERRAKUBE_TERRAFORM_LOGIN_ENABLED", false),
		TerraformLoginDefaultDays:            int(envInt64([]string{"TERRAKUBE_TERRAFORM_LOGIN_DEFAULT_DAYS"}, 30)),
		TerraformLoginMaxDays:                int(envInt64([]string{"TERRAKUBE_TERRAFORM_LOGIN_MAX_DAYS"}, 365)),
		UIDir:                                env("TERRAKUBE_UI_DIR", ""),
		TerraformReleasesURL:                 env("TERRAKUBE_TERRAFORM_RELEASES_URL", "https://releases.hashicorp.com/terraform/index.json"),
		TofuReleasesURL:                      env("TERRAKUBE_TOFU_RELEASES_URL", "https://api.github.com/repos/opentofu/opentofu/releases"),
		ReleasesCacheTTL:                     envDuration("TERRAKUBE_RELEASES_CACHE_TTL", 30*time.Minute),
		CORSOrigins:                          envList("TERRAKUBE_CORS_ORIGINS"),
		RateLimit:                            int(envInt64Zero([]string{"TERRAKUBE_RATE_LIMIT"}, 200)),
		RateBurst:                            int(envInt64Zero([]string{"TERRAKUBE_RATE_BURST"}, 400)),
		VCSAllowLocal:                        envBool("TERRAKUBE_VCS_ALLOW_LOCAL", false),
		RunTriggerDispatch:                   envBool("TERRAKUBE_RUN_TRIGGER_DISPATCH_ENABLED", true),
		WebhookPRBaseBranchFilter:            envBool("TERRAKUBE_WEBHOOK_PR_BASE_BRANCH_FILTER", false),
		WebhookV1Disabled:                    envBool("TERRAKUBE_WEBHOOK_V1_DISABLED", true),
		WebhookV1Secret:                      env("TERRAKUBE_WEBHOOK_V1_SECRET", ""),
		WebhookV1MigrationOnStartup:          envBool("TERRAKUBE_WEBHOOK_V1_MIGRATION_ON_STARTUP", true),
		MetricsToken:                         env("TERRAKUBE_METRICS_TOKEN", ""),
		OTLPEndpoint:                         envFirst([]string{"TERRAKUBE_OTLP_ENDPOINT", "OTEL_EXPORTER_OTLP_ENDPOINT"}, ""),
		HTTPAddr:                             env("TERRAKUBE_HTTP_ADDR", ":8080"),
		ExecutorHTTPAddr:                     env("TERRAKUBE_EXECUTOR_HTTP_ADDR", ":8081"),
		RegistryHTTPAddr:                     env("TERRAKUBE_REGISTRY_HTTP_ADDR", ":8082"),
		ExecutorBinary:                       env("TERRAKUBE_EXECUTOR_BINARY", ""),
		ExecutorWorkDir:                      env("TERRAKUBE_EXECUTOR_WORK_DIR", ""),
		ExecutorOPA:                          env("TERRAKUBE_EXECUTOR_OPA", ""),
		ExecutorGroovy:                       env("TERRAKUBE_EXECUTOR_GROOVY", ""),
		ExecutorToolsRepository:              env("TERRAKUBE_TOOLS_REPOSITORY", ""),
		ExecutorToolsBranch:                  env("TERRAKUBE_TOOLS_BRANCH", ""),
		ExecutorJobTimeout:                   envDuration("TERRAKUBE_EXECUTOR_JOB_TIMEOUT", 2*time.Hour),
		ExecutorVersionDir:                   env("TERRAKUBE_EXECUTOR_VERSION_DIR", ""),
		ExecutorAgentID:                      env("TERRAKUBE_EXECUTOR_AGENT_ID", ""),
		ModuleRefreshInterval:                envDuration("TERRAKUBE_MODULE_REFRESH_INTERVAL", 15*time.Minute),
		Storage: Storage{
			Type:      strings.ToLower(env("TERRAKUBE_STORAGE_TYPE", StorageTypeLocal)),
			LocalPath: env("TERRAKUBE_STORAGE_LOCAL_PATH", ".data"),
			S3: S3{
				Bucket:          env("TERRAKUBE_STORAGE_S3_BUCKET", ""),
				Region:          env("TERRAKUBE_STORAGE_S3_REGION", "us-east-1"),
				Endpoint:        env("TERRAKUBE_STORAGE_S3_ENDPOINT", ""),
				AccessKeyID:     env("TERRAKUBE_STORAGE_S3_ACCESS_KEY_ID", ""),
				SecretAccessKey: env("TERRAKUBE_STORAGE_S3_SECRET_ACCESS_KEY", ""),
				UsePathStyle:    envBool("TERRAKUBE_STORAGE_S3_USE_PATH_STYLE", false),
			},
		},
	}

	// The internal token secret doubles as a capability secret, so deployments
	// that only set it keep working.
	if cfg.UploadTicketSecret == "" {
		cfg.UploadTicketSecret = cfg.InternalTokenSecret
	}

	switch cfg.Storage.Type {
	case StorageTypeLocal:
		if cfg.Storage.LocalPath == "" {
			return Config{}, fmt.Errorf("config: TERRAKUBE_STORAGE_LOCAL_PATH must not be empty")
		}
	case StorageTypeS3:
		if cfg.Storage.S3.Bucket == "" {
			return Config{}, fmt.Errorf("config: TERRAKUBE_STORAGE_S3_BUCKET is required when storage type is %q", StorageTypeS3)
		}
	default:
		return Config{}, fmt.Errorf("config: unknown storage type %q (want %q or %q)", cfg.Storage.Type, StorageTypeLocal, StorageTypeS3)
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("config: database URL must not be empty")
	}
	if cfg.RedisURL == "" {
		return Config{}, fmt.Errorf("config: redis URL must not be empty")
	}
	if (cfg.Env == "prod" || cfg.Env == "production") && strings.TrimSpace(cfg.EncryptionKeys) == "" {
		return Config{}, fmt.Errorf("config: TERRAKUBE_ENCRYPTION_KEYS is required when TERRAKUBE_ENV=production")
	}

	return cfg, nil
}

// ParseLogLevel maps a textual level onto slog.Level.
func ParseLogLevel(value string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return slog.LevelDebug, nil
	case "", "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("config: invalid log level %q (want debug, info, warn or error)", value)
	}
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func envFirst(keys []string, fallback string) string {
	for _, key := range keys {
		if v, ok := os.LookupEnv(key); ok && v != "" {
			return v
		}
	}
	return fallback
}

// envList reads a comma-separated list, trimming blanks so that a trailing
// comma is harmless.
func envList(key string) []string {
	raw := os.Getenv(key)
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var values []string
	for _, value := range strings.Split(raw, ",") {
		if value = strings.TrimSpace(value); value != "" {
			values = append(values, value)
		}
	}
	return values
}

func envBool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return parsed
}

// envInt64Zero is envInt64 for settings where zero is meaningful (a zero rate
// disables the limiter) rather than an absent value.
func envInt64Zero(keys []string, fallback int64) int64 {
	for _, key := range keys {
		v, ok := os.LookupEnv(key)
		if !ok || v == "" {
			continue
		}
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err == nil && parsed >= 0 {
			return parsed
		}
	}
	return fallback
}

func envInt64(keys []string, fallback int64) int64 {
	for _, key := range keys {
		v, ok := os.LookupEnv(key)
		if !ok || v == "" {
			continue
		}
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}
