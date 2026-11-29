// Command backup exports management resources to a JSON archive and imports
// them into another database. Secrets travel as at-rest ciphertext, so the
// importing instance needs a keyring that can open them.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aminbenmansour/terrakube-go/internal/backup"
	"github.com/aminbenmansour/terrakube-go/internal/config"
	"github.com/aminbenmansour/terrakube-go/internal/db"
	"github.com/aminbenmansour/terrakube-go/internal/logging"
	"github.com/aminbenmansour/terrakube-go/internal/secretstore"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "terrakube-backup: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: terrakube-backup export|import [flags]")
	}
	switch args[0] {
	case "export":
		return runExport(args[1:])
	case "import":
		return runImport(args[1:])
	default:
		return fmt.Errorf("unknown command %q, want export or import", args[0])
	}
}

func runExport(args []string) error {
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	out := flags.String("out", "", "archive path to write")
	redact := flags.Bool("redact-secrets", false, "blank every secret column instead of exporting ciphertext")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("export needs -out")
	}

	cipher, pool, err := connect()
	if err != nil {
		return err
	}
	defer pool.Close()
	if !*redact && cipher == nil {
		return errors.New("secret encryption is disabled: pass -redact-secrets or set TERRAKUBE_ENCRYPTION_KEYS")
	}

	ctx := context.Background()
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	archive, err := backup.Export(ctx, tx, backup.ExportOptions{RedactSecrets: *redact})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}

	if err := writeArchive(*out, archive); err != nil {
		return err
	}
	slog.Info("export complete", "path", *out, "tables", len(archive.Tables),
		"secret_encoding", archive.SecretEncoding)
	return nil
}

func runImport(args []string) error {
	flags := flag.NewFlagSet("import", flag.ContinueOnError)
	in := flags.String("in", "", "archive path to read")
	dryRun := flags.Bool("dry-run", false, "report what would happen and roll back")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *in == "" {
		return errors.New("import needs -in")
	}

	archive, err := readArchive(*in)
	if err != nil {
		return err
	}
	cipher, pool, err := connect()
	if err != nil {
		return err
	}
	defer pool.Close()

	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	report, err := backup.Import(ctx, tx, archive, backup.ImportOptions{Cipher: cipher})
	if err != nil {
		return err
	}
	logReport(report)
	if *dryRun {
		slog.Info("dry run complete, rolled back")
		return nil
	}
	if report.Failed() {
		return errors.New("import failed, rolled back")
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	slog.Info("import complete", "path", *in)
	return nil
}

func connect() (*secretstore.Cipher, *pgxpool.Pool, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, err
	}
	slog.SetDefault(logging.New(cfg.LogLevel, cfg.Env))
	cipher, err := secretstore.NewCipher(cfg.EncryptionKeys, cfg.EncryptionActiveKey)
	if err != nil {
		return nil, nil, err
	}
	pool, err := db.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return nil, nil, err
	}
	return cipher, pool, nil
}

func writeArchive(path string, archive backup.Archive) error {
	document, err := json.MarshalIndent(archive, "", "  ")
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".backup-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if _, err := temp.Write(append(document, '\n')); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func readArchive(path string) (backup.Archive, error) {
	document, err := os.ReadFile(path)
	if err != nil {
		return backup.Archive{}, err
	}
	var archive backup.Archive
	if err := json.Unmarshal(document, &archive); err != nil {
		return backup.Archive{}, fmt.Errorf("decode %s: %w", path, err)
	}
	return archive, nil
}

func logReport(report backup.Report) {
	tables := make([]string, 0, len(report.Tables))
	for name := range report.Tables {
		tables = append(tables, name)
	}
	sort.Strings(tables)
	for _, name := range tables {
		table := report.Tables[name]
		if table.Inserted == 0 && table.Existing == 0 && table.Failed == 0 {
			continue
		}
		slog.Info("table", "name", name, "inserted", table.Inserted,
			"existing", table.Existing, "failed", table.Failed)
		for _, failure := range table.Failures {
			slog.Warn("row failed", "name", name, "error", failure)
		}
	}
	if report.IgnoredKeys > 0 {
		slog.Warn("ignored keys or tables this database does not have", "count", report.IgnoredKeys)
	}
}
