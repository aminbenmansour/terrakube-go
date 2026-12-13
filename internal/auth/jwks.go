package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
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
)

// SigningMethods are the JWT algorithms an issuer with a JWKS may sign with.
// The key type decides which one a token actually verifies against.
var SigningMethods = []string{"RS256", "ES256", "ES384", "ES512", "EdDSA"}

// IssuerKeys discovers an OIDC issuer's JWKS once and caches its signing keys.
// RSA (RS256), ECDSA (ES256/ES384/ES512) and Ed25519 (EdDSA) are accepted. An
// unknown kid triggers a refetch, bounded by refreshInterval so a storm of
// bogus kids cannot hammer the issuer.
type IssuerKeys struct {
	issuer          string
	client          *http.Client
	refreshInterval time.Duration

	mu          sync.Mutex
	jwksURI     string
	keys        map[string]any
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
func (k *IssuerKeys) Key(ctx context.Context, kid string) (any, error) {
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
			Crv string `json:"crv"`
			N   string `json:"n"`
			E   string `json:"e"`
			X   string `json:"x"`
			Y   string `json:"y"`
		} `json:"keys"`
	}
	if err := k.getJSON(ctx, k.jwksURI, &set); err != nil {
		return err
	}

	keys := make(map[string]any, len(set.Keys))
	for _, jwk := range set.Keys {
		if jwk.Kid == "" || (jwk.Use != "" && jwk.Use != "sig") {
			continue
		}
		key, alg := jwkKey(jwk.Kty, jwk.Crv, jwk.N, jwk.E, jwk.X, jwk.Y)
		if key == nil || (jwk.Alg != "" && jwk.Alg != alg) {
			continue
		}
		keys[jwk.Kid] = key
	}
	if len(keys) == 0 {
		return errors.New("auth: JWKS has no usable signing key")
	}
	k.keys = keys
	k.lastRefresh = time.Now()
	return nil
}

// jwkKey builds the public key for one JWK and names the algorithm its type
// signs with. An unknown type or curve returns a nil key.
func jwkKey(kty, crv, n, e, x, y string) (any, string) {
	switch kty {
	case "RSA":
		key, err := rsaPublicKey(n, e)
		if err != nil {
			return nil, ""
		}
		return key, "RS256"
	case "EC":
		curve, alg := ecCurve(crv)
		if curve == nil {
			return nil, ""
		}
		xBytes, errX := decodeJWKPart(x)
		yBytes, errY := decodeJWKPart(y)
		if errX != nil || errY != nil {
			return nil, ""
		}
		pointX, pointY := new(big.Int).SetBytes(xBytes), new(big.Int).SetBytes(yBytes)
		if !curve.IsOnCurve(pointX, pointY) {
			return nil, ""
		}
		return &ecdsa.PublicKey{Curve: curve, X: pointX, Y: pointY}, alg
	case "OKP":
		if crv != "Ed25519" {
			return nil, ""
		}
		public, err := decodeJWKPart(x)
		if err != nil || len(public) != ed25519.PublicKeySize {
			return nil, ""
		}
		return ed25519.PublicKey(public), "EdDSA"
	default:
		return nil, ""
	}
}

func ecCurve(crv string) (elliptic.Curve, string) {
	switch crv {
	case "P-256":
		return elliptic.P256(), "ES256"
	case "P-384":
		return elliptic.P384(), "ES384"
	case "P-521":
		return elliptic.P521(), "ES512"
	default:
		return nil, ""
	}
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
