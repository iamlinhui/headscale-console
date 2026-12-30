# 部署文档

简体中文 | [English](deploy.md)

本文档说明 **Headscale Console** 的生产部署方案，包括 Docker Compose 部署（推荐）、反向代理配置、二进制直连部署、镜像构建与常见问题排查。

---

## 1. 版本与架构说明

| 项目 | 说明 |
|---|---|
| Headscale 适配版本 | `0.28.x` / `0.29.x`（模板固定 **`headscale/headscale:0.29.9`**） |
| Tailscale 客户端要求 | 最低 `v1.80.0`（Headscale `0.29.8+` 已修复 `v1.106+` 能力版本协商问题） |
| 策略在线发布要求 | Headscale `0.29.x` + `policy.mode: database` |
| 控制台镜像 | `docker.io/promptness/headscale-console`（可通过 `HEADSCALE_CONSOLE_TAG` 固定版本） |
| 默认运行用户 | UID/GID `65532`（`distroless nonroot`），挂载配置与凭据文件须对该用户可读 |
| DNS / MagicDNS | 默认**只读**查看挂载的 Headscale 主配置，不支持通过页面热更新主配置 |

### 端口与路径约定

| 服务 | 监听端口 | 说明 |
|---|---|---|
| Headscale | `127.0.0.1:9981` | 控制平面 HTTP API、客户端注册、Noise、DERP（通过反代对外暴露 HTTPS） |
| Headscale STUN | `0.0.0.0:3478/udp` | 内嵌 DERP STUN 服务，需在防火墙/安全组放行 UDP 3478 |
| Headscale Console | `127.0.0.1:9983` | 映射到容器 `3080`，由反代挂载在 `/admin/` 子路径并剥离前缀 |

示例域名统一使用 `https://headscale.example.com`：

- 客户端连接地址：`https://headscale.example.com`
- 管理控制台地址：`https://headscale.example.com/admin/`
- 控制台 `server.origin`：`https://headscale.example.com`（**不要**带 `/admin` 或末尾斜杠）

---

## 2. Docker Compose 部署（推荐）

部署入口为 [`docs/headscale/docker-compose.yml`](headscale/docker-compose.yml)，包含 `headscale` 与 `headscale-console` 两个服务；TLS 与反向代理沿用宿主现有 Caddy / Nginx。

> [!WARNING]
> 若服务器上已有正在运行的 Headscale，请先备份数据库和配置文件，**切勿**直接覆盖现有配置或执行 `docker compose down -v` 删除数据卷。

### 2.1 初始化配置文件

从仓库脱敏模板创建实际部署文件（实际配置与 `secrets/` 已在 `.gitignore` 中排除，不会提交到 Git）：

**Linux / macOS (Bash)**：

```sh
mkdir -p docs/headscale/config docs/headscale/web docs/headscale/secrets docs/headscale/data
cp docs/headscale/examples/headscale.config.example.yaml docs/headscale/config/config.yaml
cp docs/headscale/examples/console.docker.example.yaml docs/headscale/web/config.docker.yaml
cp docs/headscale/examples/Caddyfile.example docs/headscale/Caddyfile
```

**Windows (PowerShell)**：

```powershell
New-Item -ItemType Directory -Force docs/headscale/config, docs/headscale/web, docs/headscale/secrets, docs/headscale/data
Copy-Item docs/headscale/examples/headscale.config.example.yaml docs/headscale/config/config.yaml
Copy-Item docs/headscale/examples/console.docker.example.yaml docs/headscale/web/config.docker.yaml
Copy-Item docs/headscale/examples/Caddyfile.example docs/headscale/Caddyfile
```

修改以下字段，将示例域名替换为你的实际域名：

- `docs/headscale/config/config.yaml`：`server_url`、`derp.server.ipv4`（公网 IPv4）、`policy.mode`（如需在线编辑 ACL/Grants 设为 `database`）、`dns`。
- `docs/headscale/web/config.docker.yaml`：`server.origin`、`server.trusted_proxies`（反代网段，确保限流按真实客户端 IP 计数）、`headscale.public_url`、`headscale.policy_mode`（必须与 Headscale 实际模式一致）。
- `docs/headscale/Caddyfile`：`@headscale host` 改为你的实际域名。

> Compose 与镜像已内置健康检查：`headscale` 使用 `headscale health`，`headscale-console` 使用 `/app/console -healthcheck`（依赖 `headscale` 健康后启动）。

### 2.2 准备凭据与文件权限

需要两个凭据文件，均存放在 `docs/headscale/secrets/` 下：

1. **`secrets/console-password.hash`**（控制台管理员登录密码的 scrypt 哈希）

   本机生成（需 Go/Node 环境）：

   ```sh
   pnpm hash-password
   ```

   或直接使用控制台镜像内置工具生成：

   ```sh
   docker run --rm -it docker.io/promptness/headscale-console:latest /app/hash-password
   ```

   将输出的 `scrypt$...` 单行文本写入 `docs/headscale/secrets/console-password.hash`。

2. **`secrets/headscale-api-key.secret`**（Headscale 管理 API Key，**不是**设备预授权密钥）

   Headscale 启动后执行：

   ```sh
   docker exec headscale headscale apikeys create --expiration 90d
   ```

   将输出的 Key 以单行文本写入 `docs/headscale/secrets/headscale-api-key.secret`。

3. **设置最小可读权限**（Linux 服务器）

   控制台容器以 UID/GID `65532` 运行，需确保 `secrets/` 中两个凭据及挂载的配置文件可读：

   ```sh
   sudo chown root:65532 docs/headscale/secrets/console-password.hash docs/headscale/secrets/headscale-api-key.secret
   sudo chmod 0640 docs/headscale/secrets/console-password.hash docs/headscale/secrets/headscale-api-key.secret
   ```

### 2.3 配置 `.env`

在 `docs/headscale/.env` 中指定镜像标签与域名：

```dotenv
HEADSCALE_CONSOLE_TAG=latest
CONSOLE_ORIGIN=https://headscale.example.com
```

> 生产环境建议将 `HEADSCALE_CONSOLE_TAG` 固定为具体发布版本标签（如 `0.2.0`）。

### 2.4 校验、启动与升级

以下命令在 `docs/headscale/` 目录下执行（或从项目根目录附加 `-f docs/headscale/docker-compose.yml`）：

```sh
# 校验 Compose 与 Headscale 配置
docker compose config --quiet
docker compose run --rm --no-deps headscale configtest

# 拉取控制台镜像
docker compose pull headscale-console
```

**全新部署**：

```sh
docker compose up -d headscale
# 创建 API Key 并写入 secrets/headscale-api-key.secret 后启动控制台
docker compose up -d headscale-console
```

**仅更新控制台镜像**（不影响正在运行的 Headscale）：

```sh
docker compose pull headscale-console
docker compose up -d --no-deps headscale-console
```

**升级 Headscale 版本或修改主配置**：

SQLite 开启 WAL 模式时，请勿在运行中仅复制 `db.sqlite`；先停服或使用 SQLite 一致性备份（`.backup`）完整备份 `data/` 与 `config/`，再执行：

```sh
docker compose up -d --force-recreate headscale headscale-console
```

> 若原有 Headscale 来自另一个 Compose 项目，请先确认容器名 `headscale` 是否冲突，并在明确共享网络后接入，不要同时启动两套实例。

---

## 3. 反向代理配置

控制台挂载在 `/admin/` 子路径，代理需剥离 `/admin` 前缀后再转发至 `127.0.0.1:9983`；其余请求（客户端注册、Noise、`/api/v1`、DERP 等）转发至 `127.0.0.1:9981`。

### 3.1 Caddy（推荐）

将 [`docs/headscale/examples/Caddyfile.example`](headscale/examples/Caddyfile.example) 合入宿主完整 Caddyfile（片段不能单独作为完整配置）：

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

校验并热重载：

```sh
caddy validate --config /etc/caddy/Caddyfile
caddy reload --config /etc/caddy/Caddyfile
```

> 若 Caddy 运行在容器内，不可将容器自身的 `127.0.0.1` 当作宿主地址，需改用共享 Docker 网络和服务名（如 `headscale-console:3080`、`headscale:9981`）。

### 3.2 Nginx

参考片段（置于对应 `server { listen 443 ssl ...; }` 块内）：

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

校验并重载：`nginx -t && nginx -s reload`。

---

## 4. 二进制直连部署

适用于不使用 Docker 运行控制台的场景（需要 Go `1.26+`、Node `22+`、pnpm `10` 进行构建）：

```sh
pnpm install --frozen-lockfile
pnpm build:all
```

产物位于 `build/bin/mesh-console`（前端静态资源已嵌入二进制，部署机无需 Node）。

1. 复制 [`config.example.yaml`](../config.example.yaml) 为 `/etc/headscale-console/config.yaml`，设置：
   - `environment: production`
   - `demo: false`
   - `server.origin`: `https://headscale.example.com`
   - `server.secure_cookie: true`
   - `auth.password_hash_file` 与 `headscale.api_key_file`
2. 参考 `systemd` 单元文件 `/etc/systemd/system/headscale-console.service`：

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

启动并设为开机自启：

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now headscale-console
```

---

## 5. 自主构建与发布 Docker 镜像

在项目根目录执行（生产镜像基于 `distroless/static-debian12:nonroot`，不包含 Node 运行时、实际配置与凭据）：

```sh
# 本地构建
docker build -f deploy/docker/Dockerfile -t docker.io/promptness/headscale-console:latest .

# 推送至镜像仓库（先执行 docker login）
docker build -f deploy/docker/Dockerfile \
  -t docker.io/promptness/headscale-console:0.2.0 \
  -t docker.io/promptness/headscale-console:latest .
docker push docker.io/promptness/headscale-console:0.2.0
docker push docker.io/promptness/headscale-console:latest

# 多架构构建并推送（可选，需启用 buildx）
docker buildx build --platform linux/amd64,linux/arm64 \
  -f deploy/docker/Dockerfile \
  -t docker.io/promptness/headscale-console:0.2.0 \
  -t docker.io/promptness/headscale-console:latest \
  --push .
```

> 所有实际配置、`docs/`、`tests/`、`secrets/` 均已通过 `.dockerignore` 排除，不会进入镜像。

---

## 6. 部署验收与常见问题

### 6.1 验收检查

```sh
docker compose -f docs/headscale/docker-compose.yml ps
docker compose -f docs/headscale/docker-compose.yml logs --tail=100 headscale
docker compose -f docs/headscale/docker-compose.yml logs --tail=100 headscale-console
```

访问 `https://headscale.example.com/admin/`，确认：

- 高清动态 GIF 验证码（每帧随机缺省一位字符）清晰播放，账号密码与验证码可正常登录。
- 设备、用户、路由页面展示真实 Headscale 数据。
- `database` 模式下访问策略可读取、校验、差异预览与发布（空策略不代表默认隔离）。
- DNS 页面可只读查看主配置；禁用写入为预期行为。
- 客户端使用 `https://headscale.example.com`（不含 `/admin`）可正常连接并通过 `tailscale status` 验证。

### 6.2 常见问题排查

| 现象 | 常见原因 | 处理方式 |
|---|---|---|
| 获取验证码或登录返回 `403` | 浏览器访问域名与 `server.origin` / `CONSOLE_ORIGIN` 不一致 | 确认 `Origin` 为完整 `https://你的域名`（不含 `/admin`），不混用 `http`/`https` 或 `localhost`/`127.0.0.1` |
| 页面提示 `502` / 管理凭据无效 | 管理 API Key 错误、过期或控制台无法连通 `headscale.url` | 检查 `headscale.url`（同 Compose 内为 `http://headscale:9981`）并确认 API Key 有效 |
| 策略页面为只读 | `policy.mode` 不是 `database`，或 Headscale 版本非 `0.29.x` | 核对 Headscale 实际运行版本与 `policy.mode`，并同步修改控制台 `headscale.policy_mode` |
| 控制台启动失败（权限拒绝） | 凭据或挂载配置文件对 UID/GID `65532` 不可读 | 执行 `chown root:65532` 与 `chmod 0640` 并确保父目录具备遍历权限 |
| DNS 页面显示未配置或不可保存 | 未挂载 `config.yaml`，或处于默认只读模式 | 只读挂载 Headscale `config.yaml` 并设置 `configuration.path`；主配置变更需在服务端修改并重启 |
| `configtest` / 升级后配置报错 | `v0.29.x` 到未来 `v0.30+` 会收紧配置校验 | 升级大版本前先备份数据库并核对上游 Release Notes 中的配置迁移项 |
