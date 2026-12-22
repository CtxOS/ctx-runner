# Security Requirements

Security is a release gate, not a later enhancement. Self-hosted runners execute repository-controlled code and must be considered potentially compromised after every job.

## Critical controls

### 1. Repository trust

- Start with private repositories under an explicit allowlist.
- Do not attach this runner pool to public repositories that accept arbitrary fork pull requests.
- Do not run fork-originated PR workflows on infrastructure that contains secrets, credentials, or internal network access.
- Separate trusted deployment workflows from untrusted CI workflows; use protected environments and separate runner groups/hosts.

### 2. Container isolation

- Use an ephemeral runner per job and destroy its container and workspace after completion.
- Do not run the runner container with `--privileged`.
- Run the runner container as UID/GID 10001 with all Linux capabilities dropped.
- Never mount `/var/run/docker.sock`, containerd sockets, host `/proc`, host `/sys`, SSH agents, cloud credentials, or arbitrary host paths into job containers.
- Drop Linux capabilities and enable `no-new-privileges`.
- Set CPU, memory, swap, and PID limits.
- Use a dedicated worker host or isolated VM boundary for sensitive workloads.
- Apply outbound network restrictions at the host/firewall level where possible. Container networking alone does not prevent access to private networks or metadata services.

### 3. Secrets and credentials

- Store `GITHUB_TOKEN` in a secret manager or protected deployment secret, never in Git.
- Prefer GitHub App installation tokens with least privilege and short lifetime.
- For repository registration-token creation, fine-grained tokens require repository Administration: write.
- Keep registration tokens out of image layers, Docker environment values, labels, and logs. The official `config.sh` interface requires a temporary `--token` process argument during bootstrap; the source file is unlinked before workflow code is accepted.
- Use a mode-0700 secret directory and mode-0600 one-token files; the runner entrypoint unlinks the source token before starting workflow code, and the manager removes the temporary directory after container exit.
- Ensure the log pipeline redacts token-like values and never captures process environment dumps.
- Rotate the webhook secret and manager API credential on a defined schedule and immediately after suspected disclosure.

### 4. Webhook security

- Serve the endpoint only behind HTTPS.
- Verify `X-Hub-Signature-256` over the exact raw request body before JSON parsing.
- Use constant-time signature comparison.
- Limit request body size and HTTP timeouts.
- Require a delivery ID and deduplicate deliveries durably before horizontal scaling.
- Allow only the `workflow_job` event and provision only `queued` actions.
- Validate repository names, labels, job IDs, and all values used to provision Docker containers.

### 5. Docker control plane

- Treat the manager's Docker socket mount as host-root-equivalent access.
- Do not expose Docker TCP unauthenticated or to untrusted networks.
- Isolate manager and runner worker hosts from production application hosts.
- In production, consider rootless Docker, a narrowly scoped socket proxy, or a remote provisioner service with authenticated API and strict policy enforcement.
- Restrict who can change the manager image, runtime config, or allowed repository list.

### 6. Supply chain

- Pin the official runner version and verify its published SHA-256 checksum.
- Pin base images by digest for release builds.
- Generate an SBOM, scan the manager and runner images, and sign published images.
- Pin GitHub Actions used in project workflows to full commit SHAs before treating CI as a release gate.
- Rebuild runner images regularly because automatic runner updates are disabled in the container entrypoint.

## Release-blocking security tests

- Invalid HMAC is rejected before enqueue.
- Oversized webhook body is rejected.
- Unknown event types and non-queued workflow_job actions do not create containers.
- Non-allowlisted repositories are not provisioned.
- Unknown or malformed labels are rejected.
- Registration tokens are not present in Docker environment configuration or logs; the token is supplied only to the official runner config command during bootstrap.
- Job containers have no host socket or host path mounts other than their unique temporary token directory; its token file is removed before the workflow starts.
- CPU, memory, swap, and PID limits are applied.
- Container and token file cleanup occurs on success, runner failure, and timeout.
- Duplicate webhook delivery does not produce a second runner.

## Production hardening not implemented yet

The starter does not yet provide a durable queue, multi-replica idempotency, a GitHub App token broker, network egress policy, orphan reconciliation, external log shipping, sandboxed/microVM execution, signed image enforcement, or a security audit. These are tracked in M4–M8 and must be completed or explicitly risk-accepted before production use.
