# 源码部署

[English](SOURCE_DEPLOYMENT.md) | [简体中文](SOURCE_DEPLOYMENT.zh-CN.md)

本文说明如何从源码构建 GoGrabTask，并在不把应用本身放进 Docker 的情况下运行。
PostgreSQL 和 Redis 可以安装在本机、运行在容器中，也可以使用托管服务。

## 构建结果

构建过程会先编译 React 前端，再将 `web/dist` 嵌入 Go 服务。最终得到的
`bin/gograbtask` 同时包含 API 和 Web 界面，运行服务器不需要再安装 Node.js。

## 环境要求

- Go 1.25 或更高版本
- Node.js 24 和 npm
- PostgreSQL 15 或更高版本，并允许启用 `pgcrypto`
- Redis 7 或更高版本
- 生产环境使用独立 Linux 系统账号
- 对外服务时使用 Caddy、Nginx、Traefik 等 TLS 反向代理

## 本地源码运行

开发体验最简单的方式是只用容器启动基础服务：

```bash
docker compose -f compose.yaml -f compose.dev.yaml up -d postgres redis
cp .env.source.example .env.source.local
```

`compose.dev.yaml` 只把 PostgreSQL 和 Redis 暴露到 `127.0.0.1`，正常生产
Compose 仍保持两个基础服务不对宿主机公开。

将 `.env.source.local` 调整为本地配置：

```dotenv
APP_ENV=development
BIND_ADDRESS=127.0.0.1
PORT=8080
DATABASE_URL=postgres://gograbtask:gograbtask@127.0.0.1:5432/gograbtask?sslmode=disable
REDIS_URL=redis://127.0.0.1:6379/0
JWT_SECRET=development-only-change-me
COOKIE_SECURE=false
ALLOWED_ORIGINS=http://localhost:8080,http://localhost:5173
BOOTSTRAP_ADMIN_PASSWORD=admin123
SEED_DEMO_DATA=true
UPLOAD_DIR=./data/uploads
```

加载变量、构建并启动：

```bash
set -a
. ./.env.source.local
set +a
./scripts/build-source.sh
./bin/gograbtask
```

打开 `http://localhost:8080`。HTTP 服务监听前会自动完成数据库迁移。

## Linux 生产部署

以下示例假设使用独立服务器，并在本机运行 PostgreSQL 和 Redis。请根据发行版调整
包管理器和服务名称。

### 1. 创建数据库

创建数据库角色和数据库，并替换为高强度随机密码：

```sql
CREATE ROLE gograbtask LOGIN PASSWORD 'replace-with-a-long-random-password';
CREATE DATABASE gograbtask OWNER gograbtask;
```

数据库账号需要能够执行：

```sql
CREATE EXTENSION IF NOT EXISTS pgcrypto;
```

如果使用托管数据库，请使用服务商提供的 TLS 连接串和 `sslmode`，不要照抄本地示例
中的 `sslmode=disable`。

### 2. 构建发布二进制

使用普通构建账号执行：

```bash
git clone https://github.com/gograbtask/gograbtask.git
cd gograbtask
git checkout vX.Y.Z
./scripts/build-source.sh
```

脚本会执行 `npm ci`、编译前端、嵌入静态资源，并把 Git 版本、提交号和 UTC 构建
时间写入二进制文件。

### 3. 安装文件和系统账号

以下系统操作使用 root 执行：

```bash
useradd --system --home /var/lib/gograbtask --shell /usr/sbin/nologin gograbtask
install -d -o gograbtask -g gograbtask -m 0750 /var/lib/gograbtask/uploads
install -d -o root -g gograbtask -m 0750 /etc/gograbtask
install -o root -g root -m 0755 bin/gograbtask /usr/local/bin/gograbtask
install -o root -g root -m 0644 deploy/systemd/gograbtask.service /etc/systemd/system/gograbtask.service
install -o root -g gograbtask -m 0640 .env.source.example /etc/gograbtask/gograbtask.env
```

编辑 `/etc/gograbtask/gograbtask.env`，至少替换：

- `DATABASE_URL`
- `JWT_SECRET`
- `BOOTSTRAP_ADMIN_PASSWORD`
- `ALLOWED_ORIGINS`
- 对外域名

保持 `APP_ENV=production`、`COOKIE_SECURE=true`、`SEED_DEMO_DATA=false`。生产配置
校验会主动拒绝已知开发密钥、不安全来源、错误布尔值和演示数据，避免带病启动。

### 4. 使用 systemd 启动

```bash
systemctl daemon-reload
systemctl enable --now gograbtask
systemctl status gograbtask
curl --fail http://127.0.0.1:8080/healthz
curl --fail http://127.0.0.1:8080/readyz
```

查看日志：

```bash
journalctl -u gograbtask -f
```

### 5. 配置 HTTPS

使用 Caddy 时，复制 `deploy/caddy/Caddyfile.example` 并修改域名。Caddy 会自动处理
WebSocket 反向代理。

使用 Nginx 时，参考 `deploy/nginx/gograbtask.conf.example`。必须保留 `Upgrade` 和
`Connection` 请求头，实时刷新才能正常工作；`client_max_body_size` 应大于
`MAX_UPLOAD_MB`。

只有反向代理需要暴露到公网。反向代理和应用位于同一台服务器时，应让 GoGrabTask
只监听 `127.0.0.1`。

## 配置注意事项

`APP_PORT` 只控制 Docker Compose 暴露到宿主机的端口。源码部署使用 `PORT` 和
`BIND_ADDRESS`。

`TRUSTED_PROXIES` 用于指定哪些代理地址可以提供客户端 IP 请求头。不需要客户端
真实 IP 时保持为空，公网监听环境不要配置不受限制的网段。

`DB_MAX_CONNS` 和 `DB_MIN_CONNS` 控制内置 pgx 连接池。部署多个应用实例时，需要
降低单实例连接数，或在 PostgreSQL 前使用 PgBouncer，确保总连接数不超过数据库
容量。

## 升级

1. 备份 PostgreSQL 和上传目录。
2. 切换到目标发布标签并执行 `./scripts/build-source.sh`。
3. 停止服务。
4. 替换 `/usr/local/bin/gograbtask`。
5. 启动服务并检查 `/readyz` 和 `/api/v1/meta`。

数据库迁移使用 PostgreSQL advisory lock 串行执行，并记录 SHA-256 校验值。已经
发布的迁移文件不能修改；数据库变化必须新增更高编号的迁移。

迁移只会自动向前执行，回滚二进制不会自动回滚数据库结构，因此升级前必须保留
数据库备份。

## 备份和恢复

PostgreSQL 与 `UPLOAD_DIR` 是需要持久保存的业务数据：

```bash
pg_dump --format=custom --file=gograbtask.dump gograbtask
tar -C /var/lib/gograbtask -czf gograbtask-uploads.tar.gz uploads
```

Redis 保存登录会话、限流和实时分发状态。Redis 数据丢失会让用户重新登录，但不会
删除任务记录和成果材料。

应当定期执行恢复演练；从未实际恢复过的备份不能视为已经验证。

## 扩容边界

多个 GoGrabTask 进程可以共享 PostgreSQL 和 Redis。成果文件目前保存在
`UPLOAD_DIR`，多服务器部署还必须使用持久化共享文件系统。本版本不隐含支持对象
存储。

## 验证

```bash
go test -race ./...
go vet ./...
cd web && npm ci && npm run lint && npm run build
cd ..
shellcheck scripts/build-source.sh scripts/smoke.sh
BASE_URL=http://127.0.0.1:8080 ./scripts/smoke.sh
```
