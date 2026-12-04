package federated

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type oidcServer struct {
	server *httptest.Server
	key    *rsa.PrivateKey
	kid    string
}

func newOIDCServer(t *testing.T) *oidcServer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	issuer := &oidcServer{key: key, kid: "test-key"}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]any{
			"issuer":   issuer.server.URL,
			"jwks_uri": issuer.server.URL + "/keys",
		})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]any{"keys": []map[string]any{{
			"kty": "RSA",
			"kid": issuer.kid,
			"use": "sig",
			"alg": "RS256",
			"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	})
	issuer.server = httptest.NewServer(mux)
	t.Cleanup(issuer.server.Close)
	return issuer
}

func (s *oidcServer) token(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	if _, ok := claims["iss"]; !ok {
		claims["iss"] = s.server.URL
	}
	if _, ok := claims["exp"]; !ok {
		claims["exp"] = time.Now().Add(time.Hour).Unix()
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.kid
	raw, err := token.SignedString(s.key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return raw
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Fatalf("encode response: %v", err)
	}
}

type fakeStore struct {
	credentials []store.Federated
	claims      []store.FederatedClaim
}

func (s fakeStore) ListFederated(context.Context) ([]store.Federated, error) {
	return s.credentials, nil
}

func (s fakeStore) ListAllFederatedClaims(context.Context) ([]store.FederatedClaim, error) {
	return s.claims, nil
}

func stringPtr(value string) *string { return &value }

func credential(id, name, issuer, audience string, claims ...store.FederatedClaim) (store.Federated, []store.FederatedClaim) {
	row := store.Federated{ID: id, Name: name, IssuerUrl: stringPtr(issuer), Audience: stringPtr(audience)}
	for index := range claims {
		claims[index].FederatedID = id
	}
	return row, claims
}

func TestVerifyReturnsCredentialTeams(t *testing.T) {
	issuer := newOIDCServer(t)
	row, claims := credential("f1", "platform-team", issuer.server.URL, "terrakube",
		store.FederatedClaim{ID: "c1", ClaimKey: "sub", ClaimValue: "repo:acme/infra:ref:refs/heads/main"})
	service := New(fakeStore{credentials: []store.Federated{row}, claims: claims})

	token := issuer.token(t, jwt.MapClaims{
		"aud":   "terrakube",
		"sub":   "repo:acme/infra:ref:refs/heads/main",
		"email": "ci@example.com",
		"name":  "CI",
	})

	identity, err := service.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if identity.Issuer != issuer.server.URL {
		t.Errorf("Issuer = %q", identity.Issuer)
	}
	if len(identity.Groups) != 1 || identity.Groups[0] != "platform-team" {
		t.Errorf("Groups = %v, want the credential team", identity.Groups)
	}
	if identity.Email != "ci@example.com" || identity.Name != "CI" {
		t.Errorf("identity = %+v", identity)
	}
}

func TestVerifyMatchesAnyAudienceAndCollectionClaims(t *testing.T) {
	issuer := newOIDCServer(t)
	row, claims := credential("f1", "platform-team", issuer.server.URL, "second",
		store.FederatedClaim{ID: "c1", ClaimKey: "groups", ClaimValue: "deployers"})
	service := New(fakeStore{credentials: []store.Federated{row}, claims: claims})

	token := issuer.token(t, jwt.MapClaims{
		"aud":    []any{"first", "second"},
		"groups": []any{"readers", "deployers"},
	})
	if _, err := service.Verify(context.Background(), token); err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
}

func TestVerifyCollectsEveryMatchingCredential(t *testing.T) {
	issuer := newOIDCServer(t)
	first, firstClaims := credential("f1", "team-a", issuer.server.URL, "terrakube",
		store.FederatedClaim{ID: "c1", ClaimKey: "sub", ClaimValue: "subject"})
	second, secondClaims := credential("f2", "team-b", issuer.server.URL, "terrakube",
		store.FederatedClaim{ID: "c2", ClaimKey: "ref", ClaimValue: "main"})
	service := New(fakeStore{
		credentials: []store.Federated{first, second},
		claims:      append(firstClaims, secondClaims...),
	})

	token := issuer.token(t, jwt.MapClaims{"aud": "terrakube", "sub": "subject", "ref": "main"})
	identity, err := service.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if len(identity.Groups) != 2 || identity.Groups[0] != "team-a" || identity.Groups[1] != "team-b" {
		t.Errorf("Groups = %v, want both teams", identity.Groups)
	}
}

func TestVerifyRejectsUnknownOrMismatchedCredentials(t *testing.T) {
	issuer := newOIDCServer(t)
	row, claims := credential("f1", "platform-team", issuer.server.URL, "terrakube",
		store.FederatedClaim{ID: "c1", ClaimKey: "sub", ClaimValue: "allowed"})

	tests := []struct {
		name    string
		store   fakeStore
		claims  jwt.MapClaims
		wantErr bool
	}{
		{
			name:    "audience mismatch",
			store:   fakeStore{credentials: []store.Federated{row}, claims: claims},
			claims:  jwt.MapClaims{"aud": "other", "sub": "allowed"},
			wantErr: true,
		},
		{
			name:    "claim mismatch",
			store:   fakeStore{credentials: []store.Federated{row}, claims: claims},
			claims:  jwt.MapClaims{"aud": "terrakube", "sub": "denied"},
			wantErr: true,
		},
		{
			name:    "no registered credential",
			store:   fakeStore{},
			claims:  jwt.MapClaims{"aud": "terrakube", "sub": "allowed"},
			wantErr: true,
		},
		{
			name: "credential without claims",
			store: fakeStore{credentials: []store.Federated{{
				ID: "f1", Name: "team", IssuerUrl: stringPtr(issuer.server.URL), Audience: stringPtr("terrakube"),
			}}},
			claims:  jwt.MapClaims{"aud": "terrakube", "sub": "allowed"},
			wantErr: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := New(test.store)
			token := issuer.token(t, test.claims)
			if _, err := service.Verify(context.Background(), token); (err != nil) != test.wantErr {
				t.Fatalf("Verify() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestVerifyRejectsABadSignature(t *testing.T) {
	issuer := newOIDCServer(t)
	row, claims := credential("f1", "platform-team", issuer.server.URL, "terrakube",
		store.FederatedClaim{ID: "c1", ClaimKey: "sub", ClaimValue: "allowed"})
	service := New(fakeStore{credentials: []store.Federated{row}, claims: claims})

	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": issuer.server.URL,
		"aud": "terrakube",
		"sub": "allowed",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	token.Header["kid"] = issuer.kid
	raw, err := token.SignedString(other)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	if _, err := service.Verify(context.Background(), raw); err == nil {
		t.Fatal("Verify() accepted a token signed by another key")
	}
}
