package webhook

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// commentServer fakes the two GitHub endpoints a comment command needs.
type commentServer struct {
	mu               sync.Mutex
	comments         []string
	reactions        []string
	reactionPaths    []string
	permission       string
	permissionStatus int
}

func newCommentServer(t *testing.T) (*commentServer, *httptest.Server) {
	t.Helper()
	fake := &commentServer{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/files"):
			_, _ = io.WriteString(w, `[{"filename":"main.tf"}]`)
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/pulls/"):
			_, _ = io.WriteString(w, `{"head":{"ref":"feature","sha":"sha-feature"},"base":{"ref":"main"}}`)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/permission"):
			if fake.permissionStatus != 0 {
				w.WriteHeader(fake.permissionStatus)
				return
			}
			permission := fake.permission
			if permission == "" {
				permission = "write"
			}
			_, _ = io.WriteString(w, `{"permission":"`+permission+`"}`)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/reactions"):
			body, _ := io.ReadAll(r.Body)
			fake.mu.Lock()
			fake.reactions = append(fake.reactions, string(body))
			fake.reactionPaths = append(fake.reactionPaths, r.URL.Path)
			fake.mu.Unlock()
			_, _ = io.WriteString(w, `{"id":456}`)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/comments"):
			body, _ := io.ReadAll(r.Body)
			fake.mu.Lock()
			fake.comments = append(fake.comments, string(body))
			fake.mu.Unlock()
			_, _ = io.WriteString(w, `{"id":123}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return fake, server
}

func prTrigger(enabled, apply bool) store.WebhookEvent {
	return store.WebhookEvent{
		ID: "36363636-3636-4636-8636-363636363636", WebhookID: testHookID,
		Branch: "feature", Path: ".*", PathType: "REGEX", Event: "PULL_REQUEST",
		TemplateID: testTplID, Priority: 1,
		PrWorkflowEnabled: enabled, PrApplyEnabled: apply,
	}
}

const githubCommentBody = `{"action":"created",` +
	`"issue":{"number":5,"pull_request":{"url":"https://api.github.com/repos/acme/infra/pulls/5"}},` +
	`"comment":{"id":987654321,"body":"terrakube plan","user":{"login":"alice"}},` +
	`"repository":{"clone_url":"https://github.com/acme/infra.git","html_url":"https://github.com/acme/infra"},` +
	`"sender":{"login":"alice"}}`

func postGitHubComment(t *testing.T, stub *stubStore, queue *stubQueue, body string) int {
	t.Helper()
	handler := New(Deps{Store: stub, Queue: queue, VCSAllowLocal: true})
	return post(t, handler, body, map[string]string{
		"X-GitHub-Event":      "issue_comment",
		"X-GitHub-Delivery":   "comment-1",
		"X-Hub-Signature-256": githubSignature(testWSID, body),
	})
}

func TestGitHubPlanCommentStartsPRRun(t *testing.T) {
	_, server := newCommentServer(t)
	stub := newStubStore("GITHUB")
	stub.apiURL = server.URL
	stub.events = []store.WebhookEvent{prTrigger(true, true)}
	queue := &stubQueue{}

	if status := postGitHubComment(t, stub, queue, githubCommentBody); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(queue.queued) != 1 || stub.job.TemplateReference == nil || *stub.job.TemplateReference != testTplID {
		t.Fatalf("queued = %v, job = %+v", queue.queued, stub.job)
	}
	if stub.job.AutoApply {
		t.Errorf("plan comment created an auto-apply run")
	}
	if stub.job.OverrideBranch == nil || *stub.job.OverrideBranch != "feature" {
		t.Errorf("branch = %v, want feature", stub.job.OverrideBranch)
	}
	if stub.job.CommitID == nil || *stub.job.CommitID != "sha-feature" {
		t.Errorf("commit = %v, want sha-feature", stub.job.CommitID)
	}
	if stub.prDetails == nil || stub.prDetails.PrNumber == nil || *stub.prDetails.PrNumber != 5 {
		t.Fatalf("pr details = %+v", stub.prDetails)
	}
	if stub.prDetails.CommandCommentID == nil || *stub.prDetails.CommandCommentID != "987654321" {
		t.Errorf("command comment id = %v", stub.prDetails.CommandCommentID)
	}
	if !stub.prDetails.PrApplyEnabled {
		t.Errorf("pr apply enabled = false, want true")
	}
}

// A recognized command comment is reacted to with eyes even when the command
// does not start a run, as upstream's acknowledgeReceipt does before its
// workflow checks.
func TestGitHubPlanCommentAcknowledgesReceipt(t *testing.T) {
	fake, server := newCommentServer(t)
	stub := newStubStore("GITHUB")
	stub.apiURL = server.URL
	stub.events = []store.WebhookEvent{prTrigger(true, false)}
	queue := &stubQueue{}

	body := strings.Replace(githubCommentBody, "terrakube plan", "terrakube apply", 1)
	if status := postGitHubComment(t, stub, queue, body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.reactions) != 1 || !strings.Contains(fake.reactions[0], `"content":"eyes"`) {
		t.Errorf("reactions = %v, want one eyes reaction", fake.reactions)
	}
	if len(fake.reactionPaths) != 1 ||
		fake.reactionPaths[0] != "/repos/acme/infra/issues/comments/987654321/reactions" {
		t.Errorf("reaction paths = %v", fake.reactionPaths)
	}
	if len(queue.queued) != 0 {
		t.Errorf("queued = %v, want no run when apply via PR comment is disabled", queue.queued)
	}
}

func TestGitHubApplyCommentUsesDefaultTemplateAndAutoApplies(t *testing.T) {
	_, server := newCommentServer(t)
	stub := newStubStore("GITHUB")
	stub.apiURL = server.URL
	stub.events = []store.WebhookEvent{prTrigger(true, true)}
	stub.workspace.DefaultTemplate = stringPtr(testTplID)
	queue := &stubQueue{}
	body := strings.Replace(githubCommentBody, "terrakube plan", "terrakube apply", 1)

	if status := postGitHubComment(t, stub, queue, body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(queue.queued) != 1 || !stub.job.AutoApply {
		t.Fatalf("queued = %v, autoApply = %v", queue.queued, stub.job.AutoApply)
	}
	if stub.job.TemplateReference == nil || *stub.job.TemplateReference != testTplID {
		t.Errorf("template = %v, want the default template", stub.job.TemplateReference)
	}
	if stub.prDetails == nil || stub.prDetails.PrNumber == nil || *stub.prDetails.PrNumber != 5 {
		t.Errorf("pr details = %+v", stub.prDetails)
	}
	if stub.lock == nil || !stub.lock.Locked || stub.lock.LockDescription == nil ||
		*stub.lock.LockDescription != "Locked by PR #5 apply" {
		t.Errorf("lock = %+v", stub.lock)
	}
}

func TestGitHubApplyCommentWhenDisabledPostsNotice(t *testing.T) {
	fake, server := newCommentServer(t)
	stub := newStubStore("GITHUB")
	stub.apiURL = server.URL
	stub.events = []store.WebhookEvent{prTrigger(true, false)}
	queue := &stubQueue{}
	body := strings.Replace(githubCommentBody, "terrakube plan", "terrakube apply", 1)

	if status := postGitHubComment(t, stub, queue, body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(queue.queued) != 0 {
		t.Errorf("queued = %v, want no run", queue.queued)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.comments) != 1 || !strings.Contains(fake.comments[0], "not enabled") {
		t.Errorf("comments = %v, want one disabled notice", fake.comments)
	}
}

func TestGitHubNonCommandCommentIsIgnored(t *testing.T) {
	stub := newStubStore("GITHUB")
	stub.events = []store.WebhookEvent{prTrigger(true, true)}
	queue := &stubQueue{}
	body := strings.Replace(githubCommentBody, "terrakube plan", "looks good to me", 1)

	if status := postGitHubComment(t, stub, queue, body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(queue.queued) != 0 || stub.prDetails != nil {
		t.Errorf("queued = %v, pr details = %+v", queue.queued, stub.prDetails)
	}
}

func TestGitHubCommentWithoutPRWorkflowIsIgnored(t *testing.T) {
	_, server := newCommentServer(t)
	stub := newStubStore("GITHUB")
	stub.apiURL = server.URL
	stub.events = []store.WebhookEvent{prTrigger(false, false)}
	queue := &stubQueue{}

	if status := postGitHubComment(t, stub, queue, githubCommentBody); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(queue.queued) != 0 {
		t.Errorf("queued = %v, want no run", queue.queued)
	}
}

func TestGitLabNoteStartsPRRun(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/merge_requests/9/diffs"):
			_, _ = io.WriteString(w, `[{"old_path":"main.tf","new_path":"main.tf"}]`)
		case strings.HasSuffix(r.URL.Path, "/merge_requests/9"):
			_, _ = io.WriteString(w, `{"source_branch":"feature","target_branch":"main","sha":"sha9"}`)
		case strings.Contains(r.URL.Path, "/projects/"):
			_, _ = io.WriteString(w, `{"id":123}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	stub := newStubStore("GITLAB")
	stub.apiURL = server.URL + "/api/v4"
	stub.events = []store.WebhookEvent{prTrigger(true, false)}
	queue := &stubQueue{}
	body := `{"object_kind":"note","user":{"username":"alice"},` +
		`"project":{"git_http_url":"https://gitlab.com/acme/infra.git"},` +
		`"object_attributes":{"id":42,"note":"terrakube plan","noteable_type":"MergeRequest"},` +
		`"merge_request":{"iid":9,"source_branch":"feature","target_branch":"main","last_commit":{"id":"sha9"}}}`
	secret := base64.StdEncoding.EncodeToString([]byte(testWSID))

	handler := New(Deps{Store: stub, Queue: queue})
	status := post(t, handler, body, map[string]string{"X-Gitlab-Token": secret})
	if status != http.StatusOK || len(queue.queued) != 1 {
		t.Fatalf("status = %d, queued = %v", status, queue.queued)
	}
	if stub.job.OverrideBranch == nil || *stub.job.OverrideBranch != "feature" {
		t.Errorf("branch = %v, want feature", stub.job.OverrideBranch)
	}
	if stub.job.CommitID == nil || *stub.job.CommitID != "sha9" {
		t.Errorf("commit = %v, want sha9", stub.job.CommitID)
	}
	if stub.prDetails == nil || stub.prDetails.PrNumber == nil || *stub.prDetails.PrNumber != 9 {
		t.Fatalf("pr details = %+v", stub.prDetails)
	}
	if stub.prDetails.CommandCommentID == nil || *stub.prDetails.CommandCommentID != "42" {
		t.Errorf("command comment id = %v", stub.prDetails.CommandCommentID)
	}
}

func TestTerrakubeCommandParsing(t *testing.T) {
	for body, want := range map[string]string{
		"terrakube plan":              "plan",
		"Terrakube Plan":              "plan",
		"terrakube plan -target=foo":  "plan",
		"terrakube apply":             "apply",
		"terrakube apply -auto":       "apply",
		"  terrakube apply  ":         "apply",
		"terrakube":                   "",
		"terrakube planxyz":           "",
		"please terrakube plan later": "",
	} {
		if got := terrakubeCommand(body); got != want {
			t.Errorf("terrakubeCommand(%q) = %q, want %q", body, got, want)
		}
	}
}

func TestPullRequestPathFilterReadsFilesFromTheAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/merge_requests/9/diffs"):
			_, _ = io.WriteString(w, `[{"old_path":"modules/vpc/main.tf","new_path":"modules/vpc/main.tf"}]`)
		case strings.HasSuffix(r.URL.Path, "/merge_requests/9"):
			_, _ = io.WriteString(w, `{"source_branch":"feature","target_branch":"main","sha":"sha9"}`)
		case strings.Contains(r.URL.Path, "/projects/"):
			_, _ = io.WriteString(w, `{"id":123}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	stub := newStubStore("GITLAB")
	stub.apiURL = server.URL + "/api/v4"
	trigger := prTrigger(true, false)
	trigger.Path = "modules/**"
	trigger.PathType = "PATTERN"
	stub.events = []store.WebhookEvent{trigger}
	queue := &stubQueue{}
	body := `{"object_kind":"note","user":{"username":"alice"},` +
		`"project":{"git_http_url":"https://gitlab.com/acme/infra.git"},` +
		`"object_attributes":{"id":42,"note":"terrakube plan","noteable_type":"MergeRequest"},` +
		`"merge_request":{"iid":9,"source_branch":"feature","target_branch":"main","last_commit":{"id":"sha9"}}}`

	status := post(t, New(Deps{Store: stub, Queue: queue, VCSAllowLocal: true}), body, map[string]string{
		"X-Gitlab-Token": base64.StdEncoding.EncodeToString([]byte(testWSID)),
	})
	if status != http.StatusOK || len(queue.queued) != 1 {
		t.Fatalf("status = %d, queued = %v", status, queue.queued)
	}

	// A file outside the pattern still matches the branch, so nothing runs.
	stub = newStubStore("GITLAB")
	stub.apiURL = server.URL + "/api/v4"
	trigger.Path = "other/**"
	stub.events = []store.WebhookEvent{trigger}
	queue = &stubQueue{}
	if status := post(t, New(Deps{Store: stub, Queue: queue, VCSAllowLocal: true}), body, map[string]string{
		"X-Gitlab-Token": base64.StdEncoding.EncodeToString([]byte(testWSID)),
	}); status != http.StatusOK || len(queue.queued) != 0 {
		t.Fatalf("unmatched status = %d, queued = %v", status, queue.queued)
	}
}

func TestGitHubApplyCommentByAReaderIsRefused(t *testing.T) {
	fake, server := newCommentServer(t)
	fake.permission = "read"
	stub := newStubStore("GITHUB")
	stub.apiURL = server.URL
	stub.events = []store.WebhookEvent{prTrigger(true, true)}
	stub.workspace.DefaultTemplate = stringPtr(testTplID)
	queue := &stubQueue{}
	body := strings.Replace(githubCommentBody, "terrakube plan", "terrakube apply", 1)

	if status := postGitHubComment(t, stub, queue, body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(queue.queued) != 0 || stub.lock != nil {
		t.Errorf("queued = %v, lock = %+v, want no run and no lock", queue.queued, stub.lock)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.comments) != 1 || !strings.Contains(fake.comments[0], "cannot apply from a comment") ||
		!strings.Contains(fake.comments[0], "`alice`") {
		t.Errorf("comments = %v, want a refusal notice naming alice", fake.comments)
	}
}

func TestGitHubApplyCommentIsRefusedWhenThePermissionCannotBeRead(t *testing.T) {
	fake, server := newCommentServer(t)
	fake.permissionStatus = http.StatusInternalServerError
	stub := newStubStore("GITHUB")
	stub.apiURL = server.URL
	stub.events = []store.WebhookEvent{prTrigger(true, true)}
	stub.workspace.DefaultTemplate = stringPtr(testTplID)
	queue := &stubQueue{}
	body := strings.Replace(githubCommentBody, "terrakube plan", "terrakube apply", 1)

	if status := postGitHubComment(t, stub, queue, body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if len(queue.queued) != 0 || stub.lock != nil {
		t.Errorf("queued = %v, lock = %+v, want no run and no lock", queue.queued, stub.lock)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.comments) != 1 || !strings.Contains(fake.comments[0], "Could not check") {
		t.Errorf("comments = %v, want a cannot-check notice", fake.comments)
	}
}
