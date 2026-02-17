# Configuration and Power Features

| ID | Owner | Status |
|----|-------|--------|
| CFG | @joshuaboys | Draft |

## Purpose

Power users want to customize keybindings, colors, and default behavior. This module adds config file support and the preview pane feature. It is intentionally deferred to Wave 4 because it requires stable UX patterns and action keybindings to be finalized before making them configurable.

## In Scope

- Config file loading from `~/.config/wezterm-switcher/config.toml` (or platform equivalent)
- Configurable keybindings (remap any action key)
- Configurable colors/theme (highlight, active, inactive, borders)
- Default panel setting (wezterm vs tmux)
- Optional detail panel toggled via hotkey (e.g., `p`), showing process info, CWD, and pane count for the selected item

## Out of Scope

- Plugin system
- Lua/scripting configuration
- Per-session/per-project config
- Config hot-reload (restart required in v1)

## Interfaces

**Depends on:**

- ACT module (keybindings must be stable before making them configurable)
- UX module (theme/colors must be factored out before making them configurable)

**Exposes:**

- `Config` struct used by App, UI, and keybinding handler
- Default config that matches current hardcoded behavior

## Ready Checklist

- [x] Purpose and scope are clear
- [x] Dependencies identified (ACT, UX)
- [ ] At least one task defined
- [x] Q-003 (config format) answered -- **TOML**
- [x] Q-004 (preview pane scope) answered -- **optional detail panel**, toggled via hotkey

## Work Items

*No tasks yet -- module is Draft. Tasks will be defined after Wave 3 dependencies are complete.*
