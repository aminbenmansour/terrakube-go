package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/aminbenmansour/terrakube-go/internal/registry"
)

// registryModuleDetails extracts the inputs, outputs, resources, submodules and
// README of one module version for the UI's module detail page, mirroring
// upstream's ModuleWebServiceImpl /details endpoint.
func (a *API) registryModuleDetails(w http.ResponseWriter, r *http.Request) {
	organization, ok := a.registryOrganization(w, r)
	if !ok {
		return
	}
	module, version, err := a.registryModuleVersion(r, organization)
	if errors.Is(err, errRegistryNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.internalError(w, "get registry module version", err)
		return
	}

	reader, _, err := a.moduleArchive(r.Context(), organization.Name, module, version)
	if err != nil {
		a.deps.Logger.Error("read module archive for details", "module", module.ID, "version", version.Version, "error", err)
		http.Error(w, "The module archive could not be read.", http.StatusInternalServerError)
		return
	}
	archive, err := io.ReadAll(reader)
	reader.Close()
	if err != nil {
		a.deps.Logger.Error("read module archive for details", "module", module.ID, "version", version.Version, "error", err)
		http.Error(w, "The module archive could not be read.", http.StatusInternalServerError)
		return
	}

	details, err := registry.InspectModule(archive, r.URL.Query().Get("submodule"))
	switch {
	case errors.Is(err, registry.ErrSubmoduleNotFound):
		http.NotFound(w, r)
		return
	case errors.Is(err, registry.ErrArchiveTooLarge), errors.Is(err, registry.ErrHCLTooDeep):
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	case err != nil:
		a.deps.Logger.Error("inspect module archive", "module", module.ID, "version", version.Version, "error", err)
		http.Error(w, "The module archive could not be inspected.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, private")
	w.Header().Set("Vary", "Authorization")
	_ = json.NewEncoder(w).Encode(details)
}
