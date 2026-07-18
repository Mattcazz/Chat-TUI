package types

import (
	"fmt"

	"github.com/Mattcazz/Chat-TUI/pkg"
)

type ContactItem struct {
	ContactID int64
	UserID    int64
	Username  string
	Nickname  string
	PublicKey string
}

func NewContactItem(c *pkg.ContactDetails) *ContactItem {
	return &ContactItem{
		ContactID: c.ID,
		UserID:    c.UserID,
		Username:  c.Username,
		Nickname:  c.Nickname,
		PublicKey: c.PublicKey,
	}
}

func (c ContactItem) Title() string {
	return c.Username
}

func (c ContactItem) Description() string {
	if c.Nickname != "" && c.Nickname != c.Username {
		return fmt.Sprintf("(%s) %s", c.Nickname, c.PublicKey[:16])
	}
	return fmt.Sprintf("%s...", c.PublicKey[:32])
}

func (c ContactItem) FilterValue() string {
	return c.Username
}

type ContactRequestItem struct {
	ContactDetails *pkg.ContactDetails
}

func NewContactRequestItem(c *pkg.ContactDetails) *ContactRequestItem {
	return &ContactRequestItem{ContactDetails: c}
}

func (c ContactRequestItem) Title() string {
	return c.ContactDetails.Username
}

func (c ContactRequestItem) Description() string {
	if c.ContactDetails.Nickname != "" && c.ContactDetails.Nickname != c.ContactDetails.Username {
		return c.ContactDetails.Nickname
	}
	return "wants to be friends"
}

func (c ContactRequestItem) FilterValue() string {
	return c.ContactDetails.Username
}
