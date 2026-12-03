package table

import (
	"charm.land/bubbles/v2/key"
)

// KeyMap defines the set of available key bindings for the table
type KeyMap struct {
	Up   key.Binding
	Down key.Binding

	Filter      key.Binding
	FilterBlur  key.Binding
	FilterClear key.Binding
}

// DefaultKeyMap returns the default table key bindings.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("up/k", "move up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("down/j", "move down"),
		),

		Filter: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "filter"),
		),
		FilterBlur: key.NewBinding(
			key.WithKeys("esc", "enter"),
			key.WithHelp("enter/esc", "unfocus"),
		),
		FilterClear: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "clear filter"),
		),
	}
}

// ShortHelp returns the navigation keys and, when filtering is enabled, the filter key.
func (m Model) ShortHelp() []key.Binding {
	keys := []key.Binding{m.Keys.Up, m.Keys.Down}
	if m.filteringEnabled {
		keys = append(keys, m.Keys.Filter)
	}
	return keys
}

// FullHelp returns the navigation keys and, when filtering is enabled, the filter key in a separate group.
func (m Model) FullHelp() [][]key.Binding {
	keys := [][]key.Binding{
		{m.Keys.Up, m.Keys.Down},
	}
	if m.filteringEnabled {
		keys = append(keys, []key.Binding{m.Keys.Filter})
	}
	return keys
}
