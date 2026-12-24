# M0 — Architecture and repository foundation

## Objective

Create the project foundation and freeze the first-release architecture before implementing runner behavior.

## Scope

- [ ] Create the repository structure, Go module, lint/test commands, contribution templates, and MIT license.
- [ ] Document Docker-first topology, runner lifecycle, package boundaries, trust boundaries, and explicit non-goals.
- [ ] Document why the manager is privileged and why job containers must not receive the Docker socket.
- [ ] Define supported host OS/architecture and first MVP deployment topology.

## Acceptance criteria

- [ ] README, AGENTS.md, architecture spec, security spec, and threat model are present.
- [ ] Go module builds and the initial test command runs.
- [ ] M1–M8 issues have dependencies, scope, and acceptance criteria.
- [ ] Security review approves the baseline trust boundaries.

## Dependencies

None

## Notes

Keep the corresponding architecture, security, and development documentation synchronized. Any change to a trust boundary requires a threat-model update and security tests.
