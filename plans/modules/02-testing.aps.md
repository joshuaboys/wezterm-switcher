# Test Foundation

| ID | Owner | Status |
|----|-------|--------|
| TEST | @joshuaboys | Ready |

## Purpose

The project has zero tests. Every future change risks silent regressions. This module establishes a test foundation covering app logic (state machine, filtering, navigation), backend command mocking, and UI rendering verification. The goal is not 100% coverage but a safety net that catches the most common breakage patterns.

## In Scope

- Unit tests for `App` state transitions (mode changes, panel switching, navigation)
- Unit tests for filtering logic (substring match, empty results, edge cases)
- Unit tests for `shorten_path` and other pure functions
- Mock/stub strategy for `wezterm` and `tmux` command execution
- Render tests using ratatui's `TestBackend` for key UI states

## Out of Scope

- End-to-end tests requiring live wezterm/tmux processes
- Benchmark/performance tests
- Snapshot testing (consider in future)

## Interfaces

**Depends on:**

- None (tests the existing code)

**Exposes:**

- Test helpers and mock utilities reusable by all future modules

## Ready Checklist

- [x] Purpose and scope are clear
- [x] Dependencies identified (none)
- [x] At least one task defined

## Work Items

### TEST-001: Unit tests for App state machine

- **Intent:** Core app logic (mode transitions, panel switching, selection movement, filter application) is covered by deterministic unit tests
- **Expected Outcome:** Tests verify: Normal/Rename/Filter mode transitions, move_up/move_down bounds, toggle_panel with single/dual backends, selected_item returns None when filter excludes selection, start_rename pre-fills buffer
- **Validation:** `cargo test -- app_state`
- **Files:** `src/app.rs` (add `#[cfg(test)] mod tests`)
- **Confidence:** high

### TEST-002: Unit tests for backend command parsing

- **Intent:** Parsing logic for tmux and wezterm command output is tested independently of actual CLI execution
- **Expected Outcome:** Tests cover: tmux session/window line parsing with valid/malformed/empty input, wezterm JSON deserialization with missing optional fields, `shorten_path` with file:// URIs / home dir / edge cases
- **Validation:** `cargo test -- backend_parse`
- **Files:** `src/tmux.rs`, `src/wezterm.rs`, `src/app.rs`
- **Confidence:** high
- **Non-scope:** Mocking actual `Command::new` execution (deferred to TEST-003)

### TEST-003: Testable backend abstraction

- **Intent:** Backend commands (wezterm, tmux) can be swapped with mock implementations for integration testing
- **Expected Outcome:** A trait-based or injection-based approach allows tests to supply fake command outputs; App can be constructed with mock backends; at least one integration test exercises the full refresh-filter-switch flow without real CLI calls
- **Validation:** `cargo test -- mock_backend`
- **Files:** `src/app.rs`, `src/tmux.rs`, `src/wezterm.rs`
- **Confidence:** medium
- **Risks:** Refactoring backend calls to be mockable may require interface changes; keep the diff minimal
- **Dependencies:** TEST-001, TEST-002
