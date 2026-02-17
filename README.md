# wezterm-switcher

A lazygit-inspired TUI for switching between WezTerm tabs and tmux sessions.

## Features

- List and switch between WezTerm tabs/panes
- List and switch between tmux sessions and windows
- Rename WezTerm tabs, tmux sessions, and tmux windows
- Case-insensitive substring filter to quickly find what you're looking for
- Vim-style keybindings

## Requirements

- [WezTerm](https://wezfurlong.org/wezterm/) CLI (`wezterm cli`) and/or [tmux](https://github.com/tmux/tmux)
- At least one backend must be available

## Install

```sh
cargo install --path .
```

Or build from source:

```sh
cargo build --release
# Binary at target/release/wezterm-switcher
```

## Usage

```sh
wezterm-switcher
```

## Keybindings

| Key           | Action                          |
|---------------|---------------------------------|
| `j` / `Down`  | Move selection down             |
| `k` / `Up`    | Move selection up               |
| `g`           | Jump to top                     |
| `G`           | Jump to bottom                  |
| `Tab` / `l`   | Switch panel (WezTerm / tmux)   |
| `Enter`       | Switch to selected item         |
| `r`           | Rename selected item            |
| `/`           | Filter list                     |
| `R`           | Refresh lists                   |
| `q` / `Esc`   | Quit                            |
| `Ctrl+c`      | Quit                            |

### In rename/filter mode

| Key       | Action   |
|-----------|----------|
| `Enter`   | Confirm  |
| `Esc`     | Cancel   |

## Architecture

```
src/
  main.rs    - Entry point, terminal setup, event loop
  app.rs     - Application state, unified item model, business logic
  ui.rs      - ratatui rendering (tabs, list, status bar, popups)
  wezterm.rs - WezTerm CLI integration (list, activate, rename)
  tmux.rs    - tmux integration (list sessions/windows, switch, rename)
```
