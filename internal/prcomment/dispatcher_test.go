package prcomment

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

type fakeBackend struct{ objects map[string][]byte }

func (b *fakeBackend) Put(_ context.Context, key string, r io.Reader, _ int64, _ string) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	b.objects[key] = data
	return nil
}

func (b *fakeBackend) Get(_ context.Context, key string) (io.ReadCloser, error) {
	data, ok := b.objects[key]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (b *fakeBackend) Delete(_ context.Context, key string) error { delete(b.objects, key); return nil }
func (b *fakeBackend) Stat(_ context.Context, key string) (storage.Object, error) {
	data, ok := b.objects[key]
	if !ok {
		return storage.Object{}, storage.ErrNotFound
	}
	return storage.Object{Key: key, Size: int64(len(data))}, nil
}
func (b *fakeBackend) Health(context.Context) error { return nil }

var _ storage.Backend = (*fakeBackend)(nil)

type commentAPI struct {
	mu       sync.Mutex
	posted   []string
	updated  []string
	postPath []string
	reaction []reactionPost
}

type reactionPost struct {
	path string
	body string
}

func newCommentAPI(t *testing.T) (*commentAPI, *httptest.Server) {
	t.Helper()
	api := &commentAPI{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		api.mu.Lock()
		defer api.mu.Unlock()
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/reactions"):
			api.reaction = append(api.reaction, reactionPost{path: r.URL.Path, body: string(body)})
			_, _ = io.WriteString(w, `{}`)
		case r.Method == http.MethodPost:
			api.posted = append(api.posted, string(body))
			api.postPath = append(api.postPath, r.URL.Path)
			_, _ = io.WriteString(w, `{"id":123}`)
		case r.Method == http.MethodPatch:
			api.updated = append(api.updated, string(body))
			_, _ = io.WriteString(w, `{}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return api, server
}

type stubStore struct {
	store.Querier
	job           store.Job
	workspace     store.Workspace
	vcsRow        store.Vc
	steps         []store.Step
	evals         []store.ListPolicyEvaluationsByJobRow
	reusable      *string
	claimed       bool
	org           store.Organization
	statusClaimed bool
	recordID      *string
	recordErr     *string
	lock          *store.SetWorkspaceLockParams
}

func (s *stubStore) ClaimJobPRComment(context.Context) (store.Job, error) {
	if s.claimed {
		return store.Job{}, pgx.ErrNoRows
	}
	s.claimed = true
	return s.job, nil
}

func (s *stubStore) ClaimJobCommitStatus(context.Context) (store.Job, error) {
	if s.statusClaimed {
		return store.Job{}, pgx.ErrNoRows
	}
	s.statusClaimed = true
	return s.job, nil
}

func (s *stubStore) GetOrganization(context.Context, string) (store.Organization, error) {
	return s.org, nil
}

func (s *stubStore) GetWorkspace(context.Context, string) (store.Workspace, error) {
	return s.workspace, nil
}

func (s *stubStore) GetVCS(context.Context, string) (store.Vc, error) { return s.vcsRow, nil }

func (s *stubStore) ListStepsByJob(context.Context, int64) ([]store.Step, error) {
	return s.steps, nil
}

func (s *stubStore) ListPolicyEvaluationsByJob(context.Context, int64) ([]store.ListPolicyEvaluationsByJobRow, error) {
	return s.evals, nil
}

func (s *stubStore) FindReusablePlanPRComment(context.Context, store.FindReusablePlanPRCommentParams) (*string, error) {
	if s.reusable == nil {
		return nil, pgx.ErrNoRows
	}
	return s.reusable, nil
}

func (s *stubStore) RecordJobPRComment(_ context.Context, arg store.RecordJobPRCommentParams) error {
	s.recordID = arg.PrCommentID
	s.recordErr = arg.PrCommentError
	return nil
}

func (s *stubStore) SetWorkspaceLock(_ context.Context, arg store.SetWorkspaceLockParams) (store.Workspace, error) {
	s.lock = &arg
	return store.Workspace{ID: arg.ID, Locked: arg.Locked}, nil
}

func commentFixture(t *testing.T, status string, autoApply bool) (*stubStore, *fakeBackend, tfstate.Layout, *commentAPI) {
	t.Helper()
	api, server := newCommentAPI(t)
	layout := tfstate.NewLayout("local")
	backend := &fakeBackend{objects: map[string][]byte{}}
	prNumber := int32(5)
	wsID := "ws-1"
	vcsID := "vcs-1"
	source := "https://github.com/acme/infra.git"
	token := "token"
	workspace := store.Workspace{
		ID: wsID, Name: "infra", OrganizationID: "org-1",
		VcsID: &vcsID, Source: &source,
	}
	if autoApply {
		lock := "Locked by PR #5 apply"
		workspace.Locked = true
		workspace.LockDescription = &lock
	}
	stub := &stubStore{
		job: store.Job{
			ID: 7, OrganizationID: "org-1", WorkspaceID: wsID,
			Status: status, PrNumber: &prNumber, AutoApply: autoApply, PrApplyEnabled: true,
		},
		workspace: workspace,
		vcsRow:    store.Vc{ID: vcsID, VcsType: "GITHUB", ApiUrl: &server.URL, AccessToken: &token},
		steps: []store.Step{{
			ID: "step-1", JobID: 7, StepNumber: 100,
		}},
	}
	return stub, backend, layout, api
}

func runTick(t *testing.T, stub *stubStore, backend *fakeBackend, layout tfstate.Layout) {
	t.Helper()
	dispatcher := New(stub, backend, layout, "https://terrakube.example.com", true, nil)
	dispatcher.Tick(context.Background())
}

func TestPublishPlanComment(t *testing.T) {
	stub, backend, layout, api := commentFixture(t, "completed", false)
	backend.objects[layout.Output("org-1", 7, "step-1")] = []byte(
		"some plan text\nPlan: 1 to import, 2 to add, 0 to change, 3 to destroy.\n")

	runTick(t, stub, backend, layout)

	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.posted) != 1 || len(api.postPath) != 1 || api.postPath[0] != "/repos/acme/infra/issues/5/comments" {
		t.Fatalf("posted = %v at %v", api.posted, api.postPath)
	}
	if !strings.Contains(api.posted[0], "Plan: 1 to import, 2 to add, 0 to change, 3 to destroy.") {
		t.Errorf("comment = %s, want the plan summary", api.posted[0])
	}
	if !strings.Contains(api.posted[0], "terrakube apply") {
		t.Errorf("comment = %s, want the apply hint", api.posted[0])
	}
	if stub.recordID == nil || *stub.recordID != "123" || stub.recordErr != nil {
		t.Errorf("recorded id = %v, error = %v", stub.recordID, stub.recordErr)
	}
}

// The command comment gets a checkmark when the run completed and a cross for
// every other terminal status, matching upstream's acknowledgeCompletion.
func TestCompletionReactionForCommandComment(t *testing.T) {
	for _, tc := range []struct {
		status string
		want   string
	}{
		{status: "completed", want: "+1"},
		{status: "failed", want: "-1"},
		{status: "cancelled", want: "-1"},
	} {
		t.Run(tc.status, func(t *testing.T) {
			stub, backend, layout, api := commentFixture(t, tc.status, false)
			commandComment := "55"
			stub.job.CommandCommentID = &commandComment
			backend.objects[layout.Output("org-1", 7, "step-1")] = []byte("some output\n")

			runTick(t, stub, backend, layout)

			api.mu.Lock()
			defer api.mu.Unlock()
			if len(api.reaction) != 1 ||
				api.reaction[0].path != "/repos/acme/infra/issues/comments/55/reactions" {
				t.Fatalf("reactions = %+v", api.reaction)
			}
			if !strings.Contains(api.reaction[0].body, `"content":"`+tc.want+`"`) {
				t.Errorf("reaction body = %s, want %s", api.reaction[0].body, tc.want)
			}
		})
	}
}

func TestNoCompletionReactionWithoutCommandComment(t *testing.T) {
	stub, backend, layout, api := commentFixture(t, "completed", false)
	backend.objects[layout.Output("org-1", 7, "step-1")] = []byte("some output\n")

	runTick(t, stub, backend, layout)

	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.reaction) != 0 {
		t.Errorf("reactions = %+v, want none without a command comment", api.reaction)
	}
}

func TestPublishApplyComment(t *testing.T) {
	stub, backend, layout, api := commentFixture(t, "completed", true)
	backend.objects[layout.Output("org-1", 7, "step-1")] = []byte(
		"Apply complete! Resources: 2 added, 1 changed, 0 destroyed.\n")

	runTick(t, stub, backend, layout)

	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.posted) != 1 {
		t.Fatalf("posted = %v", api.posted)
	}
	if !strings.Contains(api.posted[0], "## Terrakube Apply Output") ||
		!strings.Contains(api.posted[0], "Apply complete! Resources: 2 added, 1 changed, 0 destroyed.") {
		t.Errorf("comment = %s", api.posted[0])
	}
	if stub.recordID == nil || *stub.recordID != "123" {
		t.Errorf("recorded id = %v", stub.recordID)
	}
	if stub.lock == nil || stub.lock.Locked || stub.lock.ID != "ws-1" {
		t.Errorf("lock = %+v, want an unlock", stub.lock)
	}
}

func TestReusablePlanCommentIsUpdated(t *testing.T) {
	stub, backend, layout, api := commentFixture(t, "failed", false)
	reusable := "999"
	stub.reusable = &reusable
	backend.objects[layout.Output("org-1", 7, "step-1")] = []byte("error: boom\n")

	runTick(t, stub, backend, layout)

	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.posted) != 0 || len(api.updated) != 1 {
		t.Fatalf("posted = %v, updated = %v", api.posted, api.updated)
	}
	if stub.recordID == nil || *stub.recordID != "999" {
		t.Errorf("recorded id = %v, want the reused comment", stub.recordID)
	}
}

func TestPostFailureIsRecorded(t *testing.T) {
	stub, backend, layout, _ := commentFixture(t, "completed", false)
	backend.objects[layout.Output("org-1", 7, "step-1")] = []byte("Plan: 0 to add, 0 to change, 0 to destroy.\n")
	dispatcher := New(stub, backend, layout, "", true, nil)
	// A provider that cannot be reached is a recorded failure, not a panic.
	stub.vcsRow.ApiUrl = stringPointer("http://127.0.0.1:1")
	dispatcher.Tick(context.Background())
	if stub.recordErr == nil || *stub.recordErr == "" {
		t.Errorf("recorded error = %v, want the provider failure", stub.recordErr)
	}
	if stub.recordID != nil {
		t.Errorf("recorded id = %v, want none", *stub.recordID)
	}
}

func TestPolicySummary(t *testing.T) {
	stub, backend, layout, _ := commentFixture(t, "completed", false)
	stub.evals = []store.ListPolicyEvaluationsByJobRow{{
		Status: "WAITING_APPROVAL", SoftMandatoryViolations: 2, WarningRules: 1,
	}}
	dispatcher := New(stub, backend, layout, "", true, nil)
	body, err := dispatcher.render(context.Background(), stub.job, stub.workspace)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(body, "FAILED (SOFT-MANDATORY)") || !strings.Contains(body, "| 0 | 2 | 1 |") {
		t.Errorf("body = %s", body)
	}
}

func TestSummaryPatterns(t *testing.T) {
	for input, want := range map[string]string{
		"Plan: 3 to add, 0 to change, 1 to destroy.":                  "Plan: 3 to add, 0 to change, 1 to destroy.",
		"Plan: 1 to import, 2 to add, 0 to change, 0 to destroy.":     "Plan: 1 to import, 2 to add, 0 to change, 0 to destroy.",
		"No changes. Your infrastructure matches the configuration.":  "No changes. Your infrastructure matches the configuration.",
		"Apply complete! Resources: 1 added, 0 changed, 0 destroyed.": "Apply complete! Resources: 1 added, 0 changed, 0 destroyed.",
		"nothing here": "",
	} {
		if got := summary(input); got != want {
			t.Errorf("summary(%q) = %q, want %q", input, got, want)
		}
	}
}

func stringPointer(value string) *string { return &value }

func planChangeFor(address string, actions []string, importing bool) planResourceChange {
	var change planResourceChange
	change.Address = address
	change.Change.Actions = actions
	if importing {
		change.Change.Importing = map[string]any{}
	}
	return change
}

func TestChangesTableRendersActionsAndSkipsNoOps(t *testing.T) {
	table := renderChangesTable([]planResourceChange{
		planChangeFor("a.create", []string{"create"}, false),
		planChangeFor("a.update", []string{"update"}, false),
		planChangeFor("a.delete", []string{"delete"}, false),
		planChangeFor("a.replace", []string{"delete", "create"}, false),
		planChangeFor("a.import", []string{"no-op"}, true),
		planChangeFor(`snowflake_grant.grants["WH|ANALYST"]`, []string{"create"}, false),
		planChangeFor("a.unchanged", []string{"no-op"}, false),
	})
	for _, want := range []string{
		"| 🟢 | `a.create` | create |",
		"| 🔵 | `a.update` | update |",
		"| 🔴 | `a.delete` | delete |",
		"| 🟠 | `a.replace` | replace |",
		"| ⬇️ | `a.import` | import |",
	} {
		if !strings.Contains(table, want) {
			t.Errorf("table missing %q:\n%s", want, table)
		}
	}
	if !strings.Contains(table, `| 🟢 | `+"`"+`snowflake_grant.grants["WH\|ANALYST"]`+"`"+` | create |`) {
		t.Errorf("pipe in an address was not escaped:\n%s", table)
	}
	if strings.Contains(table, `WH|ANALYST`) {
		t.Errorf("address still splits the cell:\n%s", table)
	}
	if strings.Contains(table, "a.unchanged") {
		t.Errorf("no-op resource rendered:\n%s", table)
	}
}

func TestChangesTableIsCapped(t *testing.T) {
	changes := make([]planResourceChange, maxTableRows+5)
	for index := range changes {
		changes[index] = planChangeFor("r.x", []string{"create"}, false)
	}
	table := renderChangesTable(changes)
	if !strings.Contains(table, "_5 more resources - see full output below_") {
		t.Errorf("table not capped:\n%s", table)
	}
}

func TestCommentIncludesChangesTableFromPlanJSON(t *testing.T) {
	stub, backend, layout, api := commentFixture(t, "completed", false)
	backend.objects[layout.Output("org-1", 7, "step-1")] = []byte("Plan: 1 to add, 0 to change, 0 to destroy.\n")
	backend.objects[layout.PlanJSON("org-1", "ws-1", "7", "step-1")] = []byte(
		`{"resource_changes":[{"address":"aws_vpc.main","change":{"actions":["create"]}}]}`)

	runTick(t, stub, backend, layout)

	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.posted) != 1 || !strings.Contains(api.posted[0], "| 🟢 | `aws_vpc.main` | create |") {
		t.Errorf("posted = %v", api.posted)
	}
}
