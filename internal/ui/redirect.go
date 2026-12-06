package ui

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

// AppRedirect answers upstream's /app/{organization}/{workspace}/runs/{jobId}
// deep link. The UI mounts its run page under /app, and links made before run
// ids lost their "run-" prefix still arrive that way; upstream redirects to the
// same URL without the prefix, so old bookmarks and integrations keep working.
// It is unauthenticated, as upstream's RedirectController is (permitAll), and
// reads no rows.
func AppRedirect(publicURL string) http.HandlerFunc {
	base := strings.TrimRight(publicURL, "/") + "/app"
	return func(w http.ResponseWriter, r *http.Request) {
		target := fmt.Sprintf("%s/%s/%s/runs/%s",
			base,
			chi.URLParam(r, "organizationName"),
			chi.URLParam(r, "workspaceName"),
			strings.ReplaceAll(chi.URLParam(r, "jobId"), "run-", ""))
		http.Redirect(w, r, target, http.StatusFound)
	}
}
