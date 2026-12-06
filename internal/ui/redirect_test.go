package ui

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestAppRedirectStripsRunPrefix(t *testing.T) {
	router := chi.NewRouter()
	router.Get("/app/{organizationName}/{workspaceName}/runs/{jobId}", AppRedirect("https://terrakube.example.com/"))

	for _, tc := range []struct{ jobID, want string }{
		{"run-123", "https://terrakube.example.com/app/acme/production/runs/123"},
		{"456", "https://terrakube.example.com/app/acme/production/runs/456"},
	} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/app/acme/production/runs/"+tc.jobID, nil))
		if recorder.Code != http.StatusFound {
			t.Errorf("%s: status = %d, want 302", tc.jobID, recorder.Code)
		}
		if got := recorder.Header().Get("Location"); got != tc.want {
			t.Errorf("%s: Location = %q, want %q", tc.jobID, got, tc.want)
		}
	}
}
