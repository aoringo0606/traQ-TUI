package tui

import (
	"context"

	sdk "github.com/traPtitech/go-traq"

	"traq-tui/internal/tui/channel"
	"traq-tui/internal/tui/message"
)

type model struct {
	ctx            context.Context
	client         *sdk.APIClient
	messageRequest uint64
	channelPane    channel.Model
	messagePane    message.Model
	focus          Focus
	width          int
	height         int
}
