FROM ctxrunner:base
USER root
ARG GO_VERSION=1.27.5
ARG TARGETARCH
RUN set -eux; \
    case "$TARGETARCH" in amd64) goarch=amd64 ;; arm64) goarch=arm64 ;; *) exit 1 ;; esac; \
    curl --fail --location --retry 3 "https://go.dev/dl/go${GO_VERSION}.linux-${goarch}.tar.gz" -o /tmp/go.tgz; \
    rm -rf /usr/local/go; tar -C /usr/local -xzf /tmp/go.tgz; rm /tmp/go.tgz
ENV PATH="/usr/local/go/bin:${PATH}"
USER 10001:10001
