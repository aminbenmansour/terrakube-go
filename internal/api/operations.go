package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// The UI's workspace create and settings screens use the JSON:API atomic
// operations extension instead of POST /workspace and PATCH /workspace/{id}.
type atomicOperation struct {
	Op   string               `json:"op"`
	Href string               `json:"href"`
	Data *jsonapi.RequestData `json:"data"`
}

type atomicResult struct {
	Data any `json:"data"`
}

// atomicErrorWriter captures one operation's JSON:API error so the atomic
// extension can fold it into upstream's per-operation failure array.
type atomicErrorWriter struct {
	header http.Header
	status int
	body   bytes.Buffer

	// precommit marks errors upstream raises from a precommit lifecycle hook
	// (workspace name conflicts); those bypass the per-operation failure array.
	precommit bool
}

func newAtomicErrorWriter() *atomicErrorWriter {
	return &atomicErrorWriter{header: http.Header{}}
}

func (w *atomicErrorWriter) Header() http.Header { return w.header }

func (w *atomicErrorWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}

func (w *atomicErrorWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.body.Write(p)
}

type atomicErrorContainer struct {
	Errors []atomicErrorItem `json:"errors"`
}

type atomicErrorItem struct {
	Detail string `json:"detail"`
	Status string `json:"status,omitempty"`
}

// writeAtomicFailure reproduces Elide's JsonApiAtomicOperations failure body:
// HTTP 400 with one container per requested operation. Earlier operations say
// a later one failed, the failed one carries its detail and status, and later
// operations never ran.
func writeAtomicFailure(w http.ResponseWriter, operations, failedAt int, failure *atomicErrorWriter) {
	if failure.precommit {
		w.Header().Set("Content-Type", jsonapi.MediaType+"; charset=utf-8")
		status := failure.status
		if status == 0 {
			status = http.StatusInternalServerError
		}
		w.WriteHeader(status)
		_, _ = w.Write(failure.body.Bytes())
		return
	}
	detail, status := atomicErrorDetails(failure)
	containers := make([]atomicErrorContainer, operations)
	for i := range containers {
		switch {
		case i == failedAt:
			containers[i].Errors = []atomicErrorItem{{
				Detail: html.EscapeString(detail),
				Status: status,
			}}
		case i < failedAt:
			containers[i].Errors = []atomicErrorItem{{Detail: "Subsequent operation failed."}}
		default:
			containers[i].Errors = []atomicErrorItem{{Detail: "Operation not executed. Terminated by earlier failure."}}
		}
	}
	w.Header().Set("Content-Type", jsonapi.MediaType+"; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(containers)
}

func atomicErrorDetails(out *atomicErrorWriter) (detail, status string) {
	var doc struct {
		Errors []struct {
			Detail string `json:"detail"`
			Status string `json:"status"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(out.body.Bytes(), &doc); err == nil && len(doc.Errors) > 0 {
		detail = doc.Errors[0].Detail
		status = doc.Errors[0].Status
	}
	if status == "" {
		if out.status != 0 {
			status = strconv.Itoa(out.status)
		} else {
			status = "500"
		}
	}
	if detail == "" {
		detail = "The request could not be completed."
	}
	return detail, status
}

// atomicRequest asks for the same media type on Accept as on Content-Type;
// upstream answers 415 when either is missing.
func isAtomicRequest(r *http.Request) bool {
	const marker = "jsonapi.org/ext/atomic"
	return strings.Contains(r.Header.Get("Content-Type"), marker) &&
		strings.Contains(r.Header.Get("Accept"), marker)
}

func atomicOperationCode(operation atomicOperation) string {
	return strings.ToLower(operation.Op)
}

func (a *API) atomicOperations(w http.ResponseWriter, r *http.Request) {
	if !isAtomicRequest(r) {
		jsonapi.WriteError(w, http.StatusUnsupportedMediaType, "Unsupported Media Type", "Unsupported Media Type")
		return
	}

	var doc struct {
		Operations []atomicOperation `json:"atomic:operations"`
	}
	if err := json.NewDecoder(r.Body).Decode(&doc); err != nil {
		jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Request", "invalid JSON: "+err.Error())
		return
	}

	// Elide parses op as an enum before running any action, so an unknown code
	// is one JSON:API error document rather than a per-operation failure array.
	for _, operation := range doc.Operations {
		switch atomicOperationCode(operation) {
		case "add", "update", "remove":
		default:
			jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Request",
				"Bad Request Body'Invalid Atomic Operations extension operation code:"+operation.Op+"'")
			return
		}
	}

	results := make([]atomicResult, 0, len(doc.Operations))
	var webhookRefs []webhookSyncRef
	var createdWebhooks []string
	committed := false
	// A failed batch must not leave the webhook rows it created; the UI
	// promises that a failed save changes nothing.
	defer func() {
		if !committed {
			a.rollbackWebhooks(r, createdWebhooks)
		}
	}()
	for i, operation := range doc.Operations {
		out := newAtomicErrorWriter()
		var (
			data any
			ref  webhookSyncRef
			ok   bool
		)
		if isWebhookAtomicHref(operation.Href) {
			data, ref, ok = a.atomicWebhook(out, r, operation)
		} else {
			data, ok = a.atomicWorkspace(out, r, operation)
		}
		if !ok {
			writeAtomicFailure(w, len(doc.Operations), i, out)
			return
		}
		if ref.id != "" {
			ref.op = i
			webhookRefs = append(webhookRefs, ref)
			if ref.created {
				createdWebhooks = append(createdWebhooks, ref.id)
			}
		}
		results = append(results, atomicResult{Data: data})
	}

	out := newAtomicErrorWriter()
	if failedOp, ok := a.syncAtomicWebhooks(out, r, webhookRefs); !ok {
		writeAtomicFailure(w, len(doc.Operations), failedOp, out)
		return
	}
	committed = true

	w.Header().Set("Content-Type", jsonapi.MediaType+"; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"atomic:results": results})
}

// atomicWorkspace runs one add/update/remove against a workspace href. Errors
// are written to w for the caller to fold into the batch failure response.
func (a *API) atomicWorkspace(w http.ResponseWriter, r *http.Request, operation atomicOperation) (any, bool) {
	switch atomicOperationCode(operation) {
	case "add":
		orgID, _, ok := atomicWorkspaceHref(operation.Href, false)
		if !ok {
			jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Operation", "Unsupported href: "+operation.Href)
			return nil, false
		}
		if operation.Data == nil || operation.Data.Type != "workspace" {
			jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Operation", "data.type must be workspace")
			return nil, false
		}
		if !a.authorizeWorkspaceWrite(w, r, orgID, nil) {
			return nil, false
		}
		ws, ok := a.createWorkspaceFromData(w, r, orgID, operation.Data)
		if !ok {
			if out, isWriter := w.(*atomicErrorWriter); isWriter && out.status == http.StatusConflict {
				out.precommit = true
			}
			return nil, false
		}
		return workspaceResource(ws), true
	case "update":
		orgID, wsID, ok := atomicWorkspaceHref(operation.Href, true)
		if !ok {
			jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Operation", "Unsupported href: "+operation.Href)
			return nil, false
		}
		ws, ok := a.atomicWorkspaceTarget(w, r, orgID, wsID)
		if !ok {
			return nil, false
		}
		if operation.Data == nil || operation.Data.Type != "workspace" {
			jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Operation", "data.type must be workspace")
			return nil, false
		}
		if !a.applyWorkspaceUpdate(w, r, ws, operation.Data) {
			if out, isWriter := w.(*atomicErrorWriter); isWriter && out.status == http.StatusConflict {
				out.precommit = true
			}
			return nil, false
		}
		return nil, true
	case "remove":
		orgID, wsID, ok := atomicWorkspaceHref(operation.Href, true)
		if !ok {
			jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Operation", "Unsupported href: "+operation.Href)
			return nil, false
		}
		if _, ok := a.atomicWorkspaceTarget(w, r, orgID, wsID); !ok {
			return nil, false
		}
		if err := a.removeWorkspace(r.Context(), wsID); err != nil {
			if !a.writeStoreError(w, "delete workspace", err) {
				a.internalError(w, "delete workspace", err)
			}
			return nil, false
		}
		return nil, true
	}
	jsonapi.WriteError(w, http.StatusBadRequest, "Invalid Operation", "Unsupported op: "+operation.Op)
	return nil, false
}

// atomicWorkspaceTarget loads and authorizes the workspace named by an href,
// answering an unknown or foreign workspace with upstream's detail.
func (a *API) atomicWorkspaceTarget(w http.ResponseWriter, r *http.Request, orgID, wsID string) (store.Workspace, bool) {
	ws, err := a.deps.Store.GetWorkspace(r.Context(), wsID)
	if errors.Is(err, pgx.ErrNoRows) {
		jsonapi.WriteError(w, http.StatusNotFound, "Not Found", "Unknown identifier ["+wsID+"] for workspace")
		return store.Workspace{}, false
	}
	if err != nil {
		if !a.writeStoreError(w, "get workspace", err) {
			a.internalError(w, "get workspace", err)
		}
		return store.Workspace{}, false
	}
	if ws.OrganizationID != orgID {
		jsonapi.WriteError(w, http.StatusNotFound, "Not Found", "Unknown identifier ["+wsID+"] for workspace")
		return store.Workspace{}, false
	}
	if !a.authorizeWorkspaceWrite(w, r, orgID, &ws) {
		return store.Workspace{}, false
	}
	return ws, true
}

// atomicWorkspaceHref reads the href the UI sends: the collection
// /organization/{org}/workspace for an add, the item for an update or remove.
func atomicWorkspaceHref(href string, item bool) (orgID string, wsID string, ok bool) {
	segments := strings.Split(strings.Trim(strings.TrimPrefix(href, "/organization/"), "/"), "/")
	if len(segments) != 2 && len(segments) != 3 {
		return "", "", false
	}
	if segments[1] != "workspace" {
		return "", "", false
	}
	if _, err := uuid.Parse(segments[0]); err != nil {
		return "", "", false
	}
	if len(segments) == 3 {
		if !item {
			return "", "", false
		}
		if _, err := uuid.Parse(segments[2]); err != nil {
			return "", "", false
		}
		return segments[0], segments[2], true
	}
	if item {
		return "", "", false
	}
	return segments[0], "", true
}
