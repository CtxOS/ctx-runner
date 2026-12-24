# Agent Instructions — CtxRunner

## Mission

Build a secure, maintainable, Docker-first control plane for ephemeral GitHub Actions self-hosted runners. Preserve the invariant: **one accepted workflow job gets one fresh runner container, and that container is destroyed after its one job**.

## Read before changing code

1. `README.md`
2. `docs/ARCHITECTURE.md`
3. `docs/SECURITY.md`
4. `docs/THREAT_MODEL.md`
5. Relevant milestone issue in `docs/issues/`

## Non-negotiable engineering rules

- Use the official GitHub Actions runner application. Do not reimplement the Actions runner protocol.
- Configure ephemeral runners with `--ephemeral`; do not reuse a runner registration for multiple jobs.
- Never bake credentials into Docker images, build args, source control, logs, or workflow examples.
- Never pass the host Docker socket into a job runner container.
- Keep manager-to-Docker access separate from job-container privileges. The manager is a highly privileged control-plane component.
- Verify GitHub webhook signatures using constant-time HMAC comparison before parsing or acting on payloads.
- Enforce the configured repository allowlist and required runner label before creating a runner.
- Treat webhook deliveries as at-least-once. Deduplicate delivery IDs, and design provisioning operations to be idempotent.
- Use context-aware operations, bounded concurrency, strict input validation, and resource limits.
- Do not execute shell strings assembled from webhook payloads. Use argument arrays for subprocesses.
- Do not log registration tokens, GitHub API tokens, webhook secrets, or environment dumps.
- Runner images must pin the upstream runner version and verify a SHA-256 checksum at build time.
- Keep external dependencies minimal; justify any new dependency in the PR description.

## Go conventions

- Go 1.27+, standard library first.
- Keep packages small and interfaces at the boundary where they enable tests or alternate implementations.
- Pass `context.Context` as the first argument to I/O and lifecycle methods.
- Return wrapped errors with context; do not panic for recoverable failures.
- Add unit tests for validation, security checks, API error handling, and lifecycle failure paths.
- Run `gofmt -w` on changed Go files, then `go test ./...` and `go vet ./...`.

## Container conventions

- Run the container entrypoint and all workflow steps as non-root UID/GID 10001. The entrypoint must consume and unlink the one-time token before starting workflow code.
- Give each runner a unique name, explicit CPU/memory/PID limits, `no-new-privileges`, dropped Linux capabilities, and a dedicated workspace.
- Do not mount host paths other than the unique per-runner temporary token directory; the entrypoint must unlink the token before workflow execution.
- Do not enable privileged mode or host networking.
- Do not add `/var/run/docker.sock` or equivalent daemon access to job containers.
- Remove containers, token files, and temporary workspaces on every exit path.

## Change management

- Implement work in the order M0 through M8 unless an approved issue explains a dependency change.
- Keep `docs/roadmap.md` and milestone issue acceptance criteria synchronized with implementation.
- Update `.env.example`, Compose files, and documentation whenever configuration changes.
- Any change to security boundaries requires a threat-model update and dedicated tests.
- Mark work as complete only when code, tests, docs, and validation are all complete. Do not claim production readiness from passing unit tests alone.

## Definition of done

- Acceptance criteria in the issue are met.
- Tests cover success and failure cases.
- `go test ./...` and `go vet ./...` pass.
- Dockerfiles build with a pinned runner version and verified checksum (where Docker is available).
- No secrets or generated artifacts are committed.
- Relevant docs and examples are updated.
