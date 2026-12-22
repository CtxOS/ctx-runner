# Development Guide

## Requirements

- Go 1.27+
- Docker Engine + Compose v2 for container integration tests
- `gofmt`, `go test`, and `go vet`

## Common commands

```bash
make fmt
make test
make vet
make build
```

## Package overview

- `internal/webhook`: request authentication, event filtering, delivery deduplication.
- `internal/github`: repository registration-token REST client.
- `internal/runner`: admission policy, concurrency guard, and runner lifecycle.
- `internal/runtime/dockercli`: Docker CLI execution and token-file mount handling.
- `internal/config`: environment configuration validation.

## Add a new runtime

Implement `runner.ContainerRuntime` and return a `runner.Handle` that supports `ID`, `Wait`, and `Remove`. Keep the bootstrap token out of runtime process arguments and container environment values.

## Add a token provider

Implement `runner.TokenProvider`. The production direction is a GitHub App provider that mints an installation token on demand, then calls the repository registration-token endpoint. Do not implement a custom GitHub Actions runner protocol.

## Testing guidance

- Unit-test signature verification, webhook filtering, allowlists, label validation, registration-token API errors, and cleanup behavior.
- Use `httptest.Server` for GitHub API tests.
- Mock `ContainerRuntime` for provisioner tests.
- Keep Docker integration tests opt-in and run them only on isolated CI workers.
- Do not use real secrets in tests or fixtures.

## Local webhook testing

Use a private test repository and a temporary webhook tunnel with HTTPS. Configure a new webhook secret and a fine-grained token with the minimum repository Administration: write permission required to mint a registration token. Avoid using a production repository or production secrets for first-run validation.
