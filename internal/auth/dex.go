package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Verifier checks a user bearer token.
type Verifier interface {
	Verify(ctx context.Context, raw string) (*Identity, error)
}

// DexValidator verifies the Dex JWT the upstream UI sends as a bearer token.
// It mirrors DexAuthenticationManagerResolver: issuer metadata is discovered
// once, signing keys are cached, and an unknown kid triggers one refetch so
// Dex key rotation does not lock users out.
type DexValidator struct {
	issuer           string
	audiences        []string
	validateAudience bool
	keys             *IssuerKeys
}

// NewDexValidator builds a validator for issuerURL. No network call is made
// until the first token is verified, so a temporarily unavailable Dex does not
// stop the API from starting.
func NewDexValidator(issuerURL string, audiences []string, validateAudience bool) *DexValidator {
	issuer := strings.TrimRight(strings.TrimSpace(issuerURL), "/")
	return &DexValidator{
		issuer:           issuer,
		audiences:        audiences,
		validateAudience: validateAudience,
		keys:             NewIssuerKeys(issuer),
	}
}

// Verify checks the signature against the issuer's JWKS, then iss, exp and,
// when enabled, aud. The returned error never contains the token.
func (v *DexValidator) Verify(ctx context.Context, raw string) (*Identity, error) {
	if v == nil || v.issuer == "" {
		return nil, errors.New("auth: dex validator is not configured")
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("auth: dex token is empty")
	}

	claims := jwt.MapClaims{}
	// shortcut: Dex's local signer is RS256; add ES256/EdDSA when a Vault signer is used.
	_, err := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(v.issuer),
		// exp is checked when present, like Spring's JwtTimestampValidator.
		jwt.WithLeeway(60*time.Second),
	).ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		kid, _ := token.Header["kid"].(string)
		return v.keys.Key(ctx, kid)
	})
	if err != nil {
		return nil, fmt.Errorf("auth: verify dex token: %w", err)
	}

	if v.validateAudience {
		audiences, err := claims.GetAudience()
		if err != nil {
			return nil, errors.New("auth: dex token audience is not accepted")
		}
		accepted := false
		for _, audience := range v.audiences {
			accepted = accepted || contains(audiences, audience)
		}
		if !accepted {
			return nil, errors.New("auth: dex token audience is not accepted")
		}
	}

	identity := &Identity{Issuer: v.issuer}
	identity.Subject, _ = claims["sub"].(string)
	identity.Email, _ = claims["email"].(string)
	identity.Name, _ = claims["name"].(string)
	identity.Groups = stringSlice(claims["groups"])
	if identity.Name == "" {
		identity.Name = identity.Email
	}
	return identity, nil
}

func stringSlice(value any) []string {
	switch typed := value.(type) {
	case []string:
		return typed
	case []any:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			if text, ok := item.(string); ok {
				values = append(values, text)
			}
		}
		return values
	default:
		return nil
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
