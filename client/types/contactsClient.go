package types

import (
	"errors"
	"net/http"

	"github.com/Mattcazz/Chat-TUI/client/internal/logger"
	"github.com/Mattcazz/Chat-TUI/pkg"
)

type ContactsClient struct {
	Client BaseClient
}

func (c *ContactsClient) GetContacts() ([]*pkg.ContactDetails, error) {
	logger.Log.Printf("[ContactsClient] Getting contacts")

	var contacts []*pkg.ContactDetails
	resp, err := c.Client.doRequest("GET", "contacts", nil, &contacts)
	if err != nil {
		logger.Log.Printf("[ContactsClient] Failed to get contacts: %s", err.Error())
		return nil, err
	}

	switch resp.StatusCode {
	case http.StatusOK:
		return contacts, nil
	case http.StatusUnauthorized:
		return nil, errors.New("Unauthorized")
	default:
		return nil, errors.New("Received an unsupported response status: " + resp.Status)
	}
}

func (c *ContactsClient) GetContactRequests() ([]*pkg.ContactDetails, error) {
	logger.Log.Printf("[ContactsClient] Getting contact requests")

	var requests []*pkg.ContactDetails
	resp, err := c.Client.doRequest("GET", "contacts/requests", nil, &requests)
	if err != nil {
		logger.Log.Printf("[ContactsClient] Failed to get contact requests: %s", err.Error())
		return nil, err
	}

	switch resp.StatusCode {
	case http.StatusOK:
		return requests, nil
	case http.StatusUnauthorized:
		return nil, errors.New("Unauthorized")
	default:
		return nil, errors.New("Received an unsupported response status: " + resp.Status)
	}
}

func (c *ContactsClient) SendContactRequest(publicKey, nickname string) error {
	logger.Log.Printf("[ContactsClient] Sending contact request to public key")

	body := pkg.PostContactRequest{
		PublicKey: publicKey,
		Nickname:  nickname,
	}

	resp, err := c.Client.doRequest("POST", "contacts/requests", body, nil)
	if err != nil {
		logger.Log.Printf("[ContactsClient] Failed to send contact request: %s", err.Error())
		return err
	}

	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized:
		return errors.New("Unauthorized")
	default:
		return errors.New("Received an unsupported response status: " + resp.Status)
	}
}
