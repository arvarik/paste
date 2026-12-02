# Security policy

Paste handles shared notes, source code, saved diffs, item edit secrets, and API tokens. Security reports get priority review.

For deployment hardening, secret storage details, and proxy configuration, see the [Security guide](docs/security.md).

## Supported versions

Security fixes ship on the latest release and `main`. Upgrade to the latest release before reporting an issue and note whether it still reproduces there.

| Version        | Gets security fixes |
| -------------- | ------------------- |
| Latest release | Yes                 |
| Older releases | No                  |

## Report a vulnerability

Do not disclose security vulnerabilities in public issues, pull requests, or commit comments. Report them privately in one of two ways:

- Use **Report a vulnerability** on the [Security tab](https://github.com/arvarik/paste/security/advisories/new) so GitHub keeps the report private.
- Email the maintainer at [arvind.arikatla@gmail.com](mailto:arvind.arikatla@gmail.com) with `"Paste security"` in the subject line.

Include enough detail to reproduce and assess the issue:

1. The Paste release tag or commit hash, and how you run it (GHCR Docker image, Docker Compose, or native Go binary).
2. Relevant configuration settings, especially `PASTE_REQUIRE_TOKEN_FOR_CREATE`, `PASTE_TRUSTED_PROXIES`, and whether Paste sits behind a reverse proxy.
3. Step-by-step reproduction instructions and what an attacker can read or modify.

The maintainer acknowledges every report, coordinates a fix and disclosure timeline, and credits you in the advisory unless you prefer to stay anonymous.

Non-sensitive hardening suggestions can be submitted as a [GitHub issue](https://github.com/arvarik/paste/issues/new/choose).

## Scope

In scope:

- The HTTP server (`cmd/server/`) and REST API (`internal/api/`, `internal/auth/`, `internal/storage/`).
- The `pastectl` backup and restore CLI (`cmd/pastectl/`).
- Frontend JavaScript, templates, and Markdown sanitization (`static/`, `templates/`).
- The published container image (`Dockerfile`, `compose.yaml`).

Out of scope:

- Deployments exposed directly to untrusted networks over plain HTTP without an HTTPS reverse proxy.
- Publicly exposed instances with `PASTE_REQUIRE_TOKEN_FOR_CREATE=false` where anonymous item creation is intentionally enabled, or with overly broad `PASTE_TRUSTED_PROXIES` ranges.
- Automated scanner reports without concrete reproduction steps showing impact.

## Verify container images and release archives

CI signs build provenance attestations for published container images and release source tarballs. Verify them with the GitHub CLI:

```bash
gh attestation verify oci://ghcr.io/arvarik/paste:latest --owner arvarik
gh attestation verify paste-vX.Y.Z.tar.gz --owner arvarik
```
