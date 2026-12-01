package channel

import "github.com/traPtitech/go-traq"

type Action int

const (
	NoAction Action = iota
	OpenSelected
	Reload
)

func (m *Model) OpenAt(index int) (traq.Channel, bool) {
	if index < 0 || index >= len(m.Channels) {
		return traq.Channel{}, false
	}

	m.Open = index
	return m.Channels[index], true
}

func (m *Model) Replace(channels []traq.Channel) {
	opened, _ := m.Opened()
	m.Channels = channels
	m.Paths = NewPaths(channels)
	m.Cursor = max(0, min(m.Cursor, len(channels)-1))
	m.Open = 0
	for i, ch := range channels {
		if ch.Id == opened.Id {
			m.Open = i
			break
		}
	}
}

func (m *Model) AdjustScroll(bodyHeight int) {
	if len(m.Channels) == 0 || bodyHeight <= 0 {
		m.Offset = 0
		return
	}

	if m.Cursor < m.Offset {
		m.Offset = m.Cursor
	}
	if m.Cursor >= m.Offset+bodyHeight {
		m.Offset = m.Cursor - bodyHeight + 1
	}
	m.Offset = min(m.Offset, max(0, len(m.Channels)-bodyHeight))
}

func (m *Model) scroll(delta, bodyHeight int) {
	if len(m.Channels) == 0 || bodyHeight <= 0 {
		return
	}

	m.Cursor += delta
	m.Cursor = max(0, m.Cursor)
	m.Cursor = min(len(m.Channels)-1, m.Cursor)

	m.Offset += delta
	m.Offset = max(0, m.Offset)
}

func (m *Model) HandleKey(key string, bodyHeight int) Action {
	switch key {
	case "j", "down":
		if len(m.Channels) == 0 {
			break
		}

		if m.Cursor < len(m.Channels)-1 {
			m.Cursor++
		} else {
			m.Cursor = 0
		}

	case "k", "up":
		if len(m.Channels) == 0 {
			break
		}

		if m.Cursor > 0 {
			m.Cursor--
		} else {
			m.Cursor = len(m.Channels) - 1
		}

	case "ctrl+d":
		m.scroll(max(1, bodyHeight/2), bodyHeight)

	case "ctrl+u":
		m.scroll(-max(1, bodyHeight/2), bodyHeight)

	case "ctrl+f":
		m.scroll(bodyHeight, bodyHeight)

	case "ctrl+b":
		m.scroll(-bodyHeight, bodyHeight)

	case "G":
		if len(m.Channels) == 0 {
			break
		}

		m.Cursor = len(m.Channels) - 1

	case "g":
		if len(m.Channels) == 0 {
			break
		}

		m.Cursor = 0

	case "enter":
		return OpenSelected

	case "r":
		if !m.Loading {
			m.Loading = true
			return Reload
		}
	}
	return NoAction
}
