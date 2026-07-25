# Security Policy

## Supported versions

Security fixes are applied to the latest release and the `main` branch.

## Reporting a vulnerability

Please do not open a public issue for a suspected vulnerability. Use GitHub's
private vulnerability reporting feature for this repository. Include the
affected version, reproduction steps, impact, and any suggested mitigation.

Do not include real credentials, private task data, or production database
content in a report.

## Deployment baseline

The default Docker Compose credentials are for local evaluation only. Before
exposing GoGrabTask to a network:

1. Copy `.env.example` to `.env`.
2. Set `APP_ENV=production`.
3. Replace the PostgreSQL password, JWT secret, and bootstrap password.
4. Set `COOKIE_SECURE=true` and configure the exact HTTPS origin.
5. Put the app behind a TLS-terminating reverse proxy.
6. Keep `SEED_DEMO_DATA=false` and do not trust unrestricted proxy ranges.

The production configuration validator refuses known development secrets,
plain-HTTP origins, invalid booleans, insecure cookies, and demo data.
