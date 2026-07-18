package chat

import (
	"context"
	"database/sql"
	"time"

	"github.com/Mattcazz/Chat-TUI/pkg"
)

type ConversationRepository interface {
	WithTx(*sql.Tx) *ConversationStore
	AddParticipantToConversation(ctx context.Context, conversationID, participantID int64, role ParticipantRole) error
	CreateConversation(context.Context, *Conversation) error
	DeleteConversation(context.Context, int64) error
	EditConversation(context.Context, *Conversation) error
	GetConversation(context.Context, int64, int64) (*pkg.ConversationResponse, error)
	DeleteMessage(context.Context, int64) error
	GetMessage(context.Context, int64) (*Message, error)
	CreateMessage(context.Context, *Message) (*pkg.MsgResponse, error)
	GetConversationDM(ctx context.Context, firstID, secondID, limit int64) (*pkg.ConversationResponse, error)
	SetUnreadCountToZero(ctx context.Context, conversationID, userID int64) error
	IsUserInConversation(ctx context.Context, conversationID, userID int64) error
}

// MessagePublisher is a small interface that will expose a creation of message to later publish it in the SSE stream.
// It is going to be implmented by chat.Service and use by file.Service
// This way we can publish the files that were sent to a conversation without having to pass the broker to the file.Service
// And only having it in the chat.Sercice as it should
// TODO: is it better here or in the file folder????
type MessagePublisher interface {
	CreateAndPublishMessageTx(ctx context.Context, tx *sql.Tx, senderID, convID int64, content string, msgType pkg.MsgType) error
	CheckConversation(ctx context.Context, convID int64, userID int64) error
}

type Message struct {
	SenderID       int64       `json:"sender_id"`
	Content        string      `json:"content"`
	ConversationID int64       `json:"conversation_id"`
	Type           pkg.MsgType `json:"type"`
	CreatedAt      time.Time   `json:"created_at"`
}

type Conversation struct {
	ID        int64     `json:"id"`
	LastMsg   string    `json:"last_message"`
	LastMsgAt time.Time `json:"last_message_at"`
	CreatedAt time.Time `json:"created_at"`
}

type ParticipantRole string

const (
	RoleAdmin  ParticipantRole = "admin"
	RoleMember ParticipantRole = "member"
)
