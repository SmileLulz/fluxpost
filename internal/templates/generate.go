package templates

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type GeneratedFile struct {
	Name    string
	Path    string
	Created bool
}

const smallTemplate = `# Fluxpost - Small message template
# Edit this file before sending.
# Required: channel_id and either content or at least one embed.

channel_id = ""
message_id = ""
content = ""

`

const completeTemplate = `# Fluxpost - Complete message template
#
# This template documents every supported message and rich-embed category.
# Empty optional embed sections are ignored.
#
# Required: channel_id and either content or at least one non-empty embed.
#
# Color supports:
#   "#RRGGBB" - Full hexadecimal RGB
#   "#RGB"    - Shorthand hexadecimal RGB
#   0xRRGGBB  - Native TOML hexadecimal integer
#   5793266   - Decimal RGB integer
# Examples:
# 	color = "#579326"
# 	color = "#593"
# 	color = 0x579326
# 	color = 5793266
#
# Timestamp must be an ISO-8601/RFC3339 timestamp.
#
# Rich embed limits:
#   - 10 embeds per message
#   - 25 fields per embed
#   - 6000 combined embed text characters
#
# For multiple embeds, repeat [[embeds]] and its child tables.

# ============================================================
# MESSAGE
# ============================================================

channel_id = ""
message_id = ""
content = ""

# ============================================================
# ALLOWED MENTIONS
# ============================================================
#
# An empty allowed_mentions object disables parsed mentions.
# "parse" and explicit "users"/"roles" cannot be combined.
#
# Supported parse values:
#   "everyone", "users", "roles"

[allowed_mentions]
parse = []
users = []
roles = []
replied_user = false


# ============================================================
# EMBED 1
# ============================================================

[[embeds]]
title = ""
description = ""
url = ""
# color = "#579326"
timestamp = ""

# ------------------------------------------------------------
# EMBED 1 AUTHOR
# ------------------------------------------------------------

[embeds.author]
name = ""
url = ""
icon_url = ""

# ------------------------------------------------------------
# EMBED 1 THUMBNAIL
# ------------------------------------------------------------

[embeds.thumbnail]
# HTTP/HTTPS URLs and attachment://filename are supported.
url = ""
description = ""

# ------------------------------------------------------------
# EMBED 1 IMAGE
# ------------------------------------------------------------

[embeds.image]
# HTTP/HTTPS URLs and attachment://filename are supported.
url = ""
description = ""

# ------------------------------------------------------------
# EMBED 1 FOOTER
# ------------------------------------------------------------

[embeds.footer]
text = ""
icon_url = ""

# ------------------------------------------------------------
# EMBED 1 FIELDS
# ------------------------------------------------------------

[[embeds.fields]]
name = ""
value = ""
inline = false


# ============================================================
# EMBED 2
# ============================================================

[[embeds]]
title = ""
description = ""
url = ""
# color = 5793266
timestamp = ""

# ------------------------------------------------------------
# EMBED 2 AUTHOR
# ------------------------------------------------------------

[embeds.author]
name = ""
url = ""
icon_url = ""

# ------------------------------------------------------------
# EMBED 2 THUMBNAIL
# ------------------------------------------------------------

[embeds.thumbnail]
# HTTP/HTTPS URLs and attachment://filename are supported.
url = ""
description = ""

# ------------------------------------------------------------
# EMBED 2 IMAGE
# ------------------------------------------------------------

[embeds.image]
# HTTP/HTTPS URLs and attachment://filename are supported.
url = ""
description = ""

# ------------------------------------------------------------
# EMBED 2 FOOTER
# ------------------------------------------------------------

[embeds.footer]
text = ""
icon_url = ""

# ------------------------------------------------------------
# EMBED 2 FIELDS
# ------------------------------------------------------------

[[embeds.fields]]
name = ""
value = ""
inline = false


# ============================================================
# FILE ATTACHMENTS
# ============================================================
#
# Attachments are uploaded from the local filesystem.
#
# Relative file paths are resolved against this template's directory.
# Absolute paths and ~/ paths are supported.
#
# Up to 10 attachments are supported.
# Local per-file limit: 25 MiB.
#
# The filename property is optional.
# When omitted, the original file basename is used.
#
# spoiler = true marks the attachment as a spoiler.
#
# Uncomment this example to upload a file:
#
# [[attachments]]
# file = "images/banner.png"
# filename = "banner.png"
# title = "Server Banner"
# description = "Official server banner"
# spoiler = false
#
# To use an uploaded file in an embed, reference its output filename:
#
# [embeds.image]
# url = "attachment://banner.png"
# description = "Server banner"
`

// GenerateDefaults creates small.toml and complete.toml in directory.
// Existing files are never overwritten.
func GenerateDefaults(directory string) ([]GeneratedFile, error) {
	if directory == "" || !filepath.IsAbs(directory) {
		return nil, fmt.Errorf("template directory must be an absolute path")
	}

	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, fmt.Errorf("create template directory: %w", err)
	}

	definitions := []struct {
		name    string
		content string
	}{
		{
			name:    "small.toml",
			content: smallTemplate,
		},
		{
			name:    "complete.toml",
			content: completeTemplate,
		},
	}

	results := make([]GeneratedFile, 0, len(definitions))

	for _, definition := range definitions {
		path := filepath.Join(directory, definition.name)

		created, err := createExclusive(path, []byte(definition.content))
		if err != nil {
			return results, fmt.Errorf(
				"generate %s: %w",
				definition.name,
				err,
			)
		}

		results = append(results, GeneratedFile{
			Name:    definition.name,
			Path:    path,
			Created: created,
		})
	}

	return results, nil
}

func createExclusive(path string, data []byte) (created bool, retErr error) {
	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)

	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return false, nil
		}
		return false, err
	}

	defer func() {
		if retErr != nil {
			_ = os.Remove(path)
		}
	}()

	if _, err := file.Write(data); err != nil {
		file.Close()
		return false, err
	}

	if err := file.Sync(); err != nil {
		file.Close()
		return false, err
	}

	if err := file.Close(); err != nil {
		return false, err
	}

	return true, nil
}
