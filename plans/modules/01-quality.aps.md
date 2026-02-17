# Review Quality Hardening

| ID | Owner | Status |
|----|-------|--------|
| QUAL | @joshuaboys | Ready |

## Purpose

PR #1 review surfaced two correctness issues that received quick-fix patches but deserve proper solutions. The unicode cursor issue uses byte length where display width is needed, causing misaligned cursors on non-ASCII input. The filter empty-state silently blocks actions with no user feedback. This module hardens both.

## In Scope

- Unicode-aware cursor positioning in input popups (rename and filter)
- Visual feedback when filter produces zero results
- Any popup input handling that depends on string length

## Out of Scope

- Fuzzy matching (see UX module)
- New input modes or popups
- Keybinding changes

## Interfaces

**Depends on:**

- None (foundational fix)

**Exposes:**

- Correct cursor positioning logic reusable by any future popup/input widget

## Ready Checklist

- [x] Purpose and scope are clear
- [x] Dependencies identified (none)
- [x] At least one task defined

## Work Items

### QUAL-001: Unicode-aware cursor positioning in popups

- **Intent:** Input cursor in rename/filter popups aligns correctly for non-ASCII text (CJK, emoji, accented chars)
- **Expected Outcome:** Cursor position uses display width (columns) not byte length; a string like "hello" and "konnichiwa" both place the cursor at the correct visual column after the last character
- **Validation:** `cargo build && cargo test -- unicode_cursor`
- **Files:** `src/ui.rs` (draw_input_popup), `Cargo.toml`
- **Confidence:** high
- **Non-scope:** Full IME/compose support; right-to-left text

### QUAL-002: Visual feedback for empty filter results

- **Intent:** When the active filter matches zero items, the user sees a clear "no matches" indicator instead of a silent empty list
- **Expected Outcome:** The list area displays a centered message (e.g., "No matches for '<filter>'") when filtered_items() returns empty; status bar also reflects the state
- **Validation:** `cargo build && cargo test -- empty_filter`
- **Files:** `src/ui.rs` (draw_list), `src/app.rs` (filtered_items)
- **Confidence:** high
