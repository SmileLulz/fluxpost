package cli

import (
	"fmt"
	"io"

	"github.com/SmileLulz/fluxpost/internal/appdirs"
	"github.com/SmileLulz/fluxpost/internal/config"
	"github.com/SmileLulz/fluxpost/internal/templates"
)

func runGenerate(out io.Writer) error {
	paths, err := appdirs.Resolve()
	if err != nil {
		return err
	}

	cfg, err := config.LoadOrCreate(paths)
	if err != nil {
		return err
	}

	files, err := templates.GenerateDefaults(cfg.TemplatesDirectory)
	if err != nil {
		return err
	}

	fmt.Fprintln(out, "Fluxpost templates")
	fmt.Fprintf(out, "Directory: %s\n\n", cfg.TemplatesDirectory)

	for _, file := range files {
		if file.Created {
			fmt.Fprintf(out, "Created: %s\n", file.Name)
		} else {
			fmt.Fprintf(out, "Skipped: %s (already exists)\n", file.Name)
		}
	}

	fmt.Fprintln(out)
	fmt.Fprintln(out, "Edit the generated TOML files before sending messages.")

	return nil
}
