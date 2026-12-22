# Deployment

rodentacoustics.ca is served by Caddy directly from `new-site/`. The same
Compose project runs listmonk (`newsletter.<domain>`), n8n (`n8n.<domain>`),
and their shared Postgres database. The old Vue/Go application and site
database are archived in `old-site/` and are not active services.

hi.events (`events.<domain>`) runs on its own node and is not part of this
stack.

Nginx Proxy Manager (NPM) runs on a **separate node** and sits in front of
everything: it terminates TLS and forwards plain HTTP to Caddy's port on this
node's private address (`CADDY_BIND`). Caddy trusts `X-Forwarded-*` headers
only from the NPM node's IP (`TRUSTED_PROXIES`), so logs and the apps see
real client IPs.

## Server requirements

- A VPS with Docker and the Compose plugin (`docker compose version`)
- Nginx Proxy Manager on another node, owning the public ports 80 and 443
- A private path between the two nodes (LAN, VPC, Tailscale, or WireGuard)
- DNS A/AAAA records for the main domain, `www.`, and the `newsletter.` and
  `n8n.` subdomains pointing at the NPM node, not at this one

The static site needs no application secrets, database, packages, or build.
The supporting apps still need the variables in `.env.example`.

## First deploy

```sh
git clone <repo> && cd rodent-acoustics
cp .env.example .env
$EDITOR .env
# Set DOMAIN, APPS_POSTGRES_PASSWORD, N8N_ENCRYPTION_KEY, and the NPM
# addresses CADDY_BIND (this node's private IP:port) and TRUSTED_PROXIES
# (the NPM node's IP).

# Initialize the supporting apps' database and listmonk schema.
docker compose up -d appsdb
docker compose run --rm listmonk ./listmonk --install --yes

# Start Caddy and both apps.
docker compose up -d
```

Generate secrets with `openssl rand -hex 32`. Then add the proxy hosts in
NPM (next section); NPM, not Caddy, issues the certificates.

## Nginx Proxy Manager

NPM runs on its own node. In this repo's `.env` on the app node set:

```sh
CADDY_BIND=10.0.0.5:8080     # this node's private IP : port NPM forwards to
TRUSTED_PROXIES=10.0.0.2     # the NPM node's IP as seen from this node
```

Use the address the NPM node actually connects *from* — its LAN/VPC or
tunnel IP. To confirm, temporarily set `TRUSTED_PROXIES` to something else,
make a request through NPM, and check `remote_ip` in
`docker compose logs caddy` (with access logging on), or look at
`ss -tn` on this node during a request.

Never bind `CADDY_BIND` to `0.0.0.0` or a public IP. Docker-published ports
skip ufw/firewalld `INPUT` rules, so a firewall alone does not protect them.
If the only path between the nodes is the public internet, put a
WireGuard/Tailscale tunnel between them and bind to the tunnel IP.

Check reachability from the NPM node before adding hosts:

```sh
curl -sI http://10.0.0.5:8080/ -H 'Host: <domain>'   # expect 200
```

Create one proxy host per hostname, all with the same upstream (the
`CADDY_BIND` IP and port):

| Domain names | Scheme | Forward hostname | Port | Websockets |
| --- | --- | --- | --- | --- |
| `<domain>`, `www.<domain>` | http | `10.0.0.5` | 8080 | off |
| `newsletter.<domain>` | http | `10.0.0.5` | 8080 | off |
| `n8n.<domain>` | http | `10.0.0.5` | 8080 | **on** |

On each host's **SSL** tab: request a Let's Encrypt certificate, and enable
Force SSL, HTTP/2, and HSTS. Leave "Block common exploits" on.

NPM already sends `Host`, `X-Real-IP`, `X-Forwarded-For`, and
`X-Forwarded-Proto` on every proxy host. Do not repeat `proxy_set_header`
in the Advanced tab: NPM puts that text at `server` level, and nginx ignores
server-level `proxy_set_header` once the generated `location /` sets its own.
For the `n8n.` host, paste this into **Advanced** so long executions and the
editor's websocket are not cut off at nginx's 60-second default:

```nginx
proxy_read_timeout 3600s;
proxy_send_timeout 3600s;
```

For `newsletter.`, raise the upload limit if listmonk media uploads fail:

```nginx
client_max_body_size 50m;
```

On the Caddy side, the global `servers` block in `Caddyfile` sets
`trusted_proxies static {$TRUSTED_PROXIES}` with `trusted_proxies_strict`,
so `{client_ip}` is the visitor's address and NPM's
`X-Forwarded-Proto: https` passes through to listmonk and n8n. n8n
additionally has `N8N_PROXY_HOPS=2` (NPM → Caddy). Requests reaching Caddy
from any other address have their forwarded headers ignored.

Check the chain:

```sh
docker compose logs -f caddy     # no TLS/ACME activity expected
curl -I https://<domain>/        # served via NPM
```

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

Copy backups off-server. A backup on the same disk is not a backup. NPM's
own data (proxy hosts, certificates) lives in its stack and needs its own
backup.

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

## Migrating to a new server

`scripts/migrate-export.sh` writes one bundle with both database dumps, the
listmonk uploads and n8n data volumes, the root `.env` (including
`N8N_ENCRYPTION_KEY`), the running image versions, and checksums.
`scripts/migrate-import.sh` restores it on a fresh clone.

On the **old** server, for the final cutover (leaves listmonk/n8n stopped so
nothing is written after the snapshot):

```sh
./scripts/migrate-export.sh --keep-stopped
# Optionally include Nginx Proxy Manager's data dir (db + certificates):
#   sudo NPM_DIR=/opt/npm ./scripts/migrate-export.sh --keep-stopped
scp backups/rodent-migration-<ts>.tar newhost:/opt/rodent-acoustics/backups/
```

Without `--keep-stopped` the apps are paused only during the export, which
suits a rehearsal run.

On the **new** server, from a fresh clone:

```sh
./scripts/migrate-import.sh backups/rodent-migration-<ts>.tar
```

It verifies checksums, installs the bundled `.env` (or refuses if an
existing `.env` has a different `N8N_ENCRYPTION_KEY`), checks that
`CADDY_BIND` is an address on the new node, initialises `appsdb`, restores both databases and volumes, runs
`listmonk --upgrade` (a no-op when versions match), and starts the stack.
It refuses to overwrite an existing `apps_pgdata` volume unless given
`--force`. Do not run `listmonk --install` on the new server.

The bundled `.env` carries the **old** node's `CADDY_BIND`; the import stops
until you set it (and `TRUSTED_PROXIES`, if NPM is reached differently) for
the new node. After the import, repoint the NPM proxy hosts' forward IP at
the new node — DNS does not change, because it points at NPM. `NPM_DIR` is
only for an NPM that lives on the server being migrated.

The images are `:latest`; if the new server should run exactly the old
versions, pin the tags listed in the bundle's `MANIFEST.txt` before
importing. The bundle contains secrets: transfer it with `scp`/`rsync` and
delete it from both servers once the move is confirmed.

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
$EDITOR .env              # DOMAIN=localhost, CADDY_BIND=127.0.0.1:8080,
                          # TRUSTED_PROXIES=127.0.0.1, generated app secrets
docker compose up -d appsdb
docker compose run --rm listmonk ./listmonk --install --yes
docker compose up -d
open http://localhost:8080
```

The app subdomains answer at `http://newsletter.localhost:8080` and
`http://n8n.localhost:8080`.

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
