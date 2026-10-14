#!/bin/sh
# Back up the production stack: Postgres dump + uploads/ archive.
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

echo "→ dumping postgres…"
$COMPOSE exec -T db pg_dump -U rodent -Fc rodent_acoustics > "$OUT/rodent_acoustics.dump"

echo "→ archiving uploads…"
docker run --rm \
  -v rodent-acoustics-prod_uploads:/uploads:ro \
  -v "$PWD/$OUT":/out \
  alpine:3.21 tar czf /out/uploads.tar.gz -C /uploads .

echo "→ pruning old backups (keeping newest 14)…"
ls -1dt backups/*/ | tail -n +15 | xargs rm -rf 2>/dev/null || true

echo "✓ backup written to $OUT"
