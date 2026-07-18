package types

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/Mattcazz/Chat-TUI/client/internal/logger"
	"github.com/Mattcazz/Chat-TUI/pkg"
)

type ChatClient struct {
	Client BaseClient
}

func (c *ChatClient) GetChat(conversationId int64) (pkg.ConversationResponse, error) {
	logger.Log.Printf("[ChatClient] Getting inbox")

	var conversationResponse pkg.ConversationResponse
	requestPath := fmt.Sprintf("conversations/%d", conversationId)
	resp, err := c.Client.doRequest("GET", requestPath, nil, &conversationResponse)
	if err != nil {
		logger.Log.Panicf("Failed to get conversation: %s", err.Error())
	}

	switch resp.StatusCode {
	case http.StatusOK:
		return conversationResponse, nil
	case http.StatusUnauthorized:
		return pkg.ConversationResponse{}, errors.New("Unauthorized")
	default:
		return pkg.ConversationResponse{}, errors.New("Received an unsupported response status: " + resp.Status)
	}
}

func (c *ChatClient) GetOrCreateDM(participantID int64) (pkg.ConversationResponse, error) {
	logger.Log.Printf("[ChatClient] Getting or creating DM with participant ID %d", participantID)

	var conversationResponse pkg.ConversationResponse
	body := pkg.CreateConversationDmRequest{ParticipantID: participantID}
	resp, err := c.Client.doRequest("POST", "conversations", body, &conversationResponse)
	if err != nil {
		logger.Log.Printf("[ChatClient] Failed to get or create DM: %s", err.Error())
		return pkg.ConversationResponse{}, err
	}

	switch resp.StatusCode {
	case http.StatusOK, http.StatusAccepted:
		return conversationResponse, nil
	case http.StatusUnauthorized:
		return pkg.ConversationResponse{}, errors.New("Unauthorized")
	default:
		return pkg.ConversationResponse{}, errors.New("Received an unsupported response status: " + resp.Status)
	}
}

func (c *ChatClient) SendMessage(conversationId int64, message string) error {
	logger.Log.Printf("[ChatClient] Sending message '%s' to conversation with ID %d", message, conversationId)

	if message == "" {
		logger.Log.Printf("[ChatClient] Message is empty, not sending")
		return nil
	}

	requestPath := fmt.Sprintf("conversations/%d/message", conversationId)
	body := map[string]any{
		"content": message,
	}

	_, err := c.Client.doRequest("POST", requestPath, body, nil)

	return err
}
