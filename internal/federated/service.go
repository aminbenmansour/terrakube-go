// Package federated verifies external OIDC tokens against the federated
// credentials registered in the UI. A matching token acts as the credential's
// team, mirroring upstream's FederatedLookupService and
// DexAuthenticationManagerResolver.
package federated

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// Store is the subset of the generated queries the verifier needs.
type Store interface {
	ListFederated(ctx context.Context) ([]store.Federated, error)
	ListAllFederatedClaims(ctx context.Context) ([]store.FederatedClaim, error)
}

// Service verifies federated OIDC tokens.
type Service struct {
	store Store

	mu   sync.Mutex
	keys map[string]*auth.IssuerKeys
}

// New builds the verifier.
func New(store Store) *Service {
	return &Service{store: store, keys: make(map[string]*auth.IssuerKeys)}
}

// Verify returns the identity a federated token acts as: the names of every
// credential whose issuer, audience and claim conditions match. The signature
// is checked against the issuer's JWKS before any identity is returned.
func (s *Service) Verify(ctx context.Context, raw string) (*auth.Identity, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("federated: token is empty")
	}

	// The issuer and audience select the credential before the signature can
	// be checked, exactly as upstream's resolver does; the signature check is
	// what authorizes the selection.
	unverified := jwt.MapClaims{}
	if _, _, err := jwt.NewParser().ParseUnverified(raw, unverified); err != nil {
		return nil, fmt.Errorf("federated: decode token: %w", err)
	}
	issuer, _ := unverified["iss"].(string)
	if issuer == "" || len(audiences(unverified["aud"])) == 0 {
		return nil, errors.New("federated: token has no issuer or audience")
	}

	credentials, claimsByID, err := s.credentials(ctx)
	if err != nil {
		return nil, err
	}
	if len(authorized(credentials, claimsByID, issuer, audiences(unverified["aud"]), unverified)) == 0 {
		return nil, errors.New("federated: no credential matches the token")
	}

	verified := jwt.MapClaims{}
	// shortcut: external OIDC issuers sign with RS256 here; add ES256/EdDSA
	// when a provider that needs them is registered.
	if _, err := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithLeeway(60*time.Second),
	).ParseWithClaims(raw, verified, func(token *jwt.Token) (any, error) {
		kid, _ := token.Header["kid"].(string)
		return s.issuerKeys(issuer).Key(ctx, kid)
	}); err != nil {
		return nil, fmt.Errorf("federated: verify token: %w", err)
	}

	// Re-evaluate the audience and claims on the verified token before
	// granting its teams.
	matched := authorized(credentials, claimsByID, issuer, audiences(verified["aud"]), verified)
	if len(matched) == 0 {
		return nil, errors.New("federated: token claims are not authorized")
	}

	groups := make([]string, 0, len(matched))
	for _, credential := range matched {
		if !slices.Contains(groups, credential.Name) {
			groups = append(groups, credential.Name)
		}
	}

	identity := &auth.Identity{Issuer: issuer, Groups: groups}
	identity.Subject, _ = verified["sub"].(string)
	identity.Email, _ = verified["email"].(string)
	identity.Name, _ = verified["name"].(string)
	if identity.Name == "" {
		identity.Name = identity.Email
	}
	return identity, nil
}

func (s *Service) credentials(ctx context.Context) ([]store.Federated, map[string][]store.FederatedClaim, error) {
	credentials, err := s.store.ListFederated(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("federated: list credentials: %w", err)
	}
	claims, err := s.store.ListAllFederatedClaims(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("federated: list claims: %w", err)
	}
	byID := make(map[string][]store.FederatedClaim, len(credentials))
	for _, claim := range claims {
		byID[claim.FederatedID] = append(byID[claim.FederatedID], claim)
	}
	return credentials, byID, nil
}

func (s *Service) issuerKeys(issuer string) *auth.IssuerKeys {
	s.mu.Lock()
	defer s.mu.Unlock()
	if keys, ok := s.keys[issuer]; ok {
		return keys
	}
	keys := auth.NewIssuerKeys(issuer)
	s.keys[issuer] = keys
	return keys
}

// authorized keeps the credentials that match the token's issuer and any of
// its audiences and whose claim conditions all hold. A credential with no
// claims never matches, as upstream denies it.
func authorized(credentials []store.Federated, claimsByID map[string][]store.FederatedClaim, issuer string, tokenAudiences []string, token jwt.MapClaims) []store.Federated {
	matched := make([]store.Federated, 0, 1)
	for _, credential := range credentials {
		if credential.IssuerUrl == nil || *credential.IssuerUrl != issuer {
			continue
		}
		if credential.Audience == nil || !slices.Contains(tokenAudiences, *credential.Audience) {
			continue
		}
		if !claimsMatch(claimsByID[credential.ID], token) {
			continue
		}
		matched = append(matched, credential)
	}
	return matched
}

func claimsMatch(claims []store.FederatedClaim, token jwt.MapClaims) bool {
	if len(claims) == 0 {
		return false
	}
	for _, claim := range claims {
		value, ok := token[claim.ClaimKey]
		if !ok || !claimValueMatches(value, claim.ClaimValue) {
			return false
		}
	}
	return true
}

func claimValueMatches(value any, expected string) bool {
	switch typed := value.(type) {
	case string:
		return typed == expected
	case []any:
		for _, item := range typed {
			if item != nil && fmt.Sprint(item) == expected {
				return true
			}
		}
		return false
	case nil:
		return false
	default:
		return fmt.Sprint(typed) == expected
	}
}

func audiences(value any) []string {
	switch typed := value.(type) {
	case string:
		if typed == "" {
			return nil
		}
		return []string{typed}
	case []any:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			text, ok := item.(string)
			if !ok || text == "" || slices.Contains(values, text) {
				continue
			}
			values = append(values, text)
		}
		return values
	default:
		return nil
	}
}
