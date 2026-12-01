package channel

import (
	"cmp"
	"slices"
	"strings"

	"github.com/traPtitech/go-traq"
)

func (m *Model) Replace(channels []traq.Channel) {
	opened, _ := m.Opened()
	selected := opened.Id
	if index := m.SelectedIndex(); index >= 0 {
		selected = m.Channels[index].Id
	}

	m.Channels = slices.Clone(channels)
	slices.SortFunc(m.Channels, func(a, b traq.Channel) int {
		if order := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); order != 0 {
			return order
		}
		return cmp.Compare(a.Id, b.Id)
	})

	known := make(map[string]bool, len(channels))
	for _, ch := range channels {
		known[ch.Id] = true
	}
	m.children = make(map[string][]int)
	for index, ch := range m.Channels {
		parent := ch.GetParentId()
		if !known[parent] {
			parent = ""
		}
		m.children[parent] = append(m.children[parent], index)
	}
	if m.expanded == nil {
		m.expanded = make(map[string]bool)
	}
	for id := range m.expanded {
		if !known[id] {
			delete(m.expanded, id)
		}
	}
	m.Paths = NewPaths(channels)
	m.Open = 0
	if roots := m.children[""]; len(roots) > 0 {
		m.Open = roots[0]
	}
	for i, ch := range m.Channels {
		if ch.Id == opened.Id {
			m.Open = i
			break
		}
	}
	m.rebuildRows(selected)
}

func (m *Model) rebuildRows(selected string) {
	m.rows = m.rows[:0]
	m.Cursor = 0

	var visit func(string, int)
	visit = func(parent string, depth int) {
		for _, index := range m.children[parent] {
			id := m.Channels[index].Id
			if id == selected {
				m.Cursor = len(m.rows)
			}
			m.rows = append(m.rows, treeRow{index: index, depth: depth})
			if m.expanded[id] {
				visit(id, depth+1)
			}
		}
	}
	visit("", 0)
}

func (m *Model) setExpanded(expand bool) {
	index := m.SelectedIndex()
	if index < 0 {
		return
	}
	id := m.Channels[index].Id
	if len(m.children[id]) == 0 || m.expanded[id] == expand {
		return
	}
	if expand {
		m.expanded[id] = true
	} else {
		delete(m.expanded, id)
	}
	m.rebuildRows(id)
}
