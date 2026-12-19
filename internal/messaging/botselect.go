package messaging

import (
	"fmt"
	"strings"

	"github.com/SmileLulz/fluxpost/internal/bots"
)

func selectBot(manager BotManager, name string) (bots.Bot, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		bot, err := manager.DefaultBot()
		if err != nil {
			return bots.Bot{}, fmt.Errorf(
				"resolve default bot: %w",
				err,
			)
		}

		return bot, nil
	}

	list, err := manager.List()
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
