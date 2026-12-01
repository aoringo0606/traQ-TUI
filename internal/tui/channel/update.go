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

func (m Model) VisibleCount() int {
	return len(m.rows)
}

func (m Model) SelectedIndex() int {
	if m.Cursor >= len(m.rows) {
		return -1
	}
	return m.rows[m.Cursor].index
}

func (m *Model) AdjustScroll(bodyHeight int) {
	if len(m.rows) == 0 || bodyHeight <= 0 {
		m.Offset = 0
		return
	}

	if m.Cursor < m.Offset {
		m.Offset = m.Cursor
	}
	if m.Cursor >= m.Offset+bodyHeight {
		m.Offset = m.Cursor - bodyHeight + 1
	}
	m.Offset = min(m.Offset, max(0, len(m.rows)-bodyHeight))
}

func (m *Model) scroll(delta, bodyHeight int) {
	if len(m.rows) == 0 || bodyHeight <= 0 {
		return
	}

	m.Cursor += delta
	m.Cursor = max(0, m.Cursor)
	m.Cursor = min(len(m.rows)-1, m.Cursor)

	m.Offset += delta
	m.Offset = max(0, m.Offset)
}

func (m *Model) HandleKey(key string, bodyHeight int) Action {
	switch key {
	case "j", "down":
		if len(m.rows) == 0 {
			break
		}

		if m.Cursor < len(m.rows)-1 {
			m.Cursor++
		} else {
			m.Cursor = 0
		}

	case "k", "up":
		if len(m.rows) == 0 {
			break
		}

		if m.Cursor > 0 {
			m.Cursor--
		} else {
			m.Cursor = len(m.rows) - 1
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
		if len(m.rows) == 0 {
			break
		}

		m.Cursor = len(m.rows) - 1

	case "g":
		if len(m.rows) == 0 {
			break
		}

		m.Cursor = 0

	case "right", "l":
		m.setExpanded(true)

	case "left", "h":
		m.setExpanded(false)

	case "enter":
		if index := m.SelectedIndex(); index >= 0 {
			m.setExpanded(!m.expanded[m.Channels[index].Id])
		}

		return OpenSelected

	case "r":
		if !m.Loading {
			m.Loading = true
			return Reload
		}
	}
	return NoAction
}
