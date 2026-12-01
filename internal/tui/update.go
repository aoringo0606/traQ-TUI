package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/traPtitech/go-traq"

	traqapi "traq-tui/internal/traq"
	"traq-tui/internal/tui/channel"
	"traq-tui/internal/tui/message"
	"traq-tui/internal/tui/theme"
)

type channelsLoadedMsg struct {
	channels []traq.Channel
	err      error
}

type messagesLoadedMsg struct {
	request   uint64
	messages  []traq.Message
	usernames map[string]string
	err       error
}

func New(ctx context.Context, client *traq.APIClient) model {
	return model{
		ctx:         ctx,
		client:      client,
		channelPane: channel.Model{Loading: true},
		focus:       FocusChannel,
	}
}

func (m model) Init() tea.Cmd {
	return m.fetchChannels
}

func (m model) fetchChannels() tea.Msg {
	channels, err := traqapi.GetChannels(m.ctx, m.client)
	return channelsLoadedMsg{channels: channels, err: err}
}

func (m model) channelBodyHeight() int {
	_, frameHeight := theme.PaneStyle.GetFrameSize()

	return max(0, m.height-1-frameHeight-2)
}

func (m *model) openChannel(index int) tea.Cmd {
	opened, ok := m.channelPane.OpenAt(index)
	if !ok {
		return nil
	}

	m.messagePane = message.Model{Loading: true}
	m.messageRequest++
	request := m.messageRequest
	channelID := opened.Id
	ctx, client := m.ctx, m.client
	return func() tea.Msg {
		messages, err := traqapi.GetMessages(ctx, client, channelID)
		if err != nil || len(messages) == 0 {
			return messagesLoadedMsg{request: request, err: err}
		}
		usernames, err := traqapi.GetUsernames(ctx, client)
		return messagesLoadedMsg{request: request, messages: messages, usernames: usernames, err: err}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	pane := &m.channelPane
	var cmd tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		if !m.isMessagePaneVisible() {
			m.focus = FocusChannel
		}
		_, messageWidth := m.paneWidths()
		_, opened := pane.Opened()
		m.messagePane.Resize(messageWidth, m.height-1, opened)

	case channelsLoadedMsg:
		pane.Loading = false
		pane.Err = msg.err
		if msg.err != nil {
			break
		}

		pane.Replace(msg.channels)
		m.messageRequest++
		m.messagePane = message.Model{}
		cmd = m.openChannel(pane.Open)

	case messagesLoadedMsg:
		if msg.request == m.messageRequest {
			m.messagePane = message.Model{Messages: msg.messages, Usernames: msg.usernames, Err: msg.err}
		}

	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.toggleFocus()
		default:
			switch m.focus {
			case FocusChannel:
				switch pane.HandleKey(key, m.channelBodyHeight()) {
				case channel.OpenSelected:
					cmd = m.openChannel(pane.SelectedIndex())
				case channel.Reload:
					cmd = m.fetchChannels
				}
			case FocusMessage:
				_, messageWidth := m.paneWidths()
				_, opened := pane.Opened()
				m.messagePane.HandleKey(key, messageWidth, m.height-1, opened)
			}
		}
	}
	pane.AdjustScroll(m.channelBodyHeight())
	return m, cmd
}
