package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const (
	unknownAttrOrgID     = "11111111-1111-4111-8111-111111111111"
	unknownAttrProjectID = "22222222-2222-4222-8222-222222222222"
	unknownAttrTagID     = "33333333-3333-4333-8333-333333333333"
	unknownAttrWSID      = "44444444-4444-4444-8444-444444444444"
	unknownAttrBindingID = "55555555-5555-4555-8555-555555555555"
	unknownAttrVarID     = "66666666-6666-4666-8666-666666666666"
	unknownAttrSchedID   = "77777777-7777-4777-8777-777777777777"
	unknownAttrTeamID    = "88888888-8888-4888-8888-888888888888"
	unknownAttrCollID    = "99999999-9999-4999-8999-999999999999"
	unknownAttrItemID    = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	unknownAttrTriggerID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	unknownAttrSSHID     = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	unknownAttrVCSID     = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	unknownAttrWebhookID = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	unknownAttrEventID   = "ffffffff-ffff-4fff-8fff-ffffffffffff"
)

const unknownAttrActionID = "terrakube.test"

type unknownAttrStub struct {
	store.Querier
	org        store.Organization
	project    store.Project
	tag        store.Tag
	ws         store.Workspace
	binding    store.Workspacetag
	variable   store.Variable
	globalvar  store.Globalvar
	schedule   store.Schedule
	team       store.Team
	action     store.Action
	collection store.Collection
	item       store.Item
	trigger    store.WorkspaceRunTrigger
	sshKey     store.Ssh
	vcs        store.Vc
	webhook    store.Webhook
	event      store.WebhookEvent
	job        store.Job
	writes     []string
}

func (s *unknownAttrStub) GetOrganization(context.Context, string) (store.Organization, error) {
	return s.org, nil
}

func (s *unknownAttrStub) CreateOrganization(context.Context, store.CreateOrganizationParams) (store.Organization, error) {
	s.writes = append(s.writes, "createOrganization")
	return s.org, nil
}

func (s *unknownAttrStub) UpdateOrganization(context.Context, store.UpdateOrganizationParams) (store.Organization, error) {
	s.writes = append(s.writes, "updateOrganization")
	return s.org, nil
}

func (s *unknownAttrStub) GetProject(context.Context, string) (store.Project, error) {
	return s.project, nil
}

func (s *unknownAttrStub) CreateProject(context.Context, store.CreateProjectParams) (store.Project, error) {
	s.writes = append(s.writes, "createProject")
	return s.project, nil
}

func (s *unknownAttrStub) UpdateProject(context.Context, store.UpdateProjectParams) (store.Project, error) {
	s.writes = append(s.writes, "updateProject")
	return s.project, nil
}

func (s *unknownAttrStub) GetTag(context.Context, string) (store.Tag, error) {
	return s.tag, nil
}

func (s *unknownAttrStub) CreateTag(context.Context, store.CreateTagParams) (store.Tag, error) {
	s.writes = append(s.writes, "createTag")
	return s.tag, nil
}

func (s *unknownAttrStub) UpdateTag(context.Context, store.UpdateTagParams) (store.Tag, error) {
	s.writes = append(s.writes, "updateTag")
	return s.tag, nil
}

func (s *unknownAttrStub) GetWorkspace(context.Context, string) (store.Workspace, error) {
	return s.ws, nil
}

func (s *unknownAttrStub) GetWorkspaceTag(context.Context, string) (store.Workspacetag, error) {
	return s.binding, nil
}

func (s *unknownAttrStub) CreateWorkspaceTag(context.Context, store.CreateWorkspaceTagParams) (store.Workspacetag, error) {
	s.writes = append(s.writes, "createWorkspaceTag")
	return s.binding, nil
}

func (s *unknownAttrStub) UpdateWorkspaceTagValue(context.Context, store.UpdateWorkspaceTagValueParams) (store.Workspacetag, error) {
	s.writes = append(s.writes, "updateWorkspaceTagValue")
	return s.binding, nil
}

func (s *unknownAttrStub) GetVariable(context.Context, string) (store.Variable, error) {
	return s.variable, nil
}

func (s *unknownAttrStub) GetGlobalVariable(context.Context, string) (store.Globalvar, error) {
	return s.globalvar, nil
}

func (s *unknownAttrStub) GetSchedule(context.Context, string) (store.Schedule, error) {
	return s.schedule, nil
}

func (s *unknownAttrStub) GetTeam(context.Context, string) (store.Team, error) {
	return s.team, nil
}

func (s *unknownAttrStub) GetAction(context.Context, string) (store.Action, error) {
	return s.action, nil
}

func (s *unknownAttrStub) GetCollection(context.Context, string) (store.Collection, error) {
	return s.collection, nil
}

func (s *unknownAttrStub) GetItem(context.Context, string) (store.Item, error) {
	return s.item, nil
}

func (s *unknownAttrStub) GetRunTrigger(context.Context, string) (store.WorkspaceRunTrigger, error) {
	return s.trigger, nil
}

func (s *unknownAttrStub) GetSSHKey(context.Context, string) (store.Ssh, error) {
	return s.sshKey, nil
}

func (s *unknownAttrStub) GetVCS(context.Context, string) (store.Vc, error) {
	return s.vcs, nil
}

func (s *unknownAttrStub) GetWebhook(context.Context, string) (store.Webhook, error) {
	return s.webhook, nil
}

func (s *unknownAttrStub) GetWebhookEvent(context.Context, string) (store.WebhookEvent, error) {
	return s.event, nil
}

func (s *unknownAttrStub) GetJob(context.Context, int64) (store.Job, error) {
	return s.job, nil
}

func TestUnknownAttributesAreRejected(t *testing.T) {
	base := func() *unknownAttrStub {
		return &unknownAttrStub{
			org:        store.Organization{ID: unknownAttrOrgID, Name: "acme", ExecutionMode: "remote"},
			project:    store.Project{ID: unknownAttrProjectID, Name: "infra", OrganizationID: unknownAttrOrgID},
			tag:        store.Tag{ID: unknownAttrTagID, Name: strPtr("env"), OrganizationID: unknownAttrOrgID},
			ws:         store.Workspace{ID: unknownAttrWSID, Name: "prod", OrganizationID: unknownAttrOrgID},
			binding:    store.Workspacetag{ID: unknownAttrBindingID, TagID: unknownAttrTagID, WorkspaceID: unknownAttrWSID},
			variable:   store.Variable{ID: unknownAttrVarID, VariableKey: "k", WorkspaceID: unknownAttrWSID},
			globalvar:  store.Globalvar{ID: unknownAttrVarID, VariableKey: "k", OrganizationID: unknownAttrOrgID},
			schedule:   store.Schedule{ID: unknownAttrSchedID, WorkspaceID: unknownAttrWSID},
			team:       store.Team{ID: unknownAttrTeamID, Name: "devs", OrganizationID: unknownAttrOrgID},
			action:     store.Action{ID: unknownAttrActionID, Name: "test"},
			collection: store.Collection{ID: unknownAttrCollID, Name: "vars", OrganizationID: unknownAttrOrgID},
			item:       store.Item{ID: unknownAttrItemID, ItemKey: "k", ItemValue: "v", ItemCategory: "TERRAFORM", CollectionID: unknownAttrCollID},
			trigger: store.WorkspaceRunTrigger{
				ID:                     unknownAttrTriggerID,
				SourceWorkspaceID:      unknownAttrWSID,
				DestinationWorkspaceID: unknownAttrWSID,
				OrganizationID:         unknownAttrOrgID,
			},
			sshKey:  store.Ssh{ID: unknownAttrSSHID, Name: strPtr("deploy"), OrganizationID: unknownAttrOrgID},
			vcs:     store.Vc{ID: unknownAttrVCSID, Name: "gh", OrganizationID: unknownAttrOrgID},
			webhook: store.Webhook{ID: unknownAttrWebhookID, WorkspaceID: unknownAttrWSID},
			event:   store.WebhookEvent{ID: unknownAttrEventID, WebhookID: unknownAttrWebhookID},
			job:     store.Job{ID: 10, OrganizationID: unknownAttrOrgID},
		}
	}

	for _, tc := range []struct {
		name, method, path, body, resourceType string
	}{
		{
			name: "organization create", method: http.MethodPost, path: "/organization",
			resourceType: "organization",
			body:         `{"data":{"type":"organization","attributes":{"name":"acme","bogus":true}}}`,
		},
		{
			name: "organization patch", method: http.MethodPatch, path: "/organization/" + unknownAttrOrgID,
			resourceType: "organization",
			body:         `{"data":{"type":"organization","id":"` + unknownAttrOrgID + `","attributes":{"description":"x","bogus":true}}}`,
		},
		{
			name: "project create", method: http.MethodPost, path: "/organization/" + unknownAttrOrgID + "/project",
			resourceType: "project",
			body:         `{"data":{"type":"project","attributes":{"name":"infra","bogus":true}}}`,
		},
		{
			name: "project patch", method: http.MethodPatch, path: "/organization/" + unknownAttrOrgID + "/project/" + unknownAttrProjectID,
			resourceType: "project",
			body:         `{"data":{"type":"project","id":"` + unknownAttrProjectID + `","attributes":{"description":"x","bogus":true}}}`,
		},
		{
			name: "tag create", method: http.MethodPost, path: "/organization/" + unknownAttrOrgID + "/tag",
			resourceType: "tag",
			body:         `{"data":{"type":"tag","attributes":{"name":"env","bogus":true}}}`,
		},
		{
			name: "tag patch", method: http.MethodPatch, path: "/organization/" + unknownAttrOrgID + "/tag/" + unknownAttrTagID,
			resourceType: "tag",
			body:         `{"data":{"type":"tag","id":"` + unknownAttrTagID + `","attributes":{"name":"env","bogus":true}}}`,
		},
		{
			name: "workspace tag create", method: http.MethodPost,
			path:         "/organization/" + unknownAttrOrgID + "/workspace/" + unknownAttrWSID + "/workspaceTag",
			resourceType: "workspacetag",
			body:         `{"data":{"type":"workspacetag","attributes":{"value":"prod","bogus":true}}}`,
		},
		{
			name: "workspace tag patch", method: http.MethodPatch,
			path:         "/organization/" + unknownAttrOrgID + "/workspace/" + unknownAttrWSID + "/workspaceTag/" + unknownAttrBindingID,
			resourceType: "workspacetag",
			body:         `{"data":{"type":"workspacetag","id":"` + unknownAttrBindingID + `","attributes":{"value":"prod","bogus":true}}}`,
		},
		{
			name: "variable create", method: http.MethodPost,
			path:         "/organization/" + unknownAttrOrgID + "/workspace/" + unknownAttrWSID + "/variable",
			resourceType: "variable",
			body:         `{"data":{"type":"variable","attributes":{"key":"k","bogus":true}}}`,
		},
		{
			name: "variable patch", method: http.MethodPatch, path: "/variable/" + unknownAttrVarID,
			resourceType: "variable",
			body:         `{"data":{"type":"variable","id":"` + unknownAttrVarID + `","attributes":{"key":"k","bogus":true}}}`,
		},
		{
			name: "globalvar create", method: http.MethodPost, path: "/organization/" + unknownAttrOrgID + "/globalvar",
			resourceType: "globalvar",
			body:         `{"data":{"type":"globalvar","attributes":{"key":"k","bogus":true}}}`,
		},
		{
			name: "globalvar patch", method: http.MethodPatch,
			path:         "/organization/" + unknownAttrOrgID + "/globalvar/" + unknownAttrVarID,
			resourceType: "globalvar",
			body:         `{"data":{"type":"globalvar","id":"` + unknownAttrVarID + `","attributes":{"key":"k","bogus":true}}}`,
		},
		{
			name: "schedule create", method: http.MethodPost,
			path:         "/organization/" + unknownAttrOrgID + "/workspace/" + unknownAttrWSID + "/schedule",
			resourceType: "schedule",
			body:         `{"data":{"type":"schedule","attributes":{"cron":"0 * * * * ?","bogus":true}}}`,
		},
		{
			name: "schedule patch", method: http.MethodPatch,
			path:         "/organization/" + unknownAttrOrgID + "/workspace/" + unknownAttrWSID + "/schedule/" + unknownAttrSchedID,
			resourceType: "schedule",
			body:         `{"data":{"type":"schedule","id":"` + unknownAttrSchedID + `","attributes":{"enabled":false,"bogus":true}}}`,
		},
		{
			name: "team create", method: http.MethodPost, path: "/organization/" + unknownAttrOrgID + "/team",
			resourceType: "team",
			body:         `{"data":{"type":"team","attributes":{"name":"devs","bogus":true}}}`,
		},
		{
			name: "team patch", method: http.MethodPatch,
			path:         "/organization/" + unknownAttrOrgID + "/team/" + unknownAttrTeamID,
			resourceType: "team",
			body:         `{"data":{"type":"team","id":"` + unknownAttrTeamID + `","attributes":{"manageWorkspace":true,"bogus":true}}}`,
		},
		{
			name: "action create", method: http.MethodPost, path: "/action",
			resourceType: "action",
			body:         `{"data":{"type":"action","id":"terrakube.test","attributes":{"name":"test","bogus":true}}}`,
		},
		{
			name: "action patch", method: http.MethodPatch, path: "/action/" + unknownAttrActionID,
			resourceType: "action",
			body:         `{"data":{"type":"action","id":"terrakube.test","attributes":{"active":false,"bogus":true}}}`,
		},
		{
			name: "collection create", method: http.MethodPost, path: "/organization/" + unknownAttrOrgID + "/collection",
			resourceType: "collection",
			body:         `{"data":{"type":"collection","attributes":{"name":"vars","bogus":true}}}`,
		},
		{
			name: "collection patch", method: http.MethodPatch,
			path:         "/organization/" + unknownAttrOrgID + "/collection/" + unknownAttrCollID,
			resourceType: "collection",
			body:         `{"data":{"type":"collection","id":"` + unknownAttrCollID + `","attributes":{"description":"x","bogus":true}}}`,
		},
		{
			name: "item create", method: http.MethodPost,
			path:         "/organization/" + unknownAttrOrgID + "/collection/" + unknownAttrCollID + "/item",
			resourceType: "item",
			body:         `{"data":{"type":"item","attributes":{"key":"k","bogus":true}}}`,
		},
		{
			name: "item patch", method: http.MethodPatch,
			path:         "/organization/" + unknownAttrOrgID + "/collection/" + unknownAttrCollID + "/item/" + unknownAttrItemID,
			resourceType: "item",
			body:         `{"data":{"type":"item","id":"` + unknownAttrItemID + `","attributes":{"value":"v","bogus":true}}}`,
		},
		{
			name: "reference create", method: http.MethodPost,
			path:         "/organization/" + unknownAttrOrgID + "/collection/" + unknownAttrCollID + "/reference",
			resourceType: "reference",
			body:         `{"data":{"type":"reference","attributes":{"description":"x","bogus":true}}}`,
		},
		{
			name: "run trigger create", method: http.MethodPost, path: "/runTrigger",
			resourceType: "runTrigger",
			body:         `{"data":{"type":"runTrigger","attributes":{"enabled":true,"bogus":true}}}`,
		},
		{
			name: "run trigger patch", method: http.MethodPatch, path: "/runTrigger/" + unknownAttrTriggerID,
			resourceType: "runTrigger",
			body:         `{"data":{"type":"runTrigger","id":"` + unknownAttrTriggerID + `","attributes":{"enabled":false,"bogus":true}}}`,
		},
		{
			name: "ssh create", method: http.MethodPost, path: "/organization/" + unknownAttrOrgID + "/ssh",
			resourceType: "ssh",
			body:         `{"data":{"type":"ssh","attributes":{"name":"deploy","bogus":true}}}`,
		},
		{
			name: "ssh patch", method: http.MethodPatch, path: "/organization/" + unknownAttrOrgID + "/ssh/" + unknownAttrSSHID,
			resourceType: "ssh",
			body:         `{"data":{"type":"ssh","id":"` + unknownAttrSSHID + `","attributes":{"description":"x","bogus":true}}}`,
		},
		{
			name: "agent create", method: http.MethodPost, path: "/organization/" + unknownAttrOrgID + "/agent",
			resourceType: "agent",
			body:         `{"data":{"type":"agent","attributes":{"name":"pool","bogus":true}}}`,
		},
		{
			name: "vcs create", method: http.MethodPost, path: "/organization/" + unknownAttrOrgID + "/vcs",
			resourceType: "vcs",
			body:         `{"data":{"type":"vcs","attributes":{"name":"gh","bogus":true}}}`,
		},
		{
			name: "vcs patch", method: http.MethodPatch,
			path:         "/organization/" + unknownAttrOrgID + "/vcs/" + unknownAttrVCSID,
			resourceType: "vcs",
			body:         `{"data":{"type":"vcs","id":"` + unknownAttrVCSID + `","attributes":{"description":"x","bogus":true}}}`,
		},
		{
			name: "webhook create", method: http.MethodPost,
			path:         "/organization/" + unknownAttrOrgID + "/workspace/" + unknownAttrWSID + "/webhook",
			resourceType: "webhook",
			body:         `{"data":{"type":"webhook","attributes":{"migratedV2":true,"bogus":true}}}`,
		},
		{
			name: "webhook patch", method: http.MethodPatch,
			path:         "/organization/" + unknownAttrOrgID + "/workspace/" + unknownAttrWSID + "/webhook/" + unknownAttrWebhookID,
			resourceType: "webhook",
			body:         `{"data":{"type":"webhook","id":"` + unknownAttrWebhookID + `","attributes":{"migratedV2":true,"bogus":true}}}`,
		},
		{
			name: "webhook event create", method: http.MethodPost,
			path:         "/organization/" + unknownAttrOrgID + "/workspace/" + unknownAttrWSID + "/webhook/" + unknownAttrWebhookID + "/events",
			resourceType: "webhook_event",
			body:         `{"data":{"type":"webhook_event","attributes":{"branch":"main","bogus":true}}}`,
		},
		{
			name: "webhook event patch", method: http.MethodPatch,
			path:         "/organization/" + unknownAttrOrgID + "/workspace/" + unknownAttrWSID + "/webhook/" + unknownAttrWebhookID + "/events/" + unknownAttrEventID,
			resourceType: "webhook_event",
			body:         `{"data":{"type":"webhook_event","id":"` + unknownAttrEventID + `","attributes":{"branch":"main","bogus":true}}}`,
		},
		{
			name: "job create", method: http.MethodPost, path: "/organization/" + unknownAttrOrgID + "/job",
			resourceType: "job",
			body:         `{"data":{"type":"job","attributes":{"comments":"x","bogus":true}}}`,
		},
		{
			name: "job patch", method: http.MethodPatch, path: "/organization/" + unknownAttrOrgID + "/job/10",
			resourceType: "job",
			body:         `{"data":{"type":"job","id":"10","attributes":{"status":"approved","bogus":true}}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := base()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			newTestAPI(t, q).ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404: %s", rec.Code, rec.Body.String())
			}
			want := fmt.Sprintf("Unknown attribute bogus in %s", tc.resourceType)
			if !strings.Contains(rec.Body.String(), want) {
				t.Errorf("body = %s, want %q", rec.Body.String(), want)
			}
			if len(q.writes) != 0 {
				t.Errorf("store writes = %v, want none", q.writes)
			}
		})
	}
}
