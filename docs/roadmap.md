# CtxRunner Roadmap — M0 to M8

The roadmap is intentionally staged so a single-job runner works before distributed scaling is added.

| Milestone | Outcome | Depends on |
|---|---|---|
| M0 | Architecture decisions and repository foundation | — |
| M1 | Pinned, verified Docker runner images | M0 |
| M2 | Safe runner entrypoint and ephemeral registration | M1 |
| M3 | Docker runtime adapter and cleanup lifecycle | M2 |
| M4 | Secure GitHub webhook and registration-token integration | M0–M3 |
| M5 | Durable scheduling, idempotency, reconciliation | M4 |
| M6 | Parallel pools, resource profiles, autoscaling | M5 |
| M7 | Observability, supply-chain and security hardening | M4–M6 |
| M8 | Production deployment, operations and release | M0–M7 |

## Milestone issue files

- [M0 — Architecture and repository foundation](issues/M0-architecture-foundation.md)
- [M1 — Pinned runner images](issues/M1-runner-images.md)
- [M2 — Ephemeral runner bootstrap](issues/M2-ephemeral-bootstrap.md)
- [M3 — Docker runtime and cleanup](issues/M3-docker-runtime.md)
- [M4 — GitHub webhook and API integration](issues/M4-github-integration.md)
- [M5 — Durable queue and reconciliation](issues/M5-durable-scheduling.md)
- [M6 — Scaling and resource profiles](issues/M6-scaling-profiles.md)
- [M7 — Observability and security hardening](issues/M7-observability-security.md)
- [M8 — Production deployment and release](issues/M8-production-release.md)

## Global exit criteria

- No persistent runners in the standard job path.
- Every accepted job maps to a unique runner/container identity.
- Duplicate deliveries cannot create duplicate runners.
- Container, workspace, token file, and temporary resources are removed after completion or failure.
- Runner logs and lifecycle events survive container cleanup.
- Public fork PR workflows cannot reach this private runner pool.
- Operational limits, alerts, recovery procedures, and supported deployment topologies are documented.
