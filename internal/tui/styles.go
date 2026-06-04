package tui

import "charm.land/lipgloss/v2"

var (
	// Colors
	colPrimary   = lipgloss.Color("#7C3AED")
	colSecondary = lipgloss.Color("#6B7280")
	colAccent    = lipgloss.Color("#10B981")
	colWarning   = lipgloss.Color("#F59E0B")
	colBg        = lipgloss.Color("#1A1B26")
	colSurface   = lipgloss.Color("#24283B")
	colText      = lipgloss.Color("#A9B1D6")
	colDim       = lipgloss.Color("#565F89")
	colHighlight = lipgloss.Color("#3B4261")
	colSelected  = lipgloss.Color("#2A3B5C")

	// Panels
	leftPanel = lipgloss.NewStyle().
			Width(leftWidth).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colSecondary)
	rightPanel = lipgloss.NewStyle().
			Width(rightWidth).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colSecondary)

	// Header
	headerStyle = lipgloss.NewStyle().
			Background(colPrimary).
			Foreground(lipgloss.Color("#FFF")).
			Padding(0, 1).
			Bold(true)

	// Search bar
	searchStyle = lipgloss.NewStyle().
			Background(colSurface).
			Foreground(colText).
			Padding(0, 1).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colPrimary)

	// Detail view
	detailTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colText).
			Padding(0, 1)
	detailLabel = lipgloss.NewStyle().
			Foreground(colDim).
			Width(18).
			Align(lipgloss.Right)
	detailValue = lipgloss.NewStyle().
			Foreground(colText).
			Padding(0, 0, 0, 1)
	detailSection = lipgloss.NewStyle().
			Bold(true).
			Foreground(colPrimary).
			MarginTop(1).
			Padding(0, 1)
	detailSkill = lipgloss.NewStyle().
			Foreground(colAccent).
			Padding(0, 0, 0, 2)

	// Status bar
	statusStyle = lipgloss.NewStyle().
			Background(colSurface).
			Foreground(colDim).
			Padding(0, 1).
			Width(statusWidth)
	statusInfo = lipgloss.NewStyle().
			Foreground(colText).Background(colSurface)
	statusPage = lipgloss.NewStyle().
			Foreground(colPrimary).Background(colSurface)

	// List delegate
	selectedTitle = lipgloss.NewStyle().
			Background(colSelected).
			Foreground(colText).
			Bold(true).
			Padding(0, 0, 0, 1)
	selectedDesc = lipgloss.NewStyle().
			Background(colSelected).
			Foreground(colDim).
			Padding(0, 0, 0, 1)
	normalTitle = lipgloss.NewStyle().
			Foreground(colText).
			Padding(0, 0, 0, 1)
	normalDesc = lipgloss.NewStyle().
			Foreground(colDim).
			Padding(0, 0, 0, 1)

	// Help overlay
	helpBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colPrimary).
			Padding(1, 2).
			Width(44)

	// Error
	errStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444")).
			Bold(true).
			Padding(1)

	// Layout
	leftRatio = 40
	leftWidth  int
	rightWidth int
	statusWidth int
)

func setWidths(total int) {
	leftWidth = total * leftRatio / 100
	if leftWidth < 30 {
		leftWidth = 30
	}
	rightWidth = total - leftWidth - 4
	if rightWidth < 30 {
		rightWidth = 30
	}
	statusWidth = total - 2
	leftPanel = leftPanel.Width(leftWidth - 2)
	rightPanel = rightPanel.Width(rightWidth - 2)
}
