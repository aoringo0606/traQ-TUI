package message

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/traPtitech/go-traq"
	"traq-tui/internal/tui/textutil"
	"traq-tui/internal/tui/theme"
)

var (
	messageUsernameStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#7DCFFF")).Bold(true)
	messageTimeStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color("#737E99"))
	messageContentStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#C0CAF5"))
	messageSelectedBackground = lipgloss.Color("#293B5C")
)

func renderMessage(msg traq.Message, username string, width int, selected bool) string {
	if width <= 0 {
		return ""
	}

	layout := "15:04"
	if width >= 25 {
		layout = "2006-01-02 15:04"
	} else if width >= 16 {
		layout = "01-02 15:04"
	}
	timestamp := ansi.Truncate(msg.CreatedAt.Local().Format(layout), width, "")
	timestampWidth := ansi.StringWidth(timestamp)

	availableWidth := max(0, width-timestampWidth-1)

	username = textutil.TruncateWithEllipsis("@"+username, availableWidth)

	padding := width - ansi.StringWidth(username) - timestampWidth

	usernameStyle := messageUsernameStyle
	timeStyle := messageTimeStyle
	contentStyle := messageContentStyle
	gap := strings.Repeat(" ", padding)
	if selected {
		usernameStyle = usernameStyle.Background(messageSelectedBackground)
		timeStyle = timeStyle.Background(messageSelectedBackground)
		contentStyle = contentStyle.Background(messageSelectedBackground)
		gap = lipgloss.NewStyle().Background(messageSelectedBackground).Render(gap)
	}

	header := usernameStyle.Render(username) + gap + timeStyle.Render(timestamp)

	content := ansi.Hardwrap(ansi.Strip(msg.Content), width, true)
	lines := strings.Split(content, "\n")

	for i, line := range lines {
		if selected {
			line += strings.Repeat(" ", max(0, width-ansi.StringWidth(line)))
		}
		lines[i] = contentStyle.Render(line)
	}

	return header + "\n" + strings.Join(lines, "\n")
}

type lineRange struct {
	start int
	end   int
}

func (m Model) lines(channelOpen bool, contentWidth int) ([]string, lineRange) {
	var selected lineRange
	if contentWidth <= 0 {
		return nil, selected
	}
	lines := []string{}

	switch {
	case !channelOpen:
		lines = append(
			lines,
			ansi.Truncate("No channel opened.", contentWidth, ""),
		)

	case m.Loading:
		lines = append(lines, ansi.Truncate("Loading messages...", contentWidth, ""))

	case m.Err != nil:
		status := strings.NewReplacer("\n", " ", "\r", " ").Replace(m.Err.Error())
		lines = append(lines, theme.ErrorStyle.Render(ansi.Truncate(status, contentWidth, "")))

	case len(m.Messages) == 0:
		lines = append(
			lines,
			ansi.Truncate("No messages.", contentWidth, ""),
		)

	default:
		for i := len(m.Messages) - 1; i >= 0; i-- {
			if i < len(m.Messages)-1 {
				lines = append(lines, "")
			}

			msg := m.Messages[i]
			rendered := renderMessage(msg, m.username(msg.UserId), contentWidth, i == m.Cursor)
			start := len(lines)

			lines = append(
				lines,
				strings.Split(rendered, "\n")...,
			)
			if i == m.Cursor {
				selected = lineRange{start: start, end: len(lines)}
			}
		}
	}

	return lines, selected
}

func (m Model) View(style lipgloss.Style, width, height int, channelName string, channelOpen bool) string {
	frameWidth, frameHeight := style.GetFrameSize()

	contentWidth := width - frameWidth
	contentHeight := height - frameHeight

	if contentWidth <= 0 || contentHeight < 2 {
		return ""
	}

	title := "Messages"

	if channelOpen {
		title = channelName
	}

	// ヘッダー
	lines := []string{
		theme.TitleStyle.Render(
			ansi.Truncate(title, contentWidth, ""),
		),
		" ",
	}

	messageLines, _ := m.lines(channelOpen, contentWidth)

	bodyHeight := contentHeight - 2

	maxOffset := messageMaxOffset(len(messageLines), bodyHeight)
	offset := clampOffset(m.Offset, maxOffset)

	end := len(messageLines) - offset
	start := max(0, end-bodyHeight)

	lines = append(
		lines,
		messageLines[start:end]...,
	)

	return style.
		Width(width).
		Height(height).
		Render(strings.Join(lines, "\n"))
}
