package cli

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/SmileLulz/fluxpost/internal/appdirs"
	"github.com/SmileLulz/fluxpost/internal/bots"
	"github.com/SmileLulz/fluxpost/internal/config"
	"github.com/SmileLulz/fluxpost/internal/fluxer"
	"github.com/SmileLulz/fluxpost/internal/messaging"
	"github.com/SmileLulz/fluxpost/internal/securestore"
)

func runEdit(args MessageArgs, out io.Writer) error {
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

	editor := messaging.Editor{
		TemplatesDirectory: cfg.TemplatesDirectory,
		Bots:               manager,
		API:                api,
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		110*time.Second,
	)
	defer cancel()

	fmt.Fprintln(out, "Fluxpost - Editing message")

	result, err := editor.Edit(
		ctx,
		args.TemplateParts,
		args.BotName,
	)
	if err != nil {
		return err
	}

	fmt.Fprintln(out)
	fmt.Fprintf(out, "Bot:         %s\n", result.Bot.Name)
	fmt.Fprintf(out, "Channel ID:  %s\n", result.Message.ChannelID)
	fmt.Fprintf(out, "Message ID:  %s\n", result.Message.ID)
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Message edited successfully.")
	fmt.Fprintf(out, "Template: %s\n", result.TemplatePath)

	return nil
}
