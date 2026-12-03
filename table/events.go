package table

// RowSelectedMsg is sent when the selected row changes because of cursor movement.
// Sorting, filtering, and row updates can change SelectedRow without emitting this message.
type RowSelectedMsg struct {
	// The current index of the selected row
	Index int
}

// FilterInputFocusedMsg is sent when the filter input is put into focus with the [KeyMap.Filter] key
type FilterInputFocusedMsg struct{}

// FilterInputBlurredMsg is sent when the filter input is put out of focus with the [KeyMap.FilterBlur] key
type FilterInputBlurredMsg struct{}

// FilterInputClearedMsg is sent when the filter is cleared with the [KeyMap.FilterClear] key
type FilterInputClearedMsg struct{}
