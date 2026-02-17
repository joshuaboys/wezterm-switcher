# Kill/Close and Create Actions

| ID | Owner | Status |
|----|-------|--------|
| ACT | @joshuaboys | Ready |

## Purpose

Users currently can only switch between and rename items. A daily-driver terminal switcher needs the ability to kill/close unwanted sessions and create new ones without leaving the TUI. This module adds destructive (kill/close) and constructive (create new) actions with appropriate safety guards.

## In Scope

- Kill tmux sessions and windows
- Close WezTerm tabs
- Create new tmux sessions (with optional name)
- Create new WezTerm tabs
- Confirmation dialog for destructive actions
- Refresh after action completes

## Out of Scope

- Undo/redo of destructive actions
- Bulk kill/close (multi-select)
- Creating tmux windows within a specific session (start with sessions only)
- Detaching from tmux sessions

## Interfaces

**Depends on:**

- UX module (scrollable lists, input popups must work correctly)

**Exposes:**

- Confirmation dialog widget reusable for other dangerous actions
- Backend kill/create functions in tmux.rs and wezterm.rs

## Ready Checklist

- [x] Purpose and scope are clear
- [x] Dependencies identified (UX)
- [x] At least one task defined

## Work Items

### ACT-001: Kill tmux sessions and windows

- **Intent:** Users can kill a selected tmux session or window from within the TUI
- **Expected Outcome:** A keybinding (e.g., `d` or `x`) on a tmux item triggers a `[y/N]` confirmation dialog; on confirm, the session/window is killed via `tmux kill-session`/`tmux kill-window`; the list refreshes automatically; killing the current attached session is handled gracefully
- **Validation:** `cargo build && cargo test -- kill_tmux`
- **Files:** `src/tmux.rs` (kill functions), `src/app.rs` (action + confirmation state), `src/main.rs` (keybinding), `src/ui.rs` (confirmation dialog)
- **Confidence:** high

### ACT-002: Close WezTerm tabs

- **Intent:** Users can close a selected WezTerm tab from within the TUI
- **Expected Outcome:** Same keybinding as ACT-001 triggers `[y/N]` confirmation dialog for WezTerm tabs; on confirm, the tab is closed via `wezterm cli kill-pane` (kills all panes in the tab); the list refreshes; closing the last tab is prevented or warned
- **Validation:** `cargo build && cargo test -- close_wezterm`
- **Files:** `src/wezterm.rs` (close function), `src/app.rs`, `src/main.rs`
- **Confidence:** high
- **Dependencies:** ACT-001 (shares confirmation dialog)

### ACT-003: Create new tmux sessions

- **Intent:** Users can create a new tmux session from within the TUI
- **Expected Outcome:** A keybinding (e.g., `n`) opens a name input popup; on confirm, a new tmux session is created via `tmux new-session -d -s <name>`; the list refreshes and selects the new session; empty name uses tmux default naming
- **Validation:** `cargo build && cargo test -- create_tmux`
- **Files:** `src/tmux.rs` (create function), `src/app.rs` (create flow), `src/main.rs` (keybinding)
- **Confidence:** high

### ACT-004: Create new WezTerm tabs

- **Intent:** Users can create a new WezTerm tab from within the TUI
- **Expected Outcome:** Same keybinding as ACT-003 creates a new WezTerm tab via `wezterm cli spawn`; the list refreshes and selects the new tab
- **Validation:** `cargo build && cargo test -- create_wezterm`
- **Files:** `src/wezterm.rs` (spawn function), `src/app.rs`, `src/main.rs`
- **Confidence:** high
- **Dependencies:** ACT-003 (shares create flow/keybinding)
