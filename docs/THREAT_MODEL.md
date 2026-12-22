# Threat Model

## Assets

- GitHub API credential and short-lived runner registration tokens.
- Repository and organization secrets available to workflows.
- Manager host, Docker daemon, container images, and secret directory.
- Internal network resources reachable from the worker host.
- Workflow artifacts, logs, source checkouts, and build caches.

## Trust boundaries

1. GitHub webhook to public HTTPS endpoint.
2. Manager process to GitHub REST API.
3. Manager process to privileged Docker daemon.
4. Docker host to untrusted workflow code running inside a job container.
5. Runner container to external networks and artifact/log destinations.

## Threats and controls

| Threat | Impact | Current control | Residual risk / next action |
|---|---|---|---|
| Ctx webhook | Unauthorized runner creation | HMAC-SHA256 validation | Rotate secret; add replay/audit monitoring |
| Replayed webhook | Duplicate containers | Delivery-ID cache | Replace in-memory store with durable idempotency |
| Malicious repository/job labels | Container or image abuse | Allowlist + label validation | Add per-repository profile policy |
| Leaked GitHub API token | Runner administration | Manager-only secret | GitHub App token broker and secret manager |
| Leaked runner registration token | Unauthorized runner registration | Short-lived one-hour token, unique temporary directory mount, unlinked before workflow steps | Keep token file lifetime minimal; audit runner registrations |
| Malicious workflow code | Host compromise / data theft | Ephemeral container, no socket, dropped caps, limits | Containers share host kernel; use disposable VM/microVM for untrusted code |
| Docker socket compromise | Host root-equivalent access | Socket only in manager | Dedicated host; rootless engine or isolated provisioner |
| Container escape | Host compromise | Linux namespaces and capability drop | Patch kernel/runtime; consider stronger sandbox runtime |
| Network exfiltration | Secret/data leakage | No egress filter by default | Egress allowlisting, DNS controls, metadata blocking |
| Orphaned runner after manager crash | Capacity leak / stale registration | None yet | Startup reconciliation and external watchdog |
| Log loss after cleanup | Incident-response blind spot | Docker logging driver | Remote log shipper with retention and redaction |

## Abuse cases to test

- A repository attempts to request an unknown runner label or image.
- A fork PR changes workflow YAML to exfiltrate a test secret.
- A workflow attempts to access the Docker daemon socket or host filesystem.
- A workflow attempts high CPU, memory, process, disk, or network consumption.
- A webhook is replayed, delayed, reordered, malformed, or sent with invalid HMAC.
- The manager crashes between token creation, container creation, job completion, and cleanup.

## Security posture statement

CtxRunner's Docker isolation is a useful baseline for trusted repositories but is not a guarantee of hostile multi-tenant isolation. A hardened deployment must decide whether its workloads are trusted, semi-trusted, or untrusted and select the corresponding host/VM/sandbox boundary.
