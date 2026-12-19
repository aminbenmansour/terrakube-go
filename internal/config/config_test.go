package config

import (
	"log/slog"
	"testing"
	"time"
)

var allKeys = []string{
	"TERRAKUBE_ENV",
	"TERRAKUBE_PUBLIC_URL",
	"TERRAKUBE_HOSTNAME",
	"TerrakubeHostname",
	"IO_TERRAKUBE_HOSTNAME",
	"TERRAKUBE_IMPORTER_ALLOWED_URL",
	"ImporterAllowedUrl",
	"IO_TERRAKUBE_IMPORTER_ALLOWEDURL",
	"TERRAKUBE_LOG_LEVEL",
	"TERRAKUBE_DATABASE_URL",
	"DATABASE_URL",
	"TERRAKUBE_AUTO_MIGRATE",
	"TERRAKUBE_REDIS_URL",
	"REDIS_URL",
	"TERRAKUBE_AUTH_TOKEN",
	"TERRAKUBE_DEX_ENABLED",
	"TERRAKUBE_DEX_AUDIENCE_VALIDATION",
	"TERRAKUBE_DEX_EXTRA_AUDIENCES",
	"TERRAKUBE_INTERNAL_TOKEN_SECRET",
	"IO_TERRAKUBE_TOKEN_INTERNAL",
	"TERRAKUBE_STATE_MAX_SIZE_BYTES",
	"IO_TERRAKUBE_STATE_MAX_SIZE_BYTES",
	"TERRAKUBE_LOGS_REDIS_MAX_LEN",
	"LogsRedisMaxLen",
	"TERRAKUBE_LOGS_APPEND_MAX_BYTES",
	"LogsAppendMaxBytes",
	"TERRAKUBE_LOGS_APPEND_LINE_MAX_BYTES",
	"LogsAppendLineMaxBytes",
	"TERRAKUBE_DYNAMIC_CREDENTIAL_HOSTNAME",
	"DynamicCredentialHostname",
	"TERRAKUBE_DYNAMIC_CREDENTIAL_ID",
	"DynamicCredentialId",
	"TERRAKUBE_DYNAMIC_CREDENTIAL_TTL_MINUTES",
	"DynamicCredentialTtl",
	"TERRAKUBE_DYNAMIC_CREDENTIAL_PUBLIC_KEY_PATH",
	"DynamicCredentialPublicKeyPath",
	"TERRAKUBE_DYNAMIC_CREDENTIAL_PRIVATE_KEY_PATH",
	"DynamicCredentialPrivateKeyPath",
	"TERRAKUBE_DYNAMIC_CREDENTIAL_VAULT_CONNECT_TIMEOUT_SECONDS",
	"DynamicCredentialVaultConnectTimeoutSeconds",
	"TERRAKUBE_DYNAMIC_CREDENTIAL_VAULT_READ_TIMEOUT_SECONDS",
	"DynamicCredentialVaultReadTimeoutSeconds",
	"TERRAKUBE_DYNAMIC_CREDENTIAL_VAULT_DEADLINE_SECONDS",
	"DynamicCredentialVaultDeadlineSeconds",
	"TERRAKUBE_SHUTDOWN_TIMEOUT",
	"TERRAKUBE_HTTP_ADDR",
	"TERRAKUBE_EXECUTOR_HTTP_ADDR",
	"TERRAKUBE_REGISTRY_HTTP_ADDR",
	"TERRAKUBE_MODULE_REFRESH_INTERVAL",
	"TERRAKUBE_STORAGE_TYPE",
	"TERRAKUBE_STORAGE_LOCAL_PATH",
	"TERRAKUBE_STORAGE_S3_BUCKET",
	"TERRAKUBE_STORAGE_S3_REGION",
	"TERRAKUBE_STORAGE_S3_ENDPOINT",
	"TERRAKUBE_STORAGE_S3_ACCESS_KEY_ID",
	"TERRAKUBE_STORAGE_S3_SECRET_ACCESS_KEY",
	"TERRAKUBE_STORAGE_S3_USE_PATH_STYLE",
	"TERRAKUBE_ENCRYPTION_KEYS",
	"TERRAKUBE_ENCRYPTION_ACTIVE_KEY",
	"TERRAKUBE_RUN_TRIGGER_DISPATCH_ENABLED",
	"TERRAKUBE_WEBHOOK_PR_BASE_BRANCH_FILTER",
	"TERRAKUBE_WEBHOOK_V1_DISABLED",
	"TERRAKUBE_WEBHOOK_V1_MIGRATION_ON_STARTUP",
	"TERRAKUBE_RATE_LIMIT",
	"TERRAKUBE_RATE_BURST",
	"TERRAKUBE_EXECUTOR_GROOVY",
	"TERRAKUBE_TOOLS_REPOSITORY",
	"TERRAKUBE_TOOLS_BRANCH",
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range allKeys {
		t.Setenv(key, "")
	}
}

func TestRateLimitZeroDisables(t *testing.T) {
	clearEnv(t)
	t.Setenv("TERRAKUBE_RATE_LIMIT", "0")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.RateLimit != 0 {
		t.Errorf("RateLimit = %d, want 0 to disable", cfg.RateLimit)
	}
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Env != "dev" {
		t.Errorf("Env = %q, want dev", cfg.Env)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HTTPAddr = %q, want :8080", cfg.HTTPAddr)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, want info", cfg.LogLevel)
	}
	if cfg.Storage.Type != StorageTypeLocal {
		t.Errorf("Storage.Type = %q, want local", cfg.Storage.Type)
	}
	if cfg.AutoMigrate != true {
		t.Errorf("AutoMigrate = %v, want true", cfg.AutoMigrate)
	}
	if cfg.ShutdownTimeout != 15*time.Second {
		t.Errorf("ShutdownTimeout = %v, want 15s", cfg.ShutdownTimeout)
	}
	if cfg.PublicURL != "http://localhost:8080" {
		t.Errorf("PublicURL = %q, want http://localhost:8080", cfg.PublicURL)
	}
	if cfg.Hostname != "localhost:8080" {
		t.Errorf("Hostname = %q, want localhost:8080", cfg.Hostname)
	}
	if cfg.ImporterAllowedURL != "https://app.terraform.io" {
		t.Errorf("ImporterAllowedURL = %q, want https://app.terraform.io", cfg.ImporterAllowedURL)
	}
	if cfg.StateMaxSizeBytes != 104857600 {
		t.Errorf("StateMaxSizeBytes = %d, want 104857600", cfg.StateMaxSizeBytes)
	}
	if cfg.LogsRedisMaxLen != 200000 || cfg.LogsAppendMaxBytes != 4194304 || cfg.LogsAppendLineMaxBytes != 65536 {
		t.Errorf("log settings = %d/%d/%d, want 200000/4194304/65536",
			cfg.LogsRedisMaxLen, cfg.LogsAppendMaxBytes, cfg.LogsAppendLineMaxBytes)
	}
	if cfg.DynamicCredentialHostname != "" || cfg.DynamicCredentialID != "03446895-220d-47e1-9564-4eeaa3691b42" ||
		cfg.DynamicCredentialTTL != 30*time.Minute ||
		cfg.DynamicCredentialPublicKeyPath != "" || cfg.DynamicCredentialPrivateKeyPath != "" {
		t.Errorf("dynamic credential defaults = %q/%q/%v/%q/%q",
			cfg.DynamicCredentialHostname, cfg.DynamicCredentialID, cfg.DynamicCredentialTTL,
			cfg.DynamicCredentialPublicKeyPath, cfg.DynamicCredentialPrivateKeyPath)
	}
	if cfg.DynamicCredentialVaultConnectTimeout != 3*time.Second ||
		cfg.DynamicCredentialVaultReadTimeout != 10*time.Second ||
		cfg.DynamicCredentialVaultDeadline != 20*time.Second {
		t.Errorf("dynamic credential vault timeouts = %v/%v/%v, want 3s/10s/20s",
			cfg.DynamicCredentialVaultConnectTimeout, cfg.DynamicCredentialVaultReadTimeout,
			cfg.DynamicCredentialVaultDeadline)
	}
	if cfg.ExecutorJobTimeout != 2*time.Hour {
		t.Errorf("ExecutorJobTimeout = %v, want 2h", cfg.ExecutorJobTimeout)
	}
	if cfg.ModuleRefreshInterval != 15*time.Minute {
		t.Errorf("ModuleRefreshInterval = %v, want 15m", cfg.ModuleRefreshInterval)
	}
	if cfg.DexEnabled || cfg.DexAudienceValidation || len(cfg.DexExtraAudiences) != 0 {
		t.Errorf("Dex settings = %v/%v/%v, want disabled with no audience checks",
			cfg.DexEnabled, cfg.DexAudienceValidation, cfg.DexExtraAudiences)
	}
	if cfg.VCSAllowLocal {
		t.Error("VCSAllowLocal = true by default, want false")
	}
	if !cfg.RunTriggerDispatch {
		t.Error("RunTriggerDispatch = false by default, want true")
	}
	if !cfg.WebhookV1Disabled || !cfg.WebhookV1MigrationOnStartup {
		t.Errorf("webhook v1 settings = %v/%v, want disabled with startup migration",
			cfg.WebhookV1Disabled, cfg.WebhookV1MigrationOnStartup)
	}
	if cfg.WebhookPRBaseBranchFilter {
		t.Error("WebhookPRBaseBranchFilter = true by default, want false")
	}
	if cfg.RateLimit != 200 || cfg.RateBurst != 400 {
		t.Errorf("rate limit = %d/%d, want 200/400", cfg.RateLimit, cfg.RateBurst)
	}
	if cfg.PATSecret != "" || cfg.AdminGroup != "TERRAKUBE_ADMIN" {
		t.Errorf("PAT settings = %q/%q, want empty/TERRAKUBE_ADMIN", cfg.PATSecret, cfg.AdminGroup)
	}
	if cfg.TerraformLogin || cfg.TerraformLoginDefaultDays != 30 || cfg.TerraformLoginMaxDays != 365 {
		t.Errorf("login settings = %v/%d/%d, want false/30/365",
			cfg.TerraformLogin, cfg.TerraformLoginDefaultDays, cfg.TerraformLoginMaxDays)
	}
}

func TestLoadOverrides(t *testing.T) {
	clearEnv(t)
	t.Setenv("TERRAKUBE_ENV", "prod")
	t.Setenv("TERRAKUBE_ENCRYPTION_KEYS", "dev:configured")
	t.Setenv("TERRAKUBE_LOG_LEVEL", "debug")
	t.Setenv("TERRAKUBE_AUTO_MIGRATE", "false")
	t.Setenv("TERRAKUBE_STORAGE_TYPE", "s3")
	t.Setenv("TERRAKUBE_STORAGE_S3_BUCKET", "state")
	t.Setenv("TERRAKUBE_PUBLIC_URL", "https://terrakube.example.com/")
	t.Setenv("TerrakubeHostname", "terrakube.example.com:8443")
	t.Setenv("ImporterAllowedUrl", "https://app.terraform.io,https://tfe.example.com/api/v2")
	t.Setenv("TERRAKUBE_EXECUTOR_JOB_TIMEOUT", "45m")
	t.Setenv("TERRAKUBE_MODULE_REFRESH_INTERVAL", "90s")
	t.Setenv("TERRAKUBE_DEX_ENABLED", "true")
	t.Setenv("TERRAKUBE_DEX_AUDIENCE_VALIDATION", "true")
	t.Setenv("TERRAKUBE_DEX_EXTRA_AUDIENCES", "terrakube, second-client")
	t.Setenv("TERRAKUBE_PAT_SECRET", "secret")
	t.Setenv("TERRAKUBE_ADMIN_GROUP", "platform-admins")
	t.Setenv("TERRAKUBE_TERRAFORM_LOGIN_DEFAULT_DAYS", "14")
	t.Setenv("TERRAKUBE_TERRAFORM_LOGIN_MAX_DAYS", "90")
	t.Setenv("TERRAKUBE_VCS_ALLOW_LOCAL", "true")
	t.Setenv("TERRAKUBE_RUN_TRIGGER_DISPATCH_ENABLED", "false")
	t.Setenv("TERRAKUBE_WEBHOOK_PR_BASE_BRANCH_FILTER", "true")
	t.Setenv("TERRAKUBE_WEBHOOK_V1_DISABLED", "false")
	t.Setenv("TERRAKUBE_WEBHOOK_V1_MIGRATION_ON_STARTUP", "false")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.LogLevel != slog.LevelDebug {
		t.Errorf("LogLevel = %v, want debug", cfg.LogLevel)
	}
	if cfg.AutoMigrate {
		t.Error("AutoMigrate = true, want false")
	}
	if cfg.Storage.Type != StorageTypeS3 {
		t.Errorf("Storage.Type = %q, want s3", cfg.Storage.Type)
	}
	if cfg.PublicURL != "https://terrakube.example.com" {
		t.Errorf("PublicURL = %q, want trailing slash trimmed", cfg.PublicURL)
	}
	if cfg.Hostname != "terrakube.example.com:8443" {
		t.Errorf("Hostname = %q, want terrakube.example.com:8443", cfg.Hostname)
	}
	if cfg.ImporterAllowedURL != "https://app.terraform.io,https://tfe.example.com/api/v2" {
		t.Errorf("ImporterAllowedURL = %q, want both entries", cfg.ImporterAllowedURL)
	}
	if cfg.ExecutorJobTimeout != 45*time.Minute {
		t.Errorf("ExecutorJobTimeout = %v, want 45m", cfg.ExecutorJobTimeout)
	}
	if cfg.ModuleRefreshInterval != 90*time.Second {
		t.Errorf("ModuleRefreshInterval = %v, want 90s", cfg.ModuleRefreshInterval)
	}
	if !cfg.DexEnabled || !cfg.DexAudienceValidation {
		t.Errorf("Dex enabled/audience = %v/%v, want true/true", cfg.DexEnabled, cfg.DexAudienceValidation)
	}
	if len(cfg.DexExtraAudiences) != 2 || cfg.DexExtraAudiences[1] != "second-client" {
		t.Errorf("DexExtraAudiences = %v, want [terrakube second-client]", cfg.DexExtraAudiences)
	}
	if cfg.PATSecret != "secret" || cfg.AdminGroup != "platform-admins" {
		t.Errorf("PATSecret/AdminGroup = %q/%q, want secret/platform-admins", cfg.PATSecret, cfg.AdminGroup)
	}
	if cfg.TerraformLoginDefaultDays != 14 || cfg.TerraformLoginMaxDays != 90 {
		t.Errorf("login days = %d/%d, want 14/90", cfg.TerraformLoginDefaultDays, cfg.TerraformLoginMaxDays)
	}
	if !cfg.VCSAllowLocal {
		t.Error("VCSAllowLocal = false, want true")
	}
	if cfg.RunTriggerDispatch {
		t.Error("RunTriggerDispatch = true, want false")
	}
	if cfg.WebhookV1Disabled || cfg.WebhookV1MigrationOnStartup {
		t.Errorf("webhook v1 settings = %v/%v, want both disabled", cfg.WebhookV1Disabled, cfg.WebhookV1MigrationOnStartup)
	}
	if !cfg.WebhookPRBaseBranchFilter {
		t.Error("WebhookPRBaseBranchFilter = false, want true")
	}
}

func TestProductionRequiresEncryptionKeys(t *testing.T) {
	t.Setenv("TERRAKUBE_ENV", "production")
	t.Setenv("TERRAKUBE_ENCRYPTION_KEYS", "")
	if _, err := Load(); err == nil {
		t.Fatal("Load() with production and no keys = nil error, want error")
	}
}

func TestProductionAliasRequiresEncryptionKeys(t *testing.T) {
	t.Setenv("TERRAKUBE_ENV", "prod")
	t.Setenv("TERRAKUBE_ENCRYPTION_KEYS", "")
	if _, err := Load(); err == nil {
		t.Fatal("Load() with prod and no keys = nil error, want error")
	}
}

func TestDevelopmentAllowsMissingEncryptionKeys(t *testing.T) {
	t.Setenv("TERRAKUBE_ENV", "dev")
	t.Setenv("TERRAKUBE_ENCRYPTION_KEYS", "")
	if _, err := Load(); err != nil {
		t.Fatalf("Load() = %v, want nil", err)
	}
}

func TestLoadStateSettings(t *testing.T) {
	clearEnv(t)
	t.Setenv("TERRAKUBE_INTERNAL_TOKEN_SECRET", "secret")
	t.Setenv("TERRAKUBE_STATE_MAX_SIZE_BYTES", "2048")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.InternalTokenSecret != "secret" {
		t.Errorf("InternalTokenSecret = %q, want secret", cfg.InternalTokenSecret)
	}
	if cfg.StateMaxSizeBytes != 2048 {
		t.Errorf("StateMaxSizeBytes = %d, want 2048", cfg.StateMaxSizeBytes)
	}
}

func TestLoadLogSettings(t *testing.T) {
	clearEnv(t)
	t.Setenv("TERRAKUBE_LOGS_REDIS_MAX_LEN", "100")
	t.Setenv("LogsAppendMaxBytes", "0")
	t.Setenv("LogsAppendLineMaxBytes", "2048")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.LogsRedisMaxLen != 100 {
		t.Errorf("LogsRedisMaxLen = %d, want 100", cfg.LogsRedisMaxLen)
	}
	if cfg.LogsAppendMaxBytes != 0 {
		t.Errorf("LogsAppendMaxBytes = %d, want 0 to disable the check", cfg.LogsAppendMaxBytes)
	}
	if cfg.LogsAppendLineMaxBytes != 2048 {
		t.Errorf("LogsAppendLineMaxBytes = %d, want 2048", cfg.LogsAppendLineMaxBytes)
	}
}

func TestLoadWorkloadIdentitySettings(t *testing.T) {
	clearEnv(t)
	t.Setenv("DynamicCredentialHostname", "identity.example.com")
	t.Setenv("DynamicCredentialId", "kid-2")
	t.Setenv("DynamicCredentialTtl", "45")
	t.Setenv("TERRAKUBE_DYNAMIC_CREDENTIAL_PUBLIC_KEY_PATH", "/tmp/public.pem")
	t.Setenv("DynamicCredentialPrivateKeyPath", "/tmp/private.pem")
	t.Setenv("DynamicCredentialVaultConnectTimeoutSeconds", "4")
	t.Setenv("TERRAKUBE_DYNAMIC_CREDENTIAL_VAULT_READ_TIMEOUT_SECONDS", "11")
	t.Setenv("DynamicCredentialVaultDeadlineSeconds", "21")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DynamicCredentialHostname != "identity.example.com" {
		t.Errorf("DynamicCredentialHostname = %q", cfg.DynamicCredentialHostname)
	}
	if cfg.DynamicCredentialID != "kid-2" {
		t.Errorf("DynamicCredentialID = %q, want kid-2", cfg.DynamicCredentialID)
	}
	if cfg.DynamicCredentialTTL != 45*time.Minute {
		t.Errorf("DynamicCredentialTTL = %v, want 45m", cfg.DynamicCredentialTTL)
	}
	if cfg.DynamicCredentialPublicKeyPath != "/tmp/public.pem" || cfg.DynamicCredentialPrivateKeyPath != "/tmp/private.pem" {
		t.Errorf("key paths = %q/%q", cfg.DynamicCredentialPublicKeyPath, cfg.DynamicCredentialPrivateKeyPath)
	}
	if cfg.DynamicCredentialVaultConnectTimeout != 4*time.Second ||
		cfg.DynamicCredentialVaultReadTimeout != 11*time.Second ||
		cfg.DynamicCredentialVaultDeadline != 21*time.Second {
		t.Errorf("vault timeouts = %v/%v/%v, want 4s/11s/21s",
			cfg.DynamicCredentialVaultConnectTimeout, cfg.DynamicCredentialVaultReadTimeout,
			cfg.DynamicCredentialVaultDeadline)
	}
}

func TestLoadRejectsUnknownStorage(t *testing.T) {
	clearEnv(t)
	t.Setenv("TERRAKUBE_STORAGE_TYPE", "gcs")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want unknown storage type error")
	}
}

func TestLoadRejectsS3WithoutBucket(t *testing.T) {
	clearEnv(t)
	t.Setenv("TERRAKUBE_STORAGE_TYPE", "s3")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want missing bucket error")
	}
}

func TestParseLogLevel(t *testing.T) {
	cases := map[string]slog.Level{
		"debug":   slog.LevelDebug,
		"":        slog.LevelInfo,
		"info":    slog.LevelInfo,
		"WARN":    slog.LevelWarn,
		"warning": slog.LevelWarn,
		"error":   slog.LevelError,
	}
	for input, want := range cases {
		got, err := ParseLogLevel(input)
		if err != nil {
			t.Fatalf("ParseLogLevel(%q) error = %v", input, err)
		}
		if got != want {
			t.Errorf("ParseLogLevel(%q) = %v, want %v", input, got, want)
		}
	}

	if _, err := ParseLogLevel("loud"); err == nil {
		t.Fatal("ParseLogLevel(loud) error = nil, want error")
	}
}

func TestDatabaseURLFallback(t *testing.T) {
	clearEnv(t)
	t.Setenv("DATABASE_URL", "postgres://legacy@db/terrakube")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DatabaseURL != "postgres://legacy@db/terrakube" {
		t.Errorf("DatabaseURL = %q, want legacy fallback", cfg.DatabaseURL)
	}

	t.Setenv("TERRAKUBE_DATABASE_URL", "postgres://new@db/terrakube")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DatabaseURL != "postgres://new@db/terrakube" {
		t.Errorf("DatabaseURL = %q, want TERRAKUBE_DATABASE_URL to win", cfg.DatabaseURL)
	}
}

func TestHostnameAndImporterDefaultsFromPublicURL(t *testing.T) {
	clearEnv(t)
	t.Setenv("TERRAKUBE_PUBLIC_URL", "https://terrakube.example.com:9443/")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Hostname != "terrakube.example.com:9443" {
		t.Errorf("Hostname = %q, want host from PublicURL", cfg.Hostname)
	}
	t.Setenv("TERRAKUBE_HOSTNAME", "override.example.com")
	t.Setenv("TERRAKUBE_IMPORTER_ALLOWED_URL", "https://tfe.example.com")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Hostname != "override.example.com" {
		t.Errorf("Hostname = %q, want TERRAKUBE_HOSTNAME", cfg.Hostname)
	}
	if cfg.ImporterAllowedURL != "https://tfe.example.com" {
		t.Errorf("ImporterAllowedURL = %q, want TERRAKUBE_IMPORTER_ALLOWED_URL", cfg.ImporterAllowedURL)
	}
}
