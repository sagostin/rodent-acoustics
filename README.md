# Rodent Acoustics

Subterranean acoustic communication. A DIY tekno sound system in the
Okanagan, BC.

rodentacoustics.ca is now a hand-written static site. There is no frontend
build step, public API, site database, or admin portal in the active stack.
Caddy serves the files in `new-site/` directly.

## Layout

| Path | What |
| --- | --- |
| `new-site/` | Active static site: HTML, image, and self-hosted fonts |
| `old-site/` | Archived Vue 3 + Go/Postgres application and its original docs; not deployed |
| `initial/` | Original static site and print assets; frozen reference |
| `docs/` | Active architecture and deployment documentation |
| `other-apps/` | Supporting files for listmonk and n8n |
| `scripts/` | Supporting-app backup script |

## Local preview

```sh
python3 -m http.server 8000 --directory new-site
```

Open http://localhost:8000. Editing `new-site/index.html` needs no build.

## Production

One Compose project runs Caddy for the static site and the existing
listmonk/n8n services on their subdomains, behind Nginx Proxy Manager:

```sh
cp .env.example .env
# Fill in DOMAIN, APPS_POSTGRES_PASSWORD, N8N_ENCRYPTION_KEY,
# CADDY_BIND (private IP:port NPM forwards to) and TRUSTED_PROXIES (NPM's IP).
docker compose up -d
```

For a fresh listmonk installation and the one-time cutover from the legacy
application, see [docs/deployment.md](docs/deployment.md).

## Legacy URLs

The Vue/Go site, API, admin portal, and unit-detail pages are retired. The
old browser routes permanently redirect to `/`, including physical QR links
under `/b/<box-id>` and certificates under `/coi/*`. Removed API endpoints
and unknown files return 404. The complete routing contract is in
[docs/architecture.md](docs/architecture.md).

## Assets and backups

All fonts are self-hosted under `new-site/fonts/`; their SIL Open Font
Licenses are included. The active backup script covers only the listmonk/n8n
databases and volumes:

```sh
./scripts/backup.sh
```

See [other-apps/README.md](other-apps/README.md) for app-specific operations.
