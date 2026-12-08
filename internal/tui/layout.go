package tui

import "traq-tui/internal/tui/theme"

type layout struct {
	width, height       int
	channelWidth        int
	messageWidth        int
	channelContentWidth int
	messageContentWidth int
	paneHeight          int
	bodyHeight          int
}

func calculateLayout(width, height int) layout {
	channelWidth, messageWidth := width, 0
	if width >= 40 {
		channelWidth = max(20, width/3)
		messageWidth = width - channelWidth
	}

	const statusBarHeight = 1
	const paneHeaderHeight = 2
	frameWidth, frameHeight := theme.PaneStyle.GetFrameSize()
	paneHeight := height - statusBarHeight

	return layout{
		width:               width,
		height:              height,
		channelWidth:        channelWidth,
		messageWidth:        messageWidth,
		channelContentWidth: max(0, channelWidth-frameWidth),
		messageContentWidth: max(0, messageWidth-frameWidth),
		paneHeight:          paneHeight,
		bodyHeight:          max(0, paneHeight-frameHeight-paneHeaderHeight),
	}
}
