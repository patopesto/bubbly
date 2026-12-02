package table

import (
	"cmp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
)

func testColumns() []Column {
	return []Column{
		NewFlexColumn("name", "Name", 1).WithFiltering(true),
		NewColumn("port", "Port", 6),
	}
}

func testRows() []Row {
	return []Row{
		NewRow(RowData{"name": "bravo", "port": 10}),
		NewRow(RowData{"name": "Alpha", "port": 2}),
		NewRow(RowData{"name": "charlie", "port": 1}),
	}
}

func keyRune(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Text: string(r), Code: r})
}

func keySpecial(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code})
}

func runCmd(t *testing.T, cmd tea.Cmd) tea.Msg {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected a command")
	}
	return cmd()
}

func rowStrings(rows []Row, key string) []string {
	values := make([]string, len(rows))
	for i, row := range rows {
		values[i] = row.GetString(key)
	}
	return values
}

func TestNewDefaults(t *testing.T) {
	m := New(testColumns())

	if !m.IsFocused() {
		t.Error("new table should be focused")
	}
	if m.IsFiltered() {
		t.Error("new table should not be filtered")
	}
	if m.IsFilterInputFocused() {
		t.Error("new filter input should not be focused")
	}
	if m.TotalRowCount() != 0 {
		t.Errorf("TotalRowCount = %d, want 0", m.TotalRowCount())
	}
	if m.VisibleRowCount() != 0 {
		t.Errorf("VisibleRowCount = %d, want 0", m.VisibleRowCount())
	}
	if m.SelectedIndex() != 0 {
		t.Errorf("SelectedIndex = %d, want 0", m.SelectedIndex())
	}
	if m.SelectedRow().Data != nil {
		t.Error("empty table should not have a selected row")
	}
	if m.View() != "" {
		t.Error("table without width and height should render empty")
	}
	if m.Keys.Up.Help().Key != "up/k" {
		t.Errorf("up key help = %q, want up/k", m.Keys.Up.Help().Key)
	}
	if m.Keys.Down.Help().Key != "down/j" {
		t.Errorf("down key help = %q, want down/j", m.Keys.Down.Help().Key)
	}
}

func TestWithRows(t *testing.T) {
	m := New(testColumns()).WithRows(testRows())

	if m.TotalRowCount() != 3 {
		t.Errorf("TotalRowCount = %d, want 3", m.TotalRowCount())
	}
	if len(m.rows) != 3 {
		t.Errorf("visible rows = %d, want 3", len(m.rows))
	}
	if got := m.SelectedRow().GetString("name"); got != "bravo" {
		t.Errorf("selected row = %q, want bravo", got)
	}
}

func TestSelectedRowFollowsCursor(t *testing.T) {
	m := New(testColumns()).WithRows(testRows())

	m, _ = m.Update(keySpecial(tea.KeyDown))
	if got := m.SelectedRow().GetString("name"); got != "Alpha" {
		t.Errorf("selected row = %q, want Alpha", got)
	}
}

func TestCursorMovementEmitsRowSelected(t *testing.T) {
	m := New(testColumns()).WithRows(testRows())

	m, cmd := m.Update(keySpecial(tea.KeyDown))
	if m.SelectedIndex() != 1 {
		t.Errorf("SelectedIndex = %d, want 1", m.SelectedIndex())
	}
	got := runCmd(t, cmd)
	msg, ok := got.(RowSelectedMsg)
	if !ok {
		t.Fatalf("expected RowSelectedMsg, got %T", got)
	}
	if msg.Index != 1 {
		t.Errorf("RowSelectedMsg.Index = %d, want 1", msg.Index)
	}

	m, cmd = m.Update(keySpecial(tea.KeyUp))
	if m.SelectedIndex() != 0 {
		t.Errorf("SelectedIndex = %d, want 0", m.SelectedIndex())
	}
	got = runCmd(t, cmd)
	msg, ok = got.(RowSelectedMsg)
	if !ok {
		t.Fatalf("expected RowSelectedMsg, got %T", got)
	}
	if msg.Index != 0 {
		t.Errorf("RowSelectedMsg.Index = %d, want 0", msg.Index)
	}

	m, cmd = m.Update(keySpecial(tea.KeyUp))
	if m.SelectedIndex() != 0 {
		t.Errorf("SelectedIndex = %d, want 0", m.SelectedIndex())
	}
	if cmd != nil {
		t.Error("moving up from the first row should not emit a command")
	}

	m, _ = m.Update(keySpecial(tea.KeyDown))
	m, _ = m.Update(keySpecial(tea.KeyDown))
	m, cmd = m.Update(keySpecial(tea.KeyDown))
	if m.SelectedIndex() != 2 {
		t.Errorf("SelectedIndex = %d, want 2", m.SelectedIndex())
	}
	if cmd != nil {
		t.Error("moving down from the last row should not emit a command")
	}
}

func TestUnfocusedIgnoresInput(t *testing.T) {
	m := New(testColumns()).WithRows(testRows())
	m.Focus(false)

	if m.IsFocused() {
		t.Error("table should be unfocused")
	}
	m, cmd := m.Update(keySpecial(tea.KeyDown))
	if m.SelectedIndex() != 0 {
		t.Errorf("SelectedIndex = %d, want 0", m.SelectedIndex())
	}
	if cmd != nil {
		t.Error("unfocused table should not emit a command")
	}

	m.Focus(true)
	m, _ = m.Update(keySpecial(tea.KeyDown))
	if m.SelectedIndex() != 1 {
		t.Errorf("SelectedIndex = %d, want 1", m.SelectedIndex())
	}
}

func TestSortByColumn(t *testing.T) {
	m := New(testColumns()).WithRows(testRows())

	m = m.SortByAsc("name")
	if got, want := rowStrings(m.rows, "name"), []string{"Alpha", "bravo", "charlie"}; !slices.Equal(got, want) {
		t.Errorf("ascending names = %v, want %v", got, want)
	}
	if got := m.SelectedRow().GetString("name"); got != "Alpha" {
		t.Errorf("selected row = %q, want Alpha", got)
	}

	m = m.SortByDesc("name")
	if got, want := rowStrings(m.rows, "name"), []string{"charlie", "bravo", "Alpha"}; !slices.Equal(got, want) {
		t.Errorf("descending names = %v, want %v", got, want)
	}

	m = m.SortByAsc("port")
	if got, want := rowStrings(m.rows, "port"), []string{"1", "2", "10"}; !slices.Equal(got, want) {
		t.Errorf("ascending ports = %v, want %v", got, want)
	}

	m = m.SortByAsc("")
	if got, want := rowStrings(m.rows, "name"), []string{"bravo", "Alpha", "charlie"}; !slices.Equal(got, want) {
		t.Errorf("unsorted names = %v, want %v", got, want)
	}
}

func TestCustomSortFunc(t *testing.T) {
	columns := []Column{
		NewColumn("name", "Name", 10).WithSortFunc(func(a, b any) int {
			return cmp.Compare(len(a.(string)), len(b.(string)))
		}),
	}
	m := New(columns).WithRows([]Row{
		NewRow(RowData{"name": "ccc"}),
		NewRow(RowData{"name": "a"}),
		NewRow(RowData{"name": "bb"}),
	}).SortByAsc("name")

	if got, want := rowStrings(m.rows, "name"), []string{"a", "bb", "ccc"}; !slices.Equal(got, want) {
		t.Errorf("ascending names = %v, want %v", got, want)
	}

	m = m.SortByDesc("name")
	if got, want := rowStrings(m.rows, "name"), []string{"ccc", "bb", "a"}; !slices.Equal(got, want) {
		t.Errorf("descending names = %v, want %v", got, want)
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

func TestTargetWidthCalculatesFlexColumns(t *testing.T) {
	columns := []Column{
		NewColumn("port", "Port", 6),
		NewFlexColumn("name", "Name", 2),
		NewFlexColumn("host", "Host", 1),
	}
	m := New(columns).WithTargetWidth(36)

	if got := m.columns[0].width; got != 6 {
		t.Errorf("fixed width = %d, want 6", got)
	}
	if got := m.columns[1].width; got != 20 {
		t.Errorf("first flex width = %d, want 20", got)
	}
	if got := m.columns[2].width; got != 10 {
		t.Errorf("second flex width = %d, want 10", got)
	}
	if got := m.columns[0].width + m.columns[1].width + m.columns[2].width; got != 36 {
		t.Errorf("total width = %d, want 36", got)
	}
}

func TestWithColumnsRecalculatesWidths(t *testing.T) {
	m := New([]Column{NewFlexColumn("a", "A", 1)}).WithTargetWidth(20)
	m = m.WithColumns([]Column{
		NewColumn("b", "B", 4),
		NewFlexColumn("c", "C", 1),
	})

	if got := m.columns[0].Key(); got != "b" {
		t.Errorf("first column = %q, want b", got)
	}
	if got := m.columns[1].width; got != 16 {
		t.Errorf("flex width = %d, want 16", got)
	}
}

func TestTargetWidthWithFixedColumns(t *testing.T) {
	m := New([]Column{
		NewColumn("a", "A", 4),
		NewColumn("b", "B", 6),
	}).WithTargetWidth(20)

	if got := m.columns[0].width; got != 4 {
		t.Errorf("first width = %d, want 4", got)
	}
	if got := m.columns[1].width; got != 6 {
		t.Errorf("second width = %d, want 6", got)
	}
}

func TestTargetWidthNarrowTable(t *testing.T) {
	m := New([]Column{
		NewColumn("a", "A", 40),
		NewFlexColumn("b", "B", 1),
	}).WithTargetWidth(30)

	if got := m.columns[0].width; got != 40 {
		t.Errorf("fixed width = %d, want 40", got)
	}
	if got := m.columns[1].width; got != 1 {
		t.Errorf("flex width = %d, want 1", got)
	}
}

func TestFilterInputWidth(t *testing.T) {
	m := New([]Column{NewFlexColumn("name", "Name", 1)}).WithTargetWidth(20)
	if got := m.filterInput.Width(); got != 20 {
		t.Errorf("filter input width = %d, want 20", got)
	}

	m.Styles.Base = lg.NewStyle().Padding(0, 2)
	m.Styles.Footer = lg.NewStyle().Padding(0, 1)
	m = m.WithTargetWidth(100)
	if got := m.filterInput.Width(); got != 94 {
		t.Errorf("filter input width = %d, want 94", got)
	}
}

func TestViewUsesVerticalFrameForHeight(t *testing.T) {
	m := New([]Column{NewFlexColumn("name", "Name", 1)}).
		WithRows([]Row{NewRow(RowData{"name": "alpha"})})
	m.Styles.Base = lg.NewStyle().Padding(1, 2)
	m = m.WithTargetWidth(30).WithMinimumHeight(8)

	view := m.View()
	if got := lg.Height(view); got != 8 {
		t.Errorf("view height = %d, want 8:\n%s", got, view)
	}
}

func TestViewRendersHeadersRowsAndHeight(t *testing.T) {
	m := New(testColumns()).
		WithRows(testRows()[:2]).
		WithTargetWidth(30).
		WithMinimumHeight(5)

	view := m.View()
	for _, want := range []string{"Name", "Port", "bravo", "10"} {
		if !strings.Contains(view, want) {
			t.Errorf("view does not contain %q:\n%s", want, view)
		}
	}
	if got := lg.Height(view); got != 5 {
		t.Errorf("view height = %d, want 5:\n%s", got, view)
	}
}

func TestViewRequiresWidthAndHeight(t *testing.T) {
	m := New(testColumns()).WithRows(testRows())
	if m.View() != "" {
		t.Error("table should render empty without a size")
	}
}

func TestRenderRowsZeroHeight(t *testing.T) {
	m := New(testColumns()).WithRows(testRows())
	if got := m.renderRows(0); got != "" {
		t.Errorf("renderRows(0) = %q, want empty", got)
	}
	if got := m.renderRows(-1); got != "" {
		t.Errorf("renderRows(-1) = %q, want empty", got)
	}
}

func TestInnerHeight(t *testing.T) {
	m := New(testColumns()).WithRows(testRows()).
		WithTargetWidth(30).
		WithMinimumHeight(5)

	if got := m.innerHeight(); got != 4 {
		t.Errorf("innerHeight = %d, want 4", got)
	}
	if got := m.innerHeight(); got != 4 {
		t.Errorf("innerHeight after second call = %d, want 4", got)
	}

	m = m.WithMinimumHeight(2)
	if got := m.innerHeight(); got != 1 {
		t.Errorf("innerHeight after resize = %d, want 1", got)
	}
}

func TestViewZeroHeight(t *testing.T) {
	m := New(testColumns()).WithRows(testRows()).WithTargetWidth(30)
	if got := m.View(); got != "" {
		t.Errorf("View() = %q, want empty with zero height", got)
	}
}

func TestViewHeightSmallerThanHeader(t *testing.T) {
	m := New(testColumns()).WithRows(testRows()).
		WithTargetWidth(30).
		WithMinimumHeight(1)

	view := m.View()
	if got := lg.Height(view); got != 1 {
		t.Errorf("view height = %d, want 1:\n%s", got, view)
	}
	if strings.Contains(view, "bravo") {
		t.Errorf("view should not render rows when the header fills the height:\n%s", view)
	}
}

func TestViewResize(t *testing.T) {
	m := New(testColumns()).WithRows(testRows()).
		WithTargetWidth(30).
		WithMinimumHeight(5)
	if got := lg.Height(m.View()); got != 5 {
		t.Fatalf("first view height = %d, want 5", got)
	}

	m = m.WithTargetWidth(20).WithMinimumHeight(3)
	if got := lg.Height(m.View()); got != 3 {
		t.Errorf("resized view height = %d, want 3", got)
	}
}

func TestRowCounts(t *testing.T) {
	m := New(testColumns()).WithRows(testRows())
	if m.TotalRowCount() != 3 {
		t.Errorf("TotalRowCount = %d, want 3", m.TotalRowCount())
	}
	if m.VisibleRowCount() != 3 {
		t.Errorf("VisibleRowCount = %d, want 3", m.VisibleRowCount())
	}
}

func TestHelpIncludesNavigation(t *testing.T) {
	m := New(testColumns())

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

func TestTruncate(t *testing.T) {
	left := lg.NewStyle()
	right := lg.NewStyle().Align(lg.Right)
	padded := lg.NewStyle().Padding(0, 1)

	tests := []struct {
		name     string
		in       string
		maxWidth int
		style    lg.Style
		want     string
		limit    int
	}{
		{"fits", "abc", 5, left, "abc", 5},
		{"left ascii", "abcdefghij", 5, left, "abcd…", 5},
		{"right ascii", "abcdefghij", 5, right, "…ghij", 5},
		{"left padded", "abcdefghij", 5, padded, "ab…", 3},
		{"right padded", "abcdefghij", 5, right.Padding(0, 1), "…ij", 3},
		{"left one cell", "abcdefghij", 1, left, "…", 1},
		{"right one cell", "abcdefghij", 1, right, "…", 1},
		{"zero width", "abcdefghij", 0, left, "", 0},
		{"frame too wide", "abcdefghij", 3, lg.NewStyle().Padding(0, 2), "", 0},
		{"left cjk", "日本語", 4, left, "日…", 4},
		{"right cjk", "日本語", 4, right, "…語", 4},
		{"left cjk narrow", "日本語", 2, left, "…", 2},
		{"right cjk narrow", "日本語", 2, right, "…", 2},
		{"left emoji", "🍎🍌🍇", 4, left, "🍎…", 4},
		{"right emoji", "🍎🍌🍇", 4, right, "…🍇", 4},
		{"left combining", "e\u0301e\u0301e\u0301", 2, left, "e\u0301…", 2},
		{"right combining", "e\u0301e\u0301e\u0301", 2, right, "…e\u0301", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncate(tt.in, tt.maxWidth, tt.style)
			if got != tt.want {
				t.Errorf("truncate(%q, %d) = %q, want %q", tt.in, tt.maxWidth, got, tt.want)
			}
			if !utf8.ValidString(got) {
				t.Errorf("truncate(%q, %d) = %q, invalid UTF-8", tt.in, tt.maxWidth, got)
			}
			if width := lg.Width(got); width > tt.limit {
				t.Errorf("truncate(%q, %d) width = %d, want <= %d", tt.in, tt.maxWidth, width, tt.limit)
			}
		})
	}
}
