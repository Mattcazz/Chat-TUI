package commands

import tea "github.com/charmbracelet/bubbletea"

type UpdateContactsMsg struct{}

func NewUpdateContactsCmd() func() tea.Msg {
	var msg UpdateContactsMsg
	return func() tea.Msg {
		return msg
	}
}
