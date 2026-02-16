package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/joshuaboys/wezterm-switcher/internal/tmux"
	"github.com/joshuaboys/wezterm-switcher/internal/wezterm"
)

// Panel identifies which panel is active.
type Panel int

const (
	PanelSources Panel = iota
	PanelItems
	PanelPreview
)

// Source identifies a source category in the left panel.
type Source int

const (
	SourceWezterm Source = iota
	SourceTmux
)

// ItemKind identifies what type of item is selected.
type ItemKind int

const (
	ItemWeztermWindow ItemKind = iota
	ItemWeztermTab
	ItemWeztermPane
	ItemTmuxSession
	ItemTmuxWindow
	ItemTmuxPane
)

// Item is a generic entry in the middle panel.
type Item struct {
	Kind        ItemKind
	Label       string
	Description string
	Active      bool
	Attached    bool

	// WezTerm fields
	WeztermPaneID int
	WeztermTabID  int
	WeztermWinID  int

	// Tmux fields
	TmuxSession     string
	TmuxWindowIndex int
	TmuxPaneIndex   int

	// Detail / preview text
	Detail string

	// Children for expandable items
	Children []Item
	Expanded bool
	Depth    int
}

// Mode tracks UI mode.
type Mode int

const (
	ModeNormal Mode = iota
	ModeRename
	ModeHelp
	ModeConfirm
	ModeNewSession
)

// Model is the top-level Bubble Tea model.
type Model struct {
	// Layout
	width  int
	height int

	// Panels
	activePanel Panel
	sources     []Source
	sourceIdx   int

	// Items
	items   []Item
	itemIdx int
	itemOff int // scroll offset

	// WezTerm data
	weztermAvailable bool
	weztermPanes     []wezterm.Pane
	weztermWindows   []wezterm.Window

	// Tmux data
	tmuxAvailable bool
	tmuxRunning   bool
	tmuxSessions  []tmux.Session
	tmuxWindows   map[string][]tmux.Window // keyed by session name
	tmuxPanes     map[string][]tmux.Pane   // keyed by "session:windowIdx"

	// Mode
	mode       Mode
	textInput  textinput.Model
	confirmMsg string
	confirmFn  func() tea.Cmd

	// Status
	statusMsg string
	errMsg    string

	// Quit signal
	quitting bool
}

// InitialModel creates the starting model.
func InitialModel() Model {
	ti := textinput.New()
	ti.CharLimit = 64
	ti.Prompt = "> "

	m := Model{
		activePanel: PanelItems,
		sources:     []Source{},
		tmuxWindows: map[string][]tmux.Window{},
		tmuxPanes:   map[string][]tmux.Pane{},
		textInput:   ti,
	}

	// Detect available sources
	if wezterm.Available() {
		m.weztermAvailable = true
		m.sources = append(m.sources, SourceWezterm)
	}
	if tmux.Available() {
		m.tmuxAvailable = true
		if tmux.ServerRunning() {
			m.tmuxRunning = true
		}
		m.sources = append(m.sources, SourceTmux)
	}

	if len(m.sources) > 0 {
		// Default to first available source with data; prefer tmux if running
		for i, s := range m.sources {
			if s == SourceTmux && m.tmuxRunning {
				m.sourceIdx = i
				break
			}
		}
	}

	return m
}

// refreshMsg is sent after data reload.
type refreshMsg struct{}

// errMsg is sent on errors.
type errMsgType struct{ err error }

func (e errMsgType) Error() string { return e.err.Error() }

func (m Model) Init() tea.Cmd {
	return m.refreshData
}

func (m *Model) refreshData() tea.Msg {
	if m.weztermAvailable {
		panes, err := wezterm.ListPanes()
		if err == nil {
			m.weztermPanes = panes
			m.weztermWindows = wezterm.GroupByWindow(panes)
		}
	}
	if m.tmuxAvailable && m.tmuxRunning {
		sessions, err := tmux.ListSessions()
		if err == nil {
			m.tmuxSessions = sessions
			for _, s := range sessions {
				wins, err := tmux.ListWindows(s.Name)
				if err == nil {
					m.tmuxWindows[s.Name] = wins
				}
			}
		}
	} else if m.tmuxAvailable {
		// Re-check if tmux server started
		if tmux.ServerRunning() {
			m.tmuxRunning = true
			sessions, err := tmux.ListSessions()
			if err == nil {
				m.tmuxSessions = sessions
			}
		}
	}
	return refreshMsg{}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case refreshMsg:
		m.buildItems()
		m.errMsg = ""
		return m, nil

	case errMsgType:
		m.errMsg = msg.Error()
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	if m.mode == ModeRename || m.mode == ModeNewSession {
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Global keys
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	}

	// Mode-specific handling
	switch m.mode {
	case ModeHelp:
		switch msg.String() {
		case "?", "esc", "q", "enter":
			m.mode = ModeNormal
		}
		return m, nil

	case ModeConfirm:
		switch msg.String() {
		case "y", "Y":
			m.mode = ModeNormal
			if m.confirmFn != nil {
				return m, m.confirmFn()
			}
		case "n", "N", "esc":
			m.mode = ModeNormal
			m.confirmMsg = ""
		}
		return m, nil

	case ModeRename:
		switch msg.String() {
		case "enter":
			return m, m.executeRename()
		case "esc":
			m.mode = ModeNormal
			m.textInput.Blur()
		default:
			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			return m, cmd
		}
		return m, nil

	case ModeNewSession:
		switch msg.String() {
		case "enter":
			return m, m.executeNewSession()
		case "esc":
			m.mode = ModeNormal
			m.textInput.Blur()
		default:
			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			return m, cmd
		}
		return m, nil
	}

	// Normal mode
	switch msg.String() {
	case "q":
		m.quitting = true
		return m, tea.Quit

	case "?":
		m.mode = ModeHelp
		return m, nil

	case "j", "down":
		m.moveDown()
	case "k", "up":
		m.moveUp()

	case "tab":
		m.nextSource()
		return m, m.refreshData
	case "shift+tab":
		m.prevSource()
		return m, m.refreshData

	case "enter", "l", "right":
		return m, m.switchToSelected()

	case "r":
		m.startRename()
		return m, nil

	case "R":
		return m, m.refreshData

	case "n":
		if m.currentSource() == SourceTmux {
			m.startNewSession()
		}
		return m, nil

	case "d", "x":
		if m.currentSource() == SourceTmux {
			m.confirmDelete()
		}
		return m, nil

	case "e":
		m.toggleExpand()
		return m, nil

	case "g":
		m.itemIdx = 0
		m.itemOff = 0
	case "G":
		if len(m.items) > 0 {
			m.itemIdx = len(m.items) - 1
		}
	}

	return m, nil
}

func (m *Model) currentSource() Source {
	if len(m.sources) == 0 {
		return SourceTmux
	}
	return m.sources[m.sourceIdx]
}

func (m *Model) nextSource() {
	if len(m.sources) > 1 {
		m.sourceIdx = (m.sourceIdx + 1) % len(m.sources)
		m.itemIdx = 0
		m.itemOff = 0
	}
}

func (m *Model) prevSource() {
	if len(m.sources) > 1 {
		m.sourceIdx--
		if m.sourceIdx < 0 {
			m.sourceIdx = len(m.sources) - 1
		}
		m.itemIdx = 0
		m.itemOff = 0
	}
}

func (m *Model) moveDown() {
	if m.itemIdx < len(m.items)-1 {
		m.itemIdx++
	}
}

func (m *Model) moveUp() {
	if m.itemIdx > 0 {
		m.itemIdx--
	}
}

func (m *Model) toggleExpand() {
	if m.itemIdx < len(m.items) {
		item := &m.items[m.itemIdx]
		item.Expanded = !item.Expanded
		m.buildItems()
	}
}

func (m *Model) buildItems() {
	m.items = nil
	src := m.currentSource()

	switch src {
	case SourceWezterm:
		m.buildWeztermItems()
	case SourceTmux:
		m.buildTmuxItems()
	}

	if m.itemIdx >= len(m.items) {
		m.itemIdx = len(m.items) - 1
	}
	if m.itemIdx < 0 {
		m.itemIdx = 0
	}
}

func (m *Model) buildWeztermItems() {
	for _, w := range m.weztermWindows {
		for _, t := range w.Tabs {
			label := t.Title
			if label == "" {
				label = fmt.Sprintf("Tab %d", t.ID)
			}
			desc := fmt.Sprintf("Window %d • %d panes", w.ID, len(t.Panes))
			active := false
			paneID := 0
			if len(t.Panes) > 0 {
				paneID = t.Panes[0].PaneID
				for _, p := range t.Panes {
					if p.IsActive {
						active = true
						paneID = p.PaneID
					}
				}
			}

			detail := ""
			for _, p := range t.Panes {
				marker := "  "
				if p.IsActive {
					marker = "▸ "
				}
				detail += fmt.Sprintf("%sPane %d: %s (%s)\n", marker, p.PaneID, p.Title, p.CWD)
			}

			m.items = append(m.items, Item{
				Kind:          ItemWeztermTab,
				Label:         label,
				Description:   desc,
				Active:        active,
				WeztermPaneID: paneID,
				WeztermTabID:  t.ID,
				WeztermWinID:  w.ID,
				Detail:        detail,
			})
		}
	}
}

func (m *Model) buildTmuxItems() {
	for _, s := range m.tmuxSessions {
		desc := fmt.Sprintf("%d windows", s.Windows)
		if s.Attached {
			desc += " (attached)"
		}

		detail := ""
		if wins, ok := m.tmuxWindows[s.Name]; ok {
			for _, w := range wins {
				marker := "  "
				if w.Active {
					marker = "▸ "
				}
				detail += fmt.Sprintf("%s%d: %s (%d panes)\n", marker, w.Index, w.Name, w.Panes)
			}
		}

		m.items = append(m.items, Item{
			Kind:        ItemTmuxSession,
			Label:       s.Name,
			Description: desc,
			Active:      false,
			Attached:    s.Attached,
			TmuxSession: s.Name,
			Detail:      detail,
		})

		// If we have windows for this session, show them indented
		if wins, ok := m.tmuxWindows[s.Name]; ok {
			for _, w := range wins {
				wDesc := fmt.Sprintf("%d panes", w.Panes)
				m.items = append(m.items, Item{
					Kind:            ItemTmuxWindow,
					Label:           w.Name,
					Description:     wDesc,
					Active:          w.Active,
					TmuxSession:     s.Name,
					TmuxWindowIndex: w.Index,
					Depth:           1,
				})
			}
		}
	}
}

func (m *Model) switchToSelected() tea.Cmd {
	if m.itemIdx >= len(m.items) {
		return nil
	}
	item := m.items[m.itemIdx]

	switch item.Kind {
	case ItemWeztermTab:
		return func() tea.Msg {
			if err := wezterm.ActivateTab(item.WeztermTabID, item.WeztermPaneID); err != nil {
				return errMsgType{err}
			}
			m.statusMsg = fmt.Sprintf("Switched to tab %q", item.Label)
			return refreshMsg{}
		}

	case ItemWeztermPane:
		return func() tea.Msg {
			if err := wezterm.ActivatePane(item.WeztermPaneID); err != nil {
				return errMsgType{err}
			}
			m.statusMsg = fmt.Sprintf("Switched to pane %d", item.WeztermPaneID)
			return refreshMsg{}
		}

	case ItemTmuxSession:
		return func() tea.Msg {
			if err := tmux.SwitchSession(item.TmuxSession); err != nil {
				return errMsgType{err}
			}
			m.statusMsg = fmt.Sprintf("Switched to session %q", item.TmuxSession)
			return refreshMsg{}
		}

	case ItemTmuxWindow:
		return func() tea.Msg {
			// Switch to the session first, then select the window
			_ = tmux.SwitchSession(item.TmuxSession)
			if err := tmux.SelectWindow(item.TmuxSession, item.TmuxWindowIndex); err != nil {
				return errMsgType{err}
			}
			m.statusMsg = fmt.Sprintf("Switched to window %q", item.Label)
			return refreshMsg{}
		}
	}

	return nil
}

func (m *Model) startRename() {
	if m.itemIdx >= len(m.items) {
		return
	}
	item := m.items[m.itemIdx]

	switch item.Kind {
	case ItemWeztermTab, ItemTmuxSession, ItemTmuxWindow:
		m.mode = ModeRename
		m.textInput.SetValue(item.Label)
		m.textInput.Focus()
		m.textInput.CursorEnd()
	}
}

func (m *Model) executeRename() tea.Cmd {
	newName := strings.TrimSpace(m.textInput.Value())
	if newName == "" {
		m.mode = ModeNormal
		m.textInput.Blur()
		return nil
	}

	item := m.items[m.itemIdx]
	m.mode = ModeNormal
	m.textInput.Blur()

	return func() tea.Msg {
		var err error
		switch item.Kind {
		case ItemTmuxSession:
			err = tmux.RenameSession(item.TmuxSession, newName)
		case ItemTmuxWindow:
			err = tmux.RenameWindow(item.TmuxSession, item.TmuxWindowIndex, newName)
		case ItemWeztermTab:
			err = wezterm.RenameTab(item.WeztermPaneID, newName)
		}
		if err != nil {
			return errMsgType{err}
		}
		m.statusMsg = fmt.Sprintf("Renamed to %q", newName)
		return m.refreshData()
	}
}

func (m *Model) startNewSession() {
	m.mode = ModeNewSession
	m.textInput.SetValue("")
	m.textInput.Placeholder = "new-session-name"
	m.textInput.Focus()
}

func (m *Model) executeNewSession() tea.Cmd {
	name := strings.TrimSpace(m.textInput.Value())
	if name == "" {
		m.mode = ModeNormal
		m.textInput.Blur()
		return nil
	}

	m.mode = ModeNormal
	m.textInput.Blur()

	return func() tea.Msg {
		if err := tmux.NewSession(name); err != nil {
			return errMsgType{err}
		}
		m.statusMsg = fmt.Sprintf("Created session %q", name)
		return m.refreshData()
	}
}

func (m *Model) confirmDelete() {
	if m.itemIdx >= len(m.items) {
		return
	}
	item := m.items[m.itemIdx]
	if item.Kind != ItemTmuxSession {
		return
	}

	m.mode = ModeConfirm
	m.confirmMsg = fmt.Sprintf("Kill session %q? (y/n)", item.TmuxSession)
	sessionName := item.TmuxSession
	m.confirmFn = func() tea.Cmd {
		return func() tea.Msg {
			if err := tmux.KillSession(sessionName); err != nil {
				return errMsgType{err}
			}
			m.statusMsg = fmt.Sprintf("Killed session %q", sessionName)
			return m.refreshData()
		}
	}
}
