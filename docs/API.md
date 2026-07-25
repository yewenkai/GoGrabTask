# GoGrabTask API

[English](API.md) | [简体中文](API.zh-CN.md)

All JSON endpoints use the `/api/v1` prefix. Successful login sets an HttpOnly
cookie; clients may also send `Authorization: Bearer <token>`.

Errors use one shape:

```json
{
  "error": {
    "code": "invalid_transition",
    "message": "The task is no longer in a state that allows this action."
  }
}
```

## Public endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | Process health |
| `GET` | `/readyz` | PostgreSQL and Redis readiness |
| `GET` | `/api/v1/meta` | Product version, locales, and license |
| `POST` | `/api/v1/auth/login` | Create a session |
| `GET` | `/api/v1/public/settings` | Public-board access mode |
| `GET` | `/api/v1/public/tasks` | Read-only task list; use `X-Public-Password` when configured |

## Authenticated endpoints

Users created with an initial password, or reset to a temporary password, may
only call `/auth/me`, `/auth/logout`, and `/auth/change-password` until the
password is changed. Other endpoints return `password_change_required`.

Browser requests authenticated by Cookie are protected with `SameSite=Lax`,
exact origin checks for unsafe methods, and the configured CORS allowlist.
Non-browser clients should prefer `Authorization: Bearer <token>`.

### Session and users

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/auth/me` | Current user |
| `POST` | `/auth/logout` | Revoke current session |
| `POST` | `/auth/change-password` | Change current password |
| `GET` | `/users` | List visible team users |
| `POST` | `/users` | Create a user |
| `PATCH` | `/users/:id` | Update role, department, profile, or active state |
| `POST` | `/users/:id/reset-password` | Generate a temporary password and revoke sessions |

### Tasks

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/dashboard/stats` | Live workflow counts |
| `GET` | `/weeks` | ISO weeks containing tasks |
| `GET` | `/tasks` | Filtered, paginated task list |
| `POST` | `/tasks` | Create a task |
| `GET` | `/tasks/export` | Export the current filters as UTF-8 CSV |
| `GET` | `/tasks/:id` | Task detail |
| `PATCH` | `/tasks/:id` | Edit task detail or resubmit a returned task |
| `DELETE` | `/tasks/:id` | Delete a task |
| `GET` | `/tasks/:id/events` | Audit timeline |
| `POST` | `/tasks/:id/review` | Approve or reject a new task |
| `POST` | `/tasks/:id/window` | Open or close its claim window |
| `POST` | `/tasks/:id/claim` | Atomically claim an open task |
| `POST` | `/tasks/:id/return` | Return owned work to the pool |
| `POST` | `/tasks/:id/transfer` | Transfer ownership |
| `POST` | `/tasks/:id/submission` | Multipart feedback and optional material |
| `POST` | `/tasks/:id/submission-review` | Approve, request changes, or void |
| `GET` | `/tasks/:id/material` | Download submission material |
| `POST` | `/task-windows/batch` | Open or close a full ISO week |

List query parameters:

- `page`, `page_size`
- `week_key`
- `status`
- `department`
- `search`
- `scope=mine|created|review`

### Preferences and settings

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/preferences?week_key=...` | List personal or administrative preference data |
| `PUT` | `/preferences/me` | Replace the current user's ordered choices |
| `POST` | `/preferences/assign` | Run fair assignment for a week |
| `PUT` | `/settings/public` | Configure the public task board |
| `GET` | `/ws` | Authenticated realtime WebSocket |

## Examples

`GET /api/v1/meta` also reports the build version, commit, UTC build time,
whether demo data is enabled, and the configured upload limit.

Login:

```bash
curl -c cookies.txt \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}' \
  http://localhost:8080/api/v1/auth/login
```

Create a task:

```bash
curl -b cookies.txt \
  -H 'Content-Type: application/json' \
  -d '{
    "title": "Review support runbook",
    "description": "Check ownership and remove obsolete steps.",
    "points": 3,
    "department": "Platform",
    "week_key": "2026W30",
    "scheduled_at": "2026-07-27T01:00:00Z",
    "claim_deadline": "2026-08-02T10:00:00Z"
  }' \
  http://localhost:8080/api/v1/tasks
```

Claim:

```bash
curl -b cookies.txt -X POST \
  http://localhost:8080/api/v1/tasks/TASK_UUID/claim
```

Submit work:

```bash
curl -b cookies.txt \
  -F 'feedback=Updated all owners and removed seven obsolete steps.' \
  -F 'material=@./evidence.zip' \
  http://localhost:8080/api/v1/tasks/TASK_UUID/submission
```
