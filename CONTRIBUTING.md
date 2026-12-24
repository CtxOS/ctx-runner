# Contributing

Thanks for helping improve CtxRunner. Start by reading `AGENTS.md`, `docs/ARCHITECTURE.md`, and `docs/SECURITY.md`.

## Development checks

```bash
gofmt -w $(find . -name '*.go')
go test -race ./...
go vet ./...
go build ./cmd/ctxrunner
```

Docker integration tests must run on a disposable Linux worker. Never test untrusted workflow code on a host that contains production secrets or sensitive network access.

## Pull requests

- Link the M0–M8 issue being addressed.
- Include tests for success, error, and abuse paths.
- Update docs and examples when behavior or configuration changes.
- Explain any change to a trust boundary and update the threat model.
- Do not commit credentials, registration tokens, `.env` files, or runner workspaces.
- Keep changes narrowly scoped and document operational tradeoffs.
