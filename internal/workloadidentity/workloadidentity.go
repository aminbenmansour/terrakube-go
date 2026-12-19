// Package workloadidentity mints the RS512 workload identity JWTs that
// upstream's DynamicCredentialsService gives to runs that request AWS, Azure,
// GCP or Vault dynamic credentials, and publishes the public key and OIDC
// discovery document those clouds and Vault verify the tokens against.
package workloadidentity

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	awsTokenFileName     = "terrakube_config_dynamic_credentials_aws.txt"
	gcpTokenFileName     = "terrakube_dynamic_credentials.json"
	gcpConfigFileName    = "terrakube_config_dynamic_credentials.json"
	maxVaultAttempts     = 2
	vaultResponseMaxSize = 1 << 20
)

// Config is the workload identity configuration, mirroring upstream's
// io.terrakube.dynamic.credentials.* properties.
type Config struct {
	Hostname            string
	PublicHostname      string
	Kid                 string
	TTL                 time.Duration
	PublicKeyPath       string
	PrivateKeyPath      string
	VaultConnectTimeout time.Duration
	VaultReadTimeout    time.Duration
	VaultDeadline       time.Duration
}

// Job identifies the job a workload identity token is minted for.
type Job struct {
	ID               int64
	OrganizationID   string
	OrganizationName string
	WorkspaceID      string
	WorkspaceName    string
	ProjectName      string
}

// Service signs workload identity tokens and serves the public JWKS.
type Service struct {
	cfg    Config
	logger *slog.Logger

	publicOnce sync.Once
	publicKey  *rsa.PublicKey
}

// New builds a workload identity service. Missing key files are tolerated so
// the API still answers its discovery endpoints and the executor fails only
// the runs that need a token, as upstream does.
func New(cfg Config, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{cfg: cfg, logger: logger}
}

// Issuer is the https:// URL used as the issuer and jwks_uri. Upstream always
// emits https, even when PublicURL is http.
func (s *Service) Issuer() string {
	host := s.cfg.Hostname
	if s.cfg.PublicHostname != "" {
		host = s.cfg.PublicHostname
	}
	return "https://" + host
}

// Sign mints an RS512 JWT with upstream's claims for job and audience.
func (s *Service) Sign(job Job, audience string, extraClaims map[string]any) (string, error) {
	key, err := loadPrivateKey(s.cfg.PrivateKeyPath)
	if err != nil {
		return "", err
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":                         fmt.Sprintf("organization:%s:workspace:%s", job.OrganizationName, job.WorkspaceName),
		"jti":                         uuid.NewString(),
		"terrakube_workspace_id":      job.WorkspaceID,
		"terrakube_organization_id":   job.OrganizationID,
		"terrakube_workspace_name":    job.WorkspaceName,
		"terrakube_organization_name": job.OrganizationName,
		"terrakube_job_id":            fmt.Sprintf("%d", job.ID),
		"iat":                         jwt.NewNumericDate(now),
		"iss":                         s.Issuer(),
		"exp":                         jwt.NewNumericDate(now.Add(s.cfg.TTL)),
	}
	if audience != "" {
		claims["aud"] = audience
	}
	if job.ProjectName != "" {
		claims["terrakube_project_name"] = job.ProjectName
	}
	for name, value := range extraClaims {
		claims[name] = value
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS512, claims)
	token.Header["kid"] = s.cfg.Kid
	signed, err := token.SignedString(key)
	if err != nil {
		return "", fmt.Errorf("workload identity: sign token: %w", err)
	}
	return signed, nil
}

// Credentials returns the environment entries and secret values the dynamic
// credentials flags in vars ask for, writing the AWS and GCP credential files
// into dir. Cloud flags without a signing key get an empty token, matching
// upstream (Vault fails instead of sending an empty JWT).
func (s *Service) Credentials(ctx context.Context, job Job, vars map[string]string, dir string) ([]string, []string, error) {
	var env, secrets []string

	if _, ok := vars["ENABLE_DYNAMIC_CREDENTIALS_AZURE"]; ok {
		token := s.generateJWT(job, vars["WORKLOAD_IDENTITY_AUDIENCE_AZURE"], nil)
		env = append(env, "ARM_OIDC_TOKEN="+token)
		if token != "" {
			secrets = append(secrets, token)
		}
	}

	if _, ok := vars["ENABLE_DYNAMIC_CREDENTIALS_VAULT"]; ok {
		jwtToken := s.generateJWT(job, vars["WORKLOAD_IDENTITY_VAULT_AUDIENCE"], nil)
		if jwtToken == "" {
			return nil, nil, errors.New("Vault dynamic credentials: could not generate the workload identity JWT, check the dynamic credentials key configuration")
		}
		vaultAddress := vars["VAULT_ADDR"]
		if strings.TrimSpace(vaultAddress) == "" {
			return nil, nil, errors.New("Vault dynamic credentials: VAULT_ADDR is not set")
		}
		vaultRole := vars["WORKLOAD_IDENTITY_VAULT_ROLE"]
		if strings.TrimSpace(vaultRole) == "" {
			return nil, nil, errors.New("Vault dynamic credentials: WORKLOAD_IDENTITY_VAULT_ROLE is not set")
		}
		authPath := "jwt"
		if value, ok := vars["WORKLOAD_IDENTITY_VAULT_AUTH_PATH"]; ok {
			authPath = value
		}
		namespace, hasNamespace := vars["VAULT_NAMESPACE"]
		token, err := s.vaultLogin(ctx, vaultAddress, vaultRole, authPath, namespace, hasNamespace, jwtToken)
		if err != nil {
			return nil, nil, err
		}
		env = append(env, "VAULT_TOKEN="+token)
		secrets = append(secrets, token)
	}

	if _, ok := vars["ENABLE_DYNAMIC_CREDENTIALS_AWS"]; ok {
		var extra map[string]any
		if strings.EqualFold(vars["ENABLE_AWS_SESSION_TAGS"], "true") {
			extra = map[string]any{"https://aws.amazon.com/tags": awsSessionTags(job)}
		}
		token := s.generateJWT(job, vars["WORKLOAD_IDENTITY_AUDIENCE_AWS"], extra)
		absDir, err := filepath.Abs(dir)
		if err != nil {
			return nil, nil, fmt.Errorf("AWS dynamic credentials: resolve the workspace directory: %w", err)
		}
		path := filepath.Join(absDir, awsTokenFileName)
		if err := os.WriteFile(path, []byte(token), 0o600); err != nil {
			return nil, nil, fmt.Errorf("AWS dynamic credentials: write the token file: %w", err)
		}
		env = append(env,
			"AWS_ROLE_ARN="+vars["WORKLOAD_IDENTITY_ROLE_AWS"],
			"AWS_WEB_IDENTITY_TOKEN_FILE="+path,
		)
		if token != "" {
			secrets = append(secrets, token)
		}
	}

	if _, ok := vars["ENABLE_DYNAMIC_CREDENTIALS_GCP"]; ok {
		token := s.generateJWT(job, vars["WORKLOAD_IDENTITY_AUDIENCE_GCP"], nil)
		absDir, err := filepath.Abs(dir)
		if err != nil {
			return nil, nil, fmt.Errorf("GCP dynamic credentials: resolve the workspace directory: %w", err)
		}
		tokenPath := filepath.Join(absDir, gcpTokenFileName)
		configPath := filepath.Join(absDir, gcpConfigFileName)
		credentials := fmt.Sprintf("{\n    \"access_token\": \"%s\"\n} ", token)
		config := fmt.Sprintf(gcpConfigTemplate,
			vars["WORKLOAD_IDENTITY_AUDIENCE_GCP"],
			vars["WORKLOAD_IDENTITY_SERVICE_ACCOUNT_EMAIL"])
		config = strings.ReplaceAll(config, "${WORKSPACE_DIRECTORY}", absDir)
		if err := os.WriteFile(tokenPath, []byte(credentials), 0o600); err != nil {
			return nil, nil, fmt.Errorf("GCP dynamic credentials: write the token file: %w", err)
		}
		if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
			return nil, nil, fmt.Errorf("GCP dynamic credentials: write the config file: %w", err)
		}
		env = append(env, "GOOGLE_APPLICATION_CREDENTIALS="+configPath)
		if token != "" {
			secrets = append(secrets, token)
		}
	}

	return env, secrets, nil
}

const gcpConfigTemplate = `{
    "type": "external_account",
    "audience": "%s",
    "subject_token_type": "urn:ietf:params:oauth:token-type:jwt",
    "token_url": "https://sts.googleapis.com/v1/token",
    "service_account_impersonation_url": "https://iamcredentials.googleapis.com/v1/projects/-/serviceAccounts/%s:generateAccessToken",
    "credential_source": {
      "file": "${WORKSPACE_DIRECTORY}/terrakube_dynamic_credentials.json",
      "format": {
        "type": "json",
        "subject_token_field_name": "access_token"
      }
    }
  }`

func (s *Service) generateJWT(job Job, audience string, extraClaims map[string]any) string {
	if strings.TrimSpace(s.cfg.PrivateKeyPath) == "" {
		s.logger.Error("DynamicCredentialPrivateKeyPath not set, to generate Dynamic Credentials the value is need it")
		return ""
	}
	token, err := s.Sign(job, audience, extraClaims)
	if err != nil {
		s.logger.Error("could not generate the workload identity token", "error", err)
		return ""
	}
	return token
}

// awsSessionTags builds the https://aws.amazon.com/tags claim, using the same
// tag names, sanitization and 256-character cap as upstream.
func awsSessionTags(job Job) map[string]any {
	principalTags := map[string][]string{
		"terrakube:org":       {sanitizeTag(job.OrganizationName)},
		"terrakube:workspace": {sanitizeTag(job.WorkspaceName)},
	}
	keys := []string{"terrakube:org", "terrakube:workspace"}
	if job.ProjectName != "" {
		principalTags["terrakube:project"] = []string{sanitizeTag(job.ProjectName)}
		keys = append(keys, "terrakube:project")
	}
	return map[string]any{
		"principal_tags":      principalTags,
		"transitive_tag_keys": keys,
	}
}

func sanitizeTag(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case strings.ContainsRune(" _.:/=+@-", r):
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	runes := []rune(b.String())
	if len(runes) > 256 {
		return string(runes[:256])
	}
	return string(runes)
}

func (s *Service) vaultDeadlineError() error {
	return fmt.Errorf("Vault dynamic credentials: no response from Vault within %d seconds",
		int(s.cfg.VaultDeadline/time.Second))
}

// vaultLogin posts role and jwt to Vault's login endpoint inside the overall
// deadline. Transient failures (I/O, 5xx) are retried once; a 4xx is Vault
// saying no. Response bodies, the JWT and the client token never reach logs
// or error messages.
func (s *Service) vaultLogin(ctx context.Context, address, role, authPath, namespace string, hasNamespace bool, jwtToken string) (string, error) {
	payload, err := json.Marshal(map[string]string{"role": role, "jwt": jwtToken})
	if err != nil {
		return "", errors.New("Vault dynamic credentials: could not build the login request")
	}
	loginURL := fmt.Sprintf("%s/v1/auth/%s/login", address, authPath)
	deadline := time.Now().Add(s.cfg.VaultDeadline)
	var lastFailure error

	for attempt := 1; attempt <= maxVaultAttempts; attempt++ {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return "", s.vaultDeadlineError()
		}
		attemptTimeout := remaining
		overallBound := true
		if s.cfg.VaultReadTimeout > 0 && s.cfg.VaultReadTimeout < attemptTimeout {
			attemptTimeout = s.cfg.VaultReadTimeout
			overallBound = false
		}
		attemptCtx, cancel := context.WithTimeout(ctx, attemptTimeout)
		connectTimeout := s.cfg.VaultConnectTimeout
		if connectTimeout <= 0 || connectTimeout > remaining {
			connectTimeout = remaining
		}
		transport := &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout: connectTimeout,
			}).DialContext,
		}
		client := &http.Client{
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		req, reqErr := http.NewRequestWithContext(attemptCtx, http.MethodPost, loginURL, bytes.NewReader(payload))
		if reqErr != nil {
			cancel()
			transport.CloseIdleConnections()
			return "", errors.New("Vault dynamic credentials: could not build the login request")
		}
		req.Header.Set("Content-Type", "application/json")
		if hasNamespace {
			req.Header.Set("X-Vault-Namespace", namespace)
		}

		resp, doErr := client.Do(req)
		if doErr != nil {
			timedOutOverall := overallBound && errors.Is(attemptCtx.Err(), context.DeadlineExceeded)
			cancel()
			transport.CloseIdleConnections()
			if timedOutOverall {
				return "", s.vaultDeadlineError()
			}
			if ctx.Err() != nil {
				if errors.Is(ctx.Err(), context.DeadlineExceeded) {
					return "", s.vaultDeadlineError()
				}
				return "", errors.New("Vault dynamic credentials: interrupted while waiting for Vault")
			}
			desc := "connection error"
			if errors.Is(attemptCtx.Err(), context.DeadlineExceeded) || errors.Is(doErr, context.DeadlineExceeded) {
				desc = "timeout"
			}
			lastFailure = fmt.Errorf("Vault dynamic credentials: Vault login failed (%s)", desc)
			s.logger.Warn("Vault login attempt failed",
				"attempt", attempt, "of", maxVaultAttempts, "failure", desc)
			continue
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, vaultResponseMaxSize))
		_ = resp.Body.Close()
		status := resp.StatusCode
		timedOutReading := errors.Is(attemptCtx.Err(), context.DeadlineExceeded)
		cancel()
		transport.CloseIdleConnections()

		if readErr != nil {
			if overallBound && timedOutReading {
				return "", s.vaultDeadlineError()
			}
			if ctx.Err() != nil {
				if errors.Is(ctx.Err(), context.DeadlineExceeded) {
					return "", s.vaultDeadlineError()
				}
				return "", errors.New("Vault dynamic credentials: interrupted while waiting for Vault")
			}
			desc := "connection error"
			if timedOutReading {
				desc = "timeout"
			}
			lastFailure = fmt.Errorf("Vault dynamic credentials: Vault login failed (%s)", desc)
			s.logger.Warn("Vault login attempt failed",
				"attempt", attempt, "of", maxVaultAttempts, "failure", desc)
			continue
		}

		if status < 200 || status >= 300 {
			if status >= 500 && status <= 599 {
				lastFailure = fmt.Errorf("Vault dynamic credentials: Vault login failed (HTTP %d)", status)
				s.logger.Warn("Vault login attempt failed",
					"attempt", attempt, "of", maxVaultAttempts, "failure", fmt.Sprintf("HTTP %d", status))
				continue
			}
			if status >= 400 && status < 500 {
				return "", fmt.Errorf("Vault dynamic credentials: Vault rejected the login with HTTP %d, check the role, audience and auth path", status)
			}
			return "", fmt.Errorf("Vault dynamic credentials: Vault answered the login with HTTP %d, check VAULT_ADDR and the auth path", status)
		}
		return extractVaultToken(body)
	}
	if lastFailure != nil {
		return "", lastFailure
	}
	return "", s.vaultDeadlineError()
}

func extractVaultToken(body []byte) (string, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return "", errors.New("Vault dynamic credentials: Vault returned an empty response")
	}
	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", errors.New("Vault dynamic credentials: Vault returned a response that is not valid JSON")
	}
	auth, ok := parsed["auth"].(map[string]any)
	if !ok {
		return "", errors.New("Vault dynamic credentials: Vault response does not contain auth.client_token")
	}
	token, ok := auth["client_token"].(string)
	if !ok || strings.TrimSpace(token) == "" {
		return "", errors.New("Vault dynamic credentials: Vault response does not contain auth.client_token")
	}
	return token, nil
}

// JWKSHandler serves /.well-known/jwks. The public key is read once, as
// upstream's JwksController caches it; a missing key still answers 200 with
// {"keys":null}.
func (s *Service) JWKSHandler() http.HandlerFunc {
	s.publicOnce.Do(func() {
		key, err := loadPublicKey(s.cfg.PublicKeyPath)
		if err != nil {
			s.logger.Error("could not load the workload identity public key", "error", err)
			return
		}
		s.publicKey = key
	})
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		type jwk struct {
			Kty string `json:"kty"`
			Use string `json:"use"`
			N   string `json:"n"`
			E   string `json:"e"`
			Kid string `json:"kid"`
			Alg string `json:"alg"`
		}
		var keys []jwk
		if s.publicKey != nil {
			keys = append(keys, jwk{
				Kty: "RSA",
				Use: "sig",
				N:   base64.RawURLEncoding.EncodeToString(s.publicKey.N.Bytes()),
				E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(s.publicKey.E)).Bytes()),
				Kid: s.cfg.Kid,
				Alg: "RS512",
			})
		}
		payload, err := json.Marshal(struct {
			Keys []jwk `json:"keys"`
		}{Keys: keys})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(payload)
	}
}

// OpenIDConfigurationHandler serves /.well-known/openid-configuration with
// the fields upstream's OpenIdConfigurationController publishes.
func (s *Service) OpenIDConfigurationHandler() http.HandlerFunc {
	issuer := s.Issuer()
	payload, _ := json.Marshal(struct {
		Issuer      string   `json:"issuer"`
		JwksURI     string   `json:"jwks_uri"`
		Response    []string `json:"response_types_supported"`
		Claims      []string `json:"claims_supported"`
		Algs        []string `json:"id_token_signing_alg_values_supported"`
		Scopes      []string `json:"scopes_supported"`
		SubjectType []string `json:"subject_types_supported"`
	}{
		Issuer:   issuer,
		JwksURI:  issuer + "/.well-known/jwks",
		Response: []string{"id_token"},
		Claims: []string{
			"sub", "aud", "exp", "iat", "iss", "jti",
			"terrakube_workspace_id", "terrakube_organization_id", "terrakube_job_id",
			"terrakube_workspace_name", "terrakube_organization_name", "terrakube_project_name",
			"https://aws.amazon.com/tags",
		},
		Algs:        []string{"RS512"},
		Scopes:      []string{"openid"},
		SubjectType: []string{"public"},
	})
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payload)
	}
}

func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("workload identity: private key path is not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("workload identity: read private key: %w", err)
	}
	der, err := pemOrRawDER(data)
	if err != nil {
		return nil, errors.New("workload identity: private key is not valid PEM")
	}
	if parsed, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		key, ok := parsed.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("workload identity: private key is not RSA")
		}
		return key, nil
	}
	if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return key, nil
	}
	return nil, errors.New("workload identity: could not parse the private key")
}

func loadPublicKey(path string) (*rsa.PublicKey, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("workload identity: public key path is not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("workload identity: read public key: %w", err)
	}
	der, err := pemOrRawDER(data)
	if err != nil {
		return nil, errors.New("workload identity: public key is not valid PEM")
	}
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, errors.New("workload identity: could not parse the public key")
	}
	key, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("workload identity: public key is not RSA")
	}
	return key, nil
}

// pemOrRawDER accepts a PEM block or bare base64 (upstream strips the PEM
// header lines itself before decoding).
func pemOrRawDER(data []byte) ([]byte, error) {
	if block, _ := pem.Decode(data); block != nil {
		return block.Bytes, nil
	}
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, string(data))
	cleaned = strings.TrimPrefix(cleaned, "-----BEGINPRIVATEKEY-----")
	cleaned = strings.TrimSuffix(cleaned, "-----ENDPRIVATEKEY-----")
	cleaned = strings.TrimPrefix(cleaned, "-----BEGINPUBLICKEY-----")
	cleaned = strings.TrimSuffix(cleaned, "-----ENDPUBLICKEY-----")
	return base64.StdEncoding.DecodeString(cleaned)
}
