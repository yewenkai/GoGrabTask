# Contributing to GoGrabTask

Thank you for improving GoGrabTask. The entire product is open source under the
MIT License; there is no private "Pro" feature backlog.

## Development setup

1. Start PostgreSQL and Redis with `docker compose up -d postgres redis`.
2. Run the API with `go run ./cmd/server`.
3. Run the UI with `cd web && npm install && npm run dev`.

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
