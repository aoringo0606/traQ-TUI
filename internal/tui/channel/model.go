package channel

import "traq-tui/internal/traq"

type Model struct {
	Channels []traq.Channel
	Cursor   int
	Open     int
	Offset   int
	Loading  bool
	Err      error
}

func (m Model) Opened() (traq.Channel, bool) {
	if len(m.Channels) == 0 {
		return traq.Channel{}, false
	}
	return m.Channels[m.Open], true
}
