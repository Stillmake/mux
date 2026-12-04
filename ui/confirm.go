package ui

import (
	"github.com/Stillmake/mux/tmux"
	tea "github.com/charmbracelet/bubbletea"
)

type confirmKillModel struct {
	sessionName string
	selectedYes bool
}

type sessionKilledMsg struct {
	name string
	err  error
}

func newConfirmKillModel(sessionName string) confirmKillModel {
	return confirmKillModel{sessionName: sessionName}
}

func (m confirmKillModel) Update(msg tea.Msg) (confirmKillModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "left", "up":
			m.selectedYes = true
			return m, nil
		case "right", "down":
			m.selectedYes = false
			return m, nil
		case "enter":
			if !m.selectedYes {
				return m, func() tea.Msg { return sessionKilledMsg{} }
			}
			fallthrough
		case "y", "Y":
			name := m.sessionName
			err := tmux.KillSession(name)
			return m, func() tea.Msg {
				return sessionKilledMsg{name: name, err: err}
			}
		case "esc", "n", "N":
			return m, func() tea.Msg {
				return sessionKilledMsg{name: "", err: nil}
			}
		}
	}
	return m, nil
}
