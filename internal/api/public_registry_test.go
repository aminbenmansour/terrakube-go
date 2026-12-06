package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func registryRequest(t *testing.T, handler http.Handler, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestPublicRegistrySearchTransformsProviders(t *testing.T) {
	var gotPath, gotQuery string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"data":[
				{"type":"providers","id":"1","attributes":{"namespace":"hashicorp","name":"aws","description":"AWS","source":"h/aws","downloads":42,"tier":"official","logo-url":"/assets/aws.svg"}},
				{"type":"providers","id":"2","attributes":{"namespace":"acme","name":"demo","description":"","source":"","downloads":0,"logo-url":""}}
			],
			"meta":{"pagination":{"page-size":20,"current-page":1,"next-page":2}}
		}`)
	}))
	defer upstream.Close()

	handler := NewPublicRegistry(Deps{AuthToken: "dev-token", RegistryURL: upstream.URL})
	recorder := registryRequest(t, handler, "/providers?q=aws&limit=20", "dev-token")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body)
	}
	if gotPath != "/v2/providers" || !strings.Contains(gotQuery, "filter%5Bname%5D=aws") || !strings.Contains(gotQuery, "page%5Bsize%5D=20") {
		t.Errorf("upstream request = %s?%s", gotPath, gotQuery)
	}

	var doc struct {
		Providers []struct {
			ID        string `json:"id"`
			Namespace string `json:"namespace"`
			Name      string `json:"name"`
			Downloads int64  `json:"downloads"`
			Tier      string `json:"tier"`
			LogoURL   string `json:"logo_url"`
			Alias     any    `json:"alias"`
		} `json:"providers"`
		Meta struct {
			Limit         int  `json:"limit"`
			CurrentOffset int  `json:"current_offset"`
			NextOffset    *int `json:"next_offset"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(doc.Providers) != 2 {
		t.Fatalf("providers = %+v", doc.Providers)
	}
	first := doc.Providers[0]
	if first.ID != "hashicorp/aws" || first.Namespace != "hashicorp" || first.Name != "aws" ||
		first.Downloads != 42 || first.Tier != "official" || first.LogoURL != upstream.URL+"/assets/aws.svg" {
		t.Errorf("first provider = %+v", first)
	}
	if doc.Providers[1].Tier != "community" || doc.Providers[1].LogoURL != "" {
		t.Errorf("second provider = %+v", doc.Providers[1])
	}
	if doc.Meta.Limit != 20 || doc.Meta.CurrentOffset != 0 || doc.Meta.NextOffset == nil || *doc.Meta.NextOffset != 20 {
		t.Errorf("meta = %+v", doc.Meta)
	}
}

func TestPublicRegistryPassesThroughProviderCalls(t *testing.T) {
	var paths []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if strings.Contains(r.URL.Path, "missing") {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"errors":["Not Found"]}`)
			return
		}
		_, _ = io.WriteString(w, `{"id":"hashicorp/aws"}`)
	}))
	defer upstream.Close()

	handler := NewPublicRegistry(Deps{AuthToken: "dev-token", RegistryURL: upstream.URL})
	for _, path := range []string{
		"/providers/hashicorp/aws",
		"/providers/hashicorp/aws/versions",
		"/providers/hashicorp/aws/5.0.0",
		"/providers/hashicorp/aws/5.0.0/download/linux/amd64",
	} {
		recorder := registryRequest(t, handler, path, "dev-token")
		if recorder.Code != http.StatusOK {
			t.Errorf("%s: status = %d, body = %s", path, recorder.Code, recorder.Body)
		}
	}
	want := []string{
		"/v1/providers/hashicorp/aws",
		"/v1/providers/hashicorp/aws/versions",
		"/v1/providers/hashicorp/aws/5.0.0",
		"/v1/providers/hashicorp/aws/5.0.0/download/linux/amd64",
	}
	if strings.Join(paths, "\n") != strings.Join(want, "\n") {
		t.Errorf("upstream paths = %v, want %v", paths, want)
	}

	recorder := registryRequest(t, handler, "/providers/hashicorp/missing", "dev-token")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("missing provider status = %d, want 404", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "Not Found") {
		t.Errorf("body = %s, want the upstream body", recorder.Body)
	}
}

func TestPublicRegistrySearchModulesPassesThrough(t *testing.T) {
	var gotPath, gotQuery string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
		_, _ = io.WriteString(w, `{"modules":[]}`)
	}))
	defer upstream.Close()

	handler := NewPublicRegistry(Deps{AuthToken: "dev-token", RegistryURL: upstream.URL})
	recorder := registryRequest(t, handler, "/modules?q=vpc", "dev-token")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body)
	}
	if gotPath != "/v1/modules/search" || !strings.Contains(gotQuery, "q=vpc") || !strings.Contains(gotQuery, "limit=20") {
		t.Errorf("upstream request = %s?%s", gotPath, gotQuery)
	}
}

func TestPublicRegistryMapsUpstreamOutageToBadGateway(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer upstream.Close()

	handler := NewPublicRegistry(Deps{AuthToken: "dev-token", RegistryURL: upstream.URL})
	recorder := registryRequest(t, handler, "/providers/hashicorp/aws", "dev-token")
	if recorder.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502; body = %s", recorder.Code, recorder.Body)
	}
	if strings.TrimSpace(recorder.Body.String()) != `{"error":"The public registry is unavailable. Try again later."}` {
		t.Errorf("body = %s", recorder.Body)
	}
}

func TestPublicRegistryRequiresAuthentication(t *testing.T) {
	handler := NewPublicRegistry(Deps{AuthToken: "dev-token"})
	if recorder := registryRequest(t, handler, "/providers/hashicorp/aws", ""); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", recorder.Code)
	}
}
