# GoGrabTask

**An open-source Golang task claiming system for publishing work, fair
first-come claiming, submissions, reviews, and preference-based assignment.**

[English](README.md) | [简体中文](README.zh-CN.md)

GoGrabTask is a self-hosted team workflow application built with Go, React,
PostgreSQL, and Redis. It turns a shared task pool into an auditable process:
publish a task, approve it, open the claim window, let one person claim it
atomically, collect the result, and review the submission.

The complete product is available under the Apache License 2.0. There is no paid,
Enterprise-only, or closed-source feature tier.

![GoGrabTask English dashboard](docs/screenshots/dashboard-en.jpg)

## One-command start

Docker and Docker Compose are the only requirements.

```bash
docker compose up -d --build
```

Open [http://localhost:8080](http://localhost:8080) and sign in:

```text
Username: admin
Password: admin123
```

The default Compose configuration also creates demonstration users and tasks.
It is intended for local evaluation. Read [Production deployment](#production-deployment)
before exposing the service to a network.

## What is implemented

Everything in this table is included in this repository.

| Area | Included behavior |
| --- | --- |
| Task publishing | Create and edit tasks with a title, description, points, department, ISO week, claim start, and claim deadline |
| Task approval | Non-super users submit new tasks for approval; reviewers can approve them or return them with a comment |
| Claim windows | Open or close one task, open or close all scheduled tasks in a week, and automatically open tasks when their scheduled time arrives |
| Concurrent claiming | PostgreSQL performs a conditional atomic update, so only one user can win a task even when requests arrive at the same time |
| Ownership | Claim, return, and transfer a task while enforcing role and department boundaries |
| Work submission | The assignee can submit feedback and an optional PDF, DOCX, XLSX, PNG, JPG, or ZIP file up to the configured size |
| Completion review | Department administrators can approve a submission, request changes, or void it with a review comment |
| Preference-based assignment | Users rank up to a configurable number of eligible tasks; administrators run a deterministic, fair assignment that gives each user at most one task per run |
| Audit history | Every important state change records the actor, previous state, new state, comment, metadata, and timestamp |
| Realtime updates | Redis Pub/Sub and authenticated WebSockets refresh connected dashboards across application instances |
| Search and reporting | Filter by week, status, department, scope, or keyword; paginate results and export the current result set as UTF-8 CSV |
| User and role management | Create users, assign roles and departments, activate/deactivate accounts, reset passwords, and force password changes |
| Authentication | Bcrypt password hashing, signed JWT sessions stored in Redis, HttpOnly cookies, logout/revocation, and login rate limiting |
| Public task board | Optional read-only board at `/public`, either open, protected by a shared password, or completely disabled |
| Bilingual interface | Every product screen supports English and Simplified Chinese, with the preference stored in the browser |
| Operations | Health/readiness endpoints, structured request logs, automatic schema migrations, persistent Docker volumes, graceful shutdown, and a smoke-test script |

## Workflow

```text
Pending approval
      │
      ├── rejected ──> Revision needed ──> resubmit
      │
      └── approved
             ↓
         Scheduled ──> Open ──> Claimed ──> Waiting for review
                                    ↑                │
                                    └── changes ─────┘
                                                     │
                                           Completed or Voided
```

The database is the single source of truth. Redis is used only for sessions,
rate limiting, and realtime event distribution; task data is not dual-written
to a cache.

## Roles

| Role | Main permissions |
| --- | --- |
| `super` | All departments, user administration, public-board settings, weekly batch operations |
| `admin` | Manage lower roles in the same department, operate claim windows, review submissions, run preference assignment |
| `reviewer` | Create tasks and review newly published tasks in the same department |
| `member` | Browse the task pool, claim/return/transfer owned tasks, submit work, and rank preferences |

Permissions are checked by the API. Hiding a button in the UI is never treated
as authorization.

## Architecture

```text
React + TypeScript
        │ REST / authenticated WebSocket
        ▼
Go + Gin API
   ├── PostgreSQL  task data, users, preferences, audit events, settings
   ├── Redis       sessions, rate limits, Pub/Sub
   └── Volume      uploaded submission material
```

The Go server embeds the production frontend bundle, so the deployed
application is a single app container plus PostgreSQL and Redis.

## Configuration

`docker compose up -d --build` works without creating an environment file.
For controlled deployments, copy `.env.example` to `.env`.

| Variable | Default | Purpose |
| --- | --- | --- |
| `APP_ENV` | `development` | Enables strict secret validation when set to `production` |
| `BIND_ADDRESS` / `PORT` | `0.0.0.0` / `8080` | Native-binary listen address and port |
| `APP_PORT` | `8080` | Host port exposed by Compose |
| `POSTGRES_*` | local evaluation values | Database name and credentials |
| `DATABASE_URL` | local PostgreSQL | Explicit pgx connection string, especially for source or managed-database deployments |
| `DB_MAX_CONNS` / `DB_MIN_CONNS` | `20` / `2` | Per-process PostgreSQL connection pool bounds |
| `JWT_SECRET` | development-only value | HMAC session-signing secret; 32+ characters in production |
| `SESSION_TTL` | `24h` | Login session lifetime |
| `COOKIE_SECURE` | `false` | Set to `true` behind HTTPS |
| `ALLOWED_ORIGINS` | `http://localhost:8080` | Exact comma-separated browser origins |
| `TRUSTED_PROXIES` | empty | Exact proxy IP addresses or CIDR ranges allowed to supply client-IP headers |
| `BOOTSTRAP_ADMIN_*` | `admin` / `admin123` | First administrator, created only when the user table is empty |
| `SEED_DEMO_DATA` | `true` in Compose | Adds example users and tasks to an empty database |
| `MAX_UPLOAD_MB` | `25` | Submission file limit |
| `MAX_PREFERENCES` | `3` | Maximum ranked choices per user and ISO week |

See [.env.example](.env.example) for the complete production template.

## Production deployment

1. Copy `.env.example` to `.env`.
2. Replace the PostgreSQL password, JWT secret, and bootstrap password.
3. Keep `APP_ENV=production`, `SEED_DEMO_DATA=false`, and set the exact HTTPS
   origin.
4. Set `COOKIE_SECURE=true`.
5. Put port 8080 behind a TLS-terminating reverse proxy such as Caddy, Traefik,
   or Nginx.
6. Back up PostgreSQL and the application upload volume. Redis loss only
   invalidates sessions and transient realtime/rate-limit state.

The app intentionally does not ship private certificates or assume a specific
domain, server, cloud, or company database.

## Build and deploy from source

GoGrabTask can also run as a native binary. The source build compiles the React
UI, embeds it in the Go executable, and does not require Node.js on the runtime
server.

See [Source deployment](docs/SOURCE_DEPLOYMENT.md) for:

- local source execution;
- a hardened systemd service;
- Caddy and Nginx WebSocket proxy examples;
- production environment variables;
- database migrations, upgrades, backups, recovery, and multi-instance limits.

## Local development

Start the infrastructure:

```bash
docker compose -f compose.yaml -f compose.dev.yaml up -d postgres redis
```

Run the API and UI in separate terminals:

```bash
go run ./cmd/server
```

```bash
cd web
npm ci
npm run dev
```

The Vite development server is available at
[http://localhost:5173](http://localhost:5173) and proxies API calls to port
8080.

## Verification

```bash
go test -race ./...
go vet ./...
cd web && npm ci && npm run lint && npm run build
docker compose up -d --build
./scripts/smoke.sh
```

Health endpoints:

- `GET /healthz` — process health
- `GET /readyz` — PostgreSQL and Redis readiness

The main REST API is namespaced under `/api/v1`. See
[docs/API.md](docs/API.md) for the endpoint inventory and request examples.

## Project structure

```text
cmd/server/             application entry point
internal/auth/          password and session handling
internal/config/        environment configuration
internal/domain/        roles, task states, and API models
internal/httpapi/       routes, middleware, and handlers
internal/realtime/      Redis Pub/Sub and WebSocket fan-out
internal/service/       permissions and workflow orchestration
internal/store/         PostgreSQL queries and migrations
web/                    bilingual React + TypeScript application
scripts/                operational checks
deploy/                 systemd and reverse-proxy examples
compose.dev.yaml        localhost-only development database ports
```

## Open-source origin and privacy

GoGrabTask is a clean, portable implementation informed by lessons from an
earlier learning-stage internal prototype. It does not include the prototype's
company endpoints, credentials, TLS certificates, server paths, or private
data. Before publishing a fork, run a secret scanner and review the Git history
as well as the current working tree.

## Contributing and security

Read [CONTRIBUTING.md](CONTRIBUTING.md) and
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) before sending a pull request. See
[CHANGELOG.md](CHANGELOG.md) for release notes. Report security issues through
the private process described in [SECURITY.md](SECURITY.md).

## License

[Apache License 2.0](LICENSE) © 2026 Yewenkai.
