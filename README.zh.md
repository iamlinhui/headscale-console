# Headscale Console

简体中文 | [English](README.md)

基于 **Vue 3 + Naive UI + Go** 的 Headscale 管理控制台。开发期前后端分离，生产构建将前端嵌入 Go 二进制，单二进制或单容器镜像提供页面与同源 API。

> 生产部署（Docker Compose、Caddy/Nginx、systemd、镜像构建与排障）请查阅 **[部署文档](docs/deploy.zh.md)**。

## 核心特性

- **资源管理**：设备、用户、子网路由与设备预授权密钥管理，支持 Auth ID 注册（Headscale `0.29.x`）。
- **访问策略**：ACL / Grants 源码编辑、服务端校验、差异预览与发布（需 `0.29.x` + `database` 模式）。
- **安全登录**：独立账号密码（`scrypt` 哈希）、高清动态 GIF 验证码（每帧随机缺省一位字符）、HttpOnly 会话 Cookie、CSRF 防护与请求限流。
- **响应式界面**：桌面端可折叠侧栏、移动端 H5 设备卡片，Clean Blue 浅色控制台风格。
- **版本适配**：兼容 Headscale **`0.28.x` / `0.29.x`**，部署模板固定 **`v0.29.9`**。DNS / MagicDNS 默认**只读**查看。

## 快速体验（演示模式）

需要 **Go 1.26+**、**Node 22+**、**pnpm 10**。在项目根目录执行：

```sh
pnpm install --frozen-lockfile
pnpm build
pnpm preview
```

打开 <http://127.0.0.1:3080/>，终端会输出临时账号与随机密码，输入图中验证码即可体验。演示模式不连接真实 Headscale，重启后密码会重新生成。

## 本地连接真实 Headscale

### 1. 生成配置与密码哈希

```powershell
Copy-Item config.example.yaml config.yaml
pnpm hash-password
```

将输出的 `scrypt$...` 哈希填入 `auth.password_hash`（或保存至受保护文件并配置 `password_hash_file`，两者不要同时填写）。

### 2. 创建 Headscale 管理 API Key

在部署 Headscale 的服务器上执行：

```sh
docker exec headscale headscale version
docker exec headscale headscale apikeys create --expiration 90d
```

将管理 Key 保存为单行文本文件（例如 `secrets/headscale-api-key.secret`），不要放入前端代码或提交 Git。

### 3. 修改 `config.yaml`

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
  password_hash: "填写生成的 scrypt 哈希"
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

说明：
- `demo: false` 才请求真实数据；连接失败不会回退到模拟数据。
- `headscale.url` 为 Go 后端可达的地址；`public_url` 为客户端访问的公网 HTTPS 地址（不含 `/admin`）。
- `policy_mode` 必须与 Headscale 实际运行模式一致。
- 环境变量优先于 YAML 配置（`环境变量 > YAML > 默认值`）。

### 4. 启动

```sh
pnpm build
go run . -config config.yaml
```

打开 <http://127.0.0.1:3080/> 登录查看真实数据。

## 开发调试

1. 将 `config.yaml` 中的 `server.origin` 设为 `http://127.0.0.1:5173`。
2. 终端一启动后端：`go run . -config config.yaml`。
3. 终端二启动前端：`pnpm dev`。
4. 浏览器打开 <http://127.0.0.1:5173/>（Vite 会将 `/api` 代理至 Go 的 `3080` 端口）。

> 若请求验证码返回 `403`，请确认浏览器访问地址与 `server.origin` 完全一致（勿混用 `localhost` 与 `127.0.0.1`）。

## 客户端接入方式

普通设备安装官方 Tailscale 客户端，接入 **Headscale 公网地址**（不要填写 `/admin` 或管理 API Key）：

### 方式一：浏览器注册（Auth ID）

| 系统 | 设置入口 |
|---|---|
| Android | 设置 → Accounts → 三点菜单 → Use an alternate server |
| iOS / iPadOS | 账号 → Log in → 选项菜单 → Use custom coordination server |
| macOS | Option 点击菜单栏图标 → Debug → Custom Login Server → Add Account |
| Windows / Linux | `tailscale login --login-server=https://headscale.example.com` |

客户端显示 `hskey-authreq-...` 后，管理员在控制台「添加设备」中粘贴 Auth ID 并选择所属用户即可完成注册。

### 方式二：设备预授权密钥

在控制台「认证密钥」页面创建预授权密钥后执行：

```sh
tailscale up --login-server=https://headscale.example.com --auth-key=YOUR_DEVICE_AUTH_KEY
```

接入后可使用 `tailscale status` 与 `tailscale ip -4` 检查状态。

## 构建与测试

```sh
pnpm build:all       # 构建前端并嵌入 Go 二进制（输出至 build/bin/）
go test ./...        # 运行 Go 单元测试
go vet ./...         # 静态检查
pnpm test:ui         # Playwright 端到端测试（需本机 Chrome）
```

## 目录结构

```text
frontend/                  Vue 3 源码、样式与 Vite 配置
internal/                  Go 后端（认证、验证码、配置、Headscale 客户端、HTTP 服务）
cmd/hash-password/         密码哈希生成工具
main.go                    Go 服务入口
config.example.yaml        本地配置模板
deploy/docker/Dockerfile   多阶段生产镜像构建文件
deploy/env.example         环境变量参考模板
docs/deploy.md             完整生产部署文档（英文）
docs/deploy.zh.md          完整生产部署文档（中文）
docs/headscale/            Docker Compose 与脱敏配置模板（examples/）
tests/                     集成测试、模拟服务与 Playwright E2E 测试
```

## 已知边界

- 上游 Headscale REST API 无原子 CAS；进程内互斥锁与版本哈希可降低并发冲突，但请避免多端同时修改策略或路由。
- 会话、验证码与预览令牌保存在单实例内存中，重启后失效。
- 默认不挂载 Docker socket，不提供跨容器重启或 DNS 主配置热写入。
