# Import and export

`terrakube-backup` moves the management resources an installation needs into a
fresh database: organizations, VCS connections, SSH keys, templates, projects,
teams, workspaces, tags and workspace tags, workspace and project access,
global and workspace variables, and notification configurations.

The archive is a versioned JSON document (`version: 1`). Each table is an array
of full rows keyed by the same ids the API uses, so an upstream-shaped export
imports without rewriting references.

The command ships in the `terrakube-backup` image as well as in `bin/` after
`make build`. Mount a directory for the archive:

```bash
docker run --rm -v "$PWD:/work" -w /work \
  -e TERRAKUBE_DATABASE_URL -e TERRAKUBE_ENCRYPTION_KEYS \
  ghcr.io/aminbenmansour/terrakube-backup export -out terrakube-backup.json
```

The archive is output in version 1 format. The Helm chart can wrap this export
in an opt-in CronJob (`backup.enabled=true`); see
[deploy/helm/terrakube/README.md](../deploy/helm/terrakube/README.md#backup-cronjob)
and [helm.md](helm.md#backup-and-restore).

## Export

```bash
terrakube-backup export -out terrakube-backup.json
terrakube-backup export -out terrakube-backup.json -redact-secrets
```

The export reads every managed table in one repeatable-read transaction.

Secret columns (`variable_value`, VCS tokens and keys, SSH private keys,
notification signing secrets) travel as the at-rest ciphertext, never as
plaintext. The importing instance must therefore have a keyring that can open
them; `TERRAKUBE_ENCRYPTION_KEYS` must contain the exporting instance's keys.

`-redact-secrets` blanks those columns instead. Use it for a shareable archive,
a fixture or a different keyring. Variable values are blanked too, including
non-sensitive ones, because every variable value is encrypted at rest.

With encryption disabled (`TERRAKUBE_ENCRYPTION_KEYS` unset) export refuses to
run unless `-redact-secrets` is passed.

## PostgreSQL and object storage snapshots

`scripts/backup.sh` and `scripts/restore.sh` take a physical snapshot: a
custom-format `pg_dump` plus the object storage bucket or directory, with
checksums and row/object counts in `manifest.txt`.

```bash
export TERRAKUBE_DATABASE_URL='postgres://terrakube@localhost:5432/terrakube?sslmode=disable'
export TERRAKUBE_STORAGE_TYPE=local
export TERRAKUBE_STORAGE_LOCAL_PATH=/var/lib/terrakube

./scripts/backup.sh /backups/2026-01-01
./scripts/restore.sh /backups/2026-01-01 --force
```

The backup verifies the dump and every checksum before it succeeds. The restore
refuses to run without `--force`, replaces all tables and objects, and fails if
a table's row count differs from the manifest. It needs `pg_dump`, `pg_restore`,
`psql`, `sha256sum` and, for S3, the `aws` CLI.

Use this for disaster recovery of the same instance. Use the JSON archive above
to move management resources into a different instance or keyring.

## Import

```bash
terrakube-backup import -in terrakube-backup.json -dry-run
terrakube-backup import -in terrakube-backup.json
```

Import inserts rows in dependency order. It does not overwrite existing rows:

- a row whose primary key is already present counts as `existing`;
- a row that violates another unique index is reported as a conflict;
- a row with a missing foreign key is reported as a failed row;
- columns and tables this database does not know are ignored, so an archive
  from a newer instance still imports the common subset.

`-dry-run` performs the whole import and rolls back, reporting per-table
inserted, existing and failed counts plus each failure. Without it, any failed
row rolls the entire import back: either the archive applies completely or not
at all. Re-running a successful import is therefore safe.

Before writing, import verifies that every encrypted secret can be opened with
the configured keyring. A mismatched keyring fails before any row is written,
with the table and column that could not be decrypted.

## Limitations

- Jobs, state, run history, modules, providers, policies and personal access
  tokens are not exported. State lives in object storage; copy it separately.
- The archive contains no plaintext secrets, but ciphertext plus the keyring is
  as sensitive as the secrets themselves. Store it accordingly.
- Import is idempotent by id, not a synchronisation: changes made after an
  export are not pushed by re-importing.
- Natural-key conflicts are reported, not merged or remapped.
