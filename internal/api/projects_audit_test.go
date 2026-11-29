package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/dbtest"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// Upstream's Project extends GenericAuditFields, so create and update record
// the caller and expose the four audit attributes.
func TestProjectAuditFields(t *testing.T) {
	q := store.New(dbtest.Pool(t))
	org := createListOrganization(t, q, "project-audit")
	handler := newTestAPI(t, q)

	post := httptest.NewRequest(http.MethodPost, "/organization/"+org.ID+"/project",
		strings.NewReader(`{"data":{"type":"project","attributes":{"name":"audited"}}}`))
	post.Header.Set("Content-Type", "application/vnd.api+json")
	post = post.WithContext(auth.WithIdentity(post.Context(), &auth.Identity{
		Email: "alice@example.com", Groups: []string{"TERRAKUBE_ADMIN"},
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, post)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201; body = %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Data struct {
			ID         string         `json:"id"`
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if got := created.Data.Attributes["createdBy"]; got != "alice@example.com" {
		t.Errorf("createdBy = %v, want alice@example.com", got)
	}
	if created.Data.Attributes["createdDate"] == nil {
		t.Error("createdDate is null")
	}

	patch := httptest.NewRequest(http.MethodPatch, "/project/"+created.Data.ID,
		strings.NewReader(`{"data":{"type":"project","id":"`+created.Data.ID+`","attributes":{"description":"changed"}}}`))
	patch.Header.Set("Content-Type", "application/vnd.api+json")
	patch = patch.WithContext(auth.WithIdentity(patch.Context(), &auth.Identity{
		Email: "bob@example.com", Groups: []string{"TERRAKUBE_ADMIN"},
	}))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, patch)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	var updated struct {
		Data struct {
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if got := updated.Data.Attributes["updatedBy"]; got != "bob@example.com" {
		t.Errorf("updatedBy = %v, want bob@example.com", got)
	}
	if updated.Data.Attributes["updatedDate"] == nil {
		t.Error("updatedDate is null")
	}
	if got := updated.Data.Attributes["createdBy"]; got != "alice@example.com" {
		t.Errorf("createdBy = %v after update, want alice@example.com", got)
	}
}
