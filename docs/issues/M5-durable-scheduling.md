# M5 — Add durable queue, idempotency, and reconciliation

## Objective

Make the manager restart-safe and safe to run with multiple replicas.

## Scope

- [ ] Replace in-memory delivery store and process-local semaphore with Redis or PostgreSQL-backed state.
- [ ] Persist delivery ID, repository, workflow job ID, state transitions, container ID, runner name, and timestamps.
- [ ] Use a uniqueness key for repository + workflow job ID and idempotent state transitions.
- [ ] Implement startup and periodic orphan-container reconciliation using manager labels.
- [ ] Add bounded retry/backoff and dead-letter handling for persistent provisioning failures.

## Acceptance criteria

- [ ] Restart during each lifecycle phase does not leak tokens or orphan runners.
- [ ] Two manager replicas cannot provision duplicate runners for the same job.
- [ ] Queue saturation and transient API failures recover without dropping accepted jobs.
- [ ] Recovery and data-retention policies are documented.

## Dependencies

M4

## Notes

Keep the corresponding architecture, security, and development documentation synchronized. Any change to a trust boundary requires a threat-model update and security tests.
