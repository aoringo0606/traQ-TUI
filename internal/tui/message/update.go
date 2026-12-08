package message

import "traq-tui/internal/tui/theme"

func messageMaxOffset(totalLines, bodyHeight int) int {
	if bodyHeight <= 0 {
		return 0
	}
	return max(0, totalLines-bodyHeight)
}

func clampOffset(offset, maxOffset int) int {
	return min(max(0, offset), maxOffset)
}

func (m Model) ScrollBounds(messageWidth, paneHeight int, channelOpen bool) (int, int) {
	frameWidth, frameHeight := theme.PaneStyle.GetFrameSize()
	contentWidth := messageWidth - frameWidth
	bodyHeight := max(0, paneHeight-frameHeight-2)
	if contentWidth <= 0 || bodyHeight <= 0 {
		return 0, 0
	}
	return bodyHeight, messageMaxOffset(len(m.lines(channelOpen, contentWidth)), bodyHeight)
}

func (m *Model) Resize(messageWidth, paneHeight int, channelOpen bool) {
	if bodyHeight, maxOffset := m.ScrollBounds(messageWidth, paneHeight, channelOpen); bodyHeight > 0 {
		m.Offset = clampOffset(m.Offset, maxOffset)
	}
}

func (m *Model) scroll(delta int) {
	m.Cursor += delta
	m.Cursor = max(0, m.Cursor)
	m.Cursor = min(max(0, len(m.Messages)-1), m.Cursor)
}

func (m *Model) HandleKey(key string, messageWidth, paneHeight int, channelOpen bool) {
	bodyHeight, maxOffset := m.ScrollBounds(messageWidth, paneHeight, channelOpen)
	if bodyHeight <= 0 {
		return
	}
	m.Offset = clampOffset(m.Offset, maxOffset)
	switch key {
	case "j", "down":
		m.scroll(-1)
	case "k", "up":
		m.scroll(1)
	case "ctrl+d":
		m.Offset -= max(1, bodyHeight/2)
	case "ctrl+u":
		m.Offset += max(1, bodyHeight/2)
	case "ctrl+f":
		m.Offset -= bodyHeight
	case "ctrl+b":
		m.Offset += bodyHeight
	case "g":
		m.Offset = maxOffset
	case "G":
		m.Offset = 0
	}
	m.Offset = clampOffset(m.Offset, maxOffset)
}
