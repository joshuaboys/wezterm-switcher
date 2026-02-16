# wezterm-switcher

A lazygit-inspired TUI for switching between WezTerm tabs/windows and tmux sessions.

```
┌──────────────────────────────────┐┌──────────────────────────┐
│╸tmux╺                            ││╸Preview╺                 │
│  ◆ dev  2 windows (attached)     ││  Session                 │
│  ├─ editor                       ││  Name:     dev            │
│  ├─ server                       ││  Windows:  2 windows     │
│  ◆ staging  1 windows            ││  Status:   attached      │
│                                  ││                          │
└──────────────────────────────────┘└──────────────────────────┘
 ↑/k up  ↓/j down  ⏎/l switch  r rename  tab source  ? help
```

## Features

- **WezTerm integration** -- browse and switch between WezTerm windows, tabs, and panes via `wezterm cli`
- **tmux integration** -- list sessions and windows, switch, rename, create, and kill sessions
- **Lazygit-style TUI** -- Dracula-themed, keyboard-driven interface with preview panel
- **Rename** -- rename tmux sessions/windows and WezTerm tabs inline
- **Session management** -- create and kill tmux sessions without leaving the TUI

## Install

```bash
go install github.com/joshuaboys/wezterm-switcher@latest
```

Or build from source:

```bash
git clone https://github.com/joshuaboys/wezterm-switcher.git
cd wezterm-switcher
go build -o wezterm-switcher .
```

## Requirements

- Go 1.21+
- At least one of:
  - [WezTerm](https://wezfurlong.org/wezterm/) with the `wezterm` CLI in your PATH
  - [tmux](https://github.com/tmux/tmux) installed and a running server

## Usage

```bash
wezterm-switcher
```

The TUI auto-detects which backends (WezTerm, tmux) are available and shows them as switchable tabs.

## Keybindings

| Key | Action |
|---|---|
| `j` / `↓` | Move cursor down |
| `k` / `↑` | Move cursor up |
| `g` / `G` | Jump to first / last item |
| `Enter` / `l` | Switch to selected item |
| `r` | Rename selected item |
| `R` | Refresh data |
| `Tab` / `Shift+Tab` | Switch source (WezTerm / tmux) |
| `n` | Create new tmux session |
| `d` / `x` | Kill tmux session (with confirmation) |
| `?` | Toggle help overlay |
| `q` / `Ctrl+C` | Quit |

## Architecture

```
main.go                     -- entry point
internal/
  wezterm/wezterm.go        -- WezTerm CLI wrapper (list, activate, rename)
  tmux/tmux.go              -- tmux CLI wrapper (sessions, windows, panes)
  ui/
    model.go                -- Bubble Tea model, update logic, commands
    view.go                 -- rendering (panels, preview, status bar, help)
    styles.go               -- Dracula-themed lipgloss styles
```

## License

MIT
