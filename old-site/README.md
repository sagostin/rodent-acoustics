# Rodent Acoustics

> **Archived application.** This is the retired Vue/Go site, preserved for
> reference and possible reconstruction. It is not part of the active Compose
> stack. The active static site and operations docs are one directory above.
> The frozen `initial/` reference also remains at `../initial/`.

Subterranean acoustic communication. A tekno sound system in Kelowna, BC —
clone cabinets, measured one by one, presets published.

This repo contains rodentacoustics.ca: a **Vue 3 SPA** frontend with a
**Go API backend** (GORM + Postgres) and a single-admin **portal** for
bookings, units, service, fund, log, stacks, site content, and print
plates. The QR plates riveted to the cabinets are generated on demand by
the API.

## Layout

| Path          | What                                                              |
| ------------- | ----------------------------------------------------------------- |
| `web/`        | Vue 3 + Vite + TypeScript SPA (vue-router, no SSR)                |
| `api/`        | Go REST API (chi, GORM, Postgres) + embedded SPA + print SVG      |
| `initial/`    | Original static site + print assets, kept as the reference        |
| `docs/`       | Architecture, decisions log, serial spec, data model              |
| `other-apps/` | Supporting files for the listmonk / n8n services                    |

## Quick start

```sh
# One .env at the repo root serves compose AND the dev API
cp .env.example .env

# Postgres (local dev)
docker compose up -d db

# API  →  http://localhost:8080
cd api && go run ./cmd/server

# Web  →  http://localhost:5173
cd web && npm install && npm run dev

# Sign in to the admin portal at http://localhost:5173/admin/login
# (default: admin@rodentacoustics.ca / change-me)
```

## Hard constraint: URLs are frozen

The QR plates riveted to the physical cabinets point at `/b/<box-id>`.
Every route the static site served must keep working. The new routes
added in Phase 3 (`/log`, `/log/:slug`, `/admin/*`) are **additive only**.
See [docs/architecture.md](docs/architecture.md) for the full URL
contract.

## Print plates

`api/internal/printgen` generates per-unit QR plates, spec plates, and
box stencils from the live database and serves the shared
`rdnt-*` / `case-03-*` / `handle-with-cheeks-*` / `this-side-up-*`
stencils verbatim from `initial/print/`. The admin Units page links to
every plate; the all-plates sheet composes the whole rig in one SVG.

## File uploads

`/admin/files` handles uploads. PDFs (the agreement), kit zips, logo
SVGs/PNGs, rig photos — anything the operator wants on the public site
gets dropped here. The page returns a URL; paste it into a SiteContent
key (`kit.zipUrl`, `terms.agreementPdfUrl`, `kit.svgShortDarkUrl`, …) and
the corresponding button or link activates. Files land in `uploads/`
inside the working directory.

## Production build

```sh
./scripts/build.sh   # builds the SPA, embeds it, outputs api/bin/server
```

The binary serves the SPA, the API, and the print assets on one port; it
needs `DATABASE_URL` and `SESSION_SECRET` (see `.env.example`).

## Production deploy (Docker)

The root `docker-compose.yml` runs the whole stack — Caddy (automatic
HTTPS) → app container (built from the root `Dockerfile`) → Postgres,
plus the third-party apps listmonk (`newsletter.`) and n8n (`n8n.`) on
their subdomains (included from `other-apps/docker-compose.yml`) — with
a single `.env` and backups via `scripts/backup.sh`. hi.events
(`events.`) runs on its own node. See
[docs/deployment.md](docs/deployment.md) for first deploy, upgrades,
backups/restore, and secret rotation. App-specific notes
(listmonk/n8n first-run) live in
[other-apps/README.md](other-apps/README.md).

## Status

Phases 0–3 done: the static site is fully ported, the API is live, the
admin portal covers every page the operator needs to update without
touching code, and **no `[__]` placeholders are rendered on the public
site**. Every value is either a typed model field, a JSONB cell, a
`SiteContent` key the admin can edit, an uploaded file (admin uploads
at `/admin/files`), or a real seed default. Empty values (kit URLs,
crew next-session date) hide the affected UI or show an honest
"coming soon" / "no session scheduled" state. Phase 4 (measurement
curves, open data downloads) is deferred — see
[docs/architecture.md](docs/architecture.md#phase-4--deferred-documented-not-scheduled).
