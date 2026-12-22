# M2 — Implement ephemeral runner bootstrap

## Objective

Create a safe container entrypoint that configures the runner for exactly one job.

## Scope

- [ ] Read registration token from a mounted file, never from a baked image or Docker environment variable.
- [ ] Run as UID/GID 10001, read the unique mounted token file, and unlink it before configuring the runner or accepting workflow code.
- [ ] Configure with --ephemeral and --disableupdate.
- [ ] Run the official runner as UID 10001.
- [ ] Remove the local token copy after config completes and preserve actionable startup errors.

## Acceptance criteria

- [ ] Missing or empty token file fails closed.
- [ ] Token is not printed to stdout/stderr.
- [ ] config.sh receives the repository URL, runner name, labels, ephemeral and disable-update options.
- [ ] Runner process and workflow steps execute as non-root.
- [ ] Entrypoint behavior is covered by shell-level tests or an isolated container integration test.

## Dependencies

M1

## Notes

Keep the corresponding architecture, security, and development documentation synchronized. Any change to a trust boundary requires a threat-model update and security tests.
