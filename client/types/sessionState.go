package types

type SessionState int

const (
	LoginView SessionState = iota
	InboxView
	ChatView
	ContactsView
)

func (s SessionState) String() string {
	switch s {
	case LoginView:
		return "LoginView"
	case InboxView:
		return "InboxView"
	case ChatView:
		return "ChatView"
	case ContactsView:
		return "ContactsView"
	default:
		return "UNIMPLEMENTED"
	}
}
