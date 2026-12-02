package table

import (
	"testing"

	"charm.land/bubbles/v2/key"
)

func hasHelpKey(bindings []key.Binding, want string) bool {
	for _, binding := range bindings {
		if binding.Help().Key == want {
			return true
		}
	}
	return false
}

func hasFullHelpKey(rows [][]key.Binding, want string) bool {
	for _, row := range rows {
		if hasHelpKey(row, want) {
			return true
		}
	}
	return false
}

func TestHelpIncludesNavigation(t *testing.T) {
	m := New([]Column{NewColumn("name", "Name", 10)})

	short := m.ShortHelp()
	if len(short) < 2 {
		t.Fatalf("ShortHelp has %d bindings, want at least 2", len(short))
	}
	if got := short[0].Help().Key; got != "up/k" {
		t.Errorf("short help up = %q, want up/k", got)
	}
	if got := short[1].Help().Key; got != "down/j" {
		t.Errorf("short help down = %q, want down/j", got)
	}

	full := m.FullHelp()
	if len(full) == 0 || len(full[0]) < 2 {
		t.Fatal("FullHelp should start with up and down bindings")
	}
	if got := full[0][0].Help().Key; got != "up/k" {
		t.Errorf("full help up = %q, want up/k", got)
	}
	if got := full[0][1].Help().Key; got != "down/j" {
		t.Errorf("full help down = %q, want down/j", got)
	}
}

func TestHelpFilterOnlyWhenEnabled(t *testing.T) {
	m := New([]Column{NewColumn("name", "Name", 10)})
	filterKey := m.Keys.Filter.Help().Key

	if hasHelpKey(m.ShortHelp(), filterKey) {
		t.Error("ShortHelp should not include filter when filtering is disabled")
	}
	if hasFullHelpKey(m.FullHelp(), filterKey) {
		t.Error("FullHelp should not include filter when filtering is disabled")
	}

	m = m.WithFiltering(true)
	if !hasHelpKey(m.ShortHelp(), filterKey) {
		t.Error("ShortHelp should include filter when filtering is enabled")
	}
	if !hasFullHelpKey(m.FullHelp(), filterKey) {
		t.Error("FullHelp should include filter when filtering is enabled")
	}
}

func TestDefaultKeyMap(t *testing.T) {
	km := DefaultKeyMap()
	if got := km.Up.Help().Key; got != "up/k" {
		t.Errorf("up help = %q, want up/k", got)
	}
	if got := km.Down.Help().Key; got != "down/j" {
		t.Errorf("down help = %q, want down/j", got)
	}
	if got := km.Filter.Help().Key; got != "/" {
		t.Errorf("filter help = %q, want /", got)
	}
}

func TestHelpOmitsScrollKeys(t *testing.T) {
	m := New([]Column{NewColumn("name", "Name", 10)})
	for _, help := range []string{"left/h", "right/l"} {
		if hasHelpKey(m.ShortHelp(), help) || hasFullHelpKey(m.FullHelp(), help) {
			t.Errorf("help contains removed scroll key %q", help)
		}
	}
}
