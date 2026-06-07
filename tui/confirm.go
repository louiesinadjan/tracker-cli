// Package tui contains all Bubbletea UI components.
package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ConfirmResult is the message sent when the user answers the confirm dialog.
type ConfirmResult struct {
	Confirmed bool
}

// ConfirmModel is a yes/no confirmation dialog overlay.
type ConfirmModel struct {
	message string
}

// NewConfirmModel creates a confirm dialog with the given message.
func NewConfirmModel(message string) ConfirmModel {
	return ConfirmModel{message: message}
}

// Init implements tea.Model.
func (m ConfirmModel) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m ConfirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "y", "Y":
			return m, func() tea.Msg { return ConfirmResult{Confirmed: true} }
		case "n", "N", "esc", "q":
			return m, func() tea.Msg { return ConfirmResult{Confirmed: false} }
		}
	}
	return m, nil
}

var (
	confirmBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(1, 2).
			BorderForeground(lipgloss.Color("208"))
	confirmPromptStyle = lipgloss.NewStyle().Bold(true)
	confirmHintStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

// View implements tea.Model.
func (m ConfirmModel) View() string {
	return confirmBoxStyle.Render(
		confirmPromptStyle.Render(m.message) + "\n\n" +
			confirmHintStyle.Render("[y] confirm  [n] cancel"),
	)
}
