package contacts

import (
	"github.com/Mattcazz/Chat-TUI/client/types"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
)

type Mode int

const (
	ModeNormal Mode = iota
	ModeAddFriend
)

type Model struct {
	contactList        list.Model
	requestList        list.Model

	contactItems       []list.Item
	requestItems       []list.Item

	showRequests       bool
	mode               Mode
	friendInput        textinput.Model

	contactsClient *types.ContactsClient
	chatClient     *types.ChatClient

	errorMsg string
	width    int
	height   int
}

func NewContactsModel(baseClient *types.BaseClient) Model {
	contactsList := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	contactsList.Title = "Contacts"
	contactsList.SetShowTitle(true)
	contactsList.SetShowHelp(true)

	requestsList := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	requestsList.Title = "Friend Requests"
	requestsList.SetShowTitle(true)
	requestsList.SetShowHelp(true)

	ti := textinput.New()
	ti.Placeholder = "Paste SSH public key..."
	ti.Focus()

	return Model{
		contactList:    contactsList,
		requestList:    requestsList,
		mode:           ModeNormal,
		friendInput:    ti,
		contactsClient: &types.ContactsClient{Client: *baseClient},
		chatClient:     &types.ChatClient{Client: *baseClient},
	}
}
