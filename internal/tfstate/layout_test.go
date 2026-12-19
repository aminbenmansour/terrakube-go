package tfstate

import "testing"

func TestLayoutLocalKeys(t *testing.T) {
	layout := NewLayout("local")
	cases := map[string]string{
		layout.CurrentState("org", "ws"):         "backend/org/ws/terraform.tfstate",
		layout.RawState("org", "ws", "history"):  "state/org/ws/state/history.raw.json",
		layout.JSONState("org", "ws", "history"): "state/org/ws/state/history.json",
		layout.Plan("org", "ws", "job", "step"):  "state/org/ws/job/step/terraformLibrary.tfPlan",
		layout.Output("org", 7, "step"):          "tfoutput/org/7/step.tfoutput",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("key = %q, want %q", got, want)
		}
	}
}

func TestLayoutS3Keys(t *testing.T) {
	layout := NewLayout("s3")
	cases := map[string]string{
		layout.CurrentState("org", "ws"):         "tfstate/org/ws/terraform.tfstate",
		layout.RawState("org", "ws", "history"):  "tfstate/org/ws/state/history.raw.json",
		layout.JSONState("org", "ws", "history"): "tfstate/org/ws/state/history.json",
		layout.Plan("org", "ws", "job", "step"):  "tfstate/org/ws/job/step/terraformLibrary.tfPlan",
		layout.Output("org", 7, "step"):          "tfoutput/org/7/step.tfoutput",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("key = %q, want %q", got, want)
		}
	}
}

func TestLayoutMigrationPrefixes(t *testing.T) {
	local := NewLayout("local").MigrationPrefixes("org1", "ws1", "org2")
	wantLocal := []PrefixMove{
		{Source: "output/org1/ws1", Target: "output/org2/ws1"},
		{Source: "state/org1/ws1", Target: "state/org2/ws1"},
		{Source: "backend/org1/ws1", Target: "backend/org2/ws1"},
	}
	if len(local) != len(wantLocal) {
		t.Fatalf("local prefixes = %+v, want %+v", local, wantLocal)
	}
	for i := range local {
		if local[i] != wantLocal[i] {
			t.Errorf("local prefix %d = %+v, want %+v", i, local[i], wantLocal[i])
		}
	}

	s3 := NewLayout("s3").MigrationPrefixes("org1", "ws1", "org2")
	wantS3 := []PrefixMove{
		{Source: "tfstate/org1/ws1/", Target: "tfstate/org2/ws1/"},
		{Source: "tfoutput/org1/ws1/", Target: "tfoutput/org2/ws1/"},
	}
	if len(s3) != len(wantS3) {
		t.Fatalf("s3 prefixes = %+v, want %+v", s3, wantS3)
	}
	for i := range s3 {
		if s3[i] != wantS3[i] {
			t.Errorf("s3 prefix %d = %+v, want %+v", i, s3[i], wantS3[i])
		}
	}
}
