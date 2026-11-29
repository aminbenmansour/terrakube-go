// Package backup exports the management resources an existing installation
// needs to keep working, and imports them into a fresh database.
//
// The archive is a versioned JSON document of full table rows. Import inserts
// rows in dependency order, skips rows that already exist and rolls back as a
// whole when a row fails, so a re-import never duplicates or half-applies.
package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/aminbenmansour/terrakube-go/internal/secretstore"
)

// FormatVersion is the archive layout this package reads and writes.
const FormatVersion = 1

// Secret encodings. Encrypted values are the at-rest ciphertext, so the
// archive never holds plaintext secrets; importing it needs a keyring that can
// open them. Redacted archives have every secret column blanked.
const (
	SecretsEncrypted = "encrypted"
	SecretsRedacted  = "redacted"
)

// Archive is the versioned document written by Export and read by Import.
type Archive struct {
	Version        int                          `json:"version"`
	GeneratedAt    time.Time                    `json:"generated_at"`
	SecretEncoding string                       `json:"secret_encoding"`
	Tables         map[string][]json.RawMessage `json:"tables"`
}

type tableSpec struct {
	name string
	// secretColumns maps a column to its AEAD additional data, which
	// secretstore derives as "<table>.<column>".
	secretColumns map[string]string
}

// tables is the export order and the import dependency order.
var tables = []tableSpec{
	{name: "organization"},
	{name: "vcs", secretColumns: map[string]string{
		"client_secret": "vcs.client_secret", "access_token": "vcs.access_token",
		"refresh_token": "vcs.refresh_token", "private_key": "vcs.private_key",
	}},
	{name: "ssh", secretColumns: map[string]string{"private_key": "ssh.private_key"}},
	{name: "template"},
	{name: "project"},
	{name: "team"},
	{name: "workspace"},
	{name: "tag"},
	{name: "workspacetag"},
	{name: "access"},
	{name: "project_access"},
	{name: "globalvar", secretColumns: map[string]string{"variable_value": "globalvar.variable_value"}},
	{name: "variable", secretColumns: map[string]string{"variable_value": "variable.variable_value"}},
	{name: "notification_configuration", secretColumns: map[string]string{
		"signing_secret": "notification_configuration.signing_secret",
	}},
	{name: "notification_trigger"},
	{name: "notification_configuration_template"},
}

func tableSpecs() map[string]tableSpec {
	specs := make(map[string]tableSpec, len(tables))
	for _, spec := range tables {
		specs[spec.name] = spec
	}
	return specs
}

// ExportOptions controls what the archive contains.
type ExportOptions struct {
	// RedactSecrets blanks every secret column. Without it the archive carries
	// the at-rest ciphertext.
	RedactSecrets bool
}

// Export reads every managed table in one repeatable-read transaction.
func Export(ctx context.Context, tx pgx.Tx, opts ExportOptions) (Archive, error) {
	archive := Archive{
		Version:        FormatVersion,
		GeneratedAt:    time.Now().UTC(),
		SecretEncoding: SecretsEncrypted,
		Tables:         make(map[string][]json.RawMessage, len(tables)),
	}
	if opts.RedactSecrets {
		archive.SecretEncoding = SecretsRedacted
	}

	for _, spec := range tables {
		rows, err := tx.Query(ctx,
			"SELECT COALESCE(json_agg(row_to_json(t)), '[]'::json) FROM (SELECT * FROM "+
				pgx.Identifier{spec.name}.Sanitize()+") t")
		if err != nil {
			return Archive{}, fmt.Errorf("export %s: %w", spec.name, err)
		}
		var document []byte
		if rows.Next() {
			if err := rows.Scan(&document); err != nil {
				rows.Close()
				return Archive{}, fmt.Errorf("export %s: %w", spec.name, err)
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return Archive{}, fmt.Errorf("export %s: %w", spec.name, err)
		}

		var values []map[string]json.RawMessage
		if err := json.Unmarshal(document, &values); err != nil {
			return Archive{}, fmt.Errorf("export %s: decode rows: %w", spec.name, err)
		}
		encoded := make([]json.RawMessage, 0, len(values))
		for _, value := range values {
			if opts.RedactSecrets {
				for column := range spec.secretColumns {
					if _, ok := value[column]; ok {
						value[column] = json.RawMessage(`""`)
					}
				}
			}
			row, err := json.Marshal(value)
			if err != nil {
				return Archive{}, fmt.Errorf("export %s: encode row: %w", spec.name, err)
			}
			encoded = append(encoded, row)
		}
		archive.Tables[spec.name] = encoded
	}
	return archive, nil
}

// ImportOptions controls an import run.
type ImportOptions struct {
	// Cipher opens encrypted secret columns. Nil accepts only plaintext or
	// redacted secrets.
	Cipher *secretstore.Cipher
}

// TableReport counts what happened to one table.
type TableReport struct {
	Inserted int      `json:"inserted"`
	Existing int      `json:"existing"`
	Failed   int      `json:"failed"`
	Failures []string `json:"failures,omitempty"`
}

// Report is the per-table result of an import.
type Report struct {
	Tables      map[string]TableReport `json:"tables"`
	IgnoredKeys int                    `json:"ignored_keys"`
}

// Failed reports whether any row could not be inserted.
func (r Report) Failed() bool {
	for _, table := range r.Tables {
		if table.Failed > 0 {
			return true
		}
	}
	return false
}

// Import inserts archive rows in dependency order. Rows already present are
// counted as existing; a row that fails (missing reference, bad type) is
// recorded and the rest of the archive is still attempted. The caller decides
// whether to commit.
func Import(ctx context.Context, tx pgx.Tx, archive Archive, opts ImportOptions) (Report, error) {
	if archive.Version != FormatVersion {
		return Report{}, fmt.Errorf("archive version %d is not supported, want %d", archive.Version, FormatVersion)
	}
	if err := validateSecrets(archive, opts.Cipher); err != nil {
		return Report{}, err
	}

	report := Report{Tables: make(map[string]TableReport, len(tables))}
	specs := tableSpecs()
	for _, spec := range tables {
		rows := archive.Tables[spec.name]
		columns, err := tableColumns(ctx, tx, spec.name)
		if err != nil {
			return Report{}, err
		}
		primaryKey, err := tablePrimaryKey(ctx, tx, spec.name)
		if err != nil {
			return Report{}, err
		}
		tableReport := TableReport{}
		for _, raw := range rows {
			inserted, ignored, failure := importRow(ctx, tx, spec.name, columns, primaryKey, raw)
			report.IgnoredKeys += ignored
			switch {
			case failure != "":
				tableReport.Failed++
				tableReport.Failures = append(tableReport.Failures, failure)
			case inserted:
				tableReport.Inserted++
			default:
				tableReport.Existing++
			}
		}
		report.Tables[spec.name] = tableReport
	}
	for name := range archive.Tables {
		if _, known := specs[name]; !known {
			report.IgnoredKeys++
		}
	}
	return report, nil
}

// importRow returns whether the row was inserted, how many keys were not
// columns of this database, and a failure message.
func importRow(ctx context.Context, tx pgx.Tx, table string, columns map[string]bool, primaryKey string, raw json.RawMessage) (bool, int, string) {
	var values map[string]json.RawMessage
	if err := json.Unmarshal(raw, &values); err != nil {
		return false, 0, "decode row: " + err.Error()
	}
	names := make([]string, 0, len(values))
	ignored := 0
	for name := range values {
		if columns[name] {
			names = append(names, name)
			continue
		}
		ignored++
	}
	if len(names) == 0 {
		return false, ignored, "row has no columns this database knows"
	}
	sort.Strings(names)

	quoted := make([]string, 0, len(names))
	for _, name := range names {
		quoted = append(quoted, pgx.Identifier{name}.Sanitize())
	}
	statement := "INSERT INTO " + pgx.Identifier{table}.Sanitize() +
		" (" + strings.Join(quoted, ", ") + ")" +
		" SELECT " + strings.Join(quoted, ", ") +
		" FROM json_populate_record(NULL::" + pgx.Identifier{table}.Sanitize() + ", $1::json)"

	if _, err := tx.Exec(ctx, "SAVEPOINT backup_row"); err != nil {
		return false, ignored, "savepoint: " + err.Error()
	}
	tag, err := tx.Exec(ctx, statement, string(raw))
	if err != nil {
		_, _ = tx.Exec(ctx, "ROLLBACK TO SAVEPOINT backup_row")
		_, _ = tx.Exec(ctx, "RELEASE SAVEPOINT backup_row")
		// A unique violation means the row is already there, possibly under
		// another id. Deferrable constraints rule out ON CONFLICT, so classify
		// the error instead.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if pgErr.ConstraintName == primaryKey {
				return false, ignored, ""
			}
			return false, ignored, table + ": conflicts with an existing row on " + pgErr.ConstraintName
		}
		return false, ignored, table + ": " + err.Error()
	}
	if _, err := tx.Exec(ctx, "RELEASE SAVEPOINT backup_row"); err != nil {
		return false, ignored, "release savepoint: " + err.Error()
	}
	return tag.RowsAffected() == 1, ignored, ""
}

func tablePrimaryKey(ctx context.Context, tx pgx.Tx, table string) (string, error) {
	var name string
	err := tx.QueryRow(ctx,
		`SELECT conname FROM pg_constraint
		 WHERE conrelid = to_regclass($1) AND contype = 'p'`, table).Scan(&name)
	if err != nil {
		return "", fmt.Errorf("primary key for %s: %w", table, err)
	}
	return name, nil
}

func tableColumns(ctx context.Context, tx pgx.Tx, table string) (map[string]bool, error) {
	rows, err := tx.Query(ctx,
		`SELECT column_name FROM information_schema.columns
		 WHERE table_schema = current_schema() AND table_name = $1`, table)
	if err != nil {
		return nil, fmt.Errorf("columns for %s: %w", table, err)
	}
	defer rows.Close()
	columns := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("columns for %s: %w", table, err)
		}
		columns[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("columns for %s: %w", table, err)
	}
	if len(columns) == 0 {
		return nil, fmt.Errorf("table %s does not exist", table)
	}
	return columns, nil
}

// validateSecrets refuses an archive whose ciphertext this instance cannot
// open, rather than importing values that will fail to decrypt later.
func validateSecrets(archive Archive, cipher *secretstore.Cipher) error {
	switch archive.SecretEncoding {
	case SecretsRedacted:
		return nil
	case SecretsEncrypted:
	default:
		return fmt.Errorf("unknown secret encoding %q", archive.SecretEncoding)
	}

	specs := tableSpecs()
	for name, rows := range archive.Tables {
		spec, known := specs[name]
		if !known {
			continue
		}
		for _, raw := range rows {
			var values map[string]json.RawMessage
			if err := json.Unmarshal(raw, &values); err != nil {
				return fmt.Errorf("%s: decode row: %w", name, err)
			}
			for column, aad := range spec.secretColumns {
				encoded, ok := values[column]
				if !ok {
					continue
				}
				var value string
				if err := json.Unmarshal(encoded, &value); err != nil {
					return fmt.Errorf("%s.%s: secret is not a string", name, column)
				}
				if !strings.HasPrefix(value, "enc:v1:") {
					continue
				}
				if cipher == nil {
					return errors.New("archive contains encrypted secrets but TERRAKUBE_ENCRYPTION_KEYS is not set")
				}
				if _, err := cipher.Decrypt(aad, value); err != nil {
					return fmt.Errorf("%s.%s: %w; export with the matching keyring or --redact-secrets", name, column, err)
				}
			}
		}
	}
	return nil
}
