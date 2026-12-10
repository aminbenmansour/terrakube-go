package webhook

import (
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const (
	mutatingFlow  = "flow:\n  - type: terraformPlan\n    step: 100\n  - type: terraformApply\n    step: 200\n"
	planOnlyFlow  = "flow:\n  - type: terraformPlan\n    step: 100\n  - type: terraformPlanDestroy\n    step: 150\n"
	restrictedMsg = "only allows plan runs on branches other than main"
)

func encodedTCL(flow string) *string {
	encoded := base64.StdEncoding.EncodeToString([]byte(flow))
	return &encoded
}

func restrictedWorkspace() store.Workspace {
	return store.Workspace{
		ID: testWSID, OrganizationID: testOrgID, Name: "infra", Branch: stringPtr("main"),
		RestrictApplyToConfiguredBranch: true,
	}
}

func TestBranchRestrictionRefusal(t *testing.T) {
	cases := []struct {
		name      string
		workspace store.Workspace
		source    runSource
		branch    string
		tcl       *string
		want      string
	}{
		{"unrestricted workspace", store.Workspace{Name: "infra"}, sourcePush, "feature", encodedTCL(mutatingFlow), ""},
		{"plan-only template on another branch", restrictedWorkspace(), sourcePush, "feature", encodedTCL(planOnlyFlow), ""},
		{"plan-only template from a pull request", restrictedWorkspace(), sourcePullRequest, "feature", encodedTCL(planOnlyFlow), ""},
		{"mutating template on the configured branch", restrictedWorkspace(), sourcePush, "refs/heads/main", encodedTCL(mutatingFlow), ""},
		{"mutating template on another branch", restrictedWorkspace(), sourcePush, "feature", encodedTCL(mutatingFlow), restrictedMsg},
		{"mutating template from a pull request", restrictedWorkspace(), sourcePullRequest, "main", encodedTCL(mutatingFlow), "pull request can only run a plan-only template"},
		{"mutating template from a release", restrictedWorkspace(), sourceRelease, "v1.0.0", encodedTCL(mutatingFlow), ""},
		{"unreadable template", restrictedWorkspace(), sourcePullRequest, "main", stringPtr("not base64"), "pull request can only run a plan-only template"},
		{"template without a flow", restrictedWorkspace(), sourcePullRequest, "main", encodedTCL("version: 1\n"), "pull request can only run a plan-only template"},
	}
	for _, tc := range cases {
		got := branchRestrictionRefusal(tc.workspace, tc.source, tc.branch, tc.tcl)
		if tc.want == "" && got != "" {
			t.Errorf("%s: refusal = %q, want none", tc.name, got)
		}
		if tc.want != "" && !strings.Contains(got, tc.want) {
			t.Errorf("%s: refusal = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestPlanOnlyTemplate(t *testing.T) {
	cases := []struct {
		name string
		tcl  *string
		want bool
	}{
		{"plan and plan-destroy", encodedTCL(planOnlyFlow), true},
		{"apply", encodedTCL(mutatingFlow), false},
		{"no template", nil, false},
		{"empty", stringPtr(""), false},
		{"unreadable", stringPtr("nope"), false},
		{"no steps", encodedTCL("flow: []\n"), false},
	}
	for _, tc := range cases {
		if got := planOnlyTemplate(tc.tcl); got != tc.want {
			t.Errorf("%s: planOnlyTemplate() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestBranchRestrictionRefusesAWebhookPush(t *testing.T) {
	cases := []struct {
		name    string
		branch  string
		flow    string
		wantRun bool
	}{
		{"another branch with a mutating template", "feature", mutatingFlow, false},
		{"another branch with a plan-only template", "feature", planOnlyFlow, true},
		{"the configured branch with a mutating template", "main", mutatingFlow, true},
	}
	for _, tc := range cases {
		stub := newStubStore("GITHUB")
		stub.workspace = restrictedWorkspace()
		vcsID := testVCSSID
		stub.workspace.VcsID = &vcsID
		stub.workspace.Source = &stub.source
		stub.template.Tcl = encodedTCL(tc.flow)
		stub.events[0].Branch = tc.branch
		queue := &stubQueue{}
		handler := New(Deps{Store: stub, Queue: queue})
		body := strings.Replace(testPushBody, "refs/heads/main", "refs/heads/"+tc.branch, 1)

		status := post(t, handler, body, map[string]string{
			"X-GitHub-Event":      "push",
			"X-GitHub-Delivery":   "delivery-" + tc.name,
			"X-Hub-Signature-256": githubSignature(testWSID, body),
		})
		if status != http.StatusOK {
			t.Fatalf("%s: status = %d", tc.name, status)
		}
		if started := stub.job.Via != ""; started != tc.wantRun {
			t.Errorf("%s: started run = %v, want %v", tc.name, started, tc.wantRun)
		}
		if tc.wantRun && len(queue.queued) != 1 {
			t.Errorf("%s: queued = %v, want one job", tc.name, queue.queued)
		}
		if !tc.wantRun && len(queue.queued) != 0 {
			t.Errorf("%s: queued = %v, want no job", tc.name, queue.queued)
		}
	}
}

func TestBranchRestrictionRefusesAPullRequestWithAMutatingTemplate(t *testing.T) {
	stub := newStubStore("GITHUB")
	stub.workspace = restrictedWorkspace()
	vcsID := testVCSSID
	stub.workspace.VcsID = &vcsID
	stub.workspace.Source = &stub.source
	stub.template.Tcl = encodedTCL(mutatingFlow)
	stub.events[0] = store.WebhookEvent{
		ID: "37373737-3737-4737-8737-373737373737", WebhookID: testHookID,
		Branch: "feature", Event: "PULL_REQUEST", TemplateID: testTplID, Priority: 1,
	}
	queue := &stubQueue{}
	handler := New(Deps{Store: stub, Queue: queue})

	status := post(t, handler, testPullRequestBody, map[string]string{
		"X-GitHub-Event":      "pull_request",
		"X-GitHub-Delivery":   "delivery-restricted-pr",
		"X-Hub-Signature-256": githubSignature(testWSID, testPullRequestBody),
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if stub.job.Via != "" || len(queue.queued) != 0 {
		t.Errorf("started a run for a mutating pull request (job %+v, queued %v)", stub.job, queue.queued)
	}
}

func TestBranchRestrictionRefusesAnApplyCommentBeforeLocking(t *testing.T) {
	fake, server := newCommentServer(t)
	stub := newStubStore("GITHUB")
	stub.workspace = restrictedWorkspace()
	vcsID := testVCSSID
	stub.workspace.VcsID = &vcsID
	stub.workspace.Source = &stub.source
	stub.apiURL = server.URL
	stub.events = []store.WebhookEvent{prTrigger(true, true)}
	stub.workspace.DefaultTemplate = stringPtr(testTplID)
	stub.template.Tcl = encodedTCL(mutatingFlow)
	queue := &stubQueue{}
	body := strings.Replace(githubCommentBody, "terrakube plan", "terrakube apply", 1)

	if status := postGitHubComment(t, stub, queue, body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if stub.job.Via != "" || len(queue.queued) != 0 {
		t.Errorf("started a run for a refused apply (job %+v, queued %v)", stub.job, queue.queued)
	}
	if stub.lock != nil {
		t.Errorf("workspace was locked before the refusal: %+v", stub.lock)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.comments) != 1 || !strings.Contains(fake.comments[0], "restricts apply and destroy") {
		t.Errorf("comments = %v, want one branch restriction notice", fake.comments)
	}
}
