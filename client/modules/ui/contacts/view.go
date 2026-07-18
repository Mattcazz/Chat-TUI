package contacts

import (
	"fmt"

	"github.com/Mattcazz/Chat-TUI/client/internal/config"
	"github.com/Mattcazz/Chat-TUI/client/styles"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	var content string

	title := "Contacts"
	if m.showRequests {
		title = fmt.Sprintf("Friend Requests (%d)", len(m.requestItems))
	}

	headerStyle := styles.Default.Title.Copy().
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(lipgloss.Color(config.Configuration.Colors.Border)).
		Width(m.contactList.Width()).
		Align(lipgloss.Center).
		Padding(0, 0, 0, 0)

	if m.mode == ModeAddFriend {
		title = "Add Friend"

		prompt := styles.Default.Title.Copy().
			Foreground(lipgloss.Color(config.Configuration.Colors.Text)).
			Render("Enter SSH public key:")

		content = lipgloss.JoinVertical(
			lipgloss.Center,
			headerStyle.Render(title),
			prompt,
			m.friendInput.View(),
		)

		if len(m.errorMsg) > 0 {
			content = lipgloss.JoinVertical(
				lipgloss.Center,
				content,
				styles.Default.Error.Render(m.errorMsg),
			)
		}
	} else {
		listContent := m.contactList.View()
		if m.showRequests {
			listContent = m.requestList.View()
		}

		content = lipgloss.JoinVertical(
			lipgloss.Center,
			headerStyle.Render(title),
			listContent,
		)

		if len(m.errorMsg) > 0 {
			content = lipgloss.JoinVertical(
				lipgloss.Center,
				content,
				styles.Default.Error.Render(m.errorMsg),
			)
		}
	}

	style := styles.Default.Border.Copy().
		BorderForeground(lipgloss.Color(config.Configuration.Colors.Border))

	return lipgloss.Place(
		m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		style.Render(content),
	)
}
