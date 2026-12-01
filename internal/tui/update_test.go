package tui

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"traq-tui/internal/traq"
	"traq-tui/internal/tui/channel"
	"traq-tui/internal/tui/message"
)

func TestOpenChannel(t *testing.T) {
	tests := []struct {
		name                string
		index, open, offset int
	}{
		{"same_channel", 0, 0, 0}, {"second_channel", 1, 1, 0}, {"third_channel", 2, 2, 0}, {"negative_index", -1, 0, 10}, {"out_of_range", 3, 0, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := model{channelPane: channel.Model{Channels: testChannels()[:3], Cursor: 2}, messagePane: message.Model{Messages: dummyMessages(0), Offset: 10}}
			cmd := m.openChannel(tt.index)
			if m.channelPane.Open != tt.open {
				t.Errorf("open: got %d, want %d", m.channelPane.Open, tt.open)
			}
			if m.messagePane.Offset != tt.offset {
				t.Errorf("offset: got %d, want %d", m.messagePane.Offset, tt.offset)
			}
			if m.channelPane.Cursor != 2 {
				t.Errorf("cursor: got %d, want 2", m.channelPane.Cursor)
			}
			valid := tt.index >= 0 && tt.index < len(m.channelPane.Channels)
			if (cmd != nil) != valid || m.messagePane.Loading != valid {
				t.Error("unexpected message loading state")
			}
			if valid && len(m.messagePane.Messages) != 0 {
				t.Error("previous messages remained visible")
			}
		})
	}
}

func TestToggleFocus(t *testing.T) {
	tests := []struct {
		name  string
		focus Focus
		width int
		want  Focus
	}{
		{"channel_to_message", FocusChannel, 80, FocusMessage}, {"message_to_channel", FocusMessage, 80, FocusChannel}, {"minimum_double", FocusChannel, 40, FocusMessage}, {"maximum_single", FocusChannel, 39, FocusChannel}, {"single_pane", FocusChannel, 20, FocusChannel}, {"hidden_message", FocusMessage, 20, FocusChannel},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := model{channelPane: channel.Model{Channels: testChannels(), Cursor: 3, Open: 1, Offset: 2}, messagePane: message.Model{Messages: dummyMessages(1), Offset: 5}, focus: tt.focus, width: tt.width, height: 24}
			m.toggleFocus()
			if m.focus != tt.want {
				t.Errorf("focus: got %v, want %v", m.focus, tt.want)
			}
			if m.channelPane.Cursor != 3 || m.channelPane.Open != 1 || m.channelPane.Offset != 2 || m.messagePane.Offset != 5 {
				t.Error("pane state changed during focus toggle")
			}
		})
	}
}

func TestFocusOnResize(t *testing.T) {
	tests := []struct {
		name               string
		focus              Focus
		oldWidth, newWidth int
		want               Focus
	}{
		{"shrink_double", FocusMessage, 80, 60, FocusMessage}, {"minimum_double", FocusMessage, 80, 40, FocusMessage}, {"switch_to_single", FocusMessage, 80, 39, FocusChannel}, {"shrink_single", FocusMessage, 80, 20, FocusChannel}, {"expand_double", FocusChannel, 20, 80, FocusChannel}, {"keep_channel", FocusChannel, 80, 20, FocusChannel},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := model{focus: tt.focus, width: tt.oldWidth, height: 24}
			got := applyEvent(t, m, tea.WindowSizeMsg{Width: tt.newWidth, Height: 24})
			if got.focus != tt.want || got.width != tt.newWidth || got.height != 24 {
				t.Errorf("got focus=%v size=%dx%d; want focus=%v size=%dx24", got.focus, got.width, got.height, tt.want, tt.newWidth)
			}
		})
	}
}

// A stable fixture with 17 rendered lines and a five-line viewport.
func interactionModel() model {
	messages := make([]traq.Message, 6)
	for i := range messages {
		messages[i] = traq.Message{Username: "user1", Content: fmt.Sprintf("Message %d", i+1)}
	}
	return model{channelPane: channel.Model{Channels: testChannels()[:5], Cursor: 2}, messagePane: message.Model{Messages: messages, Offset: 6}, focus: FocusChannel, width: 60, height: 10}
}

// Feed a Bubble Tea event directly, without starting the terminal program.
func applyEvent(t *testing.T, m model, event tea.Msg) model {
	t.Helper()
	updated, cmd := m.Update(event)
	if cmd != nil {
		t.Fatal("expected nil command")
	}
	result, ok := updated.(model)
	if !ok {
		t.Fatalf("unexpected model type: %T", updated)
	}
	return result
}

func TestPaneKeyRouting(t *testing.T) {
	tests := []struct {
		name           string
		focus          Focus
		key            tea.KeyPressMsg
		cursor, offset int
	}{
		{"channel_j", FocusChannel, tea.KeyPressMsg{Code: 'j', Text: "j"}, 3, 6},
		{"channel_k", FocusChannel, tea.KeyPressMsg{Code: 'k', Text: "k"}, 1, 6},
		{"channel_g", FocusChannel, tea.KeyPressMsg{Code: 'g', Text: "g"}, 0, 6},
		{"message_j", FocusMessage, tea.KeyPressMsg{Code: 'j', Text: "j"}, 2, 5},
		{"message_k", FocusMessage, tea.KeyPressMsg{Code: 'k', Text: "k"}, 2, 7},
		{"message_g", FocusMessage, tea.KeyPressMsg{Code: 'g', Text: "g"}, 2, 12},
		{"message_G", FocusMessage, tea.KeyPressMsg{Code: 'G', Text: "G"}, 2, 0},
		{"message_ctrl_d", FocusMessage, tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}, 2, 4},
		{"message_ctrl_u", FocusMessage, tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl}, 2, 8},
		{"message_ctrl_f", FocusMessage, tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl}, 2, 1},
		{"message_ctrl_b", FocusMessage, tea.KeyPressMsg{Code: 'b', Mod: tea.ModCtrl}, 2, 11},
		{"message_enter", FocusMessage, tea.KeyPressMsg{Code: tea.KeyEnter}, 2, 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := interactionModel()
			m.focus = tt.focus
			_, width := m.paneWidths()
			_, opened := m.channelPane.Opened()
			h, limit := m.messagePane.ScrollBounds(width, m.height-1, opened)
			if h != 5 || limit != 12 {
				t.Fatalf("fixture bounds: got %d,%d, want 5,12", h, limit)
			}
			got := applyEvent(t, m, tt.key)
			if got.channelPane.Cursor != tt.cursor {
				t.Errorf("cursor: got %d, want %d", got.channelPane.Cursor, tt.cursor)
			}
			if got.messagePane.Offset != tt.offset {
				t.Errorf("message offset: got %d, want %d", got.messagePane.Offset, tt.offset)
			}
			if got.channelPane.Open != 0 || got.focus != tt.focus {
				t.Error("open or focus changed unexpectedly")
			}
		})
	}
}

func TestPaneInteraction(t *testing.T) {
	m := interactionModel()
	m.messagePane.Offset = 0
	steps := []struct {
		name                string
		event               tea.Msg
		focus               Focus
		open, offset, width int
	}{
		{"tab", tea.KeyPressMsg{Code: tea.KeyTab}, FocusMessage, 0, 0, 60},
		{"scroll_1", tea.KeyPressMsg{Code: 'k', Text: "k"}, FocusMessage, 0, 1, 60},
		{"scroll_2", tea.KeyPressMsg{Code: 'k', Text: "k"}, FocusMessage, 0, 2, 60},
		{"shrink", tea.WindowSizeMsg{Width: 39, Height: 10}, FocusChannel, 0, 2, 39},
		{"expand", tea.WindowSizeMsg{Width: 60, Height: 10}, FocusChannel, 0, 2, 60},
	}
	for _, step := range steps {
		m = applyEvent(t, m, step.event)
		if m.focus != step.focus || m.channelPane.Cursor != 2 || m.channelPane.Open != step.open || m.messagePane.Offset != step.offset || m.width != step.width {
			t.Fatalf("%s: got focus=%v cursor=%d open=%d offset=%d width=%d; want focus=%v cursor=2 open=%d offset=%d width=%d", step.name, m.focus, m.channelPane.Cursor, m.channelPane.Open, m.messagePane.Offset, m.width, step.focus, step.open, step.offset, step.width)
		}
	}
	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(model)
	if cmd == nil || m.channelPane.Open != 2 || !m.messagePane.Loading || m.messagePane.Offset != 0 {
		t.Fatal("expected a message request for channel 3")
	}

	m = applyEvent(t, m, messagesLoadedMsg{request: m.messageRequest - 1, messages: dummyMessages(0)})
	if !m.messagePane.Loading || len(m.messagePane.Messages) != 0 {
		t.Fatal("stale messages replaced the current pane")
	}
	m = applyEvent(t, m, messagesLoadedMsg{request: m.messageRequest, messages: dummyMessages(2)})
	if m.messagePane.Loading || !reflect.DeepEqual(m.messagePane.Messages, dummyMessages(2)) {
		t.Error("messages were not updated to channel 3")
	}
}

func dummyMessages(channelIndex int) []traq.Message {
	baseTime := time.Date(2026, 11, 30, 14, 30, 0, 0, time.Local)
	messages := []traq.Message{
		{Username: "user1", Content: "こんにちは！", CreatedAt: baseTime},
		{Username: "user2", Content: fmt.Sprintf("#channel-%d のメッセージです。", channelIndex+1), CreatedAt: baseTime.Add(time.Minute)},
		{Username: "user3", Content: "TUI版traQを開発しています。\nVimのような操作感を目指しています。", CreatedAt: baseTime.Add(2 * time.Minute)},
		{Username: "user1", Content: "いいですね！", CreatedAt: baseTime.Add(3 * time.Minute)},
	}
	// Enough messages to verify scrolling at ordinary terminal sizes.
	for i := 4; i < 24; i++ {
		messages = append(messages, traq.Message{
			Username:  fmt.Sprintf("user%d", i%3+1),
			Content:   fmt.Sprintf("#channel-%d のメッセージ %d", channelIndex+1, i+1),
			CreatedAt: baseTime.Add(time.Duration(i) * time.Minute),
		})
	}
	return messages
}
