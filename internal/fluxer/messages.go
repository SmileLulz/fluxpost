package fluxer

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const maxAPIResponseSize = 4 << 20

type Message struct {
	ID        string `json:"id"`
	ChannelID string `json:"channel_id"`
	Content   string `json:"content"`
	Timestamp string `json:"timestamp"`
}

type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("Fluxer API returned HTTP %d", e.StatusCode)
	}

	return fmt.Sprintf(
		"Fluxer API returned HTTP %d: %s",
		e.StatusCode,
		e.Body,
	)
}

// CreateMessage creates a new message in a Fluxer channel.
//
// payload must be a JSON-serializable message request.
// Authentication tokens are never included in returned errors.
func (c *Client) CreateMessage(
	ctx context.Context,
	token string,
	channelID string,
	payload any,
) (Message, error) {
	return c.CreateMessageWithFiles(
		ctx,
		token,
		channelID,
		payload,
		nil,
	)
}

func (c *Client) CreateMessageWithFiles(
	ctx context.Context,
	token string,
	channelID string,
	payload any,
	files []FilePart,
) (Message, error) {
	return c.messageRequest(
		ctx,
		http.MethodPost,
		token,
		channelID,
		"",
		payload,
		files,
	)
}

func validSnowflake(value string) bool {
	if value == "" {
		return false
	}

	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}

	// Verify it fits within the unsigned 64-bit range.
	if _, err := strconv.ParseUint(value, 10, 64); err != nil {
		return false
	}

	return true
}

func sanitizeAPIError(body []byte) string {
	value := strings.TrimSpace(string(body))

	if len(value) > 2048 {
		value = value[:2048] + "..."
	}

	return value
}
