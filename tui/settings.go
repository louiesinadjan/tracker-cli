package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/louiesinadjan/tracker/model"
)

// Settings action messages sent to the app model.
type (
	settingsCloseMsg      struct{}
	settingsAddStatusMsg  struct{ name string }
	settingsEditStatusMsg struct {
		id   int64
		name string
	}
	settingsDeleteStatusMsg struct{ id int64 }
	settingsAddFieldMsg     struct{ name string }
	settingsDeleteFieldMsg  struct{ id int64 }
)

type settingsPanel int

const (
	panelStatuses settingsPanel = iota
	panelFields
)

type settingsMode int

const (
	modeBrowse settingsMode = iota
	modeAdding
	modeEditing
)

// SettingsModel is the settings screen with two panels: Statuses and Custom Fields.
type SettingsModel struct {
	statuses []model.Status
	fields   []model.CustomField
	panel    settingsPanel
	cursor   int
	mode     settingsMode
	input    textinput.Model
	err      string
}

// NewSettingsModel creates the settings screen.
func NewSettingsModel(statuses []model.Status, fields []model.CustomField) SettingsModel {
	ti := textinput.New()
	ti.CharLimit = 64
	return SettingsModel{
		statuses: statuses,
		fields:   fields,
		input:    ti,
	}
}

// Init implements tea.Model.
func (m SettingsModel) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m SettingsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.mode == modeAdding || m.mode == modeEditing {
		return m.updateInput(msg)
	}
	return m.updateBrowse(msg)
}

func (m SettingsModel) updateBrowse(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	activeLen := m.activeLen()
	switch key.String() {
	case "esc", "q":
		return m, func() tea.Msg { return settingsCloseMsg{} }
	case "tab":
		m.panel = 1 - m.panel
		m.cursor = 0
	case "j", "down":
		if m.cursor < activeLen-1 {
			m.cursor++
		}
	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "a":
		m.mode = modeAdding
		m.input.SetValue("")
		m.input.Placeholder = m.addPlaceholder()
		m.input.Focus()
		return m, textinput.Blink
	case "e":
		if activeLen > 0 {
			m.mode = modeEditing
			m.input.SetValue(m.selectedName())
			m.input.Focus()
			return m, textinput.Blink
		}
	case "d":
		if activeLen > 0 {
			return m, m.deleteCmd()
		}
	}
	return m, nil
}

func (m SettingsModel) updateInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if ok {
		switch key.String() {
		case "esc":
			m.mode = modeBrowse
			m.input.Blur()
			return m, nil
		case "enter":
			name := strings.TrimSpace(m.input.Value())
			if name == "" {
				m.err = "Name cannot be empty"
				return m, nil
			}
			m.err = ""
			m.mode = modeBrowse
			m.input.Blur()
			return m, m.submitCmd(name)
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m SettingsModel) activeLen() int {
	if m.panel == panelStatuses {
		return len(m.statuses)
	}
	return len(m.fields)
}

func (m SettingsModel) selectedName() string {
	if m.panel == panelStatuses && m.cursor < len(m.statuses) {
		return m.statuses[m.cursor].Name
	}
	if m.panel == panelFields && m.cursor < len(m.fields) {
		return m.fields[m.cursor].Name
	}
	return ""
}

func (m SettingsModel) addPlaceholder() string {
	if m.panel == panelStatuses {
		return "New status name"
	}
	return "New field name"
}

func (m SettingsModel) deleteCmd() tea.Cmd {
	if m.panel == panelStatuses && m.cursor < len(m.statuses) {
		id := m.statuses[m.cursor].ID
		return func() tea.Msg { return settingsDeleteStatusMsg{id: id} }
	}
	if m.panel == panelFields && m.cursor < len(m.fields) {
		id := m.fields[m.cursor].ID
		return func() tea.Msg { return settingsDeleteFieldMsg{id: id} }
	}
	return nil
}

func (m SettingsModel) submitCmd(name string) tea.Cmd {
	if m.mode == modeAdding {
		if m.panel == panelStatuses {
			return func() tea.Msg { return settingsAddStatusMsg{name: name} }
		}
		return func() tea.Msg { return settingsAddFieldMsg{name: name} }
	}
	if m.panel == panelStatuses && m.cursor < len(m.statuses) {
		id := m.statuses[m.cursor].ID
		return func() tea.Msg { return settingsEditStatusMsg{id: id, name: name} }
	}
	return nil
}

var (
	settingsPanelStyle        = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(0, 1).Width(30)
	settingsActivePanelStyle  = settingsPanelStyle.Copy().BorderForeground(lipgloss.Color("212"))
	settingsSelectedItemStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	settingsHelpStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	settingsTitleStyle        = lipgloss.NewStyle().Bold(true)
	settingsErrStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

// View implements tea.Model.
func (m SettingsModel) View() string {
	statusesPanel := m.renderPanel(panelStatuses, "Statuses", func(i int) string {
		return m.statuses[i].Name
	}, len(m.statuses))

	fieldsPanel := m.renderPanel(panelFields, "Custom Fields", func(i int) string {
		return m.fields[i].Name
	}, len(m.fields))

	panels := lipgloss.JoinHorizontal(lipgloss.Top, statusesPanel, "  ", fieldsPanel)

	var inputSection string
	if m.mode == modeAdding || m.mode == modeEditing {
		action := "Add"
		if m.mode == modeEditing {
			action = "Edit"
		}
		inputSection = "\n" + action + ": " + m.input.View()
		if m.err != "" {
			inputSection += "\n" + settingsErrStyle.Render(m.err)
		}
	}

	help := settingsHelpStyle.Render("[tab] switch panel  [a] add  [e] edit  [d] delete  [esc] back")
	return settingsTitleStyle.Render("Settings") + "\n\n" + panels + inputSection + "\n\n" + help
}

func (m SettingsModel) renderPanel(p settingsPanel, title string, nameAt func(int) string, count int) string {
	style := settingsPanelStyle
	if m.panel == p {
		style = settingsActivePanelStyle
	}

	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Render(title) + "\n\n")
	if count == 0 {
		b.WriteString(settingsHelpStyle.Render("(empty)") + "\n")
	}
	for i := 0; i < count; i++ {
		line := fmt.Sprintf("  %s", nameAt(i))
		if m.panel == p && m.cursor == i {
			line = settingsSelectedItemStyle.Render("> " + nameAt(i))
		}
		b.WriteString(line + "\n")
	}
	return style.Render(b.String())
}
