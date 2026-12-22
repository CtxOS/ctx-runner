# M8 — Production deployment and release

## Objective

Deliver a supported, documented, repeatable release with operational controls.

## Scope

- [ ] Provide hardened Compose and/or Kubernetes deployment manifests for supported topologies.
- [ ] Document TLS, reverse proxy, firewall, secret management, backup, restore, upgrade, and rollback.
- [ ] Publish versioned manager and runner images with changelog and provenance.
- [ ] Run end-to-end tests against a disposable private GitHub repository.
- [ ] Document supported GitHub.com/GHES versions, architectures, resource sizing, and limitations.
- [ ] Publish incident response and disaster recovery runbooks.

## Acceptance criteria

- [ ] Clean installation and upgrade paths are tested.
- [ ] E2E workflow completes, runner deregisters, and container/token cleanup is verified.
- [ ] Rollback and recovery procedures are exercised.
- [ ] All critical/high security findings are closed or approved.
- [ ] Release notes explicitly state limitations and supported deployment profile.

## Dependencies

M0–M7

## Notes

Keep the corresponding architecture, security, and development documentation synchronized. Any change to a trust boundary requires a threat-model update and security tests.
