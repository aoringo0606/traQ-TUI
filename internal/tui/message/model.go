package message

import "traq-tui/internal/traq"

type Model struct {
	Messages []traq.Message
	Loading  bool
	Err      error
	Offset   int
}
