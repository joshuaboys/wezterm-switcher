use anyhow::{Context, Result};
use std::process::Command;

#[derive(Debug, Clone)]
pub struct TmuxSession {
    pub name: String,
    pub windows: u32,
    pub attached: bool,
}

#[derive(Debug, Clone)]
pub struct TmuxWindow {
    pub session_name: String,
    pub window_index: u32,
    pub window_name: String,
    pub active: bool,
    pub panes: u32,
}

pub fn is_available() -> bool {
    Command::new("tmux")
        .arg("-V")
        .output()
        .map(|o| o.status.success())
        .unwrap_or(false)
}

pub fn is_server_running() -> bool {
    Command::new("tmux")
        .args(["list-sessions"])
        .output()
        .map(|o| o.status.success())
        .unwrap_or(false)
}

pub fn list_sessions() -> Result<Vec<TmuxSession>> {
    let output = Command::new("tmux")
        .args([
            "list-sessions",
            "-F",
            "#{session_name}\t#{session_windows}\t#{session_attached}",
        ])
        .output()
        .context("Failed to run tmux list-sessions")?;

    if !output.status.success() {
        return Ok(Vec::new());
    }

    let stdout = String::from_utf8_lossy(&output.stdout);
    let sessions = stdout
        .lines()
        .filter(|line| !line.is_empty())
        .filter_map(|line| {
            let parts: Vec<&str> = line.split('\t').collect();
            if parts.len() >= 3 {
                Some(TmuxSession {
                    name: parts[0].to_string(),
                    windows: parts[1].parse().unwrap_or(0),
                    attached: parts[2] == "1",
                })
            } else {
                None
            }
        })
        .collect();

    Ok(sessions)
}

pub fn list_windows(session: &str) -> Result<Vec<TmuxWindow>> {
    let output = Command::new("tmux")
        .args([
            "list-windows",
            "-t",
            session,
            "-F",
            "#{session_name}\t#{window_index}\t#{window_name}\t#{window_active}\t#{window_panes}",
        ])
        .output()
        .context("Failed to run tmux list-windows")?;

    if !output.status.success() {
        return Ok(Vec::new());
    }

    let stdout = String::from_utf8_lossy(&output.stdout);
    let windows = stdout
        .lines()
        .filter(|line| !line.is_empty())
        .filter_map(|line| {
            let parts: Vec<&str> = line.split('\t').collect();
            if parts.len() >= 5 {
                Some(TmuxWindow {
                    session_name: parts[0].to_string(),
                    window_index: parts[1].parse().unwrap_or(0),
                    window_name: parts[2].to_string(),
                    active: parts[3] == "1",
                    panes: parts[4].parse().unwrap_or(0),
                })
            } else {
                None
            }
        })
        .collect();

    Ok(windows)
}

pub fn switch_session(session: &str) -> Result<()> {
    let output = Command::new("tmux")
        .args(["switch-client", "-t", session])
        .output()
        .context("Failed to switch tmux session")?;

    if !output.status.success() {
        // If switch-client fails (not inside tmux), try attach
        let output = Command::new("tmux")
            .args(["attach-session", "-t", session])
            .output()
            .context("Failed to attach to tmux session")?;

        if !output.status.success() {
            let stderr = String::from_utf8_lossy(&output.stderr);
            anyhow::bail!("tmux attach failed: {}", stderr);
        }
    }

    Ok(())
}

pub fn switch_window(session: &str, window_index: u32) -> Result<()> {
    let target = format!("{}:{}", session, window_index);
    let output = Command::new("tmux")
        .args(["select-window", "-t", &target])
        .output()
        .context("Failed to switch tmux window")?;

    if !output.status.success() {
        let stderr = String::from_utf8_lossy(&output.stderr);
        anyhow::bail!("tmux select-window failed: {}", stderr);
    }

    Ok(())
}

pub fn rename_session(old_name: &str, new_name: &str) -> Result<()> {
    let output = Command::new("tmux")
        .args(["rename-session", "-t", old_name, "--", new_name])
        .output()
        .context("Failed to rename tmux session")?;

    if !output.status.success() {
        let stderr = String::from_utf8_lossy(&output.stderr);
        anyhow::bail!("tmux rename-session failed: {}", stderr);
    }

    Ok(())
}

pub fn rename_window(session: &str, window_index: u32, new_name: &str) -> Result<()> {
    let target = format!("{}:{}", session, window_index);
    let output = Command::new("tmux")
        .args(["rename-window", "-t", &target, "--", new_name])
        .output()
        .context("Failed to rename tmux window")?;

    if !output.status.success() {
        let stderr = String::from_utf8_lossy(&output.stderr);
        anyhow::bail!("tmux rename-window failed: {}", stderr);
    }

    Ok(())
}
