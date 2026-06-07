package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/louiesinadjan/tracker/model"
)

// FormSubmitMsg is sent when the user saves the form.
type FormSubmitMsg struct {
	Company      string
	Role         string
	StatusID     int64
	DateApplied  string
	URL          string
	Notes        string
	CustomFields map[int64]string // fieldID -> value
	EditID       int64            // 0 = new application
}

// FormCancelMsg is sent when the user cancels the form.
type FormCancelMsg struct{}

// FormModel is the add/edit modal overlay.
type FormModel struct {
	editID       int64
	inputs       []textinput.Model
	customFields []model.CustomField
	statuses     []model.Status
	statusIdx    int
	focused      int
	err          string
}

const (
	fCompany = iota
	fRole
	fDate
	fURL
	fNotes
	fCoreCount
)

// NewAddForm creates a blank add form.
func NewAddForm(statuses []model.Status, customFields []model.CustomField) FormModel {
	return newForm(0, "", "", 0, "", "", "", statuses, customFields, nil)
}

// NewEditForm creates a pre-populated edit form.
func NewEditForm(app model.Application, statuses []model.Status, customFields []model.CustomField) FormModel {
	statusIdx := 0
	for i, s := range statuses {
		if s.ID == app.Status.ID {
			statusIdx = i
			break
		}
	}
	fieldVals := make(map[int64]string, len(app.Fields))
	for _, fv := range app.Fields {
		fieldVals[fv.FieldID] = fv.Value
	}
	return newForm(
		app.ID,
		app.Company, app.Role,
		statusIdx,
		app.DateApplied.Format("2006-01-02"),
		app.URL, app.Notes,
		statuses, customFields, fieldVals,
	)
}

func newForm(editID int64, company, role string, statusIdx int, date, url, notes string,
	statuses []model.Status, customFields []model.CustomField, fieldVals map[int64]string,
) FormModel {
	make1 := func(placeholder, value string) textinput.Model {
		ti := textinput.New()
		ti.Placeholder = placeholder
		ti.SetValue(value)
		ti.CharLimit = 256
		return ti
	}

	inputs := []textinput.Model{
		make1("Company", company),
		make1("Role", role),
		make1("YYYY-MM-DD", date),
		make1("https://...", url),
		make1("Notes", notes),
	}
	for _, cf := range customFields {
		val := ""
		if fieldVals != nil {
			val = fieldVals[cf.ID]
		}
		inputs = append(inputs, make1(cf.Name, val))
	}
	inputs[0].Focus()

	return FormModel{
		editID:       editID,
		inputs:       inputs,
		customFields: customFields,
		statuses:     statuses,
		statusIdx:    statusIdx,
	}
}

func (m FormModel) coreLabels() []string {
	return []string{"Company *", "Role *", "Date Applied *", "URL", "Notes"}
}

func (m FormModel) validate() string {
	if strings.TrimSpace(m.inputs[fCompany].Value()) == "" {
		return "Company is required"
	}
	if strings.TrimSpace(m.inputs[fRole].Value()) == "" {
		return "Role is required"
	}
	date := strings.TrimSpace(m.inputs[fDate].Value())
	if date == "" {
		return "Date Applied is required"
	}
	if len(date) != 10 || date[4] != '-' || date[7] != '-' {
		return "Date must be YYYY-MM-DD"
	}
	return ""
}

func (m FormModel) buildSubmit() FormSubmitMsg {
	cf := make(map[int64]string, len(m.customFields))
	for i, field := range m.customFields {
		cf[field.ID] = m.inputs[fCoreCount+i].Value()
	}
	statusID := int64(0)
	if len(m.statuses) > 0 {
		statusID = m.statuses[m.statusIdx].ID
	}
	return FormSubmitMsg{
		Company:      m.inputs[fCompany].Value(),
		Role:         m.inputs[fRole].Value(),
		StatusID:     statusID,
		DateApplied:  m.inputs[fDate].Value(),
		URL:          m.inputs[fURL].Value(),
		Notes:        m.inputs[fNotes].Value(),
		CustomFields: cf,
		EditID:       m.editID,
	}
}

// Init implements tea.Model.
func (m FormModel) Init() tea.Cmd { return textinput.Blink }

// Update implements tea.Model.
func (m FormModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	totalFields := fCoreCount + len(m.customFields)
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "esc":
			return m, func() tea.Msg { return FormCancelMsg{} }
		case "enter":
			if m.focused == totalFields {
				if e := m.validate(); e != "" {
					m.err = e
					return m, nil
				}
				submit := m.buildSubmit()
				return m, func() tea.Msg { return submit }
			}
			m.inputs[m.focused].Blur()
			m.focused++
			if m.focused < totalFields {
				m.inputs[m.focused].Focus()
			}
			return m, textinput.Blink
		case "tab", "shift+tab":
			m.inputs[m.focused].Blur()
			if key.String() == "tab" {
				m.focused = (m.focused + 1) % (totalFields + 1)
			} else {
				m.focused = (m.focused - 1 + totalFields + 1) % (totalFields + 1)
			}
			if m.focused < totalFields {
				m.inputs[m.focused].Focus()
			}
			return m, textinput.Blink
		case "left", "h":
			if m.focused == totalFields && len(m.statuses) > 0 {
				m.statusIdx = (m.statusIdx - 1 + len(m.statuses)) % len(m.statuses)
				return m, nil
			}
		case "right", "l":
			if m.focused == totalFields && len(m.statuses) > 0 {
				m.statusIdx = (m.statusIdx + 1) % len(m.statuses)
				return m, nil
			}
		}
	}

	if m.focused < totalFields {
		var cmd tea.Cmd
		m.inputs[m.focused], cmd = m.inputs[m.focused].Update(msg)
		return m, cmd
	}
	return m, nil
}

var (
	formBoxStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2).BorderForeground(lipgloss.Color("212")).Width(60)
	formLabelStyle  = lipgloss.NewStyle().Bold(true).Width(16)
	formErrStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	formHintStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	formActiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
)

// View implements tea.Model.
func (m FormModel) View() string {
	title := "Add Application"
	if m.editID != 0 {
		title = "Edit Application"
	}

	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Render(title) + "\n\n")

	labels := m.coreLabels()
	totalFields := fCoreCount + len(m.customFields)

	for i := 0; i < fCoreCount; i++ {
		b.WriteString(formLabelStyle.Render(labels[i]) + m.inputs[i].View() + "\n")
	}
	for i, cf := range m.customFields {
		b.WriteString(formLabelStyle.Render(cf.Name) + m.inputs[fCoreCount+i].View() + "\n")
	}

	statusVal := ""
	if len(m.statuses) > 0 {
		name := m.statuses[m.statusIdx].Name
		if m.focused == totalFields {
			statusVal = formActiveStyle.Render("← " + name + " →")
		} else {
			statusVal = name
		}
	}
	b.WriteString(formLabelStyle.Render("Status") + statusVal + "\n\n")

	if m.err != "" {
		b.WriteString(formErrStyle.Render(m.err) + "\n")
	}
	b.WriteString(formHintStyle.Render("[tab] next field  [←→] change status  [enter] save  [esc] cancel"))

	return formBoxStyle.Render(b.String())
}

// StatusName returns the currently selected status name.
func (m FormModel) StatusName() string {
	if len(m.statuses) == 0 {
		return ""
	}
	return m.statuses[m.statusIdx].Name
}
