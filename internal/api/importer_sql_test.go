package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/internal/dbtest"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

func TestImporterIntegrationPersistsWorkspaceState(t *testing.T) {
	q := store.New(dbtest.Pool(t))
	org := createListOrganization(t, q, "imp-sql")
	collection, err := q.CreateCollection(t.Context(), store.CreateCollectionParams{
		ID: uuid.NewString(), Name: "shared", Priority: 1, OrganizationID: org.ID,
	})
	if err != nil {
		t.Fatalf("create collection: %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/workspaces/ws-source/vars":
			_, _ = io.WriteString(w, `{"data":[{"id":"s1","attributes":{"key":"SECRET","value":"remote","sensitive":true,"category":"terraform"}}]}`)
		case "/api/v2/workspaces/ws-source/relationships/tags":
			_, _ = io.WriteString(w, `{"data":[{"attributes":{"name":"prod"}}]}`)
		case "/api/v2/workspaces/ws-source/current-state-version":
			_, _ = io.WriteString(w, `{"data":{"attributes":{"hosted-state-download-url":"https://state.example.test/raw","hosted-json-state-download-url":"https://state.example.test/json"}}}`)
		case "/raw":
			_, _ = io.WriteString(w, `{"version":4}`)
		case "/json":
			_, _ = io.WriteString(w, `{"format_version":"1.0"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	fs := newImporterStubStorage()
	h := newImporterHandler(Deps{
		Store:              q,
		Storage:            fs,
		Layout:             tfstate.NewLayout("local"),
		Logger:             slog.New(slog.NewTextHandler(io.Discard, nil)),
		Hostname:           impHost,
		ImporterAllowedURL: "https://app.terraform.io",
	})
	h.resolve = func(context.Context, string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("93.184.216.34")}, nil
	}
	h.httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		clone := req.Clone(req.Context())
		clone.URL.Scheme = "http"
		clone.URL.Host = srv.Listener.Addr().String()
		clone.Host = srv.Listener.Addr().String()
		return srv.Client().Transport.RoundTrip(clone)
	})}
	h.sleep = func(context.Context, time.Duration) error { return nil }

	body, _ := json.Marshal(map[string]any{
		"id": "ws-source", "organizationId": org.ID, "name": "imported",
		"executionMode": "remote", "variableCollectionIds": []string{collection.ID},
		"sensitiveVariables": []map[string]any{{"sourceVariableId": "s1", "value": ""}},
	})
	req := httptest.NewRequest(http.MethodPost, "/workspaces", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-TFC-Url", "https://app.terraform.io/api/v2")
	req.Header.Set("X-TFC-Token", "tok")
	rec := httptest.NewRecorder()
	h.router().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "error") {
		t.Fatalf("import returned an error: %s", rec.Body.String())
	}

	ws, err := q.GetWorkspaceByName(t.Context(), store.GetWorkspaceByNameParams{OrganizationID: org.ID, Name: "imported"})
	if err != nil {
		t.Fatalf("get workspace: %v", err)
	}
	if ws.Branch == nil || *ws.Branch != "remote-content" || ws.Source == nil || *ws.Source != "empty" {
		t.Fatalf("workspace = %+v", ws)
	}
	refs, err := q.ListReferencesByWorkspace(t.Context(), ws.ID)
	if err != nil || len(refs) != 1 || refs[0].CollectionID != collection.ID {
		t.Fatalf("refs = %+v, %v", refs, err)
	}
	vars, err := q.ListVariablesByWorkspace(t.Context(), ws.ID)
	if err != nil || len(vars) != 1 || vars[0].VariableKey != "SECRET" || !vars[0].Incomplete || vars[0].VariableValue != "" {
		t.Fatalf("vars = %+v, %v", vars, err)
	}
	wtags, err := q.ListWorkspaceTagsByWorkspace(t.Context(), ws.ID)
	if err != nil || len(wtags) != 1 {
		t.Fatalf("workspace tags = %+v, %v", wtags, err)
	}
	hists, err := q.ListHistoryByWorkspace(t.Context(), ws.ID)
	if err != nil || len(hists) != 1 || hists[0].Output == nil {
		t.Fatalf("histories = %+v, %v", hists, err)
	}
	wantOutput := "https://" + impHost + "/tfstate/v1/organization/" + org.ID + "/workspace/" + ws.ID + "/state/" + hists[0].ID + ".json"
	if *hists[0].Output != wantOutput {
		t.Errorf("history output = %q, want %q", *hists[0].Output, wantOutput)
	}
	if string(fs.objects["backend/"+org.ID+"/"+ws.ID+"/terraform.tfstate"]) != `{"version":4}` {
		t.Errorf("current state = %q", fs.objects["backend/"+org.ID+"/"+ws.ID+"/terraform.tfstate"])
	}
	if string(fs.objects["state/"+org.ID+"/"+ws.ID+"/state/"+hists[0].ID+".json"]) != `{"format_version":"1.0"}` {
		t.Errorf("json state = %q", fs.objects["state/"+org.ID+"/"+ws.ID+"/state/"+hists[0].ID+".json"])
	}
}
