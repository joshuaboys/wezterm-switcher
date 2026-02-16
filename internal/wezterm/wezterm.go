package wezterm

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// Pane represents a single WezTerm pane.
type Pane struct {
	WindowID    int    `json:"window_id"`
	TabID       int    `json:"tab_id"`
	TabTitle    string `json:"tab_title"`
	PaneID      int    `json:"pane_id"`
	Title       string `json:"title"`
	CWD         string `json:"cwd"`
	IsActive    bool   `json:"is_active"`
	IsZoomed    bool   `json:"is_zoomed"`
	PaneIndex   int    `json:"pane_index"`
	CursorX     int    `json:"cursor_x"`
	CursorY     int    `json:"cursor_y"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	WorkspaceID string `json:"workspace"`
}

// Tab groups panes under a tab heading.
type Tab struct {
	ID       int
	Title    string
	WindowID int
	Panes    []Pane
	IsActive bool
}

// Window groups tabs under a window heading.
type Window struct {
	ID        int
	Title     string
	Workspace string
	Tabs      []Tab
}

// Available returns true if the wezterm CLI is reachable.
func Available() bool {
	_, err := exec.LookPath("wezterm")
	return err == nil
}

// ListPanes calls `wezterm cli list --format json` and returns all panes.
func ListPanes() ([]Pane, error) {
	cmd := exec.Command("wezterm", "cli", "list", "--format", "json")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("wezterm cli list: %w", err)
	}
	var panes []Pane
	if err := json.Unmarshal(out, &panes); err != nil {
		return nil, fmt.Errorf("parse wezterm output: %w", err)
	}
	return panes, nil
}

// GroupByWindow organises panes into a Window->Tab->Pane hierarchy.
func GroupByWindow(panes []Pane) []Window {
	windowMap := map[int]*Window{}
	tabMap := map[int]*Tab{}

	for _, p := range panes {
		w, ok := windowMap[p.WindowID]
		if !ok {
			w = &Window{ID: p.WindowID, Title: fmt.Sprintf("Window %d", p.WindowID), Workspace: p.WorkspaceID}
			windowMap[p.WindowID] = w
		}
		t, ok := tabMap[p.TabID]
		if !ok {
			title := p.TabTitle
			if title == "" {
				title = fmt.Sprintf("Tab %d", p.TabID)
			}
			t = &Tab{ID: p.TabID, Title: title, WindowID: p.WindowID, IsActive: p.IsActive}
			tabMap[p.TabID] = t
			w.Tabs = append(w.Tabs, *t)
		}
		// update in-place
		for i := range w.Tabs {
			if w.Tabs[i].ID == p.TabID {
				w.Tabs[i].Panes = append(w.Tabs[i].Panes, p)
				if p.IsActive {
					w.Tabs[i].IsActive = true
				}
			}
		}
	}

	var windows []Window
	for _, w := range windowMap {
		windows = append(windows, *w)
	}
	return windows
}

// ActivatePane focuses a pane by its ID.
func ActivatePane(paneID int) error {
	cmd := exec.Command("wezterm", "cli", "activate-pane", "--pane-id", fmt.Sprintf("%d", paneID))
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("activate pane %d: %s: %w", paneID, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// ActivateTab focuses a tab by its ID.
func ActivateTab(tabID int, paneID int) error {
	cmd := exec.Command("wezterm", "cli", "activate-tab", "--tab-id", fmt.Sprintf("%d", tabID), "--pane-id", fmt.Sprintf("%d", paneID))
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("activate tab %d: %s: %w", tabID, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// RenameTab sets the title of a tab (via the active pane in that tab).
func RenameTab(paneID int, title string) error {
	// WezTerm doesn't have a direct rename-tab CLI command,
	// so we send an escape sequence to set the title through the pane.
	esc := fmt.Sprintf("\x1b]1;%s\x07", title)
	cmd := exec.Command("wezterm", "cli", "send-text", "--pane-id", fmt.Sprintf("%d", paneID), "--no-paste", esc)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("rename tab (pane %d): %s: %w", paneID, strings.TrimSpace(string(out)), err)
	}
	return nil
}
