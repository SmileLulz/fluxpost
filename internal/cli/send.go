package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SmileLulz/fluxpost/internal/appdirs"
	"github.com/SmileLulz/fluxpost/internal/bots"
	"github.com/SmileLulz/fluxpost/internal/config"
	"github.com/SmileLulz/fluxpost/internal/fluxer"
	"github.com/SmileLulz/fluxpost/internal/messaging"
	"github.com/SmileLulz/fluxpost/internal/prompt"
	"github.com/SmileLulz/fluxpost/internal/securestore"
)

func runSend(args MessageArgs, out io.Writer) error {
	paths, err := appdirs.Resolve()
	if err != nil {
		return err
	}

	cfg, err := config.LoadOrCreate(paths)
	if err != nil {
		return err
	}

	api := fluxer.NewClient()

	manager := bots.NewManager(
		bots.NewRegistryStore(
			filepath.Join(paths.DataDir, "bots.toml"),
		),
		securestore.NewKeyring(),
		api,
	)

	sender := messaging.Sender{
		TemplatesDirectory: cfg.TemplatesDirectory,
		Bots:               manager,
		API:                api,
	}

	// Create a fresh timeout for every actual send attempt.
	send := func(force bool) (messaging.Result, error) {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			110*time.Second,
		)
		defer cancel()

		return sender.SendWithOptions(
			ctx,
			args.TemplateParts,
			args.BotName,
			force,
		)
	}

	fmt.Fprintln(out, "Fluxpost - Sending message")

	result, err := send(args.Force)

	var existingErr *messaging.ExistingMessageError

	if errors.As(err, &existingErr) {
		fmt.Fprintln(out)
		fmt.Fprintln(
			out,
			"Warning: this template already references an existing message.",
		)
		fmt.Fprintf(
			out,
			"Existing message ID: %s\n",
			existingErr.MessageID,
		)
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Sending will create a NEW message.")
		fmt.Fprintln(
			out,
			"The previous Fluxer message will remain untouched.",
		)
		fmt.Fprintln(out)

		confirmation, promptErr := prompt.ReadLine(
			"Continue and replace the stored message ID? [y/N] (Ctrl+Q to cancel): ",
			false,
			"",
			os.Stdin,
			out,
		)

		if errors.Is(promptErr, prompt.ErrBack) {
			fmt.Fprintln(out, "Cancelled. No message was sent.")
			return nil
		}

		if promptErr != nil {
			return fmt.Errorf(
				"%w (use --force to bypass confirmation)",
				promptErr,
			)
		}

		switch strings.ToLower(strings.TrimSpace(confirmation)) {
		case "y", "yes":
			result, err = send(true)

		default:
			fmt.Fprintln(out, "Cancelled. No message was sent.")
			return nil
		}
	}

	// A result with an ID means Fluxer accepted the message.
	// Always display that ID, even if local persistence failed.
	if result.Message.ID != "" {
		fmt.Fprintln(out)
		fmt.Fprintf(out, "Bot:         %s\n", result.Bot.Name)
		fmt.Fprintf(out, "Channel ID:  %s\n", result.Message.ChannelID)
		fmt.Fprintf(out, "Message ID:  %s\n", result.Message.ID)

		if result.PreviousMessageID != "" {
			fmt.Fprintln(out)
			fmt.Fprintf(
				out,
				"Note: previous message ID %s has been replaced in the template reference.\n",
				result.PreviousMessageID,
			)
			fmt.Fprintln(
				out,
				"The previously published Fluxer message was not deleted or modified.",
			)
		}
	}

	if err != nil {
		return err
	}

	fmt.Fprintln(out)
	fmt.Fprintln(out, "Message sent successfully.")
	fmt.Fprintf(out, "Template updated: %s\n", result.TemplatePath)

	return nil
}
