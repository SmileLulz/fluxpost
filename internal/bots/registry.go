package bots

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/SmileLulz/fluxpost/internal/fileutil"
	"github.com/pelletier/go-toml/v2"
)

const registryHeader = `# Fluxpost bot registry.
# Bot credentials are stored separately in the OS credential manager.

`

type Bot struct {
	ApplicationID   string `toml:"application_id"`
	Name            string `toml:"name"`
	ApplicationName string `toml:"application_name"`
	BotUsername     string `toml:"bot_username,omitempty"`
}

type Registry struct {
	DefaultBotID string `toml:"default_bot_id,omitempty"`
	Bots         []Bot  `toml:"bots"`
}

type RegistryStore struct {
	path string
}

func NewRegistryStore(path string) *RegistryStore {
	return &RegistryStore{path: path}
}

func (s *RegistryStore) Path() string {
	return s.path
}

func (s *RegistryStore) Load() (Registry, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Registry{}, nil
		}

		return Registry{}, fmt.Errorf("read bot registry: %w", err)
	}

	var registry Registry

	decoder := toml.NewDecoder(bytes.NewReader(data)).
		DisallowUnknownFields()

	if err := decoder.Decode(&registry); err != nil {
		return Registry{}, fmt.Errorf("parse bot registry: %w", err)
	}

	if err := validateRegistry(registry); err != nil {
		return Registry{}, err
	}

	return registry, nil
}

func (s *RegistryStore) Save(registry Registry) error {
	if err := validateRegistry(registry); err != nil {
		return err
	}

	encoded, err := toml.Marshal(registry)
	if err != nil {
		return fmt.Errorf("encode bot registry: %w", err)
	}

	data := append([]byte(registryHeader), encoded...)

	if err := fileutil.WriteAtomic(s.path, data, 0600); err != nil {
		return fmt.Errorf("write bot registry: %w", err)
	}

	return nil
}

func validateRegistry(registry Registry) error {
	ids := make(map[string]struct{}, len(registry.Bots))
	defaultFound := false

	for i, bot := range registry.Bots {
		if strings.TrimSpace(bot.ApplicationID) == "" {
			return fmt.Errorf("registry contains a bot without an application ID")
		}

		if strings.TrimSpace(bot.Name) == "" {
			return fmt.Errorf("registry contains a bot without a custom name")
		}

		if _, exists := ids[bot.ApplicationID]; exists {
			return fmt.Errorf(
				"registry contains duplicate application ID %q",
				bot.ApplicationID,
			)
		}

		for j := 0; j < i; j++ {
			if strings.EqualFold(registry.Bots[j].Name, bot.Name) {
				return fmt.Errorf(
					"registry contains duplicate bot name %q",
					bot.Name,
				)
			}
		}

		ids[bot.ApplicationID] = struct{}{}

		if bot.ApplicationID == registry.DefaultBotID {
			defaultFound = true
		}
	}

	if len(registry.Bots) > 0 && registry.DefaultBotID == "" {
		return fmt.Errorf("registry has bots but no default bot")
	}

	if registry.DefaultBotID != "" && !defaultFound {
		return fmt.Errorf(
			"default bot %q does not exist in the registry",
			registry.DefaultBotID,
		)
	}

	return nil
}
