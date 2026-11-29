package registry

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

type refreshStore struct {
	store.Querier
	modules  []store.Module
	versions map[string][]store.ModuleVersion
	created  []store.CreateModuleVersionParams
	updated  []store.UpdateModuleParams
	listErr  error
}

func (s *refreshStore) ListModules(context.Context) ([]store.Module, error) {
	return s.modules, nil
}

func (s *refreshStore) ListModuleVersions(_ context.Context, moduleID string) ([]store.ModuleVersion, error) {
	return s.versions[moduleID], nil
}

func (s *refreshStore) CreateModuleVersion(_ context.Context, arg store.CreateModuleVersionParams) (store.ModuleVersion, error) {
	s.created = append(s.created, arg)
	return store.ModuleVersion{
		ID: arg.ID, ModuleID: arg.ModuleID, Version: arg.Version,
		CommitInfo: arg.CommitInfo, GitTag: arg.GitTag, Status: arg.Status,
	}, nil
}

func (s *refreshStore) UpdateModule(_ context.Context, arg store.UpdateModuleParams) (store.Module, error) {
	s.updated = append(s.updated, arg)
	return store.Module{ID: arg.ID, LatestVersion: arg.LatestVersion}, nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func testModule() store.Module {
	prefix := "mod-"
	return store.Module{
		ID: "module-1", Name: "network", Provider: "aws",
		Source: "https://example.test/network.git", TagPrefix: &prefix,
	}
}

func TestRefreshModuleAddsNewVersions(t *testing.T) {
	module := testModule()
	st := &refreshStore{
		modules: []store.Module{module},
		versions: map[string][]store.ModuleVersion{
			module.ID: {{Version: "1.0.0", Status: "active"}},
		},
	}
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		ListTags: func(context.Context, string) (map[string]string, error) {
			return map[string]string{
				"mod-v1.0.0":   "commit-1.0.0",
				"mod-v1.2.0":   "commit-1.2.0",
				"mod-2.0.0":    "commit-2.0.0",
				"other-v9.9.9": "commit-9.9.9",
				"mod-nonsense": "commit-nonsense",
			}, nil
		},
	}

	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}

	if len(st.created) != 2 {
		t.Fatalf("created %d versions, want 2: %+v", len(st.created), st.created)
	}
	got := map[string]store.CreateModuleVersionParams{}
	for _, created := range st.created {
		got[created.Version] = created
	}
	if created := got["1.2.0"]; created.GitTag == nil || *created.GitTag != "mod-v1.2.0" || created.CommitInfo != "commit-1.2.0" {
		t.Errorf("1.2.0 = %+v, want tag mod-v1.2.0 and commit-1.2.0", created)
	}
	if created := got["2.0.0"]; created.Status != "active" {
		t.Errorf("2.0.0 status = %q, want active", created.Status)
	}
	if len(st.updated) != 1 {
		t.Fatalf("updated module %d times, want 1", len(st.updated))
	}
	if latest := st.updated[0].LatestVersion; latest == nil || *latest != "2.0.0" {
		t.Errorf("latest version = %v, want 2.0.0", latest)
	}
}

func TestRefreshModuleKeepsExistingVersionsAndRemovedOnesOutOfLatest(t *testing.T) {
	module := testModule()
	st := &refreshStore{
		modules: []store.Module{module},
		versions: map[string][]store.ModuleVersion{
			module.ID: {
				{Version: "1.0.0", Status: "active"},
				{Version: "2.0.0", Status: "removed"},
			},
		},
	}
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		ListTags: func(context.Context, string) (map[string]string, error) {
			return map[string]string{
				"mod-v1.5.0": "commit-1.5.0",
				"mod-v2.0.0": "commit-2.0.0",
			}, nil
		},
	}

	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}

	if len(st.created) != 1 || st.created[0].Version != "1.5.0" {
		t.Fatalf("created = %+v, want only 1.5.0", st.created)
	}
	if latest := st.updated[0].LatestVersion; latest == nil || *latest != "1.5.0" {
		t.Errorf("latest version = %v, want 1.5.0 (2.0.0 is removed)", latest)
	}
}

func TestRefreshModuleSkipsCollidingVersions(t *testing.T) {
	module := testModule()
	st := &refreshStore{
		modules:  []store.Module{module},
		versions: map[string][]store.ModuleVersion{module.ID: nil},
	}
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		ListTags: func(context.Context, string) (map[string]string, error) {
			return map[string]string{
				"mod-v1.1.0": "commit-a",
				"mod-1.1.0":  "commit-b",
			}, nil
		},
	}

	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}
	if len(st.created) != 0 {
		t.Errorf("created = %+v, want none for colliding tags", st.created)
	}
}

func TestRefreshModuleLeavesVersionsAloneWhenRemoteFails(t *testing.T) {
	module := testModule()
	st := &refreshStore{
		modules:  []store.Module{module},
		versions: map[string][]store.ModuleVersion{module.ID: nil},
	}
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		ListTags: func(context.Context, string) (map[string]string, error) {
			return nil, errors.New("repository not found")
		},
	}

	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}
	if len(st.created) != 0 || len(st.updated) != 0 {
		t.Errorf("wrote %d versions and %d modules after a failed refresh, want none", len(st.created), len(st.updated))
	}
}

func TestRefreshAllContinuesAfterOneModuleFails(t *testing.T) {
	broken := testModule()
	broken.ID = "broken"
	working := testModule()
	working.ID = "working"
	working.Source = "https://example.test/working.git"
	st := &refreshStore{
		modules: []store.Module{broken, working},
		versions: map[string][]store.ModuleVersion{
			broken.ID:  nil,
			working.ID: nil,
		},
	}
	refresher := &Refresher{
		Store: st, Logger: testLogger(),
		ListTags: func(_ context.Context, source string) (map[string]string, error) {
			if source == broken.Source {
				return nil, errors.New("unreachable")
			}
			return map[string]string{"mod-v1.0.0": "commit"}, nil
		},
	}

	if err := refresher.RefreshAll(context.Background()); err != nil {
		t.Fatalf("RefreshAll() error = %v", err)
	}
	if len(st.created) != 1 || st.created[0].ModuleID != working.ID {
		t.Fatalf("created = %+v, want one version for the working module", st.created)
	}
}
