package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aminbenmansour/terrakube-go/internal/apidoc"
	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
)

// NewDoc serves the OpenAPI document upstream Elide exposes at /doc. The UI's
// API reference reads it with the signed-in user's bearer token.
func NewDoc(deps Deps) http.Handler {
	a := &API{deps: deps}
	r := chi.NewRouter()
	r.Use(httpapi.CORS(deps.CORSOrigins))
	r.Use(a.authenticate)
	r.Get("/", a.getDoc)
	return r
}

func (a *API) getDoc(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(apidoc.Document())
}
