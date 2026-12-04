package executor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

// policyNotifyStore records the outbox rows a violation enqueues.
type policyNotifyStore struct {
	store.Querier
	organizationID string
	organization   store.Organization
	configs        map[string]store.NotificationConfiguration
	inserted       []store.InsertNotificationOutboxParams
}

func (s *policyNotifyStore) GetOrganization(_ context.Context, id string) (store.Organization, error) {
	s.organizationID = id
	return s.organization, nil
}

func (s *policyNotifyStore) GetNotificationConfiguration(_ context.Context, id string) (store.NotificationConfiguration, error) {
	config, ok := s.configs[id]
	if !ok {
		return store.NotificationConfiguration{}, context.Canceled
	}
	return config, nil
}

func (s *policyNotifyStore) InsertNotificationOutbox(_ context.Context, arg store.InsertNotificationOutboxParams) error {
	s.inserted = append(s.inserted, arg)
	return nil
}

func TestPolicyViolationsEnqueueOneNotificationPerConfiguredPolicySet(t *testing.T) {
	st := &policyNotifyStore{
		organization: store.Organization{ID: "org", Name: "acme"},
		configs: map[string]store.NotificationConfiguration{
			"config-a": {ID: "config-a", Name: "alerts", ChannelType: "WEBHOOK", MessageStyle: "DETAILED"},
		},
	}
	e := New(Deps{Store: st, Logger: testLogger(), PublicURL: "https://ui.example.com/"})
	job := store.Job{ID: 7, OrganizationID: "org", WorkspaceID: "ws", Status: "running", CommitID: stringPointer("abc123")}
	ws := store.Workspace{ID: "ws", Name: "networking"}
	sets := []store.PolicySet{
		{ID: "set-a", Name: "baseline", NotificationConfigurationID: stringPointer("config-a")},
		{ID: "set-b", Name: "no-config"},
		{ID: "set-c", Name: "clean", NotificationConfigurationID: stringPointer("config-a")},
	}
	summary := policySummary{
		hard: 2,
		soft: 1,
		results: []policyResult{
			{PolicySetID: "set-a", HardMandatoryViolations: 2},
			{PolicySetID: "set-b", SoftMandatoryViolations: 1},
			{PolicySetID: "set-c"},
		},
	}

	e.notifyPolicyViolations(context.Background(), job, ws, sets, summary, "waitingApproval")

	if len(st.inserted) != 1 {
		t.Fatalf("inserted %d rows, want one for the configured violating set", len(st.inserted))
	}
	row := st.inserted[0]
	if row.JobID != 7 || row.ConfigurationID != "config-a" {
		t.Fatalf("row = %+v", row)
	}
	if row.JobStatus == nil || *row.JobStatus != "waitingApproval" {
		t.Errorf("job status = %v, want waitingApproval", row.JobStatus)
	}
	if st.organizationID != "org" {
		t.Errorf("read organization %q", st.organizationID)
	}

	var payload map[string]any
	if row.Payload == nil {
		t.Fatal("payload = nil")
	}
	if err := json.Unmarshal([]byte(*row.Payload), &payload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	want := map[string]any{
		"organization":      "acme",
		"workspace":         "networking",
		"jobId":             float64(7),
		"status":            "waitingApproval",
		"runUrl":            "https://ui.example.com/organizations/org/workspaces/ws/runs/7",
		"workspaceUrl":      "https://ui.example.com/organizations/org/workspaces/ws",
		"commitId":          "abc123",
		"failureReason":     "Job 7 produced 2 hard violations and 1 soft violations requiring review.",
		"configurationName": "alerts",
	}
	for key, value := range want {
		if payload[key] != value {
			t.Errorf("%s = %v, want %v", key, payload[key], value)
		}
	}
}

func TestPolicyViolationsWithoutViolationsNotifyNobody(t *testing.T) {
	st := &policyNotifyStore{
		organization: store.Organization{ID: "org", Name: "acme"},
		configs: map[string]store.NotificationConfiguration{
			"config-a": {ID: "config-a", Name: "alerts", ChannelType: "WEBHOOK"},
		},
	}
	e := New(Deps{Store: st, Logger: testLogger(), PublicURL: "https://ui.example.com"})
	sets := []store.PolicySet{{ID: "set-a", NotificationConfigurationID: stringPointer("config-a")}}

	e.notifyPolicyViolations(context.Background(),
		store.Job{ID: 7, OrganizationID: "org", WorkspaceID: "ws"},
		store.Workspace{ID: "ws", Name: "networking"}, sets,
		policySummary{warnings: 3, results: []policyResult{{PolicySetID: "set-a", WarningRules: 3}}}, "waitingApproval")

	if len(st.inserted) != 0 {
		t.Fatalf("inserted %d rows for warnings only", len(st.inserted))
	}
}
