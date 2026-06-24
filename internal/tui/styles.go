package tui

import "charm.land/lipgloss/v2"

var (
	TitleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#BFFFD1"))
	CursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#5FED83"))
	HelpStyle   = lipgloss.NewStyle().Faint(true)
)
