# Source deployment

[English](SOURCE_DEPLOYMENT.md) | [简体中文](SOURCE_DEPLOYMENT.zh-CN.md)

This guide builds GoGrabTask from source and runs the resulting single binary
without putting the application itself in Docker. PostgreSQL and Redis may run
locally, in containers, or as managed services.

## What the build produces

The React application is compiled first. Go then embeds `web/dist` into the
server binary. The resulting `bin/gograbtask` contains both the API and web UI;
Node.js is not required on the runtime host.

## Requirements

- Go 1.25 or newer
- Node.js 24 and npm
- PostgreSQL 15 or newer with permission to enable `pgcrypto`
- Redis 7 or newer
- A Linux service account for production
- Caddy, Nginx, Traefik, or another TLS reverse proxy for public access

## Local source run

The fastest development-oriented path is to run only the infrastructure in
containers:

```bash
docker compose -f compose.yaml -f compose.dev.yaml up -d postgres redis
cp .env.source.example .env.source.local
```

`compose.dev.yaml` publishes PostgreSQL and Redis only on `127.0.0.1`. The
normal production Compose file keeps both services private.

Edit `.env.source.local` for local development:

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

Load the variables, build, and start:

```bash
set -a
. ./.env.source.local
set +a
./scripts/build-source.sh
./bin/gograbtask
```

Open `http://localhost:8080`. Database migrations run automatically before the
HTTP listener starts.

## Production installation on Linux

The commands below assume a dedicated host and local PostgreSQL/Redis. Adapt
the package manager and service names to your distribution.

### 1. Create the database

Create a role and database, then use a long random password:

```sql
CREATE ROLE gograbtask LOGIN PASSWORD 'replace-with-a-long-random-password';
CREATE DATABASE gograbtask OWNER gograbtask;
```

The database role must be able to run:

```sql
CREATE EXTENSION IF NOT EXISTS pgcrypto;
```

For a managed database, use its TLS connection string and keep the provider's
required `sslmode` instead of copying the local `sslmode=disable` example.

### 2. Build a release binary

Run as a normal build user:

```bash
git clone https://github.com/gograbtask/gograbtask.git
cd gograbtask
git checkout vX.Y.Z
./scripts/build-source.sh
```

The script uses `npm ci`, builds the UI, embeds it, and records the Git version,
commit, and UTC build time in the binary.

### 3. Install files and service account

Run the system changes as root:

```bash
useradd --system --home /var/lib/gograbtask --shell /usr/sbin/nologin gograbtask
install -d -o gograbtask -g gograbtask -m 0750 /var/lib/gograbtask/uploads
install -d -o root -g gograbtask -m 0750 /etc/gograbtask
install -o root -g root -m 0755 bin/gograbtask /usr/local/bin/gograbtask
install -o root -g root -m 0644 deploy/systemd/gograbtask.service /etc/systemd/system/gograbtask.service
install -o root -g gograbtask -m 0640 .env.source.example /etc/gograbtask/gograbtask.env
```

Edit `/etc/gograbtask/gograbtask.env`. At minimum, replace:

- `DATABASE_URL`
- `JWT_SECRET`
- `BOOTSTRAP_ADMIN_PASSWORD`
- `ALLOWED_ORIGINS`
- the public hostname

Keep `APP_ENV=production`, `COOKIE_SECURE=true`, and `SEED_DEMO_DATA=false`.
The production validator deliberately refuses known development secrets,
insecure origins, invalid boolean values, and demo data.

### 4. Start with systemd

```bash
systemctl daemon-reload
systemctl enable --now gograbtask
systemctl status gograbtask
curl --fail http://127.0.0.1:8080/healthz
curl --fail http://127.0.0.1:8080/readyz
```

Logs are available through:

```bash
journalctl -u gograbtask -f
```

### 5. Add HTTPS

For Caddy, copy `deploy/caddy/Caddyfile.example` and replace the hostname.
Caddy handles WebSocket proxying automatically.

For Nginx, adapt `deploy/nginx/gograbtask.conf.example`. Keep the `Upgrade` and
`Connection` headers so authenticated realtime updates continue to work. Set
`client_max_body_size` above `MAX_UPLOAD_MB`.

Only the reverse proxy should be internet-facing. Keep GoGrabTask bound to
`127.0.0.1` when the proxy is on the same host.

## Configuration notes

`APP_PORT` is a Docker Compose host-port variable. A source deployment uses
`PORT` and `BIND_ADDRESS`.

`TRUSTED_PROXIES` controls which proxy addresses may supply client IP headers.
Leave it empty for direct access or when client-IP forwarding is not needed.
Never use an unrestricted proxy range on an internet-facing listener.

`DB_MAX_CONNS` and `DB_MIN_CONNS` control the built-in pgx connection pool.
For many application replicas, lower the per-process limit or put PgBouncer in
front of PostgreSQL so the total connection count stays within the database
capacity.

## Upgrades

1. Back up PostgreSQL and the upload directory.
2. Check out the desired release tag and run `./scripts/build-source.sh`.
3. Stop the service.
4. Replace `/usr/local/bin/gograbtask`.
5. Start the service and verify `/readyz` and `/api/v1/meta`.

Migrations are serialized with a PostgreSQL advisory lock and their SHA-256
checksums are recorded. Never edit an already released migration; add a new
numbered migration instead.

Schema migrations run forward automatically. A binary rollback does not undo a
schema migration, so preserve a database backup before upgrading.

## Backups and recovery

PostgreSQL and `UPLOAD_DIR` are the durable business data:

```bash
pg_dump --format=custom --file=gograbtask.dump gograbtask
tar -C /var/lib/gograbtask -czf gograbtask-uploads.tar.gz uploads
```

Redis stores sessions, rate limits, and realtime distribution state. Losing
Redis signs users out but does not remove task records or uploaded materials.

Test restoration periodically. A backup that has never been restored is not a
verified backup.

## Scaling boundary

Multiple GoGrabTask processes can share PostgreSQL and Redis. Uploaded files
currently use `UPLOAD_DIR`, so multiple hosts must also share that directory
through a durable shared filesystem. Object-storage support is not implied by
the current release.

## Verification

```bash
go test -race ./...
go vet ./...
cd web && npm ci && npm run lint && npm run build
cd ..
shellcheck scripts/build-source.sh scripts/smoke.sh
BASE_URL=http://127.0.0.1:8080 ./scripts/smoke.sh
```
