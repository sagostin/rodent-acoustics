#!/bin/sh
# Back up the production stack: Postgres dumps (site + the three apps'
# databases) plus the uploads/, listmonk and n8n volumes.
#
#   ./scripts/backup.sh
#
# Writes timestamped files into backups/ and keeps the newest 14 of each.
# Run on the server where docker-compose.prod.yml lives (e.g. via cron —
# see docs/deployment.md). Restore steps are in docs/deployment.md too.
set -eu
cd "$(dirname "$0")/.."

COMPOSE="docker compose -f docker-compose.prod.yml --env-file .env.prod"
STAMP="$(date +%Y%m%d-%H%M%S)"
OUT="backups/$STAMP"
mkdir -p "$OUT"

echo "→ dumping site database…"
$COMPOSE exec -T db pg_dump -U rodent -Fc rodent_acoustics > "$OUT/rodent_acoustics.dump"

echo "→ dumping apps databases…"
for db in hi-events listmonk n8n; do
  $COMPOSE exec -T appsdb pg_dump -U rodent_apps -Fc "$db" > "$OUT/$db.dump"
done

echo "→ archiving uploads…"
docker run --rm \
  -v rodent-acoustics-prod_uploads:/uploads:ro \
  -v "$PWD/$OUT":/out \
  alpine:3.21 tar czf /out/uploads.tar.gz -C /uploads .

echo "→ archiving listmonk uploads…"
docker run --rm \
  -v rodent-acoustics-prod_listmonk_uploads:/uploads:ro \
  -v "$PWD/$OUT":/out \
  alpine:3.21 tar czf /out/listmonk-uploads.tar.gz -C /uploads .

echo "→ archiving n8n data…"
docker run --rm \
  -v rodent-acoustics-prod_n8n_data:/n8n:ro \
  -v "$PWD/$OUT":/out \
  alpine:3.21 tar czf /out/n8n-data.tar.gz -C /n8n .

echo "→ pruning old backups (keeping newest 14)…"
ls -1dt backups/*/ | tail -n +15 | xargs rm -rf 2>/dev/null || true

echo "✓ backup written to $OUT"
