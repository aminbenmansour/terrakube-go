package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// signingKey is one published JWK and the private key that signs for it.
type signingKey struct {
	kid    string
	alg    string
	method jwt.SigningMethod
	jwk    map[string]any
	sign   any
}

func rsaSigningKey(t *testing.T) signingKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	return signingKey{
		kid: "rsa", alg: "RS256", method: jwt.SigningMethodRS256, sign: key,
		jwk: map[string]any{
			"kty": "RSA",
			"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		},
	}
}

func ecSigningKey(t *testing.T, kid, crv, alg string, curve elliptic.Curve, method jwt.SigningMethod) signingKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		t.Fatalf("generate %s key: %v", kid, err)
	}
	size := (curve.Params().BitSize + 7) / 8
	return signingKey{
		kid: kid, alg: alg, method: method, sign: key,
		jwk: map[string]any{
			"kty": "EC",
			"crv": crv,
			"x":   base64.RawURLEncoding.EncodeToString(padded(key.X, size)),
			"y":   base64.RawURLEncoding.EncodeToString(padded(key.Y, size)),
		},
	}
}

func ed25519SigningKey(t *testing.T) signingKey {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate Ed25519 key: %v", err)
	}
	return signingKey{
		kid: "ed25519", alg: "EdDSA", method: jwt.SigningMethodEdDSA, sign: private,
		jwk: map[string]any{
			"kty": "OKP",
			"crv": "Ed25519",
			"x":   base64.RawURLEncoding.EncodeToString(public),
		},
	}
}

func padded(value *big.Int, size int) []byte {
	raw := value.Bytes()
	if len(raw) >= size {
		return raw
	}
	return append(make([]byte, size-len(raw)), raw...)
}

// newJWKSIssuer publishes discovery plus the given keys, with kid and use
// filled in the way an issuer does.
func newJWKSIssuer(t *testing.T, keys ...signingKey) string {
	t.Helper()
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(t, w, map[string]any{"issuer": server.URL, "jwks_uri": server.URL + "/keys"})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		published := make([]map[string]any, 0, len(keys))
		for _, key := range keys {
			jwk := map[string]any{"kid": key.kid, "use": "sig", "alg": key.alg}
			for name, value := range key.jwk {
				jwk[name] = value
			}
			published = append(published, jwk)
		}
		writeJSON(t, w, map[string]any{"keys": published})
	})
	return server.URL
}

// TestIssuerKeysAcceptsEverySupportedAlgorithm signs a token with each key
// type the JWKS may publish and verifies it the way the validators do.
func TestIssuerKeysAcceptsEverySupportedAlgorithm(t *testing.T) {
	keys := []signingKey{
		rsaSigningKey(t),
		ecSigningKey(t, "p256", "P-256", "ES256", elliptic.P256(), jwt.SigningMethodES256),
		ecSigningKey(t, "p384", "P-384", "ES384", elliptic.P384(), jwt.SigningMethodES384),
		ecSigningKey(t, "p521", "P-521", "ES512", elliptic.P521(), jwt.SigningMethodES512),
		ed25519SigningKey(t),
	}
	issuer := newJWKSIssuer(t, keys...)
	ctx := context.Background()
	cache := NewIssuerKeys(issuer)

	for _, key := range keys {
		t.Run(key.kid, func(t *testing.T) {
			token := jwt.NewWithClaims(key.method, jwt.MapClaims{
				"iss": issuer, "sub": "subject", "exp": time.Now().Add(time.Hour).Unix(),
			})
			token.Header["kid"] = key.kid
			raw, err := token.SignedString(key.sign)
			if err != nil {
				t.Fatalf("sign token: %v", err)
			}

			claims := jwt.MapClaims{}
			parsed, err := jwt.NewParser(
				jwt.WithValidMethods(SigningMethods),
				jwt.WithIssuer(issuer),
			).ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
				kid, _ := token.Header["kid"].(string)
				return cache.Key(ctx, kid)
			})
			if err != nil {
				t.Fatalf("verify %s token: %v", key.alg, err)
			}
			if !parsed.Valid || claims["sub"] != "subject" {
				t.Fatalf("token did not verify: valid=%v claims=%v", parsed.Valid, claims)
			}
		})
	}
}

// TestIssuerKeysRejectsOtherAlgorithms keeps the key-confusion path closed: a
// token that names a signing algorithm the JWKS does not publish is rejected
// before a key is even looked up.
func TestIssuerKeysRejectsOtherAlgorithms(t *testing.T) {
	key := ecSigningKey(t, "p256", "P-256", "ES256", elliptic.P256(), jwt.SigningMethodES256)
	issuer := newJWKSIssuer(t, key)
	ctx := context.Background()
	cache := NewIssuerKeys(issuer)

	// HS256 signed with the public key bytes is the classic confusion attack.
	public := key.sign.(*ecdsa.PrivateKey).PublicKey
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iss": issuer, "exp": time.Now().Add(time.Hour).Unix(),
	})
	token.Header["kid"] = key.kid
	raw, err := token.SignedString(padded(public.X, 32))
	if err != nil {
		t.Fatalf("sign HS256 token: %v", err)
	}

	if _, err := jwt.NewParser(jwt.WithValidMethods(SigningMethods)).ParseWithClaims(
		raw, jwt.MapClaims{}, func(token *jwt.Token) (any, error) {
			kid, _ := token.Header["kid"].(string)
			return cache.Key(ctx, kid)
		}); err == nil {
		t.Fatal("HS256 token verified against the JWKS")
	}
}

// TestIssuerKeysServesCachedKeysDuringAnOutage primes the cache and then stalls
// a refresh: a lookup for a key already cached must not wait for the issuer.
func TestIssuerKeysServesCachedKeysDuringAnOutage(t *testing.T) {
	key := rsaSigningKey(t)
	block := make(chan struct{})
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseKeys := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseKeys()
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(t, w, map[string]any{"issuer": server.URL, "jwks_uri": server.URL + "/keys"})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		select {
		case <-block:
			entered <- struct{}{}
			<-release
		default:
		}
		writeJSON(t, w, map[string]any{"keys": []map[string]any{{
			"kid": key.kid, "use": "sig", "alg": key.alg, "kty": "RSA", "n": key.jwk["n"], "e": key.jwk["e"],
		}}})
	})

	ctx := context.Background()
	cache := NewIssuerKeys(server.URL)
	if _, err := cache.Key(ctx, key.kid); err != nil {
		t.Fatalf("prime cache: %v", err)
	}

	// Make the next unknown kid refresh, and hold that refresh open.
	cache.mu.Lock()
	cache.lastRefresh = time.Now().Add(-2 * time.Minute)
	cache.mu.Unlock()
	close(block)
	stalled := make(chan struct{})
	go func() {
		defer close(stalled)
		_, _ = cache.Key(ctx, "unknown")
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("refresh never reached the issuer")
	}

	answered := make(chan error, 1)
	go func() {
		_, err := cache.Key(ctx, key.kid)
		answered <- err
	}()
	select {
	case err := <-answered:
		if err != nil {
			t.Fatalf("cached lookup error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cached lookup waited for the stalled issuer")
	}

	releaseKeys()
	<-stalled
}
