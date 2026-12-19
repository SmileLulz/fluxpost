package messaging

import (
	"context"
	"fmt"

	"github.com/SmileLulz/fluxpost/internal/bots"
	"github.com/SmileLulz/fluxpost/internal/fluxer"
	"github.com/SmileLulz/fluxpost/internal/templates"
)

type MessageModifier interface {
	ModifyMessageWithFiles(
		ctx context.Context,
		token string,
		channelID string,
		messageID string,
		payload any,
		files []fluxer.FilePart,
	) (fluxer.Message, error)
}

type Editor struct {
	TemplatesDirectory string
	Bots               BotManager
	API                MessageModifier
}

type EditResult struct {
	TemplatePath string
	Bot          bots.Bot
	Message      fluxer.Message
}

func (e *Editor) Edit(
	ctx context.Context,
	templateParts []string,
	botName string,
) (EditResult, error) {
	var result EditResult

	if e.Bots == nil {
		return result, fmt.Errorf("bot manager is unavailable")
	}

	if e.API == nil {
		return result, fmt.Errorf("Fluxer message editor is unavailable")
	}

	path, err := templates.Resolve(
		e.TemplatesDirectory,
		templateParts,
	)
	if err != nil {
		return result, err
	}

	tmpl, err := templates.LoadForEdit(path)
	if err != nil {
		return result, fmt.Errorf("load edit template: %w", err)
	}

	bot, err := selectBot(e.Bots, botName)
	if err != nil {
		return result, err
	}

	token, err := e.Bots.GetToken(bot.ApplicationID)
	if err != nil {
		return result, fmt.Errorf(
			"retrieve credentials for bot %q: %w",
			bot.Name,
			err,
		)
	}

	payload, files, err := buildMessagePayload(path, tmpl)
	if err != nil {
		return result, err
	}

	message, err := e.API.ModifyMessageWithFiles(
		ctx,
		token,
		tmpl.ChannelID,
		tmpl.MessageID,
		payload,
		files,
	)
	if err != nil {
		return result, fmt.Errorf("edit Fluxer message: %w", err)
	}

	if message.ID != tmpl.MessageID {
		return result, fmt.Errorf(
			"Fluxer returned a different message ID than requested",
		)
	}

	result = EditResult{
		TemplatePath: path,
		Bot:          bot,
		Message:      message,
	}

	return result, nil
}

// Keep the editor's dependency contract explicit.
var _ BotManager = (*bots.Manager)(nil)
