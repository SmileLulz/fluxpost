package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/SmileLulz/fluxpost/internal/appdirs"
	"github.com/SmileLulz/fluxpost/internal/bots"
	"github.com/SmileLulz/fluxpost/internal/fluxer"
	"github.com/SmileLulz/fluxpost/internal/prompt"
	"github.com/SmileLulz/fluxpost/internal/securestore"
)

func runBot(out io.Writer) error {
	paths, err := appdirs.Resolve()
	if err != nil {
		return err
	}

	if err := paths.Ensure(); err != nil {
		return err
	}

	registry := bots.NewRegistryStore(
		filepath.Join(paths.DataDir, "bots.toml"),
	)

	manager := bots.NewManager(
		registry,
		securestore.NewKeyring(),
		fluxer.NewClient(),
	)

	return runBotMenu(manager, out)
}

func runBotMenu(manager *bots.Manager, out io.Writer) error {
	for {
		list, err := manager.List()
		if err != nil {
			return err
		}

		defaultBot, _ := manager.DefaultBot()
		hasDefault := defaultBot.ApplicationID != ""

		fmt.Fprintln(out)
		fmt.Fprintln(out, "Fluxpost - Bot Manager")
		fmt.Fprintln(out, "----------------------")
		fmt.Fprintln(out, "N) Add new bot")
		fmt.Fprintln(out, "B) Select default bot")
		fmt.Fprintln(out, "D) Delete bot")
		fmt.Fprintln(out, "Q) Back/quit")
		fmt.Fprintln(out)

		if len(list) == 0 {
			fmt.Fprintln(out, "No bots have been configured yet.")
		} else {
			fmt.Fprintln(out, "Configured bots:")

			for i, bot := range list {
				marker := ""

				if hasDefault && bot.ApplicationID == defaultBot.ApplicationID {
					marker = " (default)"
				}

				fmt.Fprintf(
					out,
					"  %d) %s%s\n",
					i+1,
					bot.Name,
					marker,
				)
			}
		}

		fmt.Fprintln(out)

		choice, err := prompt.ReadLine(
			"Select an option: ",
			false,
			"",
			os.Stdin,
			out,
		)

		if errors.Is(err, prompt.ErrBack) {
			return nil
		}

		if err != nil {
			return err
		}

		switch strings.ToLower(strings.TrimSpace(choice)) {
		case "n":
			if err := addBot(manager, out); err != nil {
				return err
			}

		case "b":
			if len(list) == 0 {
				fmt.Fprintln(out, "There are no bots to select.")
				continue
			}

			selected, err := chooseBot(list, out)
			if err != nil {
				if errors.Is(err, prompt.ErrBack) {
					continue
				}
				return err
			}

			if selected == nil {
				continue
			}

			if err := manager.SetDefault(selected.ApplicationID); err != nil {
				fmt.Fprintf(out, "Could not change default bot: %v\n", err)
				continue
			}

			fmt.Fprintf(out, "Default bot set to: %s\n", selected.Name)

		case "d":
			if len(list) == 0 {
				fmt.Fprintln(out, "There are no bots to delete.")
				continue
			}

			selected, err := chooseBot(list, out)
			if err != nil {
				if errors.Is(err, prompt.ErrBack) {
					continue
				}
				return err
			}

			if selected == nil {
				continue
			}

			fmt.Fprintf(
				out,
				"\nThis will remove %q from this computer's Fluxpost registry.\n",
				selected.Name,
			)
			fmt.Fprintln(out, "It will NOT delete the bot application from Fluxer.")

			confirmation, err := prompt.ReadLine(
				"Type DELETE to confirm (Ctrl+Q to cancel): ",
				false,
				"",
				os.Stdin,
				out,
			)

			if errors.Is(err, prompt.ErrBack) {
				continue
			}

			if err != nil {
				return err
			}

			if confirmation != "DELETE" {
				fmt.Fprintln(out, "Deletion cancelled.")
				continue
			}

			if err := manager.Delete(selected.ApplicationID); err != nil {
				fmt.Fprintf(out, "Could not delete bot: %v\n", err)
				continue
			}

			fmt.Fprintf(out, "Bot %q deleted from Fluxpost.\n", selected.Name)

		case "q", "quit", "back":
			return nil

		default:
			fmt.Fprintln(out, "Invalid option. Choose N, B, D, or Q.")
		}
	}
}

func chooseBot(
	list []bots.Bot,
	out io.Writer,
) (*bots.Bot, error) {
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Select a bot:")

	for i, bot := range list {
		fmt.Fprintf(out, "%d) %s\n", i+1, bot.Name)
	}

	fmt.Fprintln(out, "Q) Back/quit")
	fmt.Fprintln(out)

	for {
		choice, err := prompt.ReadLine(
			"Selection: ",
			false,
			"",
			os.Stdin,
			out,
		)

		if errors.Is(err, prompt.ErrBack) {
			return nil, nil
		}

		if err != nil {
			return nil, err
		}

		choice = strings.TrimSpace(choice)

		if strings.EqualFold(choice, "q") {
			return nil, nil
		}

		index, err := strconv.Atoi(choice)
		if err != nil || index < 1 || index > len(list) {
			fmt.Fprintln(out, "Invalid selection. Try again.")
			continue
		}

		selected := list[index-1]
		return &selected, nil
	}
}

func addBot(manager *bots.Manager, out io.Writer) error {
	for {
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Add new bot")
		fmt.Fprintln(out, "-----------")
		fmt.Fprintln(out, "Ctrl+Q) Back/quit")

		token, err := prompt.ReadLine(
			"Bot token: ",
			true,
			"",
			os.Stdin,
			out,
		)

		if errors.Is(err, prompt.ErrBack) {
			return nil
		}

		if err != nil {
			return err
		}

		token = strings.TrimSpace(token)

		if token == "" {
			fmt.Fprintln(out, "Bot token cannot be empty.")
			continue
		}

		fmt.Fprintln(out, "Validating bot token...")

		ctx, cancel := context.WithTimeout(
			context.Background(),
			20*time.Second,
		)

		application, err := manager.ValidateToken(ctx, token)
		cancel()

		if err != nil {
			if errors.Is(err, fluxer.ErrInvalidToken) {
				fmt.Fprintln(out, "Fluxer rejected this token. Check it and try again.")
			} else {
				fmt.Fprintf(out, "Could not validate bot token: %v\n", err)
			}
			continue
		}

		suggestedName := application.SuggestedName()

		if suggestedName == "" {
			fmt.Fprintln(out, "Fluxer did not provide a usable bot name.")
			continue
		}

		// Second stage: custom display name.
		for {
			fmt.Fprintln(out)
			fmt.Fprintln(out, "Bot identity retrieved successfully.")
			fmt.Fprintf(out, "Original name: %s\n", suggestedName)
			fmt.Fprintln(out, "Ctrl+Q) Back/quit")
			fmt.Fprintln(out, "Ctrl+U) Clear the name")

			name, err := prompt.ReadLine(
				"Custom bot name: ",
				false,
				suggestedName,
				os.Stdin,
				out,
			)

			if errors.Is(err, prompt.ErrBack) {
				// Back to the token stage.
				break
			}

			if err != nil {
				return err
			}

			name = strings.TrimSpace(name)

			if name == "" {
				name = suggestedName
			}

			fmt.Fprintln(out)
			fmt.Fprintf(out, "Bot: %s\n", name)
			fmt.Fprintf(out, "Application ID: %s\n", application.ID)
			fmt.Fprintln(out)
			fmt.Fprintln(out, "Enter) Confirm")
			fmt.Fprintln(out, "Ctrl+Q) Back/quit")

			confirmation, err := prompt.ReadLine(
				"Press Enter to confirm: ",
				false,
				"",
				os.Stdin,
				out,
			)

			if errors.Is(err, prompt.ErrBack) {
				// Back to the custom name stage.
				continue
			}

			if err != nil {
				return err
			}

			if confirmation != "" {
				fmt.Fprintln(out, "Press Enter without typing to confirm.")
				continue
			}

			bot, err := manager.AddValidated(
				token,
				application,
				name,
			)
			if err != nil {
				fmt.Fprintf(out, "Could not add bot: %v\n", err)

				if errors.Is(err, bots.ErrDuplicateName) {
					// Let the user choose another custom name.
					continue
				}

				// Return to the bot manager for other errors,
				// such as unavailable credential storage.
				return nil
			}

			fmt.Fprintln(out)
			fmt.Fprintf(out, "Successfully added bot: %s\n", bot.Name)

			if defaultBot, err := manager.DefaultBot(); err == nil &&
				defaultBot.ApplicationID == bot.ApplicationID {
				fmt.Fprintln(out, "This bot is now the default bot.")
			}

			return nil
		}
	}
}
