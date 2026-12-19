package messaging

import (
	"context"
	"fmt"
	"strings"

	"github.com/SmileLulz/fluxpost/internal/bots"
	"github.com/SmileLulz/fluxpost/internal/fluxer"
	"github.com/SmileLulz/fluxpost/internal/templates"
)

type BotManager interface {
	List() ([]bots.Bot, error)
	DefaultBot() (bots.Bot, error)
	GetToken(applicationID string) (string, error)
}

type MessageAPI interface {
	CreateMessageWithFiles(
		ctx context.Context,
		token string,
		channelID string,
		payload any,
		files []fluxer.FilePart,
	) (fluxer.Message, error)
}

type Sender struct {
	TemplatesDirectory string
	Bots               BotManager
	API                MessageAPI
}

type Result struct {
	TemplatePath      string
	Bot               bots.Bot
	Message           fluxer.Message
	PreviousMessageID string
	MessageIDSaved    bool
}

type PersistenceError struct {
	MessageID string
	Err       error
}

type ExistingMessageError struct {
	MessageID string
}

func (e *ExistingMessageError) Error() string {
	return fmt.Sprintf(
		"template already references message ID %s; use 'fluxpost edit' to modify it, or confirm a new send",
		e.MessageID,
	)
}

func (e *PersistenceError) Error() string {
	return fmt.Sprintf(
		"message was sent successfully (ID: %s), but the template could not be updated: %v",
		e.MessageID,
		e.Err,
	)
}

func (e *PersistenceError) Unwrap() error {
	return e.Err
}

func (s *Sender) Send(
	ctx context.Context,
	templateParts []string,
	botName string,
) (Result, error) {
	return s.SendWithOptions(
		ctx,
		templateParts,
		botName,
		false,
	)
}

func (s *Sender) SendWithOptions(
	ctx context.Context,
	templateParts []string,
	botName string,
	force bool,
) (Result, error) {
	var result Result

	if s.Bots == nil {
		return result, fmt.Errorf("bot manager is unavailable")
	}

	if s.API == nil {
		return result, fmt.Errorf("Fluxer API client is unavailable")
	}

	path, err := templates.Resolve(
		s.TemplatesDirectory,
		templateParts,
	)
	if err != nil {
		return result, err
	}

	tmpl, err := templates.Load(path)
	if err != nil {
		return result, fmt.Errorf("load message template: %w", err)
	}

	result = Result{
		TemplatePath:      path,
		PreviousMessageID: tmpl.MessageID,
	}

	if tmpl.MessageID != "" && !force {
		return result, &ExistingMessageError{
			MessageID: tmpl.MessageID,
		}
	}

	bot, err := selectBot(s.Bots, botName)
	if err != nil {
		return result, err
	}

	token, err := s.Bots.GetToken(bot.ApplicationID)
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

	result.Bot = bot

	message, err := s.API.CreateMessageWithFiles(
		ctx,
		token,
		tmpl.ChannelID,
		payload,
		files,
	)
	if err != nil {
		return result, fmt.Errorf("send Fluxer message: %w", err)
	}

	result.Message = message

	if err := templates.UpdateMessageID(path, message.ID); err != nil {
		return result, &PersistenceError{
			MessageID: message.ID,
			Err:       err,
		}
	}

	result.MessageIDSaved = true

	return result, nil
}

func (s *Sender) selectBot(name string) (bots.Bot, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		bot, err := s.Bots.DefaultBot()
		if err != nil {
			return bots.Bot{}, fmt.Errorf("resolve default bot: %w", err)
		}

		return bot, nil
	}

	list, err := s.Bots.List()
	if err != nil {
		return bots.Bot{}, err
	}

	for _, bot := range list {
		if strings.EqualFold(bot.Name, name) {
			return bot, nil
		}
	}

	return bots.Bot{}, fmt.Errorf(
		"bot %q is not registered; run 'fluxpost bot' to manage bots",
		name,
	)
}
