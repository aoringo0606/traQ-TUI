package textutil

import "github.com/charmbracelet/x/ansi"

// Truncate before styling, and only use an ellipsis when it fits.
func TruncateWithEllipsis(s string, width int) string {
	if width <= 0 {
		return ""
	}
	tail := "..."
	if width < 3 {
		tail = ""
	}
	return ansi.Truncate(s, width, tail)
}
