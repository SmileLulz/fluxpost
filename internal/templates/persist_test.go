package templates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestUpdateMessageIDPreservesTemplate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "announcement.toml")

	original := `# Main announcement

channel_id = "123456789012345678"

# Automatically populated
message_id = "" # Keep this comment

content = "Hello!"

[allowed_mentions]
parse = []
`

	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}

	err := UpdateMessageID(path, "987654321098765432")
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	updated := string(data)

	if !strings.Contains(
		updated,
		`message_id = "987654321098765432" # Keep this comment`,
	) {
		t.Fatal("message_id was not updated correctly")
	}

	if !strings.Contains(updated, "# Main announcement") {
		t.Fatal("leading comment was lost")
	}

	if !strings.Contains(updated, "# Automatically populated") {
		t.Fatal("message_id comment was lost")
	}

	if !strings.Contains(updated, `content = "Hello!"`) {
		t.Fatal("message content was changed")
	}

	if !strings.Contains(updated, "[allowed_mentions]") {
		t.Fatal("allowed_mentions section was lost")
	}
}

func TestUpdateMessageIDPreservesCRLF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "windows-style.toml")

	original := []byte(
		"channel_id = \"123456789012345678\"\r\n" +
			"message_id = \"\"\r\n" +
			"content = \"Hello\"\r\n",
	)

	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}

	if err := UpdateMessageID(path, "987654321098765432"); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(strings.ReplaceAll(string(data), "\r\n", ""), "\n") {
		t.Fatal("CRLF line endings were not preserved")
	}

	if !strings.Contains(
		string(data),
		`message_id = "987654321098765432"`,
	) {
		t.Fatal("message ID was not updated")
	}
}

func TestUpdateMessageIDPreservesUnrelatedFormatting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "formatted.toml")

	original := `# Title
channel_id   =   "123456789012345678"
message_id    =    ""
content = "Hello!"

# Extra spacing and comments

[allowed_mentions]
parse = []
`

	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}

	if err := UpdateMessageID(path, "987654321098765432"); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	updated := string(data)

	if !strings.Contains(updated, "channel_id   =   ") {
		t.Fatal("channel_id formatting changed")
	}

	if !strings.Contains(updated, "message_id    =    ") {
		t.Fatal("message_id assignment spacing changed")
	}

	if !strings.Contains(updated, "# Extra spacing and comments") {
		t.Fatal("unrelated comment was lost")
	}
}

func TestUpdateMessageIDRejectsInvalidID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "announcement.toml")

	if err := os.WriteFile(
		path,
		[]byte(`channel_id = "123456789012345678"
message_id = ""
content = "Hello"
`),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	if err := UpdateMessageID(path, "not-a-snowflake"); err == nil {
		t.Fatal("expected invalid message ID to be rejected")
	}
}

func TestUpdateMessageIDRejectsMissingProperty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "announcement.toml")

	if err := os.WriteFile(
		path,
		[]byte(`channel_id = "123456789012345678"
content = "Hello"
`),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	if err := UpdateMessageID(path, "987654321098765432"); err == nil {
		t.Fatal("expected missing message_id to be rejected")
	}
}

func TestUpdateMessageIDKeepsValidTOML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "announcement.toml")

	original := `# Announcement

channel_id = "123456789012345678"
message_id = ""
content = "Hello!"

[[embeds]]
title = "Update"

[allowed_mentions]
parse = []
`

	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}

	if err := UpdateMessageID(path, "987654321098765432"); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var parsed map[string]any
	if err := toml.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("updated TOML is invalid: %v", err)
	}
}
