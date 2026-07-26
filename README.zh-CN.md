# GoGrabTask

**面向团队的开源 Golang 任务抢单系统，覆盖任务发布、公平抢单、成果提交、审核和志愿分配。**

[English](README.md) | [简体中文](README.zh-CN.md)

GoGrabTask 是一个使用 Go、React、PostgreSQL 和 Redis 构建的可自部署团队协作系统。
它把共享任务池变成一套可追踪的流程：发布任务、审核任务、开启抢单、保证并发下只有
一人抢单成功、收集成果，最后完成验收。

整个产品使用 Apache License 2.0 开源，不设置付费版、企业版专属能力或闭源功能。

![GoGrabTask 中文移动端界面](docs/screenshots/mobile-zh.jpg)

## 一条命令启动

只需要安装 Docker 和 Docker Compose：

```bash
docker compose up -d --build
```

打开 [http://localhost:8080](http://localhost:8080)，使用以下账号登录：

```text
用户名：admin
密码：admin123
```

默认 Compose 配置会同时创建演示用户和演示任务，适合本地体验。对外提供服务前，
请先阅读[生产部署](#生产部署)。

## 已实现功能

下表列出的能力全部包含在当前仓库中。

| 功能范围 | 已实现内容 |
| --- | --- |
| 任务发布 | 创建、编辑任务，支持标题、说明、积分、部门、ISO 周、抢单开始时间和截止时间 |
| 任务审核 | 非超级管理员发布的任务先进入审核；审核人可以通过或附意见退回 |
| 抢单窗口 | 单个开启/关闭抢单、按周批量开启/关闭，并可按预定时间自动开启 |
| 并发抢单 | PostgreSQL 使用带状态条件的原子更新；即使多个请求同时到达，也只有一人能够抢单成功 |
| 任务归属 | 在角色和部门权限约束下完成抢单、退单和转单 |
| 成果提交 | 负责人可以填写成果说明，并上传 PDF、DOCX、XLSX、PNG、JPG 或 ZIP 材料 |
| 成果验收 | 部门管理员可以通过成果、要求修改，或附审核意见废止任务 |
| 志愿分配 | 用户可按顺序填报若干任务志愿；管理员执行确定性的公平分配，每轮每人最多获得一个任务 |
| 审计记录 | 重要状态变化均记录操作人、原状态、新状态、意见、扩展信息和时间 |
| 实时更新 | 使用 Redis Pub/Sub 和登录鉴权 WebSocket，在多个应用实例之间同步看板刷新事件 |
| 查询与报表 | 按周、状态、部门、个人范围和关键词筛选，支持分页，并将当前筛选结果导出为 UTF-8 CSV |
| 用户与角色 | 创建用户、分配角色和部门、启停账号、重置密码、首次登录强制改密 |
| 登录安全 | Bcrypt 密码哈希、JWT 签名、Redis 会话、HttpOnly Cookie、会话注销和登录限流 |
| 公开任务看板 | `/public` 提供可选的只读任务看板，可完全公开、使用共享密码保护，或彻底关闭 |
| 中英文界面 | 所有产品页面支持 English / 简体中文切换，并在浏览器中保存语言偏好 |
| 运维能力 | 健康与就绪探针、结构化日志、自动数据库迁移、Docker 持久卷、优雅退出和冒烟脚本 |

## 任务流程

```text
待任务审核
    │
    ├── 退回 ──> 待修改 ──> 重新提交
    │
    └── 通过
          ↓
      等待抢单 ──> 开放抢单 ──> 已领取 ──> 待成果审核
                                    ↑             │
                                    └── 要求修改 ─┘
                                                  │
                                            已完成 / 已废止
```

PostgreSQL 是任务数据的唯一事实源。Redis 只承担登录会话、限流和实时事件分发，
不会再采用任务数据同时写数据库和缓存的双写模式。

## 角色权限

| 角色 | 主要权限 |
| --- | --- |
| `super` | 管理全部部门、用户、公开看板配置和按周批量操作 |
| `admin` | 管理本部门低级别角色、控制抢单窗口、验收成果、执行志愿分配 |
| `reviewer` | 创建任务、审核本部门新发布的任务 |
| `member` | 浏览任务池、抢单、退单、转单、提交成果和填报志愿 |

所有权限均由后端 API 校验，不会把“前端隐藏了按钮”当作权限控制。

## 技术架构

```text
React + TypeScript
        │ REST / 登录鉴权 WebSocket
        ▼
Go + Gin API
   ├── PostgreSQL  任务、用户、志愿、审计事件、配置
   ├── Redis       会话、限流、Pub/Sub
   └── 持久卷      成果材料
```

Go 服务会内嵌生产版前端文件，因此部署时只有一个应用容器，外加 PostgreSQL 和
Redis 两个基础服务。

## 配置说明

不创建环境文件也能直接执行 `docker compose up -d --build`。正式部署时请将
`.env.example` 复制为 `.env`。

| 环境变量 | 默认值 | 用途 |
| --- | --- | --- |
| `APP_ENV` | `development` | 设为 `production` 后强制校验密钥强度 |
| `BIND_ADDRESS` / `PORT` | `0.0.0.0` / `8080` | 原生二进制监听地址和端口 |
| `APP_PORT` | `8080` | Compose 暴露到主机的端口 |
| `POSTGRES_*` | 本地体验值 | 数据库名称和账号密码 |
| `DATABASE_URL` | 本机 PostgreSQL | 源码部署或托管数据库使用的 pgx 连接串 |
| `DB_MAX_CONNS` / `DB_MIN_CONNS` | `20` / `2` | 单个进程的 PostgreSQL 连接池上下限 |
| `JWT_SECRET` | 仅开发可用 | 会话签名密钥，生产环境至少 32 个字符 |
| `SESSION_TTL` | `24h` | 登录会话有效期 |
| `COOKIE_SECURE` | `false` | HTTPS 环境必须设为 `true` |
| `ALLOWED_ORIGINS` | `http://localhost:8080` | 允许的浏览器精确来源，可用逗号分隔 |
| `TRUSTED_PROXIES` | 空 | 可以提供客户端 IP 请求头的精确代理 IP 或 CIDR |
| `BOOTSTRAP_ADMIN_*` | `admin` / `admin123` | 用户表为空时创建的首个管理员 |
| `SEED_DEMO_DATA` | Compose 中为 `true` | 空数据库是否创建演示账号和任务 |
| `MAX_UPLOAD_MB` | `25` | 单个成果材料大小限制 |
| `MAX_PREFERENCES` | `3` | 每人每周最多填报的志愿数量 |

完整生产配置模板见 [.env.example](.env.example)。

## 生产部署

1. 将 `.env.example` 复制为 `.env`。
2. 更换 PostgreSQL 密码、JWT 密钥和首个管理员密码。
3. 保持 `APP_ENV=production`，设置 `SEED_DEMO_DATA=false`，并填写准确的
   HTTPS 来源。
4. 设置 `COOKIE_SECURE=true`。
5. 使用 Caddy、Traefik 或 Nginx 等反向代理为 8080 端口终止 TLS。
6. 备份 PostgreSQL 和应用上传卷。Redis 丢失只会让登录会话、实时分发和限流状态
   失效。

项目不会携带私有证书，也不会假设固定域名、服务器、云平台或公司数据库。

## 从源码构建和部署

GoGrabTask 也可以直接部署为原生二进制文件。源码构建会先编译 React 界面，再把
静态资源嵌入 Go 可执行文件，因此运行服务器不需要安装 Node.js。

完整步骤见[源码部署说明](docs/SOURCE_DEPLOYMENT.zh-CN.md)，内容包括：

- 本地源码运行；
- 安全加固后的 systemd 服务；
- Caddy 与 Nginx WebSocket 反向代理示例；
- 生产环境变量；
- 数据库迁移、升级、备份、恢复和多实例部署边界。

## 本地开发

先启动基础服务：

```bash
docker compose -f compose.yaml -f compose.dev.yaml up -d postgres redis
```

分别启动后端和前端：

```bash
go run ./cmd/server
```

```bash
cd web
npm ci
npm run dev
```

Vite 开发页面位于 [http://localhost:5173](http://localhost:5173)，API 请求会代理到
8080 端口。

## 验证方式

```bash
go test -race ./...
go vet ./...
cd web && npm ci && npm run lint && npm run build
docker compose up -d --build
./scripts/smoke.sh
```

健康检查：

- `GET /healthz`：进程健康状态
- `GET /readyz`：PostgreSQL 和 Redis 就绪状态

REST API 统一使用 `/api/v1` 前缀，接口清单和请求示例见
[docs/API.zh-CN.md](docs/API.zh-CN.md)。

## 项目结构

```text
cmd/server/             应用入口
internal/auth/          密码和会话
internal/config/        环境变量配置
internal/domain/        角色、任务状态和 API 模型
internal/httpapi/       路由、中间件和处理器
internal/realtime/      Redis Pub/Sub 与 WebSocket 分发
internal/service/       权限和流程编排
internal/store/         PostgreSQL 查询与迁移
web/                    中英文 React + TypeScript 界面
scripts/                运维检查脚本
deploy/                 systemd 与反向代理示例
compose.dev.yaml        仅绑定本机端口的开发数据库配置
```

## 开源来源和隐私边界

GoGrabTask 是一个干净、可移植的新实现，吸收了作者早期内部学习项目中的实践经验。
仓库不包含旧项目中的公司接口、账号密码、TLS 证书、服务器路径或私有数据。发布
Fork 前仍建议同时对当前文件和 Git 历史执行密钥扫描。

## 贡献与安全

提交 Pull Request 前请阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 和
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)，版本变化见
[CHANGELOG.md](CHANGELOG.md)。安全问题请按 [SECURITY.md](SECURITY.md)
中的私下渠道反馈。

## 开源协议

[Apache License 2.0](LICENSE) © 2026 Yewenkai。
