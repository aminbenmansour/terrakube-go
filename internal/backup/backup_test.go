package backup

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aminbenmansour/terrakube-go/internal/db"
	"github.com/aminbenmansour/terrakube-go/internal/secretstore"
	"github.com/aminbenmansour/terrakube-go/internal/store"
	"github.com/aminbenmansour/terrakube-go/migrations"
)

const fixtureOrg = "c0000000-0000-4000-8000-000000000001"

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TERRAKUBE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TERRAKUBE_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, migrations.Files, "."); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

// testTx isolates a test: every write is rolled back, so the development
// database keeps its data and tests do not see each other's rows.
func testTx(t *testing.T, pool *pgxpool.Pool) pgx.Tx {
	t.Helper()
	tx, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	return tx
}

func readFixture(t *testing.T) Archive {
	t.Helper()
	document, err := os.ReadFile("testdata/upstream-fixture.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var archive Archive
	if err := json.Unmarshal(document, &archive); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return archive
}

func importArchive(t *testing.T, tx pgx.Tx, archive Archive, cipher *secretstore.Cipher) Report {
	t.Helper()
	report, err := Import(context.Background(), tx, archive, ImportOptions{Cipher: cipher})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	return report
}

func TestImportFixtureIsIdempotent(t *testing.T) {
	pool := testPool(t)
	tx := testTx(t, pool)
	archive := readFixture(t)

	first := importArchive(t, tx, archive, nil)
	if first.Failed() {
		t.Fatalf("first import failed: %+v", first)
	}
	if first.Tables["organization"].Inserted != 1 || first.Tables["workspace"].Inserted != 1 {
		t.Fatalf("first import counts = %+v", first.Tables)
	}

	second := importArchive(t, tx, archive, nil)
	if second.Failed() {
		t.Fatalf("re-import failed: %+v", second)
	}
	if second.Tables["organization"].Inserted != 0 || second.Tables["organization"].Existing != 1 {
		t.Fatalf("re-import organization counts = %+v", second.Tables["organization"])
	}
	if second.Tables["variable"].Inserted != 0 || second.Tables["variable"].Existing != 1 {
		t.Fatalf("re-import variable counts = %+v", second.Tables["variable"])
	}

	var workspaces int
	if err := tx.QueryRow(context.Background(),
		"SELECT count(*) FROM workspace WHERE organization_id = $1", fixtureOrg).Scan(&workspaces); err != nil {
		t.Fatalf("count workspaces: %v", err)
	}
	if workspaces != 1 {
		t.Fatalf("workspaces = %d, want 1", workspaces)
	}
}

func TestExportImportRoundTripsSecrets(t *testing.T) {
	pool := testPool(t)
	cipher := testCipher(t, 1)
	tx := testTx(t, pool)
	ctx := context.Background()

	const (
		orgID       = "c0000000-0000-4000-8000-0000000000d1"
		workspaceID = "c0000000-0000-4000-8000-0000000000d2"
		variableID  = "c0000000-0000-4000-8000-0000000000d3"
	)
	if _, err := tx.Exec(ctx,
		"INSERT INTO organization (id, name) VALUES ($1, 'export-secrets')", orgID); err != nil {
		t.Fatalf("insert organization: %v", err)
	}
	if _, err := tx.Exec(ctx,
		"INSERT INTO workspace (id, name, organization_id) VALUES ($1, 'export-workspace', $2)",
		workspaceID, orgID); err != nil {
		t.Fatalf("insert workspace: %v", err)
	}
	secrets := secretstore.Wrap(store.New(tx), cipher)
	if _, err := secrets.CreateVariable(ctx, store.CreateVariableParams{
		ID: variableID, VariableKey: "token", VariableValue: "s3cr3t-value",
		VariableCategory: "TERRAFORM", Sensitive: true, WorkspaceID: workspaceID,
	}); err != nil {
		t.Fatalf("insert variable: %v", err)
	}

	archive, err := Export(ctx, tx, ExportOptions{})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	archive = restrictToOrganization(t, archive, orgID)
	if archive.SecretEncoding != SecretsEncrypted {
		t.Fatalf("secret encoding = %q", archive.SecretEncoding)
	}
	document, err := json.Marshal(archive)
	if err != nil {
		t.Fatalf("encode archive: %v", err)
	}
	if strings.Contains(string(document), "s3cr3t-value") {
		t.Fatal("archive contains the plaintext secret")
	}

	if _, err := tx.Exec(ctx, "DELETE FROM organization WHERE id = $1", orgID); err != nil {
		t.Fatalf("delete organization: %v", err)
	}
	if report := importArchive(t, tx, archive, cipher); report.Failed() {
		t.Fatalf("import failed: %+v", report)
	}
	restored, err := secrets.GetVariable(ctx, variableID)
	if err != nil {
		t.Fatalf("read restored variable: %v", err)
	}
	if restored.VariableValue != "s3cr3t-value" {
		t.Fatalf("restored value = %q", restored.VariableValue)
	}

	again := importArchive(t, tx, archive, cipher)
	if again.Tables["variable"].Existing != 1 || again.Tables["variable"].Inserted != 0 {
		t.Fatalf("re-import counts = %+v", again.Tables["variable"])
	}
}

func TestExportRedactsSecrets(t *testing.T) {
	pool := testPool(t)
	cipher := testCipher(t, 1)
	tx := testTx(t, pool)
	ctx := context.Background()

	const (
		orgID       = "c0000000-0000-4000-8000-0000000000e1"
		workspaceID = "c0000000-0000-4000-8000-0000000000e2"
		variableID  = "c0000000-0000-4000-8000-0000000000e3"
	)
	if _, err := tx.Exec(ctx,
		"INSERT INTO organization (id, name) VALUES ($1, 'redact-secrets')", orgID); err != nil {
		t.Fatalf("insert organization: %v", err)
	}
	if _, err := tx.Exec(ctx,
		"INSERT INTO workspace (id, name, organization_id) VALUES ($1, 'redact-workspace', $2)",
		workspaceID, orgID); err != nil {
		t.Fatalf("insert workspace: %v", err)
	}
	secrets := secretstore.Wrap(store.New(tx), cipher)
	if _, err := secrets.CreateVariable(ctx, store.CreateVariableParams{
		ID: variableID, VariableKey: "token", VariableValue: "s3cr3t-value",
		VariableCategory: "TERRAFORM", Sensitive: true, WorkspaceID: workspaceID,
	}); err != nil {
		t.Fatalf("insert variable: %v", err)
	}

	archive, err := Export(ctx, tx, ExportOptions{RedactSecrets: true})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if archive.SecretEncoding != SecretsRedacted {
		t.Fatalf("secret encoding = %q", archive.SecretEncoding)
	}
	found := false
	for _, raw := range archive.Tables["variable"] {
		var row struct {
			ID    string `json:"id"`
			Value string `json:"variable_value"`
		}
		if err := json.Unmarshal(raw, &row); err != nil {
			t.Fatalf("decode variable: %v", err)
		}
		if row.ID != variableID {
			continue
		}
		found = true
		if row.Value != "" {
			t.Fatalf("variable_value = %q, want empty", row.Value)
		}
	}
	if !found {
		t.Fatal("exported variable is missing from the archive")
	}
	if report := importArchive(t, tx, archive, nil); report.Failed() {
		t.Fatalf("import redacted archive: %+v", report)
	}
}

func TestImportReportsNaturalKeyConflict(t *testing.T) {
	pool := testPool(t)
	tx := testTx(t, pool)
	archive := readFixture(t)
	if report := importArchive(t, tx, archive, nil); report.Failed() {
		t.Fatalf("seed import failed: %+v", report)
	}

	// Same organization name under another id: the unique index, not the
	// primary key, rejects it.
	document, err := json.Marshal(archive.Tables["organization"][0])
	if err != nil {
		t.Fatalf("encode organization: %v", err)
	}
	var row map[string]any
	if err := json.Unmarshal(document, &row); err != nil {
		t.Fatalf("decode organization: %v", err)
	}
	row["id"] = "c0000000-0000-4000-8000-0000000000f1"
	document, err = json.Marshal(row)
	if err != nil {
		t.Fatalf("encode organization: %v", err)
	}
	archive.Tables["organization"] = []json.RawMessage{document}

	report := importArchive(t, tx, archive, nil)
	if !report.Failed() {
		t.Fatalf("conflicting import reported no failure: %+v", report)
	}
	failures := strings.Join(report.Tables["organization"].Failures, " ")
	if !strings.Contains(failures, "organization_name_uq") {
		t.Fatalf("failures = %q, want the unique index name", failures)
	}
}

func TestImportDryRunReportsMissingReference(t *testing.T) {
	pool := testPool(t)
	tx := testTx(t, pool)
	archive := readFixture(t)
	delete(archive.Tables, "organization")

	report := importArchive(t, tx, archive, nil)
	if !report.Failed() {
		t.Fatalf("report has no failure: %+v", report)
	}
	if report.Tables["project"].Failed == 0 {
		t.Fatalf("project failures = %+v", report.Tables["project"])
	}

	var projects int
	if err := tx.QueryRow(context.Background(),
		"SELECT count(*) FROM project WHERE id = 'c0000000-0000-4000-8000-000000000004'").Scan(&projects); err != nil {
		t.Fatalf("count projects: %v", err)
	}
	if projects != 0 {
		t.Fatalf("dry run wrote %d projects", projects)
	}
}

func TestImportRejectsCiphertextWithoutKeys(t *testing.T) {
	archive := Archive{
		Version:        FormatVersion,
		SecretEncoding: SecretsEncrypted,
		Tables: map[string][]json.RawMessage{
			"variable": {json.RawMessage(`{"id":"v","variable_value":"enc:v1:key:nonce:cipher"}`)},
		},
	}
	if _, err := Import(context.Background(), nil, archive, ImportOptions{}); err == nil ||
		!strings.Contains(err.Error(), "TERRAKUBE_ENCRYPTION_KEYS") {
		t.Fatalf("error = %v, want a missing keyring error", err)
	}

	sealed, err := testCipher(t, 1).Encrypt("variable.variable_value", "value")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	archive.Tables["variable"] = []json.RawMessage{json.RawMessage(`{"id":"v","variable_value":"` + sealed + `"}`)}
	if _, err := Import(context.Background(), nil, archive, ImportOptions{Cipher: testCipher(t, 2)}); err == nil ||
		!strings.Contains(err.Error(), "authentication failed") {
		t.Fatalf("error = %v, want an authentication failure", err)
	}
}

func TestImportRejectsUnknownVersion(t *testing.T) {
	if _, err := Import(context.Background(), nil, Archive{Version: 99}, ImportOptions{}); err == nil {
		t.Fatal("unknown archive version was accepted")
	}
}

// restrictToOrganization trims a whole-database export to the rows a test
// created, so unrelated secrets in the development database are not validated.
func restrictToOrganization(t *testing.T, archive Archive, orgID string) Archive {
	t.Helper()
	values := func(name string) []map[string]json.RawMessage {
		rows := make([]map[string]json.RawMessage, 0, len(archive.Tables[name]))
		for _, raw := range archive.Tables[name] {
			var row map[string]json.RawMessage
			if err := json.Unmarshal(raw, &row); err != nil {
				t.Fatalf("decode %s: %v", name, err)
			}
			rows = append(rows, row)
		}
		return rows
	}
	field := func(row map[string]json.RawMessage, name string) string {
		var value string
		_ = json.Unmarshal(row[name], &value)
		return value
	}
	collect := func(name, matchField, match string, idField string) map[string]bool {
		ids := map[string]bool{}
		for _, row := range values(name) {
			if field(row, matchField) == match {
				ids[field(row, idField)] = true
			}
		}
		return ids
	}

	workspaces := collect("workspace", "organization_id", orgID, "id")
	projects := collect("project", "organization_id", orgID, "id")
	configurations := collect("notification_configuration", "organization_id", orgID, "id")

	filtered := make(map[string][]json.RawMessage, len(archive.Tables))
	for name, rows := range archive.Tables {
		for _, raw := range rows {
			var row map[string]json.RawMessage
			if err := json.Unmarshal(raw, &row); err != nil {
				t.Fatalf("decode %s: %v", name, err)
			}
			keep := false
			switch name {
			case "organization":
				keep = field(row, "id") == orgID
			case "vcs", "ssh", "template", "project", "team", "tag", "globalvar",
				"notification_configuration", "workspace":
				keep = field(row, "organization_id") == orgID
			case "workspacetag", "access", "variable":
				keep = workspaces[field(row, "workspace_id")]
			case "project_access":
				keep = projects[field(row, "project_id")]
			case "notification_trigger", "notification_configuration_template":
				keep = configurations[field(row, "configuration_id")]
			}
			if keep {
				filtered[name] = append(filtered[name], raw)
			}
		}
	}
	archive.Tables = filtered
	return archive
}

func testCipher(t *testing.T, first byte) *secretstore.Cipher {
	t.Helper()
	key := make([]byte, 32)
	for i := range key {
		key[i] = first + byte(i)
	}
	cipher, err := secretstore.NewCipher("test:"+base64.StdEncoding.EncodeToString(key), "test")
	if err != nil {
		t.Fatalf("cipher: %v", err)
	}
	return cipher
}
