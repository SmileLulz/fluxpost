package cli

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestParseMessageCommands(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		command       Command
		templateParts []string
		botName       string
		force         bool
	}{
		{
			name:          "root template",
			args:          []string{"send", "announcement"},
			command:       CommandSend,
			templateParts: []string{"announcement"},
		},
		{
			name:          "nested template",
			args:          []string{"send", "game", "minecraft", "update"},
			command:       CommandSend,
			templateParts: []string{"game", "minecraft", "update"},
		},
		{
			name:          "bot option before template",
			args:          []string{"send", "--bot", "My Bot", "game", "update"},
			command:       CommandSend,
			templateParts: []string{"game", "update"},
			botName:       "My Bot",
		},
		{
			name:          "bot option after template",
			args:          []string{"send", "game", "update", "--bot", "My Bot"},
			command:       CommandSend,
			templateParts: []string{"game", "update"},
			botName:       "My Bot",
		},
		{
			name:          "bot option equals syntax",
			args:          []string{"send", "--bot=My Bot", "game", "update"},
			command:       CommandSend,
			templateParts: []string{"game", "update"},
			botName:       "My Bot",
		},
		{
			name:          "force before template",
			args:          []string{"send", "--force", "announcement"},
			command:       CommandSend,
			templateParts: []string{"announcement"},
			force:         true,
		},
		{
			name:          "force after template",
			args:          []string{"send", "announcement", "--force"},
			command:       CommandSend,
			templateParts: []string{"announcement"},
			force:         true,
		},
		{
			name:          "force with selected bot",
			args:          []string{"send", "--force", "--bot", "My Bot", "game", "update"},
			command:       CommandSend,
			templateParts: []string{"game", "update"},
			botName:       "My Bot",
			force:         true,
		},
		{
			name:          "edit command",
			args:          []string{"edit", "server", "update", "--bot", "Bot 2"},
			command:       CommandEdit,
			templateParts: []string{"server", "update"},
			botName:       "Bot 2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args)
			if err != nil {
				t.Fatalf("Parse() error: %v", err)
			}

			if got.Command != tt.command {
				t.Fatalf("command = %q, want %q", got.Command, tt.command)
			}

			if !reflect.DeepEqual(got.Message.TemplateParts, tt.templateParts) {
				t.Fatalf(
					"template parts = %#v, want %#v",
					got.Message.TemplateParts,
					tt.templateParts,
				)
			}

			if got.Message.BotName != tt.botName {
				t.Fatalf(
					"bot name = %q, want %q",
					got.Message.BotName,
					tt.botName,
				)
			}

			if got.Message.Force != tt.force {
				t.Errorf(
					"force = %v, want %v",
					got.Message.Force,
					tt.force,
				)
			}
		})
	}
}

func TestParseRejectsInvalidMessageArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "missing template",
			args: []string{"send"},
		},
		{
			name: "option between template segments",
			args: []string{"send", "game", "--bot", "My Bot", "update"},
		},
		{
			name: "unknown option",
			args: []string{"send", "game", "--unknown"},
		},
		{
			name: "missing bot name",
			args: []string{"send", "game", "--bot"},
		},
		{
			name: "empty bot name",
			args: []string{"send", "game", "--bot="},
		},
		{
			name: "duplicate bot option",
			args: []string{"send", "--bot", "Bot 1", "game", "--bot", "Bot 2"},
		},
		{
			name: "force not allowed for edit",
			args: []string{"edit", "--force", "announcement"},
		},
		{
			name: "duplicate force option",
			args: []string{"send", "--force", "announcement", "--force"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse(tt.args); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

func TestParseCommands(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		command Command
	}{
		{
			name:    "bot",
			args:    []string{"bot"},
			command: CommandBot,
		},
		{
			name:    "gen",
			args:    []string{"gen"},
			command: CommandGenerate,
		},
		{
			name:    "generate",
			args:    []string{"generate"},
			command: CommandGenerate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args)
			if err != nil {
				t.Fatalf("Parse() error: %v", err)
			}

			if got.Command != tt.command {
				t.Fatalf("command = %q, want %q", got.Command, tt.command)
			}
		})
	}
}

func TestParseHelpAndVersion(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		showHelp    bool
		showVersion bool
	}{
		{"empty arguments", nil, true, false},
		{"short help", []string{"-h"}, true, false},
		{"long help", []string{"--help"}, true, false},
		{"short version", []string{"-v"}, false, true},
		{"long version", []string{"--version"}, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args)
			if err != nil {
				t.Fatalf("Parse() error: %v", err)
			}

			if got.ShowHelp != tt.showHelp {
				t.Fatalf("ShowHelp = %v, want %v", got.ShowHelp, tt.showHelp)
			}

			if got.ShowVersion != tt.showVersion {
				t.Fatalf(
					"ShowVersion = %v, want %v",
					got.ShowVersion,
					tt.showVersion,
				)
			}
		})
	}
}

func TestParseRejectsHelpCommand(t *testing.T) {
	if _, err := Parse([]string{"help"}); err == nil {
		t.Fatal("expected 'help' to be rejected as an unknown command")
	}
}

func TestExecuteHelp(t *testing.T) {
	var out bytes.Buffer

	err := Execute([]string{"--help"}, &out, BuildInfo{})
	if err != nil {
		t.Fatalf("Execute() error: %v", err)
	}

	if !strings.Contains(out.String(), "fluxpost <command>") {
		t.Fatalf("unexpected help output: %q", out.String())
	}
}

func TestExecuteVersion(t *testing.T) {
	var out bytes.Buffer

	info := BuildInfo{
		Version:   "1.2.3",
		Commit:    "abcdef123456",
		BuildDate: "2026-12-19T00:00:00Z",
	}

	err := Execute([]string{"--version"}, &out, info)
	if err != nil {
		t.Fatalf("Execute() error: %v", err)
	}

	if !strings.Contains(out.String(), "fluxpost 1.2.3") {
		t.Fatalf("unexpected version output: %q", out.String())
	}
}
