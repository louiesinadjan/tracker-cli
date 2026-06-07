package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/louiesinadjan/tracker/model"
)

// Navigation messages sent to the app model.
type openAddFormMsg struct{}
type openEditFormMsg struct{ app model.Application }
type openDeleteConfirmMsg struct{ app model.Application }
type openSettingsMsg struct{}

// SortDir is the sort direction for a column.
type SortDir int

const (
	// SortNone means no sort applied.
	SortNone SortDir = iota
	// SortAsc sorts ascending.
	SortAsc
	// SortDesc sorts descending.
	SortDesc
)

type sortState struct {
	col int
	dir SortDir
}

// TableModel is the home screen: a filterable, sortable application table.
type TableModel struct {
	apps      []model.Application
	filtered  []model.Application
	table     table.Model
	filter    textinput.Model
	filtering bool
	sort      sortState
	width     int
	height    int
}

var coreColumns = []string{"#", "Company", "Role", "Status", "Date Applied", "URL"}

var (
	tableHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	tableHelpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	tableBaseStyle   = lipgloss.NewStyle().BorderStyle(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("240"))
)

// NewTableModel creates a table view with the given applications.
func NewTableModel(apps []model.Application, width, height int) TableModel {
	fi := textinput.New()
	fi.Placeholder = "filter..."
	fi.CharLimit = 100

	m := TableModel{
		apps:   apps,
		filter: fi,
		width:  width,
		height: height,
	}
	m.filtered = apps
	m.rebuildTable()
	return m
}

func (m *TableModel) rebuildTable() {
	colW := m.columnWidths()
	cols := make([]table.Column, len(coreColumns))
	for i, name := range coreColumns {
		label := name
		if m.sort.col == i && i > 0 {
			switch m.sort.dir {
			case SortAsc:
				label += " ↑"
			case SortDesc:
				label += " ↓"
			}
		}
		cols[i] = table.Column{Title: label, Width: colW[i]}
	}

	rows := make([]table.Row, len(m.filtered))
	for i, a := range m.filtered {
		rows[i] = table.Row{
			fmt.Sprintf("%d", a.ID),
			a.Company,
			a.Role,
			a.Status.Name,
			a.DateApplied.Format("2006-01-02"),
			a.URL,
		}
	}

	t := table.New(
		table.WithColumns(cols),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(m.height-8),
	)
	s := table.DefaultStyles()
	s.Header = tableHeaderStyle
	s.Selected = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212")).Background(lipgloss.Color("236"))
	t.SetStyles(s)
	m.table = t
}

func (m *TableModel) columnWidths() []int {
	avail := m.width - 4
	fixed := 4 + 13 + 22
	remaining := avail - fixed
	if remaining < 9 {
		remaining = 9
	}
	third := remaining / 3
	return []int{4, third, third, remaining - 2*third, 13, 22}
}

func (m *TableModel) applyFilter() {
	q := strings.ToLower(m.filter.Value())
	if q == "" {
		m.filtered = m.apps
		return
	}
	out := make([]model.Application, 0, len(m.apps))
	for _, a := range m.apps {
		if strings.Contains(strings.ToLower(a.Company), q) ||
			strings.Contains(strings.ToLower(a.Role), q) ||
			strings.Contains(strings.ToLower(a.Status.Name), q) ||
			strings.Contains(strings.ToLower(a.URL), q) ||
			strings.Contains(strings.ToLower(a.Notes), q) {
			out = append(out, a)
		}
	}
	m.filtered = out
}

func (m *TableModel) cycleSort() {
	col := m.table.Cursor()
	if m.sort.col != col {
		m.sort = sortState{col: col, dir: SortAsc}
	} else {
		switch m.sort.dir {
		case SortNone:
			m.sort.dir = SortAsc
		case SortAsc:
			m.sort.dir = SortDesc
		case SortDesc:
			m.sort = sortState{}
		}
	}
	m.sortFiltered()
}

func (m *TableModel) sortFiltered() {
	if m.sort.dir == SortNone {
		return
	}
	apps := make([]model.Application, len(m.filtered))
	copy(apps, m.filtered)
	sortApplications(apps, m.sort.col, m.sort.dir == SortAsc)
	m.filtered = apps
}

func sortApplications(apps []model.Application, col int, asc bool) {
	n := len(apps)
	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			less := appColValue(apps[i], col) < appColValue(apps[j], col)
			if (!asc && less) || (asc && !less) {
				apps[i], apps[j] = apps[j], apps[i]
			}
		}
	}
}

func appColValue(a model.Application, col int) string {
	switch col {
	case 1:
		return a.Company
	case 2:
		return a.Role
	case 3:
		return a.Status.Name
	case 4:
		return a.DateApplied.Format("2006-01-02")
	case 5:
		return a.URL
	default:
		return fmt.Sprintf("%d", a.ID)
	}
}

func (m TableModel) selectedApp() (model.Application, bool) {
	if len(m.filtered) == 0 {
		return model.Application{}, false
	}
	cursor := m.table.Cursor()
	if cursor < 0 || cursor >= len(m.filtered) {
		return model.Application{}, false
	}
	return m.filtered[cursor], true
}

// SetApplications replaces the application list and re-renders.
func (m *TableModel) SetApplications(apps []model.Application) {
	m.apps = apps
	m.applyFilter()
	m.sortFiltered()
	m.rebuildTable()
}

// Init implements tea.Model.
func (m TableModel) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m TableModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.rebuildTable()
		return m, nil

	case tea.KeyMsg:
		if m.filtering {
			switch msg.String() {
			case "esc":
				m.filtering = false
				m.filter.SetValue("")
				m.filter.Blur()
				m.applyFilter()
				m.sortFiltered()
				m.rebuildTable()
			case "enter":
				m.filtering = false
				m.filter.Blur()
			default:
				var cmd tea.Cmd
				m.filter, cmd = m.filter.Update(msg)
				m.applyFilter()
				m.sortFiltered()
				m.rebuildTable()
				return m, cmd
			}
			return m, nil
		}

		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "a":
			return m, func() tea.Msg { return openAddFormMsg{} }
		case "e", "enter":
			if app, ok := m.selectedApp(); ok {
				return m, func() tea.Msg { return openEditFormMsg{app: app} }
			}
		case "d":
			if app, ok := m.selectedApp(); ok {
				return m, func() tea.Msg { return openDeleteConfirmMsg{app: app} }
			}
		case "s":
			return m, func() tea.Msg { return openSettingsMsg{} }
		case "/":
			m.filtering = true
			m.filter.Focus()
			return m, textinput.Blink
		case "S":
			m.cycleSort()
			m.rebuildTable()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

// View implements tea.Model.
func (m TableModel) View() string {
	title := tableHeaderStyle.Render(
		fmt.Sprintf(" tracker — %d applications", len(m.filtered)),
	)

	filterLine := ""
	if m.filtering {
		filterLine = "  filter: " + m.filter.View() + "\n"
	}

	help := tableHelpStyle.Render(
		"  [a] add  [e] edit  [d] delete  [/] filter  [S] sort  [s] settings  [q] quit",
	)

	return title + "\n" + filterLine + tableBaseStyle.Render(m.table.View()) + "\n" + help
}
