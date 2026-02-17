use crate::app::{App, Mode, Panel};
use ratatui::{
    layout::{Constraint, Direction, Layout, Rect},
    style::{Color, Modifier, Style},
    text::{Line, Span},
    widgets::{Block, Borders, Clear, List, ListItem, Paragraph, Tabs},
    Frame,
};

pub fn draw(f: &mut Frame, app: &App) {
    let chunks = Layout::default()
        .direction(Direction::Vertical)
        .constraints([
            Constraint::Length(3), // tabs
            Constraint::Min(5),   // main list
            Constraint::Length(3), // status/input bar
            Constraint::Length(2), // help
        ])
        .split(f.area());

    draw_tabs(f, app, chunks[0]);
    draw_list(f, app, chunks[1]);
    draw_status_bar(f, app, chunks[2]);
    draw_help(f, app, chunks[3]);

    // Overlay for rename/filter input
    if app.mode == Mode::Rename || app.mode == Mode::Filter {
        draw_input_popup(f, app);
    }
}

fn draw_tabs(f: &mut Frame, app: &App, area: Rect) {
    let mut titles = Vec::new();

    if app.wezterm_available {
        titles.push(Line::from(format!(
            " WezTerm ({}) ",
            app.wezterm_items.len()
        )));
    }
    if app.tmux_available {
        titles.push(Line::from(format!(" tmux ({}) ", app.tmux_items.len())));
    }

    if titles.is_empty() {
        titles.push(Line::from(" No backends available "));
    }

    let selected = match app.panel {
        Panel::WezTerm => 0,
        Panel::Tmux => {
            if app.wezterm_available {
                1
            } else {
                0
            }
        }
    };

    let tabs = Tabs::new(titles)
        .block(
            Block::default()
                .borders(Borders::ALL)
                .title(" Terminal Switcher "),
        )
        .select(selected)
        .style(Style::default().fg(Color::White))
        .highlight_style(
            Style::default()
                .fg(Color::Cyan)
                .add_modifier(Modifier::BOLD),
        );

    f.render_widget(tabs, area);
}

fn draw_list(f: &mut Frame, app: &App, area: Rect) {
    let filtered = app.filtered_items();
    let selected_idx = app.selected_index();

    let items: Vec<ListItem> = filtered
        .iter()
        .map(|(orig_idx, item)| {
            let is_selected = *orig_idx == selected_idx;

            let active_marker = if item.active { "*" } else { " " };

            let line = Line::from(vec![
                Span::styled(
                    format!("{} ", active_marker),
                    Style::default().fg(if item.active {
                        Color::Green
                    } else {
                        Color::DarkGray
                    }),
                ),
                Span::styled(
                    item.display_name.clone(),
                    if is_selected {
                        Style::default()
                            .fg(Color::Cyan)
                            .add_modifier(Modifier::BOLD)
                    } else {
                        Style::default().fg(Color::White)
                    },
                ),
                Span::styled(
                    format!("  {}", item.detail),
                    Style::default().fg(Color::DarkGray),
                ),
            ]);

            ListItem::new(line)
        })
        .collect();

    let panel_name = match app.panel {
        Panel::WezTerm => "WezTerm Tabs",
        Panel::Tmux => "tmux Sessions",
    };

    let title = if !app.filter_buf.is_empty() {
        format!(" {} (filter: {}) ", panel_name, app.filter_buf)
    } else {
        format!(" {} ", panel_name)
    };

    let list = List::new(items).block(Block::default().borders(Borders::ALL).title(title));

    f.render_widget(list, area);
}

fn draw_status_bar(f: &mut Frame, app: &App, area: Rect) {
    let msg = if app.status_msg.is_empty() {
        "Ready"
    } else {
        &app.status_msg
    };

    let status = Paragraph::new(Line::from(vec![Span::styled(
        msg.to_string(),
        Style::default().fg(Color::Yellow),
    )]))
    .block(Block::default().borders(Borders::ALL).title(" Status "));

    f.render_widget(status, area);
}

fn draw_help(f: &mut Frame, app: &App, area: Rect) {
    let help_text = match app.mode {
        Mode::Normal => {
            "j/k:Navigate  Tab:Switch Panel  Enter:Switch To  r:Rename  /:Filter  R:Refresh  q:Quit"
        }
        Mode::Rename => "Enter:Confirm  Esc:Cancel",
        Mode::Filter => "Enter:Apply  Esc:Clear & Cancel",
    };

    let help = Paragraph::new(Line::from(Span::styled(
        help_text,
        Style::default().fg(Color::DarkGray),
    )));

    f.render_widget(help, area);
}

fn draw_input_popup(f: &mut Frame, app: &App) {
    let area = f.area();
    let popup_width = 50.min(area.width.saturating_sub(4));
    let popup_height = 3;

    let popup_area = Rect {
        x: (area.width.saturating_sub(popup_width)) / 2,
        y: (area.height.saturating_sub(popup_height)) / 2,
        width: popup_width,
        height: popup_height,
    };

    f.render_widget(Clear, popup_area);

    let (title, buf) = match app.mode {
        Mode::Rename => (" Rename (Enter to confirm, Esc to cancel) ", &app.input_buf),
        Mode::Filter => (" Filter (Enter to apply, Esc to cancel) ", &app.filter_buf),
        _ => return,
    };

    let input = Paragraph::new(Line::from(Span::raw(buf.as_str())))
        .block(
            Block::default()
                .borders(Borders::ALL)
                .border_style(Style::default().fg(Color::Cyan))
                .title(title),
        )
        .style(Style::default().fg(Color::White));

    f.render_widget(input, popup_area);

    // Show cursor at end of input, clamped to popup inner width
    let inner_width = popup_width.saturating_sub(2);
    let cursor_offset = (buf.len() as u16).min(inner_width);
    f.set_cursor_position((
        popup_area.x + 1 + cursor_offset,
        popup_area.y + 1,
    ));
}
