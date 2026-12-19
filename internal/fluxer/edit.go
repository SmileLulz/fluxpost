package fluxer

import (
	"context"
	"net/http"
)

// ModifyMessage edits an existing message.
//
// Properties omitted from payload are left unchanged by Fluxer.
func (c *Client) ModifyMessage(
	ctx context.Context,
	token string,
	channelID string,
	messageID string,
	payload any,
) (Message, error) {
	return c.ModifyMessageWithFiles(
		ctx,
		token,
		channelID,
		messageID,
		payload,
		nil,
	)
}

func (c *Client) ModifyMessageWithFiles(
	ctx context.Context,
	token string,
	channelID string,
	messageID string,
	payload any,
	files []FilePart,
) (Message, error) {
	return c.messageRequest(
		ctx,
		http.MethodPatch,
		token,
		channelID,
		messageID,
		payload,
		files,
	)
}
