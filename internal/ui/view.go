package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.quitting {
		return ""
	}
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	// Modal overlays take over the screen
	if m.mode == ModeHelp {
		return m.renderHelp()
	}

	// Layout: [source tabs] | [item list] | [preview]
	// Calculate panel widths
	mainWidth := m.width
	previewWidth := mainWidth * 2 / 5
	listWidth := mainWidth - previewWidth - 4 // borders
	if listWidth < 30 {
		listWidth = 30
		previewWidth = mainWidth - listWidth - 4
	}

	contentHeight := m.height - 4 // status bar + title + borders

	// Build panels
	tabBar := m.renderSourceTabs()
	list := m.renderItemList(listWidth, contentHeight)
	preview := m.renderPreview(previewWidth, contentHeight)

	// Join the panels horizontally
	panels := lipgloss.JoinHorizontal(
		lipgloss.Top,
		list,
		preview,
	)

	// Status bar / mode bar
	statusBar := m.renderStatusBar()

	return lipgloss.JoinVertical(
		lipgloss.Left,
		tabBar,
		panels,
		statusBar,
	)
}

func (m Model) renderSourceTabs() string {
	var tabs []string

	for i, src := range m.sources {
		label := sourceLabel(src)
		if i == m.sourceIdx {
			style := lipgloss.NewStyle().
				Foreground(green).
				Background(currentBg).
				Bold(true).
				Padding(0, 2)
			tabs = append(tabs, style.Render(label))
		} else {
			style := lipgloss.NewStyle().
				Foreground(comment).
				Padding(0, 2)
			tabs = append(tabs, style.Render(label))
		}
	}

	if len(tabs) == 0 {
		return dimStyle.Render("  No sources available")
	}

	bar := lipgloss.JoinHorizontal(lipgloss.Center, tabs...)
	return lipgloss.NewStyle().
		Width(m.width).
		Background(bg).
		Render(bar)
}

func (m Model) renderItemList(width, height int) string {
	var b strings.Builder
	title := sourceLabel(m.currentSource())

	// Visible window
	visibleItems := height - 2
	if visibleItems < 1 {
		visibleItems = 1
	}

	// Adjust scroll offset
	offset := m.itemOff
	if m.itemIdx < offset {
		offset = m.itemIdx
	}
	if m.itemIdx >= offset+visibleItems {
		offset = m.itemIdx - visibleItems + 1
	}

	if len(m.items) == 0 {
		b.WriteString(dimStyle.Render("  No items found"))
		b.WriteString("\n")
		if m.currentSource() == SourceTmux {
			b.WriteString(dimStyle.Render("  Press 'n' to create a session"))
			b.WriteString("\n")
		}
	} else {
		end := offset + visibleItems
		if end > len(m.items) {
			end = len(m.items)
		}

		for i := offset; i < end; i++ {
			item := m.items[i]
			line := m.renderItem(item, i == m.itemIdx, width-4)
			b.WriteString(line)
			b.WriteString("\n")
		}
	}

	border := activePanelBorder
	content := b.String()

	return border.
		Width(width).
		Height(height).
		Render(
			panelTitleStyle.Render(fmt.Sprintf("╸%s╺", title)) + "\n" +
				content,
		)
}

func (m Model) renderItem(item Item, selected bool, maxWidth int) string {
	indent := strings.Repeat("  ", item.Depth)
	icon := m.itemIcon(item)

	label := item.Label
	desc := item.Description

	var indicators string
	if item.Active {
		indicators += activeIndicator.Render(" ●")
	}
	if item.Attached {
		indicators += attachedIndicator.Render(" ⬤")
	}

	text := fmt.Sprintf("%s%s %s", indent, icon, label)
	if desc != "" {
		text += dimStyle.Render(fmt.Sprintf("  %s", desc))
	}
	text += indicators

	// Truncate if needed
	if lipgloss.Width(text) > maxWidth {
		text = text[:maxWidth-1] + "…"
	}

	if selected {
		return selectedItemStyle.Width(maxWidth).Render(text)
	}
	return normalItemStyle.Width(maxWidth).Render(text)
}

func (m Model) itemIcon(item Item) string {
	switch item.Kind {
	case ItemWeztermWindow:
		return "🖥"
	case ItemWeztermTab:
		return "📑"
	case ItemWeztermPane:
		return "▫"
	case ItemTmuxSession:
		return "◆"
	case ItemTmuxWindow:
		return "├─"
	case ItemTmuxPane:
		return "│ "
	default:
		return "•"
	}
}

func (m Model) renderPreview(width, height int) string {
	var content string

	if m.itemIdx < len(m.items) {
		item := m.items[m.itemIdx]
		content = m.buildPreview(item, width-4)
	} else {
		content = dimStyle.Render("Select an item to preview")
	}

	border := panelBorder
	return border.
		Width(width).
		Height(height).
		Render(
			panelTitleStyle.Render("╸Preview╺") + "\n" +
				content,
		)
}

func (m Model) buildPreview(item Item, maxWidth int) string {
	var b strings.Builder

	switch item.Kind {
	case ItemTmuxSession:
		b.WriteString(sectionHeaderStyle.Render("Session"))
		b.WriteString("\n")
		b.WriteString(fmt.Sprintf("  Name:     %s\n", item.Label))
		b.WriteString(fmt.Sprintf("  Windows:  %s\n", item.Description))
		if item.Attached {
			b.WriteString(fmt.Sprintf("  Status:   %s\n", attachedIndicator.Render("attached")))
		} else {
			b.WriteString(fmt.Sprintf("  Status:   %s\n", dimStyle.Render("detached")))
		}
		b.WriteString("\n")
		if item.Detail != "" {
			b.WriteString(sectionHeaderStyle.Render("Windows"))
			b.WriteString("\n")
			b.WriteString(item.Detail)
		}

	case ItemTmuxWindow:
		b.WriteString(sectionHeaderStyle.Render("Window"))
		b.WriteString("\n")
		b.WriteString(fmt.Sprintf("  Session:  %s\n", item.TmuxSession))
		b.WriteString(fmt.Sprintf("  Name:     %s\n", item.Label))
		b.WriteString(fmt.Sprintf("  Index:    %d\n", item.TmuxWindowIndex))
		if item.Active {
			b.WriteString(fmt.Sprintf("  Status:   %s\n", activeIndicator.Render("active")))
		}
		b.WriteString(fmt.Sprintf("  Panes:    %s\n", item.Description))

	case ItemWeztermTab:
		b.WriteString(sectionHeaderStyle.Render("Tab"))
		b.WriteString("\n")
		b.WriteString(fmt.Sprintf("  Title:    %s\n", item.Label))
		b.WriteString(fmt.Sprintf("  Window:   %d\n", item.WeztermWinID))
		b.WriteString(fmt.Sprintf("  Tab ID:   %d\n", item.WeztermTabID))
		if item.Active {
			b.WriteString(fmt.Sprintf("  Status:   %s\n", activeIndicator.Render("active")))
		}
		if item.Detail != "" {
			b.WriteString("\n")
			b.WriteString(sectionHeaderStyle.Render("Panes"))
			b.WriteString("\n")
			b.WriteString(item.Detail)
		}

	default:
		b.WriteString(dimStyle.Render("No preview available"))
	}

	return b.String()
}

func (m Model) renderStatusBar() string {
	if m.mode == ModeRename {
		label := inputLabelStyle.Render("Rename: ")
		return lipgloss.NewStyle().
			Width(m.width).
			Background(lipgloss.Color("#44475A")).
			Render(label + m.textInput.View())
	}

	if m.mode == ModeNewSession {
		label := inputLabelStyle.Render("New session: ")
		return lipgloss.NewStyle().
			Width(m.width).
			Background(lipgloss.Color("#44475A")).
			Render(label + m.textInput.View())
	}

	if m.mode == ModeConfirm {
		return lipgloss.NewStyle().
			Width(m.width).
			Background(lipgloss.Color("#44475A")).
			Render(errorStyle.Render(m.confirmMsg))
	}

	if m.errMsg != "" {
		return lipgloss.NewStyle().
			Width(m.width).
			Background(lipgloss.Color("#44475A")).
			Render(errorStyle.Render("Error: " + m.errMsg))
	}

	if m.statusMsg != "" {
		return lipgloss.NewStyle().
			Width(m.width).
			Background(lipgloss.Color("#44475A")).
			Render(infoStyle.Render(m.statusMsg))
	}

	// Default keybinding hints
	keys := []struct{ key, desc string }{
		{"↑/k", "up"},
		{"↓/j", "down"},
		{"⏎/l", "switch"},
		{"r", "rename"},
		{"tab", "source"},
		{"?", "help"},
		{"q", "quit"},
	}
	if m.currentSource() == SourceTmux {
		keys = append(keys[:6],
			struct{ key, desc string }{"n", "new"},
			struct{ key, desc string }{"d", "kill"},
			struct{ key, desc string }{"?", "help"},
			struct{ key, desc string }{"q", "quit"},
		)
	}

	var parts []string
	for _, k := range keys {
		parts = append(parts,
			statusKeyStyle.Render(k.key)+statusDescStyle.Render(" "+k.desc),
		)
	}

	bar := strings.Join(parts, statusDescStyle.Render("  "))
	return statusBarStyle.Width(m.width).Render(bar)
}

func (m Model) renderHelp() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(helpTitleStyle.Render("  WezTerm Switcher - Keyboard Shortcuts"))
	b.WriteString("\n\n")

	sections := []struct {
		title string
		keys  []struct{ key, desc string }
	}{
		{
			title: "Navigation",
			keys: []struct{ key, desc string }{
				{"j / ↓", "Move cursor down"},
				{"k / ↑", "Move cursor up"},
				{"g", "Go to first item"},
				{"G", "Go to last item"},
				{"Tab", "Next source (WezTerm/tmux)"},
				{"Shift+Tab", "Previous source"},
			},
		},
		{
			title: "Actions",
			keys: []struct{ key, desc string }{
				{"Enter / l", "Switch to selected item"},
				{"r", "Rename selected item"},
				{"R", "Refresh data"},
				{"e", "Expand/collapse item"},
			},
		},
		{
			title: "Tmux",
			keys: []struct{ key, desc string }{
				{"n", "Create new tmux session"},
				{"d / x", "Kill tmux session"},
			},
		},
		{
			title: "General",
			keys: []struct{ key, desc string }{
				{"?", "Toggle this help"},
				{"q / Ctrl+C", "Quit"},
			},
		},
	}

	for _, section := range sections {
		b.WriteString(sectionHeaderStyle.Render("  " + section.title))
		b.WriteString("\n")
		for _, k := range section.keys {
			b.WriteString("    ")
			b.WriteString(helpKeyStyle.Render(k.key))
			b.WriteString(helpDescStyle.Render(k.desc))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	b.WriteString(dimStyle.Render("  Press ? or Esc to close"))
	b.WriteString("\n")

	// Center on screen
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(purple).
		Padding(1, 2).
		Width(60).
		Render(b.String())

	return lipgloss.Place(m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		box)
}

func sourceLabel(src Source) string {
	switch src {
	case SourceWezterm:
		return "WezTerm"
	case SourceTmux:
		return "tmux"
	default:
		return "Unknown"
	}
}
