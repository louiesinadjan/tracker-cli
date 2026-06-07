package tui

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/louiesinadjan/tracker/db"
	"github.com/louiesinadjan/tracker/model"
)

type view int

const (
	viewTable view = iota
	viewForm
	viewConfirm
	viewSettings
)

// AppModel is the root Bubbletea model. It owns the DB and routes between views.
type AppModel struct {
	store    *db.Store
	current  view
	table    TableModel
	form     FormModel
	confirm  ConfirmModel
	settings SettingsModel
	pending  model.Application
	width    int
	height   int
	errMsg   string
}

// NewAppModel creates the root model and loads initial data from the store.
func NewAppModel(store *db.Store) (AppModel, error) {
	apps, err := store.ListApplications()
	if err != nil {
		return AppModel{}, fmt.Errorf("load applications: %w", err)
	}
	return AppModel{
		store:   store,
		current: viewTable,
		table:   NewTableModel(apps, 80, 24),
	}, nil
}

// Init implements tea.Model.
func (m AppModel) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m.forwardToActive(msg)

	case openAddFormMsg:
		statuses, fields := m.loadMeta()
		m.form = NewAddForm(statuses, fields)
		m.current = viewForm
		return m, m.form.Init()

	case openEditFormMsg:
		statuses, fields := m.loadMeta()
		app := msg.app
		vals, err := m.store.GetFieldValues(app.ID)
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		app.Fields = vals
		m.form = NewEditForm(app, statuses, fields)
		m.current = viewForm
		return m, m.form.Init()

	case openDeleteConfirmMsg:
		m.pending = msg.app
		m.confirm = NewConfirmModel(fmt.Sprintf("Delete %q at %s?", msg.app.Role, msg.app.Company))
		m.current = viewConfirm
		return m, m.confirm.Init()

	case openSettingsMsg:
		statuses, fields := m.loadMeta()
		m.settings = NewSettingsModel(statuses, fields)
		m.current = viewSettings
		return m, m.settings.Init()

	case FormSubmitMsg:
		m.current = viewTable
		var opErr error
		if msg.EditID == 0 {
			created, err := m.store.CreateApplication(db.CreateApplicationInput{
				Company:     msg.Company,
				Role:        msg.Role,
				StatusID:    msg.StatusID,
				DateApplied: msg.DateApplied,
				URL:         msg.URL,
				Notes:       msg.Notes,
			})
			if err != nil {
				opErr = err
			} else {
				for fieldID, val := range msg.CustomFields {
					if err := m.store.SetFieldValue(created.ID, fieldID, val); err != nil {
						opErr = err
						break
					}
				}
			}
		} else {
			opErr = m.store.UpdateApplication(db.UpdateApplicationInput{
				ID:          msg.EditID,
				Company:     msg.Company,
				Role:        msg.Role,
				StatusID:    msg.StatusID,
				DateApplied: msg.DateApplied,
				URL:         msg.URL,
				Notes:       msg.Notes,
			})
			if opErr == nil {
				for fieldID, val := range msg.CustomFields {
					if err := m.store.SetFieldValue(msg.EditID, fieldID, val); err != nil {
						opErr = err
						break
					}
				}
			}
		}
		if opErr != nil {
			m.errMsg = opErr.Error()
		}
		return m.reloadTable()

	case FormCancelMsg:
		m.current = viewTable
		return m, nil

	case ConfirmResult:
		m.current = viewTable
		if msg.Confirmed {
			if err := m.store.DeleteApplication(m.pending.ID); err != nil {
				m.errMsg = err.Error()
			}
		}
		return m.reloadTable()

	case settingsCloseMsg:
		m.current = viewTable
		return m, nil

	case settingsAddStatusMsg:
		if _, err := m.store.CreateStatus(msg.name, ""); err != nil {
			m.errMsg = err.Error()
		}
		return m.reloadSettings()

	case settingsEditStatusMsg:
		if err := m.store.UpdateStatus(msg.id, msg.name, ""); err != nil {
			m.errMsg = err.Error()
		}
		return m.reloadSettings()

	case settingsDeleteStatusMsg:
		count, err := m.store.StatusInUseCount(msg.id)
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		if count > 0 {
			m.errMsg = fmt.Sprintf("Cannot delete: %d application(s) use this status", count)
			return m, nil
		}
		if err := m.store.DeleteStatus(msg.id); err != nil {
			m.errMsg = err.Error()
		}
		return m.reloadSettings()

	case settingsAddFieldMsg:
		if _, err := m.store.CreateCustomField(msg.name); err != nil {
			m.errMsg = err.Error()
		}
		return m.reloadSettings()

	case settingsDeleteFieldMsg:
		if err := m.store.DeleteCustomField(msg.id); err != nil {
			m.errMsg = err.Error()
		}
		return m.reloadSettings()
	}

	return m.forwardToActive(msg)
}

func (m AppModel) forwardToActive(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.current {
	case viewTable:
		next, cmd := m.table.Update(msg)
		m.table = next.(TableModel)
		return m, cmd
	case viewForm:
		next, cmd := m.form.Update(msg)
		m.form = next.(FormModel)
		return m, cmd
	case viewConfirm:
		next, cmd := m.confirm.Update(msg)
		m.confirm = next.(ConfirmModel)
		return m, cmd
	case viewSettings:
		next, cmd := m.settings.Update(msg)
		m.settings = next.(SettingsModel)
		return m, cmd
	}
	return m, nil
}

func (m AppModel) loadMeta() ([]model.Status, []model.CustomField) {
	statuses, err := m.store.ListStatuses()
	if err != nil {
		m.errMsg = err.Error()
	}
	fields, err := m.store.ListCustomFields()
	if err != nil {
		m.errMsg = err.Error()
	}
	return statuses, fields
}

func (m AppModel) reloadTable() (tea.Model, tea.Cmd) {
	apps, err := m.store.ListApplications()
	if err != nil {
		m.errMsg = err.Error()
	}
	m.table.SetApplications(apps)
	return m, nil
}

func (m AppModel) reloadSettings() (tea.Model, tea.Cmd) {
	statuses, fields := m.loadMeta()
	m.settings.statuses = statuses
	m.settings.fields = fields
	m.settings.cursor = 0
	return m, nil
}

var statusBarErrStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)

// View implements tea.Model.
func (m AppModel) View() string {
	var content string
	switch m.current {
	case viewTable:
		content = m.table.View()
	case viewForm:
		content = m.form.View()
	case viewConfirm:
		content = m.confirm.View()
	case viewSettings:
		content = m.settings.View()
	}

	if m.errMsg != "" {
		content += "\n" + statusBarErrStyle.Render("Error: "+m.errMsg)
	}
	return content
}

// Run starts the Bubbletea program with the given store.
func Run(store *db.Store) error {
	m, err := NewAppModel(store)
	if err != nil {
		return fmt.Errorf("init app: %w", err)
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "tracker: %v\n", err)
		return err
	}
	return nil
}
