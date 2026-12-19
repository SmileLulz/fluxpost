package templates

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestDecodeNormalMessage(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
message_id = ""
content = "Hello from Fluxpost!"
`)

	tmpl, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.ChannelID != "123456789012345678" {
		t.Errorf("ChannelID = %q", tmpl.ChannelID)
	}

	if tmpl.MessageID != "" {
		t.Errorf("MessageID = %q", tmpl.MessageID)
	}

	if tmpl.Content == nil || *tmpl.Content != "Hello from Fluxpost!" {
		t.Error("incorrect message content")
	}
}

func TestDecodeRichEmbed(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
content = "Announcement"

[[embeds]]
title = "Server Update"
description = "New update available."
url = "https://example.com"
color = 5793266
timestamp = "2026-12-19T10:00:00Z"

[embeds.author]
name = "Fluxpost"
url = "https://example.com"
icon_url = "https://example.com/icon.png"

[embeds.thumbnail]
url = "https://example.com/thumbnail.png"

[embeds.image]
url = "https://example.com/image.png"

[embeds.footer]
text = "Server announcements"

[[embeds.fields]]
name = "Version"
value = "2.0"
inline = true

[[embeds.fields]]
name = "Platform"
value = "All platforms"
inline = true
`)

	tmpl, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.Embeds == nil || len(*tmpl.Embeds) != 1 {
		t.Fatal("expected exactly one embed")
	}

	embed := (*tmpl.Embeds)[0]

	if embed.Title != "Server Update" {
		t.Errorf("Title = %q", embed.Title)
	}

	if embed.Author == nil || embed.Author.Name != "Fluxpost" {
		t.Error("author was not decoded correctly")
	}

	if embed.Thumbnail == nil {
		t.Error("thumbnail missing")
	}

	if embed.Image == nil {
		t.Error("image missing")
	}

	if embed.Footer == nil {
		t.Error("footer missing")
	}

	if len(embed.Fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(embed.Fields))
	}
}

func TestDecodeMultipleEmbeds(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[embeds]]
title = "First"
description = "First embed"

[[embeds]]
title = "Second"
description = "Second embed"
`)

	tmpl, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.Embeds == nil || len(*tmpl.Embeds) != 2 {
		t.Fatal("expected two embeds")
	}
}

func TestDecodeNormalizesEmptyOptionalSections(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
content = "Hello"

[[embeds]]
title = ""
description = ""

[embeds.author]
name = ""

[embeds.thumbnail]
url = ""

[embeds.image]
url = ""

[embeds.footer]
text = ""

[[embeds.fields]]
name = ""
value = ""
`)

	tmpl, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.Embeds != nil {
		t.Fatal("empty placeholder embeds should be omitted")
	}
}

func TestDecodeAllowsEmptyEmbedsToClearExistingEmbeds(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
message_id = "987654321098765432"
content = "Updated content"
embeds = []
`)

	tmpl, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.Embeds == nil {
		t.Fatal("explicit empty embeds array should not become nil")
	}

	if len(*tmpl.Embeds) != 0 {
		t.Fatal("expected an empty embed array")
	}
}

func TestDecodeRejectsUnknownFields(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
content = "Hello"
unknown_setting = true
`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected unknown TOML property to be rejected")
	}
}

func TestDecodeRequiresChannelID(t *testing.T) {
	data := []byte(`
content = "Hello"
`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected missing channel_id to be rejected")
	}
}

func TestDecodeRequiresContentOrEmbed(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
content = ""
`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected empty message to be rejected")
	}
}

func TestDecodeRejectsInvalidMessageID(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
message_id = "not-a-snowflake"
content = "Hello"
`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected invalid message_id to be rejected")
	}
}

func TestDecodePreservesBlackEmbedColor(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[embeds]]
title = "Black embed"
color = 0
`)

	tmpl, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.Embeds == nil || len(*tmpl.Embeds) != 1 {
		t.Fatal("expected one embed")
	}

	color := (*tmpl.Embeds)[0].Color

	if color == nil {
		t.Fatal("explicit black color was discarded")
	}

	if *color != 0 {
		t.Fatalf("color = %d, want 0", *color)
	}
}

func TestDecodeRejectsTooManyEmbeds(t *testing.T) {
	var data strings.Builder

	data.WriteString(`
channel_id = "123456789012345678"
content = "Hello"
`)

	for i := range MaxEmbeds + 1 {
		fmt.Fprintf(&data, "\n[[embeds]]\ntitle = \"Embed %d\"\n", i)
	}

	if _, err := Decode([]byte(data.String())); err == nil {
		t.Fatal("expected too many embeds to be rejected")
	}
}

func TestDecodeRejectsTooManyFields(t *testing.T) {
	var data strings.Builder

	data.WriteString(`
channel_id = "123456789012345678"
`)

	data.WriteString(`
[[embeds]]
title = "Announcement"
`)

	for i := range MaxEmbedFields + 1 {
		fmt.Fprintf(&data, "\n[[embeds.fields]]\nname = \"Field %d\"\nvalue = \"Value %d\"\n", i, i)
	}

	if _, err := Decode([]byte(data.String())); err == nil {
		t.Fatal("expected too many fields to be rejected")
	}
}

func TestDecodeRejectsInvalidEmbedURL(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[embeds]]
title = "Announcement"
url = "javascript:alert(1)"
`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected invalid URL to be rejected")
	}
}

func TestDecodeRejectsInvalidTimestamp(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[embeds]]
title = "Announcement"
timestamp = "not-a-date"
`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected invalid timestamp to be rejected")
	}
}

func TestDecodeRejectsInvalidColor(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[embeds]]
title = "Announcement"
color = 16777216
`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected invalid color to be rejected")
	}
}

func TestDecodeForEditAllowsEmptyContent(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
message_id = "987654321098765432"
content = ""
`)

	tmpl, err := DecodeForEdit(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.Content == nil || *tmpl.Content != "" {
		t.Fatal("expected explicitly empty content")
	}
}

func TestDecodeForEditAllowsClearingEmbeds(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
message_id = "987654321098765432"
embeds = []
`)

	tmpl, err := DecodeForEdit(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.Embeds == nil {
		t.Fatal("explicit empty embeds must be preserved")
	}

	if len(*tmpl.Embeds) != 0 {
		t.Fatal("expected zero embeds")
	}
}

func TestDecodeForEditRequiresMessageID(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
content = "Updated content"
`)

	if _, err := DecodeForEdit(data); err == nil {
		t.Fatal("expected missing message_id to be rejected")
	}
}

func TestDecodeForEditRequiresEditableProperties(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
message_id = "987654321098765432"
`)

	if _, err := DecodeForEdit(data); err == nil {
		t.Fatal("expected missing editable properties to be rejected")
	}
}

func TestDecodeForEditAllowsEmbedOnlyUpdates(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
message_id = "987654321098765432"

[[embeds]]
title = "Updated title"
description = "Updated description"
`)

	tmpl, err := DecodeForEdit(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.Content != nil {
		t.Fatal("omitted content should remain nil")
	}

	if tmpl.Embeds == nil || len(*tmpl.Embeds) != 1 {
		t.Fatal("expected one updated embed")
	}
}

func TestDecodeRejectsInvalidAllowedMentions(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "unsupported parse",
			body: `
[allowed_mentions]
parse = ["unknown"]
`,
		},
		{
			name: "parse combined with users",
			body: `
[allowed_mentions]
parse = ["users"]
users = ["123456789012345678"]
`,
		},
		{
			name: "invalid user id",
			body: `
[allowed_mentions]
users = ["not-a-snowflake"]
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := []byte(`
channel_id = "123456789012345678"
content = "Hello"
` + tt.body)

			if _, err := Decode(data); err == nil {
				t.Fatal("expected invalid allowed_mentions to be rejected")
			}
		})
	}
}

func TestEncodeJSONDoesNotExposeTemplateMetadata(t *testing.T) {
	content := "Hello"

	tmpl := MessageTemplate{
		ChannelID: "123456789012345678",
		MessageID: "987654321098765432",
		Content:   &content,
	}

	data, err := json.Marshal(tmpl)
	if err != nil {
		t.Fatal(err)
	}

	output := string(data)

	if strings.Contains(output, "channel_id") {
		t.Fatal("channel_id must not be included in the API request")
	}

	if strings.Contains(output, "message_id") {
		t.Fatal("message_id must not be included in the API request")
	}

	if !strings.Contains(output, `"content":"Hello"`) {
		t.Fatalf("content missing from API request: %s", output)
	}
}
