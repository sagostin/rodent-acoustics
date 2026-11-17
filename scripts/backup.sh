#!/bin/sh
# Back up the supporting apps: the listmonk and n8n database dumps plus
# the listmonk uploads and n8n data volumes.
#
#   ./scripts/backup.sh
#
# Writes timestamped files into backups/ and keeps the newest 14 of each.
# Run on the server where docker-compose.yml lives (e.g. via cron —
# see docs/deployment.md). Restore steps are in docs/deployment.md too.
set -eu
cd "$(dirname "$0")/.."

COMPOSE="docker compose"
STAMP="$(date +%Y%m%d-%H%M%S)"
OUT="backups/$STAMP"
mkdir -p "$OUT"

echo "→ dumping apps databases…"
for db in listmonk n8n; do
  $COMPOSE exec -T appsdb pg_dump -U rodent_apps -Fc "$db" > "$OUT/$db.dump"
done

echo "→ archiving listmonk uploads…"
docker run --rm \
  -v rodent-acoustics_listmonk_uploads:/uploads:ro \
  -v "$PWD/$OUT":/out \
  alpine:3.21 tar czf /out/listmonk-uploads.tar.gz -C /uploads .

echo "→ archiving n8n data…"
docker run --rm \
  -v rodent-acoustics_n8n_data:/n8n:ro \
  -v "$PWD/$OUT":/out \
  alpine:3.21 tar czf /out/n8n-data.tar.gz -C /n8n .

echo "→ pruning old backups (keeping newest 14)…"
ls -1dt backups/*/ | tail -n +15 | xargs rm -rf 2>/dev/null || true

echo "✓ backup written to $OUT"
