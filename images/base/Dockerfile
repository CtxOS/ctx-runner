# syntax=docker/dockerfile:1.7
FROM ubuntu:26.04

ARG DEBIAN_FRONTEND=noninteractive
ARG RUNNER_VERSION
ARG RUNNER_SHA256
ARG TARGETARCH

RUN test -n "$RUNNER_VERSION" && test "$RUNNER_VERSION" != "SET_ME" \
    && test -n "$RUNNER_SHA256" && test "$RUNNER_SHA256" != "SET_ME"

RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates curl git jq bash tar gzip zip unzip zstd \
      libicu74 libssl3 libkrb5-3 liblttng-ust1 libstdc++6 python3 \
    && rm -rf /var/lib/apt/lists/*

RUN groupadd --gid 10001 runner \
    && useradd --uid 10001 --gid 10001 --create-home --shell /bin/bash runner \
    && mkdir -p /home/runner/actions-runner /run/secrets \
    && chown -R runner:runner /home/runner

RUN set -eux; \
    case "$TARGETARCH" in \
      amd64) runner_arch="x64" ;; \
      arm64) runner_arch="arm64" ;; \
      *) echo "Unsupported TARGETARCH: $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    archive="actions-runner-linux-${runner_arch}-${RUNNER_VERSION}.tar.gz"; \
    curl --fail --location --retry 3 \
      "https://github.com/actions/runner/releases/download/v${RUNNER_VERSION}/${archive}" \
      --output "/tmp/${archive}"; \
    echo "${RUNNER_SHA256}  /tmp/${archive}" | sha256sum --check --strict -; \
    tar -xzf "/tmp/${archive}" -C /home/runner/actions-runner; \
    rm -f "/tmp/${archive}"; \
    chown -R runner:runner /home/runner/actions-runner; \
    cd /home/runner/actions-runner; \
    ./bin/installdependencies.sh

COPY runner/entrypoint.sh /usr/local/bin/ctxrunner-entrypoint
RUN chmod 0755 /usr/local/bin/ctxrunner-entrypoint

ENV RUNNER_WORKDIR=_work
WORKDIR /home/runner/actions-runner
# The runner and all workflow steps run as non-root UID/GID 10001.
USER 10001:10001
ENTRYPOINT ["/usr/local/bin/ctxrunner-entrypoint"]
