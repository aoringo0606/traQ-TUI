package channel

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"traq-tui/internal/tui/theme"
)

var (
	channelStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#A9B1D6"))
	selectedChannelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#293B5C")).Bold(true)
	openedChannelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#9ECE6A"))
)

func (m Model) View(style lipgloss.Style, width, height int) string {
	frameWidth, frameHeight := style.GetFrameSize()

	contentWidth := width - frameWidth
	contentHeight := height - frameHeight

	if contentWidth <= 0 || contentHeight < 2 {
		return ""
	}

	// ヘッダー
	lines := []string{
		theme.TitleStyle.Render("Channels"),
	}

	// 読み込み・エラー状態
	status := " "

	if m.Loading {
		status = theme.LoadingStyle.Render("Loading channels...")
	} else if m.Err != nil {
		status = fmt.Sprintf("Error: %v", m.Err)
		status = strings.ReplaceAll(status, "\n", " ")
		status = strings.ReplaceAll(status, "\r", " ")
		status = theme.ErrorStyle.Render(status)
	}

	lines = append(lines, status)

	// チャンネル一覧の表示範囲
	bodyHeight := contentHeight - 2

	start := m.Offset
	end := min(len(m.rows), start+bodyHeight)

	for i := start; i < end; i++ {
		row := m.rows[i]
		ch := m.Channels[row.index]
		open := " "

		if m.Open == row.index {
			open = "*"
		}

		marker := " "
		if len(m.children[ch.Id]) > 0 {
			marker = "▶"
			if m.expanded[ch.Id] {
				marker = "▼"
			}
		}
		prefix := open + " " + strings.Repeat("  ", row.depth) + marker + " "

		nameWidth := max(0, contentWidth-ansi.StringWidth(prefix))

		tail := "..."
		if nameWidth < 3 {
			tail = ""
		}

		line := prefix + ansi.Truncate(
			"#"+ch.Name,
			nameWidth,
			tail,
		)

		line = ansi.Truncate(line, contentWidth, "")

		style := channelStyle

		if m.Cursor == i {
			style = selectedChannelStyle
		}

		if m.Open == row.index {
			style = openedChannelStyle.Inherit(style)
		}

		lines = append(lines, style.Width(contentWidth).Render(line))
	}

	// 折り返しを防ぐ
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, contentWidth, "")
	}

	return style.
		Width(width).
		Height(height).
		Render(strings.Join(lines, "\n"))
}
