# Deployment

rodentacoustics.ca ships as one Docker Compose stack: Caddy (automatic
HTTPS) in front of the Go server (SPA + API + print plates embedded in a
single static binary) and Postgres. Only ports 80/443 are published;
Postgres and the app live on an internal network.

## Server requirements

- A VPS with Docker + the Compose plugin (`docker compose version`)
- DNS A/AAAA record for the domain pointing at the server
- Ports 80 and 443 open (Caddy needs both for the ACME challenge; 443/udp
  enables HTTP/3)

## First deploy

```sh
git clone <repo> && cd rodent-acoustics
cp .env.prod.example .env.prod
$EDITOR .env.prod          # DOMAIN, POSTGRES_PASSWORD, SESSION_SECRET, ADMIN_*
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d --build
```

Generate secrets with `openssl rand -hex 32`.

On first boot the server creates the schema and seeds the admin account
from `ADMIN_EMAIL`/`ADMIN_PASSWORD` (only when the users table is empty).
Sign in at `https://<domain>/admin` and change the password immediately.

Caddy provisions the TLS certificate on first request — watch
`docker compose -f docker-compose.prod.yml logs -f caddy` if the domain
doesn't come up (usually DNS or a firewall blocking port 80).

## Upgrades

```sh
git pull
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d --build
```

Migrations run automatically on boot (GORM AutoMigrate + idempotent seed
backfills). The site briefly drops connections while the app container
restarts.

## Backups

Two things matter: the Postgres database and the `uploads/` volume
(admin-uploaded files — agreement PDF is also re-dropped from the binary
on every boot, but operator uploads are not).

```sh
./scripts/backup.sh
```

Writes `backups/<timestamp>/rodent_acoustics.dump` (custom-format
pg_dump) and `uploads.tar.gz`, keeping the newest 14. Cron example
(daily at 03:17):

```cron
17 3 * * * cd /opt/rodent-acoustics && ./scripts/backup.sh >> backups/backup.log 2>&1
```

Copy `backups/` off-server (rsync/S3) — a backup on the same disk is not
a backup.

## Restore

```sh
# Database (custom-format dump):
cat backups/<ts>/rodent_acoustics.dump | \
  docker compose -f docker-compose.prod.yml exec -T db \
  pg_restore -U rodent -d rodent_acoustics --clean --if-exists

# Uploads volume:
docker run --rm -v rodent-acoustics-prod_uploads:/uploads \
  -v "$PWD/backups/<ts>":/in alpine:3.21 \
  sh -c 'tar xzf /in/uploads.tar.gz -C /uploads'

docker compose -f docker-compose.prod.yml restart app
```

## Operations cheat sheet

```sh
# Health
curl https://<domain>/api/v1/health
docker compose -f docker-compose.prod.yml ps

# Logs
docker compose -f docker-compose.prod.yml logs -f app
docker compose -f docker-compose.prod.yml logs -f caddy

# Database shell
docker compose -f docker-compose.prod.yml exec db psql -U rodent rodent_acoustics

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

## Booking notifications (SMTP)

Without `SMTP_*` the server logs bookings instead of emailing. To enable
email, fill in `SMTP_HOST/PORT/USER/PASS/FROM` and
`BOOKING_NOTIFY_EMAIL` in `.env.prod` and `up -d` the app.

## Local prod rehearsal

To test the whole stack on a workstation:

```sh
cp .env.prod.example .env.prod   # DOMAIN=localhost, any passwords
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d --build
open http://localhost
```

Caddy serves `localhost` with its internal CA — the browser will warn
about the certificate; that's expected locally. HTTPS-only behaviour
(`SECURE_COOKIES=true`) works because Caddy terminates TLS.

## Other apps (hi.events, listmonk, n8n)

`other-apps/` is a standalone compose project (`rodent-apps`) hosting
hi.events (`events.<domain>`), listmonk (`newsletter.<domain>`) and n8n
(`n8n.<domain>`) on the same VPS. It publishes no ports — the main
stack's Caddy reverse-proxies the three subdomains over the shared
external `proxy` Docker network (`docker network create proxy`, one-time,
before first `up -d` of either stack). The subdomain blocks live in
`other-apps/Caddyfile`, mounted into the main Caddy at
`/etc/caddy/apps.d/` and picked up by the root `Caddyfile`'s
`import /etc/caddy/apps.d/*.caddy` — comment out that volume in
`docker-compose.prod.yml` to serve the main site alone, or run the apps
on a dedicated box with `other-apps/docker-compose.caddy.yml`. Deploy,
backup, restore and move-to-another-box steps live in
`other-apps/README.md`; its secrets live in `other-apps/.env`
(gitignored), separate from `.env.prod`.

One-time server setup:

```sh
docker network create proxy
cd other-apps && cp .env.example .env && $EDITOR .env
docker compose --env-file .env up -d postgres
docker compose --env-file .env run --rm listmonk ./listmonk --install --yes
docker compose --env-file .env up -d
```

Plus DNS A/AAAA records for `events.`, `newsletter.` and `n8n.` — Caddy
provisions the certs on first request.
