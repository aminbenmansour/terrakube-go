package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func providerRequest(method, path string) *http.Request {
	request := httptest.NewRequest(method, path, nil)
	request.Header.Set("Authorization", "Bearer groups:members")
	return request
}

func providerProtocolHandler(q store.Querier) http.Handler {
	return NewProviderRegistry(Deps{
		Store:     q,
		Logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
		Verifiers: []auth.Verifier{groupVerifier{}},
	})
}

func TestProviderRegistryListsVersions(t *testing.T) {
	q := newRegistryStub()
	arm64 := "arm64"
	q.versions = append(q.versions,
		store.Version{
			ID: "deprecated", VersionNumber: "1.1.0", Protocols: "5.0",
			ProviderID: registryProviderID, Status: "deprecated",
		},
		store.Version{
			ID: "removed", VersionNumber: "2.0.0", Protocols: "5.0",
			ProviderID: registryProviderID, Status: "removed",
		},
	)
	q.implementations = append(q.implementations,
		store.Implementation{ID: "darwin", Os: "darwin", Arch: &arm64, Filename: "d.zip", VersionID: "deprecated"},
		store.Implementation{ID: "removed-linux", Os: "linux", Filename: "r.zip", VersionID: "removed"},
	)

	rec := httptest.NewRecorder()
	providerProtocolHandler(q).ServeHTTP(rec, providerRequest(http.MethodGet, "/simple-governance/capture/versions"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Versions []struct {
			Version   string   `json:"version"`
			Protocols []string `json:"protocols"`
			Platforms []struct {
				Os   string `json:"os"`
				Arch string `json:"arch"`
			} `json:"platforms"`
		} `json:"versions"`
		Warnings []string `json:"warnings"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v; body = %s", err, rec.Body.String())
	}
	if len(body.Versions) != 2 {
		t.Fatalf("versions = %+v, want the active and deprecated rows only", body.Versions)
	}
	if body.Versions[0].Version != "1.2.3" || len(body.Versions[0].Protocols) != 1 || body.Versions[0].Protocols[0] != "5.0" {
		t.Errorf("first version = %+v", body.Versions[0])
	}
	if len(body.Versions[1].Platforms) != 1 || body.Versions[1].Platforms[0].Os != "darwin" || body.Versions[1].Platforms[0].Arch != "arm64" {
		t.Errorf("deprecated platforms = %+v", body.Versions[1].Platforms)
	}
	want := "Version 1.1.0 of simple-governance/capture is deprecated. See the private registry for details."
	if len(body.Warnings) != 1 || body.Warnings[0] != want {
		t.Errorf("warnings = %q, want %q", body.Warnings, want)
	}
	if cache := rec.Header().Get("Cache-Control"); cache != "no-cache, private" {
		t.Errorf("Cache-Control = %q", cache)
	}
	if vary := rec.Header().Get("Vary"); vary != "Authorization" {
		t.Errorf("Vary = %q", vary)
	}
}

func TestProviderRegistryAnswersAnEmptyListForAnUnknownProvider(t *testing.T) {
	rec := httptest.NewRecorder()
	providerProtocolHandler(newRegistryStub()).ServeHTTP(rec, providerRequest(http.MethodGet, "/simple-governance/unknown/versions"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Versions []json.RawMessage `json:"versions"`
		Warnings []string          `json:"warnings"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v; body = %s", err, rec.Body.String())
	}
	if len(body.Versions) != 0 {
		t.Errorf("versions = %s, want []", rec.Body.String())
	}
	if body.Warnings != nil {
		t.Errorf("warnings = %v, want omitted", body.Warnings)
	}
}

func TestProviderRegistryDownloadDescribesThePlatform(t *testing.T) {
	q := newRegistryStub()
	arch := "amd64"
	armor := "-----BEGIN PGP PUBLIC KEY BLOCK-----"
	q.implementations[0] = store.Implementation{
		ID: registryImplementID, Os: "linux", Arch: &arch, Filename: "terraform-provider-capture_1.2.3_linux_amd64.zip",
		DownloadUrl:         "https://files.test/provider.zip",
		ShasumsUrl:          "https://files.test/SHA256SUMS",
		ShasumsSignatureUrl: "https://files.test/SHA256SUMS.sig",
		Shasum:              "abc123",
		KeyID:               "1234567890ABCDEF",
		AsciiArmor:          &armor,
		TrustSignature:      "trust",
		Source:              "hashicorp",
		SourceUrl:           "https://files.test/key.asc",
		VersionID:           registryVersionID,
	}

	rec := httptest.NewRecorder()
	providerProtocolHandler(q).ServeHTTP(rec, providerRequest(http.MethodGet, "/simple-governance/capture/1.2.3/download/linux/amd64"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Protocols           []string `json:"protocols"`
		Os                  string   `json:"os"`
		Arch                string   `json:"arch"`
		Filename            string   `json:"filename"`
		DownloadURL         string   `json:"download_url"`
		ShasumsURL          string   `json:"shasums_url"`
		ShasumsSignatureURL string   `json:"shasums_signature_url"`
		Shasum              string   `json:"shasum"`
		SigningKeys         struct {
			GPGPublicKeys []struct {
				KeyID          string `json:"key_id"`
				AsciiArmor     string `json:"ascii_armor"`
				TrustSignature string `json:"trust_signature"`
				Source         string `json:"source"`
				SourceURL      string `json:"source_url"`
			} `json:"gpg_public_keys"`
		} `json:"signing_keys"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v; body = %s", err, rec.Body.String())
	}
	if body.Os != "linux" || body.Arch != "amd64" || body.Filename != "terraform-provider-capture_1.2.3_linux_amd64.zip" {
		t.Errorf("platform = %+v", body)
	}
	if body.DownloadURL != "https://files.test/provider.zip" || body.ShasumsURL != "https://files.test/SHA256SUMS" ||
		body.ShasumsSignatureURL != "https://files.test/SHA256SUMS.sig" || body.Shasum != "abc123" {
		t.Errorf("file URLs = %+v", body)
	}
	if len(body.Protocols) != 1 || body.Protocols[0] != "5.0" {
		t.Errorf("protocols = %v", body.Protocols)
	}
	if len(body.SigningKeys.GPGPublicKeys) != 1 {
		t.Fatalf("gpg_public_keys = %+v", body.SigningKeys.GPGPublicKeys)
	}
	key := body.SigningKeys.GPGPublicKeys[0]
	if key.KeyID != "1234567890ABCDEF" || key.AsciiArmor != armor || key.TrustSignature != "trust" ||
		key.Source != "hashicorp" || key.SourceURL != "https://files.test/key.asc" {
		t.Errorf("key = %+v", key)
	}
}

func TestProviderRegistryDownloadAnswersNotFound(t *testing.T) {
	q := newRegistryStub()
	removed := "arm64"
	q.versions = append(q.versions, store.Version{
		ID: "removed", VersionNumber: "2.0.0", Protocols: "5.0",
		ProviderID: registryProviderID, Status: "removed",
	})
	q.implementations = append(q.implementations, store.Implementation{
		ID: "removed-arm", Os: "linux", Arch: &removed, Filename: "r.zip", VersionID: "removed",
	})

	for _, path := range []string{
		"/simple-governance/capture/1.2.3/download/linux/arm64",
		"/simple-governance/capture/2.0.0/download/linux/arm64",
		"/simple-governance/capture/9.9.9/download/linux/amd64",
		"/simple-governance/unknown/1.2.3/download/linux/amd64",
	} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			providerProtocolHandler(q).ServeHTTP(rec, providerRequest(http.MethodGet, path))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestProviderRegistryDeniesANonMember(t *testing.T) {
	handler := providerProtocolHandler(newRegistryStub())
	for _, tc := range []struct {
		name   string
		token  string
		status int
	}{
		{name: "no token", status: http.StatusUnauthorized},
		{name: "outsider", token: "groups:outsider", status: http.StatusForbidden},
		{name: "member", token: "groups:members", status: http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/simple-governance/capture/versions", nil)
			if tc.token != "" {
				request.Header.Set("Authorization", "Bearer "+tc.token)
			}
			handler.ServeHTTP(rec, request)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.status, rec.Body.String())
			}
		})
	}
}
