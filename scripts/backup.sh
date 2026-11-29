#!/usr/bin/env bash
#
# Back up PostgreSQL and object storage into a directory, then verify the copy.
#
#   TERRAKUBE_DATABASE_URL=... TERRAKUBE_STORAGE_TYPE=s3 \
#   TERRAKUBE_STORAGE_S3_BUCKET=terrakube ... ./scripts/backup.sh /backups/2026-01-01
#
# Needs pg_dump, psql and sha256sum; S3 also needs the aws CLI and local storage
# needs tar. Run it from a host or image that has those, or with a matching
# PostgreSQL client major version.
set -euo pipefail

DIR=${1:-backup-$(date -u +%Y%m%dT%H%M%SZ)}
: "${TERRAKUBE_DATABASE_URL:?TERRAKUBE_DATABASE_URL is required}"
STORAGE_TYPE=${TERRAKUBE_STORAGE_TYPE:-local}

for tool in pg_dump pg_restore psql sha256sum; do
  command -v "$tool" >/dev/null || { echo "$tool is required" >&2; exit 1; }
done

mkdir -p "$DIR/storage"

echo "--- database"
pg_dump "$TERRAKUBE_DATABASE_URL" --format=custom --file="$DIR/db.dump"
pg_restore --list "$DIR/db.dump" >/dev/null

echo "--- object storage ($STORAGE_TYPE)"
case "$STORAGE_TYPE" in
  s3)
    command -v aws >/dev/null || { echo "aws is required for s3 storage" >&2; exit 1; }
    : "${TERRAKUBE_STORAGE_S3_BUCKET:?TERRAKUBE_STORAGE_S3_BUCKET is required}"
    endpoint_args=()
    if [[ -n "${TERRAKUBE_STORAGE_S3_ENDPOINT:-}" ]]; then
      endpoint_args=(--endpoint-url "$TERRAKUBE_STORAGE_S3_ENDPOINT")
    fi
    aws "${endpoint_args[@]}" s3 sync "s3://${TERRAKUBE_STORAGE_S3_BUCKET}" "$DIR/storage" --only-show-errors
    objects=$(find "$DIR/storage" -type f | wc -l)
    ;;
  local)
    : "${TERRAKUBE_STORAGE_LOCAL_PATH:?TERRAKUBE_STORAGE_LOCAL_PATH is required}"
    tar -C "$TERRAKUBE_STORAGE_LOCAL_PATH" -czf "$DIR/storage.tgz" .
    objects=$(tar -tzf "$DIR/storage.tgz" | grep -vc '/$')
    ;;
  *)
    echo "unknown TERRAKUBE_STORAGE_TYPE $STORAGE_TYPE" >&2
    exit 1
    ;;
esac

echo "--- manifest"
{
  echo "objects=$objects"
  for table in schema_migrations organization project workspace variable; do
    printf '%s=%s\n' "$table" "$(psql "$TERRAKUBE_DATABASE_URL" -Atc "select count(*) from $table")"
  done
} >"$DIR/manifest.txt"
cat "$DIR/manifest.txt"

echo "--- verify"
(
  cd "$DIR"
  find . -type f ! -name SHA256SUMS -exec sha256sum {} + | sed 's|\./||' >SHA256SUMS
  sha256sum -c --quiet SHA256SUMS
)
pg_restore --list "$DIR/db.dump" >/dev/null
echo "backup written to $DIR"
