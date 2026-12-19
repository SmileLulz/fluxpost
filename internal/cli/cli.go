package cli

import (
	"fmt"
	"io"
)

type BuildInfo struct {
	Version   string
	Commit    string
	BuildDate string
}

type Command string

const (
	CommandBot      Command = "bot"
	CommandGenerate Command = "generate"
	CommandSend     Command = "send"
	CommandEdit     Command = "edit"
)

type MessageArgs struct {
	TemplateParts []string
	BotName       string
	Force         bool
}

type Invocation struct {
	Command     Command
	ShowHelp    bool
	ShowVersion bool
	Message     MessageArgs
}

func Execute(args []string, out io.Writer, info BuildInfo) error {
	inv, err := Parse(args)
	if err != nil {
		return err
	}

	if inv.ShowHelp {
		if inv.Command == "" {
			printRootHelp(out)
		} else {
			printCommandHelp(out, inv.Command)
		}
		return nil
	}

	if inv.ShowVersion {
		_, err := fmt.Fprintf(
			out,
			"fluxpost %s (commit %s, built %s)\n",
			info.Version,
			info.Commit,
			info.BuildDate,
		)
		return err
	}

	switch inv.Command {
	case CommandBot:
		return runBot(out)

	case CommandGenerate:
		return runGenerate(out)

	case CommandSend:
		return runSend(inv.Message, out)

	case CommandEdit:
		return runEdit(inv.Message, out)

	default:
		return fmt.Errorf("internal error: unsupported command %q", inv.Command)
	}
}

func printRootHelp(out io.Writer) {
	fmt.Fprintln(out, "Fluxpost")
	fmt.Fprintln(out, "A lightweight CLI for publishing Fluxer messages.")
	fmt.Fprintln(out)

	fmt.Fprintln(out, "Usage:")
	fmt.Fprintln(out, "  fluxpost <command> [arguments]")
	fmt.Fprintln(out)

	fmt.Fprintln(out, "Commands:")
	fmt.Fprintln(out, "  bot                 Manage bot accounts")
	fmt.Fprintln(out, "  gen, generate       Generate message templates")
	fmt.Fprintln(out, "  send                Send a message from a template")
	fmt.Fprintln(out, "  edit                Edit an existing message")
	fmt.Fprintln(out)

	fmt.Fprintln(out, "Options:")
	fmt.Fprintln(out, "  -h, --help          Show help")
	fmt.Fprintln(out, "  -v, --version       Show version information")
}

func printCommandHelp(out io.Writer, command Command) {
	switch command {
	case CommandBot:
		fmt.Fprintln(out, "Usage: fluxpost bot")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Manage configured bot accounts.")

	case CommandGenerate:
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  fluxpost gen")
		fmt.Fprintln(out, "  fluxpost generate")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Generate default TOML message templates.")
		fmt.Fprintln(out, "Creates small.toml and complete.toml.")
		fmt.Fprintln(out, "Existing files are never overwritten.")

	case CommandSend:
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  fluxpost send [--bot <name>] [--force] <template-path>...")
		fmt.Fprintln(out, "  fluxpost send <template-path>... [--bot <name>] [--force]")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Send a message using a TOML template.")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Options:")
		fmt.Fprintln(out, "  --bot <name>        Select a specific bot")
		fmt.Fprintln(out, "  --force             Skip duplicate-send confirmation")
		fmt.Fprintln(out, "  -h, --help          Show this help")

	case CommandEdit:
		printMessageCommandHelp(out, "edit", "Edit an existing message")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Requires a message_id stored in the TOML template.")
		fmt.Fprintln(out, "Only properties explicitly present in the template are updated.")
	}
}

func printMessageCommandHelp(out io.Writer, command, description string) {
	fmt.Fprintf(out, "Usage:\n")
	fmt.Fprintf(out, "  fluxpost %s [--bot <name>] <template-path>...\n", command)
	fmt.Fprintf(out, "  fluxpost %s <template-path>... [--bot <name>]\n", command)
	fmt.Fprintln(out)
	fmt.Fprintln(out, description+".")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Options:")
	fmt.Fprintln(out, "  --bot <name>        Select a specific bot")
	fmt.Fprintln(out, "  -h, --help          Show this help")
}
