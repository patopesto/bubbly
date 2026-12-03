# table

Filterable, sortable table component for Bubble Tea.

## Quick Start

`table.Model` is a component, not a `tea.Model`: `Update` returns a
`table.Model` and `View` returns a string.

```go
type model struct {
    table table.Model
}

func newModel() model {
    columns := []table.Column{
        table.NewFlexColumn("name", "Name", 1).WithFiltering(true),
        table.NewColumn("port", "Port", 6),
    }
    rows := []table.Row{
        table.NewRow(table.RowData{"name": "alpha", "port": 22}),
    }

    return model{
        table: table.New(columns).
            WithFiltering(true).
            WithRows(rows),
    }
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        m.table = m.table.WithSize(msg.Width, msg.Height)
    }

    var cmd tea.Cmd
    m.table, cmd = m.table.Update(msg)
    return m, cmd
}

func (m model) View() tea.View {
    return tea.NewView(m.table.View())
}
```

## Sizing

Call `WithSize` on every `tea.WindowSizeMsg`, or use `WithWidth` and `WithHeight`.

- Flex columns need a width otherwise their width is zero.
- `View` returns an empty string until both width and height are set.
- `WithHeight` is the total table height. Header and footer space is subtracted from the row area.

## Filtering

Filtering requires enabling it on both the model and the columns:

```go
columns := []table.Column{
    table.NewColumn("name", "Name", 20).WithFiltering(true),
}
t := table.New(columns).
    WithFiltering(true).
    WithRows(rows)
```

Filtering is case-insensitive and highlights the first match in each filterable cell.
The footer shows the current filter and appears only while the filter is active or focused.

## Sorting

Sorting is app-driven. The table does not bind sort keys:

```go
m.table = m.table.SortByAsc("name")
m.table = m.table.SortByDesc("name")
m.table = m.table.SortByAsc("") // clear sorting
```

Use `Column.WithSortFunc` for a custom comparator. The default compares numbers numerically and strings case-insensitively.

## Styles and keys

```go
styles := table.DefaultStyles()
styles.Selected = styles.Selected.Background(lg.Color("57"))
m.table.Styles = styles

m.table.Keys = table.DefaultKeyMap()
```

`DefaultStyles` returns a plain starting point which can be overriden to your liking.

## Events

`Update` emits:

- `table.RowSelectedMsg` when the cursor moves
- `table.FilterInputFocusedMsg`
- `table.FilterInputBlurredMsg`
- `table.FilterInputClearedMsg`

Sorting, filtering, and row updates can change `SelectedRow` without a `RowSelectedMsg`.
Read `SelectedRow` when the current row matters.

## Limitations

- No horizontal scrolling. Cells truncate by display width with an ellipsis.
- Fixed columns can exceed a very narrow table.
- The table does not handle quit or app-specific keys. This has to be handles in the parent.