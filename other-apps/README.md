# other-apps — hi.events, listmonk, n8n

Third-party apps riding alongside rodentacoustics.ca on the same VPS.
Standalone compose project (`rodent-apps`): **no ports are published** —
the main site's Caddy reaches these containers over the shared external
`proxy` Docker network, and terminates TLS for the three subdomains:

| Subdomain | App | Container |
|---|---|---|
| `events.<DOMAIN>` | hi.events (all-in-one) | `hievents:80` |
| `newsletter.<DOMAIN>` | listmonk | `listmonk:9000` |
| `n8n.<DOMAIN>` | n8n (admin + webhooks) | `n8n:5678` |

All three apps share one Postgres container (`hi-events`, `listmonk`, and
`n8n` databases, created by `postgres-init/` on first boot). hi.events
additionally has its own Redis.

## Caddy layout — one file, two deployment shapes

`other-apps/Caddyfile` holds the three subdomain blocks and is written to
work both ways:

- **Same node (default):** `docker-compose.prod.yml` mounts it into the
  main Caddy at `/etc/caddy/apps.d/01-apps.caddy`, where the repo-root
  `Caddyfile` picks it up via `import /etc/caddy/apps.d/*.caddy`. To stop
  serving the apps on this node, comment out that one volume line and
  `up -d` the prod caddy — the import glob harmlessly matches nothing.
- **Dedicated box:** `docker-compose.caddy.yml` (override file) stands up
  a Caddy that uses `other-apps/Caddyfile` as its *entire* config and
  publishes 80/443. See "Moving to another box" below.

In both cases TLS is automatic once DNS points at the serving box.

## First deploy

```sh
# 1. DNS: A/AAAA records for events., newsletter., n8n. → this server
# 2. Main stack must be up first (it owns the published 80/443 Caddy)
docker network create proxy   # one-time; safe if it already exists

# 3. Secrets
cp .env.example .env && $EDITOR .env
#    HIEVENTS_APP_KEY:     echo base64:$(openssl rand -base64 32)
#    HIEVENTS_JWT_SECRET:  openssl rand -base64 32
#    everything else:      openssl rand -hex 32

# 4. Database schema for listmonk (first boot only)
docker compose --env-file .env up -d postgres
docker compose --env-file .env run --rm listmonk ./listmonk --install --yes

# 5. Everything up
docker compose --env-file .env up -d
```

Then:

- **hi.events** — visit `https://events.<DOMAIN>/auth/register`, create the
  organizer account, then set `HIEVENTS_DISABLE_REGISTRATION=true` in
  `.env` and `up -d` again. Connect Stripe in the dashboard when ready
  (replace the test keys in `.env`).
- **listmonk** — visit `https://newsletter.<DOMAIN>/admin` and complete the
  first-run superadmin setup, then Settings → General → set the root URL
  to `https://newsletter.<DOMAIN>`. Configure a **bulk-capable** SMTP
  provider (with SPF/DKIM on its sending subdomain) under Settings → SMTP.
- **n8n** — visit `https://n8n.<DOMAIN>` and create the owner account.
  Webhook URLs render as `https://n8n.<DOMAIN>/...` via `WEBHOOK_URL`.

Caddy provisions the three TLS certificates on first request — watch
`docker compose -f ../docker-compose.prod.yml logs -f caddy` if a
subdomain doesn't come up (usually DNS propagation).

## Upgrades

```sh
docker compose --env-file .env pull
docker compose --env-file .env up -d
```

hi.events and listmonk run their own migrations on boot. n8n upgrades are
likewise in-place; check the n8n release notes for breaking changes before
jumping major versions.

## Backups

```sh
./backup.sh
```

Writes `backups/<ts>/` with one custom-format pg_dump per database plus
`listmonk-uploads.tar.gz` and `n8n-data.tar.gz`, keeping the newest 14.
Cron example (offset from the main site's 03:17 job):

```cron
41 3 * * * cd /opt/rodent-acoustics/other-apps && ./backup.sh >> backups/backup.log 2>&1
```

Copy `backups/` off-server alongside the main site's backups.

## Restore

```sh
# Databases (custom-format dumps):
cat backups/<ts>/<db>.dump | docker compose --env-file .env exec -T postgres \
  pg_restore -U rodent_apps -d <db> --clean --if-exists

# listmonk uploads:
docker run --rm -v rodent-apps_listmonk_uploads:/uploads \
  -v "$PWD/backups/<ts>":/in alpine:3.21 \
  sh -c 'tar xzf /in/listmonk-uploads.tar.gz -C /uploads'

# n8n data:
docker run --rm -v rodent-apps_n8n_data:/n8n \
  -v "$PWD/backups/<ts>":/in alpine:3.21 \
  sh -c 'tar xzf /in/n8n-data.tar.gz -C /n8n'

docker compose --env-file .env restart
```

## Moving to another box

This directory is self-contained by design:

1. Copy `other-apps/` (including `.env` and the latest `backups/`) to the
   new server.
2. Bring the stack up *with* its own Caddy (the override file publishes
   80/443 and uses `./Caddyfile` as the whole config):
   ```sh
   docker network create proxy   # one-time on the new box
   docker compose -f docker-compose.yml -f docker-compose.caddy.yml \
     --env-file .env up -d
   ```
3. Restore the dumps per "Restore" above.
4. Flip the three DNS records to the new box; Caddy provisions fresh certs
   on first request.
5. On the main site's box, comment out the
   `./other-apps/Caddyfile:/etc/caddy/apps.d/01-apps.caddy:ro` volume in
   `docker-compose.prod.yml` and `up -d` its caddy — the main site now
   serves alone.

The main site never notices either way.

## Operations cheat sheet

```sh
docker compose --env-file .env ps
docker compose --env-file .env logs -f hievents
docker compose --env-file .env logs -f listmonk
docker compose --env-file .env logs -f n8n
docker compose --env-file .env exec postgres psql -U rodent_apps listmonk
```
