#!/usr/bin/env bash
set -Eeuo pipefail

: "${RUNNER_URL:?RUNNER_URL is required}"
: "${RUNNER_NAME:?RUNNER_NAME is required}"
: "${RUNNER_LABELS:?RUNNER_LABELS is required}"
RUNNER_TOKEN_FILE="${RUNNER_TOKEN_FILE:-/run/secrets/runner_token}"
RUNNER_WORKDIR="${RUNNER_WORKDIR:-_work}"

if [[ ! -s "$RUNNER_TOKEN_FILE" || ! -r "$RUNNER_TOKEN_FILE" ]]; then
  echo "Runner registration token file is missing, empty, or unreadable." >&2
  exit 1
fi

# Read and unlink the one-time token before starting runner configuration or
# any repository-controlled workflow code. The container runs as UID 10001.
token="$(cat "$RUNNER_TOKEN_FILE")"
rm -f "$RUNNER_TOKEN_FILE"

cd /home/runner/actions-runner
./config.sh \
  --unattended \
  --url "$RUNNER_URL" \
  --token "$token" \
  --name "$RUNNER_NAME" \
  --labels "$RUNNER_LABELS" \
  --ephemeral \
  --disableupdate \
  --work "$RUNNER_WORKDIR"
unset token
exec ./run.sh
