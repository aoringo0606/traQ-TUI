package tui

type Focus int

const (
	FocusChannel Focus = iota
	FocusMessage
)

func (m model) isMessagePaneVisible() bool {
	_, messageWidth := m.paneWidths()

	return messageWidth != 0
}

func (m *model) toggleFocus() {
	if !m.isMessagePaneVisible() {
		m.focus = FocusChannel
		return
	}

	switch m.focus {
	case FocusChannel:
		m.focus = FocusMessage

	case FocusMessage:
		m.focus = FocusChannel
	}
}

func (f Focus) statusLabel() string {
	if f == FocusMessage {
		return "[MESSAGE]"
	}
	return "[CHANNEL]"
}
