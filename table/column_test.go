package table

import (
	"cmp"
	"testing"
)

var _ SortFunc = defaultSortFunc

func TestNewColumn(t *testing.T) {
	c := NewColumn("name", "Name", 10)

	if got := c.Key(); got != "name" {
		t.Errorf("Key = %q, want name", got)
	}
	if got := c.Title(); got != "Name" {
		t.Errorf("Title = %q, want Name", got)
	}
	if got := c.Width(); got != 10 {
		t.Errorf("Width = %d, want 10", got)
	}
	if c.IsFlex() {
		t.Error("fixed column should not be flex")
	}
	if c.IsFilterable() {
		t.Error("new column should not be filterable")
	}
	if c.GetSortFunc() == nil {
		t.Error("new column should have a default sort function")
	}
}

func TestNewFlexColumn(t *testing.T) {
	c := NewFlexColumn("name", "Name", 3)

	if !c.IsFlex() {
		t.Error("flex column should be flex")
	}
	if got := c.FlexFactor(); got != 3 {
		t.Errorf("FlexFactor = %d, want 3", got)
	}
}

func TestColumnOptions(t *testing.T) {
	sortFunc := func(a, b any) int { return 0 }
	c := NewColumn("name", "Name", 10).
		WithFiltering(true).
		WithTitle("Service").
		WithSortFunc(sortFunc)

	if !c.IsFilterable() {
		t.Error("column should be filterable")
	}
	if got := c.Title(); got != "Service" {
		t.Errorf("Title = %q, want Service", got)
	}
	if c.GetSortFunc() == nil {
		t.Fatal("sort function should be set")
	}
	if got := c.GetSortFunc()(1, 2); got != 0 {
		t.Errorf("sort function result = %d, want 0", got)
	}
}

func TestColumnSortFunc(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		c := NewColumn("port", "Port", 6)
		fn := c.GetSortFunc()
		if fn == nil {
			t.Fatal("default sort function is nil")
		}
		if got := fn(2, 10); got != -1 {
			t.Errorf("fn(2, 10) = %d, want -1", got)
		}
		if got := fn(10, 2); got != 1 {
			t.Errorf("fn(10, 2) = %d, want 1", got)
		}
		if got := fn(2, 2); got != 0 {
			t.Errorf("fn(2, 2) = %d, want 0", got)
		}
	})

	t.Run("custom overrides default", func(t *testing.T) {
		c := NewColumn("name", "Name", 10).WithSortFunc(func(a, b any) int {
			return cmp.Compare(a.(string), b.(string))
		})
		fn := c.GetSortFunc()
		if got := fn("a", "b"); got != -1 {
			t.Errorf("fn(a, b) = %d, want -1", got)
		}
		if got := fn("b", "a"); got != 1 {
			t.Errorf("fn(b, a) = %d, want 1", got)
		}
		if got := fn("a", "a"); got != 0 {
			t.Errorf("fn(a, a) = %d, want 0", got)
		}
	})
}

func TestDefaultSortFunc(t *testing.T) {
	tests := []struct {
		name string
		a    any
		b    any
		want int
	}{
		{name: "both nil", a: nil, b: nil, want: 0},
		{name: "a nil", a: nil, b: 1, want: -1},
		{name: "b nil", a: 1, b: nil, want: 1},
		{name: "ints", a: 2, b: 10, want: -1},
		{name: "floats", a: 2.5, b: 2.0, want: 1},
		{name: "mixed numeric", a: 2, b: 2.5, want: -1},
		{name: "unsigned vs signed", a: uint(3), b: 2, want: 1},
		{name: "negative ints", a: -2, b: -10, want: 1},
		{name: "numeric vs string", a: 10, b: "2", want: -1},
		{name: "string vs numeric", a: "2", b: 10, want: 1},
		{name: "case insensitive equal", a: "ALPHA", b: "alpha", want: 0},
		{name: "case insensitive order", a: "alpha", b: "Bravo", want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := defaultSortFunc(tt.a, tt.b); got != tt.want {
				t.Errorf("defaultSortFunc(%v, %v) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestToFloat64(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want float64
		ok   bool
	}{
		{"int", int(42), 42, true},
		{"negative int", int(-7), -7, true},
		{"int8 min", int8(-128), -128, true},
		{"int16", int16(300), 300, true},
		{"int32", int32(-300), -300, true},
		{"int64", int64(1 << 40), 1 << 40, true},
		{"uint", uint(42), 42, true},
		{"uint8 max", uint8(255), 255, true},
		{"uint16", uint16(65535), 65535, true},
		{"uint32", uint32(4000000000), 4000000000, true},
		{"uint64", uint64(1 << 40), 1 << 40, true},
		{"float32", float32(1.5), 1.5, true},
		{"float64", -2.25, -2.25, true},
		{"zero", 0, 0, true},
		{"numeric string", "42", 0, false},
		{"bool", true, 0, false},
		{"nil", nil, 0, false},
		{"struct", struct{}{}, 0, false},
		{"slice", []int{1}, 0, false},
		{"complex", complex(1, 2), 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := toFloat64(tt.in)
			if got != tt.want || ok != tt.ok {
				t.Errorf("toFloat64(%v) = (%v, %v), want (%v, %v)", tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}
