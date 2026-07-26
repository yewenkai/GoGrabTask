# Changelog

All notable changes to GoGrabTask are documented here. The project follows
[Semantic Versioning](https://semver.org/), and release dates use ISO 8601.

## Unreleased

### Changed

- Switched the project license from MIT to Apache License 2.0.

### Added

- Bilingual task pool, approval, claiming, submission, review, preferences,
  user management, public board, CSV export, audit history, and realtime UI.
- One-command Docker Compose deployment and a native source-build path.
- Hardened systemd, Caddy, and Nginx deployment examples.
- Health/readiness endpoints and build metadata.

### Security

- Production secret, HTTPS-origin, secure-cookie, proxy, and demo-data
  validation.
- Cookie-session CSRF checks, temporary-password gating, session rotation,
  login throttling, and restrictive browser security headers.

### Operations

- Serialized, checksummed database migrations and operational indexes.
- Configurable PostgreSQL pool limits, graceful shutdown, durable upload
  cleanup, smoke tests, and CI verification.
