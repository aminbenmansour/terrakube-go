#!/usr/bin/env bash
#
# Restore a backup made by scripts/backup.sh and verify the result.
#
#   ./scripts/restore.sh /backups/2026-01-01 --force
#
# Restoring replaces every table and every stored object. Run it against an
# empty database or a stack that is safe to overwrite; the --force flag (or
# RESTORE_FORCE=1) is the confirmation.
set -euo pipefail

DIR=${1:?usage: restore.sh BACKUP_DIR --force}
if [[ ${2:-} != --force && ${RESTORE_FORCE:-} != 1 ]]; then
  echo "refusing to overwrite the database and storage without --force" >&2
  exit 2
fi
: "${TERRAKUBE_DATABASE_URL:?TERRAKUBE_DATABASE_URL is required}"
STORAGE_TYPE=${TERRAKUBE_STORAGE_TYPE:-local}

for tool in pg_restore psql sha256sum; do
  command -v "$tool" >/dev/null || { echo "$tool is required" >&2; exit 1; }
done
[[ -f "$DIR/db.dump" && -f "$DIR/manifest.txt" ]] || { echo "$DIR is not a backup" >&2; exit 1; }
(cd "$DIR" && sha256sum -c --quiet SHA256SUMS)

echo "--- database"
pg_restore --clean --if-exists --no-owner --no-privileges \
  --dbname "$TERRAKUBE_DATABASE_URL" "$DIR/db.dump"

echo "--- object storage ($STORAGE_TYPE)"
case "$STORAGE_TYPE" in
  s3)
    command -v aws >/dev/null || { echo "aws is required for s3 storage" >&2; exit 1; }
    : "${TERRAKUBE_STORAGE_S3_BUCKET:?TERRAKUBE_STORAGE_S3_BUCKET is required}"
    endpoint_args=()
    if [[ -n "${TERRAKUBE_STORAGE_S3_ENDPOINT:-}" ]]; then
      endpoint_args=(--endpoint-url "$TERRAKUBE_STORAGE_S3_ENDPOINT")
    fi
    aws "${endpoint_args[@]}" s3 sync "$DIR/storage" "s3://${TERRAKUBE_STORAGE_S3_BUCKET}" \
      --delete --only-show-errors
    ;;
  local)
    : "${TERRAKUBE_STORAGE_LOCAL_PATH:?TERRAKUBE_STORAGE_LOCAL_PATH is required}"
    find "$TERRAKUBE_STORAGE_LOCAL_PATH" -mindepth 1 -delete
    tar -C "$TERRAKUBE_STORAGE_LOCAL_PATH" -xzf "$DIR/storage.tgz"
    ;;
  *)
    echo "unknown TERRAKUBE_STORAGE_TYPE $STORAGE_TYPE" >&2
    exit 1
    ;;
esac

echo "--- verify"
for line in $(cat "$DIR/manifest.txt"); do
  [[ $line == objects=* ]] && continue
  table=${line%%=*}
  want=${line#*=}
  got=$(psql "$TERRAKUBE_DATABASE_URL" -Atc "select count(*) from $table")
  if [[ $got != "$want" ]]; then
    echo "FAIL: $table has $got rows, backup had $want" >&2
    exit 1
  fi
  echo "ok: $table $got"
done
echo "restore complete"
