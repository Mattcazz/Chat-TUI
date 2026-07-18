package contacts

import (
	"github.com/Mattcazz/Chat-TUI/client/internal/commands"
	"github.com/Mattcazz/Chat-TUI/client/internal/logger"
	"github.com/Mattcazz/Chat-TUI/client/styles"
	"github.com/Mattcazz/Chat-TUI/client/types"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Init() tea.Cmd {
	return commands.NewUpdateContactsCmd()
}

func (m *Model) fetchContacts() error {
	contacts, err := m.contactsClient.GetContacts()
	if err != nil {
		return err
	}

	m.contactItems = make([]list.Item, 0, len(contacts))
	for _, c := range contacts {
		m.contactItems = append(m.contactItems, types.NewContactItem(c))
	}

	m.contactList.SetItems(m.contactItems)
	return nil
}

func (m *Model) fetchRequests() error {
	requests, err := m.contactsClient.GetContactRequests()
	if err != nil {
		return err
	}

	m.requestItems = make([]list.Item, 0, len(requests))
	for _, r := range requests {
		m.requestItems = append(m.requestItems, types.NewContactRequestItem(r))
	}

	m.requestList.SetItems(m.requestItems)
	return nil
}

func (m *Model) activeList() *list.Model {
	if m.showRequests {
		return &m.requestList
	}
	return &m.contactList
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		listWidth := m.width - styles.Default.Border.GetHorizontalFrameSize()
		listHeight := m.height - styles.Default.Border.GetVerticalFrameSize() - 1

		m.contactList.SetSize(listWidth, listHeight)
		m.requestList.SetSize(listWidth, listHeight)

		return m, nil

	case commands.UpdateContactsMsg:
		m.errorMsg = ""
		err := m.fetchContacts()
		if err != nil {
			m.errorMsg = "Failed to load contacts: " + err.Error()
			logger.Log.Printf("[CONTACTS] Failed to load contacts: %s", err.Error())
		}
		err = m.fetchRequests()
		if err != nil {
			if m.errorMsg != "" {
				m.errorMsg += "; "
			}
			m.errorMsg += "Failed to load friend requests: " + err.Error()
			logger.Log.Printf("[CONTACTS] Failed to load friend requests: %s", err.Error())
		}
		return m, nil

	case tea.KeyMsg:
		if m.mode == ModeAddFriend {
			switch msg.Type {
			case tea.KeyCtrlC:
				return m, tea.Quit
			case tea.KeyEsc:
				m.mode = ModeNormal
				m.friendInput.Reset()
				return m, nil
			case tea.KeyRunes:
				if msg.String() == "q" {
					m.mode = ModeNormal
					m.friendInput.Reset()
					return m, nil
				}
			case tea.KeyEnter:
				pk := m.friendInput.Value()
				if pk == "" {
					return m, nil
				}
				err := m.contactsClient.SendContactRequest(pk, "")
				if err != nil {
					m.errorMsg = "Failed to send friend request: " + err.Error()
					logger.Log.Printf("[CONTACTS] Failed to send friend request: %s", err.Error())
				} else {
					m.errorMsg = ""
					m.mode = ModeNormal
					m.friendInput.Reset()
					return m, commands.NewUpdateContactsCmd()
				}
				return m, nil
			}

			m.friendInput, cmd = m.friendInput.Update(msg)
			return m, cmd
		}

		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEsc:
			return m, commands.NewChangeStateCmd(types.InboxView)
		case tea.KeyTab:
			m.showRequests = !m.showRequests
			m.errorMsg = ""
			return m, nil
		case tea.KeyEnter:
			if m.showRequests {
				return m, m.acceptRequest()
			}
			return m, m.startChat()
		case tea.KeyRunes:
			switch msg.String() {
			case "f":
				m.mode = ModeAddFriend
				m.errorMsg = ""
				return m, textinput.Blink
			case "n":
				return m, m.startChat()
			case "q":
				return m, commands.NewChangeStateCmd(types.InboxView)
			}
		}
	}

	al := m.activeList()
	*al, cmd = al.Update(msg)

	return m, cmd
}

func (m *Model) acceptRequest() tea.Cmd {
	selected := m.requestList.SelectedItem()
	req, ok := selected.(*types.ContactRequestItem)
	if !ok {
		return nil
	}

	err := m.contactsClient.SendContactRequest(req.ContactDetails.PublicKey, "")
	if err != nil {
		m.errorMsg = "Failed to accept request: " + err.Error()
		logger.Log.Printf("[CONTACTS] Failed to accept request: %s", err.Error())
		return nil
	}

	m.errorMsg = ""
	logger.Log.Printf("[CONTACTS] Accepted friend request from %s", req.ContactDetails.Username)
	return commands.NewUpdateContactsCmd()
}

func (m *Model) startChat() tea.Cmd {
	selected := m.contactList.SelectedItem()
	contact, ok := selected.(*types.ContactItem)
	if !ok {
		return nil
	}

	convResp, err := m.chatClient.GetOrCreateDM(contact.UserID)
	if err != nil {
		m.errorMsg = "Failed to start chat: " + err.Error()
		logger.Log.Printf("[CONTACTS] Failed to start chat: %s", err.Error())
		return nil
	}

	logger.Log.Printf("[CONTACTS] Starting chat with %s (conv %d)", contact.Username, convResp.ID)
	return commands.NewOpenChatCmd(contact.Username, convResp.ID)
}
