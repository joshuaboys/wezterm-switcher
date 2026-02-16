use anyhow::{Context, Result};
use serde::Deserialize;
use std::process::Command;

#[derive(Debug, Clone, Deserialize)]
pub struct WezTermPane {
    pub pane_id: u64,
    pub tab_id: u64,
    pub window_id: u64,
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub cwd: String,
    #[serde(default)]
    pub is_active: bool,
    #[serde(default)]
    pub tab_title: String,
}

pub fn is_available() -> bool {
    Command::new("wezterm")
        .arg("--version")
        .output()
        .map(|o| o.status.success())
        .unwrap_or(false)
}

pub fn list_panes() -> Result<Vec<WezTermPane>> {
    let output = Command::new("wezterm")
        .args(["cli", "list", "--format", "json"])
        .output()
        .context("Failed to run wezterm cli list")?;

    if !output.status.success() {
        let stderr = String::from_utf8_lossy(&output.stderr);
        anyhow::bail!("wezterm cli list failed: {}", stderr);
    }

    let panes: Vec<WezTermPane> =
        serde_json::from_slice(&output.stdout).context("Failed to parse wezterm pane list")?;

    Ok(panes)
}

pub fn activate_pane(pane_id: u64) -> Result<()> {
    let output = Command::new("wezterm")
        .args(["cli", "activate-pane", "--pane-id", &pane_id.to_string()])
        .output()
        .context("Failed to activate wezterm pane")?;

    if !output.status.success() {
        let stderr = String::from_utf8_lossy(&output.stderr);
        anyhow::bail!("wezterm activate-pane failed: {}", stderr);
    }

    Ok(())
}

pub fn activate_tab(tab_id: u64, pane_id: u64) -> Result<()> {
    let output = Command::new("wezterm")
        .args([
            "cli",
            "activate-tab",
            "--tab-id",
            &tab_id.to_string(),
            "--pane-id",
            &pane_id.to_string(),
        ])
        .output()
        .context("Failed to activate wezterm tab")?;

    if !output.status.success() {
        let stderr = String::from_utf8_lossy(&output.stderr);
        anyhow::bail!("wezterm activate-tab failed: {}", stderr);
    }

    Ok(())
}

pub fn set_tab_title(tab_id: u64, pane_id: u64, title: &str) -> Result<()> {
    let output = Command::new("wezterm")
        .args([
            "cli",
            "set-tab-title",
            "--tab-id",
            &tab_id.to_string(),
            "--pane-id",
            &pane_id.to_string(),
            title,
        ])
        .output()
        .context("Failed to rename wezterm tab")?;

    if !output.status.success() {
        let stderr = String::from_utf8_lossy(&output.stderr);
        anyhow::bail!("wezterm set-tab-title failed: {}", stderr);
    }

    Ok(())
}

