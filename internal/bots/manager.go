package bots

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode"

	"github.com/SmileLulz/fluxpost/internal/fluxer"
	"github.com/SmileLulz/fluxpost/internal/securestore"
)

var (
	ErrBotNotFound   = errors.New("bot not found")
	ErrNoBots        = errors.New("no bots configured")
	ErrDuplicateBot  = errors.New("bot is already registered")
	ErrDuplicateName = errors.New("another bot already uses this name")
)

type CredentialStore interface {
	Set(id, secret string) error
	Get(id string) (string, error)
	Delete(id string) error
}

type ApplicationAPI interface {
	GetCurrentApplication(
		ctx context.Context,
		token string,
	) (fluxer.Application, error)
}

type Manager struct {
	registry    *RegistryStore
	credentials CredentialStore
	api         ApplicationAPI

	mu sync.Mutex
}

func NewManager(
	registry *RegistryStore,
	credentials CredentialStore,
	api ApplicationAPI,
) *Manager {
	return &Manager{
		registry:    registry,
		credentials: credentials,
		api:         api,
	}
}

// ValidateToken validates a token without persisting it.
func (m *Manager) ValidateToken(
	ctx context.Context,
	token string,
) (fluxer.Application, error) {
	if m.api == nil {
		return fluxer.Application{}, fmt.Errorf("Fluxer API client is unavailable")
	}

	return m.api.GetCurrentApplication(ctx, token)
}

func (m *Manager) List() ([]Bot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	registry, err := m.registry.Load()
	if err != nil {
		return nil, err
	}

	return append([]Bot(nil), registry.Bots...), nil
}

func (m *Manager) DefaultBot() (Bot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	registry, err := m.registry.Load()
	if err != nil {
		return Bot{}, err
	}

	if registry.DefaultBotID == "" {
		return Bot{}, ErrNoBots
	}

	for _, bot := range registry.Bots {
		if bot.ApplicationID == registry.DefaultBotID {
			return bot, nil
		}
	}

	return Bot{}, ErrBotNotFound
}

func (m *Manager) AddValidated(
	token string,
	application fluxer.Application,
	name string,
) (Bot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.credentials == nil {
		return Bot{}, fmt.Errorf("credential store is unavailable")
	}

	if strings.TrimSpace(token) == "" {
		return Bot{}, fmt.Errorf("bot token cannot be empty")
	}

	if strings.TrimSpace(application.ID) == "" {
		return Bot{}, fmt.Errorf("application ID cannot be empty")
	}

	name, err := validateBotName(name)
	if err != nil {
		return Bot{}, err
	}

	registry, err := m.registry.Load()
	if err != nil {
		return Bot{}, err
	}

	for _, existing := range registry.Bots {
		if existing.ApplicationID == application.ID {
			return Bot{}, ErrDuplicateBot
		}

		if strings.EqualFold(existing.Name, name) {
			return Bot{}, ErrDuplicateName
		}
	}

	bot := Bot{
		ApplicationID:   application.ID,
		Name:            name,
		ApplicationName: application.Name,
	}

	if application.Bot != nil {
		bot.BotUsername = application.Bot.Username
	}

	// Save the secret first. Metadata is committed only if
	// the credential was successfully stored.
	if err := m.credentials.Set(bot.ApplicationID, token); err != nil {
		return Bot{}, err
	}

	registry.Bots = append(registry.Bots, bot)

	// The first registered bot automatically becomes default.
	if registry.DefaultBotID == "" {
		registry.DefaultBotID = bot.ApplicationID
	}

	if err := m.registry.Save(registry); err != nil {
		rollbackErr := m.credentials.Delete(bot.ApplicationID)

		if rollbackErr != nil {
			return Bot{}, errors.Join(
				fmt.Errorf("save bot registry: %w", err),
				fmt.Errorf("rollback credential: %w", rollbackErr),
			)
		}

		return Bot{}, fmt.Errorf("save bot registry: %w", err)
	}

	return bot, nil
}

func (m *Manager) SetDefault(applicationID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	registry, err := m.registry.Load()
	if err != nil {
		return err
	}

	found := false

	for _, bot := range registry.Bots {
		if bot.ApplicationID == applicationID {
			found = true
			break
		}
	}

	if !found {
		return ErrBotNotFound
	}

	registry.DefaultBotID = applicationID

	return m.registry.Save(registry)
}

// Delete removes a bot from the local Fluxpost registry.
// It does not delete the actual application from Fluxer.
func (m *Manager) Delete(applicationID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.credentials == nil {
		return fmt.Errorf("credential store is unavailable")
	}

	registry, err := m.registry.Load()
	if err != nil {
		return err
	}

	index := -1

	for i, bot := range registry.Bots {
		if bot.ApplicationID == applicationID {
			index = i
			break
		}
	}

	if index == -1 {
		return ErrBotNotFound
	}

	original := registry
	original.Bots = append([]Bot(nil), registry.Bots...)

	registry.Bots = append(
		registry.Bots[:index],
		registry.Bots[index+1:]...,
	)

	if registry.DefaultBotID == applicationID {
		registry.DefaultBotID = ""

		if len(registry.Bots) > 0 {
			registry.DefaultBotID = registry.Bots[0].ApplicationID
		}
	}

	// Update metadata first. If credential deletion fails,
	// restore the previous registry.
	if err := m.registry.Save(registry); err != nil {
		return err
	}

	if err := m.credentials.Delete(applicationID); err != nil {
		rollbackErr := m.registry.Save(original)

		if rollbackErr != nil {
			return errors.Join(
				fmt.Errorf("delete bot credential: %w", err),
				fmt.Errorf("restore bot registry: %w", rollbackErr),
			)
		}

		return fmt.Errorf("delete bot credential: %w", err)
	}

	return nil
}

// GetToken returns a registered bot's credential.
func (m *Manager) GetToken(applicationID string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	registry, err := m.registry.Load()
	if err != nil {
		return "", err
	}

	found := false

	for _, bot := range registry.Bots {
		if bot.ApplicationID == applicationID {
			found = true
			break
		}
	}

	if !found {
		return "", ErrBotNotFound
	}

	return m.credentials.Get(applicationID)
}

func validateBotName(name string) (string, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return "", fmt.Errorf("bot name cannot be empty")
	}

	if len([]rune(name)) > 64 {
		return "", fmt.Errorf("bot name cannot exceed 64 characters")
	}

	for _, r := range name {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("bot name contains invalid control characters")
		}
	}

	return name, nil
}

// Keep a compile-time check that the native keyring implements
// the credential-store contract.
var _ CredentialStore = (*securestore.Keyring)(nil)
