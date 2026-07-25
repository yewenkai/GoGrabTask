## What changed

Describe the user-visible or operational outcome.

## Why

Link the issue or explain the problem being solved.

## Verification

- [ ] `go test -race ./...`
- [ ] `go vet ./...`
- [ ] `cd web && npm ci && npm run lint && npm run build`
- [ ] Relevant Docker Compose or source-deployment flow tested
- [ ] UI changes checked in English and Simplified Chinese
- [ ] Screenshots attached for visible UI changes
- [ ] Documentation and `CHANGELOG.md` updated when needed

## Security and privacy

- [ ] No credentials, certificates, private endpoints, customer data, or
      company-specific configuration are included.
