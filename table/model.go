package table

import (
	"slices"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Model is a filterable, sortable table component for Bubble Tea.
//
// Model is not a [tea.Model]: Update returns a new Model and View returns a string.
// Embed it in your own tea.Model and wrap View with tea.NewView.
type Model struct {
	// Core data
	columns []Column
	rows    []Row
	allRows []Row // stores all rows for filtering

	// Display
	width  int
	height int

	// Keys defines the table key bindings.
	Keys KeyMap

	// Styles defines the table visual styles.
	Styles Styles

	// Focus and state
	focused            bool
	cursor             int // selected row index
	scrollOffset       int // first visible row index
	filterInputFocused bool

	// Filtering
	filteringEnabled bool
	filterInput      textinput.Model
	filterText       string

	// Sorting
	sortColumn string
	sortAsc    bool
}

// New returns a focused table with the given columns.
func New(columns []Column) Model {
	ti := textinput.New()
	ti.Placeholder = "filter..."
	ti.SetWidth(30)

	return Model{
		columns:          slices.Clone(columns),
		rows:             []Row{},
		allRows:          []Row{},
		focused:          true,
		cursor:           0,
		scrollOffset:     0,
		Keys:             DefaultKeyMap(),
		Styles:           DefaultStyles(),
		filterInput:      ti,
		filteringEnabled: false,
		filterText:       "",
		sortColumn:       "",
		sortAsc:          true,
	}
}

// WithFiltering enables or disables the filter input.
// Columns must also be marked filterable with [Column.WithFiltering].
func (m Model) WithFiltering(filtered bool) Model {
	m.filteringEnabled = filtered
	return m
}

// WithRows replaces the rows. The slice is copied.
func (m Model) WithRows(rows []Row) Model {
	m.allRows = slices.Clone(rows)
	m.applyFilterAndSort(false)
	return m
}

// WithColumns replaces the columns. The slice is copied and the active filter and sort are reapplied.
func (m Model) WithColumns(columns []Column) Model {
	m.columns = slices.Clone(columns)
	m.calculateColumnWidths()
	m.applyFilterAndSort(false)
	return m
}

// WithHeight sets the total table height including the header and footer.
func (m Model) WithHeight(height int) Model {
	if m.height == height {
		return m
	}
	m.height = height
	m.updateScrollOffset()
	return m
}

// WithWidth sets the table width in cells and recalculates flex column widths.
func (m Model) WithWidth(width int) Model {
	if m.width != width {
		m.width = width
		m.calculateColumnWidths()
	} else {
		m.width = width
	}
	m.updateFilterInputWidth()
	return m
}

// WithSize sets the table width and height.
// It is equivalent to [Model.WithWidth] followed by [Model.WithHeight].
func (m Model) WithSize(width, height int) Model {
	return m.WithWidth(width).WithHeight(height)
}

func (m *Model) updateFilterInputWidth() {
	width := m.width - m.Styles.Base.GetHorizontalFrameSize() - m.Styles.Footer.GetHorizontalFrameSize()
	width -= m.Styles.FilterInputFocused.GetHorizontalFrameSize()
	// The textinput width excludes its prompt and virtual cursor.
	width -= lg.Width(m.filterInput.Prompt) + 1
	if width < 1 {
		width = 1
	}
	m.filterInput.SetWidth(width)
}

// Focus sets whether the table handles key and mouse input. Filter input focus is separate.
func (m *Model) Focus(focus bool) {
	m.focused = focus
}

// IsFocused returns the focus state of the table.
func (m Model) IsFocused() bool {
	return m.focused
}

// IsFiltered returns whether a filter is currently applied.
func (m Model) IsFiltered() bool {
	return m.filterText != ""
}

// IsFilterInputFocused returns whether the filter text input is focused.
func (m Model) IsFilterInputFocused() bool {
	return m.filterInputFocused
}

// TotalRowCount returns the total number of rows without filtering.
func (m Model) TotalRowCount() int {
	return len(m.allRows)
}

// VisibleRowCount returns the number of rows taking filtering into account.
func (m Model) VisibleRowCount() int {
	return len(m.rows)
}

// SelectedIndex returns the index of the currently selected row.
func (m Model) SelectedIndex() int {
	return m.cursor
}

// SelectedRow returns the currently selected row, or a zero Row when there are no rows.
func (m Model) SelectedRow() Row {
	if len(m.rows) > 0 { // safety
		return m.rows[m.cursor]
	}
	return Row{}
}

// SortByAsc sorts the visible rows by column key in ascending order using the
// column's SortFunc. Pass an empty key to clear sorting.
func (m Model) SortByAsc(column string) Model {
	m.sortColumn = column
	m.sortAsc = true
	m.applyFilterAndSort(false)
	return m
}

// SortByDesc sorts the visible rows by column key in descending order using the
// column's SortFunc. Pass an empty key to clear sorting.
func (m Model) SortByDesc(column string) Model {
	m.sortColumn = column
	m.sortAsc = false
	m.applyFilterAndSort(false)
	return m
}

// applyFilterAndSort applies both filtering and sorting to allRows.
// resetScroll should be true only when the filter changed, so sorting and row
// updates keep the user's position.
func (m *Model) applyFilterAndSort(resetScroll bool) {
	// First filter
	filtered := make([]Row, len(m.allRows))
	copy(filtered, m.allRows)
	if m.filteringEnabled && m.filterText != "" {
		filtered = m.filterRows(m.allRows, m.filterText)
	} else {
		for i := range filtered {
			filtered[i].matchCache = matchInfo{}
		}
	}

	// Then sort
	if m.sortColumn != "" {
		var sortFunc SortFunc
		for _, col := range m.columns {
			if col.Key() == m.sortColumn {
				sortFunc = col.GetSortFunc()
				break
			}
		}

		if sortFunc != nil {
			slices.SortStableFunc(filtered, func(a, b Row) int {
				valA := a.Data[m.sortColumn]
				valB := b.Data[m.sortColumn]
				cmp := sortFunc(valA, valB)
				// Reverse if descending
				if !m.sortAsc {
					cmp = -cmp
				}
				return cmp
			})
		}
	}

	m.rows = filtered

	if resetScroll {
		m.cursor = 0
		m.scrollOffset = 0
		return
	}

	// Keep the cursor valid, then keep it inside the visible window.
	if len(m.rows) == 0 {
		m.cursor = 0
	} else if m.cursor >= len(m.rows) {
		m.cursor = len(m.rows) - 1
	}
	m.updateScrollOffset()
}

// matchRunes returns the rune indices of the first case-insensitive match.
func matchRunes(value, query string) []int {
	if query == "" {
		return nil
	}

	valueRunes := []rune(value)
	queryRunes := []rune(query)
	if len(queryRunes) > len(valueRunes) {
		return nil
	}

	for i := 0; i <= len(valueRunes)-len(queryRunes); i++ {
		matched := true
		for j, qr := range queryRunes {
			if unicode.ToLower(valueRunes[i+j]) != unicode.ToLower(qr) {
				matched = false
				break
			}
		}
		if matched {
			indices := make([]int, len(queryRunes))
			for j := range indices {
				indices[j] = i + j
			}
			return indices
		}
	}

	return nil
}

// filterRows filters rows based on the search text
func (m *Model) filterRows(rows []Row, search string) []Row {
	if search == "" {
		return rows
	}

	var filtered []Row

	for _, row := range rows {
		info := matchInfo{cellMatches: make(map[string][]int)}

		for _, col := range m.columns {
			if !col.IsFilterable() {
				continue
			}
			if indices := matchRunes(row.GetString(col.Key()), search); len(indices) > 0 {
				info.cellMatches[col.Key()] = indices
				info.hasMatch = true
			}
		}

		row.matchCache = info
		if info.hasMatch {
			filtered = append(filtered, row)
		}
	}

	return filtered
}

// updateScrollOffset adjusts scrollOffset to ensure cursor is visible
func (m *Model) updateScrollOffset() {
	height := m.innerHeight()
	if height > 0 && len(m.rows) > height {
		// Cursor below visible area - scroll down
		if m.cursor >= m.scrollOffset+height {
			m.scrollOffset = m.cursor - height + 1
		}
		// Cursor above visible area - scroll up
		if m.cursor < m.scrollOffset {
			m.scrollOffset = m.cursor
		}
		// Clamp scrollOffset to valid bounds
		maxOffset := len(m.rows) - height
		if m.scrollOffset > maxOffset {
			m.scrollOffset = maxOffset
		}
		if m.scrollOffset < 0 {
			m.scrollOffset = 0
		}
	} else {
		m.scrollOffset = 0
	}
}

// small helper to create a tea.Cmd from a custom tea.Msg
func createCmd(msg any) tea.Cmd {
	return func() tea.Msg {
		return msg
	}
}

// Update handles key and mouse messages and returns the updated model and an optional command.
// The parent decides how to handle quit and app-specific keys.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if m.focused == false {
		return m, nil
	}
	var cmd tea.Cmd
	var cmds []tea.Cmd

	if m.filterInputFocused {
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch {
			case key.Matches(msg, m.Keys.FilterBlur):
				m.filterInputFocused = false
				m.filterInput.Blur()
				m.updateScrollOffset()
				cmd = createCmd(FilterInputBlurredMsg{})
				cmds = append(cmds, cmd)
			default:
				m.filterInput, cmd = m.filterInput.Update(msg)
				cmds = append(cmds, cmd)
				m.filterText = m.filterInput.Value()
				m.applyFilterAndSort(true)
			}
		}
	} else {
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch {
			case key.Matches(msg, m.Keys.Up):
				if m.cursor > 0 {
					m.cursor--
					m.updateScrollOffset()
					cmd = createCmd(RowSelectedMsg{Index: m.cursor})
					cmds = append(cmds, cmd)
				}
			case key.Matches(msg, m.Keys.Down):
				if m.cursor < len(m.rows)-1 {
					m.cursor++
					m.updateScrollOffset()
					cmd = createCmd(RowSelectedMsg{Index: m.cursor})
					cmds = append(cmds, cmd)
				}
			case key.Matches(msg, m.Keys.Filter) && m.filteringEnabled:
				m.filterInputFocused = true
				m.filterInput.Focus()
				m.updateScrollOffset()
				cmd = textinput.Blink
				cmds = append(cmds, cmd)
				cmd = createCmd(FilterInputFocusedMsg{})
				cmds = append(cmds, cmd)
			case key.Matches(msg, m.Keys.FilterClear):
				m.filterText = ""
				m.filterInput.Reset()
				m.applyFilterAndSort(true)
				cmd = createCmd(FilterInputClearedMsg{})
				cmds = append(cmds, cmd)
			}
		case tea.MouseWheelMsg:
			switch msg.Button {
			case tea.MouseWheelUp:
				if m.cursor > 0 {
					m.cursor--
					m.updateScrollOffset()
					cmd = createCmd(RowSelectedMsg{Index: m.cursor})
					cmds = append(cmds, cmd)
				}
			case tea.MouseWheelDown:
				if m.cursor < len(m.rows)-1 {
					m.cursor++
					m.updateScrollOffset()
					cmd = createCmd(RowSelectedMsg{Index: m.cursor})
					cmds = append(cmds, cmd)
				}
			}
		}
	}

	return m, tea.Batch(cmds...)
}

func (m Model) layout() (header, footer string, height int) {
	if m.width == 0 || m.height == 0 {
		return "", "", 0
	}

	header = m.renderHeader()
	if m.isFooterActive() {
		footer = m.renderFooter()
	}

	height = m.height - lg.Height(header) - m.Styles.Base.GetVerticalFrameSize()
	if footer != "" {
		height -= lg.Height(footer)
	}
	if height < 0 {
		height = 0
	}
	return header, footer, height
}

func (m Model) innerHeight() int {
	_, _, height := m.layout()
	return height
}

// View renders the table. It returns an empty string until both width and height are set.
func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	header, footer, height := m.layout()
	var sections []string

	if header != "" {
		sections = append(sections, header)
	}

	rows := m.renderRows(height)
	if rows == "" && height > 0 {
		rows = m.renderEmptyRows(height)
	} else if rows != "" {
		if padding := height - lg.Height(rows); padding > 0 {
			rows += "\n" + m.renderEmptyRows(padding)
		}
	}
	if rows != "" {
		sections = append(sections, rows)
	}

	if footer != "" {
		sections = append(sections, footer)
	}

	return m.Styles.Base.Render(lg.JoinVertical(lg.Left, sections...))
}

// renderHeader renders the column headers
func (m Model) renderHeader() string {
	var s = &m.Styles
	var cells []string

	rowstyle := s.Header.Inherit(s.Base.UnsetBorderStyle())
	cellstyle := s.HeaderCell.Inherit(rowstyle.UnsetBorderStyle())

	for _, col := range m.columns {
		width := col.width
		title := truncate(col.Title(), width, cellstyle)
		cell := cellstyle.Width(width).Render(title)
		cells = append(cells, cell)
	}

	return rowstyle.Render(strings.Join(cells, ""))
}

func (m Model) isFooterActive() bool {
	if m.filteringEnabled {
		return m.filterInputFocused || m.filterText != ""
	}
	return false
}

// renderFooter renders the filter input
func (m Model) renderFooter() string {
	var s = &m.Styles
	var footer string

	rowstyle := s.Footer.Inherit(s.Base.UnsetBorderStyle())
	width := m.width - s.Base.GetHorizontalFrameSize()

	if m.filterInputFocused {
		style := s.FilterInputFocused.Inherit(rowstyle.UnsetBorderStyle())
		contentWidth := width - rowstyle.GetHorizontalFrameSize() - style.GetHorizontalFrameSize()
		footer = style.Render(ansi.Truncate(m.filterInput.View(), contentWidth, ""))
	} else if m.filterText != "" {
		style := s.FilterInputBlurred.Inherit(rowstyle.UnsetBorderStyle())
		contentWidth := width - rowstyle.GetHorizontalFrameSize() - style.GetHorizontalFrameSize()
		footer = style.Render(ansi.Truncate("/ "+m.filterText, contentWidth, "…"))
	}

	return rowstyle.Width(width).Render(footer)
}

// renderRows renders the data rows
func (m Model) renderRows(innerHeight int) string {
	if innerHeight <= 0 {
		return ""
	}

	var rows []string

	startIdx := 0
	endIdx := len(m.rows)

	if len(m.rows) > innerHeight {
		startIdx = m.scrollOffset
		if startIdx < 0 {
			startIdx = 0
		}
		if startIdx > len(m.rows) {
			startIdx = len(m.rows)
		}
		endIdx = startIdx + innerHeight
		if endIdx > len(m.rows) {
			endIdx = len(m.rows)
		}
	}

	for i := startIdx; i < endIdx; i++ {
		row := m.rows[i]
		rowStr := m.renderRow(row, i == m.cursor)
		rows = append(rows, rowStr)
	}

	return strings.Join(rows, "\n")
}

// renderRow renders a single row
func (m Model) renderRow(row Row, isSelected bool) string {
	var s = &m.Styles
	var cells []string

	// Inherit doesn't do margins and paddins but Inline() will block the rendering of
	// future margins and paddings found in the cell and column styles.
	// So we Inherit without Borders to get the style stacking to work
	rowstyle := s.Row.Inherit(s.Base.UnsetBorderStyle())
	if isSelected {
		rowstyle = s.Selected.Inherit(rowstyle)
	}

	for _, col := range m.columns {
		style := s.RowCell.Inherit(rowstyle)
		if col.isStyled {
			style = col.style.Inherit(rowstyle)
		}
		value := row.GetString(col.Key())
		value = truncate(value, col.width, style)

		// Check if this cell has a cached filter match
		if row.matchCache.hasMatch {
			if matchRange, ok := row.matchCache.cellMatches[col.Key()]; ok {
				unmatched := style.Inline(true)
				matched := s.FilterMatch.Inherit(unmatched)
				value = lg.StyleRunes(value, matchRange, matched, unmatched)
			}
		}

		cell := style.Width(col.width).Render(value)
		cells = append(cells, cell)
	}

	return rowstyle.Render(strings.Join(cells, ""))
}

// renderRow renders a single empty row (for padding)
func (m Model) renderEmptyRows(num int) string {
	var s = &m.Styles
	var cells []string
	var rows []string

	rowstyle := lg.NewStyle().Inherit(s.Base.UnsetBorderStyle())

	for _, col := range m.columns {
		cell := rowstyle.Width(col.width).Render("")
		cells = append(cells, cell)
	}
	row := strings.Join(cells, "")

	for i := 0; i < num; i++ {
		rows = append(rows, row)
	}

	return strings.Join(rows, "\n")
}

// calculateColumnWidths calculates widths for each column
func (m *Model) calculateColumnWidths() {
	if len(m.columns) == 0 || m.width == 0 {
		return
	}

	// Account for borders, etc if present
	availableWidth := m.width - m.Styles.Base.GetHorizontalFrameSize()

	// Calculate total flex and fixed widths
	totalFlex := 0
	fixedWidth := 0

	for _, col := range m.columns {
		if col.IsFlex() {
			totalFlex += col.FlexFactor()
		} else {
			fixedWidth += col.Width()
		}
	}

	if totalFlex == 0 {
		return
	}

	// Calculate widths
	remainingWidth := availableWidth - fixedWidth

	var totalCalculatedWidth int
	flexColumnIndices := []int{}

	for i, col := range m.columns {
		if col.IsFlex() {
			flexColumnIndices = append(flexColumnIndices, i)
			width := (col.FlexFactor() * remainingWidth) / totalFlex

			if width < 1 {
				width = 1
			}

			m.columns[i].width = width
			totalCalculatedWidth += width
		} else {
			totalCalculatedWidth += col.Width()
		}
	}

	// Distribute any remaining leftover width to flex columns
	leftOverWidth := availableWidth - totalCalculatedWidth
	for _, i := range flexColumnIndices {
		if leftOverWidth <= 0 {
			break
		}
		m.columns[i].width++
		leftOverWidth--
	}
}

// truncate truncates a string to fit within maxWidth accounting for style
func truncate(s string, maxWidth int, style lg.Style) string {
	if maxWidth <= 0 {
		return ""
	}

	width := lg.Width(s)
	availableWidth := maxWidth - style.GetHorizontalFrameSize()
	if width <= availableWidth {
		return s
	}
	if availableWidth <= 0 {
		return ""
	}

	const ellipsis = "…"
	if style.GetAlign() == lg.Right {
		bodyWidth := availableWidth - lg.Width(ellipsis)
		n := width - bodyWidth
		body := ansi.TruncateLeft(s, n, "")
		for n < width && lg.Width(body) > bodyWidth {
			n += 1
			body = ansi.TruncateLeft(s, n, "")
		}
		return ellipsis + body
	}

	return ansi.Truncate(s, availableWidth, ellipsis)
}
