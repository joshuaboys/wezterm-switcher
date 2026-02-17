use crate::tmux;
use crate::wezterm;
use anyhow::Result;

#[derive(Debug, Clone, PartialEq)]
pub enum ItemKind {
    WezTermTab {
        tab_id: u64,
        window_id: u64,
        pane_id: u64,
    },
    TmuxSession {
        name: String,
    },
    TmuxWindow {
        session_name: String,
        window_index: u32,
    },
}

#[derive(Debug, Clone)]
pub struct SwitchItem {
    pub kind: ItemKind,
    pub display_name: String,
    pub detail: String,
    pub active: bool,
}

#[derive(Debug, Clone, Copy, PartialEq)]
pub enum Panel {
    WezTerm,
    Tmux,
}

#[derive(Debug, Clone, Copy, PartialEq)]
pub enum Mode {
    Normal,
    Rename,
    Filter,
}

pub struct App {
    pub panel: Panel,
    pub mode: Mode,
    pub wezterm_items: Vec<SwitchItem>,
    pub tmux_items: Vec<SwitchItem>,
    pub wezterm_index: usize,
    pub tmux_index: usize,
    pub input_buf: String,
    pub filter_buf: String,
    pub status_msg: String,
    pub wezterm_available: bool,
    pub tmux_available: bool,
    pub should_quit: bool,
}

impl App {
    pub fn new() -> Self {
        let wezterm_available = wezterm::is_available();
        let tmux_available = tmux::is_available() && tmux::is_server_running();

        let default_panel = if wezterm_available {
            Panel::WezTerm
        } else {
            Panel::Tmux
        };

        Self {
            panel: default_panel,
            mode: Mode::Normal,
            wezterm_items: Vec::new(),
            tmux_items: Vec::new(),
            wezterm_index: 0,
            tmux_index: 0,
            input_buf: String::new(),
            filter_buf: String::new(),
            status_msg: String::new(),
            wezterm_available,
            tmux_available,
            should_quit: false,
        }
    }

    pub fn refresh(&mut self) {
        self.refresh_wezterm();
        self.refresh_tmux();
    }

    fn refresh_wezterm(&mut self) {
        if !self.wezterm_available {
            return;
        }

        match wezterm::list_panes() {
            Ok(panes) => {
                // Group by tab_id to avoid duplicate entries per pane
                let mut seen_tabs = std::collections::HashSet::new();
                self.wezterm_items = panes
                    .into_iter()
                    .filter(|p| seen_tabs.insert(p.tab_id))
                    .map(|p| {
                        let display = if !p.tab_title.is_empty() {
                            p.tab_title.clone()
                        } else if !p.title.is_empty() {
                            p.title.clone()
                        } else {
                            format!("Tab {}", p.tab_id)
                        };

                        let detail = if !p.cwd.is_empty() {
                            shorten_path(&p.cwd)
                        } else {
                            format!("win:{} tab:{}", p.window_id, p.tab_id)
                        };

                        SwitchItem {
                            kind: ItemKind::WezTermTab {
                                tab_id: p.tab_id,
                                window_id: p.window_id,
                                pane_id: p.pane_id,
                            },
                            display_name: display,
                            detail,
                            active: p.is_active,
                        }
                    })
                    .collect();

                if self.wezterm_index >= self.wezterm_items.len() && !self.wezterm_items.is_empty() {
                    self.wezterm_index = self.wezterm_items.len() - 1;
                }
            }
            Err(e) => {
                self.status_msg = format!("wezterm error: {}", e);
            }
        }
    }

    fn refresh_tmux(&mut self) {
        if !self.tmux_available {
            return;
        }

        match tmux::list_sessions() {
            Ok(sessions) => {
                let mut items = Vec::new();

                for session in &sessions {
                    items.push(SwitchItem {
                        kind: ItemKind::TmuxSession {
                            name: session.name.clone(),
                        },
                        display_name: session.name.clone(),
                        detail: format!(
                            "{} window{} {}",
                            session.windows,
                            if session.windows != 1 { "s" } else { "" },
                            if session.attached {
                                "(attached)"
                            } else {
                                ""
                            }
                        ),
                        active: session.attached,
                    });

                    if let Ok(windows) = tmux::list_windows(&session.name) {
                        for win in windows {
                            items.push(SwitchItem {
                                kind: ItemKind::TmuxWindow {
                                    session_name: win.session_name.clone(),
                                    window_index: win.window_index,
                                },
                                display_name: format!(
                                    "  {} [{}]",
                                    win.window_name, win.window_index
                                ),
                                detail: format!("{} pane{}", win.panes, if win.panes != 1 { "s" } else { "" }),
                                active: win.active,
                            });
                        }
                    }
                }

                self.tmux_items = items;

                if self.tmux_index >= self.tmux_items.len() && !self.tmux_items.is_empty() {
                    self.tmux_index = self.tmux_items.len() - 1;
                }
            }
            Err(e) => {
                self.status_msg = format!("tmux error: {}", e);
            }
        }
    }

    pub fn current_items(&self) -> &[SwitchItem] {
        match self.panel {
            Panel::WezTerm => &self.wezterm_items,
            Panel::Tmux => &self.tmux_items,
        }
    }

    pub fn filtered_items(&self) -> Vec<(usize, &SwitchItem)> {
        let items = self.current_items();
        if self.filter_buf.is_empty() {
            items.iter().enumerate().collect()
        } else {
            let filter = self.filter_buf.to_lowercase();
            items
                .iter()
                .enumerate()
                .filter(|(_, item)| item.display_name.to_lowercase().contains(&filter))
                .collect()
        }
    }

    pub fn selected_index(&self) -> usize {
        match self.panel {
            Panel::WezTerm => self.wezterm_index,
            Panel::Tmux => self.tmux_index,
        }
    }

    pub fn set_selected_index(&mut self, idx: usize) {
        match self.panel {
            Panel::WezTerm => self.wezterm_index = idx,
            Panel::Tmux => self.tmux_index = idx,
        }
    }

    pub fn move_up(&mut self) {
        let filtered = self.filtered_items();
        if filtered.is_empty() {
            return;
        }
        let current = self.selected_index();
        // Find position in filtered list
        let pos = filtered.iter().position(|(i, _)| *i == current).unwrap_or(0);
        if pos > 0 {
            self.set_selected_index(filtered[pos - 1].0);
        }
    }

    pub fn move_down(&mut self) {
        let filtered = self.filtered_items();
        if filtered.is_empty() {
            return;
        }
        let current = self.selected_index();
        let pos = filtered
            .iter()
            .position(|(i, _)| *i == current)
            .unwrap_or(0);
        if pos + 1 < filtered.len() {
            self.set_selected_index(filtered[pos + 1].0);
        }
    }

    pub fn toggle_panel(&mut self) {
        self.panel = match self.panel {
            Panel::WezTerm if self.tmux_available => Panel::Tmux,
            Panel::Tmux if self.wezterm_available => Panel::WezTerm,
            other => other,
        };
    }

    pub fn selected_item(&self) -> Option<&SwitchItem> {
        let idx = self.selected_index();
        let filtered = self.filtered_items();
        // Only return the item if it's visible in the current filtered view
        if filtered.iter().any(|(i, _)| *i == idx) {
            self.current_items().get(idx)
        } else {
            None
        }
    }

    pub fn switch_to_selected(&mut self) -> Result<()> {
        let item = match self.selected_item() {
            Some(item) => item.clone(),
            None => return Ok(()),
        };

        match &item.kind {
            ItemKind::WezTermTab { tab_id, pane_id, .. } => {
                wezterm::activate_tab(*tab_id, *pane_id)?;
                wezterm::activate_pane(*pane_id)?;
                self.status_msg = format!("Switched to: {}", item.display_name);
            }
            ItemKind::TmuxSession { name } => {
                tmux::switch_session(name)?;
                self.status_msg = format!("Switched to session: {}", name);
            }
            ItemKind::TmuxWindow {
                session_name,
                window_index,
            } => {
                tmux::switch_session(session_name)?;
                tmux::switch_window(session_name, *window_index)?;
                self.status_msg = format!("Switched to: {}", item.display_name);
            }
        }

        Ok(())
    }

    pub fn start_rename(&mut self) {
        if let Some(item) = self.selected_item() {
            self.input_buf = item.display_name.trim().to_string();
            self.mode = Mode::Rename;
        }
    }

    pub fn confirm_rename(&mut self) -> Result<()> {
        let new_name = self.input_buf.trim().to_string();
        if new_name.is_empty() {
            self.mode = Mode::Normal;
            return Ok(());
        }

        let item = match self.selected_item() {
            Some(item) => item.clone(),
            None => {
                self.mode = Mode::Normal;
                return Ok(());
            }
        };

        match &item.kind {
            ItemKind::WezTermTab { tab_id, pane_id, .. } => {
                wezterm::set_tab_title(*tab_id, *pane_id, &new_name)?;
                self.status_msg = format!("Renamed tab to: {}", new_name);
            }
            ItemKind::TmuxSession { name } => {
                tmux::rename_session(name, &new_name)?;
                self.status_msg = format!("Renamed session to: {}", new_name);
            }
            ItemKind::TmuxWindow {
                session_name,
                window_index,
            } => {
                tmux::rename_window(session_name, *window_index, &new_name)?;
                self.status_msg = format!("Renamed window to: {}", new_name);
            }
        }

        self.mode = Mode::Normal;
        self.input_buf.clear();
        self.refresh();
        Ok(())
    }

    pub fn start_filter(&mut self) {
        self.filter_buf.clear();
        self.mode = Mode::Filter;
    }

    pub fn confirm_filter(&mut self) {
        self.mode = Mode::Normal;
        // Snap selection to first filtered item
        let filtered = self.filtered_items();
        if let Some((idx, _)) = filtered.first() {
            self.set_selected_index(*idx);
        }
    }

    pub fn clear_filter(&mut self) {
        self.filter_buf.clear();
        self.mode = Mode::Normal;
    }
}

fn shorten_path(path: &str) -> String {
    // Replace home dir prefix with ~
    if let Ok(home) = std::env::var("HOME") {
        if let Some(rest) = path.strip_prefix(&home) {
            return format!("~{}", rest);
        }
    }
    // For file:// URIs
    if let Some(stripped) = path.strip_prefix("file://") {
        if stripped.starts_with('/') {
            // file:///absolute/path - empty host, common form
            let normalized = format!("/{}", stripped.trim_start_matches('/'));
            return shorten_path(&normalized);
        }
        // file://host/path - strip hostname
        if let Some(slash_pos) = stripped.find('/') {
            return shorten_path(&stripped[slash_pos..]);
        }
    }
    path.to_string()
}
