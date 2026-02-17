# wezterm-switcher: Post-MVP Roadmap

| Field | Value |
|-------|-------|
| Status | Active |
| Owner | @joshuaboys |
| Created | 2026-02-17 |

## Problem

wezterm-switcher v0.1 shipped its initial PR with core switching, rename, and filter capabilities. However, the review surfaced correctness issues (unicode cursor, empty filter UX) that received quick patches but deserve proper solutions. Beyond those, the tool lacks features users expect from a daily-driver TUI: fuzzy matching, scrollable lists, kill/create actions, configuration, tests, and CI. Without a structured plan, these improvements will be ad-hoc and conflict-prone.

## Success Criteria

- [ ] Unicode text input works correctly in all popups (rename, filter)
- [ ] Filter mode gives clear visual feedback when no items match
- [ ] Users can fuzzy-find items instead of exact substring matching
- [ ] Lists scroll when items exceed terminal height
- [ ] Users can kill tmux sessions/windows and close WezTerm tabs
- [ ] Users can create new tmux sessions and WezTerm tabs
- [ ] The project has unit and integration test coverage for core logic
- [ ] CI runs build, test, lint, and clippy on every push/PR
- [ ] All features are documented in README

## Constraints

- Must remain a single-binary Rust application (no daemon, no IPC)
- Must work when only one backend (WezTerm or tmux) is available
- Must not break existing keybindings or workflows
- External CLI dependencies: `wezterm cli` and/or `tmux` (no linking)
- Target: Linux and macOS (primary), Windows optional

## System Map

```mermaid
graph TD
    MAIN[main.rs - entry, terminal, event loop]
    APP[app.rs - state, item model, logic]
    UI[ui.rs - ratatui rendering]
    WEZ[wezterm.rs - WezTerm CLI integration]
    TMUX[tmux.rs - tmux integration]

    MAIN --> APP
    MAIN --> UI
    APP --> WEZ
    APP --> TMUX
    UI --> APP

    subgraph Future
        CFG[config.rs - configuration]
        FUZZ[fuzzy matching engine]
    end

    APP -.-> CFG
    APP -.-> FUZZ
```

## Milestones

| Milestone | Target | Criteria |
|-----------|--------|----------|
| M1: Polish | Wave 1 | Review fixes hardened, tests exist, CI green |
| M2: Core UX | Wave 2 | Fuzzy search, scrolling, kill/create actions |
| M3: Power User | Wave 3 | Config file, preview pane, search highlighting |

## Modules

| Module | Purpose | Status | Priority | Dependencies |
|--------|---------|--------|----------|--------------|
| [QUAL](./modules/01-quality.aps.md) | Fix review-quality issues (unicode, filter UX) | Ready | P0 | -- |
| [TEST](./modules/02-testing.aps.md) | Unit and integration test foundation | Ready | P0 | -- |
| [CICD](./modules/03-cicd.aps.md) | GitHub Actions for build, test, lint, release | Ready | P1 | TEST |
| [UX](./modules/04-ux.aps.md) | Fuzzy matching, scrolling, search highlighting | Ready | P1 | QUAL |
| [ACT](./modules/05-actions.aps.md) | Kill/close and create new sessions/tabs | Ready | P2 | UX |
| [CFG](./modules/06-config.aps.md) | Config file, keybindings, colors, preview pane | Draft | P3 | ACT, UX |

## Wave Plan

| Wave | Modules | Rationale |
|------|---------|-----------|
| 1 | QUAL, TEST | Fix known bugs, establish test safety net before adding features |
| 2 | CICD, UX | Automate quality gates, then ship core UX improvements |
| 3 | ACT | Destructive actions need stable UX and tests as foundation |
| 4 | CFG | Power-user features after core is solid |

## Risks

| Risk | Impact | Mitigation |
|------|--------|------------|
| `wezterm cli` JSON schema changes between versions | Breaks pane listing/switching | Pin expected fields with `#[serde(default)]` (already done); add integration test that validates schema |
| tmux command differences across versions | Silent failures on rename/switch | Test against tmux 3.x; document minimum version |
| Adding fuzzy matching crate increases binary size | User resistance to bloated binary | Benchmark with `nucleo-matcher` (lightweight) vs `fuzzy-matcher`; keep it optional via feature flag if needed |
| No test infrastructure means regressions ship silently | Quality degrades with each feature | Wave 1 establishes tests before Wave 2 features |
| Configuration complexity scope creep | CFG module balloons | Strict scope: keybindings + colors + default panel only in v1 |

## Open Questions

- [x] **Q-001:** Fuzzy matching: **toggled** -- substring by default, fuzzy opt-in via hotkey (decided -- see D-003)
- [x] **Q-002:** Kill actions: **confirmation dialog** -- `[y/N]` prompt; undo buffer inappropriate since kills are irreversible (decided -- see D-004)
- [x] **Q-003:** Config format: **TOML** (decided -- see D-002)
- [x] **Q-004:** Preview pane: **optional detail panel** -- toggled with a hotkey, not always visible (decided -- see D-005)

## Decisions

- **D-001:** Use `unicode-width` crate for display width calculations -- *decided, standard Rust approach*
- **D-002:** Config format: **TOML** -- *decided; flat config structure is ideal for TOML, matches Rust ecosystem conventions, avoids YAML parsing footguns*
- **D-003:** Fuzzy matching: **toggled, not always-on** -- *decided; substring is the default filter mode, fuzzy is opt-in via hotkey to keep behavior predictable*
- **D-004:** Kill confirmation: **dialog prompt** -- *decided; killing tmux sessions destroys processes irreversibly, so a `[y/N]` dialog is honest and reuses existing popup infrastructure*
- **D-005:** Preview pane: **optional detail panel** -- *decided; toggled via hotkey (e.g. `p`), keeps default view clean, avoids fetching extra data on every selection change*

## What's Next

Start with **Wave 1**: QUAL and TEST modules can execute in parallel.
- QUAL-001 through QUAL-002: Fix unicode cursor and filter empty-state UX
- TEST-001 through TEST-003: Build test foundation for app logic, backend mocking, and UI
