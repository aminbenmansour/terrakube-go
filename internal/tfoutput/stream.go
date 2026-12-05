package tfoutput

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// The context stream pushes the same structured plan and apply views the GET
// endpoint serves, as soon as each becomes derivable: a plan when its archived
// JSON is readable, an apply once its step is terminal. Upstream streams the
// executor's context patches; this executor writes no patches, so the derived
// views are pushed instead. The UI keeps polling /context/v1 as the authority.
const (
	streamPollInterval      = time.Second
	streamHeartbeatInterval = 15 * time.Second
	streamMaxDuration       = 5 * time.Minute
)

// liveEvent is the shape the run page merges: one changed phase, keyed by the
// step id it belongs to.
type liveEvent struct {
	Phase          string                  `json:"phase"`
	Changes        map[string]any          `json:"changes"`
	JobDiagnostics map[string][]diagnostic `json:"jobDiagnostics"`
}

// liveEvents derives the plan and apply views that have not been pushed yet.
// A plan is derivable once its archived JSON can be read; the apply view needs
// the plan's changes and a terminal apply step.
func (h *Handler) liveEvents(ctx context.Context, job store.Job, emitted map[string]bool) []liveEvent {
	steps, err := h.deps.Store.ListStepsByJob(ctx, job.ID)
	if err != nil {
		return nil
	}
	var events []liveEvent
	var structuredPlan []planChange
	for _, step := range steps {
		changes, diagnostics, ok := h.planChanges(ctx, job, step)
		if !ok {
			continue
		}
		if structuredPlan == nil && step.StepNumber == planStepNumber {
			structuredPlan = changes
		}
		key := "plan/" + step.ID
		if emitted[key] {
			continue
		}
		emitted[key] = true
		events = append(events, liveEvent{
			Phase:          "plan",
			Changes:        map[string]any{step.ID: changes},
			JobDiagnostics: map[string][]diagnostic{step.ID: diagnostics},
		})
	}
	if structuredPlan == nil {
		return events
	}
	for _, step := range steps {
		if step.StepNumber != applyStepNumber || !isTerminal(step.Status) {
			continue
		}
		key := "apply/" + step.ID
		if emitted[key] {
			return events
		}
		emitted[key] = true
		events = append(events, liveEvent{
			Phase:   "apply",
			Changes: map[string]any{step.ID: applyChangesFromLog(structuredPlan, h.stepLog(ctx, job, step), applyStepStatus(step))},
		})
		return events
	}
	return events
}

func (h *Handler) streamContext(w http.ResponseWriter, r *http.Request) {
	job, ok := h.jobForRead(w, r)
	if !ok {
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	emitted := make(map[string]bool)
	deadline := time.Now().Add(streamMaxDuration)
	lastWrite := time.Now()
	ticker := time.NewTicker(streamPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			for _, event := range h.liveEvents(r.Context(), job, emitted) {
				if !writeLiveEvent(w, flusher, event) {
					return
				}
				lastWrite = time.Now()
			}
			if isTerminal(&job.Status) {
				// Nothing more can be archived once the run is terminal.
				writeEndEvent(w, flusher, "complete")
				return
			}
			if time.Now().After(deadline) {
				writeEndEvent(w, flusher, "rotate")
				return
			}
			if time.Since(lastWrite) >= streamHeartbeatInterval {
				_, _ = fmt.Fprint(w, ": heartbeat\n\n")
				flusher.Flush()
				lastWrite = time.Now()
			}
		}
	}
}

func writeLiveEvent(w http.ResponseWriter, flusher http.Flusher, event liveEvent) bool {
	document, err := json.Marshal(event)
	if err != nil {
		return true
	}
	_, err = fmt.Fprintf(w, "data: %s\n\n", document)
	flusher.Flush()
	return err == nil
}

func writeEndEvent(w http.ResponseWriter, flusher http.Flusher, reason string) {
	_, _ = fmt.Fprintf(w, "event: end\ndata: {\"reason\":%q}\n\n", reason)
	flusher.Flush()
}
