# AGENTS.md

## What this is

rodentacoustics.ca is a hand-written static site served directly by Caddy
from `new-site/`. There is no active frontend build, Go API, site database,
or admin portal. Read `docs/architecture.md` for the routing contract and
`docs/deployment.md` for operations.

`old-site/` is the archived Vue 3 + Go/Postgres application, including its
original documentation and build scripts. It is reference material, not part
of the active Compose stack. Its historical instructions are scoped by
`old-site/AGENTS.md`.

`other-apps/` remains active: listmonk and n8n run in the same Compose
project on `newsletter.` and `n8n.` subdomains. hi.events runs separately.

## Commands

```sh
# Local static preview
python3 -m http.server 8000 --directory new-site

# Validate the active Compose model
docker compose config

# Production stack (Caddy + listmonk/n8n + apps Postgres)
docker compose up -d

# Back up only the supporting apps' databases and volumes
./scripts/backup.sh
```

## Hard rules

- **`new-site/` is the active document root.** Keep it build-free and deploy
  its files through the read-only Caddy mount.
- **`initial/` is a frozen visual reference.** Do not edit it.
- **Self-hosted fonts only; no third-party CDNs.** Keep font licenses beside
  the font files and respect `prefers-reduced-motion`.
- **Legacy browser URLs must not be left broken.** Changes to the redirect
  contract require matching updates to `Caddyfile` and
  `docs/architecture.md`. Physical QR plates target `/b/<box-id>`.
- **Do not reconnect `old-site/` to production accidentally.** It has no
  active services, routes, or build steps.
- **Preserve legacy data.** Removing Compose services or volume declarations
  does not require deleting Docker volumes. Never use `docker compose down -v`
  or volume pruning as part of the static cutover.

## Conventions

- Keep the site hand-written and dependency-free. Use relative asset URLs so
  `/` and `/index.html` both preview correctly.
- The active site has no API proxy or SPA fallback. Missing files and removed
  `/api/*` endpoints should return normal 404 responses.
- Keep `www` canonicalization and the `other-apps/Caddyfile` import intact.
- The root `.env` still belongs to Caddy/listmonk/n8n. Do not remove or commit
  it; in particular, preserve `N8N_ENCRYPTION_KEY`.
- Routine backups cover listmonk/n8n only. Preserve any final legacy site
  backup outside the normal 14-snapshot retention directory.
