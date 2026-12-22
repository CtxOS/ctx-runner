# M1 — Build pinned and verified runner images

## Objective

Build the official GitHub Actions runner into reproducible Docker images with a pinned version and checksum.

## Scope

- [ ] Support linux/amd64 and linux/arm64 where upstream artifacts are available.
- [ ] Require RUNNER_VERSION and RUNNER_SHA256 at build time.
- [ ] Verify the downloaded archive with sha256sum before extraction.
- [ ] Install runner OS dependencies and create UID/GID 10001 runner account.
- [ ] Add base, Node.js, Python, and Go image profiles.

## Acceptance criteria

- [ ] A clean build succeeds with a verified official runner release checksum.
- [ ] A wrong checksum causes the image build to fail.
- [ ] Image contains the official runner config.sh and run.sh.
- [ ] Workflow execution user is non-root.
- [ ] Image provenance and update procedure are documented.

## Dependencies

M0

## Notes

Keep the corresponding architecture, security, and development documentation synchronized. Any change to a trust boundary requires a threat-model update and security tests.
