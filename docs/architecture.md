# Rodent Acoustics — Architecture

## Decisions log

| Decision | Choice | Notes |
| --- | --- | --- |
| Public frontend | Hand-written static HTML/CSS in `new-site/` | No package manager, compilation, SPA runtime, or server rendering |
| Main-domain serving | Caddy `file_server` | Read-only bind mount at `/srv/new-site` |
| Legacy application | Archived in `old-site/` | Vue, Go, Postgres, admin, and print services are no longer active |
| Legacy browser routes | `301` redirect to `/` | Includes physical QR and certificate URLs |
| Removed API | Normal Caddy 404 | No API proxy or SPA fallback remains |
| Supporting apps | Keep listmonk/n8n and `appsdb` | Same Compose project, network, `.env`, and Caddy imports |
| Edge / TLS | Nginx Proxy Manager in front of Caddy | Caddy serves plain HTTP on the shared `proxy` network and trusts private-range `X-Forwarded-*` |
| Fonts | Self-hosted VT323 and Silkscreen | OFL licenses included; no runtime font CDN |

## Active layout

```text
new-site/
├── index.html
├── icon.svg
├── favicon.ico
├── apple-touch-icon.png
├── rdnt88x31.png
└── fonts/
    ├── VT323-Regular.ttf
    ├── VT323-OFL.txt
    ├── Silkscreen-Regular.ttf
    ├── Silkscreen-Bold.ttf
    └── Silkscreen-OFL.txt

old-site/               archived application; not deployed
initial/                frozen original reference; not served by Caddy
other-apps/             active listmonk/n8n supporting configuration
scripts/backup.sh       active app-only backup
Caddyfile               static site + legacy redirects + app imports
docker-compose.yml      Caddy and supporting apps only
```

The page has no runtime third-party asset dependencies. Fonts, favicons,
and the button image are local; its wallpaper and header illustration are inline
SVG. The visitor counter is deliberately static, and the webring links are
placeholders in the supplied design rather than routed pages.

## Request routing

| Request | Result |
| --- | --- |
| `/`, `/index.html` | Static `new-site/index.html` |
| `/icon.svg`, `/favicon.ico`, `/apple-touch-icon.png`, `/rdnt88x31.png`, `/fonts/*` | Static files with correct Caddy content types |
| Legacy browser route | `301` redirect to `/` |
| Removed `/api/*` endpoint | 404 |
| Unknown file/path | 404; no SPA fallback |
| `www.<domain>/*` | Permanent redirect to the canonical domain, preserving the URI |
| `newsletter.<domain>` | Reverse proxy to listmonk |
| `n8n.<domain>` | Reverse proxy to n8n, including websockets |

Caddy handles the legacy redirects before static file serving. There is no
route from the main domain to a container in `old-site/`.

## Legacy redirect contract

The following retired routes and their descendants redirect permanently to
the new homepage:

- `/scan`
- `/b/<box-id>` — printed cabinet QR destination
- `/coi` and `/coi/<serial>`
- `/m/<slug>`
- `/stacks`, `/fund`, `/service`, `/method`, `/about`, `/kit`
- `/faq`, `/terms`, `/privacy`, `/ear-care`, `/crew`, `/found`
- `/log` and `/log/<slug>`
- `/admin` and `/admin/*`

This preserves resolution of old browser links, but not their former content:
a QR scan now reaches the homepage. API calls, uploaded-file URLs under
`/api/v1/files/*`, and old frontend asset URLs are not redirected to HTML.

## Compose topology

```text
Internet
   │  :80/:443
Nginx Proxy Manager (separate stack; TLS)
   │  http, external `proxy` network
Caddy ── static files from ./new-site (read-only)
   │
   ├── newsletter.<domain> → listmonk ─┐
   └── n8n.<domain>        → n8n ──────┴→ appsdb (Postgres)
```

No service in this project publishes host ports; NPM reaches Caddy as
`rodent-caddy:80`. The Compose project name remains
`rodent-acoustics`, so existing supporting-app volume names remain stable.
The retired `app` and `db` services and the active declarations for `pgdata`
and `uploads` are removed; any existing legacy Docker volumes are left on disk
for explicit backup or recovery.

## Archive boundary

`old-site/` retains the previous application source, Dockerfile, build script,
environment example, and original documentation. It is not part of Docker
Compose and receives no production traffic. Its build scripts run from
`old-site/` if the archived application ever needs to be reconstructed.
