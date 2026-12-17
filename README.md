# 🚀 Task Schedule — 域名监控 · 接口检测 · TOTP 验证器 · 待办提醒平台

一款轻量、开箱即用的个人与小团队运维/日常管理平台，集成了 **域名 SSL/WHOIS 监控**、**HTTP/HTTPS 接口拨测**、**Google Authenticator (TOTP) 密钥管理与免登录分享**、**精准待办到期提醒**，并支持 **Telegram Bot 双向交互与即时告警推送**。

---

## 🌟 核心特性

### 1. 🌐 域名与 SSL 证书监控
- **SSL 证书到期检测**：直连目标域名 `443` 端口（SNI）校验证书并提取有效期，同时捕获校验异常证书的过期时间。
- **域名注册到期检测**：集成开源 WHOIS 解析（`likexian/whois`），自动提取域名注册到期日期。
- **独立阈值与备注**：支持为每个域名单独设置提前提醒天数、启用/停用状态及备注信息，创建后自动触发首次在线巡检。
- **异常感知与防骚扰**：当日已发送的同类到期/失败告警自动去重，避免重复刷屏；异常原因变化或发送失败时支持重试。

### 2. 📡 接口检测 (API Monitor)
- **自定义 HTTP/HTTPS 请求**：支持配置请求方法（GET/POST 等）、自定义 Header（JSON 或 `Key: Value` 多行格式）、Body 及超时时间（1–60 秒）。
- **多维度响应断言**：支持期望状态码校验，以及 `contains`（包含文本）、`not_contains`（不包含文本）、`json_path`（JSON 路径/键值匹配，如 `data.status=ok`）、`regex`（正则匹配）四种内容断言。
- **灵活调度模式**：支持按固定分钟间隔或标准 5 位 Cron 表达式（最小间隔 1 分钟）定时检测，并支持保存前「即时测试」。
- **失败即时告警**：仅在检测失败时触发 Telegram 告警推送与连续失败次数统计，并记录至通知日志。

### 3. 🔐 谷歌身份验证器 (Google Authenticator / TOTP)
- **多种导入方式**：
  - **二维码截图识别**：支持点击上传、拖拽图片或直接 `Ctrl+V` 粘贴二维码截图（基于浏览器 `BarcodeDetector` 与 `jsQR` 本地解析）。
  - **批量迁移导入**：支持粘贴 Google Authenticator 导出的 `otpauth-migration://` 链接，自动解析 Protobuf 批量导入账号。
  - **手动添加**：支持 Base32 密钥或标准 `otpauth://totp/...` URI，支持 `SHA1` / `SHA256` / `SHA512` 算法、6/8 位验证码与自定义周期（默认 60s，可设为 30s 等）。
- **实时刷新与倒计时**：前端按周期自动同步刷新验证码，支持一键复制与账号备注。
- **安全加密存储**：密钥在数据库中使用 AES-256-GCM 加密保存。
- **免登录独立分享链接**：可按账号开启公开访问链接（`/totp/view/<token>`），无需登录即可实时查看与复制验证码，并支持随时关闭或重置分享 Token。

### 4. 📅 TODO 待办事项与分类提醒
- **分类管理**：内置「服务器续费」「账号续期」「证书续费」「其他」默认分类，支持自定义新增/删除分类。
- **双重提醒模式**：
  - **精准分钟级提醒 (`remindAt`)**：到达设定的年月日时分后自动触发单次 Telegram 提醒（后台每分钟巡检）。
  - **提前天数提醒 (`reminderDays`)**：未设置精准时间时，在到期前 N 天触发到期提醒。
- **状态自动流转**：支持待处理（`pending`）、手动完成（`done`）以及过期自动标记（`expired`）。

### 5. 🤖 Telegram Bot 通知与双向交互
- **用户隔离通道**：每个账号独立绑定 Telegram Bot Token、Chat ID 与 Webhook Secret。
- **交互式机器人指令**（支持 Webhook 回调与 60 秒交互式会话键盘）：
  - `/bind <用户名> <密码>`：在 Telegram 中安全绑定系统账号（受密码锁定与 Chat ID 限频保护）
  - `/domains` / `🌐 域名列表`：查看当前监控域名及 SSL/注册到期状态
  - `/domain add <域名>` / `➕ 添加域名`：快速添加域名并自动执行首次巡检
  - `/todos` / `📋 待办列表`：查看进行中的待办事项
  - `/todo add <标题> [天数|日期]` / `➕ 添加待办`：快速创建待办任务
  - `/help`、`/cancel`：查看帮助或取消当前交互会话
- **Webhook 同步与自检**：在「系统设置」保存配置时自动注册 Telegram Webhook（支持 `X-Telegram-Bot-Api-Secret-Token` 校验），并支持手动同步与发送测试消息。

### 6. ⏱️ 动态调度器与推送审计日志
- **在线动态调整 Cron**：可在「系统设置」修改每日域名巡检（默认 `0 10 * * *`，北京时间）与每日到期提醒（默认 `0 8 * * *`，北京时间）调度表达式，保存即刻生效，无需重启服务。
- **Cron 安全防注入**：严格白名单校验字符集，禁止秒级/高频调度（系统全局调度最小间隔 30 分钟）。
- **通知审计日志**：完整记录域名、接口监控、待办与测试消息的推送状态与详情，支持按类型/状态/时间/关键字筛选与隐藏清理（隐藏后仍保留当日去重计数）。

---

## 🔒 登录与账号安全

公开注册接口（`POST /api/auth/register`）已关闭，部署时不会自动创建默认账号，请使用数据库中已有账号登录。

- **网页登录限频**：按客户端 IP 统计所有登录请求，任意连续 60 秒内最多 5 次，超限返回 HTTP `429` 及 `Retry-After` 响应头。
- **账号连续错误锁定**：同一账号连续输错密码 5 次后触发渐进式锁定（首次 15 分钟，之后按 30、45、75、120 分钟及前两次之和递增，不设上限）；锁定期间重试不延长锁定，登录成功后清零计数。
- **Telegram 绑定共用锁定**：`/bind` 命令与网页登录共用账号锁定策略，并额外按 Chat ID 进行频率限制。
- **反向代理可信 IP**：后端默认不信任转发头；通过反向代理部署时，请配置环境变量 `TRUSTED_PROXY_CIDRS`（多个 CIDR 用逗号分隔）为直连代理网段，并确保代理以真实客户端 IP 覆盖 `X-Forwarded-For`。

---

## 🛠️ 技术栈

| 模块 | 技术选型 |
| :--- | :--- |
| **后端** | Go 1.26 / Gin / GORM / `glebarez/sqlite`（纯 Go，无需 CGO）/ PostgreSQL 驱动 / `robfig/cron/v3` / `pquerna/otp` / `likexian/whois` |
| **前端** | Vue 3 / TypeScript / Vite 8 / Element Plus / Pinia / Vue Router / Axios / Dayjs / `jsQR` |
| **部署** | Docker / Docker Compose / Nginx |

---

## 📁 项目结构

```text
task_schedule/
├── docker-compose.yml        # Docker Compose 一键编排配置
├── README.md
├── server/                   # Go 后端服务
│   ├── cmd/main.go           # 服务入口
│   ├── config/               # 配置加载与 config.yaml 默认配置
│   ├── data/                 # SQLite 数据文件目录（默认 app.db）
│   ├── Dockerfile
│   ├── go.mod
│   └── internal/
│       ├── common/           # 统一响应与错误码
│       ├── cronutil/         # Cron 表达式安全校验与频率限制
│       ├── handler/          # HTTP 路由处理器
│       ├── middleware/       # JWT 鉴权、CORS、日志中间件
│       ├── model/            # GORM 数据模型与数据库初始化
│       ├── router/           # API 路由注册与可信代理配置
│       ├── scheduler/        # 后台定时巡检与动态调度器
│       └── service/          # 核心业务逻辑与单元测试
└── web/                      # Vue 3 前端应用
    ├── Dockerfile
    ├── nginx.conf            # 生产环境 Nginx 静态资源与 /api 反代配置
    ├── package.json
    ├── vite.config.ts
    ├── src/
    │   ├── api/              # Axios 接口封装
    │   ├── layout/           # 后台主布局与侧边栏导航
    │   ├── router/           # 前端路由与鉴权守卫
    │   ├── store/            # Pinia 状态管理
    │   ├── utils/            # 二维码本地解析工具
    │   └── views/            # 仪表盘、域名、接口、TOTP、待办、日志、设置页面
    └── tests/                # 前端单测
```

---

## ⚙️ 配置说明

后端配置文件位于 `server/config/config.yaml`，同时支持通过环境变量覆盖（Viper 自动将 `.` 映射为 `_`，例如 `JWT_SECRET`、`TOTP_ENCRYPT_KEY`、`DATABASE_DRIVER`、`DATABASE_DSN`）：

| 配置项 | 环境变量 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `server.port` | `SERVER_PORT` | `8080` | 后端监听端口 |
| `server.mode` | `SERVER_MODE` | `debug` | Gin 运行模式（生产建议 `release`） |
| `server.base_url` | `SERVER_BASE_URL` | `http://localhost:8080` | 服务基础地址 |
| `database.driver` | `DATABASE_DRIVER` | `sqlite` | 数据库驱动：`sqlite` 或 `postgres` |
| `database.dsn` | `DATABASE_DSN` | `data/app.db` | SQLite 文件路径或 PostgreSQL DSN |
| `jwt.secret` | `JWT_SECRET` | `task-schedule-secret-key-2026-safe` | JWT 签名密钥（**生产环境务必修改**） |
| `jwt.expire` | `JWT_EXPIRE` | `168h` | JWT 过期时间 |
| `totp.encrypt_key` | `TOTP_ENCRYPT_KEY` | `12345678901234567890123456789012` | TOTP AES-256 加密密钥（32 字节，**生产环境务必修改**） |
| `scheduler.domain_check_cron` | `SCHEDULER_DOMAIN_CHECK_CRON` | `0 10 * * *` | 默认域名巡检 Cron（北京时间） |
| `scheduler.reminder_check_cron` | `SCHEDULER_REMINDER_CHECK_CRON` | `0 8 * * *` | 默认到期提醒 Cron（北京时间） |
| - | `TRUSTED_PROXY_CIDRS` | 空 | 可信反向代理 CIDR 列表（逗号分隔） |

> ⚠️ **安全提醒**：`server/config/config.yaml` 中包含本地开发默认密钥。正式部署前，请务必通过环境变量或修改配置替换 `jwt.secret` 与 `totp.encrypt_key`；注意修改 `totp.encrypt_key` 后，旧密钥加密的 TOTP 密钥将无法解密。

---

## 🚀 本地开发与测试

### 1. 启动后端 (Go 1.26+)

```bash
cd server
go run cmd/main.go
```

后端默认监听 `http://localhost:8080`，首次启动会在 `server/data/app.db` 自动初始化 SQLite（开启 WAL 模式）并执行表结构迁移。

### 2. 启动前端 (Node.js 22+ / pnpm)

```bash
cd web
pnpm install
pnpm dev
```

前端默认启动在 `http://localhost:5173`，Vite 已内置 `/api` 代理转发至 `http://localhost:8080`。

### 3. 运行测试与构建

```bash
# 后端单元测试
cd server
go test ./...

# 前端 TOTP 刷新逻辑测试
cd web
node --test tests/totp-refresh.test.mjs

# 前端生产构建
cd web
pnpm build
```

---

## 🐳 Docker Compose 部署

项目根目录提供了 `docker-compose.yml`：

```bash
docker-compose up -d --build
```

默认容器端口映射与数据卷：
- **前端 Web（Nginx）**：`http://localhost:6061`（容器 `80` 端口，并反代 `/api/` 至后端容器）
- **后端 API**：`http://localhost:6060`（容器 `8080` 端口）
- **数据持久化目录**：`./server/data` 挂载至容器 `/app/data`

> 💡 **生产环境提示**：建议在 `docker-compose.yml` 的 `server.environment` 中补充 `JWT_SECRET`、`TOTP_ENCRYPT_KEY` 及 `TRUSTED_PROXY_CIDRS` 等环境变量。
