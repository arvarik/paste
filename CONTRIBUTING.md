# Contributing to Paste

Paste is a self-hosted pastebin and diff workspace written in Go with locally bundled browser assets and file-backed storage. User, API, operations, and developer documentation lives in [`docs/`](docs/README.md); see the [Developer guide](docs/development.md) for deeper architecture and design rules.

## Prerequisites

- **Go** `1.26.11` (matching `go.mod`)
- **Node.js** `26` or newer (`.nvmrc` pins `26`) and **npm**
- **Docker** with the Compose plugin (for container builds and linting)

## Local setup

```bash
git clone https://github.com/arvarik/paste.git
cd paste
npm ci
npm run build
DATA_DIR=/tmp/paste-dev go run ./cmd/server
```

Paste listens on `http://localhost:8083` by default. Using a temporary `DATA_DIR` keeps manual test items separate from your own data.

## Repository layout

| Path                | Contents                                                      |
| ------------------- | ------------------------------------------------------------- |
| `cmd/server/`       | HTTP server entry point and template rendering                |
| `cmd/pastectl/`     | Offline backup, verify, import, and restore CLI               |
| `internal/api/`     | HTTP handlers, rate limits, work pools, previews, API tokens  |
| `internal/auth/`    | Scoped API token storage and verification                     |
| `internal/config/`  | Environment variable parsing and startup validation           |
| `internal/models/`  | Shared Go request, response, and metadata types               |
| `internal/storage/` | Atomic file writes, revisions, caches, quotas, and backups    |
| `internal/util/`    | Shared Go helpers and formatting utilities                    |
| `static/`           | Frontend CSS/JS sources, esbuild/Tailwind pipeline, JS tests  |
| `templates/`        | Go `html/template` page and component markup                  |
| `docs/`             | User, configuration, API, operations, security, and dev docs  |

## Development workflow

1. Branch from `main` and open pull requests against `main`.
2. Keep each pull request focused on a single fix or feature.
3. Add or update tests alongside every code change. Bug fixes should include a test that fails before the fix.
4. Update affected documentation in `docs/` or `README.md`, and add a short entry under `[Unreleased]` in [`CHANGELOG.md`](CHANGELOG.md) when user- or operator-facing behavior changes.
5. Run all required local checks before requesting review:

```bash
npm run check
npm audit --audit-level=low
go mod tidy -diff
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.7.0 ./...
go test -count=1 -race -shuffle=on ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.7.0 ./...
```

When touching `Dockerfile`, `compose.yaml`, or workflows, also verify container builds:

```bash
docker compose config --quiet
docker build --check .
docker build --tag paste:test .
```

## Coding standards

- **Atomic storage writes:** Commit content before updating metadata selectors, keep pre-commit and post-commit error handling separate, and never delete committed content on post-commit failures. Add failure-injection tests for multi-file transactions.
- **Strict request handling:** Use the shared JSON decoder (size limits, single JSON object, reject unknown fields) and shared error mapping helpers. Never expose secret hashes or internal storage paths in public responses.
- **Frontend security and accessibility:** Preserve the Markdown HTML tag/attribute allowlist in `static/js/sanitize.js`, serve only locally bundled assets (`static/dist/`), and check desktop (`1440x1000`), tablet (`768x1024`), and mobile (`390x844`, `320x568`) layouts in both light and dark themes.

## Continuous integration and releases

`.github/workflows/publish.yml` runs on pull requests into `main`, pushes to `main`, and `v*.*.*` tags:

- `test`: builds and tests frontend assets (`npm run check`, `npm audit --audit-level=low`), runs `go mod tidy -diff`, `go vet`, Staticcheck, race-enabled Go tests with coverage, `govulncheck`, container smoke tests, and a Grype vulnerability scan.
- `workflow-lint`: audits GitHub Actions workflows with `zizmor` and `actionlint`.
- `build-image`, `merge-image`, and `scan-image`: on pushes to `main` and `v*.*.*` tags, build native `linux/amd64` and `linux/arm64` images, assemble a signed multi-arch manifest with SLSA provenance attestation, and upload a Grype SARIF scan.
- `release`: on `v*.*.*` tags reachable from `origin/main`, creates a signed source archive, SLSA attestation, and GitHub Release titled `vX.Y.Z`.

`.github/workflows/codeql.yml` runs CodeQL across `actions`, `go`, and `javascript-typescript`, and `.github/workflows/scorecard.yml` publishes OpenSSF Scorecard checks. Dependabot (`.github/dependabot.yml`) opens weekly updates for npm, Go modules, GitHub Actions, and Docker base images after a 7-day release cooldown.

### Cutting a release (maintainers)

1. Move `[Unreleased]` notes in [`CHANGELOG.md`](CHANGELOG.md) into a dated `## [X.Y.Z]` section.
2. Merge release changes to `main`.
3. Tag and push `main`: `git tag -a vX.Y.Z -m "vX.Y.Z" && git push origin vX.Y.Z`.

## Reporting issues

- Bugs and feature requests: open an [issue](https://github.com/arvarik/paste/issues/new/choose).
- Security vulnerabilities: follow [`SECURITY.md`](SECURITY.md) and report privately instead of opening a public issue.

## License

Paste is licensed under the [MIT License](LICENSE). Contributions are accepted under the same license.
