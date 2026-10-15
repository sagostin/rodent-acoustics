# other-apps — supporting files for hi.events, listmonk, n8n

The three apps run as services in the repo-root `docker-compose.prod.yml`
(one Compose project with the main site, one Caddy, one internal
network). This directory holds only what doesn't fit in the compose
file:

| Path | What |
| --- | --- |
| `Caddyfile` | The `events.` / `newsletter.` / `n8n.` subdomain blocks. Mounted into the main Caddy at `/etc/caddy/apps.d/01-apps.caddy` and imported by the repo-root `Caddyfile` via `import /etc/caddy/apps.d/*.caddy`. Also usable standalone if the apps ever move to a dedicated box. |
| `hi.events/` | **Git clone of the upstream repo** (gitignored — created at deploy time, see docs/deployment.md). Build context for the `hievents` service (`Dockerfile.all-in-one`) and home of its own `docker/all-in-one/.env`. |
| `listmonk/config.toml` | Minimal listmonk config — listen address + DB connection. Everything else (root URL, SMTP, admin users) lives in the database via listmonk's Settings UI. |
| `postgres-init/00-create-dbs.sql` | Creates the `hi-events`, `listmonk` and `n8n` databases when the `appsdb` volume is first initialised. |

| Subdomain | App | Container |
|---|---|---|
| `events.<DOMAIN>` | hi.events (all-in-one, built from source) | `hievents:80` |
| `newsletter.<DOMAIN>` | listmonk | `listmonk:9000` |
| `n8n.<DOMAIN>` | n8n (admin + webhooks) | `n8n:5678` |

Deploy, first-run, backup/restore and upgrade steps live in
[docs/deployment.md](../docs/deployment.md). The short version of the
app-specific bits:

## hi.events

Follows upstream's quick-start
(https://hi.events/docs/getting-started/quick-start-self-hosted):

```sh
git clone https://github.com/HiEventsDev/hi.events.git other-apps/hi.events
cd other-apps/hi.events/docker/all-in-one
cp .env.example .env
echo base64:$(openssl rand -base64 32)   # → APP_KEY in .env
openssl rand -base64 32                  # → JWT_SECRET in .env
```

Everything secret stays in that `.env` (`APP_KEY`, `JWT_SECRET`,
`MAIL_*`, `STRIPE_*`). The URL- and URL-adjacent vars in it are
**overridden by `docker-compose.prod.yml`** from `DOMAIN`, so you never
need to touch them — edit only secrets. Use a transactional mail
provider **separate** from the main site's booking SMTP (deliverability
isolation for order confirmations).

Upgrade: `git -C other-apps/hi.events pull` (optionally pin to a release
tag instead of `main`), then `up -d --build hievents` from the repo
root.

## listmonk

One-time schema install (before the first full `up -d`):

```sh
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d appsdb
docker compose -f docker-compose.prod.yml --env-file .env.prod \
  run --rm listmonk ./listmonk --install --yes
```

Then at `https://newsletter.<DOMAIN>/admin`: first-run superadmin →
Settings → General → root URL → `https://newsletter.<DOMAIN>` →
Settings → SMTP → a **bulk-capable** provider with SPF/DKIM on its
sending subdomain.

## n8n

`https://n8n.<DOMAIN>` → create the owner account. `WEBHOOK_URL` is set
in the compose file, so webhook URLs render correctly out of the box.
Back up `N8N_ENCRYPTION_KEY` (in `.env.prod`) — it encrypts every stored
credential.

## If the apps ever outgrow this box

`other-apps/Caddyfile` is a complete standalone Caddyfile by design:
extract the `appsdb`/`redis`/`hievents`/`listmonk`/`n8n` services into a
compose file on the new box (an earlier revision of this repo had exactly
that file — see git history), publish 80/443 with a Caddy using this
Caddyfile, restore the dumps, flip DNS, and comment out the `apps.d`
mount in the old box's `docker-compose.prod.yml`.
