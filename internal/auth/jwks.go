package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// IssuerKeys discovers an OIDC issuer's JWKS once and caches its RSA signing
// keys. An unknown kid triggers a refetch, bounded by refreshInterval so a
// storm of bogus kids cannot hammer the issuer.
type IssuerKeys struct {
	issuer          string
	client          *http.Client
	refreshInterval time.Duration

	mu          sync.Mutex
	jwksURI     string
	keys        map[string]*rsa.PublicKey
	lastRefresh time.Time
}

// NewIssuerKeys builds a key cache for issuer. No network call is made until
// the first key lookup.
func NewIssuerKeys(issuer string) *IssuerKeys {
	return &IssuerKeys{
		issuer:          strings.TrimRight(strings.TrimSpace(issuer), "/"),
		client:          &http.Client{Timeout: 10 * time.Second},
		refreshInterval: time.Minute,
	}
}

// Key returns the signing key for kid, refetching the JWKS when it is not
// cached and the refresh interval has elapsed.
func (k *IssuerKeys) Key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	if kid == "" {
		return nil, errors.New("auth: token has no kid")
	}

	k.mu.Lock()
	defer k.mu.Unlock()

	if key, ok := k.keys[kid]; ok {
		return key, nil
	}
	now := time.Now()
	if k.keys == nil || now.Sub(k.lastRefresh) >= k.refreshInterval {
		if err := k.refreshLocked(ctx); err != nil {
			return nil, err
		}
		if key, ok := k.keys[kid]; ok {
			return key, nil
		}
	}
	return nil, fmt.Errorf("auth: signing key %q is not published", kid)
}

func (k *IssuerKeys) refreshLocked(ctx context.Context) error {
	if k.jwksURI == "" {
		var discovery struct {
			Issuer  string `json:"issuer"`
			JWKSURI string `json:"jwks_uri"`
		}
		if err := k.getJSON(ctx, k.issuer+"/.well-known/openid-configuration", &discovery); err != nil {
			return err
		}
		if discovery.Issuer != k.issuer {
			return fmt.Errorf("auth: discovery issuer %q does not match %q", discovery.Issuer, k.issuer)
		}
		if discovery.JWKSURI == "" {
			return errors.New("auth: discovery has no jwks_uri")
		}
		k.jwksURI = discovery.JWKSURI
	}

	var set struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			Use string `json:"use"`
			Alg string `json:"alg"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := k.getJSON(ctx, k.jwksURI, &set); err != nil {
		return err
	}

	keys := make(map[string]*rsa.PublicKey, len(set.Keys))
	for _, jwk := range set.Keys {
		if jwk.Kty != "RSA" || jwk.Kid == "" || (jwk.Use != "" && jwk.Use != "sig") ||
			(jwk.Alg != "" && jwk.Alg != jwt.SigningMethodRS256.Alg()) {
			continue
		}
		key, err := rsaPublicKey(jwk.N, jwk.E)
		if err != nil {
			continue
		}
		keys[jwk.Kid] = key
	}
	if len(keys) == 0 {
		return errors.New("auth: JWKS has no usable RSA signing key")
	}
	k.keys = keys
	k.lastRefresh = time.Now()
	return nil
}

func (k *IssuerKeys) getJSON(ctx context.Context, url string, value any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("auth: build OIDC metadata request: %w", err)
	}
	resp, err := k.client.Do(req)
	if err != nil {
		return fmt.Errorf("auth: fetch OIDC metadata: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("auth: OIDC metadata returned %s", resp.Status)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(value); err != nil {
		return fmt.Errorf("auth: decode OIDC metadata: %w", err)
	}
	return nil
}

func rsaPublicKey(n, e string) (*rsa.PublicKey, error) {
	modulus, err := decodeJWKPart(n)
	if err != nil {
		return nil, err
	}
	exponent, err := decodeJWKPart(e)
	if err != nil {
		return nil, err
	}
	exp := new(big.Int).SetBytes(exponent)
	if !exp.IsInt64() || exp.Int64() <= 1 {
		return nil, errors.New("auth: invalid RSA exponent")
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(modulus), E: int(exp.Int64())}, nil
}

func decodeJWKPart(value string) ([]byte, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	if err == nil {
		return decoded, nil
	}
	return base64.URLEncoding.DecodeString(value)
}
