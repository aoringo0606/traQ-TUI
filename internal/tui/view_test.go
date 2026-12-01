package tui

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"traq-tui/internal/traq"
	"traq-tui/internal/tui/channel"
	"traq-tui/internal/tui/statusbar"
)

func testChannels() []traq.Channel {
	channels := make([]traq.Channel, 100)
	for i := range channels {
		channels[i] = traq.Channel{ID: fmt.Sprint(i + 1), Name: fmt.Sprintf("#channel-%d-%s", i+1, strings.Repeat("日本語", 30))}
	}
	return channels
}

func TestRenderChannelPane(t *testing.T) {
	for _, tt := range []struct{ width, height int }{{80, 23}, {40, 15}, {20, 8}, {12, 5}} {
		t.Run(fmt.Sprintf("%dx%d", tt.width, tt.height), func(t *testing.T) {
			m := model{channelPane: channel.Model{Channels: testChannels()}, width: tt.width, height: tt.height + 1}
			gotW, gotH := lipgloss.Size(m.channelPane.View(m.paneStyle(FocusChannel), tt.width, tt.height))
			if gotW != tt.width || gotH != tt.height {
				t.Errorf("size: got %dx%d, want %dx%d", gotW, gotH, tt.width, tt.height)
			}
		})
	}
}

func TestRenderChannelPaneEmpty(t *testing.T) {
	m := model{width: 40, height: 16}
	w, h := lipgloss.Size(m.channelPane.View(m.paneStyle(FocusChannel), 40, 15))
	if w != 40 || h != 15 {
		t.Errorf("size: got %dx%d, want 40x15", w, h)
	}
}

func TestPaneWidths(t *testing.T) {
	for _, tt := range []struct{ width, left, right int }{{120, 40, 80}, {90, 30, 60}, {80, 26, 54}, {60, 20, 40}, {50, 20, 30}, {40, 20, 20}, {39, 39, 0}, {20, 20, 0}, {12, 12, 0}} {
		t.Run(fmt.Sprint(tt.width), func(t *testing.T) {
			m := model{width: tt.width}
			l, r := m.paneWidths()
			if l != tt.left || r != tt.right || l+r != tt.width {
				t.Errorf("widths: got %d,%d; want %d,%d", l, r, tt.left, tt.right)
			}
		})
	}
}

func TestViewSize(t *testing.T) {
	tests := []struct {
		width, height int
		empty         bool
	}{{120, 40, false}, {80, 24, false}, {40, 15, false}, {39, 15, false}, {20, 10, false}, {12, 6, false}, {11, 24, true}, {80, 5, true}, {0, 0, true}}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%dx%d", tt.width, tt.height), func(t *testing.T) {
			m := model{channelPane: channel.Model{Channels: testChannels()}, width: tt.width, height: tt.height}
			m.openChannel(0)
			view := m.View()
			if tt.empty {
				if view.Content != "" {
					t.Errorf("expected empty view, got %q", view.Content)
				}
				return
			}
			w, h := lipgloss.Size(view.Content)
			if w != tt.width || h != tt.height {
				t.Errorf("size: got %dx%d, want %dx%d", w, h, tt.width, tt.height)
			}
		})
	}
}

func TestRenderStatusBarFocus(t *testing.T) {
	for _, tt := range []struct {
		focus Focus
		label string
	}{{FocusChannel, "[CHANNEL]"}, {FocusMessage, "[MESSAGE]"}} {
		for _, width := range []int{90, 40, 25, 12, 1} {
			t.Run(fmt.Sprintf("%s_%d", tt.label, width), func(t *testing.T) {
				m := model{channelPane: channel.Model{Channels: []traq.Channel{{Name: "#general"}}}, focus: tt.focus, width: width, height: 24}
				rendered := statusbar.View(m.statusBarState(), m.width, m.height)
				if got := ansi.StringWidth(rendered); got != width {
					t.Errorf("width: got %d, want %d", got, width)
				}
				plain := ansi.Strip(rendered)
				if width >= 40 && !strings.Contains(plain, "NORMAL "+tt.label+" | #general") {
					t.Errorf("missing focus label or channel: %q", plain)
				}
				if width <= 12 && strings.Contains(plain, tt.label) {
					t.Errorf("label should be omitted: %q", plain)
				}
				right := ansi.Truncate(fmt.Sprintf("1/1 | %dx24", width), width, "")
				if !strings.HasSuffix(plain, right) {
					t.Errorf("right content: got %q, want suffix %q", plain, right)
				}
			})
		}
	}
}
