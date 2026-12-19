// Package logs implements upstream's /logs API, where an executor configured
// with log-via-api=true appends live output to the same Redis stream that
// /tfoutput/v1 reads. The controller and service are
// api/.../plugin/logs/LogsController.java and LogsService.java.
package logs

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/httpapi"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/queue"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

// lineOverheadBytes is what a line costs in an append request besides its
// text: the object, the ids and the line number.
const lineOverheadBytes = 96

// Queue is the Redis stream surface log ingest needs.
type Queue interface {
	PublishCappedBatch(ctx context.Context, entries []queue.StreamEntry, maxLen int64) error
	EnsureGroup(ctx context.Context, stream, group string) error
}

// Deps are the collaborators the /logs handlers need.
type Deps struct {
	Queue        Queue
	Store        store.Querier
	Logger       *slog.Logger
	AuthToken    string
	InternalAuth *internalauth.Validator
	Verifiers    []internalauth.Verifier
	// RedisMaxLen is the approximate cap on each job's live stream.
	RedisMaxLen int64
	// AppendMaxBytes rejects a batch over this byte cost; zero disables it.
	AppendMaxBytes int64
	// AppendLineMaxBytes cuts a line kept in the live stream; zero keeps it
	// whole.
	AppendLineMaxBytes int
}

type handler struct {
	deps Deps
}

// New builds the /logs router.
func New(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	h := &handler{deps: deps}
	r := chi.NewRouter()
	r.Use(httpapi.LimitBody(jsonapi.MaxBodyBytes))
	r.Use(h.authenticate)
	r.Post("/", h.appendLogs)
	r.Post("/{jobID}/setup-consumer-groups", h.setupConsumerGroups)
	return r
}

func (h *handler) authenticate(next http.Handler) http.Handler {
	if h.deps.AuthToken == "" && h.deps.InternalAuth == nil && len(h.deps.Verifiers) == 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := internalauth.ExtractToken(r.Header.Get("Authorization"))
		if raw == "" {
			unauthorized(w)
			return
		}
		if h.deps.AuthToken != "" && subtle.ConstantTimeCompare([]byte(raw), []byte(h.deps.AuthToken)) == 1 {
			next.ServeHTTP(w, r)
			return
		}
		if h.deps.InternalAuth != nil {
			if claims, err := h.deps.InternalAuth.Parse(raw); err == nil &&
				internalauth.Classify(claims) != internalauth.TypeNotInternal {
				if internalauth.Classify(claims) == internalauth.TypeWorkspaceExecutor &&
					(h.deps.Store == nil || tfstate.ValidateActiveStep(r.Context(), h.deps.Store, claims) != nil) {
					unauthorized(w)
					return
				}
				next.ServeHTTP(w, r.WithContext(internalauth.WithClaims(r.Context(), claims)))
				return
			}
		}
		if len(h.deps.Verifiers) > 0 {
			if identity, ok := internalauth.Authenticate(r.Context(), r.Header.Get("Authorization"), "", h.deps.Verifiers...); ok {
				next.ServeHTTP(w, r.WithContext(internalauth.WithIdentity(r.Context(), identity)))
				return
			}
		}
		unauthorized(w)
	})
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}

type logLine struct {
	JobID      *int   `json:"jobId"`
	StepID     string `json:"stepId"`
	LineNumber *int   `json:"lineNumber"`
	Output     string `json:"output"`
}

type logsRequest struct {
	Data []logLine `json:"data"`
}

func (h *handler) appendLogs(w http.ResponseWriter, r *http.Request) {
	if h.deps.Queue == nil {
		jsonapi.WriteError(w, http.StatusServiceUnavailable, "Service Unavailable", "Log ingestion is not configured.")
		return
	}
	var request logsRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		if errors.Is(err, io.EOF) {
			jsonapi.WriteError(w, http.StatusBadRequest, "Bad Request", "The request body is required.")
			return
		}
		jsonapi.WriteError(w, http.StatusBadRequest, "Bad Request", "The request body is not valid JSON.")
		return
	}
	if len(request.Data) == 0 {
		writeOK(w)
		return
	}

	var cost int64
	for _, line := range request.Data {
		if line.JobID == nil {
			jsonapi.WriteError(w, http.StatusBadRequest, "Bad Request", "Each log line must have a jobId.")
			return
		}
		cost += lineOverheadBytes + int64(len(line.Output))
	}
	if h.deps.AppendMaxBytes > 0 && cost > h.deps.AppendMaxBytes {
		h.deps.Logger.Warn("refusing a log request over the limit", "bytes", cost, "limit", h.deps.AppendMaxBytes)
		jsonapi.WriteError(w, http.StatusRequestEntityTooLarge, "Payload Too Large",
			fmt.Sprintf("The log request is larger than %d bytes", h.deps.AppendMaxBytes))
		return
	}

	entries := make([]queue.StreamEntry, 0, len(request.Data))
	for _, line := range request.Data {
		jobID := strconv.Itoa(*line.JobID)
		lineNumber := "null"
		if line.LineNumber != nil {
			lineNumber = strconv.Itoa(*line.LineNumber)
		}
		entries = append(entries, queue.StreamEntry{
			Stream: jobID,
			Values: map[string]any{
				"jobId":      jobID,
				"stepId":     line.StepID,
				"lineNumber": lineNumber,
				"output":     capLine(line.Output, h.deps.AppendLineMaxBytes),
			},
		})
	}
	if err := h.deps.Queue.PublishCappedBatch(r.Context(), entries, h.deps.RedisMaxLen); err != nil {
		h.deps.Logger.Error("append logs failed", "error", err)
		jsonapi.WriteError(w, http.StatusInternalServerError, "Internal Server Error", "The log request could not be stored.")
		return
	}
	writeOK(w)
}

func (h *handler) setupConsumerGroups(w http.ResponseWriter, r *http.Request) {
	if h.deps.Queue == nil {
		jsonapi.WriteError(w, http.StatusServiceUnavailable, "Service Unavailable", "Log ingestion is not configured.")
		return
	}
	jobID := chi.URLParam(r, "jobID")
	for _, group := range []string{"CLI", "UI"} {
		if err := h.deps.Queue.EnsureGroup(r.Context(), jobID, group); err != nil {
			h.deps.Logger.Error("setup log consumer group failed", "job_id", jobID, "group", group, "error", err)
		}
	}
	writeOK(w)
}

func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", jsonapi.MediaType)
	w.WriteHeader(http.StatusOK)
}

// capLine cuts a line over maxBytes of UTF-8 without splitting a character,
// saying how many bytes were left out of the live view, as upstream's
// LogLine.cap does.
func capLine(line string, maxBytes int) string {
	if maxBytes <= 0 || len(line) <= maxBytes {
		return line
	}
	end := maxBytes
	for end > 0 && line[end]&0xc0 == 0x80 {
		end--
	}
	return line[:end] + fmt.Sprintf(" ... [%d bytes left out of the live view, the saved output has the whole line]", len(line)-end)
}
