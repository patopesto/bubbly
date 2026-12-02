package table

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func scrollTestTable(rowCount int) Model {
	columns := []Column{NewColumn("name", "Name", 20).WithFiltering(true)}
	rows := make([]Row, rowCount)
	for i := range rows {
		rows[i] = NewRow(RowData{"name": fmt.Sprintf("row-%02d", i)})
	}

	return New(columns).
		WithFiltering(true).
		WithRows(rows).
		WithTargetWidth(30).
		WithMinimumHeight(6)
}

func assertCursorVisible(t *testing.T, m Model) {
	t.Helper()

	height := m.innerHeight()
	if height <= 0 || len(m.rows) <= height {
		if m.scrollOffset != 0 {
			t.Fatalf("scrollOffset = %d, want 0 when all rows fit", m.scrollOffset)
		}
		return
	}

	if maxOffset := len(m.rows) - height; m.scrollOffset > maxOffset {
		t.Fatalf("scrollOffset = %d, want <= %d", m.scrollOffset, maxOffset)
	}
	if m.cursor < m.scrollOffset || m.cursor >= m.scrollOffset+height {
		t.Fatalf("cursor %d outside visible rows [%d, %d)", m.cursor, m.scrollOffset, m.scrollOffset+height)
	}
}

func TestFilterTypingResetsCursorAndScroll(t *testing.T) {
	m := scrollTestTable(30)
	m.cursor = 20
	m.scrollOffset = 18

	m, _ = m.Update(keyRune('/'))
	for _, r := range "row-1" {
		m, _ = m.Update(keyRune(r))
	}

	if got, want := len(m.rows), 10; got != want {
		t.Fatalf("visible rows = %d, want %d", got, want)
	}
	if m.cursor != 0 {
		t.Errorf("cursor = %d, want 0 after filtering", m.cursor)
	}
	if m.scrollOffset != 0 {
		t.Errorf("scrollOffset = %d, want 0 after filtering", m.scrollOffset)
	}
}

func TestSortKeepsCursorVisible(t *testing.T) {
	t.Run("cursor below the window", func(t *testing.T) {
		m := scrollTestTable(30)
		m.cursor = 20
		m.scrollOffset = 0

		m = m.SortByAsc("name")

		if m.cursor != 20 {
			t.Errorf("cursor = %d, want 20", m.cursor)
		}
		if m.scrollOffset != 16 {
			t.Errorf("scrollOffset = %d, want 16", m.scrollOffset)
		}
		assertCursorVisible(t, m)
	})

	t.Run("cursor above the window", func(t *testing.T) {
		m := scrollTestTable(30)
		m.cursor = 2
		m.scrollOffset = 10

		m = m.SortByDesc("name")

		if m.scrollOffset != 2 {
			t.Errorf("scrollOffset = %d, want 2", m.scrollOffset)
		}
		assertCursorVisible(t, m)
	})

	t.Run("scroll past the end is clamped", func(t *testing.T) {
		m := scrollTestTable(30)
		m.cursor = 10
		m.scrollOffset = 28

		m = m.SortByAsc("name")

		if m.scrollOffset != 10 {
			t.Errorf("scrollOffset = %d, want 10", m.scrollOffset)
		}
		assertCursorVisible(t, m)
	})
}

func TestRowsShrinkClampsCursorAndScroll(t *testing.T) {
	m := scrollTestTable(30)
	m.cursor = 20
	m.scrollOffset = 18

	m = m.WithRows(m.allRows[:2])

	if m.cursor != 1 {
		t.Errorf("cursor = %d, want 1", m.cursor)
	}
	if m.scrollOffset != 0 {
		t.Errorf("scrollOffset = %d, want 0", m.scrollOffset)
	}
	assertCursorVisible(t, m)
}

func TestRowsUpdateKeepsScroll(t *testing.T) {
	m := scrollTestTable(30)
	m.cursor = 20
	m.scrollOffset = 16

	m = m.WithRows(m.allRows)

	if m.scrollOffset != 16 {
		t.Errorf("scrollOffset = %d, want 16", m.scrollOffset)
	}
	assertCursorVisible(t, m)
}

func TestScrollZeroAndOneRow(t *testing.T) {
	t.Run("zero rows", func(t *testing.T) {
		m := scrollTestTable(0)
		m.cursor = 5
		m.scrollOffset = 5

		m.applyFilterAndSort(false)

		if m.cursor != 0 {
			t.Errorf("cursor = %d, want 0", m.cursor)
		}
		if m.scrollOffset != 0 {
			t.Errorf("scrollOffset = %d, want 0", m.scrollOffset)
		}
	})

	t.Run("one row", func(t *testing.T) {
		m := scrollTestTable(1)
		m.scrollOffset = 5

		m.applyFilterAndSort(false)

		if m.scrollOffset != 0 {
			t.Errorf("scrollOffset = %d, want 0", m.scrollOffset)
		}
		assertCursorVisible(t, m)
	})
}

func TestFilterFocusAndBlurKeepCursorVisible(t *testing.T) {
	m := scrollTestTable(30)
	m.cursor = 20
	m.scrollOffset = 16

	m, _ = m.Update(keyRune('/'))
	assertCursorVisible(t, m)

	m, _ = m.Update(keySpecial(tea.KeyEscape))
	assertCursorVisible(t, m)
}

func TestResizeKeepsCursorVisible(t *testing.T) {
	m := scrollTestTable(30)
	m.cursor = 20
	m.scrollOffset = 16

	m = m.WithMinimumHeight(4)

	if m.scrollOffset != 18 {
		t.Errorf("scrollOffset = %d, want 18", m.scrollOffset)
	}
	assertCursorVisible(t, m)
}
