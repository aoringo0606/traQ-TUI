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

func (m model) paneWidths() (int, int) {
	channelWidth := max(20, m.width/3)
	messageWidth := max(20, m.width-channelWidth)

	if m.width < 40 {
		channelWidth = m.width
		messageWidth = 0
	}

	return channelWidth, messageWidth
}

func (m model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true

	// 描画可能なサイズか確認
	if m.width < 12 || m.channelBodyHeight() <= 0 {
		return v
	}

	// 各ペインのサイズ
	channelWidth, messageWidth := m.paneWidths()
	paneHeight := m.height - 1

	// 各ペインの生成
	channelPane := m.channelPane.View(m.paneStyle(FocusChannel), channelWidth, paneHeight)

	body := channelPane

	if messageWidth > 0 {
		channel, opened := m.channelPane.Opened()
		messagePane := m.messagePane.View(m.paneStyle(FocusMessage), messageWidth, paneHeight, m.channelPane.Paths[channel.Id], opened)

		// 左右のペインを結合
		body = lipgloss.JoinHorizontal(
			lipgloss.Top,
			channelPane,
			messagePane,
		)
	}

	// ステータスバーを結合
	screen := lipgloss.JoinVertical(
		lipgloss.Left,
		body,
		statusbar.View(m.statusBarState(), m.width, m.height),
	)

	v.SetContent(screen)

	return v
}
