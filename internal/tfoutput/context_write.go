package tfoutput

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/db"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// The context write endpoints are what an upstream executor uses to publish
// plan/apply snapshots. This executor derives the document instead, so a stored
// document is served when one exists (it is the upstream executor's authority)
// and the derived document otherwise.
const (
	maxContextBody = 8 << 20
	// contextRevisionScale separates an execution epoch from its sequence
	// number, matching upstream's ContextPatchApplier.
	contextRevisionScale = 1_000_000
	maxContextEntries    = 64
)

// contextWrites serializes read-modify-write of one job's stored document
// inside this process; Locker extends that across replicas.
var contextWrites sync.Map

func contextLock(jobID int64) *sync.Mutex {
	lock, _ := contextWrites.LoadOrStore(jobID, &sync.Mutex{})
	return lock.(*sync.Mutex)
}

// lockContext serializes one job's read-modify-write. The process mutex stops
// local contention and the Postgres lock covers other replicas.
func (h *Handler) lockContext(ctx context.Context, jobID int64) (func(), error) {
	local := contextLock(jobID)
	local.Lock()
	if h.deps.Locker == nil {
		return local.Unlock, nil
	}
	release, err := h.deps.Locker.Lock(ctx, db.ContextLockKey(jobID))
	if err != nil {
		local.Unlock()
		return nil, err
	}
	return func() {
		release()
		local.Unlock()
	}, nil
}

var writableContextStatuses = map[string]bool{
	"pending": true, "waitingapproval": true, "approved": true, "queue": true,
	"running": true, "completed": true, "nochanges": true,
}

// storedContext reads the job's saved context document. ok is false when none
// exists; a malformed object is reported as an error so the caller can fall
// back to the derived document.
func (h *Handler) storedContext(ctx context.Context, jobID int64) ([]byte, bool, error) {
	if h.deps.Storage == nil {
		return nil, false, nil
	}
	reader, err := h.deps.Storage.Get(ctx, h.deps.Layout.Context(jobID))
	if errors.Is(err, storage.ErrNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	defer reader.Close()
	document, err := io.ReadAll(io.LimitReader(reader, maxContextBody))
	if err != nil {
		return nil, false, err
	}
	if len(bytes.TrimSpace(document)) == 0 {
		return nil, false, nil
	}
	return document, true, nil
}

// saveContext replaces the whole document, except revisioned entries, which
// only change through a patch.
func (h *Handler) saveContext(w http.ResponseWriter, r *http.Request) {
	job, ok := h.jobForRead(w, r)
	if !ok {
		return
	}
	if !h.mayWriteContext(r, job) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if !writableContextStatuses[strings.ToLower(strings.TrimSpace(job.Status))] {
		http.Error(w, "{}", http.StatusConflict)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxContextBody))
	if err != nil {
		http.Error(w, "{}", http.StatusBadRequest)
		return
	}
	var incoming map[string]any
	if err := json.Unmarshal(body, &incoming); err != nil || incoming == nil {
		http.Error(w, "{}", http.StatusBadRequest)
		return
	}

	release, err := h.lockContext(r.Context(), job.ID)
	if err != nil {
		h.deps.Logger.Error("lock context", "job_id", job.ID, "error", err)
		h.writeContextUnavailable(w)
		return
	}
	defer release()

	stored, exists, err := h.storedContext(r.Context(), job.ID)
	if err != nil {
		h.deps.Logger.Warn("read stored context", "job_id", job.ID, "error", err)
		h.writeContextUnavailable(w)
		return
	}
	var storedDocument map[string]any
	if exists {
		if err := json.Unmarshal(stored, &storedDocument); err != nil {
			// A malformed document cannot protect anything; this write repairs it.
			storedDocument = nil
		}
	}
	protectContextRevisions(storedDocument, incoming)

	if err := h.putContext(r.Context(), job.ID, incoming); err != nil {
		h.deps.Logger.Error("save context", "job_id", job.ID, "error", err)
		h.writeContextUnavailable(w)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(incoming)
}

// patchContext applies per-entry revisions, so a retried or reordered write is
// a no-op.
func (h *Handler) patchContext(w http.ResponseWriter, r *http.Request) {
	job, ok := h.jobForRead(w, r)
	if !ok {
		return
	}
	if !h.mayWriteContext(r, job) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if !writableContextStatuses[strings.ToLower(strings.TrimSpace(job.Status))] {
		http.Error(w, "{}", http.StatusConflict)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxContextBody))
	if err != nil {
		http.Error(w, "{}", http.StatusBadRequest)
		return
	}
	revision, entries, err := parseContextPatch(body, time.Now())
	if err != nil {
		http.Error(w, "{}", http.StatusBadRequest)
		return
	}

	release, err := h.lockContext(r.Context(), job.ID)
	if err != nil {
		h.deps.Logger.Error("lock context", "job_id", job.ID, "error", err)
		h.writeContextUnavailable(w)
		return
	}
	defer release()

	stored, exists, err := h.storedContext(r.Context(), job.ID)
	if err != nil {
		h.deps.Logger.Warn("read stored context", "job_id", job.ID, "error", err)
		h.writeContextUnavailable(w)
		return
	}
	document := map[string]any{}
	if exists {
		if err := json.Unmarshal(stored, &document); err != nil || document == nil {
			h.deps.Logger.Warn("stored context is malformed", "job_id", job.ID)
			h.writeContextUnavailable(w)
			return
		}
	}
	applied, skipped := applyContextPatch(document, revision, entries)
	if len(applied) > 0 {
		if err := h.putContext(r.Context(), job.ID, document); err != nil {
			h.deps.Logger.Error("patch context", "job_id", job.ID, "error", err)
			h.writeContextUnavailable(w)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]int{"applied": len(applied), "skipped": skipped})
}

func (h *Handler) putContext(ctx context.Context, jobID int64, document map[string]any) error {
	if h.deps.Storage == nil {
		return errors.New("context storage is not configured")
	}
	encoded, err := json.Marshal(document)
	if err != nil {
		return err
	}
	return h.deps.Storage.Put(ctx, h.deps.Layout.Context(jobID), bytes.NewReader(encoded), int64(len(encoded)), "application/json")
}

// mayWriteContext allows the executor's shared token and internal executor
// claims. A signed-in user cannot write context, as upstream's canWriteContext
// refuses federated users and non-owners.
func (h *Handler) mayWriteContext(r *http.Request, job store.Job) bool {
	if claims, ok := internalauth.ClaimsFromContext(r.Context()); ok {
		return internalMayRead(claims, job)
	}
	if _, ok := internalauth.IdentityFromContext(r.Context()); ok {
		return false
	}
	return h.deps.AuthToken != "" || (h.deps.InternalAuth == nil && len(h.deps.Verifiers) == 0)
}

type contextPatchEntry struct {
	path  string
	value any
}

// parseContextPatch validates {"revision": n, "set": {path: value|null}} and
// keeps the set's insertion order, which decides how a parent and child in the
// same patch interact.
func parseContextPatch(body []byte, now time.Time) (int64, []contextPatchEntry, error) {
	var envelope struct {
		Revision json.Number     `json:"revision"`
		Set      json.RawMessage `json:"set"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&envelope); err != nil {
		return 0, nil, err
	}
	revision, err := envelope.Revision.Int64()
	if err != nil || revision <= 0 || revision/contextRevisionScale > now.UnixMilli()+10_000 {
		return 0, nil, errors.New("invalid revision")
	}

	setDecoder := json.NewDecoder(bytes.NewReader(envelope.Set))
	token, err := setDecoder.Token()
	if err != nil || token != json.Delim('{') {
		return 0, nil, errors.New("set must be an object")
	}
	var entries []contextPatchEntry
	for setDecoder.More() {
		keyToken, err := setDecoder.Token()
		if err != nil {
			return 0, nil, err
		}
		path, _ := keyToken.(string)
		var value any
		if err := setDecoder.Decode(&value); err != nil {
			return 0, nil, err
		}
		if err := validateContextPath(path, value); err != nil {
			return 0, nil, err
		}
		entries = append(entries, contextPatchEntry{path: path, value: value})
	}
	if len(entries) == 0 || len(entries) > maxContextEntries {
		return 0, nil, errors.New("set must have 1 to 64 entries")
	}
	return revision, entries, nil
}

func validateContextPath(path string, value any) error {
	segments := strings.Split(path, "/")
	if len(segments) > 2 || segments[0] == "" || segments[0] == "contextRevisions" {
		return errors.New("invalid path")
	}
	if len(segments) == 2 && segments[1] == "" {
		return errors.New("invalid path")
	}
	if segments[0] == "planRenderedText" && value != nil {
		text, ok := value.(string)
		if len(segments) != 2 || !ok || len(text) > 1<<20 {
			return errors.New("planRenderedText/<stepId> must be a string under 1 MiB")
		}
	}
	return nil
}

// applyContextPatch writes entries newer than the stored revision and returns
// the paths applied. A parent subsumes its children; a child is ordered against
// its parent's revision.
func applyContextPatch(document map[string]any, revision int64, entries []contextPatchEntry) ([]string, int) {
	revisions := map[string]int64{}
	if stored, ok := document["contextRevisions"].(map[string]any); ok {
		for path, raw := range stored {
			if number, ok := raw.(float64); ok {
				revisions[path] = int64(number)
			}
		}
	}
	children := map[string]map[string]bool{}
	maxChild := map[string]int64{}
	for path, value := range revisions {
		if slash := strings.Index(path, "/"); slash > 0 {
			key := path[:slash]
			if children[key] == nil {
				children[key] = map[string]bool{}
			}
			children[key][path] = true
			if value > maxChild[key] {
				maxChild[key] = value
			}
		}
	}

	var applied []string
	skipped := 0
	for _, entry := range entries {
		slash := strings.Index(entry.path, "/")
		key := entry.path
		current := revisions[entry.path]
		if slash < 0 {
			if maxChild[entry.path] > current {
				current = maxChild[entry.path]
			}
		} else {
			key = entry.path[:slash]
			if revisions[key] > current {
				current = revisions[key]
			}
		}
		if revision <= current {
			skipped++
			continue
		}
		writeContextValue(document, entry.path, entry.value)
		revisions[entry.path] = revision
		if slash < 0 {
			for child := range children[entry.path] {
				delete(revisions, child)
			}
			delete(children, entry.path)
			delete(maxChild, entry.path)
		} else {
			if children[key] == nil {
				children[key] = map[string]bool{}
			}
			children[key][entry.path] = true
			if revision > maxChild[key] {
				maxChild[key] = revision
			}
		}
		applied = append(applied, entry.path)
	}
	if len(revisions) > 0 {
		stored := make(map[string]any, len(revisions))
		for path, value := range revisions {
			stored[path] = value
		}
		document["contextRevisions"] = stored
	}
	return applied, skipped
}

// protectContextRevisions keeps every stored revisioned entry in a full
// replace, and drops the incoming revision map.
func protectContextRevisions(stored, incoming map[string]any) {
	delete(incoming, "contextRevisions")
	if stored == nil {
		return
	}
	revisions, ok := stored["contextRevisions"].(map[string]any)
	if !ok {
		return
	}
	for path := range revisions {
		writeContextValue(incoming, path, readContextValue(stored, path))
	}
	incoming["contextRevisions"] = revisions
}

func readContextValue(document map[string]any, path string) any {
	slash := strings.Index(path, "/")
	if slash < 0 {
		return document[path]
	}
	parent, ok := document[path[:slash]].(map[string]any)
	if !ok {
		return nil
	}
	return parent[path[slash+1:]]
}

func writeContextValue(document map[string]any, path string, value any) {
	slash := strings.Index(path, "/")
	if slash < 0 {
		if value == nil {
			delete(document, path)
		} else {
			document[path] = value
		}
		return
	}
	key, child := path[:slash], path[slash+1:]
	if value == nil {
		if parent, ok := document[key].(map[string]any); ok {
			delete(parent, child)
		}
		return
	}
	parent, ok := document[key].(map[string]any)
	if !ok {
		parent = map[string]any{}
		document[key] = parent
	}
	parent[child] = value
}

// sanitizeContextDocument redacts the plan, apply and output values upstream's
// ContextSanitizer redacts, so a stored executor snapshot never exposes a
// sensitive value through the read endpoint.
func sanitizeContextDocument(document []byte) ([]byte, error) {
	var root map[string]any
	if err := json.Unmarshal(document, &root); err != nil {
		return nil, err
	}
	for _, key := range []string{"planStructuredOutput", "applyStructuredOutput"} {
		steps, ok := root[key].(map[string]any)
		if !ok {
			continue
		}
		for _, raw := range steps {
			changes, ok := raw.([]any)
			if !ok {
				continue
			}
			for _, item := range changes {
				change, ok := item.(map[string]any)
				if !ok {
					continue
				}
				for _, field := range []struct{ value, sensitive string }{
					{"before", "beforeSensitive"}, {"after", "afterSensitive"},
				} {
					if value, present := change[field.value]; present {
						change[field.value] = sanitizeContextNode(value, change[field.sensitive])
					}
				}
			}
		}
	}
	if steps, ok := root["terraformOutputs"].(map[string]any); ok {
		for _, raw := range steps {
			outputs, ok := raw.([]any)
			if !ok {
				continue
			}
			for _, item := range outputs {
				output, ok := item.(map[string]any)
				if !ok {
					continue
				}
				if sensitive, _ := output["sensitive"].(bool); sensitive {
					output["value"] = nil
				}
			}
		}
	}
	return json.Marshal(root)
}

func sanitizeContextNode(value, sensitive any) any {
	if flag, ok := sensitive.(bool); ok && flag {
		return nil
	}
	switch typed := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(typed))
		nested, _ := sensitive.(map[string]any)
		for key, child := range typed {
			result[key] = sanitizeContextNode(child, nested[key])
		}
		return result
	case []any:
		result := make([]any, len(typed))
		nested, _ := sensitive.([]any)
		for index, child := range typed {
			var marker any
			if index < len(nested) {
				marker = nested[index]
			}
			result[index] = sanitizeContextNode(child, marker)
		}
		return result
	default:
		return value
	}
}
