package table

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
)

func TestMatchRunes(t *testing.T) {
	tests := []struct {
		name  string
		value string
		query string
		want  []int
	}{
		{"ascii", "Alpha", "alpha", []int{0, 1, 2, 3, 4}},
		{"case insensitive", "Alpha", "ALP", []int{0, 1, 2}},
		{"first occurrence", "abcabc", "abc", []int{0, 1, 2}},
		{"unicode before match", "éAlpha", "alpha", []int{1, 2, 3, 4, 5}},
		{"unicode case", "éclair", "ÉCLAIR", []int{0, 1, 2, 3, 4, 5}},
		{"cjk", "日本語", "本語", []int{1, 2}},
		{"rune offset", "日a", "a", []int{1}},
		{"no match", "Alpha", "zzz", nil},
		{"empty query", "Alpha", "", nil},
		{"query longer", "a", "ab", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matchRunes(tt.value, tt.query); !slices.Equal(got, tt.want) {
				t.Errorf("matchRunes(%q, %q) = %v, want %v", tt.value, tt.query, got, tt.want)
			}
		})
	}
}

func TestFilterMatchesDisplayedRunes(t *testing.T) {
	tests := []struct {
		name      string
		filter    string
		wantRows  int
		wantCell  string
		wantRunes []int
	}{
		{"name with unicode prefix", "alpha", 1, "name", []int{1, 2, 3, 4, 5}},
		{"cjk host", "本", 1, "host", []int{1}},
		{"host match", "one", 1, "host", []int{0, 1, 2}},
		{"no match", "zzz", 0, "", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New([]Column{
				NewColumn("name", "Name", 10).WithFiltering(true),
				NewColumn("host", "Host", 10).WithFiltering(true),
			}).WithFiltering(true).WithRows([]Row{
				NewRow(RowData{"name": "éAlpha", "host": "one"}),
				NewRow(RowData{"name": "bravo", "host": "日本"}),
			})
			m.filterText = tt.filter
			m.applyFilterAndSort(true)

			if len(m.rows) != tt.wantRows {
				t.Fatalf("visible rows = %d, want %d", len(m.rows), tt.wantRows)
			}
			if tt.wantRows == 0 {
				return
			}

			indices := m.rows[0].matchCache.cellMatches[tt.wantCell]
			if !slices.Equal(indices, tt.wantRunes) {
				t.Errorf("matches for %q = %v, want %v", tt.wantCell, indices, tt.wantRunes)
			}

			runes := []rune(m.rows[0].GetString(tt.wantCell))
			for _, idx := range indices {
				if idx < 0 || idx >= len(runes) {
					t.Errorf("match index %d outside displayed runes (len %d)", idx, len(runes))
				}
			}
		})
	}
}

func TestWithColumnsReappliesFilter(t *testing.T) {
	m := New([]Column{
		NewColumn("name", "Name", 10).WithFiltering(true),
		NewColumn("host", "Host", 10),
	}).WithFiltering(true).WithRows([]Row{
		NewRow(RowData{"name": "bravo", "host": "alpha"}),
		NewRow(RowData{"name": "alpha", "host": "one"}),
	})
	m.filterText = "alpha"
	m.applyFilterAndSort(true)

	if got := len(m.rows); got != 1 {
		t.Fatalf("visible rows = %d, want 1", got)
	}

	m = m.WithColumns([]Column{
		NewColumn("name", "Name", 10).WithFiltering(true),
		NewColumn("host", "Host", 10).WithFiltering(true),
	})

	if got := len(m.rows); got != 2 {
		t.Errorf("visible rows = %d, want 2 after host becomes filterable", got)
	}
}

func TestFilterFocusRequiresFiltering(t *testing.T) {
	m := New(testColumns()).WithRows(testRows())

	m, cmd := m.Update(keyRune('/'))
	if m.IsFilterInputFocused() {
		t.Error("filter input should not focus when filtering is disabled")
	}
	if cmd != nil {
		t.Error("disabled filter should not emit a command")
	}

	m = m.WithFiltering(true)
	m, cmd = m.Update(keyRune('/'))
	if !m.IsFilterInputFocused() {
		t.Error("filter input should focus when filtering is enabled")
	}
	if cmd == nil {
		t.Error("focused filter should emit a command")
	}
}

func TestFilterTypingBlurAndClear(t *testing.T) {
	m := New(testColumns()).WithFiltering(true).WithRows(testRows())

	m, _ = m.Update(keyRune('/'))
	for _, r := range "alp" {
		m, _ = m.Update(keyRune(r))
	}

	if !m.IsFiltered() {
		t.Error("table should be filtered")
	}
	if m.filterText != "alp" {
		t.Errorf("filter text = %q, want alp", m.filterText)
	}
	if len(m.rows) != 1 {
		t.Fatalf("visible rows = %d, want 1", len(m.rows))
	}
	if got := m.rows[0].GetString("name"); got != "Alpha" {
		t.Errorf("filtered row = %q, want Alpha", got)
	}
	if m.TotalRowCount() != 3 {
		t.Errorf("TotalRowCount = %d, want 3", m.TotalRowCount())
	}

	m, cmd := m.Update(keySpecial(tea.KeyEscape))
	if m.IsFilterInputFocused() {
		t.Error("filter input should be blurred")
	}
	blurred := runCmd(t, cmd)
	if _, ok := blurred.(FilterInputBlurredMsg); !ok {
		t.Fatalf("expected FilterInputBlurredMsg, got %T", blurred)
	}
	if !m.IsFiltered() {
		t.Error("blur should keep the applied filter")
	}

	m, cmd = m.Update(keySpecial(tea.KeyEscape))
	if m.IsFiltered() {
		t.Error("filter should be cleared")
	}
	if len(m.rows) != 3 {
		t.Errorf("visible rows = %d, want 3", len(m.rows))
	}
	cleared := runCmd(t, cmd)
	if _, ok := cleared.(FilterInputClearedMsg); !ok {
		t.Fatalf("expected FilterInputClearedMsg, got %T", cleared)
	}
}

func TestFilterInputWidth(t *testing.T) {
	m := New([]Column{NewFlexColumn("name", "Name", 1)}).WithTargetWidth(20)
	if got := m.filterInput.Width(); got != 17 {
		t.Errorf("filter input width = %d, want 17", got)
	}

	m.Styles.Base = lg.NewStyle().Padding(0, 2)
	m.Styles.Footer = lg.NewStyle().Padding(0, 1)
	m = m.WithTargetWidth(100)
	if got := m.filterInput.Width(); got != 91 {
		t.Errorf("filter input width = %d, want 91", got)
	}

	m = m.WithTargetWidth(1)
	if got := m.filterInput.Width(); got != 1 {
		t.Errorf("narrow filter input width = %d, want 1", got)
	}
}

func TestFooterLongFilterDoesNotWrap(t *testing.T) {
	const longFilter = "abcdefghijklmnopqrstuvwxyz"

	t.Run("blurred", func(t *testing.T) {
		m := New(testColumns()).
			WithFiltering(true).
			WithRows(testRows()).
			WithTargetWidth(20).
			WithMinimumHeight(6)
		m.filterText = longFilter

		footer := m.renderFooter()
		if got := lg.Height(footer); got != 1 {
			t.Fatalf("footer height = %d, want 1:\n%s", got, footer)
		}
		if got := lg.Width(footer); got > 20 {
			t.Errorf("footer width = %d, want <= 20", got)
		}
		if !strings.HasPrefix(footer, "/ ") {
			t.Errorf("footer should keep the slash prefix inline: %q", footer)
		}
		if !strings.Contains(footer, "…") {
			t.Errorf("long filter should be truncated with an ellipsis: %q", footer)
		}
		if got := lg.Height(m.View()); got != 6 {
			t.Errorf("view height = %d, want 6", got)
		}
	})

	t.Run("focused", func(t *testing.T) {
		m := New(testColumns()).
			WithFiltering(true).
			WithRows(testRows()).
			WithTargetWidth(20).
			WithMinimumHeight(6)
		m, _ = m.Update(keyRune('/'))
		for _, r := range longFilter {
			m, _ = m.Update(keyRune(r))
		}

		footer := m.renderFooter()
		if got := lg.Height(footer); got != 1 {
			t.Fatalf("footer height = %d, want 1:\n%s", got, footer)
		}
		if got := lg.Width(footer); got > 20 {
			t.Errorf("footer width = %d, want <= 20", got)
		}
		if got := lg.Height(m.View()); got != 6 {
			t.Errorf("view height = %d, want 6", got)
		}
	})

	t.Run("wide characters", func(t *testing.T) {
		m := New(testColumns()).
			WithFiltering(true).
			WithRows(testRows()).
			WithTargetWidth(20).
			WithMinimumHeight(6)
		m.filterText = strings.Repeat("日", 20)

		footer := m.renderFooter()
		if got := lg.Height(footer); got != 1 {
			t.Fatalf("footer height = %d, want 1:\n%s", got, footer)
		}
		if got := lg.Width(footer); got > 20 {
			t.Errorf("footer width = %d, want <= 20", got)
		}
	})
}
