# Rodent Acoustics — Architecture & Migration Plan

This document is the source of truth for the static-site → Vue/Go migration.
It records the review of the original site, the decisions taken, and the
phased build plan.

## Decisions log

| Decision              | Choice                                   | Notes                                        |
| --------------------- | ---------------------------------------- | -------------------------------------------- |
| Frontend rendering    | Vue 3 SPA + vue-router                   | No SSR; pages are QR-scanned/shared, not SEO |
| Backend               | Go, chi router, GORM                     |                                              |
| Database              | PostgreSQL                               | docker-compose for local dev                 |
| Auth                  | Single admin account, bcrypt + HMAC session, 7-day TTL | `ra_session` cookie, renewed on use.    |
| Booking form          | Store in DB + email notification         | booking@rodentacoustics.ca                   |
| Measurement curves    | Deferred — schema reserves JSONB fields  | Placeholders remain until real .mdat data    |
| Print plates          | Text-based SVG → "Object to Path" in Inkscape at cut time | No Go font outlining. See `api/internal/printgen`. |
| Editable page copy    | SiteContent KV (text col, raw JSON)      | Admin edits `home.kw`, `terms.cost.community`, `method.sweepSec`, `kit.zipUrl`, `crew.nextSession.*`, etc. without a redeploy. Defaults are real values, not placeholders. |
| Typed per-resource     | Each editable collection gets a GORM model + admin CRUD: Stack, ServiceInterval. | SiteContent is for one-off scalar text; typed models for rows that share a shape. |
| Calendar dates        | Stored as `YYYY-MM-DD` strings          | `Booking.Date` and `ServiceEntry.Date` are strings, never `timestamptz` — a stored UTC midnight shifts the displayed date by a day. |
| Add-money units       | Integer cents (`cost_cents`); hours decimal; months `"2026-03"` | Avoid float drift, sortability, and time-zone drift all at once. |
| Third-party apps      | listmonk, n8n as services in the single root compose (included from `other-apps/docker-compose.yml`); subdomain blocks in `other-apps/Caddyfile` imported via `apps.d/` | One Caddy, one internal network, one `.env`. hi.events (`events.`) runs on its own node via upstream's quick-start — not part of this stack. See `other-apps/README.md`. |

## Review of the original site (`initial/`)

Pure static HTML — no build system, no backend. ~20 hand-written pages under
`initial/public/`, plus `initial/print/` (QR plates, spec plates, stencils,
tech-sheet PDF — physical production assets, not part of the web build).

### Page inventory

| Route                                    | Purpose                                                | Data it needs                |
| ---------------------------------------- | ------------------------------------------------------ | ---------------------------- |
| `/`                                      | Hero, rig overview, scan explainer, build log, booking | Rig stats, log posts, submit |
| `/scan`                                  | Camera QR scan + typed serial lookup w/ Luhn check     | Serial verify                |
| `/coi`                                   | Certificate of Inauthenticity + production register    | Register (all units)         |
| `/coi/<serial>` (×6)                     | Per-unit printable certificate                         | Unit                         |
| `/b/<box-id>` (×6: 218-01..04, mh2-01/2) | Per-box page: response, specs, DSP, guts, revs, hours  | Unit + measurements          |
| `/m/<slug>` (218, mh2, jm, th)           | Model page: specs, batch spread, per-unit table        | Model + units                |
| `/service`                               | Odometers, pre-flight, intervals, repairs (SVC-###)    | Service log                  |
| `/fund`                                  | Wear fund: total, goal progress, ledger                | Ledger + goal                |
| `/stacks` `/method` `/about` `/kit`      | Stack configs (live) / static content                  | `/api/v1/stacks`             |
| `/faq` `/terms` `/privacy` `/ear-care`   | Static content                                         | SiteContent (editable)       |
| `/crew` `/found`                         | Static content (+ contact)                             | —                            |
| `/log` (additive, Phase 3)               | Build log list, live feed of `LOG/###` posts          | `GET /api/v1/log`            |
| `/log/:slug` (additive, Phase 3)         | Single post (drafts 404)                               | `GET /api/v1/log/{slug}`     |
| `/admin/*` (additive, Phase 3)           | Single-admin portal: bookings, units, service, fund, log, stacks, content, FAQ, files, plates, sheets | session-gated |
| `/404.html`                              | Not found                                              | —                            |

### Strengths to preserve

- Design system: `#121214` bg, `#f2c230` accent, `#7b4fc4` purple, Big
  Shoulders (Stencil) Display + IBM Plex Mono/Serif, all self-hosted.
  `ra-*` utility classes map directly to Vue components.
- Accessibility: skip links, ARIA live regions, `prefers-reduced-motion`,
  visible focus styles.
- The serial system (below) — already well-designed.

### Problems the migration fixes

- Header/footer copy-pasted across all 20 pages; register data duplicated
  between `scan.js` embedded JSON and the `/coi` table.
- Placeholder rot: `[__]`, `[MM YYYY]`, `[DATE]` everywhere — database-shaped
  holes.
- Dead interactivity: booking form button is `type="button"`, data downloads
  link to `#`.
- Wear fund ledger, service log, odometers, rev history all require
  hand-editing HTML — this is what the admin portal replaces.

## Serial spec

Format: `RA-<series><model>-<nnn>-<yy>-<check>`, e.g. `RA-A218-001-26-0`.

| Segment | Meaning                                                       |
| ------- | ------------------------------------------------------------- |
| `RA`    | Maker (Rodent Acoustics)                                      |
| `A`     | Series: A = clone, B = built in the burrow, M = bought-in monitor rig |
| `218`   | Model code (218, MH2, later JM, TH)                           |
| `001`   | Production №, rig-wide, in order of arrival, never reused     |
| `26`    | Year entered service                                          |
| `0`     | Luhn check digit over the rest, letters as A=10…Z=35          |

Canonical implementations: `api/internal/serial` (Go, authoritative) and a
port in the web app for instant typed feedback. Cross-language test vectors:
all six originally issued serials must verify.

Serials/box IDs are minted only against physical hardware. The six serials
below were the original seed plan, since unseeded — the clone boxes are
being obtained and no units exist until real boxes land (the shared test
vectors below still pin the Luhn/format rules):

```
RA-A218-001-26-0  218-01   RDNT-218   №001
RA-A218-002-26-8  218-02   RDNT-218   №002
RA-A218-003-26-6  218-03   RDNT-218   №003
RA-A218-004-26-4  218-04   RDNT-218   №004
RA-AMH2-005-26-9  MH2-01   RDNT-MH2   №005
RA-AMH2-006-26-7  MH2-02   RDNT-MH2   №006
```

## URL contract (frozen)

QR plates are physically printed and riveted to cabinets. These routes must
resolve forever: `/`, `/scan`, `/b/<box-id>`, `/coi/<serial>`, `/coi`,
`/m/<slug>`, `/stacks`, `/fund`, `/service`, `/method`, `/about`, `/kit`,
`/faq`, `/terms`, `/privacy`, `/ear-care`, `/crew`, `/found`.

The API lives under `/api/v1/…`. In production the Go server serves the
built SPA and falls back to `index.html` for non-API paths.

## Data model (GORM)

- **Model** — slug, name, series (A|B|M — clone | burrow-built | bought-in
  monitor rig), kind (`speaker` | `amp` | `mixer` | `mic` | `other`),
  manufacturer, tagline, description, specs JSONB
  (drivers, batchFbHz, −6dB, nominal Z, mass, crossover, dimsMm), buildSteps
  JSONB array (Series B checklist, empty for in-service models), status
  (`in_service` | `in_the_burrow` | `coming_soon` | `retired`), heroSvg
  (`wide` | `tall` — the model-page line drawing), sort (order within a
  status group), showInRig (listed in THE RIG + footer). The model catalog
  is the gear catalog: non-speaker kinds render a simplified model page
  (kind badge, manufacturer, specs-from-JSONB sheet) and **cannot mint
  serials or take units** — createUnit/mintSerial reject them, keeping the
  frozen serial/URL contract speaker-only.
- **Unit** — box_id (`218-01`, unique), serial (unique), model FK,
  production_no (rig-wide, never reused), service_year, rev, status,
  entered_service, hours_run, measurements JSONB (fbHz, −6dB, minZ, vsBatch,
  trim, peqBands — placeholders until Phase 4), specs JSONB
- **ServiceEntry** — number (`SVC-###`), unit FK nullable ("whole rig"),
  at_hours, symptom, fix, re_measured bool, **date as `YYYY-MM-DD` string**
- **ServiceInterval** — what, everyHours (string — "8" or "8–12"), sort.
  Drives the "service intervals" table on `/service` and the admin
  Maintenance intervals section.
- **LedgerEntry** — month (`YYYY-MM`), description, unit FK nullable,
  service_entry FK nullable, cost_cents
- **FundGoal** — label, target_cents, saved_cents, active (server enforces
  one active at a time on update); drives the `/fund` progress bar
- **Booking** — crew, **date as `YYYY-MM-DD` string**, crowd, power, message,
  status, created_at
- **LogPost** — number (`LOG/###`), slug, title, summary, body, published_at
  (nullable → draft, hidden from public list + detail)
- **SiteContent** — key (PK, dotted lower-case — keys are case-sensitive;
  convention is `section.subkey` with camelCase segments, e.g.
  `home.bookingForm.crowdOptions`), value (text column holds raw JSON —
  string, number, bool, array, or object). Public `GET /api/v1/content`
  returns the flat map; admin `PUT /api/v1/admin/content/{key}` upserts;
  admin `DELETE` removes the key. Seeded on first boot with real defaults
  for ~80 keys covering the home hero/marquee/sections/data section, the
  about timeline and rules, the terms short-version + 7 articles + the
  agreement PDF URL, the privacy pillars and 6 sections, the ear-care
  table and on-the-night rules, the method kit rows + procedure steps +
  preset rules + limits, the kit blurb/do/don't/lockup labels, the crew
  role cards, and the booking form options. The `site.mode` key (`"wip"` /
  `"live"`) plus `site.wip.*` copy drives the under-construction splash
  (`WipGate.vue`): while `"wip"`, full-chrome pages show a dismissible
  full-screen overlay once per browser (`localStorage["ra-wip-dismissed"]`);
  QR-scan, print and admin routes never see it. Flip to `"live"` at launch.
  Idempotent backfill adds
  missing keys on later boots without overwriting admin-set values. New
  JSON-shaped keys are edited as raw JSON in the AdminContent page.
- **FaqItem** — question, answer, open bool (first one typically open),
  sort. Drives the typed Q&A list on `/faq`. The 11-row first-boot seed
  matches the original static site. Admin can CRUD + reorder from
  /admin/faq.
- **File storage** — admin POSTs multipart files to
  `POST /api/v1/admin/files`; the server writes to `uploads/<key>.<ext>`
  and returns the URL `GET /api/v1/files/{key}`. The embedded
  `internal/files/agreement.pdf` is dropped into `uploads/agreement.pdf`
  on every boot (idempotent — admin-uploaded files aren't touched). The
  same key format and `validKey` charset are enforced for both upload
  and serve, and the public serve handler resolves the path and
  confirms it stays inside `uploads/` before opening. Max upload 25 MB.
- **Stack** — slug, name, tagline, description, boxesLine, crowdLine,
  footprintLine, powerLine, loadInHours, lifters, vehicle, needsLine,
  highlight bool, sort int. Drives `/stacks`.
- **AdminUser** — single row, bcrypt password hash

### Server rules (enforced in handlers)

- Production № = `coalesce(max(production_no), 0) + 1` on insert; never reused.
- SVC-### and LOG-### auto-numbered the same way.
- `Unit.EnteredService` is `*time.Time` (latent same-class risk as the date
  string convention — out of scope until a screen renders it).
- Service-entry delete **nulls** the `ledger_entries.service_entry_id` link
  rather than 409-ing.
- Unit delete 409s while a `service_entries.unit_id` still points at it.
- One active fund goal at a time — server sets the others to inactive on
  the next create/update with `active=true`.
- Log drafts never appear on the public list or detail routes.

## API surface

Public:

```
GET  /api/v1/units                 register (all units, for /coi + /scan)
GET  /api/v1/units/{boxId}         one box page's data
GET  /api/v1/models                list models
GET  /api/v1/models/{slug}         model + its units
GET  /api/v1/serial/verify?s=...   Luhn check + register lookup
GET  /api/v1/fund                  totals, active goal, ledger entries
GET  /api/v1/service               odometers + repairs
GET  /api/v1/log                   published build-log posts
GET  /api/v1/log/{slug}            single published post (drafts 404)
GET  /api/v1/content               flat map of editable page copy
GET  /api/v1/stacks                list stack configs
GET  /api/v1/stacks/{slug}         one stack config
GET  /api/v1/service-intervals     list maintenance intervals
GET  /api/v1/faq                   typed Q&A (drafts N/A — admin-only)
GET  /api/v1/files/{key}          serve an uploaded file (path-traversal-safe)
POST /api/v1/bookings              booking form submit (+ email)
GET  /api/v1/health                liveness
```

Admin (session-authenticated):

```
POST /api/v1/auth/login            POST /api/v1/auth/logout   GET /api/v1/auth/me
CRUD /api/v1/admin/units           incl. POST /units/mint-serial
GET  /api/v1/admin/units/{boxID}/plate-qr.svg          60×60mm positive QR plate
GET  /api/v1/admin/units/{boxID}/plate-qr-inverted.svg 60×60mm inverted QR plate
GET  /api/v1/admin/units/{boxID}/plate-spec.svg        120×70mm text-based spec plate
GET  /api/v1/admin/units/{boxID}/stencil.svg           per-model cut stencil
GET  /api/v1/admin/units/{boxID}/qr.svg                bare QR bitmap (legacy)
GET  /api/v1/admin/plates/sheet.svg                    2-up sheet of every unit
CRUD /api/v1/admin/models           incl. buildSteps on PATCH
CRUD /api/v1/admin/service-entries
CRUD /api/v1/admin/service-intervals  maintenance cadence rows
CRUD /api/v1/admin/ledger-entries  + fund goals
CRUD /api/v1/admin/log-posts        drafts + published
GET  /api/v1/admin/bookings         + PATCH status
GET  /api/v1/admin/content          + PUT/DELETE /content/{key}
CRUD /api/v1/admin/stacks
CRUD /api/v1/admin/faq             + ↑/↓ reorder
GET  /api/v1/admin/files           list uploaded files
POST /api/v1/admin/files           upload (multipart `file`, max 25 MB)
DELETE /api/v1/admin/files/{key}  remove an upload (anything linking to it breaks)
```

## Frontend structure

```
web/src/
├── assets/site.css        ported from initial/public/static/site.css
├── components/            SiteHeader, SiteFooter
├── lib/                   serial.ts (+ tests), useScan.ts (scan.js port),
│                          api.ts (typed fetch client), register.ts,
│                          content.ts (SiteContent composable)
├── data/                  TS seed modules — fallback when API unreachable
├── views/                 one per route (+ admin/* + /log + /log/:slug)
└── router/                all frozen URLs + /admin + /log + catch-all 404
```

## Print generation (`api/internal/printgen`)

The print assets under `initial/print/` are the source of truth for the
physical QR plates, spec plates, and box/case stencils that ship with every
unit. The new `printgen` package generates the per-unit plates from the
database and serves the static stencils verbatim, so the operator doesn't
have to re-author the plates by hand when a new unit is added.

- **QR plate (positive)** — 60×60mm, `engrave` group is the QR bitmap
  (one `<rect>` per QR module, 1-unit grid); `cut` group is a 0.1mm red
  stroke with the rounded cutout + four rivet holes, identical shape to
  the static original.
- **QR plate (inverted)** — same plate, dark/light colours swapped for
  printing on dark substrates.
- **Spec plate** — 120×70mm. All text is `<text>` elements (Big Shoulders
  Stencil Display for the masthead, IBM Plex Mono for the small print).
  The operator runs "Object to Path" in Inkscape before sending to the
  cutter — Go does not outline fonts, keeps the code free of font metrics.
  The plate reads `RDNT · <MODEL>` plus `BOX <id> · REV <rev>`,
  `S/N <serial>`, the QR-scan hint, and the site origin.
- **Box stencil** — per-model cut shape copied verbatim from
  `initial/print/stencils/box-{model}-100mm.svg`. The `<title>` is stamped
  with the actual box-id so the operator can match the stencil to the unit.
  Currently 218 and MH2; add a new asset file under
  `api/internal/printgen/assets/box/` to add a model.
- **Shared stencils** — `rdnt-{80,180}mm`, `case-03-60mm`,
  `case-03-contents-40mm`, `handle-with-cheeks-40mm`, `this-side-up-40mm`.
  Served verbatim from the embedded asset directory. Not generated.
- **All-plates sheet** — `GET /api/v1/admin/plates/sheet.svg` lays out
  every unit's QR + spec plate in a 2-up grid in a single SVG. Open in
  Inkscape, send to the printer.

## Roadmap

### Phase 0 — Scaffolding ✅ (this commit)
Repo layout, docs, Vite + Go module skeletons, docker-compose Postgres.

### Phase 1 — Vue conversion (static data) ✅
Pixel-faithful port of all 20 pages to views/components; data rendered from
TS seed modules with real interfaces; `scan.js` → `useScan`; booking form UI
wired to a stub. Verify: side-by-side screenshots against `initial/public/`
at desktop + mobile widths, every route, reduced-motion.

Status: done. `SiteHeader`/`SiteFooter` (full/compact variants, chosen by
route meta `chrome`/`active`), all 18 frozen routes + 404 have real views,
`/coi/:serial` print sheets carry the original QR path data
(`web/src/data/certificates.ts`). Booking form remains inert by design until
Phase 2 wires it to `POST /api/v1/bookings`. Verified in-browser: scan page
ok/check/unknown/format states, box-ID lookup, `/b/`, `/coi/`, `/m/`, 404.

### Phase 2 — Go API + Postgres ✅
GORM models + migrations + seed from Phase 1 data; all public endpoints;
session auth; booking email via SMTP; serve `web/dist` from the Go binary
(embed.FS). Frontend stores switch from seed modules to fetch calls.

Status: done. Booking form posts to `POST /api/v1/bookings` (stored, then
emailed via `internal/notify` when `SMTP_HOST` is set — server-log fallback
otherwise). `internal/web` serves the embedded SPA with `index.html`
fallback for non-API paths (`scripts/build.sh` produces `../api/server`).
Frontend: `lib/api.ts` typed client + `lib/register.ts` composable — views
render the seed register instantly and swap to live data when the API
answers; `/service`, `/fund`, `/b/*`, `/m/*` show live hours/ledger/goal.
Pinia was dropped in favour of a plain composable. Verified in-browser:
live odometers/repairs/ledger from Postgres, booking submit → DB row,
embedded binary serves SPA + API same-origin on one port.
### Phase 3 — Admin portal ✅

`/admin` route group, login + guard, CRUD screens for everything an
operator needs to run the rig day-to-day without touching code or the
database directly.

- **Auth** — single admin (bcrypt), HMAC-signed `ra_session` cookie, 7-day
  TTL, `RequireAdmin` middleware on every `/admin/*` except `/admin/login`.
- **Bookings** — inbox with status filter (new / replied / booked /
  declined). Archive by status, not delete.
- **Units** — register; inline edit of rev / hoursRun / status; mint next
  serial per model (server `nextProductionNo` is rig-wide, never reuses);
  print links for every plate (QR positive, QR inverted, spec, stencil)
  plus the all-plates sheet.
- **Models** — admin can edit name / tagline / manufacturer / kind / status
  / heroSvg / sort / showInRig / description / specs / buildSteps (Series B
  checklist), and create/delete models. Public /api/v1/models preloads Units
  so the home page can show "RDNT-218 ×4" and per-unit box IDs live. The
  home page's THE RIG section groups visible (showInRig, non-retired) models
  by status — group labels come from `home.rigGroups` SiteContent — and the
  footer's "The rig" column lists the same set.
- **Service** — `SVC-###` auto-number; date stored as `YYYY-MM-DD` string
  (see Decisions log); edit round-trips the verbatim body string. Plus a
  separate `ServiceInterval` table (admin CRUD) that drives the
  "service intervals" table on the public `/service` page.
- **Fund** — ledger entries (CRUD) + fund goals (CRUD, single-active
  enforced server-side). At-a-glance bar on `/fund` shows total spent and
  the active goal.
- **Log** — `LOG/###` auto-number; drafts hidden from the public list and
  detail; publish toggles `published_at`. Home page's "BUILD LOG" section
  shows the latest three published posts live; on API down it shows an
  honest empty state, not fake cards.
- **Stacks** — three typed configs (Burrow / The Wall / Forest Floor);
  inline edit of every line on the public `/stacks` page; sort field
  controls order.
- **Content** — `SiteContent` KV. ~80 keys are seeded with real defaults
  on first boot covering the home hero/marquee/sections/data section, the
  about lede + short story + timeline + rules, the terms short-version
  + 7 articles + agreement PDF URL, the privacy pillars + 6 sections, the
  ear-care dBA table + on-the-night rules, the method kit rows +
  procedure steps + preset rules + limits, the kit blurb + do/don't +
  lockup labels, the crew role cards, and the booking form options. The
  public site never shows placeholder text — empty values
  (e.g. `kit.zipUrl`, `crew.nextSession.date`) cause buttons/sections to
  hide or render an honest "coming soon" / "no session scheduled" state
  instead. Admin adds new keys or overrides any value via the
  AdminContent page (raw-JSON editor). Templates that interpolate a
  scalar (e.g. MethodView's `{sweepSec}`) use the `expand()` helper so
  admin-written copy can carry live numbers. Late-added keys backfill on
  next boot without overwriting admin-set values.
- **FAQ** — typed `FaqItem` rows (question, answer, open, sort) shown on
  `/faq`. Admin CRUD + reorder (up/down arrows swap the `sort` field).
  The 11-row first-boot seed matches the original static site.
- **Files** — admin uploads land in `uploads/` (path: `<cwd>/uploads/{key}`,
  max 25 MB) and are served at `GET /api/v1/files/{key}`. The admin
  `/admin/files` page handles upload, list, delete, and "copy URL"
  (which is what the operator pastes into `kit.zipUrl`,
  `terms.agreementPdfUrl`, etc. in AdminContent). The agreement PDF
  (`initial/print/tech-sheet.pdf`, embedded via `//go:embed` in
  `internal/files/`) is dropped into `uploads/agreement.pdf` on every
  boot so `/terms` "Agreement PDF ↓" works out of the box. The public
  serve handler enforces the key format and confirms the resolved path
  stays inside `uploads/`.
- **Print** — every unit has five SVG print links. The all-plates sheet
  composes the whole rig in one file.

Phase 3 closed: A1 date fix in place; A2 gates green
(`go build` + `go test ./...` + `npm run build`); A3 browser-verified
end-to-end; A4 test data cleaned.

### Phase 4 — Deferred (documented, not scheduled)
- Measurement curves: upload/parse .mdat, SVG response overlays on
  `ModelView` (the batch-spread table + the per-unit frequency plot).
  Schema fields already reserved (`Unit.measurements` JSONB,
  `Model.specs` JSONB). The admin can already edit every measurement
  field via `PATCH /api/v1/admin/units/{boxId}`.
- Open-data downloads (.ZIP/.MDAT/.JSON/.SVG/.PDF). The home `#data`
  section has 5 download rows that all render "— coming soon" until the
  admin sets `kit.zipUrl` etc.; real download endpoints aren't wired yet.
- Rig photos: the `/kit` page has a single "Photos coming soon" line —
  uploads would land in a new `kit.photoUrls` SiteContent list or a typed
  `RigPhoto` model.
- Multi-user roles, public API keys, build-log RSS.

## Deployment

`scripts/build.sh` builds the SPA, copies `web/dist` into
`api/internal/web/dist` (embedded via `go:embed`), and produces a single Go
binary `../api/server` serving SPA + API with Postgres (`DATABASE_URL`).
Works on any VPS / Fly / Render. Print assets ship inside the binary
(embedded via `go:embed` in `api/internal/printgen`) so a fresh unit can
be plated, stenciled and shipped from any box the operator can connect to.

### Required env

| Var                 | Default                                                    | Notes                                                |
| ------------------- | ---------------------------------------------------------- | ---------------------------------------------------- |
| `DATABASE_URL`      | `postgres://rodent:rodent@localhost:5432/rodent_acoustics?sslmode=disable` | Auto-migrates on first boot.                 |
| `SESSION_SECRET`    | (none — required)                                          | ≥16 chars. HMAC for the session cookie.              |
| `ADMIN_EMAIL`       | `admin@rodentacoustics.ca`                                 | First-boot seed. Change in the admin panel after.    |
| `ADMIN_PASSWORD`    | `change-me` (dev only)                                     | First-boot seed. **Change immediately in prod.**     |
| `SMTP_HOST` etc.    | unset                                                      | Booking notifications; if unset, server logs them.   |
| `BOOKING_NOTIFY_EMAIL` | `booking@rodentacoustics.ca`                            | Address that receives booking form posts.            |

## Risks

- Relative links (`../static/…`) must become absolute router links — biggest
  porting hazard.
- Keep Luhn semantics identical in JS and Go; test against the six issued
  serials.
- Preserve exact animation timings (170 BPM thump, tape marquee) when moving
  keyframes into scoped component CSS.
- **Date strings** — `Booking.Date` and `ServiceEntry.Date` are stored as
  `YYYY-MM-DD` strings. A `time.Time` round-trip would shift the displayed
  day by one in non-UTC timezones (the SVC-001 off-by-one). New tables
  must follow the same convention or the time-zone trap re-opens.
- **`useContent` in templates** — `{{ content("key") }}` re-evaluates inside
  a render and tracks the ref, so it works. But `const glance = [...].map(x => content(...))`
  captures the seed value at component-setup time and ignores live updates.
  Use `computed` for any list that interpolates a content key.
- **GORM JSON columns in SQLite tests** — `datatypes.JSON` chokes on
  primitive values (`8`); `SiteContent.Value` is a `text` column holding
  raw JSON text, not `datatypes.JSON`. The existing
  `Model.Specs` / `Unit.Specs` / `Unit.Measurements` fields are still
  `datatypes.JSON` and store valid JSON objects/arrays only.
- **SiteContent types** — `useContent` coerces every value to a string
  before exposing it to templates, so `home.kw` set to the number `18`
  displays as `"18"`. AdminContent lets the operator set any JSON value;
  the seed is always a string for consistency.
- **SiteContent keys** — case-sensitive. Convention is dotted lower-case
  with optional camelCase segments (e.g. `home.bookingForm.crowdOptions`).
  The admin upsert preserves the case the operator types, so changing
  a key name in the seed requires deleting the old row and creating the
  new one (or `DELETE` + `PUT` with the new spelling).
- **`contentJson` is forgiving** — it returns the provided fallback on
  a missing key, on an empty value, or on a JSON parse error. Templates
  never render `undefined` or `[object Object]`.
- **File storage is local** — uploads live in `<cwd>/uploads/`. Back the
  directory up alongside the database. For multi-instance deploys,
  swap `internal/httpapi/files.go` for an S3-compatible backend; the
  public `GET /api/v1/files/{key}` and admin upload/delete surface stay
  the same shape, only the implementation moves.
- **Print plates** — the spec plate uses `<text>` (not paths). Inkscape
  "Object to Path" before cutting. The Go code never sees the font.
- **Seed defaults vs admin overrides** — SiteContent backfill only inserts
  missing keys, never overwrites. Once the admin sets a value, the seed
  is ignored for that key forever. To "reset to default" the admin must
  `DELETE /api/v1/admin/content/{key}`; the key will re-seed on the next
  boot.
