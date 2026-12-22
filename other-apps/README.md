# other-apps — supporting files for listmonk & n8n

The two apps run as services in the single repo-root
`docker-compose.yml` (one Compose project with the main site, one Caddy,
one internal network) via its `include:` of
`other-apps/docker-compose.yml`. This directory holds only what doesn't
fit in a compose service definition:

| Path | What |
| --- | --- |
| `docker-compose.yml` | `appsdb` (shared Postgres), `listmonk`, `n8n`. Included by the root compose file — never run standalone. |
| `Caddyfile` | The `newsletter.` / `n8n.` subdomain blocks. Mounted into the main Caddy at `/etc/caddy/apps.d/01-apps.caddy` and imported by the repo-root `Caddyfile` via `import /etc/caddy/apps.d/*.caddy`. Also usable standalone if the apps ever move to a dedicated box. |
| `listmonk/config.toml` | Minimal listmonk config — listen address + DB connection. Everything else (root URL, SMTP, admin users) lives in the database via listmonk's Settings UI. |
| `postgres-init/00-create-dbs.sql` | Creates the `listmonk` and `n8n` databases when the `appsdb` volume is first initialised. |

| Subdomain | App | Container |
|---|---|---|
| `newsletter.<DOMAIN>` | listmonk | `listmonk:9000` |
| `n8n.<DOMAIN>` | n8n (admin + webhooks) | `n8n:5678` |

**hi.events** (`events.<DOMAIN>`) is NOT part of this stack — it runs on
its own node, deployed with upstream's all-in-one quick-start
(https://hi.events/docs/getting-started/quick-start-self-hosted). Its
DNS records point at that node; nothing in this repo references it.

Deploy, first-run, backup/restore and upgrade steps live in
[docs/deployment.md](../docs/deployment.md). The short version of the
app-specific bits:

## listmonk

One-time schema install (before the first full `up -d`):

```sh
docker compose up -d appsdb
docker compose run --rm listmonk ./listmonk --install --yes
```

Then at `https://newsletter.<DOMAIN>/admin`: first-run superadmin →
Settings → General → root URL → `https://newsletter.<DOMAIN>` →
Settings → SMTP → a **bulk-capable** provider with SPF/DKIM on its
sending subdomain.

## n8n

`https://n8n.<DOMAIN>` → create the owner account. `WEBHOOK_URL` is set
in the compose file, so webhook URLs render correctly out of the box.
Back up `N8N_ENCRYPTION_KEY` (in `.env`) — it encrypts every stored
credential.

## If the apps ever outgrow this box

`other-apps/Caddyfile` is a complete standalone Caddyfile by design:
copy `other-apps/docker-compose.yml` (plus `listmonk/config.toml` and
`postgres-init/`) to the new box as its own compose file with a Caddy
using this Caddyfile (drop the `http://` prefixes, or keep them behind a
proxy), publish 80/443, restore the dumps, flip DNS, and
remove the `apps.d` mount from the old box's `docker-compose.yml`.
