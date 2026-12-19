package messaging

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/SmileLulz/fluxpost/internal/templates"
)

func TestPrepareAttachments(t *testing.T) {
	root := t.TempDir()
	templateDir := filepath.Join(root, "game")

	if err := os.MkdirAll(templateDir, 0700); err != nil {
		t.Fatal(err)
	}

	filePath := filepath.Join(templateDir, "banner.png")

	if err := os.WriteFile(filePath, []byte("image-data"), 0600); err != nil {
		t.Fatal(err)
	}

	attachments := []templates.Attachment{
		{
			File:        "banner.png",
			Title:       "Server Banner",
			Description: "Official banner",
			Spoiler:     true,
		},
	}

	metadata, files, err := prepareAttachments(
		filepath.Join(templateDir, "announcement.toml"),
		&attachments,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(*metadata) != 1 {
		t.Fatalf("expected 1 metadata entry, got %d", len(*metadata))
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}

	if (*metadata)[0].ID != 0 {
		t.Errorf("ID = %d, want 0", (*metadata)[0].ID)
	}

	if (*metadata)[0].Filename != "banner.png" {
		t.Errorf("filename = %q", (*metadata)[0].Filename)
	}

	if (*metadata)[0].Flags != templates.AttachmentFlagSpoiler {
		t.Errorf("unexpected attachment flags: %d", (*metadata)[0].Flags)
	}

	if files[0].Path != filePath {
		t.Errorf("file path = %q, want %q", files[0].Path, filePath)
	}
}

func TestPrepareAttachmentsWithFilenameOverride(t *testing.T) {
	directory := t.TempDir()
	filePath := filepath.Join(directory, "original.png")

	if err := os.WriteFile(filePath, []byte("image"), 0600); err != nil {
		t.Fatal(err)
	}

	attachments := []templates.Attachment{
		{
			File:     filePath,
			Filename: "custom-banner.png",
		},
	}

	metadata, files, err := prepareAttachments(
		filepath.Join(directory, "template.toml"),
		&attachments,
	)
	if err != nil {
		t.Fatal(err)
	}

	if (*metadata)[0].Filename != "custom-banner.png" {
		t.Fatal("custom filename was not applied")
	}

	if files[0].Filename != "custom-banner.png" {
		t.Fatal("upload filename does not match metadata")
	}
}

func TestPrepareAttachmentsAbsolutePath(t *testing.T) {
	directory := t.TempDir()
	filePath := filepath.Join(directory, "banner.png")

	if err := os.WriteFile(filePath, []byte("image"), 0600); err != nil {
		t.Fatal(err)
	}

	attachments := []templates.Attachment{
		{File: filePath},
	}

	_, files, err := prepareAttachments(
		filepath.Join(t.TempDir(), "template.toml"),
		&attachments,
	)
	if err != nil {
		t.Fatal(err)
	}

	if files[0].Path != filePath {
		t.Errorf("path = %q, want %q", files[0].Path, filePath)
	}
}

func TestPrepareAttachmentsRejectsMissingFile(t *testing.T) {
	directory := t.TempDir()

	attachments := []templates.Attachment{
		{File: "missing.png"},
	}

	_, _, err := prepareAttachments(
		filepath.Join(directory, "template.toml"),
		&attachments,
	)

	if err == nil {
		t.Fatal("expected missing attachment to be rejected")
	}
}

func TestPrepareAttachmentsRejectsDirectory(t *testing.T) {
	directory := t.TempDir()

	attachments := []templates.Attachment{
		{File: "."},
	}

	_, _, err := prepareAttachments(
		filepath.Join(directory, "template.toml"),
		&attachments,
	)

	if err == nil {
		t.Fatal("expected directory attachment to be rejected")
	}
}

func TestPrepareAttachmentsSupportsEmptyArray(t *testing.T) {
	var attachments []templates.Attachment

	metadata, files, err := prepareAttachments(
		filepath.Join(t.TempDir(), "template.toml"),
		&attachments,
	)
	if err != nil {
		t.Fatal(err)
	}

	if metadata == nil || len(*metadata) != 0 {
		t.Fatal("explicitly empty attachment metadata should be preserved")
	}

	if len(files) != 0 {
		t.Fatal("expected no files")
	}
}

func TestPrepareAttachmentsNil(t *testing.T) {
	metadata, files, err := prepareAttachments(
		filepath.Join(t.TempDir(), "template.toml"),
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if metadata != nil || files != nil {
		t.Fatal("omitted attachments should remain nil")
	}
}
