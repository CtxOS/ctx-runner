# M3 — Implement Docker runtime and cleanup

## Objective

Provision a fresh runner container and guarantee cleanup of its container and host-side token file.

## Scope

- [ ] Implement ContainerRuntime and Handle interfaces.
- [ ] Create a mode-0600 token file under a mode-0700 shared secret directory.
- [ ] Apply CPU, memory, swap, PID, dropped-capability, no-new-privileges, and tmpfs settings.
- [ ] Do not mount Docker socket, host network, or arbitrary host paths into runner containers.
- [ ] Wait for container exit and remove container and token file on all handled paths.

## Acceptance criteria

- [ ] Docker adapter uses exec argument arrays, not shell interpolation.
- [ ] Container receives runner token only through a unique per-job temporary directory mount; entrypoint unlinks the token before workflow code starts.
- [ ] Resource limits are visible in docker inspect.
- [ ] Run failure removes token file.
- [ ] Normal exit and timeout cleanup remove the container and token file.
- [ ] An opt-in integration test verifies the lifecycle on a disposable Docker host.

## Dependencies

M2

## Notes

Keep the corresponding architecture, security, and development documentation synchronized. Any change to a trust boundary requires a threat-model update and security tests.
