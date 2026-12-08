package message

import "github.com/traPtitech/go-traq"

type Model struct {
	Messages  []traq.Message
	Usernames map[string]string
	Loading   bool
	Err       error
	Cursor    int
	Offset    int
}

func (m Model) username(id string) string {
	if name := m.Usernames[id]; name != "" {
		return name
	}
	return "unknown"
}
