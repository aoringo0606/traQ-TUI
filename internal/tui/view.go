package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"traq-tui/internal/tui/statusbar"
	"traq-tui/internal/tui/theme"
)

func (m model) statusBarState() statusbar.State {
	pane := m.channelPane
	state := statusbar.State{
		ChannelName: "No channels",
		Total:       pane.VisibleCount(),
		FocusLabel:  m.focus.statusLabel(),
		Loading:     pane.Loading,
		Failed:      pane.Err != nil,
	}
	if opened, ok := pane.Opened(); ok {
		state.ChannelName = pane.Paths[opened.Id]
	}
	if state.Total > 0 {
		state.Position = pane.Cursor + 1
	}
	return state
}

func (m model) paneStyle(focus Focus) lipgloss.Style {
	style := theme.UnfocusedPaneStyle

	if focus == m.focus {
		style = theme.FocusedPaneStyle
	}

	return style
}

func (m model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true

	layout := m.layout
	if layout.width < 12 || layout.bodyHeight <= 0 {
		return v
	}

	channelPane := m.paneStyle(FocusChannel).
		Width(layout.channelWidth).
		Height(layout.paneHeight).
		Render(m.channelPane.View(layout.channelContentWidth, layout.bodyHeight))

	body := channelPane
	if layout.messageWidth > 0 {
		channel, opened := m.channelPane.Opened()
		messagePane := m.paneStyle(FocusMessage).
			Width(layout.messageWidth).
			Height(layout.paneHeight).
			Render(m.messagePane.View(layout.messageContentWidth, layout.bodyHeight, m.channelPane.Paths[channel.Id], opened))

		body = lipgloss.JoinHorizontal(lipgloss.Top, channelPane, messagePane)
	}

	screen := lipgloss.JoinVertical(
		lipgloss.Left,
		body,
		statusbar.View(m.statusBarState(), layout.width, layout.height),
	)

	v.SetContent(screen)
	return v
}
