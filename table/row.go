package table

import "fmt"

// RowData maps column keys to cell values. Values are rendered with fmt.Sprintf("%v").
// Extra keys are ignored by columns that do not reference them.
type RowData map[string]any

type matchInfo struct {
	cellMatches map[string][]int
	hasMatch    bool
}

// Row holds the data for one table row.
type Row struct {
	// Data maps column keys to cell values.
	Data       RowData
	matchCache matchInfo
}

// NewRow creates a new row from [RowData]
func NewRow(data RowData) Row {
	return Row{Data: data}
}

// Get returns a value from the row by column key
func (r Row) Get(key string) any {
	return r.Data[key]
}

// GetString returns the value formatted with fmt.Sprintf("%v"), or an empty
// string if the key is missing.
func (r Row) GetString(key string) string {
	if val, ok := r.Data[key]; ok {
		return fmt.Sprintf("%v", val)
	}
	return ""
}
