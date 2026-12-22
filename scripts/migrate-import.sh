#!/bin/sh
# Restore a bundle from scripts/migrate-export.sh onto a NEW server.
#
#   ./scripts/migrate-import.sh backups/rodent-migration-<ts>.tar
#   ./scripts/migrate-import.sh --force <bundle>   # overwrite existing app data
#
# Run from a fresh clone of this repo. It verifies checksums, installs the
# bundled .env (or checks an existing one has the same N8N_ENCRYPTION_KEY),
# initialises appsdb, restores both
# databases and both volumes, then starts the stack. Do NOT run
# `listmonk --install` on the new server — the dump already holds the schema.
#
# Refuses to touch an existing appsdb volume unless --force is given.
# Nginx Proxy Manager data (if bundled) is extracted to backups/ for you
# to move into place; this script does not manage NPM.
set -eu
cd "$(dirname "$0")/.."
umask 077

FORCE=0
BUNDLE=""
for arg in "$@"; do
  case "$arg" in
    --force) FORCE=1 ;;
    -h|--help) sed -n '2,17p' "$0"; exit 0 ;;
    -*) echo "unknown option: $arg" >&2; exit 2 ;;
    *) BUNDLE="$arg" ;;
  esac
done
[ -n "$BUNDLE" ] && [ -f "$BUNDLE" ] || { echo "usage: $0 [--force] <bundle.tar>" >&2; exit 2; }

COMPOSE="docker compose"
PROJECT="rodent-acoustics"
NAME="$(basename "$BUNDLE" .tar)"
WORK="backups/$NAME"

sha256c() { if command -v sha256sum >/dev/null; then sha256sum -c "$@"; else shasum -a 256 -c "$@"; fi; }
env_val() { sed -n "s/^$1=//p" "$2" | tail -n1; }

echo "→ unpacking and verifying $BUNDLE…"
mkdir -p backups
rm -rf "$WORK"
tar xf "$BUNDLE" -C backups
[ -d "$WORK" ] || { echo "✗ bundle does not contain $NAME/" >&2; exit 1; }
(cd "$WORK" && sha256c --quiet SHA256SUMS)
sed -n '1,20p' "$WORK/MANIFEST.txt"

echo "→ checking .env…"
if [ -f .env ]; then
  old="$(env_val N8N_ENCRYPTION_KEY "$WORK/dot-env")"
  new="$(env_val N8N_ENCRYPTION_KEY .env)"
  if [ "$old" != "$new" ]; then
    echo "✗ .env exists but its N8N_ENCRYPTION_KEY differs from the bundle's." >&2
    echo "  n8n credentials would be unreadable. Remove .env to use the bundled one," >&2
    echo "  or copy the key from $WORK/dot-env." >&2
    exit 1
  fi
  echo "  keeping existing .env (encryption key matches)"
else
  cp "$WORK/dot-env" .env
  echo "  installed bundled .env"
fi

if docker volume inspect "${PROJECT}_apps_pgdata" >/dev/null 2>&1 && [ "$FORCE" -eq 0 ]; then
  echo "✗ volume ${PROJECT}_apps_pgdata already exists on this server." >&2
  echo "  Re-run with --force to overwrite the listmonk/n8n data in it." >&2
  exit 1
fi

# A new node has a new private IP; the old .env's values would be wrong here.
for var in CADDY_BIND TRUSTED_PROXIES; do
  [ -n "$(env_val "$var" .env)" ] || { echo "✗ set $var in .env for this node" >&2; exit 1; }
done
bind_ip="$(env_val CADDY_BIND .env)"; bind_ip="${bind_ip%:*}"
if command -v ip >/dev/null && ! ip -o addr show | grep -qF " $bind_ip/"; then
  echo "✗ CADDY_BIND address $bind_ip is not on this node (still the old server's?)." >&2
  echo "  Set CADDY_BIND to this node's private IP:port in .env, then re-run." >&2
  exit 1
fi
echo "  CADDY_BIND=$(env_val CADDY_BIND .env)  TRUSTED_PROXIES=$(env_val TRUSTED_PROXIES .env)"
echo "  (edit .env and re-run if those are not this node's / the NPM node's addresses)"

echo "→ creating containers and volumes…"
$COMPOSE up --no-start
$COMPOSE up -d --wait appsdb

echo "→ restoring databases…"
for db in listmonk n8n; do
  # postgres-init creates both DBs on a fresh volume; ensure they exist anyway.
  $COMPOSE exec -T appsdb psql -U rodent_apps -d postgres -tAc \
    "SELECT 1 FROM pg_database WHERE datname='$db'" | grep -q 1 \
    || $COMPOSE exec -T appsdb createdb -U rodent_apps "$db"
  $COMPOSE exec -T appsdb pg_restore -U rodent_apps -d "$db" \
    --clean --if-exists --no-owner --exit-on-error < "$WORK/$db.dump"
done

echo "→ restoring listmonk uploads and n8n data…"
for pair in listmonk_uploads:listmonk-uploads n8n_data:n8n-data; do
  vol="${PROJECT}_${pair%%:*}"; file="${pair#*:}.tar.gz"
  docker run --rm -v "$vol":/dst -v "$PWD/$WORK":/in:ro alpine:3.21 \
    sh -c "find /dst -mindepth 1 -delete && tar xzf /in/$file -C /dst"
done

# No-op when versions match; migrates the schema if this server pulled a
# newer listmonk image than the old one ran (see MANIFEST.txt to pin).
echo "→ checking listmonk schema version…"
$COMPOSE run --rm listmonk ./listmonk --upgrade --yes

echo "→ starting the stack…"
$COMPOSE up -d

if [ -f "$WORK/npm.tar.gz" ]; then
  mkdir -p "$WORK/npm"
  tar xzf "$WORK/npm.tar.gz" -C "$WORK/npm"
  NPM_NOTE="
  Nginx Proxy Manager data is in $WORK/npm — stop NPM on this server, copy
  its contents into NPM's directory (data/, letsencrypt/), then start NPM."
fi

rm -f "$WORK/dot-env"
cat <<EOF

✓ restore complete. Unpacked files remain in $WORK (delete when satisfied).
${NPM_NOTE:-}
  Next:
    $COMPOSE ps
    $COMPOSE logs -f n8n listmonk
  Then point DNS at this server (or its NPM) and check
  https://newsletter.<domain>/admin and https://n8n.<domain>.
EOF
