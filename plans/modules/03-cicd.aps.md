# CI/CD Pipeline

| ID | Owner | Status |
|----|-------|--------|
| CICD | @joshuaboys | Ready |

## Purpose

Every push and PR should be validated automatically. This module sets up GitHub Actions workflows for building, testing, linting (clippy + rustfmt), and eventually releasing binaries. Without CI, regressions slip through and contributors cannot trust that their changes are safe.

## In Scope

- GitHub Actions workflow for: `cargo build`, `cargo test`, `cargo clippy`, `cargo fmt --check`
- Matrix build for Linux and macOS
- Caching of cargo registry and build artifacts
- Release workflow triggered by git tags (build + upload binaries)

## Out of Scope

- Windows CI (not a primary target)
- Container/Docker builds
- Nix or Homebrew packaging (future)
- Code coverage reporting (nice-to-have, not blocking)

## Interfaces

**Depends on:**

- TEST module (tests must exist for CI to be meaningful)

**Exposes:**

- CI status badge for README
- Release artifacts (Linux + macOS binaries)

## Ready Checklist

- [x] Purpose and scope are clear
- [x] Dependencies identified (TEST module)
- [x] At least one task defined

## Work Items

### CICD-001: CI workflow for build, test, and lint

- **Intent:** Every push to main and every PR triggers automated build, test, clippy, and format checks
- **Expected Outcome:** `.github/workflows/ci.yml` exists; workflow runs `cargo build`, `cargo test`, `cargo clippy -- -D warnings`, `cargo fmt -- --check` on ubuntu-latest and macos-latest; cargo registry is cached
- **Validation:** `gh workflow list && gh run list --limit 1`
- **Files:** `.github/workflows/ci.yml`
- **Confidence:** high

### CICD-002: Release workflow for binary distribution

- **Intent:** Tagged releases automatically build and publish optimized binaries for Linux and macOS
- **Expected Outcome:** `.github/workflows/release.yml` exists; pushing a `v*` tag triggers cross-platform release builds; binaries are uploaded as GitHub Release assets with proper naming (e.g., `wezterm-switcher-linux-amd64`, `wezterm-switcher-darwin-amd64`)
- **Validation:** `gh workflow view release`
- **Files:** `.github/workflows/release.yml`
- **Confidence:** high
- **Dependencies:** CICD-001

### CICD-003: README CI badge and install instructions

- **Intent:** Users and contributors can see CI status at a glance and know how to install from releases
- **Expected Outcome:** README has a CI status badge at the top and an "Install from releases" section with curl/download instructions
- **Validation:** `grep -q 'badge' README.md && grep -q 'releases' README.md`
- **Files:** `README.md`
- **Confidence:** high
- **Dependencies:** CICD-001
