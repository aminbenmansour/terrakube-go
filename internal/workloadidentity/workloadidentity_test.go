package workloadidentity

import (
	"bytes"
	"context"
	"crypto/rand"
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
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type keyPair struct {
	privatePath string
	publicPath  string
	key         *rsa.PrivateKey
	kid         string
}

func newKeyPair(t *testing.T, kid string) keyPair {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey() error = %v", err)
	}
	dir := t.TempDir()
	privatePath := filepath.Join(dir, "private.pem")
	publicPath := filepath.Join(dir, "public.pem")

	privatePEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: mustMarshalPKCS8(t, key),
	})
	if err := os.WriteFile(privatePath, privatePEM, 0o600); err != nil {
		t.Fatalf("write private key: %v", err)
	}
	publicDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatalf("MarshalPKIXPublicKey() error = %v", err)
	}
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER})
	if err := os.WriteFile(publicPath, publicPEM, 0o600); err != nil {
		t.Fatalf("write public key: %v", err)
	}
	return keyPair{privatePath: privatePath, publicPath: publicPath, key: key, kid: kid}
}

func mustMarshalPKCS8(t *testing.T, key *rsa.PrivateKey) []byte {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("MarshalPKCS8PrivateKey() error = %v", err)
	}
	return der
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func serviceFor(keys keyPair) *Service {
	return New(Config{
		Hostname:            "terrakube.example.com",
		Kid:                 keys.kid,
		TTL:                 30 * time.Minute,
		PrivateKeyPath:      keys.privatePath,
		PublicKeyPath:       keys.publicPath,
		VaultConnectTimeout: 3 * time.Second,
		VaultReadTimeout:    10 * time.Second,
		VaultDeadline:       20 * time.Second,
	}, discardLogger())
}

func sampleJob() Job {
	return Job{
		ID:               42,
		OrganizationID:   "org-id",
		OrganizationName: "org",
		WorkspaceID:      "ws-id",
		WorkspaceName:    "workspace",
		ProjectName:      "project",
	}
}

func parseToken(t *testing.T, token string, key *rsa.PublicKey) jwt.MapClaims {
	t.Helper()
	parsed, err := jwt.Parse(token, func(*jwt.Token) (any, error) {
		return key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodRS512.Alg()}), jwt.WithExpirationRequired())
	if err != nil {
		t.Fatalf("Parse(%q) error = %v", token, err)
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatalf("claims = %T, want jwt.MapClaims", parsed.Claims)
	}
	return claims
}

func TestSignProducesUpstreamClaims(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	svc := serviceFor(keys)
	before := time.Now()

	token, err := svc.Sign(sampleJob(), "api://AzureADTokenExchange", nil)
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	parsed, err := jwt.Parse(token, func(tok *jwt.Token) (any, error) {
		if tok.Method.Alg() != "RS512" {
			t.Errorf("alg = %q, want RS512", tok.Method.Alg())
		}
		if got := tok.Header["kid"]; got != "kid-1" {
			t.Errorf("kid = %v, want kid-1", got)
		}
		return &keys.key.PublicKey, nil
	}, jwt.WithValidMethods([]string{"RS512"}))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	claims := parsed.Claims.(jwt.MapClaims)
	if claims["sub"] != "organization:org:workspace:workspace" {
		t.Errorf("sub = %v", claims["sub"])
	}
	if claims["aud"] != "api://AzureADTokenExchange" {
		t.Errorf("aud = %v", claims["aud"])
	}
	if claims["iss"] != "https://terrakube.example.com" {
		t.Errorf("iss = %v", claims["iss"])
	}
	if claims["terrakube_workspace_id"] != "ws-id" ||
		claims["terrakube_organization_id"] != "org-id" ||
		claims["terrakube_workspace_name"] != "workspace" ||
		claims["terrakube_organization_name"] != "org" ||
		claims["terrakube_job_id"] != "42" ||
		claims["terrakube_project_name"] != "project" {
		t.Errorf("terrakube claims = %v", claims)
	}
	jti, _ := claims["jti"].(string)
	if jti == "" {
		t.Error("jti is empty")
	}
	iat := numericClaim(t, claims, "iat")
	exp := numericClaim(t, claims, "exp")
	if exp.Sub(iat) != 30*time.Minute {
		t.Errorf("ttl = %v, want 30m", exp.Sub(iat))
	}
	if iat.Before(before.Add(-time.Second)) || iat.After(time.Now().Add(time.Second)) {
		t.Errorf("iat = %v, want around now", iat)
	}
}

func numericClaim(t *testing.T, claims jwt.MapClaims, name string) time.Time {
	t.Helper()
	v, ok := claims[name]
	if !ok {
		t.Fatalf("claim %s is missing", name)
	}
	var seconds float64
	switch n := v.(type) {
	case float64:
		seconds = n
	case json.Number:
		f, err := n.Float64()
		if err != nil {
			t.Fatalf("claim %s = %v", name, v)
		}
		seconds = f
	default:
		t.Fatalf("claim %s = %T", name, v)
	}
	return time.Unix(int64(seconds), 0)
}

func TestSignOmitsProjectAndUsesOverrideHostname(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	svc := New(Config{
		Hostname:         "terrakube.example.com",
		PublicHostname:   "identity.example.com",
		Kid:              keys.kid,
		TTL:              time.Minute,
		PrivateKeyPath:   keys.privatePath,
		PublicKeyPath:    keys.publicPath,
		VaultDeadline:    time.Second,
		VaultReadTimeout: time.Second,
	}, discardLogger())
	job := sampleJob()
	job.ProjectName = ""
	token, err := svc.Sign(job, "", map[string]any{"extra": "claim"})
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	claims := parseToken(t, token, &keys.key.PublicKey)
	if claims["iss"] != "https://identity.example.com" {
		t.Errorf("iss = %v, want override hostname", claims["iss"])
	}
	if _, ok := claims["terrakube_project_name"]; ok {
		t.Errorf("terrakube_project_name was set: %v", claims["terrakube_project_name"])
	}
	if claims["extra"] != "claim" {
		t.Errorf("extra = %v", claims["extra"])
	}
}

func TestSignRequiresAValidPrivateKey(t *testing.T) {
	for _, path := range []string{"", filepath.Join(t.TempDir(), "missing.pem")} {
		svc := New(Config{PrivateKeyPath: path}, discardLogger())
		if _, err := svc.Sign(sampleJob(), "aud", nil); err == nil {
			t.Errorf("path %q: Sign() succeeded without a key", path)
		}
	}
	bad := filepath.Join(t.TempDir(), "bad.pem")
	if err := os.WriteFile(bad, []byte("not a key"), 0o600); err != nil {
		t.Fatal(err)
	}
	svc := New(Config{PrivateKeyPath: bad}, discardLogger())
	if _, err := svc.Sign(sampleJob(), "aud", nil); err == nil {
		t.Error("Sign() accepted an invalid key")
	}
}

func TestJWKSHandlerPublishesThePublicKey(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	svc := serviceFor(keys)
	rec := httptest.NewRecorder()
	svc.JWKSHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/.well-known/jwks", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var body struct {
		Keys []struct {
			Kty string `json:"kty"`
			Use string `json:"use"`
			N   string `json:"n"`
			E   string `json:"e"`
			Kid string `json:"kid"`
			Alg string `json:"alg"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode JWKS: %v", err)
	}
	if len(body.Keys) != 1 {
		t.Fatalf("keys = %d, want 1", len(body.Keys))
	}
	key := body.Keys[0]
	if key.Kty != "RSA" || key.Use != "sig" || key.Kid != "kid-1" || key.Alg != "RS512" {
		t.Errorf("key metadata = %+v", key)
	}
	wantN := base64.RawURLEncoding.EncodeToString(keys.key.PublicKey.N.Bytes())
	wantE := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(keys.key.PublicKey.E)).Bytes())
	if key.N != wantN || key.E != wantE {
		t.Errorf("n/e = %q/%q, want %q/%q", key.N, key.E, wantN, wantE)
	}
}

func TestJWKSHandlerWithoutAKeyReturnsNullKeys(t *testing.T) {
	svc := New(Config{PublicKeyPath: filepath.Join(t.TempDir(), "missing.pem")}, discardLogger())
	rec := httptest.NewRecorder()
	svc.JWKSHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/.well-known/jwks", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"keys":null}` {
		t.Errorf("body = %q, want {\"keys\":null}", got)
	}
}

func TestOpenIDConfigurationMatchesUpstream(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	svc := New(Config{Hostname: "terrakube.example.com", PublicHostname: "issuer.example.com"}, discardLogger())
	rec := httptest.NewRecorder()
	svc.OpenIDConfigurationHandler().ServeHTTP(rec,
		httptest.NewRequest(http.MethodGet, "/.well-known/openid-configuration", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	wantIssuer := "https://issuer.example.com"
	if got["issuer"] != wantIssuer || got["jwks_uri"] != wantIssuer+"/.well-known/jwks" {
		t.Errorf("issuer/jwks_uri = %v/%v", got["issuer"], got["jwks_uri"])
	}
	wantClaims := []any{
		"sub", "aud", "exp", "iat", "iss", "jti",
		"terrakube_workspace_id", "terrakube_organization_id", "terrakube_job_id",
		"terrakube_workspace_name", "terrakube_organization_name", "terrakube_project_name",
		"https://aws.amazon.com/tags",
	}
	if !reflect.DeepEqual(got["claims_supported"], wantClaims) {
		t.Errorf("claims_supported = %v", got["claims_supported"])
	}
	for field, want := range map[string][]any{
		"response_types_supported":              {"id_token"},
		"id_token_signing_alg_values_supported": {"RS512"},
		"scopes_supported":                      {"openid"},
		"subject_types_supported":               {"public"},
	} {
		if !reflect.DeepEqual(got[field], want) {
			t.Errorf("%s = %v, want %v", field, got[field], want)
		}
	}
	_ = keys
}

func envValue(entries []string, key string) string {
	prefix := key + "="
	for _, entry := range entries {
		if strings.HasPrefix(entry, prefix) {
			return strings.TrimPrefix(entry, prefix)
		}
	}
	return ""
}

func TestCredentialsAzureMintsAnOIDCToken(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	svc := serviceFor(keys)
	vars := map[string]string{
		"ENABLE_DYNAMIC_CREDENTIALS_AZURE": "true",
		"WORKLOAD_IDENTITY_AUDIENCE_AZURE": "api://AzureADTokenExchange",
	}
	env, secrets, err := svc.Credentials(context.Background(), sampleJob(), vars, t.TempDir())
	if err != nil {
		t.Fatalf("Credentials() error = %v", err)
	}
	token := envValue(env, "ARM_OIDC_TOKEN")
	if token == "" {
		t.Fatal("ARM_OIDC_TOKEN is empty")
	}
	if claims := parseToken(t, token, &keys.key.PublicKey); claims["aud"] != "api://AzureADTokenExchange" {
		t.Errorf("aud = %v", claims["aud"])
	}
	if !contains(secrets, token) {
		t.Error("generated token is not in the secret list")
	}
}

func TestCredentialsAWSWritesTheWebIdentityTokenFile(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	svc := serviceFor(keys)
	dir := t.TempDir()
	vars := map[string]string{
		"ENABLE_DYNAMIC_CREDENTIALS_AWS": "true",
		"WORKLOAD_IDENTITY_AUDIENCE_AWS": "sts.amazonaws.com",
		"WORKLOAD_IDENTITY_ROLE_AWS":     "arn:aws:iam::123456789012:role/test",
	}
	env, secrets, err := svc.Credentials(context.Background(), sampleJob(), vars, dir)
	if err != nil {
		t.Fatalf("Credentials() error = %v", err)
	}
	if got := envValue(env, "AWS_ROLE_ARN"); got != "arn:aws:iam::123456789012:role/test" {
		t.Errorf("AWS_ROLE_ARN = %q", got)
	}
	path := envValue(env, "AWS_WEB_IDENTITY_TOKEN_FILE")
	if path != filepath.Join(dir, "terrakube_config_dynamic_credentials_aws.txt") {
		t.Errorf("AWS_WEB_IDENTITY_TOKEN_FILE = %q, want under %q", path, dir)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read token file: %v", err)
	}
	token := string(data)
	if claims := parseToken(t, token, &keys.key.PublicKey); claims["aud"] != "sts.amazonaws.com" {
		t.Errorf("aud = %v", claims["aud"])
	}
	if !contains(secrets, token) {
		t.Error("generated token is not in the secret list")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("token file mode = %v, want 0600", info.Mode().Perm())
	}
}

func TestCredentialsAWSSessionTags(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	svc := serviceFor(keys)
	base := map[string]string{
		"ENABLE_DYNAMIC_CREDENTIALS_AWS": "true",
		"WORKLOAD_IDENTITY_AUDIENCE_AWS": "sts.amazonaws.com",
		"WORKLOAD_IDENTITY_ROLE_AWS":     "arn:aws:iam::123456789012:role/test",
	}

	t.Run("disabled omits the claim", func(t *testing.T) {
		env, _, err := svc.Credentials(context.Background(), sampleJob(), base, t.TempDir())
		if err != nil {
			t.Fatalf("Credentials() error = %v", err)
		}
		data, err := os.ReadFile(envValue(env, "AWS_WEB_IDENTITY_TOKEN_FILE"))
		if err != nil {
			t.Fatal(err)
		}
		claims := parseToken(t, string(data), &keys.key.PublicKey)
		if _, ok := claims["https://aws.amazon.com/tags"]; ok {
			t.Error("session tags claim was set while ENABLE_AWS_SESSION_TAGS is unset")
		}
	})

	t.Run("enabled adds sanitized tags", func(t *testing.T) {
		vars := map[string]string{
			"ENABLE_DYNAMIC_CREDENTIALS_AWS": "true",
			"WORKLOAD_IDENTITY_AUDIENCE_AWS": "sts.amazonaws.com",
			"WORKLOAD_IDENTITY_ROLE_AWS":     "arn:aws:iam::123456789012:role/test",
			"ENABLE_AWS_SESSION_TAGS":        "true",
		}
		job := sampleJob()
		job.OrganizationName = "my*org#name"
		job.WorkspaceName = strings.Repeat("w", 300)
		job.ProjectName = "pro's project"
		env, _, err := svc.Credentials(context.Background(), job, vars, t.TempDir())
		if err != nil {
			t.Fatalf("Credentials() error = %v", err)
		}
		path := envValue(env, "AWS_WEB_IDENTITY_TOKEN_FILE")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		claims := parseToken(t, string(data), &keys.key.PublicKey)
		tags, ok := claims["https://aws.amazon.com/tags"].(map[string]any)
		if !ok {
			t.Fatalf("tags claim = %T", claims["https://aws.amazon.com/tags"])
		}
		principal, _ := tags["principal_tags"].(map[string]any)
		if !reflect.DeepEqual(principal["terrakube:org"], []any{"my_org_name"}) {
			t.Errorf("terrakube:org = %v", principal["terrakube:org"])
		}
		wsTag, _ := principal["terrakube:workspace"].([]any)
		if len(wsTag) != 1 || len(wsTag[0].(string)) != 256 {
			t.Errorf("terrakube:workspace tag = %v", principal["terrakube:workspace"])
		}
		if !reflect.DeepEqual(principal["terrakube:project"], []any{"pro_s project"}) {
			t.Errorf("terrakube:project = %v", principal["terrakube:project"])
		}
		keysClaim, _ := tags["transitive_tag_keys"].([]any)
		if len(keysClaim) != 3 {
			t.Errorf("transitive_tag_keys = %v", tags["transitive_tag_keys"])
		}
	})

	t.Run("project tag omitted without project", func(t *testing.T) {
		vars := map[string]string{
			"ENABLE_DYNAMIC_CREDENTIALS_AWS": "true",
			"WORKLOAD_IDENTITY_AUDIENCE_AWS": "sts.amazonaws.com",
			"WORKLOAD_IDENTITY_ROLE_AWS":     "arn:aws:iam::123456789012:role/test",
			"ENABLE_AWS_SESSION_TAGS":        "true",
		}
		job := sampleJob()
		job.ProjectName = ""
		env, _, err := svc.Credentials(context.Background(), job, vars, t.TempDir())
		if err != nil {
			t.Fatalf("Credentials() error = %v", err)
		}
		data, err := os.ReadFile(envValue(env, "AWS_WEB_IDENTITY_TOKEN_FILE"))
		if err != nil {
			t.Fatal(err)
		}
		claims := parseToken(t, string(data), &keys.key.PublicKey)
		principal := claims["https://aws.amazon.com/tags"].(map[string]any)["principal_tags"].(map[string]any)
		if _, ok := principal["terrakube:project"]; ok {
			t.Error("terrakube:project was set without a project")
		}
	})
}

func TestCredentialsGCPWritesBothCredentialFiles(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	svc := serviceFor(keys)
	dir := t.TempDir()
	const audience = "//iam.googleapis.com/projects/123/locations/global/workloadIdentityPools/pool/providers/provider"
	const account = "sa@project.iam.gserviceaccount.com"
	vars := map[string]string{
		"ENABLE_DYNAMIC_CREDENTIALS_GCP":          "true",
		"WORKLOAD_IDENTITY_AUDIENCE_GCP":          audience,
		"WORKLOAD_IDENTITY_SERVICE_ACCOUNT_EMAIL": account,
	}
	env, secrets, err := svc.Credentials(context.Background(), sampleJob(), vars, dir)
	if err != nil {
		t.Fatalf("Credentials() error = %v", err)
	}
	configPath := envValue(env, "GOOGLE_APPLICATION_CREDENTIALS")
	wantConfig := filepath.Join(dir, "terrakube_config_dynamic_credentials.json")
	if configPath != wantConfig {
		t.Errorf("GOOGLE_APPLICATION_CREDENTIALS = %q, want %q", configPath, wantConfig)
	}
	tokenFile := filepath.Join(dir, "terrakube_dynamic_credentials.json")
	tokenData, err := os.ReadFile(tokenFile)
	if err != nil {
		t.Fatalf("read token file: %v", err)
	}
	var credential map[string]string
	if err := json.Unmarshal(tokenData, &credential); err != nil {
		t.Fatalf("decode credentials JSON: %v", err)
	}
	token := credential["access_token"]
	if claims := parseToken(t, token, &keys.key.PublicKey); claims["aud"] != audience {
		t.Errorf("aud = %v", claims["aud"])
	}
	if !contains(secrets, token) {
		t.Error("generated token is not in the secret list")
	}
	configData, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read config file: %v", err)
	}
	var config map[string]any
	if err := json.Unmarshal(configData, &config); err != nil {
		t.Fatalf("decode config JSON: %v", err)
	}
	if config["type"] != "external_account" || config["audience"] != audience ||
		config["subject_token_type"] != "urn:ietf:params:oauth:token-type:jwt" ||
		config["token_url"] != "https://sts.googleapis.com/v1/token" ||
		config["service_account_impersonation_url"] !=
			"https://iamcredentials.googleapis.com/v1/projects/-/serviceAccounts/"+account+":generateAccessToken" {
		t.Errorf("config = %v", config)
	}
	source := config["credential_source"].(map[string]any)
	if source["file"] != filepath.Join(dir, "terrakube_dynamic_credentials.json") {
		t.Errorf("credential_source.file = %v", source["file"])
	}
	format := source["format"].(map[string]any)
	if format["type"] != "json" || format["subject_token_field_name"] != "access_token" {
		t.Errorf("credential_source.format = %v", format)
	}
	for _, path := range []string{configPath, tokenFile} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("%s mode = %v, want 0600", filepath.Base(path), info.Mode().Perm())
		}
	}
}

func TestCredentialsVaultLogin(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	svc := serviceFor(keys)
	var gotRole, gotJWT, gotNamespace, gotPath, gotContentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotNamespace = r.Header.Get("X-Vault-Namespace")
		gotContentType = r.Header.Get("Content-Type")
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode vault body: %v", err)
		}
		gotRole = body["role"]
		gotJWT = body["jwt"]
		_, _ = io.WriteString(w, `{"auth":{"client_token":"client-token-123","lease_duration":3600}}`)
	}))
	defer server.Close()

	vars := map[string]string{
		"ENABLE_DYNAMIC_CREDENTIALS_VAULT":  "true",
		"WORKLOAD_IDENTITY_VAULT_AUDIENCE":  "vault.example.com",
		"VAULT_ADDR":                        server.URL,
		"WORKLOAD_IDENTITY_VAULT_ROLE":      `role","admin":"true`,
		"VAULT_NAMESPACE":                   "team-a",
		"WORKLOAD_IDENTITY_VAULT_AUTH_PATH": "custom",
	}
	env, secrets, err := svc.Credentials(context.Background(), sampleJob(), vars, t.TempDir())
	if err != nil {
		t.Fatalf("Credentials() error = %v", err)
	}
	if envValue(env, "VAULT_TOKEN") != "client-token-123" {
		t.Errorf("VAULT_TOKEN = %q", envValue(env, "VAULT_TOKEN"))
	}
	if !contains(secrets, "client-token-123") {
		t.Error("Vault token is not in the secret list")
	}
	if gotPath != "/v1/auth/custom/login" {
		t.Errorf("path = %q", gotPath)
	}
	if gotNamespace != "team-a" {
		t.Errorf("X-Vault-Namespace = %q", gotNamespace)
	}
	if !strings.HasPrefix(gotContentType, "application/json") {
		t.Errorf("Content-Type = %q", gotContentType)
	}
	if gotRole != `role","admin":"true` {
		t.Errorf("role = %q, want the literal string", gotRole)
	}
	if gotJWT == "" {
		t.Fatal("jwt is empty")
	}
	if claims := parseToken(t, gotJWT, &keys.key.PublicKey); claims["aud"] != "vault.example.com" {
		t.Errorf("aud = %v", claims["aud"])
	}
}

func TestCredentialsVaultDefaultsAuthPathToJWT(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	svc := serviceFor(keys)
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = io.WriteString(w, `{"auth":{"client_token":"client-token-123"}}`)
	}))
	defer server.Close()
	vars := map[string]string{
		"ENABLE_DYNAMIC_CREDENTIALS_VAULT": "true",
		"WORKLOAD_IDENTITY_VAULT_AUDIENCE": "vault.example.com",
		"VAULT_ADDR":                       server.URL,
		"WORKLOAD_IDENTITY_VAULT_ROLE":     "role",
	}
	if _, _, err := svc.Credentials(context.Background(), sampleJob(), vars, t.TempDir()); err != nil {
		t.Fatalf("Credentials() error = %v", err)
	}
	if gotPath != "/v1/auth/jwt/login" {
		t.Errorf("path = %q, want /v1/auth/jwt/login", gotPath)
	}
}

func TestCredentialsVaultFailures(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	const loginPath = "/v1/auth/jwt/login"

	t.Run("authentication denial is not retried and hides the body", func(t *testing.T) {
		var hits atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `{"errors":["permission denied client-token-123"]}`)
		}))
		defer server.Close()
		var logs bytes.Buffer
		svc := serviceForWithLogger(keys, &logs)
		vars := vaultVars(server.URL)
		env, secrets, err := svc.Credentials(context.Background(), sampleJob(), vars, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "HTTP 403") {
			t.Fatalf("error = %v, want HTTP 403", err)
		}
		if strings.Contains(err.Error(), "permission denied") || strings.Contains(err.Error(), "client-token-123") {
			t.Errorf("error leaks the response body: %v", err)
		}
		if strings.Contains(logs.String(), "permission denied") || strings.Contains(logs.String(), "client-token-123") {
			t.Errorf("logs leak the response body: %s", logs.String())
		}
		if envValue(env, "VAULT_TOKEN") != "" || len(secrets) != 0 {
			t.Errorf("credentials were set on failure: env=%v secrets=%v", env, secrets)
		}
		if hits.Load() != 1 {
			t.Errorf("hits = %d, want 1", hits.Load())
		}
	})

	t.Run("server error is retried once then fails without the body", func(t *testing.T) {
		var hits atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, "sealed client-token-123")
		}))
		defer server.Close()
		var logs bytes.Buffer
		svc := serviceForWithLogger(keys, &logs)
		_, _, err := svc.Credentials(context.Background(), sampleJob(), vaultVars(server.URL), t.TempDir())
		if err == nil {
			t.Fatal("Credentials() succeeded on a 503")
		}
		if strings.Contains(err.Error(), "sealed") || strings.Contains(err.Error(), "client-token-123") ||
			strings.Contains(logs.String(), "sealed") || strings.Contains(logs.String(), "client-token-123") {
			t.Errorf("body leaked: error=%v logs=%s", err, logs.String())
		}
		if hits.Load() != 2 {
			t.Errorf("hits = %d, want 2", hits.Load())
		}
	})

	t.Run("a transient server error then success returns the token", func(t *testing.T) {
		var hits atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if hits.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_, _ = io.WriteString(w, `{"auth":{"client_token":"client-token-123"}}`)
		}))
		defer server.Close()
		svc := serviceFor(keys)
		env, _, err := svc.Credentials(context.Background(), sampleJob(), vaultVars(server.URL), t.TempDir())
		if err != nil {
			t.Fatalf("Credentials() error = %v", err)
		}
		if envValue(env, "VAULT_TOKEN") != "client-token-123" {
			t.Errorf("VAULT_TOKEN = %q", envValue(env, "VAULT_TOKEN"))
		}
		if hits.Load() != 2 {
			t.Errorf("hits = %d, want 2", hits.Load())
		}
	})

	t.Run("read timeout bounds a delayed response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
		}))
		defer server.Close()
		svc := New(Config{
			Hostname: "terrakube.example.com", Kid: keys.kid, TTL: time.Minute,
			PrivateKeyPath: keys.privatePath, PublicKeyPath: keys.publicPath,
			VaultConnectTimeout: 100 * time.Millisecond,
			VaultReadTimeout:    100 * time.Millisecond,
			VaultDeadline:       5 * time.Second,
		}, discardLogger())
		start := time.Now()
		if _, _, err := svc.Credentials(context.Background(), sampleJob(), vaultVars(server.URL), t.TempDir()); err == nil {
			t.Fatal("Credentials() succeeded on a delayed response")
		}
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Errorf("elapsed = %v, want under 2s", elapsed)
		}
	})

	t.Run("overall deadline bounds retries", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(5 * time.Second):
			}
		}))
		defer server.Close()
		svc := New(Config{
			Hostname: "terrakube.example.com", Kid: keys.kid, TTL: time.Minute,
			PrivateKeyPath: keys.privatePath, PublicKeyPath: keys.publicPath,
			VaultConnectTimeout: time.Second,
			VaultReadTimeout:    10 * time.Second,
			VaultDeadline:       time.Second,
		}, discardLogger())
		start := time.Now()
		_, _, err := svc.Credentials(context.Background(), sampleJob(), vaultVars(server.URL), t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "within 1 seconds") {
			t.Fatalf("error = %v, want the deadline", err)
		}
		if elapsed := time.Since(start); elapsed > 3*time.Second {
			t.Errorf("elapsed = %v, want under 3s", elapsed)
		}
	})

	t.Run("redirect is not followed", func(t *testing.T) {
		var redirected atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != loginPath {
				redirected.Add(1)
				w.WriteHeader(http.StatusOK)
				return
			}
			w.Header().Set("Location", "http://127.0.0.1:1/elsewhere")
			w.WriteHeader(http.StatusTemporaryRedirect)
		}))
		defer server.Close()
		svc := serviceFor(keys)
		_, _, err := svc.Credentials(context.Background(), sampleJob(), vaultVars(server.URL), t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "answered the login with HTTP 307") {
			t.Fatalf("error = %v, want answered the login with HTTP 307", err)
		}
		if redirected.Load() != 0 {
			t.Error("the redirect was followed")
		}
	})

	t.Run("malformed and empty responses fail without a token", func(t *testing.T) {
		bodies := []string{
			"", "not json", "{}", `{"auth":null}`, `{"auth":{}}`,
			`{"auth":{"client_token":""}}`, `{"auth":{"client_token":"  "}}`,
			`{"auth":{"client_token":null}}`, `{"auth":{"client_token":42}}`,
		}
		for _, body := range bodies {
			t.Run(fmt.Sprintf("body=%q", body), func(t *testing.T) {
				var hits atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					hits.Add(1)
					_, _ = io.WriteString(w, body)
				}))
				defer server.Close()
				svc := serviceFor(keys)
				env, secrets, err := svc.Credentials(context.Background(), sampleJob(), vaultVars(server.URL), t.TempDir())
				if err == nil {
					t.Fatalf("Credentials() accepted body %q", body)
				}
				if envValue(env, "VAULT_TOKEN") != "" || len(secrets) != 0 {
					t.Errorf("a token was returned for body %q", body)
				}
				if hits.Load() != 1 {
					t.Errorf("hits = %d, want 1 for a malformed response", hits.Load())
				}
			})
		}
	})

	t.Run("missing configuration fails before any request", func(t *testing.T) {
		var hits atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
		}))
		defer server.Close()
		svc := serviceFor(keys)
		noAddress := vaultVars(server.URL)
		noAddress["VAULT_ADDR"] = " "
		noRole := vaultVars(server.URL)
		delete(noRole, "WORKLOAD_IDENTITY_VAULT_ROLE")
		if _, _, err := svc.Credentials(context.Background(), sampleJob(), noAddress, t.TempDir()); err == nil ||
			!strings.Contains(err.Error(), "VAULT_ADDR") {
			t.Errorf("no address error = %v", err)
		}
		if _, _, err := svc.Credentials(context.Background(), sampleJob(), noRole, t.TempDir()); err == nil ||
			!strings.Contains(err.Error(), "WORKLOAD_IDENTITY_VAULT_ROLE") {
			t.Errorf("no role error = %v", err)
		}
		if hits.Load() != 0 {
			t.Errorf("hits = %d, want 0", hits.Load())
		}
	})

	t.Run("missing signing key fails instead of sending an empty jwt", func(t *testing.T) {
		var hits atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
		}))
		defer server.Close()
		svc := New(Config{
			Hostname: "terrakube.example.com", Kid: keys.kid, TTL: time.Minute,
			VaultConnectTimeout: time.Second, VaultReadTimeout: time.Second, VaultDeadline: 5 * time.Second,
		}, discardLogger())
		_, _, err := svc.Credentials(context.Background(), sampleJob(), vaultVars(server.URL), t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "could not generate the workload identity JWT") {
			t.Fatalf("error = %v", err)
		}
		if hits.Load() != 0 {
			t.Errorf("hits = %d, want 0", hits.Load())
		}
	})
}

func TestCredentialsNeverLogGeneratedCredentials(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"auth":{"client_token":"client-token-123"}}`)
	}))
	defer server.Close()
	var logs bytes.Buffer
	svc := serviceForWithLogger(keys, &logs)
	vars := map[string]string{
		"ENABLE_DYNAMIC_CREDENTIALS_AZURE":        "true",
		"WORKLOAD_IDENTITY_AUDIENCE_AZURE":        "api://AzureADTokenExchange",
		"ENABLE_DYNAMIC_CREDENTIALS_VAULT":        "true",
		"WORKLOAD_IDENTITY_VAULT_AUDIENCE":        "vault.example.com",
		"VAULT_ADDR":                              server.URL,
		"WORKLOAD_IDENTITY_VAULT_ROLE":            "terrakube-role",
		"ENABLE_DYNAMIC_CREDENTIALS_AWS":          "true",
		"WORKLOAD_IDENTITY_AUDIENCE_AWS":          "sts.amazonaws.com",
		"WORKLOAD_IDENTITY_ROLE_AWS":              "arn:aws:iam::123456789012:role/test",
		"ENABLE_DYNAMIC_CREDENTIALS_GCP":          "true",
		"WORKLOAD_IDENTITY_AUDIENCE_GCP":          "//iam.googleapis.com/pool/provider",
		"WORKLOAD_IDENTITY_SERVICE_ACCOUNT_EMAIL": "sa@project.iam.gserviceaccount.com",
	}
	env, secrets, err := svc.Credentials(context.Background(), sampleJob(), vars, t.TempDir())
	if err != nil {
		t.Fatalf("Credentials() error = %v", err)
	}
	if len(secrets) == 0 {
		t.Fatal("no secrets were returned")
	}
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		if strings.Contains(logs.String(), secret) {
			t.Errorf("logs leak generated secret: %s", logs.String())
		}
	}
	for _, key := range []string{"ARM_OIDC_TOKEN", "VAULT_TOKEN", "AWS_WEB_IDENTITY_TOKEN_FILE", "GOOGLE_APPLICATION_CREDENTIALS"} {
		if envValue(env, key) == "" {
			t.Errorf("%s was not set", key)
		}
	}
	if strings.Contains(logs.String(), "client_token") {
		t.Errorf("logs mention the response field: %s", logs.String())
	}
}

func TestCredentialsWithoutFlagsDoesNothing(t *testing.T) {
	keys := newKeyPair(t, "kid-1")
	svc := serviceFor(keys)
	env, secrets, err := svc.Credentials(context.Background(), sampleJob(), map[string]string{"OTHER": "x"}, t.TempDir())
	if err != nil {
		t.Fatalf("Credentials() error = %v", err)
	}
	if len(env) != 0 || len(secrets) != 0 {
		t.Errorf("env=%v secrets=%v, want none", env, secrets)
	}
}

func TestCredentialsCloudFlagsWithoutAKeyUseEmptyTokens(t *testing.T) {
	var logs bytes.Buffer
	svc := New(Config{
		Hostname: "terrakube.example.com", Kid: "kid", TTL: time.Minute,
		VaultDeadline: time.Second, VaultReadTimeout: time.Second, VaultConnectTimeout: time.Second,
	}, slog.New(slog.NewTextHandler(&logs, nil)))
	vars := map[string]string{
		"ENABLE_DYNAMIC_CREDENTIALS_AZURE": "true",
		"WORKLOAD_IDENTITY_AUDIENCE_AZURE": "api://AzureADTokenExchange",
	}
	env, secrets, err := svc.Credentials(context.Background(), sampleJob(), vars, t.TempDir())
	if err != nil {
		t.Fatalf("Credentials() error = %v", err)
	}
	if got, ok := envValueOK(env, "ARM_OIDC_TOKEN"); !ok || got != "" {
		t.Errorf("ARM_OIDC_TOKEN present=%v value=%q, want empty", ok, got)
	}
	if len(secrets) != 0 {
		t.Errorf("secrets = %v, want none", secrets)
	}
	if !strings.Contains(logs.String(), "DynamicCredentialPrivateKeyPath") {
		t.Errorf("missing key was not logged: %s", logs.String())
	}
}

func envValueOK(entries []string, key string) (string, bool) {
	prefix := key + "="
	for _, entry := range entries {
		if strings.HasPrefix(entry, prefix) {
			return strings.TrimPrefix(entry, prefix), true
		}
	}
	return "", false
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func serviceForWithLogger(keys keyPair, logs *bytes.Buffer) *Service {
	return New(Config{
		Hostname:            "terrakube.example.com",
		Kid:                 keys.kid,
		TTL:                 30 * time.Minute,
		PrivateKeyPath:      keys.privatePath,
		PublicKeyPath:       keys.publicPath,
		VaultConnectTimeout: 3 * time.Second,
		VaultReadTimeout:    10 * time.Second,
		VaultDeadline:       20 * time.Second,
	}, slog.New(slog.NewTextHandler(logs, nil)))
}

func vaultVars(address string) map[string]string {
	return map[string]string{
		"ENABLE_DYNAMIC_CREDENTIALS_VAULT": "true",
		"WORKLOAD_IDENTITY_VAULT_AUDIENCE": "vault.example.com",
		"VAULT_ADDR":                       address,
		"WORKLOAD_IDENTITY_VAULT_ROLE":     "terrakube-role",
	}
}

var _ = errors.New
