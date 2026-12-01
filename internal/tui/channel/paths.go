package channel

import (
	"slices"
	"strings"

	"github.com/traPtitech/go-traq"
)

type Paths map[string]string

func NewPaths(channels []traq.Channel) Paths {
	byID := make(map[string]traq.Channel, len(channels))
	for _, ch := range channels {
		byID[ch.Id] = ch
	}

	paths := make(Paths, len(channels))
	for _, ch := range channels {
		parts := []string{ch.Name}
		for id := ch.GetParentId(); id != "" && len(parts) < len(byID); {
			parent, ok := byID[id]
			if !ok {
				break
			}
			parts = append(parts, parent.Name)
			id = parent.GetParentId()
		}
		slices.Reverse(parts)
		paths[ch.Id] = "#" + strings.Join(parts, "/")
	}
	return paths
}
