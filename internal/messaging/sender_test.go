package messaging

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SmileLulz/fluxpost/internal/bots"
	"github.com/SmileLulz/fluxpost/internal/fluxer"
)

type fakeBotManager struct {
	botList    []bots.Bot
	defaultBot bots.Bot
	tokens     map[string]string
}

func (f *fakeBotManager) List() ([]bots.Bot, error) {
	return f.botList, nil
}

func (f *fakeBotManager) DefaultBot() (bots.Bot, error) {
	if f.defaultBot.ApplicationID == "" {
		return bots.Bot{}, bots.ErrNoBots
	}
	return f.defaultBot, nil
}

func (f *fakeBotManager) GetToken(id string) (string, error) {
	token, ok := f.tokens[id]
	if !ok {
		return "", errors.New("credential not found")
	}
	return token, nil
}

type fakeMessageAPI struct {
	message   fluxer.Message
	err       error
	token     string
	channelID string
	payload   any
	called    bool
	files     []fluxer.FilePart
}

func (f *fakeMessageAPI) CreateMessageWithFiles(
	_ context.Context,
	token string,
	channelID string,
	payload any,
	files []fluxer.FilePart,
) (fluxer.Message, error) {
	f.called = true
	f.token = token
	f.channelID = channelID
	f.payload = payload
	f.files = files

	return f.message, f.err
}

func createTestTemplate(t *testing.T, directory, content string) string {
	t.Helper()

	path := filepath.Join(directory, "announcement.toml")

	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	return path
}

func newTestSender(directory string, api *fakeMessageAPI) *Sender {
	bot1 := bots.Bot{
		ApplicationID:   "111111111111111111",
		Name:            "Announcements",
		ApplicationName: "Original Announcements",
	}

	bot2 := bots.Bot{
		ApplicationID:   "222222222222222222",
		Name:            "Game Updates",
		ApplicationName: "Original Game Updates",
	}

	manager := &fakeBotManager{
		botList:    []bots.Bot{bot1, bot2},
		defaultBot: bot1,
		tokens: map[string]string{
			bot1.ApplicationID: "announcement-token",
			bot2.ApplicationID: "game-token",
		},
	}

	return &Sender{
		TemplatesDirectory: directory,
		Bots:               manager,
		API:                api,
	}
}

func TestSendUsesDefaultBotAndPersistsMessageID(t *testing.T) {
	directory := t.TempDir()

	path := createTestTemplate(t, directory, `# Test announcement

channel_id = "123456789012345678"
message_id = ""
content = "Hello Fluxer!"
`)

	api := &fakeMessageAPI{
		message: fluxer.Message{
			ID:        "987654321098765432",
			ChannelID: "123456789012345678",
			Content:   "Hello Fluxer!",
		},
	}

	sender := newTestSender(directory, api)

	result, err := sender.Send(
		context.Background(),
		[]string{"announcement"},
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	if !api.called {
		t.Fatal("API was not called")
	}

	if api.token != "announcement-token" {
		t.Fatal("incorrect default bot token selected")
	}

	if api.channelID != "123456789012345678" {
		t.Fatalf("incorrect channel ID: %q", api.channelID)
	}

	if result.Message.ID != "987654321098765432" {
		t.Fatalf("unexpected message ID: %q", result.Message.ID)
	}

	if !result.MessageIDSaved {
		t.Fatal("message ID was not marked as saved")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(data), `message_id = "987654321098765432"`) {
		t.Fatal("message ID was not persisted to the template")
	}

	if !strings.Contains(string(data), "# Test announcement") {
		t.Fatal("template comments were not preserved")
	}
}

func TestSendUsesSpecifiedBot(t *testing.T) {
	directory := t.TempDir()

	createTestTemplate(t, directory, `channel_id = "123456789012345678"
message_id = ""
content = "Game update"
`)

	api := &fakeMessageAPI{
		message: fluxer.Message{
			ID: "987654321098765432",
		},
	}

	sender := newTestSender(directory, api)

	_, err := sender.Send(
		context.Background(),
		[]string{"announcement"},
		"gAmE uPdAtEs",
	)
	if err != nil {
		t.Fatal(err)
	}

	if api.token != "game-token" {
		t.Fatal("specified bot was not selected")
	}
}

func TestSendRecordsPreviousMessageID(t *testing.T) {
	directory := t.TempDir()

	createTestTemplate(t, directory, `channel_id = "123456789012345678"
message_id = "111111111111111111"
content = "New announcement"
`)

	api := &fakeMessageAPI{
		message: fluxer.Message{
			ID: "987654321098765432",
		},
	}

	sender := newTestSender(directory, api)

	result, err := sender.SendWithOptions(
		context.Background(),
		[]string{"announcement"},
		"",
		true,
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.PreviousMessageID != "111111111111111111" {
		t.Fatalf("previous ID = %q", result.PreviousMessageID)
	}

	if result.Message.ID != "987654321098765432" {
		t.Fatalf("new ID = %q", result.Message.ID)
	}
}

func TestSendRefusesExistingMessageIDWithoutForce(t *testing.T) {
	directory := t.TempDir()

	path := createTestTemplate(t, directory, `# Existing announcement

channel_id = "123456789012345678"
message_id = "111111111111111111"
content = "New announcement"
`)

	api := &fakeMessageAPI{}

	sender := newTestSender(directory, api)

	result, err := sender.Send(
		context.Background(),
		[]string{"announcement"},
		"",
	)

	var existingErr *ExistingMessageError

	if !errors.As(err, &existingErr) {
		t.Fatalf(
			"expected ExistingMessageError, got %v",
			err,
		)
	}

	if existingErr.MessageID != "111111111111111111" {
		t.Errorf(
			"existing message ID = %q",
			existingErr.MessageID,
		)
	}

	if api.called {
		t.Fatal("Fluxer API must not be called")
	}

	if result.PreviousMessageID != "111111111111111111" {
		t.Fatal("previous message reference was not preserved")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(
		string(data),
		`message_id = "111111111111111111"`,
	) {
		t.Fatal("existing message ID was changed")
	}
}

func TestSendWithForceReplacesExistingMessageID(t *testing.T) {
	directory := t.TempDir()

	path := createTestTemplate(t, directory, `channel_id = "123456789012345678"
message_id = "111111111111111111"
content = "New announcement"
`)

	api := &fakeMessageAPI{
		message: fluxer.Message{
			ID:        "987654321098765432",
			ChannelID: "123456789012345678",
		},
	}

	sender := newTestSender(directory, api)

	result, err := sender.SendWithOptions(
		context.Background(),
		[]string{"announcement"},
		"",
		true,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !api.called {
		t.Fatal("expected Fluxer API to be called")
	}

	if result.PreviousMessageID != "111111111111111111" {
		t.Fatal("previous message ID was not recorded")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(
		string(data),
		`message_id = "987654321098765432"`,
	) {
		t.Fatal("new message ID was not persisted")
	}
}

func TestSendUploadsAttachment(t *testing.T) {
	directory := t.TempDir()

	imagePath := filepath.Join(directory, "banner.png")

	if err := os.WriteFile(imagePath, []byte("fake-image"), 0600); err != nil {
		t.Fatal(err)
	}

	path := createTestTemplate(t, directory, `channel_id = "123456789012345678"
message_id = ""
content = "Here is our banner!"

[[attachments]]
file = "banner.png"
title = "Server Banner"
description = "Official banner"

[[embeds]]
title = "Announcement"

[embeds.image]
url = "attachment://banner.png"
`)

	api := &fakeMessageAPI{
		message: fluxer.Message{
			ID:        "987654321098765432",
			ChannelID: "123456789012345678",
		},
	}

	sender := newTestSender(directory, api)

	result, err := sender.Send(
		context.Background(),
		[]string{"announcement"},
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(api.files) != 1 {
		t.Fatalf("expected 1 uploaded file, got %d", len(api.files))
	}

	if api.files[0].Filename != "banner.png" {
		t.Errorf("filename = %q", api.files[0].Filename)
	}

	payload, ok := api.payload.(MessagePayload)
	if !ok {
		t.Fatal("unexpected message payload type")
	}

	if payload.Attachments == nil || len(*payload.Attachments) != 1 {
		t.Fatal("attachment metadata missing")
	}

	if (*payload.Attachments)[0].Filename != "banner.png" {
		t.Fatal("incorrect attachment metadata filename")
	}

	if !result.MessageIDSaved {
		t.Fatal("message ID should have been persisted")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(data), `message_id = "987654321098765432"`) {
		t.Fatal("message ID was not persisted")
	}
}

func TestSendDoesNotUpdateTemplateWhenAPIFails(t *testing.T) {
	directory := t.TempDir()

	path := createTestTemplate(t, directory, `channel_id = "123456789012345678"
message_id = ""
content = "Hello"
`)

	api := &fakeMessageAPI{
		err: errors.New("API unavailable"),
	}

	sender := newTestSender(directory, api)

	_, err := sender.Send(
		context.Background(),
		[]string{"announcement"},
		"",
	)
	if err == nil {
		t.Fatal("expected API error")
	}

	data, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}

	if !strings.Contains(string(data), `message_id = ""`) {
		t.Fatal("message_id changed even though sending failed")
	}
}

func TestSendRejectsUnknownBot(t *testing.T) {
	directory := t.TempDir()

	createTestTemplate(t, directory, `channel_id = "123456789012345678"
message_id = ""
content = "Hello"
`)

	api := &fakeMessageAPI{}

	sender := newTestSender(directory, api)

	_, err := sender.Send(
		context.Background(),
		[]string{"announcement"},
		"Unknown Bot",
	)

	if err == nil {
		t.Fatal("expected unknown bot to be rejected")
	}

	if api.called {
		t.Fatal("API must not be called for an unknown bot")
	}
}

func TestSendRejectsMissingTemplate(t *testing.T) {
	directory := t.TempDir()
	api := &fakeMessageAPI{}
	sender := newTestSender(directory, api)

	_, err := sender.Send(
		context.Background(),
		[]string{"missing"},
		"",
	)

	if err == nil {
		t.Fatal("expected missing template to be rejected")
	}

	if api.called {
		t.Fatal("API must not be called for a missing template")
	}
}
