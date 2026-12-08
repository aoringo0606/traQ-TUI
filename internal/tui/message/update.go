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

func bodySize(messageWidth, paneHeight int) (int, int) {
	frameWidth, frameHeight := theme.PaneStyle.GetFrameSize()
	return messageWidth - frameWidth, paneHeight - frameHeight - 2
}

func (m *Model) Resize(messageWidth, paneHeight int, channelOpen bool) {
	contentWidth, bodyHeight := bodySize(messageWidth, paneHeight)
	if contentWidth > 0 && bodyHeight > 0 {
		lines, _ := m.lines(channelOpen, contentWidth)
		m.Offset = clampOffset(m.Offset, messageMaxOffset(len(lines), bodyHeight))
	}
}

func (m *Model) moveCursor(delta int) {
	m.Cursor += delta
	m.Cursor = max(0, m.Cursor)
	m.Cursor = min(max(0, len(m.Messages)-1), m.Cursor)
}

func (m *Model) HandleKey(key string, messageWidth, paneHeight int, channelOpen bool) {
	contentWidth, bodyHeight := bodySize(messageWidth, paneHeight)
	if contentWidth <= 0 || bodyHeight <= 0 {
		return
	}
	previousCursor := m.Cursor
	switch key {
	case "j", "down":
		m.moveCursor(-1)
	case "k", "up":
		m.moveCursor(1)
	}

	lines, selected := m.lines(channelOpen, contentWidth)
	maxOffset := messageMaxOffset(len(lines), bodyHeight)
	m.Offset = clampOffset(m.Offset, maxOffset)
	switch key {
	case "j", "down", "k", "up":
		if selected.end > selected.start {
			topAlignedEnd := selected.start + bodyHeight
			minEnd := min(topAlignedEnd, selected.end)
			maxEnd := max(topAlignedEnd, selected.end)
			end := len(lines) - m.Offset
			if m.Cursor > previousCursor && selected.end > topAlignedEnd {
				end = topAlignedEnd
			}
			m.Offset = len(lines) - min(max(end, minEnd), maxEnd)
		}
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
