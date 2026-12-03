package main

import (
	"log"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"

	"gitlab.com/patopest/bubbly/table"
)

const title = "bubbly · table"

var (
	keyQuit = key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	)
	keyHelp = key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	)
	keySortAsc = key.NewBinding(
		key.WithKeys("1"),
		key.WithHelp("1", "sort name ↑"),
	)
	keySortDesc = key.NewBinding(
		key.WithKeys("2"),
		key.WithHelp("2", "sort name ↓"),
	)
)

type model struct {
	table  table.Model
	help   help.Model
	width  int
	height int
}

func newModel() model {
	styles := table.DefaultStyles()
	styles.Base = styles.Base.
		BorderStyle(lg.RoundedBorder()).
		BorderForeground(lg.Color("240"))
	styles.Header = styles.Header.
		Bold(true).
		Foreground(lg.Color("212")).
		Border(lg.NormalBorder(), false, false, true, false).
		BorderForeground(lg.Color("240"))
	styles.HeaderCell = styles.HeaderCell.PaddingRight(1)
	styles.RowCell = styles.RowCell.PaddingRight(1)
	styles.Selected = styles.Selected.
		Background(lg.Color("57")).
		Foreground(lg.Color("255"))
	styles.Footer = styles.Footer.
		Border(lg.NormalBorder(), true, false, false, false).
		BorderForeground(lg.Color("240"))
	styles.FilterMatch = styles.FilterMatch.
		Foreground(lg.Color("212")).
		Bold(true)
	styles.FilterInputFocused = styles.FilterInputFocused.Foreground(lg.Color("255"))
	styles.FilterInputBlurred = styles.FilterInputBlurred.Foreground(lg.Color("244"))

	portStyle := lg.NewStyle().Align(lg.Right).PaddingRight(1)
	columns := []table.Column{
		table.NewFlexColumn("name", "Name", 18).WithFiltering(true),
		table.NewFlexColumn("service", "Service", 14).WithFiltering(true),
		table.NewFlexColumn("host", "Host", 18).WithFiltering(true),
		table.NewColumn("port", "Port", 6).WithStyle(portStyle),
	}
	rows := []table.Row{
		table.NewRow(table.RowData{"name": "Asterix", "service": "device_info", "host": "asterix.local", "port": 9356}),
		table.NewRow(table.RowData{"name": "Obelix", "service": "ssh", "host": "obelix.local", "port": 22}),
		table.NewRow(table.RowData{"name": "Idefix", "service": "esphomelib", "host": "idefix.local", "port": 6543}),
		table.NewRow(table.RowData{"name": "Panoramix", "service": "esphomelib", "host": "panoramix.local", "port": 6543}),
		table.NewRow(table.RowData{"name": "Abraracourcix", "service": "printer", "host": "abraracourcix.local", "port": 1}),
		table.NewRow(table.RowData{"name": "Falbala", "service": "smb", "host": "falbala.local", "port": 445}),
		table.NewRow(table.RowData{"name": "Assurancetourix", "service": "airplay", "host": "assurancetourix.local", "port": 7000}),
		table.NewRow(table.RowData{"name": "Cacofonix", "service": "http", "host": "cacofonix.local", "port": 80}),
	}

	t := table.New(columns).
		WithFiltering(true).
		WithRows(rows)
	t.Styles = styles
	t.Focus(true)

	h := help.New()
	h.ShortSeparator = "  ·  "
	h.Styles.ShortKey = lg.NewStyle().Foreground(lg.Color("212"))
	h.Styles.ShortDesc = lg.NewStyle().Foreground(lg.Color("244"))

	return model{table: t, help: h}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.SetWidth(msg.Width)
		m.resize()
		return m, nil

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.table.IsFilterInputFocused() {
			var cmd tea.Cmd
			m.table, cmd = m.table.Update(msg)
			return m, cmd
		}
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "1":
			m.table = m.table.SortByAsc("name")
			return m, nil
		case "2":
			m.table = m.table.SortByDesc("name")
			return m, nil
		case "?":
			m.help.ShowAll = !m.help.ShowAll
			m.resize()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	content := lg.JoinVertical(
		lg.Left,
		m.table.View(),
		m.help.View(m),
	)
	view := tea.NewView(content)
	view.AltScreen = true
	view.WindowTitle = title
	return view
}

func (m model) ShortHelp() []key.Binding {
	keys := m.table.ShortHelp()
	return append(keys, keySortAsc, keySortDesc, keyHelp, keyQuit)
}

func (m model) FullHelp() [][]key.Binding {
	keys := m.table.FullHelp()
	return append(keys, []key.Binding{keySortAsc, keySortDesc, keyHelp, keyQuit})
}

func (m *model) resize() {
	if m.width <= 0 || m.height <= 0 {
		return
	}
	height := m.height - lg.Height(m.help.View(*m))
	if height < 1 {
		height = 1
	}
	m.table = m.table.WithSize(m.width, height)
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		log.Fatal(err)
	}
}
