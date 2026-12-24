# M6 — Add resource profiles and horizontal scaling

## Objective

Scale runner capacity across worker hosts and select images from policy-controlled profiles.

## Scope

- [ ] Map approved labels to immutable image references and resource profiles.
- [ ] Implement per-repository concurrency quotas and global host capacity.
- [ ] Add worker registration/heartbeat and lease-based assignment.
- [ ] Implement autoscaling hooks for Docker hosts or cloud worker pools.
- [ ] Evaluate the official GitHub Runner Scale Set Client for non-Kubernetes scaling; evaluate ARC for Kubernetes.

## Acceptance criteria

- [ ] No workflow payload can select an arbitrary image or Docker runtime argument.
- [ ] Profile selection is deterministic and auditable.
- [ ] Capacity scale-up and scale-down respect queue depth and configured limits.
- [ ] Multi-host failures recover through leases.
- [ ] Load tests demonstrate expected parallel runner behavior.

## Dependencies

M5

## Notes

Keep the corresponding architecture, security, and development documentation synchronized. Any change to a trust boundary requires a threat-model update and security tests.
