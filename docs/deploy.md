# Deployment Guide

English | [简体中文](deploy.zh.md)

This document describes how to deploy **Headscale Console** in production: Docker Compose deployment (recommended), reverse proxy configuration, direct binary deployment, image builds and troubleshooting.

---

## 1. Versions and Architecture

| Item | Details |
|---|---|
| Supported Headscale versions | `0.28.x` / `0.29.x` (templates pin **`headscale/headscale:0.29.9`**) |
| Tailscale client requirement | `v1.80.0` or newer (Headscale `0.29.8+` fixed the capability version negotiation issue with `v1.106+`) |
| Online policy publishing | Headscale `0.29.x` + `policy.mode: database` |
| Console image | `docker.io/promptness/headscale-console` (pin a version with `HEADSCALE_CONSOLE_TAG`) |
| Default runtime user | UID/GID `65532` (`distroless nonroot`); mounted config and credential files must be readable by this user |
| DNS / MagicDNS | **Read-only** view of the mounted Headscale main config by default; hot-updating the main config from the UI is not supported |

### Ports and Paths

| Service | Listen address | Notes |
|---|---|---|
| Headscale | `127.0.0.1:9981` | Control plane HTTP API, client registration, Noise, DERP (exposed over HTTPS through the reverse proxy) |
| Headscale STUN | `0.0.0.0:3478/udp` | Embedded DERP STUN service; UDP 3478 must be allowed in the firewall / security group |
| Headscale Console | `127.0.0.1:9983` | Mapped to container port `3080`; the reverse proxy mounts it under the `/admin/` sub-path and strips the prefix |

The examples use `https://headscale.example.com` throughout:

- Client connection address: `https://headscale.example.com`
- Admin console address: `https://headscale.example.com/admin/`
- Console `server.origin`: `https://headscale.example.com` (**without** `/admin` and without a trailing slash)

---

## 2. Docker Compose Deployment (Recommended)

The entry point is [`docs/headscale/docker-compose.yml`](headscale/docker-compose.yml), which defines the `headscale` and `headscale-console` services; TLS and the reverse proxy reuse the existing Caddy / Nginx on the host.

> [!WARNING]
> If a Headscale instance is already running on the server, back up its database and configuration first, and **never** overwrite the existing config or run `docker compose down -v`, which deletes data volumes.

### 2.1 Initialize the configuration files

Create the real deployment files from the redacted templates in the repository (real config and `secrets/` are excluded by `.gitignore` and are never committed to Git):

**Linux / macOS (Bash)**:

```sh
mkdir -p docs/headscale/config docs/headscale/web docs/headscale/secrets docs/headscale/data
cp docs/headscale/examples/headscale.config.example.yaml docs/headscale/config/config.yaml
cp docs/headscale/examples/console.docker.example.yaml docs/headscale/web/config.docker.yaml
cp docs/headscale/examples/Caddyfile.example docs/headscale/Caddyfile
```

**Windows (PowerShell)**:

```powershell
New-Item -ItemType Directory -Force docs/headscale/config, docs/headscale/web, docs/headscale/secrets, docs/headscale/data
Copy-Item docs/headscale/examples/headscale.config.example.yaml docs/headscale/config/config.yaml
Copy-Item docs/headscale/examples/console.docker.example.yaml docs/headscale/web/config.docker.yaml
Copy-Item docs/headscale/examples/Caddyfile.example docs/headscale/Caddyfile
```

Edit the following fields and replace the example domain with your real domain:

- `docs/headscale/config/config.yaml`: `server_url`, `derp.server.ipv4` (public IPv4), `policy.mode` (set it to `database` if you want to edit ACL/Grants online), `dns`.
- `docs/headscale/web/config.docker.yaml`: `server.origin`, `server.trusted_proxies` (reverse proxy subnet, so rate limiting counts the real client IP), `headscale.public_url`, `headscale.policy_mode` (must match the mode Headscale actually runs in).
- `docs/headscale/Caddyfile`: change `@headscale host` to your real domain.

> Compose and the images ship with health checks: `headscale` uses `headscale health`, `headscale-console` uses `/app/console -healthcheck` (it starts after `headscale` is healthy).

### 2.2 Prepare credentials and file permissions

Two credential files are required, both under `docs/headscale/secrets/`:

1. **`secrets/console-password.hash`** (scrypt hash of the console admin password)

   Generate it locally (requires a Go/Node environment):

   ```sh
   pnpm hash-password
   ```

   Or use the tool bundled in the console image:

   ```sh
   docker run --rm -it docker.io/promptness/headscale-console:latest /app/hash-password
   ```

   Write the printed `scrypt$...` line into `docs/headscale/secrets/console-password.hash`.

2. **`secrets/headscale-api-key.secret`** (Headscale management API key, **not** a device pre-auth key)

   After Headscale is running:

   ```sh
   docker exec headscale headscale apikeys create --expiration 90d
   ```

   Write the printed key as a single line into `docs/headscale/secrets/headscale-api-key.secret`.

3. **Set minimal read permissions** (Linux servers)

   The console container runs as UID/GID `65532`, so both credentials in `secrets/` and the mounted config files must be readable by that user:

   ```sh
   sudo chown root:65532 docs/headscale/secrets/console-password.hash docs/headscale/secrets/headscale-api-key.secret
   sudo chmod 0640 docs/headscale/secrets/console-password.hash docs/headscale/secrets/headscale-api-key.secret
   ```

### 2.3 Configure `.env`

Set the image tag and domain in `docs/headscale/.env`:

```dotenv
HEADSCALE_CONSOLE_TAG=latest
CONSOLE_ORIGIN=https://headscale.example.com
```

> In production, pin `HEADSCALE_CONSOLE_TAG` to a specific release tag (for example `0.2.0`).

### 2.4 Validate, start and upgrade

Run the following commands inside `docs/headscale/` (or append `-f docs/headscale/docker-compose.yml` from the project root):

```sh
# validate the Compose file and the Headscale config
docker compose config --quiet
docker compose run --rm --no-deps headscale configtest

# pull the console image
docker compose pull headscale-console
```

**Fresh deployment**:

```sh
docker compose up -d headscale
# create the API key, write it to secrets/headscale-api-key.secret, then start the console
docker compose up -d headscale-console
```

**Update only the console image** (does not touch the running Headscale):

```sh
docker compose pull headscale-console
docker compose up -d --no-deps headscale-console
```

**Upgrade Headscale or change its main config**:

When SQLite runs in WAL mode, do not copy `db.sqlite` alone while the service is running; stop the service first or take a consistent SQLite backup (`.backup`), back up `data/` and `config/` completely, then run:

```sh
docker compose up -d --force-recreate headscale headscale-console
```

> If the existing Headscale comes from another Compose project, check whether the container name `headscale` conflicts, and join the shared network only after you are sure about it — never run two instances at the same time.

---

## 3. Reverse Proxy Configuration

The console is mounted under the `/admin/` sub-path; the proxy must strip the `/admin` prefix before forwarding to `127.0.0.1:9983`. Everything else (client registration, Noise, `/api/v1`, DERP, …) is forwarded to `127.0.0.1:9981`.

### 3.1 Caddy (recommended)

Merge [`docs/headscale/examples/Caddyfile.example`](headscale/examples/Caddyfile.example) into the host's complete Caddyfile (the snippet is not a valid standalone config):

```caddyfile
@headscale host headscale.example.com
handle @headscale {
    route {
        @console path /admin
        redir @console /admin/ 308

        handle_path /admin/* {
            reverse_proxy 127.0.0.1:9983
        }

        handle {
            reverse_proxy 127.0.0.1:9981 {
                flush_interval -1
            }
        }
    }
}
```

Validate and reload:

```sh
caddy validate --config /etc/caddy/Caddyfile
caddy reload --config /etc/caddy/Caddyfile
```

> If Caddy itself runs in a container, its own `127.0.0.1` is not the host address; use the shared Docker network and service names instead (for example `headscale-console:3080`, `headscale:9981`).

### 3.2 Nginx

Reference snippet (place it inside the matching `server { listen 443 ssl ...; }` block):

```nginx
location = /admin {
    return 308 /admin/;
}

location /admin/ {
    proxy_pass http://127.0.0.1:9983/;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}

location / {
    proxy_pass http://127.0.0.1:9981;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_buffering off;
}
```

Validate and reload: `nginx -t && nginx -s reload`.

---

## 4. Direct Binary Deployment

Use this when the console should not run under Docker (building requires Go `1.26+`, Node `22+` and pnpm `10`):

```sh
pnpm install --frozen-lockfile
pnpm build:all
```

The output is `build/bin/mesh-console` (frontend assets are embedded in the binary, so the target machine does not need Node).

1. Copy [`config.example.yaml`](../config.example.yaml) to `/etc/headscale-console/config.yaml` and set:
   - `environment: production`
   - `demo: false`
   - `server.origin`: `https://headscale.example.com`
   - `server.secure_cookie: true`
   - `auth.password_hash_file` and `headscale.api_key_file`
2. Use this `systemd` unit as a reference, `/etc/systemd/system/headscale-console.service`:

```ini
[Unit]
Description=Headscale Console
After=network.target

[Service]
Type=simple
User=headscale-console
Group=headscale-console
ExecStart=/usr/local/bin/mesh-console -config /etc/headscale-console/config.yaml
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
ProtectSystem=strict
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

Start the service and enable it at boot:

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now headscale-console
```

---

## 5. Building and Publishing the Docker Image

Run from the project root (the production image is based on `distroless/static-debian12:nonroot` and contains no Node runtime, no real config and no credentials):

```sh
# local build
docker build -f deploy/docker/Dockerfile -t docker.io/promptness/headscale-console:latest .

# push to the registry (run docker login first)
docker build -f deploy/docker/Dockerfile \
  -t docker.io/promptness/headscale-console:0.2.0 \
  -t docker.io/promptness/headscale-console:latest .
docker push docker.io/promptness/headscale-console:0.2.0
docker push docker.io/promptness/headscale-console:latest

# multi-arch build and push (optional, requires buildx)
docker buildx build --platform linux/amd64,linux/arm64 \
  -f deploy/docker/Dockerfile \
  -t docker.io/promptness/headscale-console:0.2.0 \
  -t docker.io/promptness/headscale-console:latest \
  --push .
```

> All real config, `docs/`, `tests/` and `secrets/` are excluded by `.dockerignore` and never end up in the image.

---

## 6. Acceptance Checks and Troubleshooting

### 6.1 Acceptance checks

```sh
docker compose -f docs/headscale/docker-compose.yml ps
docker compose -f docs/headscale/docker-compose.yml logs --tail=100 headscale
docker compose -f docs/headscale/docker-compose.yml logs --tail=100 headscale-console
```

Open `https://headscale.example.com/admin/` and confirm that:

- The high-definition animated GIF captcha (one random character missing in every frame) plays clearly, and username, password and captcha sign-in works.
- The Devices, Users and Routes pages show real Headscale data.
- In `database` mode, access policies can be read, validated, diff-previewed and published (an empty policy does not mean default isolation).
- The DNS page shows the main config read-only; writing being disabled is expected.
- Clients can connect with `https://headscale.example.com` (without `/admin`) and `tailscale status` confirms the connection.

### 6.2 Troubleshooting

| Symptom | Common cause | Fix |
|---|---|---|
| Captcha or sign-in returns `403` | The browser domain does not match `server.origin` / `CONSOLE_ORIGIN` | Make sure `Origin` is the full `https://your-domain` (without `/admin`) and do not mix `http`/`https` or `localhost`/`127.0.0.1` |
| Page shows `502` or reports invalid management credentials | Wrong or expired management API key, or the console cannot reach `headscale.url` | Check `headscale.url` (inside the same Compose project it is `http://headscale:9981`) and confirm the API key is valid |
| Policy page is read-only | `policy.mode` is not `database`, or Headscale is not `0.29.x` | Verify the Headscale version and `policy.mode`, and update the console's `headscale.policy_mode` accordingly |
| Console fails to start (permission denied) | Credentials or mounted config files are not readable by UID/GID `65532` | Run `chown root:65532` and `chmod 0640`, and make sure parent directories are traversable |
| DNS page shows "not configured" or cannot be saved | `config.yaml` is not mounted, or the default read-only mode is active | Mount the Headscale `config.yaml` read-only and set `configuration.path`; main config changes must be made on the server followed by a restart |
| `configtest` or the config fails after an upgrade | `v0.29.x` to a future `v0.30+` tightens config validation | Back up the database before a major upgrade and check the config migration items in the upstream release notes |
