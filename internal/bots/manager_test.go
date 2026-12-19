package bots

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SmileLulz/fluxpost/internal/fluxer"
)

type mockCredentials struct {
	values map[string]string
}

func newMockCredentials() *mockCredentials {
	return &mockCredentials{
		values: make(map[string]string),
	}
}

func (m *mockCredentials) Set(id, secret string) error {
	m.values[id] = secret
	return nil
}

func (m *mockCredentials) Get(id string) (string, error) {
	value, ok := m.values[id]
	if !ok {
		return "", errors.New("credential not found")
	}

	return value, nil
}

func (m *mockCredentials) Delete(id string) error {
	delete(m.values, id)
	return nil
}

type mockAPI struct {
	application fluxer.Application
	err         error
}

func (m *mockAPI) GetCurrentApplication(
	_ context.Context,
	_ string,
) (fluxer.Application, error) {
	return m.application, m.err
}

func newTestManager(t *testing.T) (*Manager, *mockCredentials) {
	t.Helper()

	store := newMockCredentials()

	api := &mockAPI{
		application: fluxer.Application{
			ID:   "123456789012345678",
			Name: "Original Bot",
			Bot: &fluxer.Bot{
				ID:       "123456789012345678",
				Username: "original_bot",
			},
		},
	}

	manager := NewManager(
		NewRegistryStore(
			filepath.Join(t.TempDir(), "bots.toml"),
		),
		store,
		api,
	)

	return manager, store
}

func TestAddValidated(t *testing.T) {
	manager, credentials := newTestManager(t)

	bot, err := manager.AddValidated(
		"secret-token",
		fluxer.Application{
			ID:   "123456789012345678",
			Name: "Original Bot",
			Bot: &fluxer.Bot{
				Username: "original_bot",
			},
		},
		"My Custom Name",
	)
	if err != nil {
		t.Fatal(err)
	}

	if bot.Name != "My Custom Name" {
		t.Errorf("Name = %q", bot.Name)
	}

	if bot.ApplicationName != "Original Bot" {
		t.Errorf("ApplicationName = %q", bot.ApplicationName)
	}

	if credentials.values[bot.ApplicationID] != "secret-token" {
		t.Fatal("credential was not stored")
	}

	defaultBot, err := manager.DefaultBot()
	if err != nil {
		t.Fatal(err)
	}

	if defaultBot.ApplicationID != bot.ApplicationID {
		t.Fatal("first registered bot should be default")
	}
}

func TestRegistryDoesNotContainTokens(t *testing.T) {
	manager, _ := newTestManager(t)

	_, err := manager.AddValidated(
		"super-secret-token",
		fluxer.Application{
			ID:   "123456789012345678",
			Name: "Original Bot",
		},
		"My Bot",
	)
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(manager.registry.Path())
	if err != nil {
		t.Fatal(err)
	}

	if string(data) == "" {
		t.Fatal("registry is empty")
	}

	if strings.Contains(string(data), "super-secret-token") {
		t.Fatal("bot token was written into the registry")
	}

	if strings.Contains(string(data), "token") {
		t.Fatal("registry unexpectedly contains a token field")
	}
}

func TestAddRejectsDuplicateBot(t *testing.T) {
	manager, _ := newTestManager(t)

	app := fluxer.Application{
		ID:   "123456789012345678",
		Name: "Original Bot",
	}

	if _, err := manager.AddValidated("token-1", app, "Bot One"); err != nil {
		t.Fatal(err)
	}

	_, err := manager.AddValidated("token-2", app, "Bot Two")

	if !errors.Is(err, ErrDuplicateBot) {
		t.Fatalf("expected ErrDuplicateBot, got %v", err)
	}
}

func TestAddRejectsDuplicateNames(t *testing.T) {
	manager, _ := newTestManager(t)

	first := fluxer.Application{
		ID:   "111111111111111111",
		Name: "First Bot",
	}

	second := fluxer.Application{
		ID:   "222222222222222222",
		Name: "Second Bot",
	}

	if _, err := manager.AddValidated("token-1", first, "My Bot"); err != nil {
		t.Fatal(err)
	}

	_, err := manager.AddValidated("token-2", second, "my bot")

	if !errors.Is(err, ErrDuplicateName) {
		t.Fatalf("expected ErrDuplicateName, got %v", err)
	}
}

func TestSetDefaultAndDelete(t *testing.T) {
	manager, credentials := newTestManager(t)

	first := fluxer.Application{
		ID:   "111111111111111111",
		Name: "First Bot",
	}

	second := fluxer.Application{
		ID:   "222222222222222222",
		Name: "Second Bot",
	}

	bot1, err := manager.AddValidated("token-1", first, "Bot One")
	if err != nil {
		t.Fatal(err)
	}

	bot2, err := manager.AddValidated("token-2", second, "Bot Two")
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.SetDefault(bot2.ApplicationID); err != nil {
		t.Fatal(err)
	}

	defaultBot, err := manager.DefaultBot()
	if err != nil {
		t.Fatal(err)
	}

	if defaultBot.ApplicationID != bot2.ApplicationID {
		t.Fatal("default bot was not changed")
	}

	if err := manager.Delete(bot2.ApplicationID); err != nil {
		t.Fatal(err)
	}

	defaultBot, err = manager.DefaultBot()
	if err != nil {
		t.Fatal(err)
	}

	if defaultBot.ApplicationID != bot1.ApplicationID {
		t.Fatal("deleting the default bot should select the first remaining bot")
	}

	if _, ok := credentials.values[bot2.ApplicationID]; ok {
		t.Fatal("deleted bot credential was not removed")
	}

	if _, err := manager.GetToken(bot2.ApplicationID); !errors.Is(err, ErrBotNotFound) {
		t.Fatalf("expected ErrBotNotFound, got %v", err)
	}
}

func TestDeleteLastBotClearsDefault(t *testing.T) {
	manager, _ := newTestManager(t)

	bot, err := manager.AddValidated(
		"token",
		fluxer.Application{
			ID:   "123456789012345678",
			Name: "Bot",
		},
		"Bot",
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.Delete(bot.ApplicationID); err != nil {
		t.Fatal(err)
	}

	_, err = manager.DefaultBot()

	if !errors.Is(err, ErrNoBots) {
		t.Fatalf("expected ErrNoBots, got %v", err)
	}
}

func TestGetToken(t *testing.T) {
	manager, _ := newTestManager(t)

	bot, err := manager.AddValidated(
		"my-secret",
		fluxer.Application{
			ID:   "123456789012345678",
			Name: "Bot",
		},
		"Bot",
	)
	if err != nil {
		t.Fatal(err)
	}

	token, err := manager.GetToken(bot.ApplicationID)
	if err != nil {
		t.Fatal(err)
	}

	if token != "my-secret" {
		t.Fatal("incorrect token returned")
	}
}
