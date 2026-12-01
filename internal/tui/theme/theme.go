package theme

import "charm.land/lipgloss/v2"

var (
	TitleStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#7AA2F7")).Bold(true)
	LoadingStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#E0AF68"))
	ErrorStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#F7768E"))
	PaneStyle          = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	FocusedPaneStyle   = PaneStyle.BorderForeground(lipgloss.Color("#7AA2F7"))
	UnfocusedPaneStyle = PaneStyle.BorderForeground(lipgloss.Color("#414868"))
)
