package api

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/aminbenmansour/terrakube-go/internal/auth"
	"github.com/aminbenmansour/terrakube-go/internal/storage"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/internal/tfstate"
)

const (
	migrateWS        = "72000000-0000-4000-8000-000000000001"
	migrateSourceOrg = "72000000-0000-4000-8000-000000000002"
	migrateTargetOrg = "72000000-0000-4000-8000-000000000003"
	migrateProject   = "72000000-0000-4000-8000-000000000004"
)

type migrateStub struct {
	*stubQuerier
	orgsByID      map[string]store.Organization
	migrations    []store.MigrateWorkspaceParams
	migrateNoRows bool
	migrateErr    error
}

func (s *migrateStub) GetOrganization(_ context.Context, id string) (store.Organization, error) {
	if s.err != nil {
		return store.Organization{}, s.err
	}
	if org, ok := s.orgsByID[id]; ok {
		return org, nil
	}
	return store.Organization{}, pgx.ErrNoRows
}

func (s *migrateStub) MigrateWorkspace(_ context.Context, arg store.MigrateWorkspaceParams) (string, error) {
	s.migrations = append(s.migrations, arg)
	if s.migrateErr != nil {
		return "", s.migrateErr
	}
	if s.migrateNoRows {
		return "", pgx.ErrNoRows
	}
	for i := range s.workspaces {
		ws := &s.workspaces[i]
		if ws.ID == arg.WorkspaceID && ws.OrganizationID == arg.SourceOrganizationID && !ws.Deleted && !ws.Locked {
			ws.OrganizationID = arg.TargetOrganizationID
			return arg.TargetOrganizationID, nil
		}
	}
	return "", pgx.ErrNoRows
}

type recordingMover struct {
	storage.Backend
	moves [][2]string
	err   error
}

func (m *recordingMover) MovePrefix(_ context.Context, source, target string) error {
	m.moves = append(m.moves, [2]string{source, target})
	return m.err
}

func newMigrateStub() *migrateStub {
	return &migrateStub{
		stubQuerier: &stubQuerier{
			workspaces: []store.Workspace{{
				ID: migrateWS, Name: "app", OrganizationID: migrateSourceOrg,
			}},
		},
		orgsByID: map[string]store.Organization{
			migrateSourceOrg: {ID: migrateSourceOrg, Name: "source"},
			migrateTargetOrg: {ID: migrateTargetOrg, Name: "target"},
		},
	}
}

func migrateTestAPI(t *testing.T, stub *migrateStub, mover *recordingMover, layout tfstate.Layout) http.Handler {
	t.Helper()
	deps := Deps{
		Store:      stub,
		Logger:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		Verifiers:  []auth.Verifier{groupVerifier{}},
		AdminGroup: "TERRAKUBE_ADMIN",
		Layout:     layout,
	}
	if mover != nil {
		deps.Storage = mover
	}
	return NewMigrate(deps)
}

func migrateRequest(h http.Handler, groups, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if groups != "" {
		req.Header.Set("Authorization", "Bearer groups:"+groups)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func migratePath(workspaceID, orgID string) string {
	return "/workspace/" + workspaceID + "/moveTo/" + orgID
}

func TestMigrateRequiresAuthentication(t *testing.T) {
	stub := newMigrateStub()
	mover := &recordingMover{}
	h := migrateTestAPI(t, stub, mover, tfstate.NewLayout("local"))

	rec := migrateRequest(h, "", http.MethodPost, migratePath(migrateWS, migrateTargetOrg))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body = %s", rec.Code, rec.Body.String())
	}
	if len(stub.migrations) != 0 || len(mover.moves) != 0 {
		t.Fatalf("unauthenticated request migrated workspace: %+v %+v", stub.migrations, mover.moves)
	}
}

func TestMigratePermissionRules(t *testing.T) {
	devops := "DEVOPS"
	cases := []struct {
		name   string
		groups string
		setup  func(*migrateStub)
		wsID   string
		orgID  string
		want   int
	}{
		{
			name:   "instance owner",
			groups: "TERRAKUBE_ADMIN",
			want:   http.StatusOK,
		},
		{
			name:   "source organization admin only",
			groups: "SOURCE_ADMINS",
			setup: func(s *migrateStub) {
				s.teams = append(s.teams, store.Team{Name: "SOURCE_ADMINS", OrganizationID: migrateSourceOrg, Role: strPtr("admin")})
			},
			want: http.StatusForbidden,
		},
		{
			name:   "target organization admin only",
			groups: "TARGET_ADMINS",
			setup: func(s *migrateStub) {
				s.teams = append(s.teams, store.Team{Name: "TARGET_ADMINS", OrganizationID: migrateTargetOrg, Role: strPtr("admin")})
			},
			want: http.StatusForbidden,
		},
		{
			name:   "dual organization admin",
			groups: "CORP_ADMINS",
			setup: func(s *migrateStub) {
				s.teams = append(s.teams,
					store.Team{Name: "CORP_ADMINS", OrganizationID: migrateSourceOrg, Role: strPtr("admin")},
					store.Team{Name: "CORP_ADMINS", OrganizationID: migrateTargetOrg, Role: strPtr("write")},
				)
			},
			want: http.StatusOK,
		},
		{
			name:   "workspace access admin and target admin",
			groups: "DEVOPS",
			setup: func(s *migrateStub) {
				s.access = append(s.access, store.Access{WorkspaceID: migrateWS, Name: "DEVOPS", Role: strPtr("admin")})
				s.teams = append(s.teams, store.Team{Name: "DEVOPS", OrganizationID: migrateTargetOrg, Role: strPtr("admin")})
			},
			want: http.StatusOK,
		},
		{
			name:   "workspace custom access manage workspace",
			groups: "DEVOPS",
			setup: func(s *migrateStub) {
				s.access = append(s.access, store.Access{WorkspaceID: migrateWS, Name: "DEVOPS", Role: strPtr("custom"), ManageWorkspace: true})
				s.teams = append(s.teams, store.Team{Name: "DEVOPS", OrganizationID: migrateTargetOrg, Role: strPtr("admin")})
			},
			want: http.StatusOK,
		},
		{
			name:   "workspace custom access without manage workspace",
			groups: "DEVOPS",
			setup: func(s *migrateStub) {
				s.access = append(s.access, store.Access{WorkspaceID: migrateWS, Name: "DEVOPS", Role: strPtr("custom")})
				s.teams = append(s.teams, store.Team{Name: "DEVOPS", OrganizationID: migrateTargetOrg, Role: strPtr("admin")})
			},
			want: http.StatusForbidden,
		},
		{
			name:   "workspace read access does not manage",
			groups: "DEVOPS",
			setup: func(s *migrateStub) {
				s.access = append(s.access, store.Access{WorkspaceID: migrateWS, Name: "DEVOPS", Role: strPtr("read")})
				s.teams = append(s.teams, store.Team{Name: "DEVOPS", OrganizationID: migrateTargetOrg, Role: strPtr("admin")})
			},
			want: http.StatusForbidden,
		},
		{
			name:   "project access write and target admin",
			groups: "DEVOPS",
			setup: func(s *migrateStub) {
				s.workspaces[0].ProjectID = strPtr(migrateProject)
				s.projectAccess = append(s.projectAccess, store.ProjectAccess{ProjectID: migrateProject, Name: &devops, Role: strPtr("write")})
				s.teams = append(s.teams, store.Team{Name: "DEVOPS", OrganizationID: migrateTargetOrg, Role: strPtr("admin")})
			},
			want: http.StatusOK,
		},
		{
			name:   "missing workspace",
			groups: "CORP_ADMINS",
			setup: func(s *migrateStub) {
				s.workspaces = nil
				s.teams = append(s.teams, store.Team{Name: "CORP_ADMINS", OrganizationID: migrateTargetOrg, Role: strPtr("admin")})
			},
			want: http.StatusForbidden,
		},
		{
			name:   "missing target organization",
			groups: "CORP_ADMINS",
			setup: func(s *migrateStub) {
				s.teams = append(s.teams, store.Team{Name: "CORP_ADMINS", OrganizationID: migrateSourceOrg, Role: strPtr("admin")})
			},
			wsID:  migrateWS,
			orgID: "72000000-0000-4000-8000-000000000099",
			want:  http.StatusForbidden,
		},
		{
			name:   "disabled target organization",
			groups: "CORP_ADMINS",
			setup: func(s *migrateStub) {
				org := s.orgsByID[migrateTargetOrg]
				org.Disabled = true
				s.orgsByID[migrateTargetOrg] = org
				s.teams = append(s.teams,
					store.Team{Name: "CORP_ADMINS", OrganizationID: migrateSourceOrg, Role: strPtr("admin")},
					store.Team{Name: "CORP_ADMINS", OrganizationID: migrateTargetOrg, Role: strPtr("admin")},
				)
			},
			want: http.StatusForbidden,
		},
		{
			name:   "malformed workspace id",
			groups: "CORP_ADMINS",
			setup: func(s *migrateStub) {
				s.teams = append(s.teams,
					store.Team{Name: "CORP_ADMINS", OrganizationID: migrateSourceOrg, Role: strPtr("admin")},
					store.Team{Name: "CORP_ADMINS", OrganizationID: migrateTargetOrg, Role: strPtr("admin")},
				)
			},
			wsID: "not-a-uuid",
			want: http.StatusForbidden,
		},
		{
			name:   "malformed organization id",
			groups: "CORP_ADMINS",
			setup: func(s *migrateStub) {
				s.teams = append(s.teams,
					store.Team{Name: "CORP_ADMINS", OrganizationID: migrateSourceOrg, Role: strPtr("admin")},
					store.Team{Name: "CORP_ADMINS", OrganizationID: migrateTargetOrg, Role: strPtr("admin")},
				)
			},
			orgID: "not-a-uuid",
			want:  http.StatusForbidden,
		},
	}

	layout := tfstate.NewLayout("local")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := newMigrateStub()
			if tc.setup != nil {
				tc.setup(stub)
			}
			wsID, orgID := migrateWS, migrateTargetOrg
			if tc.wsID != "" {
				wsID = tc.wsID
			}
			if tc.orgID != "" {
				orgID = tc.orgID
			}
			mover := &recordingMover{}
			h := migrateTestAPI(t, stub, mover, layout)

			rec := migrateRequest(h, tc.groups, http.MethodPost, migratePath(wsID, orgID))
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.want, rec.Body.String())
			}
			if tc.want != http.StatusOK {
				if len(stub.migrations) != 0 || len(mover.moves) != 0 {
					t.Fatalf("denied request migrated workspace: %+v %+v", stub.migrations, mover.moves)
				}
				return
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			if body := rec.Body.String(); body != `{"status":"success"}` {
				t.Errorf("body = %q, want success JSON", body)
			}
			if len(stub.migrations) != 1 {
				t.Fatalf("migrations = %+v, want 1", stub.migrations)
			}
			got := stub.migrations[0]
			want := store.MigrateWorkspaceParams{
				WorkspaceID: migrateWS, SourceOrganizationID: migrateSourceOrg,
				TargetOrganizationID: migrateTargetOrg, UpdatedBy: strPtr("user@example.com"),
			}
			if got.WorkspaceID != want.WorkspaceID || got.SourceOrganizationID != want.SourceOrganizationID ||
				got.TargetOrganizationID != want.TargetOrganizationID ||
				got.UpdatedBy == nil || want.UpdatedBy == nil || *got.UpdatedBy != *want.UpdatedBy {
				t.Errorf("migration params = %+v, want %+v", got, want)
			}
			wantMoves := [][2]string{
				{"output/" + migrateSourceOrg + "/" + migrateWS, "output/" + migrateTargetOrg + "/" + migrateWS},
				{"state/" + migrateSourceOrg + "/" + migrateWS, "state/" + migrateTargetOrg + "/" + migrateWS},
				{"backend/" + migrateSourceOrg + "/" + migrateWS, "backend/" + migrateTargetOrg + "/" + migrateWS},
			}
			if len(mover.moves) != len(wantMoves) {
				t.Fatalf("storage moves = %+v, want %+v", mover.moves, wantMoves)
			}
			for i := range wantMoves {
				if mover.moves[i] != wantMoves[i] {
					t.Errorf("move %d = %+v, want %+v", i, mover.moves[i], wantMoves[i])
				}
			}
		})
	}
}

func TestMigrateFailureResponses(t *testing.T) {
	cases := []struct {
		name       string
		path       string
		setup      func(*migrateStub)
		wantMoves  int
		wantCalled int
	}{
		{
			name: "locked workspace",
			setup: func(s *migrateStub) {
				s.workspaces[0].Locked = true
			},
		},
		{
			name: "deleted workspace",
			setup: func(s *migrateStub) {
				s.workspaces[0].Deleted = true
			},
		},
		{
			name: "same organization",
			path: migratePath(migrateWS, migrateSourceOrg),
		},
		{
			name: "missing workspace",
			setup: func(s *migrateStub) {
				s.workspaces = nil
			},
		},
		{
			name:  "missing target organization",
			setup: func(s *migrateStub) { delete(s.orgsByID, migrateTargetOrg) },
		},
		{
			name: "disabled target organization",
			setup: func(s *migrateStub) {
				org := s.orgsByID[migrateTargetOrg]
				org.Disabled = true
				s.orgsByID[migrateTargetOrg] = org
			},
		},
		{
			name:  "migration statement matched no row",
			setup: func(s *migrateStub) { s.migrateNoRows = true },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := newMigrateStub()
			if tc.setup != nil {
				tc.setup(stub)
			}
			mover := &recordingMover{}
			h := migrateTestAPI(t, stub, mover, tfstate.NewLayout("local"))
			path := tc.path
			if path == "" {
				path = migratePath(migrateWS, migrateTargetOrg)
			}

			rec := migrateRequest(h, "TERRAKUBE_ADMIN", http.MethodPost, path)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			if body := rec.Body.String(); body != migrateFailureBody {
				t.Errorf("body = %q, want %q", body, migrateFailureBody)
			}
			if len(mover.moves) != 0 {
				t.Errorf("failed migration moved storage: %+v", mover.moves)
			}
			if len(stub.migrations) > 1 {
				t.Errorf("migrations = %+v, want at most one", stub.migrations)
			}
		})
	}
}

func TestMigrateOwnerMalformedIDIsServerError(t *testing.T) {
	stub := newMigrateStub()
	h := migrateTestAPI(t, stub, &recordingMover{}, tfstate.NewLayout("local"))
	rec := migrateRequest(h, "TERRAKUBE_ADMIN", http.MethodPost, migratePath("not-a-uuid", migrateTargetOrg))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500; body = %s", rec.Code, rec.Body.String())
	}
}

func TestMigrateIgnoresStorageFailures(t *testing.T) {
	stub := newMigrateStub()
	mover := &recordingMover{err: errors.New("disk full")}
	h := migrateTestAPI(t, stub, mover, tfstate.NewLayout("local"))

	rec := migrateRequest(h, "TERRAKUBE_ADMIN", http.MethodPost, migratePath(migrateWS, migrateTargetOrg))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	if len(mover.moves) != 3 {
		t.Fatalf("storage moves = %+v, want all three prefixes attempted", mover.moves)
	}
}

func TestMigrateUsesS3LayoutPrefixes(t *testing.T) {
	stub := newMigrateStub()
	mover := &recordingMover{}
	h := migrateTestAPI(t, stub, mover, tfstate.NewLayout("s3"))

	rec := migrateRequest(h, "TERRAKUBE_ADMIN", http.MethodPost, migratePath(migrateWS, migrateTargetOrg))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	want := [][2]string{
		{"tfstate/" + migrateSourceOrg + "/" + migrateWS + "/", "tfstate/" + migrateTargetOrg + "/" + migrateWS + "/"},
		{"tfoutput/" + migrateSourceOrg + "/" + migrateWS + "/", "tfoutput/" + migrateTargetOrg + "/" + migrateWS + "/"},
	}
	if len(mover.moves) != len(want) {
		t.Fatalf("storage moves = %+v, want %+v", mover.moves, want)
	}
	for i := range want {
		if mover.moves[i] != want[i] {
			t.Errorf("move %d = %+v, want %+v", i, mover.moves[i], want[i])
		}
	}
}
