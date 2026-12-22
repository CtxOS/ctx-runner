# CtxRunner Architecture

## 1. Goals and non-goals

### Goals

- Provision repository-scoped GitHub Actions runners from `workflow_job` queued webhooks.
- Use the official Actions runner binary in a pinned Docker image.
- Run each accepted job on an ephemeral runner (`--ephemeral`).
- Enforce repository and custom-label allowlists before provisioning.
- Keep GitHub API credentials in the manager and runner registration tokens out of image layers and container environment variables.
- Bound runner CPU, memory, process count, and manager concurrency.
- Keep boundaries replaceable for future queues, runtimes, and token providers.

### Non-goals for the first MVP

- Multi-tenant SaaS control plane, billing, user management, or organization-wide scheduling.
- Kubernetes controller replacement or support for ARC scale-set APIs.
- Guaranteed hostile-code isolation using containers alone.
- Cross-host scheduling, persistent queues, automatic image routing, or distributed locking.
- Windows and macOS runner hosts.

## 2. Logical topology

```text
GitHub Actions
    |
    | workflow_job webhook (queued)
    v
HTTPS reverse proxy
    |
    v
CtxRunner Manager (Go)
    |-- HMAC verifier + delivery deduper
    |-- repository / label policy
    |-- GitHub registration-token client
    |-- bounded in-process provisioner
    |
    | Docker Engine API via local CLI/socket
    v
Ephemeral runner container
    |-- official actions/runner
    |-- one assigned workflow job
    |-- no Docker socket mount
    |-- CPU / RAM / PID limits
    v
Container exits -> manager waits -> removes container + token file
```

The Compose example intentionally mounts `/var/run/docker.sock` only into the manager. Docker daemon access is effectively host-root access, so the manager must be treated as a privileged control-plane service and run on a dedicated worker host. Job containers never receive the socket.

## 3. Webhook contract

1. GitHub sends a `workflow_job` event.
2. The handler limits the body to 1 MiB and verifies `X-Hub-Signature-256` against the raw bytes using HMAC-SHA256 and constant-time comparison.
3. The handler requires `X-GitHub-Delivery` and deduplicates delivery IDs.
4. Only `action == queued` is provisioned; other actions are acknowledged and ignored.
5. The provisioner validates the repository allowlist, positive job ID, required CtxRunner label, and all requested custom labels.
6. Capacity saturation returns HTTP 503 so GitHub can retry delivery. The in-memory deduper marks a delivery only after successful acceptance.

The current delivery store is in-memory with a 24-hour TTL. It is suitable only for one process and will lose state on restart. M4/M5 should replace it with durable storage plus an idempotency key.

## 4. Token flow

- The manager authenticates to GitHub using `GITHUB_TOKEN`.
- It calls `POST /repos/{owner}/{repo}/actions/runners/registration-token` for the allowlisted repository.
- GitHub returns a one-hour registration token.
- The Docker adapter writes that token to a unique mode-0600 file in `SECRET_DIR`.
- The unique token directory is bind-mounted at `/run/secrets` in the runner container. The token is not passed in `docker inspect` environment values. During bootstrap, the official `config.sh --token` process receives the short-lived token as an argument; the entrypoint unlinks the mounted source file before the runner accepts workflow code.
- The runner starts as UID/GID 10001, reads the token, unlinks the source file, then configures the runner before any repository-controlled code executes.
- The runner config uses `--ephemeral --disableupdate`; after the job, the manager removes the container and temporary host directory.

The API token must be able to create repository runner registration tokens. Fine-grained PATs and GitHub App installation tokens require repository Administration: write permission. A personal access token should be treated as a transitional development option; production should use a GitHub App installation token provider with short-lived access tokens.

## 5. Runner container contract

Inputs:

- `RUNNER_URL`: repository URL.
- `RUNNER_NAME`: unique runner name.
- `RUNNER_LABELS`: validated custom labels requested by the workflow.
- `RUNNER_TOKEN_FILE`: token file inside a unique, writable, per-runner secret-directory mount.
- `RUNNER_WORKDIR`: workspace path relative to the runner installation.

Runtime constraints in the Docker adapter:

- unique container name and `io.ctxrunner.*` labels;
- CPU, memory, memory-swap, and PID limits;
- `--user 10001:10001` and `--cap-drop ALL`;
- `no-new-privileges:true`;
- private container filesystem by default (no host source mounts besides the unique temporary token directory);
- `/tmp` mounted as tmpfs;
- no privileged mode, host network, or host Docker socket.

The filesystem is not mounted read-only because arbitrary build tools need a writable workspace. A stronger isolation profile should use read-only rootfs with explicit writable tmpfs mounts where practical, plus disposable VMs or microVMs for untrusted workloads.

## 6. Go package boundaries

| Package | Responsibility | Boundary |
|---|---|---|
| `internal/domain` | Webhook data structures | Data only |
| `internal/webhook` | HMAC, request limits, delivery IDs | `runner.Enqueuer` |
| `internal/github` | GitHub registration token API | `runner.TokenProvider` |
| `internal/runner` | Policy, scheduling admission, lifecycle | `ContainerRuntime`, `Handle` |
| `internal/runtime/dockercli` | Local Docker CLI adapter | `runner.ContainerRuntime` |
| `internal/config` | Environment parsing and validation | Process environment |

## 7. Failure handling

- GitHub API failure: do not start a container; log a redacted contextual error.
- Docker create/start failure: remove the temporary registration-token file.
- Runner exit: collect exit code, remove container, remove token file.
- Wait timeout: log and attempt forced removal during cleanup (the current implementation uses a 24-hour wait context; production should expose this as config and add a watchdog).
- Duplicate delivery: return 202 without provisioning again.
- Disallowed repository or label: return 503 in this starter so the webhook delivery remains retryable; a production policy may instead acknowledge and send a policy event to an audit stream to avoid endless retries.
- Manager crash: the in-memory implementation cannot reconcile orphan containers. Add startup reconciliation by `io.ctxrunner.managed=true` and durable job state before production.

## 8. Scaling path

M0–M4: single manager, one Docker host, one configured image, in-memory concurrency controls.

M5–M6: durable queue and idempotency (Redis or PostgreSQL), worker leases, image/label profiles, reconciliation, multi-host scheduler, and configurable scale limits.

M7–M8: remote log export, metrics, alerting, SBOM/signing, runner update cadence, backup/recovery, security assessment, and operational runbooks.

For Kubernetes-based deployments, evaluate GitHub Actions Runner Controller (ARC) rather than creating a parallel custom Kubernetes scheduler. For non-Kubernetes autoscaling, evaluate the official Runner Scale Set Client before implementing GitHub scale-set protocol details yourself.
