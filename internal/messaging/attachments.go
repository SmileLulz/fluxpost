package messaging

import (
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/SmileLulz/fluxpost/internal/fluxer"
	"github.com/SmileLulz/fluxpost/internal/templates"
)

func prepareAttachments(
	templatePath string,
	attachments *[]templates.Attachment,
) (*[]fluxer.DirectAttachment, []fluxer.FilePart, error) {
	if attachments == nil {
		return nil, nil, nil
	}

	metadata := make([]fluxer.DirectAttachment, 0, len(*attachments))
	files := make([]fluxer.FilePart, 0, len(*attachments))

	for index, attachment := range *attachments {
		filePath, err := resolveAttachmentPath(templatePath, attachment.File)
		if err != nil {
			return nil, nil, fmt.Errorf(
				"attachment %d: %w",
				index+1,
				err,
			)
		}

		info, err := os.Stat(filePath)
		if err != nil {
			return nil, nil, fmt.Errorf(
				"attachment %q: %w",
				attachment.File,
				err,
			)
		}

		if !info.Mode().IsRegular() {
			return nil, nil, fmt.Errorf(
				"attachment %q is not a regular file",
				attachment.File,
			)
		}

		if info.Size() > templates.MaxAttachmentSize {
			return nil, nil, fmt.Errorf(
				"attachment %q exceeds the local upload limit of %d MiB",
				attachment.File,
				templates.MaxAttachmentSize/(1024*1024),
			)
		}

		filename := attachment.OutputFilename()

		contentType := mime.TypeByExtension(
			strings.ToLower(filepath.Ext(filename)),
		)

		if contentType == "" {
			contentType = "application/octet-stream"
		}

		flags := 0
		if attachment.Spoiler {
			flags |= templates.AttachmentFlagSpoiler
		}

		metadata = append(metadata, fluxer.DirectAttachment{
			ID:          index,
			Filename:    filename,
			ContentType: contentType,
			Title:       attachment.Title,
			Description: attachment.Description,
			Flags:       flags,
		})

		files = append(files, fluxer.FilePart{
			Index:       index,
			Path:        filePath,
			Filename:    filename,
			ContentType: contentType,
		})
	}

	return &metadata, files, nil
}

func resolveAttachmentPath(templatePath, file string) (string, error) {
	file = strings.TrimSpace(file)

	if file == "" {
		return "", fmt.Errorf("file path is empty")
	}

	if file == "~" || strings.HasPrefix(file, "~/") ||
		strings.HasPrefix(file, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}

		if file == "~" {
			file = home
		} else {
			relative := strings.TrimLeft(file[2:], `/\`)
			file = filepath.Join(home, filepath.FromSlash(
				strings.ReplaceAll(relative, `\`, "/"),
			))
		}
	} else if !filepath.IsAbs(file) {
		file = filepath.Join(
			filepath.Dir(templatePath),
			filepath.FromSlash(strings.ReplaceAll(file, `\`, "/")),
		)
	}

	absolute, err := filepath.Abs(file)
	if err != nil {
		return "", fmt.Errorf("resolve file path: %w", err)
	}

	return filepath.Clean(absolute), nil
}
