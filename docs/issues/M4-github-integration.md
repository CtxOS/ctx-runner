# M4 — Integrate GitHub webhook and registration-token API

## Objective

Accept authenticated workflow_job queued events and provision eligible private-repository jobs.

## Scope

- [ ] Verify X-Hub-Signature-256 over exact raw body with constant-time comparison.
- [ ] Enforce request body and timeout limits; require event and delivery headers.
- [ ] Ignore non-workflow_job events and non-queued actions.
- [ ] Enforce repository allowlist, required CtxRunner label, and custom-label allowlist.
- [ ] Call repository runner registration-token REST endpoint using a scoped API credential.
- [ ] Add an in-memory bounded concurrency guard for single-manager MVP.

## Acceptance criteria

- [ ] Bad signature, malformed body, missing delivery ID, unknown repo, and unknown labels are rejected.
- [ ] A queued allowlisted job requests a short-lived registration token and creates one runner.
- [ ] Duplicate delivery does not create a second runner.
- [ ] Registration token is never logged or passed via container environment.
- [ ] Webhook handler and GitHub API client tests pass.

## Dependencies

M0–M3

## Notes

Keep the corresponding architecture, security, and development documentation synchronized. Any change to a trust boundary requires a threat-model update and security tests.
