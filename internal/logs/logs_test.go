package logs

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	internalauth "github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/jsonapi"
	"github.com/aminbenmansour/terrakube-go/internal/queue"
	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type publishedBatch struct {
	entries []queue.StreamEntry
	maxLen  int64
}

type fakeQueue struct {
	mu       sync.Mutex
	batches  []publishedBatch
	groups   []string
	batchErr error
	groupErr error
}

func (q *fakeQueue) PublishCappedBatch(_ context.Context, entries []queue.StreamEntry, maxLen int64) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.batchErr != nil {
		return q.batchErr
	}
	copied := make([]queue.StreamEntry, len(entries))
	for i, entry := range entries {
		values := make(map[string]any, len(entry.Values))
		for key, value := range entry.Values {
			values[key] = value
		}
		copied[i] = queue.StreamEntry{Stream: entry.Stream, Values: values}
	}
	q.batches = append(q.batches, publishedBatch{entries: copied, maxLen: maxLen})
	return nil
}

func (q *fakeQueue) EnsureGroup(_ context.Context, stream, group string) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.groups = append(q.groups, stream+"/"+group)
	return q.groupErr
}

func (q *fakeQueue) allEntries() ([]queue.StreamEntry, int64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	var entries []queue.StreamEntry
	var maxLen int64
	for _, batch := range q.batches {
		entries = append(entries, batch.entries...)
		maxLen = batch.maxLen
	}
	return entries, maxLen
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func mounted(h http.Handler) http.Handler {
	mux := chi.NewRouter()
	mux.Mount("/logs", h)
	return mux
}

func testHandler(q Queue) http.Handler {
	return mounted(New(Deps{
		Queue:              q,
		Logger:             discardLogger(),
		AuthToken:          "secret",
		RedisMaxLen:        200000,
		AppendMaxBytes:     4194304,
		AppendLineMaxBytes: 65536,
	}))
}

func logsBody(outputs ...string) string {
	lines := make([]map[string]any, 0, len(outputs))
	for i, output := range outputs {
		lines = append(lines, map[string]any{
			"jobId":      42,
			"stepId":     "step-1",
			"lineNumber": i + 1,
			"output":     output,
		})
	}
	raw, _ := json.Marshal(map[string]any{"data": lines})
	return string(raw)
}

func postLogs(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/logs", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAppendLogsWritesTheUpstreamStreamFields(t *testing.T) {
	q := &fakeQueue{}
	h := testHandler(q)

	body := `{"data":[` +
		`{"jobId":42,"stepId":"step-1","lineNumber":1,"output":"hello\n"},` +
		`{"jobId":43,"stepId":"step-2","lineNumber":7,"output":"world\n"}` +
		`]}`
	rec := postLogs(t, h, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, jsonapi.MediaType) {
		t.Errorf("Content-Type = %q, want %q", got, jsonapi.MediaType)
	}

	entries, maxLen := q.allEntries()
	if len(entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(entries))
	}
	if maxLen != 200000 {
		t.Errorf("maxLen = %d, want 200000", maxLen)
	}
	want := []struct {
		stream string
		values map[string]any
	}{
		{"42", map[string]any{"jobId": "42", "stepId": "step-1", "lineNumber": "1", "output": "hello\n"}},
		{"43", map[string]any{"jobId": "43", "stepId": "step-2", "lineNumber": "7", "output": "world\n"}},
	}
	for i, expected := range want {
		if entries[i].Stream != expected.stream {
			t.Errorf("entry %d stream = %q, want %q", i, entries[i].Stream, expected.stream)
		}
		for key, value := range expected.values {
			if got := fmt.Sprint(entries[i].Values[key]); got != fmt.Sprint(value) {
				t.Errorf("entry %d %s = %q, want %q", i, key, got, value)
			}
		}
	}
}

func TestAppendLogsCapsEachLineAtTheConfiguredBytes(t *testing.T) {
	tests := []struct {
		name     string
		maxBytes int
		output   string
		want     string
	}{
		{
			name:     "ascii",
			maxBytes: 100,
			output:   strings.Repeat("q", 150),
			want: strings.Repeat("q", 100) +
				" ... [50 bytes left out of the live view, the saved output has the whole line]",
		},
		{
			name:     "keeps a whole utf-8 character",
			maxBytes: 5,
			output:   strings.Repeat("é", 60),
			want: "éé ... [116 bytes left out of the live view, " +
				"the saved output has the whole line]",
		},
		{
			name:     "zero keeps the line whole",
			maxBytes: 0,
			output:   strings.Repeat("x", 200),
			want:     strings.Repeat("x", 200),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := &fakeQueue{}
			h := mounted(New(Deps{
				Queue:              q,
				Logger:             discardLogger(),
				AuthToken:          "secret",
				RedisMaxLen:        200000,
				AppendMaxBytes:     4194304,
				AppendLineMaxBytes: tc.maxBytes,
			}))
			rec := postLogs(t, h, logsBody(tc.output))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
			}
			entries, _ := q.allEntries()
			if len(entries) != 1 {
				t.Fatalf("entries = %d, want 1", len(entries))
			}
			if got := entries[0].Values["output"]; got != tc.want {
				t.Errorf("output = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAppendLogsRejectsBodiesOverTheLimit(t *testing.T) {
	const twoLinesOverhead = 2 * 96
	tests := []struct {
		name      string
		limit     int64
		body      string
		wantWrite bool
	}{
		{
			name:      "exactly at the limit is appended",
			limit:     twoLinesOverhead + 100,
			body:      logsBody(strings.Repeat("a", 50), strings.Repeat("b", 50)),
			wantWrite: true,
		},
		{
			name:  "one byte over is refused",
			limit: twoLinesOverhead + 100,
			body:  logsBody(strings.Repeat("a", 50), strings.Repeat("b", 51)),
		},
		{
			name:  "the limit counts bytes not characters",
			limit: 96 + 100,
			// 60 two-byte characters are 120 bytes.
			body: logsBody(strings.Repeat("é", 60)),
		},
		{
			name:  "many empty lines still pay the overhead",
			limit: 10 * 96,
			body:  logsBody("", "", "", "", "", "", "", "", "", "", ""),
		},
		{
			name:      "a zero limit disables the check",
			limit:     0,
			body:      logsBody(strings.Repeat("a", 200)),
			wantWrite: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := &fakeQueue{}
			h := mounted(New(Deps{
				Queue:              q,
				Logger:             discardLogger(),
				AuthToken:          "secret",
				RedisMaxLen:        200000,
				AppendMaxBytes:     tc.limit,
				AppendLineMaxBytes: 65536,
			}))
			rec := postLogs(t, h, tc.body)
			entries, _ := q.allEntries()
			if tc.wantWrite {
				if rec.Code != http.StatusOK {
					t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
				}
				if len(entries) == 0 {
					t.Fatal("nothing was written")
				}
				return
			}
			if rec.Code != http.StatusRequestEntityTooLarge {
				t.Fatalf("status = %d, want 413: %s", rec.Code, rec.Body.String())
			}
			if len(entries) != 0 {
				t.Fatalf("entries = %d, want none written", len(entries))
			}
			if !strings.Contains(rec.Body.String(), "The log request is larger than "+strconv.FormatInt(tc.limit, 10)+" bytes") {
				t.Errorf("body = %s, want the limit in the detail", rec.Body.String())
			}
		})
	}
}

func TestAppendLogsAcceptsAnEmptyRequestAndRejectsMalformedJSON(t *testing.T) {
	q := &fakeQueue{}
	h := testHandler(q)
	for _, body := range []string{`{}`, `{"data":[]}`, `{"data":null}`, `null`} {
		rec := postLogs(t, h, body)
		if rec.Code != http.StatusOK {
			t.Errorf("body %q: status = %d, want 200: %s", body, rec.Code, rec.Body.String())
		}
		if entries, _ := q.allEntries(); len(entries) != 0 {
			t.Errorf("body %q wrote %d entries, want none", body, len(entries))
		}
	}
	for _, body := range []string{``, `{"data":`, `{"data":[{"stepId":"1","output":"x"}]}`} {
		rec := postLogs(t, h, body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("body %q: status = %d, want 400: %s", body, rec.Code, rec.Body.String())
		}
		if entries, _ := q.allEntries(); len(entries) != 0 {
			t.Errorf("body %q wrote %d entries, want none", body, len(entries))
		}
	}
}

func TestSetupConsumerGroupsCreatesBothGroupsAndSwallowsErrors(t *testing.T) {
	for _, groupErr := range []error{nil, errors.New("redis down")} {
		t.Run(fmt.Sprintf("error=%v", groupErr), func(t *testing.T) {
			q := &fakeQueue{groupErr: groupErr}
			h := testHandler(q)
			req := httptest.NewRequest(http.MethodPost, "/logs/job-42/setup-consumer-groups", nil)
			req.Header.Set("Authorization", "Bearer secret")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
			}
			if rec.Body.Len() != 0 {
				t.Errorf("body = %q, want empty", rec.Body.String())
			}
			if got := strings.Join(q.groups, ","); got != "job-42/CLI,job-42/UI" {
				t.Errorf("groups = %q, want CLI then UI", got)
			}
		})
	}
}

func TestLogsRequireAuthentication(t *testing.T) {
	q := &fakeQueue{}
	h := testHandler(q)
	for _, header := range []string{"", "Bearer nope"} {
		req := httptest.NewRequest(http.MethodPost, "/logs", strings.NewReader(`{}`))
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("header %q: status = %d, want 401", header, rec.Code)
		}
	}
	if rec := postLogs(t, h, `{}`); rec.Code != http.StatusOK {
		t.Fatalf("shared token: status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}

type stepStore struct {
	store.Querier
	steps map[string]store.Step
}

func (s *stepStore) GetStep(_ context.Context, id string) (store.Step, error) {
	step, ok := s.steps[id]
	if !ok {
		return store.Step{}, pgx.ErrNoRows
	}
	return step, nil
}

type staticVerifier struct {
	identity *internalauth.Identity
}

func (v staticVerifier) Verify(context.Context, string) (*internalauth.Identity, error) {
	if v.identity == nil {
		return nil, errors.New("unknown token")
	}
	return v.identity, nil
}

func TestLogsAcceptInternalTokensWhileTheRunnerStepIsActive(t *testing.T) {
	secret := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	validator, err := internalauth.NewValidator(secret)
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}
	running := "running"
	completed := "completed"
	st := &stepStore{steps: map[string]store.Step{
		"step-running": {ID: "step-running", Status: &running},
		"step-done":    {ID: "step-done", Status: &completed},
	}}
	q := &fakeQueue{}
	h := mounted(New(Deps{
		Queue:        q,
		Store:        st,
		Logger:       discardLogger(),
		InternalAuth: validator,
		RedisMaxLen:  200000,
	}))
	sign := func(t *testing.T, claims internalauth.Claims) string {
		t.Helper()
		token, err := internalauth.Sign(secret, claims)
		if err != nil {
			t.Fatalf("Sign() error = %v", err)
		}
		return token
	}
	tests := []struct {
		name   string
		claims internalauth.Claims
		want   int
	}{
		{"executor service token", internalauth.Claims{}, http.StatusOK},
		{"runner on active step", internalauth.Claims{WorkspaceID: "ws-1", JobID: "42", StepID: "step-running"}, http.StatusOK},
		{"runner on finished step", internalauth.Claims{WorkspaceID: "ws-1", JobID: "42", StepID: "step-done"}, http.StatusUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/logs", strings.NewReader(`{}`))
			req.Header.Set("Authorization", "Bearer "+sign(t, tc.claims))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}

	userHandler := mounted(New(Deps{
		Queue:     &fakeQueue{},
		Logger:    discardLogger(),
		Verifiers: []internalauth.Verifier{staticVerifier{identity: &internalauth.Identity{Issuer: "dex", Email: "u@example.com"}}},
	}))
	req := httptest.NewRequest(http.MethodPost, "/logs", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer user-token")
	rec := httptest.NewRecorder()
	userHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("user token: status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}

func TestAppendLogsWritesTheJobStreamInRedis(t *testing.T) {
	redisURL := os.Getenv("TERRAKUBE_TEST_REDIS_URL")
	if redisURL == "" {
		t.Skip("TERRAKUBE_TEST_REDIS_URL is not set")
	}
	redisQueue, err := queue.New(redisURL)
	if err != nil {
		t.Fatalf("queue.New: %v", err)
	}
	t.Cleanup(func() { _ = redisQueue.Close() })

	const jobID = 990101
	stream := strconv.Itoa(jobID)
	ctx := context.Background()
	t.Cleanup(func() { _ = redisQueue.DeleteStream(context.Background(), stream) })

	h := mounted(New(Deps{
		Queue:              redisQueue,
		Logger:             discardLogger(),
		RedisMaxLen:        200000,
		AppendMaxBytes:     4194304,
		AppendLineMaxBytes: 65536,
	}))
	body := fmt.Sprintf(`{"data":[{"jobId":%d,"stepId":"step-1","lineNumber":1,"output":"one\n"},`+
		`{"jobId":%d,"stepId":"step-1","lineNumber":2,"output":"two\n"}]}`, jobID, jobID)
	req := httptest.NewRequest(http.MethodPost, "/logs", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("append status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	messages, err := redisQueue.ReadStream(ctx, stream, "0-0", 10, -1)
	if err != nil {
		t.Fatalf("ReadStream: %v", err)
	}
	if len(messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(messages))
	}
	for i, expected := range []string{"one\n", "two\n"} {
		if got := fmt.Sprint(messages[i].Values["output"]); got != expected {
			t.Errorf("message %d output = %q, want %q", i, got, expected)
		}
		if got := fmt.Sprint(messages[i].Values["jobId"]); got != stream {
			t.Errorf("message %d jobId = %q, want %q", i, got, stream)
		}
		if got := fmt.Sprint(messages[i].Values["stepId"]); got != "step-1" {
			t.Errorf("message %d stepId = %q, want step-1", i, got)
		}
		if got := fmt.Sprint(messages[i].Values["lineNumber"]); got != strconv.Itoa(i+1) {
			t.Errorf("message %d lineNumber = %q, want %d", i, got, i+1)
		}
	}

	req = httptest.NewRequest(http.MethodPost, "/logs/"+stream+"/setup-consumer-groups", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("setup status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	for _, group := range []string{"CLI", "UI"} {
		read, err := redisQueue.ReadGroup(ctx, stream, group, "test-consumer", 10, 1)
		if err != nil {
			t.Fatalf("group %s was not created: %v", group, err)
		}
		if len(read) != 2 {
			t.Errorf("group %s read %d entries, want 2", group, len(read))
		}
	}
}
