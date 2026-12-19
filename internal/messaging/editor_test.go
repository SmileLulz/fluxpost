package messaging

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/SmileLulz/fluxpost/internal/bots"
	"github.com/SmileLulz/fluxpost/internal/fluxer"
)

type fakeEditorAPI struct {
	message   fluxer.Message
	err       error
	called    bool
	token     string
	channelID string
	messageID string
	payload   any
	files     []fluxer.FilePart
}

func (f *fakeEditorAPI) ModifyMessageWithFiles(
	_ context.Context,
	token string,
	channelID string,
	messageID string,
	payload any,
	files []fluxer.FilePart,
) (fluxer.Message, error) {
	f.called = true
	f.token = token
	f.channelID = channelID
	f.messageID = messageID
	f.payload = payload
	f.files = files

	return f.message, f.err
}

func TestEditUploadsAttachment(t *testing.T) {
	directory := t.TempDir()

	imagePath := filepath.Join(directory, "updated.png")

	if err := os.WriteFile(imagePath, []byte("updated-image"), 0600); err != nil {
		t.Fatal(err)
	}

	createEditTemplate(t, directory, `channel_id = "123456789012345678"
message_id = "987654321098765432"

[[attachments]]
file = "updated.png"
filename = "updated.png"
description = "Updated image"
`)

	api := &fakeEditorAPI{
		message: fluxer.Message{
			ID:        "987654321098765432",
			ChannelID: "123456789012345678",
		},
	}

	editor := Editor{
		TemplatesDirectory: directory,
		Bots:               newEditorTestManager(),
		API:                api,
	}

	_, err := editor.Edit(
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

	if api.files[0].Filename != "updated.png" {
		t.Errorf("filename = %q", api.files[0].Filename)
	}
}

func newEditorTestManager() *fakeBotManager {
	bot1 := bots.Bot{
		ApplicationID: "111111111111111111",
		Name:          "Announcements",
	}

	bot2 := bots.Bot{
		ApplicationID: "222222222222222222",
		Name:          "Game Updates",
	}

	return &fakeBotManager{
		botList:    []bots.Bot{bot1, bot2},
		defaultBot: bot1,
		tokens: map[string]string{
			bot1.ApplicationID: "announcement-token",
			bot2.ApplicationID: "game-token",
		},
	}
}

func createEditTemplate(t *testing.T, directory, content string) string {
	t.Helper()

	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(directory, "announcement.toml")

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestEditUsesDefaultBot(t *testing.T) {
	directory := t.TempDir()

	createEditTemplate(t, directory, `channel_id = "123456789012345678"
message_id = "987654321098765432"
content = "Updated announcement"
`)

	api := &fakeEditorAPI{
		message: fluxer.Message{
			ID:        "987654321098765432",
			ChannelID: "123456789012345678",
			Content:   "Updated announcement",
		},
	}

	editor := Editor{
		TemplatesDirectory: directory,
		Bots:               newEditorTestManager(),
		API:                api,
	}

	result, err := editor.Edit(
		context.Background(),
		[]string{"announcement"},
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	if !api.called {
		t.Fatal("ModifyMessage was not called")
	}

	if api.token != "announcement-token" {
		t.Fatal("incorrect default bot selected")
	}

	if api.messageID != "987654321098765432" {
		t.Fatalf("message ID = %q", api.messageID)
	}

	if result.Message.ID != "987654321098765432" {
		t.Fatalf("unexpected response ID: %q", result.Message.ID)
	}
}

func TestEditUsesSpecifiedBot(t *testing.T) {
	directory := t.TempDir()

	createEditTemplate(t, directory, `channel_id = "123456789012345678"
message_id = "987654321098765432"
content = "Updated game announcement"
`)

	api := &fakeEditorAPI{
		message: fluxer.Message{
			ID:        "987654321098765432",
			ChannelID: "123456789012345678",
		},
	}

	editor := Editor{
		TemplatesDirectory: directory,
		Bots:               newEditorTestManager(),
		API:                api,
	}

	_, err := editor.Edit(
		context.Background(),
		[]string{"announcement"},
		"Game Updates",
	)
	if err != nil {
		t.Fatal(err)
	}

	if api.token != "game-token" {
		t.Fatal("specified bot was not selected")
	}
}

func TestEditRejectsTemplateWithoutMessageID(t *testing.T) {
	directory := t.TempDir()

	createEditTemplate(t, directory, `channel_id = "123456789012345678"
message_id = ""
content = "Updated announcement"
`)

	api := &fakeEditorAPI{}

	editor := Editor{
		TemplatesDirectory: directory,
		Bots:               newEditorTestManager(),
		API:                api,
	}

	_, err := editor.Edit(
		context.Background(),
		[]string{"announcement"},
		"",
	)

	if err == nil {
		t.Fatal("expected missing message ID to be rejected")
	}

	if api.called {
		t.Fatal("API must not be called without a message ID")
	}
}

func TestEditRejectsMissingEditableProperties(t *testing.T) {
	directory := t.TempDir()

	createEditTemplate(t, directory, `channel_id = "123456789012345678"
message_id = "987654321098765432"
`)

	api := &fakeEditorAPI{}

	editor := Editor{
		TemplatesDirectory: directory,
		Bots:               newEditorTestManager(),
		API:                api,
	}

	_, err := editor.Edit(
		context.Background(),
		[]string{"announcement"},
		"",
	)

	if err == nil {
		t.Fatal("expected missing edit properties to be rejected")
	}

	if api.called {
		t.Fatal("API must not be called without edit properties")
	}
}

func TestEditPreservesTemplateMessageID(t *testing.T) {
	directory := t.TempDir()

	path := createEditTemplate(t, directory, `# Existing message

channel_id = "123456789012345678"
message_id = "987654321098765432"
content = "Updated announcement"
`)

	api := &fakeEditorAPI{
		message: fluxer.Message{
			ID:        "987654321098765432",
			ChannelID: "123456789012345678",
		},
	}

	editor := Editor{
		TemplatesDirectory: directory,
		Bots:               newEditorTestManager(),
		API:                api,
	}

	_, err := editor.Edit(
		context.Background(),
		[]string{"announcement"},
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != `# Existing message

channel_id = "123456789012345678"
message_id = "987654321098765432"
content = "Updated announcement"
` {
		t.Fatal("template should remain unchanged after editing")
	}
}

func TestEditPropagatesAPIError(t *testing.T) {
	directory := t.TempDir()

	createEditTemplate(t, directory, `channel_id = "123456789012345678"
message_id = "987654321098765432"
content = "Updated announcement"
`)

	api := &fakeEditorAPI{
		err: errors.New("API unavailable"),
	}

	editor := Editor{
		TemplatesDirectory: directory,
		Bots:               newEditorTestManager(),
		API:                api,
	}

	_, err := editor.Edit(
		context.Background(),
		[]string{"announcement"},
		"",
	)

	if err == nil {
		t.Fatal("expected API error")
	}
}
