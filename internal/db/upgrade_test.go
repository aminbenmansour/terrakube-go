package db

import (
	"context"
	"net/url"
	"os"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/uuid"

	"github.com/aminbenmansour/terrakube-go/migrations"
)

// TestUpgradeFromV050 replays the migrations a v0.5.0 database has, seeds the
// rows it would hold, then applies the current set. Additive migrations must
// keep the old rows and their defaults, which is the upgrade path the release
// promises.
func TestUpgradeFromV050(t *testing.T) {
	databaseURL := os.Getenv("TERRAKUBE_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TERRAKUBE_TEST_DATABASE_URL to run the upgrade test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	admin, err := NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	defer admin.Close()

	// A dedicated schema keeps the shared test database untouched and needs no
	// CREATEDB right, unlike a scratch database.
	schema := "upgrade_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	defer func() {
		if _, err := admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Logf("drop schema %s: %v", schema, err)
		}
	}()

	upgradeURL, err := withSearchPath(databaseURL, schema)
	if err != nil {
		t.Fatalf("build upgrade URL: %v", err)
	}
	pool, err := NewPool(ctx, upgradeURL)
	if err != nil {
		t.Fatalf("connect upgrade schema: %v", err)
	}
	defer pool.Close()

	old, err := migrationsUpTo("0042_address.sql")
	if err != nil {
		t.Fatalf("select v0.5.0 migrations: %v", err)
	}
	if err := Migrate(ctx, pool, old, "."); err != nil {
		t.Fatalf("apply v0.5.0 migrations: %v", err)
	}

	seed := []string{
		`INSERT INTO organization (id, name) VALUES ('upgrade-org', 'upgrade-org')`,
		`INSERT INTO project (id, name, organization_id)
			VALUES ('upgrade-project', 'upgrade-project', 'upgrade-org')`,
		`INSERT INTO workspace (id, name, organization_id, project_id, iac_type)
			VALUES ('upgrade-ws', 'upgrade-ws', 'upgrade-org', 'upgrade-project', 'opentofu')`,
		`INSERT INTO variable (id, variable_key, variable_value, workspace_id)
			VALUES ('upgrade-var', 'region', 'eu', 'upgrade-ws')`,
	}
	for _, statement := range seed {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("seed a v0.5.0 database: %v", err)
		}
	}
	var jobID int64
	if err := pool.QueryRow(ctx, `
		INSERT INTO job (organization_id, workspace_id, status)
		VALUES ('upgrade-org', 'upgrade-ws', 'completed') RETURNING id`).Scan(&jobID); err != nil {
		t.Fatalf("seed a v0.5.0 job: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO step (id, job_id, step_number, status)
		VALUES ('upgrade-step', $1, 100, 'completed')`, jobID); err != nil {
		t.Fatalf("seed a step: %v", err)
	}

	if err := Migrate(ctx, pool, migrations.Files, "."); err != nil {
		t.Fatalf("apply current migrations: %v", err)
	}

	var organization, workspace, variable string
	var approvalTeam, planArtifacts *string
	if err := pool.QueryRow(ctx, `
		SELECT o.name, w.name, v.variable_value,
		       j.approval_team, j.terraform_plan_artifacts
		FROM organization o
		JOIN workspace w ON w.organization_id = o.id
		JOIN variable v ON v.workspace_id = w.id
		JOIN job j ON j.workspace_id = w.id
		WHERE o.id = 'upgrade-org' AND j.id = $1`, jobID).
		Scan(&organization, &workspace, &variable, &approvalTeam, &planArtifacts); err != nil {
		t.Fatalf("read the upgraded rows: %v", err)
	}
	if organization != "upgrade-org" || workspace != "upgrade-ws" || variable != "eu" {
		t.Errorf("upgraded rows = %q/%q/%q, want the seeded values", organization, workspace, variable)
	}
	if approvalTeam != nil || planArtifacts != nil {
		t.Errorf("new columns = %v/%v, want NULL for existing rows", approvalTeam, planArtifacts)
	}

	var applied int
	if err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM schema_migrations WHERE version IN ('0043_job_approval_team.sql', '0044_job_plan_artifacts.sql')`).
		Scan(&applied); err != nil {
		t.Fatalf("count applied migrations: %v", err)
	}
	if applied != 2 {
		t.Errorf("new migrations applied = %d, want 2", applied)
	}

	var tokenTable, tokenColumn bool
	if err := pool.QueryRow(ctx, `
		SELECT to_regclass('github_app_token') IS NOT NULL,
		       EXISTS (SELECT 1 FROM information_schema.columns
		               WHERE table_schema = current_schema()
		                 AND table_name = 'module'
		                 AND column_name = 'github_app_token_id')`).
		Scan(&tokenTable, &tokenColumn); err != nil {
		t.Fatalf("check github app token schema: %v", err)
	}
	if !tokenTable || !tokenColumn {
		t.Errorf("github app token schema = table %v, module column %v; want both", tokenTable, tokenColumn)
	}
}

// migrationsUpTo copies the migrations embedded today up to and including last,
// which is the set a v0.5.0 binary applied.
func migrationsUpTo(last string) (fstest.MapFS, error) {
	entries, err := migrations.Files.ReadDir(".")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") && entry.Name() <= last {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	files := make(fstest.MapFS, len(names))
	for _, name := range names {
		body, err := migrations.Files.ReadFile(name)
		if err != nil {
			return nil, err
		}
		files[name] = &fstest.MapFile{Data: body}
	}
	return files, nil
}

func withSearchPath(databaseURL, schema string) (string, error) {
	parsed, err := url.Parse(databaseURL)
	if err != nil {
		return "", err
	}
	query := parsed.Query()
	query.Set("options", "-csearch_path="+schema)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}
