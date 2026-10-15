# Deployment

rodentacoustics.ca ships as one Docker Compose stack: Caddy (automatic
HTTPS) in front of the Go server (SPA + API + print plates embedded in a
single static binary) and Postgres. The same compose file also runs the
third-party apps — hi.events (`events.<domain>`), listmonk
(`newsletter.<domain>`) and n8n (`n8n.<domain>`) — which Caddy
reverse-proxies on their subdomains. Only ports 80/443 are published;
everything else lives on one internal network.

## Server requirements

- A VPS with Docker + the Compose plugin (`docker compose version`) —
  **≥ 4 GB RAM** (the site is light; hi.events' all-in-one container is
  the heavy tenant)
- DNS A/AAAA records for the domain **and** the `events.`, `newsletter.`
  and `n8n.` subdomains pointing at the server
- Ports 80 and 443 open (Caddy needs both for the ACME challenge; 443/udp
  enables HTTP/3)

## First deploy

```sh
git clone <repo> && cd rodent-acoustics

# 1. Main stack secrets
cp .env.prod.example .env.prod
$EDITOR .env.prod          # DOMAIN, POSTGRES_PASSWORD, SESSION_SECRET,
                           # ADMIN_*, APPS_POSTGRES_PASSWORD, N8N_ENCRYPTION_KEY

# 2. hi.events — upstream's own quick-start, vendored into other-apps/
#    (https://hi.events/docs/getting-started/quick-start-self-hosted)
git clone https://github.com/HiEventsDev/hi.events.git other-apps/hi.events
cp other-apps/hi.events/docker/all-in-one/.env.example \
   other-apps/hi.events/docker/all-in-one/.env
echo base64:$(openssl rand -base64 32)   # → APP_KEY
openssl rand -base64 32                  # → JWT_SECRET
$EDITOR other-apps/hi.events/docker/all-in-one/.env
#    Set APP_KEY + JWT_SECRET, then MAIL_* (a transactional provider
#    separate from the booking SMTP) and STRIPE_* when you have them.
#    The URL/VITE vars in that file are overridden by docker-compose —
#    you don't need to touch them.

# 3. Boot the databases, then install listmonk's schema (first boot only)
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d db appsdb
docker compose -f docker-compose.prod.yml --env-file .env.prod \
  run --rm listmonk ./listmonk --install --yes

# 4. Everything up
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d --build
```

Generate secrets with `openssl rand -hex 32` (except hi.events' two keys,
which use base64 as shown — per upstream's README).

On first boot the server creates the schema and seeds the admin account
from `ADMIN_EMAIL`/`ADMIN_PASSWORD` (only when the users table is empty).
Sign in at `https://<domain>/admin` and change the password immediately.

Caddy provisions the TLS certificates on first request — watch
`docker compose -f docker-compose.prod.yml logs -f caddy` if a domain
doesn't come up (usually DNS or a firewall blocking port 80).

### First-login setup for the apps

- **hi.events** — `https://events.<domain>/auth/register`, create the
  organizer account, then set `APP_DISABLE_REGISTRATION=true` in
  `other-apps/hi.events/docker/all-in-one/.env` and `up -d` again.
  Connect Stripe in its dashboard when ready.
- **listmonk** — `https://newsletter.<domain>/admin`, complete the
  first-run superadmin setup, then Settings → General → root URL →
  `https://newsletter.<domain>`. Configure a **bulk-capable** SMTP
  provider (SPF/DKIM on its sending subdomain) under Settings → SMTP.
- **n8n** — `https://n8n.<domain>`, create the owner account. Webhook
  URLs render as `https://n8n.<domain>/...` via `WEBHOOK_URL`.

## Upgrades

```sh
git pull
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d --build
```

This rebuilds the Go app and pulls the latest listmonk/n8n/Caddy images
(`docker compose ... pull` first if you want to see what changes).
Migrations run automatically on boot (GORM AutoMigrate + idempotent seed
backfills). The site briefly drops connections while the app container
restarts.

To upgrade **hi.events**, update the vendored clone and rebuild:

```sh
git -C other-apps/hi.events pull
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d --build hievents
```

hi.events runs its own migrations on boot. Check its release notes
before jumping versions; pinning the clone to a release tag
(`git -C other-apps/hi.events checkout vX.Y.Z`) is safer than tracking
`main`.

## Backups

What matters: the site Postgres database, the `uploads/` volume
(admin-uploaded files), the three apps' databases on `appsdb`, the
listmonk uploads volume and the n8n data volume (plus
`N8N_ENCRYPTION_KEY` from `.env.prod` — without it, restored n8n
credentials are unreadable).

```sh
./scripts/backup.sh
```

Writes `backups/<timestamp>/` with one custom-format pg_dump per
database (`rodent_acoustics`, `hi-events`, `listmonk`, `n8n`) and tars
of the three volumes, keeping the newest 14. Cron example (daily at
03:17):

```cron
17 3 * * * cd /opt/rodent-acoustics && ./scripts/backup.sh >> backups/backup.log 2>&1
```

Copy `backups/` off-server (rsync/S3) — a backup on the same disk is not
a backup.

## Restore

```sh
# Site database (custom-format dump):
cat backups/<ts>/rodent_acoustics.dump | \
  docker compose -f docker-compose.prod.yml exec -T db \
  pg_restore -U rodent -d rodent_acoustics --clean --if-exists

# Apps databases (same pattern; db is hi-events | listmonk | n8n):
cat backups/<ts>/<db>.dump | \
  docker compose -f docker-compose.prod.yml exec -T appsdb \
  pg_restore -U rodent_apps -d <db> --clean --if-exists

# Volumes:
docker run --rm -v rodent-acoustics-prod_uploads:/uploads \
  -v "$PWD/backups/<ts>":/in alpine:3.21 \
  sh -c 'tar xzf /in/uploads.tar.gz -C /uploads'
docker run --rm -v rodent-acoustics-prod_listmonk_uploads:/uploads \
  -v "$PWD/backups/<ts>":/in alpine:3.21 \
  sh -c 'tar xzf /in/listmonk-uploads.tar.gz -C /uploads'
docker run --rm -v rodent-acoustics-prod_n8n_data:/n8n \
  -v "$PWD/backups/<ts>":/in alpine:3.21 \
  sh -c 'tar xzf /in/n8n-data.tar.gz -C /n8n'

docker compose -f docker-compose.prod.yml restart
```

## Operations cheat sheet

```sh
# Health
curl https://<domain>/api/v1/health
docker compose -f docker-compose.prod.yml ps

# Logs
docker compose -f docker-compose.prod.yml logs -f app
docker compose -f docker-compose.prod.yml logs -f caddy
docker compose -f docker-compose.prod.yml logs -f hievents
docker compose -f docker-compose.prod.yml logs -f listmonk
docker compose -f docker-compose.prod.yml logs -f n8n

# Database shells
docker compose -f docker-compose.prod.yml exec db psql -U rodent rodent_acoustics
docker compose -f docker-compose.prod.yml exec appsdb psql -U rodent_apps listmonk

# Rebuild just the app (e.g. after a content-only change you baked in)
docker compose -f docker-compose.prod.yml up -d --build app
```

## Secrets and rotation

- `SESSION_SECRET` — rotating it invalidates the current admin session
  (7-day cookie); the admin just logs in again. Nothing else depends on it.
- `POSTGRES_PASSWORD` — to rotate, change it in `.env.prod`, then
  `ALTER USER rodent WITH PASSWORD '<new>';` inside `psql`, then
  `up -d` to recreate the app with the new DSN. (The db container keeps
  its existing data volume; `POSTGRES_PASSWORD` only applies on first
  initialisation.)
- `ADMIN_PASSWORD` — only read when the users table is empty. Rotate the
  live password from the admin portal, not the env file.
- `APPS_POSTGRES_PASSWORD` — same pattern as `POSTGRES_PASSWORD`, but the
  `ALTER USER rodent_apps ...` must run against `appsdb`, and all three
  apps pick the new value up from `.env.prod` on recreate.
- `N8N_ENCRYPTION_KEY` — **do not rotate casually**: it encrypts every
  credential stored in n8n. Rotating it orphans them all.
- hi.events `APP_KEY` / `JWT_SECRET` — rotating logs out all hi.events
  users and invalidates signed URLs; edit them in
  `other-apps/hi.events/docker/all-in-one/.env` and `up -d hievents`.

## Booking notifications (SMTP)

Without `SMTP_*` the server logs bookings instead of emailing. To enable
email, fill in `SMTP_HOST/PORT/USER/PASS/FROM` and
`BOOKING_NOTIFY_EMAIL` in `.env.prod` and `up -d` the app.

## Local prod rehearsal

To test the whole stack on a workstation:

```sh
cp .env.prod.example .env.prod   # DOMAIN=localhost, any passwords
git clone https://github.com/HiEventsDev/hi.events.git other-apps/hi.events
cp other-apps/hi.events/docker/all-in-one/.env.example \
   other-apps/hi.events/docker/all-in-one/.env
#   fill APP_KEY + JWT_SECRET as in "First deploy"
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d db appsdb
docker compose -f docker-compose.prod.yml --env-file .env.prod \
  run --rm listmonk ./listmonk --install --yes
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d --build
open http://localhost
```

Caddy serves `localhost` (and `events.localhost` etc.) with its internal
CA — the browser will warn about the certificate; that's expected
locally. HTTPS-only behaviour (`SECURE_COOKIES=true`) works because Caddy
terminates TLS.

## App layout under other-apps/

`other-apps/` holds only supporting files — the apps run from the single
`docker-compose.prod.yml`:

| Path | What |
| --- | --- |
| `other-apps/Caddyfile` | The three subdomain blocks, imported by the root `Caddyfile` via `apps.d/` |
| `other-apps/hi.events/` | Upstream clone (gitignored) — build context + its own `docker/all-in-one/.env` |
| `other-apps/listmonk/config.toml` | Minimal listmonk config (address + DB; everything else lives in its Settings UI) |
| `other-apps/postgres-init/` | Creates the `hi-events`, `listmonk`, `n8n` databases on first boot |
| `other-apps/README.md` | App-specific notes (hi.events env, listmonk/n8n first-run) |
