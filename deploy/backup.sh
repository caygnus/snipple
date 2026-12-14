#!/usr/bin/env bash
set -euo pipefail

: "${SNIPPLE_MIGRATE_DATABASE_URL:?run under infisical so the owner connection string is set}"
dest="${1:?usage: backup.sh <rclone-remote:bucket>}"
retention="${BACKUP_RETENTION:-30d}"

url="$SNIPPLE_MIGRATE_DATABASE_URL"
major=$(docker run --rm postgres:17 psql "$url" -tAc 'show server_version_num' | cut -c1-2)
pg="postgres:${major}"
day=$(date -u +%F)

docker run --rm "$pg" pg_dump "$url" -Fc -n app -T app.goose_db_version | rclone rcat "$dest/app-$day.dump"
docker run --rm "$pg" pg_dump "$url" -Fc --data-only -t auth.users | rclone rcat "$dest/auth-users-$day.dump"

rclone delete --min-age "$retention" "$dest"
