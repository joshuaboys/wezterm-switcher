mod app;
mod tmux;
mod ui;
mod wezterm;

use anyhow::Result;
use app::{App, Mode};
use crossterm::{
    event::{self, Event, KeyCode, KeyEventKind, KeyModifiers},
    execute,
    terminal::{disable_raw_mode, enable_raw_mode, EnterAlternateScreen, LeaveAlternateScreen},
};
use ratatui::prelude::*;
use std::io;

/// Guard that restores terminal state on drop, ensuring cleanup even on early returns.
struct TerminalGuard;

impl Drop for TerminalGuard {
    fn drop(&mut self) {
        let _ = disable_raw_mode();
        let _ = execute!(io::stdout(), LeaveAlternateScreen);
    }
}

fn main() -> Result<()> {
    // Setup terminal
    enable_raw_mode()?;
    let _guard = TerminalGuard;
    let mut stdout = io::stdout();
    execute!(stdout, EnterAlternateScreen)?;
    let backend = CrosstermBackend::new(stdout);
    let mut terminal = Terminal::new(backend)?;

    let result = run(&mut terminal);

    // _guard handles cleanup on drop, but show cursor explicitly
    terminal.show_cursor()?;

    if let Err(e) = result {
        eprintln!("Error: {:#}", e);
        std::process::exit(1);
    }

    Ok(())
}

fn run(terminal: &mut Terminal<CrosstermBackend<io::Stdout>>) -> Result<()> {
    let mut app = App::new();

    if !app.wezterm_available && !app.tmux_available {
        anyhow::bail!(
            "Neither WezTerm CLI nor tmux is available. \
             Make sure 'wezterm' or 'tmux' is in your PATH."
        );
    }

    app.refresh();

    loop {
        terminal.draw(|f| ui::draw(f, &app))?;

        if let Event::Key(key) = event::read()? {
            if key.kind != KeyEventKind::Press {
                continue;
            }

            match app.mode {
                Mode::Normal => handle_normal_mode(&mut app, key.code, key.modifiers)?,
                Mode::Rename => handle_rename_mode(&mut app, key.code)?,
                Mode::Filter => handle_filter_mode(&mut app, key.code),
            }
        }

        if app.should_quit {
            break;
        }
    }

    Ok(())
}

fn handle_normal_mode(app: &mut App, code: KeyCode, modifiers: KeyModifiers) -> Result<()> {
    match code {
        KeyCode::Char('q') | KeyCode::Esc => {
            app.should_quit = true;
        }
        KeyCode::Char('c') if modifiers.contains(KeyModifiers::CONTROL) => {
            app.should_quit = true;
        }
        KeyCode::Char('j') | KeyCode::Down => {
            app.move_down();
        }
        KeyCode::Char('k') | KeyCode::Up => {
            app.move_up();
        }
        KeyCode::Char('g') => {
            // Jump to top
            let filtered = app.filtered_items();
            if let Some((idx, _)) = filtered.first() {
                app.set_selected_index(*idx);
            }
        }
        KeyCode::Char('G') => {
            // Jump to bottom
            let filtered = app.filtered_items();
            if let Some((idx, _)) = filtered.last() {
                app.set_selected_index(*idx);
            }
        }
        KeyCode::Tab | KeyCode::Char('l') | KeyCode::Right => {
            app.toggle_panel();
        }
        KeyCode::BackTab | KeyCode::Char('h') | KeyCode::Left => {
            app.toggle_panel();
        }
        KeyCode::Enter => {
            if let Err(e) = app.switch_to_selected() {
                app.status_msg = format!("Switch failed: {}", e);
            }
        }
        KeyCode::Char('r') => {
            app.start_rename();
        }
        KeyCode::Char('/') => {
            app.start_filter();
        }
        KeyCode::Char('R') => {
            app.refresh();
            app.status_msg = "Refreshed".to_string();
        }
        _ => {}
    }
    Ok(())
}

fn handle_rename_mode(app: &mut App, code: KeyCode) -> Result<()> {
    match code {
        KeyCode::Enter => {
            if let Err(e) = app.confirm_rename() {
                app.status_msg = format!("Rename failed: {}", e);
                app.mode = Mode::Normal;
            }
        }
        KeyCode::Esc => {
            app.mode = Mode::Normal;
            app.input_buf.clear();
        }
        KeyCode::Backspace => {
            app.input_buf.pop();
        }
        KeyCode::Char(c) => {
            app.input_buf.push(c);
        }
        _ => {}
    }
    Ok(())
}

fn handle_filter_mode(app: &mut App, code: KeyCode) {
    match code {
        KeyCode::Enter => {
            app.confirm_filter();
        }
        KeyCode::Esc => {
            app.clear_filter();
        }
        KeyCode::Backspace => {
            app.filter_buf.pop();
        }
        KeyCode::Char(c) => {
            app.filter_buf.push(c);
        }
        _ => {}
    }
}
