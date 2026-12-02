package table

import "testing"

func TestRowGet(t *testing.T) {
	row := NewRow(RowData{"name": "alpha", "port": 22})

	if got := row.Get("name"); got != "alpha" {
		t.Errorf("Get(name) = %v, want alpha", got)
	}
	if got := row.Get("port"); got != 22 {
		t.Errorf("Get(port) = %v, want 22", got)
	}
	if got := row.Get("missing"); got != nil {
		t.Errorf("Get(missing) = %v, want nil", got)
	}
}

func TestRowGetString(t *testing.T) {
	row := NewRow(RowData{"name": "alpha", "port": 22})

	if got := row.GetString("name"); got != "alpha" {
		t.Errorf("GetString(name) = %q, want alpha", got)
	}
	if got := row.GetString("port"); got != "22" {
		t.Errorf("GetString(port) = %q, want 22", got)
	}
	if got := row.GetString("missing"); got != "" {
		t.Errorf("GetString(missing) = %q, want empty", got)
	}
}
