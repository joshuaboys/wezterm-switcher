package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	purple    = lipgloss.Color("#BD93F9")
	cyan      = lipgloss.Color("#8BE9FD")
	green     = lipgloss.Color("#50FA7B")
	pink      = lipgloss.Color("#FF79C6")
	yellow    = lipgloss.Color("#F1FA8C")
	red       = lipgloss.Color("#FF5555")
	orange    = lipgloss.Color("#FFB86C")
	white     = lipgloss.Color("#F8F8F2")
	comment   = lipgloss.Color("#6272A4")
	bg        = lipgloss.Color("#282A36")
	currentBg = lipgloss.Color("#44475A")

	// Panel styles
	panelBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(comment)

	activePanelBorder = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(purple)

	// Title styles
	panelTitleStyle = lipgloss.NewStyle().
			Foreground(purple).
			Bold(true).
			Padding(0, 1)

	// Item styles
	normalItemStyle = lipgloss.NewStyle().
			Foreground(white).
			Padding(0, 1)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(green).
				Background(currentBg).
				Bold(true).
				Padding(0, 1)

	activeIndicator = lipgloss.NewStyle().
			Foreground(green).
			Bold(true)

	attachedIndicator = lipgloss.NewStyle().
				Foreground(cyan).
				Bold(true)

	dimStyle = lipgloss.NewStyle().
			Foreground(comment)

	// Status bar
	statusBarStyle = lipgloss.NewStyle().
			Foreground(white).
			Background(lipgloss.Color("#44475A")).
			Padding(0, 1)

	statusKeyStyle = lipgloss.NewStyle().
			Foreground(yellow).
			Background(lipgloss.Color("#44475A")).
			Bold(true)

	statusDescStyle = lipgloss.NewStyle().
			Foreground(white).
			Background(lipgloss.Color("#44475A"))

	// Section headers
	sectionHeaderStyle = lipgloss.NewStyle().
				Foreground(cyan).
				Bold(true).
				Padding(0, 1)

	// Error / info messages
	errorStyle = lipgloss.NewStyle().
			Foreground(red).
			Bold(true).
			Padding(0, 1)

	infoStyle = lipgloss.NewStyle().
			Foreground(cyan).
			Padding(0, 1)

	// Input field
	inputLabelStyle = lipgloss.NewStyle().
			Foreground(pink).
			Bold(true)

	// Help overlay
	helpTitleStyle = lipgloss.NewStyle().
			Foreground(purple).
			Bold(true).
			Underline(true)

	helpKeyStyle = lipgloss.NewStyle().
			Foreground(yellow).
			Bold(true).
			Width(14)

	helpDescStyle = lipgloss.NewStyle().
			Foreground(white)
)
