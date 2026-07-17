package input_box

import (
	"time"

	"github.com/Mattcazz/Chat-TUI/client/internal/commands"
	"github.com/Mattcazz/Chat-TUI/client/internal/user"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			value := m.chatInput.Value()
			if value == "" {
				return m, nil
			}
			cmd = commands.NewNewMessageCmd(user.UserData.UserName, value, time.Now())
			m.chatInput.Reset()
			return m, cmd
		case tea.KeyCtrlC:
			return m, tea.Quit
		}
	}

	m.chatInput, cmd = m.chatInput.Update(msg)

	return m, cmd
}
