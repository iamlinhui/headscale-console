# Headscale Console

English | [简体中文](README.zh.md)

A Headscale management console built with **Vue 3 + Naive UI + Go**. Frontend and backend are separated during development; a production build embeds the frontend into the Go binary, so a single binary or container image serves both the UI and the same-origin API.

> For production deployment (Docker Compose, Caddy/Nginx, systemd, image builds and troubleshooting), see the **[Deployment Guide](docs/deploy.md)**.

## Key Features

- **Resource management**: devices, users, subnet routes and device pre-auth keys, including Auth ID registration (Headscale `0.29.x`).
- **Access policies**: ACL / Grants source editing, server-side validation, diff preview and publishing (requires `0.29.x` + `database` mode).
- **Secure sign-in**: dedicated username and password (`scrypt` hash), high-definition animated GIF captcha (one random character missing in every frame), HttpOnly session cookie, CSRF protection and request rate limiting.
- **Responsive UI**: collapsible sidebar on desktop, H5 device cards on mobile, Clean Blue light console theme.
- **Version support**: compatible with Headscale **`0.28.x` / `0.29.x`**; deployment templates pin **`v0.29.9`**. DNS / MagicDNS is **read-only** by default.

## Quick Start (Demo Mode)

Requires **Go 1.26+**, **Node 22+** and **pnpm 10**. Run from the project root:

```sh
pnpm install --frozen-lockfile
pnpm build
pnpm preview
```

Open <http://127.0.0.1:3080/>. The terminal prints a temporary account and a random password; enter the captcha shown in the image to try the console. Demo mode does not connect to a real Headscale, and the password is regenerated on every restart.

## Connecting to a Real Headscale Locally

### 1. Generate the config and password hash

```powershell
Copy-Item config.example.yaml config.yaml
pnpm hash-password
```

Put the printed `scrypt$...` hash into `auth.password_hash` (or save it to a protected file and set `password_hash_file`; do not fill in both).

### 2. Create a Headscale management API key

On the server that runs Headscale:

```sh
docker exec headscale headscale version
docker exec headscale headscale apikeys create --expiration 90d
```

Save the management key as a single-line text file (for example `secrets/headscale-api-key.secret`). Never put it in frontend code or commit it to Git.

### 3. Edit `config.yaml`

```yaml
environment: development
demo: false
server:
  host: 127.0.0.1
  port: 3080
  origin: http://127.0.0.1:3080
  secure_cookie: false
auth:
  username: admin
  password_hash: "paste the generated scrypt hash"
  password_hash_file: ""
headscale:
  url: https://headscale.example.com
  public_url: https://headscale.example.com
  api_key: ""
  api_key_file: ./secrets/headscale-api-key.secret
  policy_mode: database
configuration:
  path: ""
  write_enabled: false
  test_executable: ""
  apply_executable: ""
```

Notes:

- Only `demo: false` requests real data; there is no fallback to mock data when the connection fails.
- `headscale.url` is the address the Go backend can reach; `public_url` is the public HTTPS address clients use (without `/admin`).
- `policy_mode` must match the mode Headscale actually runs in.
- Environment variables take precedence over YAML (`environment variable > YAML > default`).

### 4. Start

```sh
pnpm build
go run . -config config.yaml
```

Open <http://127.0.0.1:3080/> and sign in to see real data.

## Development

1. Set `server.origin` in `config.yaml` to `http://127.0.0.1:5173`.
2. Terminal 1 — start the backend: `go run . -config config.yaml`.
3. Terminal 2 — start the frontend: `pnpm dev`.
4. Open <http://127.0.0.1:5173/> (Vite proxies `/api` to the Go server on port `3080`).

> If the captcha request returns `403`, make sure the browser address matches `server.origin` exactly (do not mix `localhost` and `127.0.0.1`).

## Client Onboarding

Install the official Tailscale client on the device and point it at the **public Headscale address** (do not append `/admin` and do not use the management API key):

### Option 1: Browser registration (Auth ID)

| Platform | Where to set it |
|---|---|
| Android | Settings → Accounts → three-dot menu → Use an alternate server |
| iOS / iPadOS | Account → Log in → options menu → Use custom coordination server |
| macOS | Option-click the menu bar icon → Debug → Custom Login Server → Add Account |
| Windows / Linux | `tailscale login --login-server=https://headscale.example.com` |

Once the client shows `hskey-authreq-...`, paste the Auth ID into "Add Device" in the console and pick the owning user to finish registration.

### Option 2: Device pre-auth key

Create a pre-auth key on the console's "Auth Keys" page, then run:

```sh
tailscale up --login-server=https://headscale.example.com --auth-key=YOUR_DEVICE_AUTH_KEY
```

After connecting, use `tailscale status` and `tailscale ip -4` to check the state.

## Build and Test

```sh
pnpm build:all       # build the frontend and embed it into the Go binary (output to build/bin/)
go test ./...        # run Go unit tests
go vet ./...         # static checks
pnpm test:ui         # Playwright end-to-end tests (requires local Chrome)
```

## Project Layout

```text
frontend/                  Vue 3 sources, styles and Vite config
internal/                  Go backend (auth, captcha, config, Headscale client, HTTP server)
cmd/hash-password/         password hash generator
main.go                    Go service entry point
config.example.yaml        local config template
deploy/docker/Dockerfile   multi-stage production image build
deploy/env.example         environment variable reference template
docs/deploy.md             full production deployment guide (English)
docs/deploy.zh.md          full production deployment guide (Chinese)
docs/headscale/            Docker Compose and redacted config templates (examples/)
tests/                     integration tests, mock services and Playwright E2E tests
```

## Known Limitations

- The upstream Headscale REST API has no atomic CAS. An in-process mutex and a version hash reduce concurrent conflicts, but avoid editing policies or routes from several places at once.
- Sessions, captchas and preview tokens live in single-instance memory and are lost on restart.
- The Docker socket is not mounted by default; there is no cross-container restart and no hot write to the main DNS config.
