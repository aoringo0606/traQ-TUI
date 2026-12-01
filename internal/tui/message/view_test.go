package message

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"traq-tui/internal/traq"
)

func TestRenderMessage(t *testing.T) {
	tests := []struct {
		name, content string
		width, height int
	}{
		{"short", "Hello", 20, 2},
		{"wrap", "HelloWorld", 5, 3},
		{"japanese", "日本語日本語", 6, 3},
		{"newline", "Hello\nWorld", 20, 3},
		{"blank_line", "Hello\n\nWorld", 20, 4},
		{"empty", "", 20, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := traq.Message{Username: "user1", Content: tt.content, CreatedAt: time.Date(2026, 11, 30, 14, 30, 0, 0, time.Local)}
			rendered := renderMessage(msg, tt.width)
			if h := lipgloss.Height(rendered); h != tt.height {
				t.Errorf("height: got %d, want %d", h, tt.height)
			}
			for i, line := range strings.Split(rendered, "\n") {
				if w := ansi.StringWidth(line); w > tt.width {
					t.Errorf("line %d: width %d exceeds %d", i, w, tt.width)
				}
			}
		})
	}
}

func TestRenderMessageHeader(t *testing.T) {
	tests := []struct {
		name, username string
		width          int
		wantTime       string
	}{
		{"normal", "user1", 20, "14:30"},
		{"long_username", "veryLongUsername", 15, "14:30"},
		{"japanese", "日本語ユーザー", 15, "14:30"},
		{"narrow", "user1", 8, "14:30"},
		{"timestamp_only", "user1", 5, "14:30"},
		{"very_narrow", "user1", 3, "14:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := traq.Message{Username: tt.username, Content: "Hello", CreatedAt: time.Date(2026, 11, 30, 14, 30, 0, 0, time.Local)}
			header := strings.Split(renderMessage(msg, tt.width), "\n")[0]
			plain := ansi.Strip(header)
			if w := ansi.StringWidth(header); w != tt.width {
				t.Errorf("header width: got %d, want %d", w, tt.width)
			}
			if !strings.HasSuffix(plain, tt.wantTime) {
				t.Errorf("header: got %q, want suffix %q", plain, tt.wantTime)
			}
			prefix := strings.TrimSuffix(plain, tt.wantTime)
			if strings.TrimSpace(prefix) != "" && !strings.HasSuffix(prefix, " ") {
				t.Errorf("missing space before timestamp: %q", plain)
			}
		})
	}
}
