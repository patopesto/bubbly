package table

import "fmt"

// RowData represents a single row's data as a map from column key to value
type RowData map[string]any

type matchInfo struct {
	cellMatches map[string][]int
	hasMatch    bool
}

// Row represents a table row
type Row struct {
	Data       RowData
	matchCache matchInfo // Stores filter match positions for this row
}

// NewRow creates a new row from RowData
func NewRow(data RowData) Row {
	return Row{Data: data}
}

// Get returns a value from the row by column key
func (r Row) Get(key string) any {
	return r.Data[key]
}

// GetString returns a string value from the row by column key
func (r Row) GetString(key string) string {
	if val, ok := r.Data[key]; ok {
		return fmt.Sprintf("%v", val)
	}
	return ""
}
