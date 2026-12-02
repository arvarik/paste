# Changelog

All notable user- and operator-facing changes to Paste are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and Paste uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Security

- Fixed reflected XSS in OpenGraph `og:image` metadata injection on `/paste/{id}` by validating IDs before cache lookup and escaping canonical paste IDs with `html.EscapeString(url.PathEscape(...))` (resolving all CodeQL `go/reflected-xss` alerts).
- Upgraded `dompurify` (`3.4.13` to `3.5.1`) and `marked` (`18.0.9` to `18.4.0`), and resolved transitive `undici`, `source-map-js`, and `postcss-selector-parser` advisories so `npm audit --audit-level=low` reports zero vulnerabilities.
- Upgraded the Go toolchain to `1.26.11` (`golang:1.26.11-alpine3.24`), resolving 13 standard-library security advisories reported by `govulncheck` and Grype.
- Upgraded the Dockerfile asset stage to Node 26 (`node:26-alpine`), added `apk upgrade --no-cache` to the Alpine runtime image, and switched container image scanning to Grype.
- Added fork-PR-safe CodeQL scanning (`actions`, `go`, `javascript-typescript`), OpenSSF Scorecard analysis, and workflow security linting (`zizmor` and `actionlint`), and pinned all GitHub Actions to commit SHAs with `persist-credentials: false`.

### Changed

- Upgraded Tailwind CSS (`3.4.19` to `4.3.5` with CSS-first configuration via `@tailwindcss/cli`) and `jsdom` (`30.0.1` to `31.0.1`).
- Standardized frontend builds on Node 26 (`engines.node >=26` and `.nvmrc`) and removed the duplicate `npm test` execution inside the Dockerfile asset stage.
- Replaced QEMU-emulated multi-arch Docker publishing with native `linux/amd64` and `linux/arm64` runner builds, multi-arch manifest verification, SLSA provenance attestations, and automated `v*.*.*` GitHub Release publishing gated on `origin/main` ancestry.
- Added Dependabot configuration for npm, Go modules, GitHub Actions, and Docker base images with weekly Monday runs, a 7-day cooldown, and grouped security updates.
- Added `SECURITY.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, and GitHub issue and pull request templates.

## [1.4.0] - 2026-08-18

### Added

- Private 256-bit `X-Edit-Secret` authorization for editing, deleting, and restoring items, plus scoped API tokens (`read`, `write`, `admin`) via `PASTE_ADMIN_TOKEN`, `PASTE_ADMIN_TOKEN_FILE`, and `/api/tokens`.
- Revision history, diff previews, conflict-checked restore (`expectedRevision`), tags, favorites, expiry (`PASTE_DEFAULT_EXPIRY`, `PASTE_MAX_EXPIRY`), and burn-after-read items.
- Portable item JSON export/import and the `pastectl` CLI (`backup`, `verify`, `import`, `restore`).
- Local esbuild and Tailwind CSS asset bundling (`static/build.mjs`) with generated third-party notices (`THIRD_PARTY_NOTICES.txt`), strict Markdown HTML sanitization (`static/js/sanitize.js`), CSP/security headers, rate limits, and bounded work pools.

### Changed

- Updated Go to `1.26.6`, migrated legacy short item storage safely on startup, switched Compose persistence to the `paste-data` named volume, and bound Compose to `127.0.0.1` by default.

## [1.3.1] - 2026-05-12

### Added

- `PUT /api/saved_diffs/{id}` for diff persistence and `/api/format` for code formatting.

### Fixed

- Aligned programming-language line-number gutters in both paste and diff workspaces, fixed diff column ordering, hardened OpenGraph tag escaping and title sanitization, and fixed time-bucketing boundaries.

## [1.3.0] - 2026-05-12

### Added

- Side-by-side and unified diff workspace (`/diff/<id>`, `/api/diff`, `/api/saved_diffs`, `/api/search_diffs`).
- Command palette (`Cmd/Ctrl+K`), in-place paste editing (`PUT /api/pastes/{id}`), server-generated OpenGraph preview images (`/api/pastes/{id}/preview.png`), and editor formatting (`Cmd/Ctrl+Shift+F`).

### Changed

- Reorganized backend into `cmd/server/` and `internal/{api,models,storage,util}` packages, extracted Go `html/template` components, and split inline scripts into frontend ES modules.

## [1.2.0] - 2026-04-16

### Changed

- Refined developer workflow, workspace layout polish, and repository configuration.

## [1.1.0] - 2026-03-10

### Added

- Optimized paste retrieval, search highlighting, and cached paste list previews.

### Security

- Removed wildcard globbing from file read and delete operations and hardened title sanitization.

## [1.0.0] - 2026-03-01

### Added

- Initial self-hosted Go pastebin with file-based storage, PrismJS syntax highlighting, Markdown rendering, in-memory full-text search, dark mode UI, REST API, and Docker Compose setup.

[unreleased]: https://github.com/arvarik/paste/compare/v1.4.0...HEAD
[1.4.0]: https://github.com/arvarik/paste/compare/v1.3.1...v1.4.0
[1.3.1]: https://github.com/arvarik/paste/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/arvarik/paste/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/arvarik/paste/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/arvarik/paste/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/arvarik/paste/releases/tag/v1.0.0
