# AGENTS.md

> **Historical instructions for the archived application.** Run Vue/Go/build
> commands from `old-site/` if reconstructing it. There is no active Compose
> file in this directory, and the original `initial/` assets remain at
> `../initial/`. Do not treat the legacy infrastructure commands below as the
> current production deployment.

## What this is

rodentacoustics.ca — migrated from a hand-written static site (`initial/`)
to a Vue 3 SPA (`web/`) + Go API (`api/`, GORM + Postgres). Read
`docs/architecture.md` first: decisions log, serial spec, URL contract,
data model, phased roadmap.

Phases 0–3 are done: the static site is fully ported, the API is live, the
admin portal covers bookings / units / models / service / service-intervals /
fund / log / stacks / content / FAQ / files / print plates, and every value
the public site renders is either a typed model field, a JSONB cell, a
`SiteContent` key the admin can edit, an uploaded file, or a real seed
default. **No `[__]` placeholders are rendered on the public site** —
empty values (kit URLs, crew next-session date) hide the affected UI or
show an honest "coming soon" / "no session scheduled" state instead.

The home page's THE RIG section and the footer's "The rig" column are
driven by the `Model` table (`/admin/models`): models carry `kind`
(speaker | amp | mixer | mic | other), `manufacturer`, `status`
(in_service | in_the_burrow | coming_soon | retired), `sort` and
`showInRig`. Cards group by status (labels in `home.rigGroups`); retired or
hidden models keep their `/m/<slug>` page but drop out of both lists.
**Only `speaker` models can take units, serials and print plates** — the
API rejects unit creation for other kinds.

`other-apps/` holds the supporting files for the listmonk / n8n services
that run alongside the site in the single root `docker-compose.yml`
(included from `other-apps/docker-compose.yml`, subdomains `newsletter.`
/ `n8n.`). hi.events (`events.`) runs on its own node via upstream's
quick-start and is not part of this stack — see `other-apps/README.md`.

## Commands

```sh
# web
cd web && npm run dev        # dev server :5173 (proxies /api → :8080)
cd web && npm run build      # type-check + build
cd web && npm run test       # vitest

# api
cd api && go run ./cmd/server    # :8080, reads ../.env (see .env.example)
cd api && go test ./...
cd api && go build ./...

# infra
docker compose up -d db      # local dev Postgres :5432 (db only, by design)

# production build (web → embed → single binary at api/bin/server)
./scripts/build.sh

# production stack (db + app + Caddy + listmonk/n8n; see docs/deployment.md)
# one compose file, one .env — first time only: cp .env.example .env,
# fill it in, then listmonk --install — see docs
docker compose up -d --build
./scripts/backup.sh          # dumps site + both app DBs, tars volumes
```

## Hard rules

- **URLs are frozen.** QR plates are physically printed → `/b/<box-id>` and
  every other route from the static site must keep resolving. Never rename a
  public route without updating `docs/architecture.md` and a redirect. New
  routes (`/admin/*`, `/log`, `/log/:slug`) are additive only.
- **Serial logic is duplicated by design** (Go authoritative, JS instant
  feedback). Any change must land in both plus the shared test vectors.
- **`initial/` is the frozen visual reference** — do not edit it. Copy out
  of it (e.g. `api/internal/printgen/assets/` mirrors the stencil SVGs) but
  never modify the source.
- Keep the design system: port, don't redesign. Self-hosted fonts only, no
  third-party CDNs, respect `prefers-reduced-motion`.
- **Calendar dates are `YYYY-MM-DD` strings**, never `time.Time` /
  `timestamptz`. The Booking.Date and ServiceEntry.Date columns are
  `gorm:"size:10"` strings on purpose — the SVC-001 off-by-one happened
  the moment a stored UTC midnight rolled over the displayed day in a
  non-UTC timezone. New tables follow the same convention.
- **Money is integer cents (`cost_cents`).** Hours are decimal. Months are
  `"YYYY-MM"`. Avoid float drift and sort surprises.

## Conventions

- Vue: `<script setup lang="ts">`, scoped styles, design tokens as CSS
  custom properties (see `web/src/assets/site.css`).
- Go: standard layout (`cmd/`, `internal/`), chi router, GORM models in
  `internal/models`, handlers thin over a store layer. New resource
  modules live under `internal/httpapi/<thing>.go` (see
  `content.go`, `stacks.go`, `printgen.go`).
- **Composable pattern for live data**: seed-first, swap-live, fall back
  to placeholders on API down. See `web/src/lib/register.ts` (units +
  models) and `web/src/lib/content.ts` (site content). **The seed values
  themselves are real defaults** (e.g. `home.kw: "18"`, `earcare.dba: "95"`),
  not `[__]` placeholders — so when the API is down the public site still
  shows real values the admin can override later.
- **Editable copy without redeploy** goes in `SiteContent` for scalar
  text/numbers (use keys like `home.kw`, `method.sweepSec`, `kit.zipUrl`).
  Keys are case-sensitive, dotted lower-case with optional camelCase
  segments (`home.bookingForm.crowdOptions`). **Typed per-resource
  data** (stack configs, service intervals, FAQ Q&A, model buildSteps)
  gets its own GORM model and admin CRUD page. **Files** (agreement PDF,
  kit zip, logo SVGs/PNGs) upload via `/admin/files` and the operator
  pastes the returned URL into a SiteContent key.
- **Empty values ≠ placeholders.** `kit.zipUrl: ""` makes the download
  button hide; `crew.nextSession.date: ""` shows "No session scheduled
  yet". Never render `[__]` or `0 of N build steps done` as a stand-in.
- **Template interpolation** — for copy that should carry live numbers
  (e.g. MethodView's procedure steps), use `{placeholder}` syntax and
  the `expand(template, vars)` helper from `web/src/lib/content.ts`. The
  seed strings carry `{sweepSec}`, `{deviationDb}` etc., and the
  template renders the current SiteContent scalar.
- **Work-in-progress gate** — `site.mode` (`"wip"` | `"live"`) +
  `site.wip.*` SiteContent keys drive `WipGate.vue`, a dismissible
  full-screen splash on full-chrome routes only (QR scans, print pages
  and `/admin` bypass it via `meta.chrome`). Decision logic is pure in
  `web/src/lib/wip.ts` (vitest-covered); dismissal persists in
  `localStorage["ra-wip-dismissed"]`. Flip `site.mode` to `"live"` from
  /admin/content at launch — no redeploy.
- **Print plates** — text-based SVG, no Go font outlining. Inkscape
  "Object to Path" at cut time. New model = new asset under
  `api/internal/printgen/assets/box/`.
