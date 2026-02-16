package tmux

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Session represents a tmux session.
type Session struct {
	Name       string
	ID         string
	Windows    int
	Attached   bool
	LastAttach string
	Created    string
}

// Window represents a tmux window within a session.
type Window struct {
	SessionName string
	Index       int
	Name        string
	Active      bool
	Panes       int
}

// Pane represents a tmux pane within a window.
type Pane struct {
	SessionName string
	WindowIndex int
	Index       int
	Active      bool
	Title       string
	CWD         string
	Command     string
	Width       int
	Height      int
}

// Available returns true if tmux is installed.
func Available() bool {
	_, err := exec.LookPath("tmux")
	return err == nil
}

// ServerRunning returns true if there is a running tmux server.
func ServerRunning() bool {
	cmd := exec.Command("tmux", "list-sessions")
	err := cmd.Run()
	return err == nil
}

// ListSessions returns all tmux sessions.
func ListSessions() ([]Session, error) {
	cmd := exec.Command("tmux", "list-sessions", "-F",
		"#{session_name}\t#{session_id}\t#{session_windows}\t#{session_attached}\t#{session_created}")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("tmux list-sessions: %w", err)
	}
	var sessions []Session
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 5)
		if len(parts) < 5 {
			continue
		}
		windows, _ := strconv.Atoi(parts[2])
		attached := parts[3] != "0"
		sessions = append(sessions, Session{
			Name:     parts[0],
			ID:       parts[1],
			Windows:  windows,
			Attached: attached,
			Created:  parts[4],
		})
	}
	return sessions, nil
}

// ListWindows returns all windows for a given session.
func ListWindows(sessionName string) ([]Window, error) {
	cmd := exec.Command("tmux", "list-windows", "-t", sessionName, "-F",
		"#{window_index}\t#{window_name}\t#{window_active}\t#{window_panes}")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("tmux list-windows: %w", err)
	}
	var windows []Window
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 4)
		if len(parts) < 4 {
			continue
		}
		idx, _ := strconv.Atoi(parts[0])
		active := parts[2] == "1"
		panes, _ := strconv.Atoi(parts[3])
		windows = append(windows, Window{
			SessionName: sessionName,
			Index:       idx,
			Name:        parts[1],
			Active:      active,
			Panes:       panes,
		})
	}
	return windows, nil
}

// ListPanes returns all panes for a given session window.
func ListPanes(sessionName string, windowIndex int) ([]Pane, error) {
	target := fmt.Sprintf("%s:%d", sessionName, windowIndex)
	cmd := exec.Command("tmux", "list-panes", "-t", target, "-F",
		"#{pane_index}\t#{pane_active}\t#{pane_title}\t#{pane_current_path}\t#{pane_current_command}\t#{pane_width}\t#{pane_height}")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("tmux list-panes: %w", err)
	}
	var panes []Pane
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 7)
		if len(parts) < 7 {
			continue
		}
		idx, _ := strconv.Atoi(parts[0])
		active := parts[1] == "1"
		w, _ := strconv.Atoi(parts[5])
		h, _ := strconv.Atoi(parts[6])
		panes = append(panes, Pane{
			SessionName: sessionName,
			WindowIndex: windowIndex,
			Index:       idx,
			Active:      active,
			Title:       parts[2],
			CWD:         parts[3],
			Command:     parts[4],
			Width:       w,
			Height:      h,
		})
	}
	return panes, nil
}

// SwitchSession attaches or switches to a tmux session.
// If already inside tmux, uses switch-client; otherwise uses attach-session.
func SwitchSession(name string) error {
	if insideTmux() {
		cmd := exec.Command("tmux", "switch-client", "-t", name)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("switch to session %q: %s: %w", name, strings.TrimSpace(string(out)), err)
		}
		return nil
	}
	// Outside tmux - we can't attach from a TUI, so print instructions
	return fmt.Errorf("not inside tmux: run `tmux attach -t %s` to attach", name)
}

// SelectWindow selects a window in a session.
func SelectWindow(sessionName string, windowIndex int) error {
	target := fmt.Sprintf("%s:%d", sessionName, windowIndex)
	cmd := exec.Command("tmux", "select-window", "-t", target)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("select window %s: %s: %w", target, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// SelectPane selects a pane in a session window.
func SelectPane(sessionName string, windowIndex int, paneIndex int) error {
	target := fmt.Sprintf("%s:%d.%d", sessionName, windowIndex, paneIndex)
	cmd := exec.Command("tmux", "select-pane", "-t", target)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("select pane %s: %s: %w", target, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// RenameSession renames a tmux session.
func RenameSession(oldName, newName string) error {
	cmd := exec.Command("tmux", "rename-session", "-t", oldName, newName)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("rename session %q -> %q: %s: %w", oldName, newName, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// RenameWindow renames a tmux window.
func RenameWindow(sessionName string, windowIndex int, newName string) error {
	target := fmt.Sprintf("%s:%d", sessionName, windowIndex)
	cmd := exec.Command("tmux", "rename-window", "-t", target, newName)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("rename window %s -> %q: %s: %w", target, newName, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// NewSession creates a new tmux session.
func NewSession(name string) error {
	cmd := exec.Command("tmux", "new-session", "-d", "-s", name)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("new session %q: %s: %w", name, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// KillSession kills a tmux session.
func KillSession(name string) error {
	cmd := exec.Command("tmux", "kill-session", "-t", name)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("kill session %q: %s: %w", name, strings.TrimSpace(string(out)), err)
	}
	return nil
}

func insideTmux() bool {
	cmd := exec.Command("tmux", "display-message", "-p", "#{client_tty}")
	err := cmd.Run()
	return err == nil
}
