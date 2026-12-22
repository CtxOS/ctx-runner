# CtxRunner

**Your Infrastructure. Your Runners. Your CI.**

CtxRunner is a Docker-first starter for operating ephemeral, self-hosted GitHub Actions runners on infrastructure you control. It is designed around one job per fresh runner container, with a small Go manager receiving `workflow_job` webhooks, requesting a short-lived runner registration token, creating a container, and removing it after the runner exits.

> **Status: scaffold / early MVP.** The repository includes the webhook-to-container provisioning implementation path for repository-scoped runners, a Go manager skeleton, tests, Docker images, and deployment examples. It is not a hardened multi-tenant CI service. Review `docs/SECURITY.md` and `docs/ARCHITECTURE.md` before exposing it to GitHub or running untrusted workflows.

## Design principles

- **Ephemeral by default:** register with `--ephemeral`; GitHub assigns one job and deregisters the runner after it completes.
- **One job, one container:** every accepted `workflow_job` queued event creates a new container.
- **No host Docker socket in job containers:** only the trusted manager accesses the Docker daemon.
- **Short-lived credentials:** the manager requests a repository runner registration token and stores it in a unique temporary token directory mounted only into that runner; it is not baked into the image or placed in the runner container environment.
- **Explicit trust boundary:** a container is not equivalent to a disposable VM. Do not run untrusted fork pull requests on a runner host that has secrets or access to sensitive internal networks.
- **Small MVP, extensible interfaces:** Docker, GitHub token provisioning, and webhook handling are separated behind Go interfaces.

## Repository layout

```text
ctxrunner/
├── AGENTS.md
├── README.md
├── Dockerfile.manager
├── docker-compose.yml
├── go.mod
├── cmd/ctxrunner/main.go
├── internal/
│   ├── config/             # environment configuration
│   ├── domain/             # GitHub workflow_job event types
│   ├── github/             # registration-token API client
│   ├── runner/              # provisioner interfaces and lifecycle
│   ├── runtime/dockercli/   # Docker CLI runtime adapter
│   └── webhook/             # signature validation and webhook handler
├── runner/                 # runner container entrypoint
├── images/                 # base and toolchain Dockerfiles
├── examples/               # sample repository workflows
├── docs/                   # architecture, security, development, roadmap
├── monitoring/             # Prometheus starter configuration
└── .github/                # project CI and contribution templates
```

## Quick start (single-repository development setup)

### 1. Prerequisites

- Docker Engine and Docker Compose v2 on a dedicated Linux host.
- Go 1.27+ for local development.
- A private GitHub repository for the first integration test.
- A GitHub token with repository **Administration: write** permission for the target repository. A fine-grained PAT or GitHub App installation token is preferred. The token is used only by the manager to mint short-lived runner registration tokens.
- The GitHub repository must be configured to send the `workflow_job` webhook event to the manager's public HTTPS endpoint.

For production, use a GitHub App installation token provider rather than a long-lived personal access token. The current scaffold accepts a pre-generated GitHub API token through `GITHUB_TOKEN`; token rotation and App JWT/installation-token minting are follow-up work.

### 2. Pin the runner release

The runner image build requires an explicit upstream runner version and SHA-256 checksum. This avoids silently tracking a moving `latest` release.

```bash
cp .env.example .env
```

Edit `.env` and set:

```dotenv
RUNNER_VERSION=<approved-runner-version>
RUNNER_SHA256=<sha256-from-the-matching-official-runner-release>
GITHUB_TOKEN=<short-lived-or-rotated-api-token>
WEBHOOK_SECRET=<random-webhook-secret>
ALLOWED_REPOSITORIES=OWNER/REPOSITORY
HOST_SECRET_DIR=/absolute/path/to/ctxrunner/var/secrets
DOCKER_GID=<numeric-group-id-of-host-docker-socket>
```

Obtain the release and checksum from the official [actions/runner releases](https://github.com/actions/runner/releases). Verify the checksum against the official release metadata before building.

### 3. Build and start

```bash
mkdir -p ./var/secrets
chmod 0700 ./var ./var/secrets
sudo chown -R 10001:10001 ./var/secrets
# Set HOST_SECRET_DIR in .env to the absolute path: "$(pwd)/var/secrets".
# Set DOCKER_GID to the group ID that owns /var/run/docker.sock (e.g. getent group docker | cut -d: -f3).
docker compose build runner-base manager
docker compose up -d manager
```

The Compose file mounts the Docker socket into the manager because the manager provisions sibling containers. This grants the manager effective control of the host Docker daemon and is a major trust boundary. Keep the manager on a dedicated host; do not expose its Docker socket or API over TCP. `HOST_SECRET_DIR` must be an absolute path mounted at the exact same path inside the manager and on the Docker daemon host, because Docker resolves bind-mount source paths on the daemon host. `DOCKER_GID` must match the host Docker socket group so the non-root manager can access it.

### 4. Configure GitHub

Create a repository webhook:

- **Payload URL:** `https://YOUR_PUBLIC_HOST/webhooks/github`
- **Content type:** `application/json`
- **Secret:** the same value as `WEBHOOK_SECRET`
- **Events:** select **Workflow jobs** (`workflow_job`)

The webhook must be delivered over HTTPS in production. The included manager listens on port 8080; put it behind a TLS-terminating reverse proxy or load balancer.

### 5. Add a workflow

Use the `ctxrunner` custom label in the target repository workflow:

```yaml
name: CI
on: [push, pull_request]

permissions:
  contents: read

jobs:
  test:
    runs-on: [self-hosted, linux, x64, ctxrunner]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: 22
      - run: npm ci
      - run: npm test --if-present
      - run: npm run build --if-present
```

The initial manager uses one configured runner image for all accepted jobs. Build and configure the image that matches the tools your workflows need. The `images/node`, `images/python`, and `images/go` Dockerfiles are starting points for toolchain-specific images; per-label image routing is a roadmap item, not implemented yet.

## Environment variables

| Variable | Required | Default | Purpose |
|---|---:|---|---|
| `WEBHOOK_SECRET` | yes | — | GitHub webhook HMAC secret |
| `GITHUB_TOKEN` | yes | — | API credential used to mint runner registration tokens |
| `ALLOWED_REPOSITORIES` | yes | — | Comma-separated `owner/repo` allowlist |
| `RUNNER_IMAGE` | yes | — | Image used for newly provisioned job runners |
| `RUNNER_LABEL` | no | `ctxrunner` | Required custom label to opt into this pool |
| `PORT` | no | `8080` | HTTP listen port |
| `GITHUB_API_URL` | no | `https://api.github.com` | GitHub API base URL (for GHES/API proxy support) |
| `SECRET_DIR` | no | `/var/lib/ctxrunner/secrets` | Host-shared directory for temporary registration-token files |
| `DOCKER_BINARY` | no | `docker` | Docker CLI executable |
| `RUNNER_CPUS` | no | `2` | Per-container CPU limit |
| `RUNNER_MEMORY` | no | `4g` | Per-container memory limit |
| `RUNNER_PIDS_LIMIT` | no | `512` | Per-container process limit |
| `MAX_CONCURRENT_RUNNERS` | no | `4` | In-process concurrent provisioning limit |
| `RUNNER_WORKDIR` | no | `_work` | Runner work directory inside the container |
| `LOG_LEVEL` | no | `info` | `debug`, `info`, `warn`, or `error` |

## Local development

```bash
go test ./...
go vet ./...
go run ./cmd/ctxrunner
```

The manager refuses to start if its required secrets, repository allowlist, runner image, or secret directory are missing. For handler-level tests, no Docker daemon or GitHub credentials are needed. Docker image build and end-to-end runner execution were not verified in this environment because Docker Engine/CLI is unavailable.

## Important limitations

- The first release uses repository-scoped registration tokens and a single configured runner image.
- The in-memory webhook delivery deduper and in-process semaphore do not survive restarts and do not coordinate multiple manager replicas. Use Redis/PostgreSQL-backed queueing and idempotency before horizontal scaling.
- The sample Compose deployment uses the host Docker socket and is for trusted, single-host deployments only.
- The manager currently supports Docker CLI on a local Docker daemon; remote Docker contexts and Windows/macOS hosts are not a supported target for the secret bind-mount approach.
- Container isolation alone is insufficient for hostile multi-tenant workloads. Use one-job disposable VMs or a hardened microVM/sandbox runtime for untrusted code.
- Logs currently rely on the Docker logging driver. Configure retention and remote log forwarding before production; ephemeral container removal otherwise removes local log access.

## Documentation

- [Architecture](docs/ARCHITECTURE.md)
- [Security requirements](docs/SECURITY.md)
- [Threat model](docs/THREAT_MODEL.md)
- [Development guide](docs/DEVELOPMENT.md)
- [M0–M8 roadmap and issue breakdown](docs/roadmap.md)

## Upstream references

- [GitHub self-hosted runners reference](https://docs.github.com/en/actions/reference/runners/self-hosted-runners)
- [GitHub REST API: self-hosted runners](https://docs.github.com/en/rest/actions/self-hosted-runners)
- [GitHub Actions secure use reference](https://docs.github.com/en/actions/reference/security/secure-use)
- [actions/runner source and releases](https://github.com/actions/runner)

## License

MIT. See [LICENSE](LICENSE).
