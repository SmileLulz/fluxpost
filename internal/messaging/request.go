package messaging

import (
	"fmt"

	"github.com/SmileLulz/fluxpost/internal/fluxer"
	"github.com/SmileLulz/fluxpost/internal/templates"
)

// MessagePayload contains only API message properties.
// Channel ID and message ID remain local template metadata.
type MessagePayload struct {
	Content         *string                    `json:"content,omitempty"`
	Embeds          *[]templates.Embed         `json:"embeds,omitempty"`
	AllowedMentions *templates.AllowedMentions `json:"allowed_mentions,omitempty"`
	Attachments     *[]fluxer.DirectAttachment `json:"attachments,omitempty"`
}

func buildMessagePayload(
	templatePath string,
	tmpl templates.MessageTemplate,
) (MessagePayload, []fluxer.FilePart, error) {
	metadata, files, err := prepareAttachments(
		templatePath,
		tmpl.Attachments,
	)
	if err != nil {
		return MessagePayload{}, nil, fmt.Errorf(
			"prepare attachments: %w",
			err,
		)
	}

	return MessagePayload{
		Content:         tmpl.Content,
		Embeds:          tmpl.Embeds,
		AllowedMentions: tmpl.AllowedMentions,
		Attachments:     metadata,
	}, files, nil
}
