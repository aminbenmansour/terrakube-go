package tfoutput

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

func streamFixture() (http.Handler, *Handler, store.Job, *logBackend) {
	backend := &logBackend{objects: map[string][]byte{}}
	layout := tfstate.NewLayout("local")
	job := store.Job{ID: 7, OrganizationID: "org-1", WorkspaceID: "ws-1", Status: "running"}
	planStep := store.Step{ID: "step-plan", JobID: 7, StepNumber: planStepNumber, Status: stringPtr("completed")}
	applyStep := store.Step{ID: "step-apply", JobID: 7, StepNumber: applyStepNumber, Status: stringPtr("completed")}
	backend.objects[layout.PlanJSON("org-1", "ws-1", "7", "step-plan")] = []byte(samplePlanJSON)
	backend.objects[layout.Output("org-1", 7, "step-apply")] = []byte(
		"aws_instance.web: Creating...\n" +
			"aws_instance.web: Creation complete after 2s [id=i-1]\n" +
			"aws_db.db: Modifying... [id=db-1]\n" +
			"aws_db.db: Modifications complete after 1s [id=db-1]\n" +
			"module.m.terraform_data.x: Creating...\n" +
			"module.m.terraform_data.x: Creation complete after 0s\n")
	q := &stubQuerier{job: job, steps: []store.Step{planStep, applyStep}}
	deps := Deps{Store: q, Storage: backend, Layout: layout, AuthToken: "dev-token"}
	return NewContext(deps), &Handler{deps: deps}, job, backend
}

func TestLiveEventsPushPlanThenApplyOnce(t *testing.T) {
	_, h, job, _ := streamFixture()

	emitted := map[string]bool{}
	events := h.liveEvents(context.Background(), job, emitted)
	if len(events) != 2 {
		t.Fatalf("events = %+v, want plan then apply", events)
	}
	if events[0].Phase != "plan" || len(events[0].Changes) != 1 {
		t.Fatalf("plan event = %+v", events[0])
	}
	if events[1].Phase != "apply" {
		t.Fatalf("apply event = %+v", events[1])
	}
	if again := h.liveEvents(context.Background(), job, emitted); again != nil {
		t.Fatalf("second pass = %+v, want none", again)
	}
}

func TestStreamRequiresTheContextToken(t *testing.T) {
	handler, _, _, _ := streamFixture()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/7/stream", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestStreamOpensAnEventStream(t *testing.T) {
	handler, _, _, _ := streamFixture()

	ctx, cancel := context.WithCancel(context.Background())
	request := httptest.NewRequest(http.MethodGet, "/7/stream", nil).WithContext(ctx)
	request.Header.Set("Authorization", "Bearer dev-token")
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		handler.ServeHTTP(rec, request)
		close(done)
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("stream did not stop when the client disconnected")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if contentType := rec.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/event-stream") {
		t.Fatalf("content type = %q", contentType)
	}
}
