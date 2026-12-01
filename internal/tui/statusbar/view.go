package statusbar

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"traq-tui/internal/tui/textutil"
	"traq-tui/internal/tui/theme"
)

type State struct {
	ChannelName string
	Position    int
	Total       int
	FocusLabel  string
	Loading     bool
	Failed      bool
}

var (
	modeStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#151923")).Background(lipgloss.Color("#7AA2F7")).Bold(true)
	loadingModeStyle = modeStyle.Background(theme.LoadingStyle.GetForeground())
	errorModeStyle   = modeStyle.Background(theme.ErrorStyle.GetForeground())
	statusBarStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#C0CAF5")).Background(lipgloss.Color("#29334A"))
	focusLabelStyle  = statusBarStyle.Bold(true)
)

func View(state State, width, height int) string {
	if width <= 0 {
		return ""
	}
	mode, style := "NORMAL", modeStyle
	if state.Loading {
		mode, style = "LOADING", loadingModeStyle
	} else if state.Failed {
		style = errorModeStyle
	}
	right := ansi.Truncate(fmt.Sprintf("%d/%d | %dx%d", state.Position, state.Total, width, height), width, "")
	remaining := width - ansi.StringWidth(right)
	mode = ansi.Truncate(mode, remaining, "")
	remaining -= ansi.StringWidth(mode)

	label := " " + state.FocusLabel
	if ansi.StringWidth(label) > remaining {
		label = ""
	}
	remaining -= ansi.StringWidth(label)

	left := textutil.TruncateWithEllipsis(" | "+state.ChannelName, remaining)
	padding := remaining - ansi.StringWidth(left)
	return style.Render(mode) + focusLabelStyle.Render(label) +
		statusBarStyle.Render(left+strings.Repeat(" ", padding)+right)
}
