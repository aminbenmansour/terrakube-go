package tfe

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type stateOutput struct {
	Value     any  `json:"value"`
	Type      any  `json:"type"`
	Sensitive bool `json:"sensitive"`
}

type stateWithOutputs struct {
	Outputs map[string]stateOutput `json:"outputs"`
}

// stateVersionOutputID encodes an output's workspace and name into its id, as
// upstream does: "wsout-" plus unpadded URL-safe base64 of "workspace:name".
// The id stays valid for as long as the output exists and uses only the
// characters the CLI accepts in an id, whatever the output name contains.
func stateVersionOutputID(workspaceID, name string) string {
	key := workspaceID + ":" + name
	return "wsout-" + base64.RawURLEncoding.EncodeToString([]byte(key))
}

// parseStateVersionOutputID splits an id built by stateVersionOutputID.
func parseStateVersionOutputID(outputID string) (workspaceID, name string, ok bool) {
	rest, found := strings.CutPrefix(outputID, "wsout-")
	if !found {
		return "", "", false
	}
	key, err := base64.RawURLEncoding.DecodeString(rest)
	if err != nil {
		return "", "", false
	}
	workspaceID, name, found = strings.Cut(string(key), ":")
	if !found || workspaceID == "" || name == "" {
		return "", "", false
	}
	return workspaceID, name, true
}

// readCurrentStateOutputs reads the current backend state and returns its root
// module outputs. A missing or unparsable state has no outputs, matching the
// empty list upstream returns.
func (a *API) readCurrentStateOutputs(ctx context.Context, ws store.Workspace) (map[string]stateOutput, error) {
	if a.deps.Storage == nil {
		return nil, errors.New("storage is not configured")
	}
	rc, err := a.deps.Storage.Get(ctx, a.deps.Layout.CurrentState(ws.OrganizationID, ws.ID))
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	body, err := io.ReadAll(io.LimitReader(rc, maxStateVersionBytes))
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		return nil, nil
	}

	var state stateWithOutputs
	if err := json.Unmarshal(body, &state); err != nil {
		a.deps.Logger.Warn("current state outputs are not valid JSON", "error", err, "workspace_id", ws.ID)
		return nil, nil
	}
	return state.Outputs, nil
}

// stateOutputResource maps one state output to its JSON:API resource. The
// state keeps the output type in cty's JSON form; the CLI decodes the value
// with detailed-type, so it must carry that type unchanged.
func stateOutputResource(workspaceID, name string, output stateOutput) jsonapi.Resource {
	outputType := "object"
	if _, ok := output.Type.(string); ok {
		outputType = "string"
	}
	return jsonapi.Resource{
		Type: "state-version-outputs",
		ID:   stateVersionOutputID(workspaceID, name),
		Attributes: map[string]any{
			"name":          name,
			"value":         output.Value,
			"sensitive":     output.Sensitive,
			"type":          outputType,
			"detailed-type": output.Type,
		},
	}
}

// getCurrentStateVersionOutputs reads the current backend state and exposes its
// root module outputs as state-version-outputs. Upstream returns an empty list
// when the workspace has no state or the state cannot be parsed.
func (a *API) getCurrentStateVersionOutputs(w http.ResponseWriter, r *http.Request) {
	ws, ok := a.workspaceByID(w, r)
	if !ok {
		return
	}
	outputs, err := a.readCurrentStateOutputs(r.Context(), ws)
	if err != nil {
		a.internalError(w, "read current state outputs", err)
		return
	}

	names := make([]string, 0, len(outputs))
	for name := range outputs {
		names = append(names, name)
	}
	sort.Strings(names)

	resources := make([]jsonapi.Resource, 0, len(names))
	for _, name := range names {
		resources = append(resources, stateOutputResource(ws.ID, name, outputs[name]))
	}
	jsonapi.WriteCollection(w, http.StatusOK, resources, len(resources), jsonapi.Page{})
}

// getStateVersionOutput serves one output by the id the outputs list gave it.
// The CLI fetches every sensitive output again through this endpoint, which
// before answered 404 and broke `terraform output`, `tofu output
// -show-sensitive` and terraform_remote_state.
func (a *API) getStateVersionOutput(w http.ResponseWriter, r *http.Request) {
	workspaceID, name, ok := parseStateVersionOutputID(chiURLParam(r, "outputID"))
	if !ok {
		jsonapi.WriteError(w, http.StatusNotFound, "Not Found", "Resource not found.")
		return
	}
	ws, err := a.deps.Store.GetWorkspace(r.Context(), workspaceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			jsonapi.WriteError(w, http.StatusNotFound, "Not Found", "Resource not found.")
			return
		}
		a.internalError(w, "get workspace", err)
		return
	}
	if !a.authorizeScope(w, r, ws.OrganizationID, ws.ID) {
		return
	}
	outputs, err := a.readCurrentStateOutputs(r.Context(), ws)
	if err != nil {
		a.internalError(w, "read current state outputs", err)
		return
	}
	output, ok := outputs[name]
	if !ok {
		jsonapi.WriteError(w, http.StatusNotFound, "Not Found", "Resource not found.")
		return
	}
	jsonapi.WriteResource(w, http.StatusOK, stateOutputResource(ws.ID, name, output))
}
