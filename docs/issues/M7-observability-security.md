# M7 — Add observability and security hardening

## Objective

Make the system diagnosable and reduce operational and supply-chain risks.

## Scope

- [ ] Export Prometheus metrics for queue depth, active runners, provisioning duration, exit codes, API errors, and cleanup failures.
- [ ] Forward runner logs externally before ephemeral container removal; redact secrets.
- [ ] Add alert rules, dashboards, audit events, and retention configuration.
- [ ] Add image scanning, SBOM generation, signing, provenance, and dependency update automation.
- [ ] Add network egress policy, secret manager integration, and a GitHub App token provider.
- [ ] Commission security review and container/VM isolation assessment.

## Acceptance criteria

- [ ] Logs remain accessible after runner removal.
- [ ] Metrics and alerts detect stuck runners and cleanup failures.
- [ ] No secret values appear in logs or metric labels.
- [ ] Images have SBOM and verified signatures in release pipeline.
- [ ] Security review findings are fixed or formally risk-accepted.

## Dependencies

M4–M6

## Notes

Keep the corresponding architecture, security, and development documentation synchronized. Any change to a trust boundary requires a threat-model update and security tests.
