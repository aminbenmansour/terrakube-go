package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

const (
	notificationOrgID       = "51515151-5151-4151-8151-515151515151"
	notificationOtherOrgID  = "52525252-5252-4252-8252-525252525252"
	notificationWorkspaceID = "53535353-5353-4353-8353-535353535353"
	notificationTemplateID  = "54545454-5454-4454-8454-545454545454"
	notificationConfigID    = "55555555-5555-4555-8555-555555555555"
	notificationTriggerID   = "56565656-5656-4656-8656-565656565656"
	notificationMissingID   = "57575757-5757-4757-8757-575757575757"
)

func newNotificationStub() *stubQuerier {
	return &stubQuerier{
		org:        store.Organization{ID: notificationOrgID},
		workspaces: []store.Workspace{{ID: notificationWorkspaceID, OrganizationID: notificationOrgID}},
		templates:  []store.Template{{ID: notificationTemplateID, OrganizationID: notificationOrgID}},
		notifications: []store.NotificationConfiguration{{
			ID: notificationConfigID, Name: "alerts", OrganizationID: notificationOrgID,
			ChannelType: "WEBHOOK", DestinationUrl: "https://example.com/hook",
			Active: true, MessageStyle: "DETAILED",
		}},
		triggers: []store.NotificationTrigger{{
			ID: notificationTriggerID, JobStatus: "failed", ConfigurationID: notificationConfigID,
		}},
	}
}

func notificationTestAPI(q store.Querier) http.Handler {
	return New(Deps{Store: q})
}

func TestNotificationConfigurationJSONAPI(t *testing.T) {
	q := newNotificationStub()
	h := notificationTestAPI(q)
	root := "/notification_configuration/" + notificationConfigID

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/organization/"+notificationOrgID+"/notificationConfiguration", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("list = %d; body = %s", rec.Code, rec.Body.String())
	}
	var list struct {
		Data []struct {
			Type       string         `json:"type"`
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Data) != 1 || list.Data[0].Type != "notification_configuration" {
		t.Fatalf("list = %+v", list.Data)
	}
	if list.Data[0].Attributes["name"] != "alerts" || list.Data[0].Attributes["active"] != true {
		t.Errorf("attributes = %+v", list.Data[0].Attributes)
	}
	if _, leaked := list.Data[0].Attributes["signingSecret"]; leaked {
		t.Error("signingSecret must never be returned")
	}

	// Missing required columns answer upstream's data-integrity 409.
	for _, body := range []string{
		`{"data":{"type":"notification_configuration","attributes":{"channelType":"WEBHOOK","destinationUrl":"https://x"}}}`,
		`{"data":{"type":"notification_configuration","attributes":{"name":"n","destinationUrl":"https://x"}}}`,
		`{"data":{"type":"notification_configuration","attributes":{"name":"n","channelType":"WEBHOOK"}}}`,
	} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/organization/"+notificationOrgID+"/notificationConfiguration", strings.NewReader(body)))
		if rec.Code != http.StatusConflict {
			t.Errorf("missing attribute = %d, want 409; body = %s", rec.Code, rec.Body.String())
		}
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/organization/"+notificationOrgID+"/notificationConfiguration",
		strings.NewReader(`{"data":{"type":"notification_configuration","attributes":{"name":"slack","channelType":"SLACK","destinationUrl":"https://hooks.slack.com/x","signingSecret":"s3cret"}}}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d; body = %s", rec.Code, rec.Body.String())
	}
	created := q.notifications[len(q.notifications)-1]
	if !created.Active || created.MessageStyle != "DETAILED" || created.WorkspaceID != nil {
		t.Errorf("defaults = %+v", created)
	}
	if strings.Contains(rec.Body.String(), "s3cret") || strings.Contains(rec.Body.String(), "signingSecret") {
		t.Errorf("create leaked the signing secret: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/organization/"+notificationOrgID+"/notificationConfiguration",
		strings.NewReader(`{"data":{"type":"notification_configuration","attributes":{"name":"bad","channelType":"NOPE","destinationUrl":"https://x"}}}`)))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Invalid value: NOPE") {
		t.Errorf("invalid channel = %d; body = %s", rec.Code, rec.Body.String())
	}

	// A workspace-scoped configuration inherits both ids from the nested URL.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/organization/"+notificationOrgID+"/workspace/"+notificationWorkspaceID+"/notificationConfiguration",
		strings.NewReader(`{"data":{"type":"notification_configuration","attributes":{"name":"ws","channelType":"TEAMS","destinationUrl":"https://teams/x"}}}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("workspace create = %d; body = %s", rec.Code, rec.Body.String())
	}
	scoped := q.notifications[len(q.notifications)-1]
	if scoped.WorkspaceID == nil || *scoped.WorkspaceID != notificationWorkspaceID || scoped.OrganizationID != notificationOrgID {
		t.Errorf("workspace create = %+v", scoped)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, root,
		strings.NewReader(`{"data":{"type":"notification_configuration","id":"`+notificationConfigID+`","attributes":{"description":null,"active":false}}}`)))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("patch = %d; body = %s", rec.Code, rec.Body.String())
	}
	updated := q.notifications[0]
	if updated.Name != "alerts" || updated.Active || updated.Description != nil {
		t.Errorf("patch params = %+v", updated)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, root,
		strings.NewReader(`{"data":{"type":"notification_configuration","id":"`+notificationConfigID+`","attributes":{"name":null}}}`)))
	if rec.Code != http.StatusConflict {
		t.Errorf("null name = %d, want 409", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/notification_configuration/"+notificationMissingID, nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("missing get = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/notification_configuration/not-a-uuid", nil))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Invalid value: not-a-uuid") {
		t.Errorf("bad id = %d; body = %s", rec.Code, rec.Body.String())
	}
}

func TestNotificationConfigurationRejectsUnknownAttributes(t *testing.T) {
	for _, tc := range []struct {
		name, method, path, body string
	}{
		{
			name: "create", method: http.MethodPost,
			path: "/organization/" + notificationOrgID + "/notificationConfiguration",
			body: `{"data":{"type":"notification_configuration","attributes":{"name":"alerts","channelType":"WEBHOOK","destinationUrl":"https://x","bogus":true}}}`,
		},
		{
			name: "patch", method: http.MethodPatch,
			path: "/notification_configuration/" + notificationConfigID,
			body: `{"data":{"type":"notification_configuration","id":"` + notificationConfigID + `","attributes":{"active":true,"bogus":true}}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := newNotificationStub()
			rec := httptest.NewRecorder()
			notificationTestAPI(q).ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404: %s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), "Unknown attribute bogus in notification_configuration") {
				t.Errorf("body = %s, want unknown attribute detail", rec.Body.String())
			}
			if len(q.notifications) != 1 || !q.notifications[0].Active {
				t.Errorf("configuration was changed despite an unknown attribute: %+v", q.notifications)
			}
		})
	}
}

func TestNotificationConfigurationRelationships(t *testing.T) {
	const policySetID = "58585858-5858-4858-8858-585858585858"
	configID := notificationConfigID
	q := newNotificationStub()
	q.policySets = []store.PolicySet{{
		ID: policySetID, Name: "set", OrganizationID: notificationOrgID,
		NotificationConfigurationID: &configID,
	}}
	h := notificationTestAPI(q)
	root := "/notification_configuration/" + notificationConfigID

	var wantPolicySets = []string{policySetID}
	check := func(t *testing.T, body []byte, wantTemplates []string) {
		t.Helper()
		var doc struct {
			Data struct {
				Relationships map[string]struct {
					Data any `json:"data"`
				} `json:"relationships"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &doc); err != nil {
			t.Fatalf("decode: %v", err)
		}
		ids := func(name, typ string) []string {
			t.Helper()
			rel, ok := doc.Data.Relationships[name]
			if !ok {
				t.Fatalf("relationship %q is missing: %s", name, body)
			}
			items, ok := rel.Data.([]any)
			if !ok {
				t.Fatalf("relationship %q data = %#v, want an array", name, rel.Data)
			}
			out := make([]string, 0, len(items))
			for _, item := range items {
				node, _ := item.(map[string]any)
				if node["type"] != typ {
					t.Errorf("relationship %q type = %v, want %s", name, node["type"], typ)
				}
				out = append(out, node["id"].(string))
			}
			return out
		}
		if got := ids("policySet", "policy_set"); !reflect.DeepEqual(got, wantPolicySets) {
			t.Errorf("policySet = %v, want %v", got, wantPolicySets)
		}
		if got := ids("templates", "template"); !slices.Equal(got, wantTemplates) {
			t.Errorf("templates = %v, want %v", got, wantTemplates)
		}
		if got := ids("triggers", "notification_trigger"); !reflect.DeepEqual(got, []string{notificationTriggerID}) {
			t.Errorf("triggers = %v, want [%s]", got, notificationTriggerID)
		}
		if ws, ok := doc.Data.Relationships["workspace"]; !ok || ws.Data != nil {
			t.Errorf("workspace = %+v, want data:null", ws)
		}
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, root, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("get = %d; body = %s", rec.Code, rec.Body.String())
	}
	check(t, rec.Body.Bytes(), nil)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/organization/"+notificationOrgID+"/notificationConfiguration", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("list = %d; body = %s", rec.Code, rec.Body.String())
	}
	var list struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list.Data) != 1 {
		t.Fatalf("list body = %s", rec.Body.String())
	}
	check(t, []byte(`{"data":`+string(list.Data[0])+`}`), nil)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, root+"/relationships/templates",
		strings.NewReader(`{"data":[{"type":"template","id":"`+notificationTemplateID+`"}]}`)))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("templates patch = %d; body = %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, root, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("get after patch = %d; body = %s", rec.Code, rec.Body.String())
	}
	check(t, rec.Body.Bytes(), []string{notificationTemplateID})
}

func TestNotificationTriggersAndTemplates(t *testing.T) {
	q := newNotificationStub()
	h := notificationTestAPI(q)
	root := "/notification_configuration/" + notificationConfigID

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, root+"/triggers",
		strings.NewReader(`{"data":{"type":"notification_trigger","attributes":{"jobStatus":"completed"}}}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("trigger create = %d; body = %s", rec.Code, rec.Body.String())
	}
	if len(q.triggers) != 2 || q.triggers[1].JobStatus != "completed" || q.triggers[1].ConfigurationID != notificationConfigID {
		t.Errorf("triggers = %+v", q.triggers)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, root+"/triggers",
		strings.NewReader(`{"data":{"type":"notification_trigger","attributes":{}}}`)))
	if rec.Code != http.StatusConflict {
		t.Errorf("trigger without status = %d, want 409", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, root+"/triggers",
		strings.NewReader(`{"data":{"type":"notification_trigger","attributes":{"jobStatus":"nope"}}}`)))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Invalid value: nope") {
		t.Errorf("trigger invalid status = %d; body = %s", rec.Code, rec.Body.String())
	}

	// A trigger that belongs to another configuration is not addressable here.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/notification_configuration/"+notificationMissingID+"/triggers/"+notificationTriggerID, nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("cross-config trigger delete = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, root+"/triggers/"+notificationTriggerID, nil))
	if rec.Code != http.StatusNoContent || len(q.triggers) != 1 {
		t.Errorf("trigger delete = %d, triggers = %+v", rec.Code, q.triggers)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, root+"/relationships/templates",
		strings.NewReader(`{"data":[{"type":"template","id":"`+notificationTemplateID+`"}]}`)))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("templates patch = %d; body = %s", rec.Code, rec.Body.String())
	}
	if ids := q.notificationTemplates[notificationConfigID]; len(ids) != 1 || ids[0] != notificationTemplateID {
		t.Errorf("templates = %v", ids)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, root+"/relationships/templates",
		strings.NewReader(`{"data":[{"type":"template","id":"`+notificationMissingID+`"}]}`)))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown template = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, root+"/relationships/templates",
		strings.NewReader(`{"data":[{"type":"organization","id":"`+notificationOrgID+`"}]}`)))
	if rec.Code != http.StatusConflict {
		t.Errorf("wrong relationship type = %d, want 409", rec.Code)
	}

	// An empty list clears the filter again (every template applies).
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, root+"/relationships/templates", strings.NewReader(`{"data":[]}`)))
	if rec.Code != http.StatusNoContent || len(q.notificationTemplates[notificationConfigID]) != 0 {
		t.Errorf("clear templates = %d, %v", rec.Code, q.notificationTemplates[notificationConfigID])
	}
}

func TestDeleteNotificationConfigurationCascadesTriggers(t *testing.T) {
	q := newNotificationStub()
	h := notificationTestAPI(q)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/notification_configuration/"+notificationConfigID, nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d; body = %s", rec.Code, rec.Body.String())
	}
	if len(q.notifications) != 0 || len(q.triggers) != 0 {
		t.Errorf("after delete: configs = %+v, triggers = %+v", q.notifications, q.triggers)
	}
}
