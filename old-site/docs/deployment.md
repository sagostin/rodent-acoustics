# Deployment

rodentacoustics.ca ships as one Docker Compose stack: Caddy (automatic
HTTPS) in front of the Go server (SPA + API + print plates embedded in a
single static binary) and Postgres. The same compose project also runs
the third-party apps — listmonk (`newsletter.<domain>`) and n8n
(`n8n.<domain>`), included from `other-apps/docker-compose.yml` — which
Caddy reverse-proxies on their subdomains. Only ports 80/443 are
published; everything else lives on one internal network.

hi.events (`events.<domain>`) runs on its own node via upstream's
all-in-one quick-start and is not part of this stack.

## Server requirements

- A VPS with Docker + the Compose plugin (`docker compose version`) —
  2 GB RAM is plenty (the site is light; listmonk and n8n are modest)
- DNS A/AAAA records for the domain **and** the `newsletter.` and `n8n.`
  subdomains pointing at the server
- Ports 80 and 443 open (Caddy needs both for the ACME challenge; 443/udp
  enables HTTP/3)

## First deploy

```sh
git clone <repo> && cd rodent-acoustics

# 1. Secrets — one file for the whole stack (compose reads .env
#    automatically; no -f or --env-file flags anywhere)
cp .env.example .env
$EDITOR .env          # DOMAIN, POSTGRES_PASSWORD, SESSION_SECRET,
                      # ADMIN_*, APPS_POSTGRES_PASSWORD, N8N_ENCRYPTION_KEY

# 2. Boot the apps database, then install listmonk's schema (first boot only)
docker compose up -d db appsdb
docker compose run --rm listmonk ./listmonk --install --yes

# 3. Everything up
docker compose up -d --build
```

Generate secrets with `openssl rand -hex 32`.

On first boot the server creates the schema and seeds the admin account
from `ADMIN_EMAIL`/`ADMIN_PASSWORD` (only when the users table is empty).
Sign in at `https://<domain>/admin` and change the password immediately.

Caddy provisions the TLS certificates on first request — watch
`docker compose logs -f caddy` if a domain doesn't come up (usually DNS
or a firewall blocking port 80).

### First-login setup for the apps

- **listmonk** — `https://newsletter.<domain>/admin`, complete the
  first-run superadmin setup, then Settings → General → root URL →
  `https://newsletter.<domain>`. Configure a **bulk-capable** SMTP
  provider (SPF/DKIM on its sending subdomain) under Settings → SMTP.
- **n8n** — `https://n8n.<domain>`, create the owner account. Webhook
  URLs render as `https://n8n.<domain>/...` via `WEBHOOK_URL`.

## Upgrades

```sh
git pull
docker compose up -d --build
```

This rebuilds the Go app and pulls the latest listmonk/n8n/Caddy images
(`docker compose pull` first if you want to see what changes).
Migrations run automatically on boot (GORM AutoMigrate + idempotent seed
backfills). The site briefly drops connections while the app container
restarts.

## Backups

What matters: the site Postgres database, the `uploads/` volume
(admin-uploaded files), the two apps' databases on `appsdb`, the
listmonk uploads volume and the n8n data volume (plus
`N8N_ENCRYPTION_KEY` from `.env` — without it, restored n8n credentials
are unreadable).

```sh
./scripts/backup.sh
```

Writes `backups/<timestamp>/` with one custom-format pg_dump per
database (`rodent_acoustics`, `listmonk`, `n8n`) and tars of the three
volumes, keeping the newest 14. Cron example (daily at 03:17):

```cron
17 3 * * * cd /opt/rodent-acoustics && ./scripts/backup.sh >> backups/backup.log 2>&1
```

Copy `backups/` off-server (rsync/S3) — a backup on the same disk is not
a backup.

## Restore

```sh
# Site database (custom-format dump):
cat backups/<ts>/rodent_acoustics.dump | \
  docker compose exec -T db \
  pg_restore -U rodent -d rodent_acoustics --clean --if-exists

# Apps databases (same pattern; db is listmonk | n8n):
cat backups/<ts>/<db>.dump | \
  docker compose exec -T appsdb \
  pg_restore -U rodent_apps -d <db> --clean --if-exists

# Volumes:
docker run --rm -v rodent-acoustics_uploads:/uploads \
  -v "$PWD/backups/<ts>":/in alpine:3.21 \
  sh -c 'tar xzf /in/uploads.tar.gz -C /uploads'
docker run --rm -v rodent-acoustics_listmonk_uploads:/uploads \
  -v "$PWD/backups/<ts>":/in alpine:3.21 \
  sh -c 'tar xzf /in/listmonk-uploads.tar.gz -C /uploads'
docker run --rm -v rodent-acoustics_n8n_data:/n8n \
  -v "$PWD/backups/<ts>":/in alpine:3.21 \
  sh -c 'tar xzf /in/n8n-data.tar.gz -C /n8n'

docker compose restart
```

## Operations cheat sheet

```sh
# Health
curl https://<domain>/api/v1/health
docker compose ps

# Logs
docker compose logs -f app
docker compose logs -f caddy
docker compose logs -f listmonk
docker compose logs -f n8n

# Database shells
docker compose exec db psql -U rodent rodent_acoustics
docker compose exec appsdb psql -U rodent_apps listmonk

# Rebuild just the app (e.g. after a content-only change you baked in)
docker compose up -d --build app
```

## Secrets and rotation

- `SESSION_SECRET` — rotating it invalidates the current admin session
  (7-day cookie); the admin just logs in again. Nothing else depends on it.
- `POSTGRES_PASSWORD` — to rotate, change it in `.env`, then
  `ALTER USER rodent WITH PASSWORD '<new>';` inside `psql`, then
  `up -d` to recreate the app with the new DSN. (The db container keeps
  its existing data volume; `POSTGRES_PASSWORD` only applies on first
  initialisation.)
- `ADMIN_PASSWORD` — only read when the users table is empty. Rotate the
  live password from the admin portal, not the env file.
- `APPS_POSTGRES_PASSWORD` — same pattern as `POSTGRES_PASSWORD`, but the
  `ALTER USER rodent_apps ...` must run against `appsdb`, and both apps
  pick the new value up from `.env` on recreate.
- `N8N_ENCRYPTION_KEY` — **do not rotate casually**: it encrypts every
  credential stored in n8n. Rotating it orphans them all.

## Booking notifications (SMTP)

Without `SMTP_*` the server logs bookings instead of emailing. To enable
email, fill in `SMTP_HOST/PORT/USER/PASS/FROM` and
`BOOKING_NOTIFY_EMAIL` in `.env` and `up -d` the app.

## Local prod rehearsal

To test the whole stack on a workstation:

```sh
cp .env.example .env      # DOMAIN=localhost, any passwords
$EDITOR .env              # set DOMAIN=localhost + generate the secrets
docker compose up -d db appsdb
docker compose run --rm listmonk ./listmonk --install --yes
docker compose up -d --build
open http://localhost
```

Caddy serves `localhost` (and `n8n.localhost` etc.) with its internal
CA — the browser will warn about the certificate; that's expected
locally. HTTPS-only behaviour (`SECURE_COOKIES=true`) works because Caddy
terminates TLS.

(Ordinary development doesn't need any of this: `docker compose up -d db`
plus the natively-run API and Vite dev server — see AGENTS.md.)

## App layout under other-apps/

`other-apps/` holds only supporting files — the apps run from the single
root `docker-compose.yml` via its `include:`:

| Path | What |
| --- | --- |
| `other-apps/docker-compose.yml` | `appsdb` + `listmonk` + `n8n` services, included by the root compose file |
| `other-apps/Caddyfile` | The two subdomain blocks, imported by the root `Caddyfile` via `apps.d/` |
| `other-apps/listmonk/config.toml` | Minimal listmonk config (address + DB; everything else lives in its Settings UI) |
| `other-apps/postgres-init/` | Creates the `listmonk` and `n8n` databases on first boot |
| `other-apps/README.md` | App-specific notes (listmonk/n8n first-run; hi.events on its own node) |
