package cli

import (
	"fmt"
	"strings"
)

func Parse(args []string) (Invocation, error) {
	if len(args) == 0 {
		return Invocation{ShowHelp: true}, nil
	}

	switch args[0] {
	case "-h", "--help":
		if len(args) != 1 {
			return Invocation{}, fmt.Errorf(
				"global help cannot be combined with other arguments",
			)
		}
		return Invocation{ShowHelp: true}, nil

	case "-v", "--version":
		if len(args) != 1 {
			return Invocation{}, fmt.Errorf(
				"version cannot be combined with other arguments",
			)
		}
		return Invocation{ShowVersion: true}, nil

	case "bot":
		return parseSimpleCommand(CommandBot, args[1:])

	case "gen", "generate":
		return parseSimpleCommand(CommandGenerate, args[1:])

	case "send":
		return parseMessageCommand(CommandSend, args[1:])

	case "edit":
		return parseMessageCommand(CommandEdit, args[1:])

	default:
		return Invocation{}, fmt.Errorf(
			"unknown command %q (run 'fluxpost --help' for usage)",
			args[0],
		)
	}
}

func parseSimpleCommand(command Command, args []string) (Invocation, error) {
	if len(args) == 0 {
		return Invocation{Command: command}, nil
	}

	if len(args) == 1 && isHelpFlag(args[0]) {
		return Invocation{
			Command:  command,
			ShowHelp: true,
		}, nil
	}

	return Invocation{}, fmt.Errorf(
		"%s: unexpected argument %q",
		command,
		args[0],
	)
}

func parseMessageCommand(command Command, args []string) (Invocation, error) {
	if len(args) == 1 && isHelpFlag(args[0]) {
		return Invocation{
			Command:  command,
			ShowHelp: true,
		}, nil
	}

	message, err := parseMessageArgs(command, args)
	if err != nil {
		return Invocation{}, err
	}

	return Invocation{
		Command: command,
		Message: message,
	}, nil
}

func isHelpFlag(arg string) bool {
	return arg == "-h" || arg == "--help"
}

type argumentRegion int

const (
	regionLeading argumentRegion = iota
	regionPositionals
	regionTrailing
)

func parseMessageArgs(command Command, args []string) (MessageArgs, error) {
	var result MessageArgs

	region := regionLeading
	botSelected := false

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if strings.HasPrefix(arg, "-") {
			if region == regionPositionals {
				region = regionTrailing
			}

			if arg == "--force" {
				if command != CommandSend {
					return MessageArgs{}, fmt.Errorf(
						"%s: --force is only available with send",
						command,
					)
				}

				if result.Force {
					return MessageArgs{}, fmt.Errorf(
						"%s: --force can only be specified once",
						command,
					)
				}

				result.Force = true
				continue
			}

			var botName string
			var consumed int
			var err error

			switch {
			case arg == "--bot":
				if i+1 >= len(args) ||
					strings.HasPrefix(args[i+1], "-") {
					return MessageArgs{}, fmt.Errorf(
						"%s: --bot requires a bot name",
						command,
					)
				}

				botName = args[i+1]
				consumed = 1

			case strings.HasPrefix(arg, "--bot="):
				botName = strings.TrimPrefix(arg, "--bot=")

			default:
				err = fmt.Errorf(
					"%s: unknown option %q",
					command,
					arg,
				)
			}

			if err != nil {
				return MessageArgs{}, err
			}

			if botSelected {
				return MessageArgs{}, fmt.Errorf(
					"%s: --bot can only be specified once",
					command,
				)
			}

			if strings.TrimSpace(botName) == "" {
				return MessageArgs{}, fmt.Errorf(
					"%s: bot name cannot be empty",
					command,
				)
			}

			result.BotName = botName
			botSelected = true

			i += consumed
			continue
		}

		if region == regionTrailing {
			return MessageArgs{}, fmt.Errorf(
				"%s: options must appear before the template path "+
					"or after all template path segments; "+
					"found positional argument %q after an option",
				command,
				arg,
			)
		}

		region = regionPositionals
		result.TemplateParts = append(result.TemplateParts, arg)
	}

	if len(result.TemplateParts) == 0 {
		return MessageArgs{}, fmt.Errorf(
			"%s: a template path is required",
			command,
		)
	}

	return result, nil
}
