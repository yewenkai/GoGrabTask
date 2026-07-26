# Contributing to GoGrabTask

Thank you for improving GoGrabTask. The entire product is open source under the
Apache License 2.0; there is no private "Pro" feature backlog.
Participation is governed by [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Development setup

1. Start PostgreSQL and Redis with
   `docker compose -f compose.yaml -f compose.dev.yaml up -d postgres redis`.
2. Run the API with `go run ./cmd/server`.
3. Run the UI with `cd web && npm ci && npm run dev`.

Use `./scripts/build-source.sh` to produce the same embedded single binary used
by a source deployment.

Before opening a pull request:

```bash
go test -race ./...
go vet ./...
cd web
npm run lint
npm run build
```

Keep pull requests focused, document user-visible behavior in both README
languages when necessary, and include tests for workflow or permission changes.
Use the issue templates for reproducible bugs and scoped feature requests.
Security reports must follow [SECURITY.md](SECURITY.md), not a public issue.
