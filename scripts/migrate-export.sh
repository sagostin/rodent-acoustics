#!/bin/sh
# Export everything listmonk and n8n need to move to a new server, as ONE
# bundle file: both database dumps, the listmonk uploads and n8n data
# volumes, the root .env (incl. N8N_ENCRYPTION_KEY), image versions and
# checksums. Optionally includes Nginx Proxy Manager's data directory.
#
#   ./scripts/migrate-export.sh                 # apps paused while exporting
#   ./scripts/migrate-export.sh --keep-stopped  # leave listmonk/n8n stopped
#   NPM_DIR=/opt/npm ./scripts/migrate-export.sh  # also bundle NPM data
#
# listmonk and n8n are stopped during the export so the dumps and volume
# archives are a consistent snapshot (appsdb keeps running). Use
# --keep-stopped for the final cutover export, so nothing new is written
# on the old server after the snapshot.
#
# Output: backups/rodent-migration-<timestamp>.tar (mode 600). It contains
# SECRETS (.env) — move it with scp/rsync, never via a public location.
# Restore on the new server with scripts/migrate-import.sh.
set -eu
cd "$(dirname "$0")/.."
umask 077

KEEP_STOPPED=0
for arg in "$@"; do
  case "$arg" in
    --keep-stopped) KEEP_STOPPED=1 ;;
    -h|--help) sed -n '2,20p' "$0"; exit 0 ;;
    *) echo "unknown option: $arg" >&2; exit 2 ;;
  esac
done

COMPOSE="docker compose"
PROJECT="rodent-acoustics"
STAMP="$(date +%Y%m%d-%H%M%S)"
NAME="rodent-migration-$STAMP"
WORK="backups/$NAME"
BUNDLE="backups/$NAME.tar"

sha256() { if command -v sha256sum >/dev/null; then sha256sum "$@"; else shasum -a 256 "$@"; fi; }

[ -f .env ] || { echo "✗ no .env here — run from the deployed checkout" >&2; exit 1; }
if [ -z "$($COMPOSE ps -q --status running appsdb)" ]; then
  echo "✗ appsdb is not running — start it with: $COMPOSE up -d appsdb" >&2
  exit 1
fi
if [ -n "${NPM_DIR:-}" ] && [ ! -d "$NPM_DIR" ]; then
  echo "✗ NPM_DIR=$NPM_DIR is not a directory" >&2; exit 1
fi

mkdir -p "$WORK"

echo "→ recording image versions…"
{
  echo "created:  $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "host:     $(hostname)"
  echo "git:      $(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
  echo
  echo "# service  image  digest"
  for svc in appsdb listmonk n8n caddy; do
    cid="$($COMPOSE ps -aq "$svc" 2>/dev/null | head -n1)"
    [ -n "$cid" ] || continue
    img="$(docker inspect --format '{{.Config.Image}}' "$cid")"
    digest="$(docker image inspect --format '{{join .RepoDigests " "}}' \
      "$(docker inspect --format '{{.Image}}' "$cid")" 2>/dev/null || true)"
    echo "$svc  $img  ${digest:-unknown}"
  done
  echo
  echo "listmonk: $($COMPOSE exec -T listmonk ./listmonk --version 2>/dev/null | head -n1 || echo unknown)"
  echo "n8n:      $($COMPOSE exec -T n8n n8n --version 2>/dev/null | head -n1 || echo unknown)"
} > "$WORK/MANIFEST.txt"

# Restart the apps if anything fails after we stop them (unless asked not to).
restart_apps() {
  if [ "$KEEP_STOPPED" -eq 0 ]; then
    echo "→ restarting listmonk and n8n…"
    $COMPOSE start listmonk n8n >/dev/null
  fi
}
trap restart_apps EXIT

echo "→ stopping listmonk and n8n for a consistent snapshot…"
$COMPOSE stop listmonk n8n >/dev/null

echo "→ dumping databases…"
for db in listmonk n8n; do
  $COMPOSE exec -T appsdb pg_dump -U rodent_apps -Fc "$db" > "$WORK/$db.dump"
  # pg_restore --list fails on a truncated or corrupt dump.
  $COMPOSE exec -T appsdb pg_restore --list < "$WORK/$db.dump" >/dev/null
done

echo "→ archiving listmonk uploads and n8n data…"
for pair in listmonk_uploads:listmonk-uploads n8n_data:n8n-data; do
  vol="${PROJECT}_${pair%%:*}"; file="${pair#*:}.tar.gz"
  docker volume inspect "$vol" >/dev/null
  docker run --rm -v "$vol":/src:ro -v "$PWD/$WORK":/out \
    alpine:3.21 tar czf "/out/$file" -C /src .
done

trap - EXIT
restart_apps

echo "→ copying .env…"
cp .env "$WORK/dot-env"

if [ -n "${NPM_DIR:-}" ]; then
  echo "→ archiving Nginx Proxy Manager data from $NPM_DIR…"
  # Includes its database and letsencrypt certs. Needs root if NPM owns them.
  tar czf "$WORK/npm.tar.gz" -C "$NPM_DIR" .
fi

echo "→ writing checksums and bundle…"
(cd "$WORK" && sha256 -- * > SHA256SUMS)
tar cf "$BUNDLE" -C backups "$NAME"
chmod 600 "$BUNDLE"
rm -rf "$WORK"

echo
cat <<EOF
✓ bundle written: $BUNDLE ($(du -h "$BUNDLE" | cut -f1))

  It contains secrets (.env). Copy it to the new server, e.g.:
    scp $BUNDLE newhost:/opt/rodent-acoustics/backups/
  then on the new server:
    ./scripts/migrate-import.sh backups/$NAME.tar
EOF
[ "$KEEP_STOPPED" -eq 1 ] && echo "
  listmonk and n8n are STOPPED here. Start them again with:
    $COMPOSE start listmonk n8n"
exit 0
