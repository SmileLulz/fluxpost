package templates

import (
	"fmt"
	"testing"
)

func TestDecodeAttachments(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[attachments]]
file = "images/banner.png"
filename = "banner.png"
title = "Server Banner"
description = "Official banner"
spoiler = true
`)

	tmpl, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.Attachments == nil || len(*tmpl.Attachments) != 1 {
		t.Fatal("expected one attachment")
	}

	attachment := (*tmpl.Attachments)[0]

	if attachment.File != "images/banner.png" {
		t.Errorf("File = %q", attachment.File)
	}

	if attachment.OutputFilename() != "banner.png" {
		t.Errorf("OutputFilename = %q", attachment.OutputFilename())
	}

	if attachment.Title != "Server Banner" {
		t.Errorf("Title = %q", attachment.Title)
	}

	if !attachment.Spoiler {
		t.Error("expected spoiler to be enabled")
	}
}

func TestDecodeAttachmentWithDefaultFilename(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[attachments]]
file = "images/server-logo.png"
`)

	tmpl, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	if got := (*tmpl.Attachments)[0].OutputFilename(); got != "server-logo.png" {
		t.Errorf("filename = %q", got)
	}
}

func TestDecodeAttachmentEmbedReference(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[attachments]]
file = "images/banner.png"

[[embeds]]
title = "Server Update"

[embeds.image]
url = "attachment://banner.png"
description = "Server banner"
`)

	tmpl, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.Attachments == nil || len(*tmpl.Attachments) != 1 {
		t.Fatal("expected one attachment")
	}

	if tmpl.Embeds == nil || len(*tmpl.Embeds) != 1 {
		t.Fatal("expected one embed")
	}
}

func TestDecodeAttachmentThumbnailReference(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[attachments]]
file = "images/logo.png"
filename = "logo.png"

[[embeds]]
title = "Announcement"

[embeds.thumbnail]
url = "attachment://logo.png"
`)

	if _, err := Decode(data); err != nil {
		t.Fatal(err)
	}
}

func TestDecodeRejectsUnmatchedAttachmentReference(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
content = "Hello"

[[attachments]]
file = "images/banner.png"

[[embeds]]
title = "Announcement"

[embeds.image]
url = "attachment://missing.png"
`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected unmatched attachment reference to be rejected")
	}
}

func TestDecodeRejectsDuplicateAttachmentFilenames(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[attachments]]
file = "images/first.png"
filename = "banner.png"

[[attachments]]
file = "images/second.png"
filename = "banner.png"
`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected duplicate attachment filenames to be rejected")
	}
}

func TestDecodeRejectsTooManyAttachments(t *testing.T) {
	data := "channel_id = \"123456789012345678\"\n"

	for i := 0; i <= MaxAttachments; i++ {
		data += fmt.Sprintf(`
[[attachments]]
file = "image-%d.png"
`, i)
	}

	if _, err := Decode([]byte(data)); err == nil {
		t.Fatal("expected too many attachments to be rejected")
	}
}

func TestAttachmentOutputFilename(t *testing.T) {
	tests := []struct {
		name       string
		attachment Attachment
		expected   string
	}{
		{
			name: "relative path",
			attachment: Attachment{
				File: "images/banner.png",
			},
			expected: "banner.png",
		},
		{
			name: "custom filename",
			attachment: Attachment{
				File:     "images/banner.png",
				Filename: "custom.png",
			},
			expected: "custom.png",
		},
		{
			name: "windows path",
			attachment: Attachment{
				File: `images\banner.png`,
			},
			expected: "banner.png",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.attachment.OutputFilename(); got != tt.expected {
				t.Errorf("got %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestDecodeAllowsExplicitlyEmptyAttachmentsForEdit(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"
message_id = "987654321098765432"
attachments = []
`)

	tmpl, err := DecodeForEdit(data)
	if err != nil {
		t.Fatal(err)
	}

	if tmpl.Attachments == nil {
		t.Fatal("explicit empty attachment list should be preserved")
	}

	if len(*tmpl.Attachments) != 0 {
		t.Fatal("expected empty attachment list")
	}
}

func TestDecodeRejectsMissingAttachmentPath(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[attachments]]
title = "Missing file"
`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected missing attachment path to be rejected")
	}
}

func TestDecodeRejectsUnsafeFilename(t *testing.T) {
	data := []byte(`
channel_id = "123456789012345678"

[[attachments]]
file = "banner.png"
filename = "../other.png"
`)

	if _, err := Decode(data); err == nil {
		t.Fatal("expected unsafe filename to be rejected")
	}
}
