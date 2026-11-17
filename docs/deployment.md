# Deployment

rodentacoustics.ca is served by Caddy directly from `new-site/`. The same
Compose project runs listmonk (`newsletter.<domain>`), n8n (`n8n.<domain>`),
and their shared Postgres database. The old Vue/Go application and site
database are archived in `old-site/` and are not active services.

hi.events (`events.<domain>`) runs on its own node and is not part of this
stack.

## Server requirements

- A VPS with Docker and the Compose plugin (`docker compose version`)
- DNS A/AAAA records for the main domain and the `newsletter.` and `n8n.`
  subdomains
- Ports 80 and 443 open; 443/udp enables HTTP/3

The static site needs no application secrets, database, packages, or build.
The supporting apps still need the variables in `.env.example`.

## First deploy

```sh
git clone <repo> && cd rodent-acoustics
cp .env.example .env
$EDITOR .env
# Set DOMAIN, APPS_POSTGRES_PASSWORD, and N8N_ENCRYPTION_KEY.

# Initialize the supporting apps' database and listmonk schema.
docker compose up -d appsdb
docker compose run --rm listmonk ./listmonk --install --yes

# Start Caddy and both apps.
docker compose up -d
```

Generate secrets with `openssl rand -hex 32`. Caddy provisions TLS on first
request; inspect `docker compose logs -f caddy` if DNS or firewall problems
prevent issuance.

Complete the supporting apps' first-run setup:

- **listmonk:** open `https://newsletter.<domain>/admin`, create the
  superadmin, set the root URL to `https://newsletter.<domain>`, and configure
  a bulk-capable SMTP provider.
- **n8n:** open `https://n8n.<domain>` and create the owner account.

## One-time cutover from the legacy application

Before deploying the static revision to an existing server:

1. **While the old `db` service is still running and before `git pull`,** run
   the old backup script one final time:

   ```sh
   ./scripts/backup.sh
   ```

2. Copy the resulting `rodent_acoustics.dump` and `uploads.tar.gz` to safe
   off-server storage outside `backups/`. The active 14-snapshot pruning will
   eventually remove historical timestamp directories, including legacy files.
3. Pull the static revision and apply it:

   ```sh
   git pull
   docker compose up -d --remove-orphans
   ```

   `--remove-orphans` stops and removes the retired `app` and `db` containers.
   It does not delete their named volumes. Leave `rodent-acoustics_pgdata` and
   `rodent-acoustics_uploads` intact for recovery.

4. Verify the static page, a QR redirect, and the supporting apps:

   ```sh
   curl -I https://<domain>/
   curl -I https://<domain>/b/218-01
   curl -I https://newsletter.<domain>/
   curl -I https://n8n.<domain>/
   ```

Never use `docker compose down -v`, `docker volume prune`, or manual volume
removal for this cutover.

## Upgrades

```sh
git pull
docker compose pull       # optional: refresh Caddy and supporting-app images
docker compose up -d
```

There is no frontend or Go build and no site migration. Static files are read
from the bind mount; Compose recreates Caddy when its configuration changes.

## Backups

Active backups cover the listmonk and n8n databases, listmonk uploads, and n8n
data. Also preserve `N8N_ENCRYPTION_KEY` from `.env`; without it, restored n8n
credentials are unreadable. The static site's source is preserved in git.

```sh
./scripts/backup.sh
```

Each run writes `backups/<timestamp>/` and retains the newest 14 snapshots.
Cron example:

```cron
17 3 * * * cd /opt/rodent-acoustics && ./scripts/backup.sh >> backups/backup.log 2>&1
```

Copy backups off-server. A backup on the same disk is not a backup.

## Restore

Restore the supporting apps from their database dumps:

```sh
cat backups/<ts>/listmonk.dump | \
  docker compose exec -T appsdb \
  pg_restore -U rodent_apps -d listmonk --clean --if-exists
cat backups/<ts>/n8n.dump | \
  docker compose exec -T appsdb \
  pg_restore -U rodent_apps -d n8n --clean --if-exists
```

Restore the app volumes when required:

```sh
docker run --rm -v rodent-acoustics_listmonk_uploads:/uploads \
  -v "$PWD/backups/<ts>":/in alpine:3.21 \
  sh -c 'tar xzf /in/listmonk-uploads.tar.gz -C /uploads'
docker run --rm -v rodent-acoustics_n8n_data:/n8n \
  -v "$PWD/backups/<ts>":/in alpine:3.21 \
  sh -c 'tar xzf /in/n8n-data.tar.gz -C /n8n'

docker compose restart
```

Legacy site database/uploads restore instructions remain in
`old-site/docs/deployment.md`; those resources are not managed by the active
Compose configuration.

## Operations cheat sheet

```sh
# Main site and legacy redirect
curl -I https://<domain>/
curl -I https://<domain>/b/218-01

docker compose ps
docker compose logs -f caddy
docker compose logs -f listmonk
docker compose logs -f n8n

# Supporting apps database
docker compose exec appsdb psql -U rodent_apps listmonk
```

## Secrets and rotation

- `APPS_POSTGRES_PASSWORD` — update `.env`, then change the existing role in
  `appsdb` with `ALTER USER rodent_apps WITH PASSWORD '<new>';`, then run
  `docker compose up -d`. Changing `.env` alone does not rotate Postgres.
- `N8N_ENCRYPTION_KEY` — **do not rotate casually.** It encrypts every n8n
  credential; changing it makes existing stored credentials unreadable.

The old site session, admin, site Postgres, and booking SMTP variables are no
longer active. Their historical documentation remains under `old-site/`.

## Local rehearsal

```sh
cp .env.example .env
$EDITOR .env              # DOMAIN=localhost plus generated app secrets
docker compose up -d appsdb
docker compose run --rm listmonk ./listmonk --install --yes
docker compose up -d
open https://localhost
```

Caddy uses its internal CA for `localhost`, so the browser certificate warning
is expected. The app subdomains are available as `newsletter.localhost` and
`n8n.localhost`.

For a lightweight HTML-only preview without Docker, use:

```sh
python3 -m http.server 8000 --directory new-site
```

The Python preview does not implement the production Caddy redirects.

## App layout under other-apps/

| Path | What |
| --- | --- |
| `other-apps/docker-compose.yml` | `appsdb`, listmonk, and n8n services included by root Compose |
| `other-apps/Caddyfile` | Subdomain blocks imported by the root Caddyfile |
| `other-apps/listmonk/config.toml` | Listmonk listen address and database connection |
| `other-apps/postgres-init/` | Creates listmonk/n8n databases on first `appsdb` initialization |
| `other-apps/README.md` | App-specific notes and standalone-migration guidance |
