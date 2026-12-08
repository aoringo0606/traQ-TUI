package tui

type Focus int

const (
	FocusChannel Focus = iota
	FocusMessage
)

func (m *model) toggleFocus() {
	if m.layout.messageWidth == 0 {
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
