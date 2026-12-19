package templates

import (
	"bytes"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"
)

const (
	// Message and embed limits
	MaxEmbeds            = 10
	MaxEmbedFields       = 25
	MaxEmbedCharacters   = 6000
	MaxEmbedTitleLength  = 256
	MaxEmbedDescription  = 4096
	MaxEmbedFooterLength = 2048
	MaxEmbedAuthorLength = 256
	MaxEmbedFieldName    = 256
	MaxEmbedFieldValue   = 1024
	MaxEmbedURLLength    = 2048
	MaxMentionIDs        = 100
	MaxMessageIDLength   = 32

	// Attachment limits
	MaxAttachments        = 10
	MaxAttachmentSize     = 25 * 1024 * 1024
	MaxAttachmentTitle    = 1024
	MaxAttachmentDesc     = 4096
	MaxAttachmentFilename = 255

	// Fluxer attachment flags
	AttachmentFlagSpoiler = 1 << 3
)

// MessageTemplate represents a Fluxpost TOML message template.
//
// ChannelID and MessageID are local template metadata.
// They are never included in the Fluxer message JSON request.
type MessageTemplate struct {
	ChannelID       string           `toml:"channel_id" json:"-"`
	MessageID       string           `toml:"message_id" json:"-"`
	Content         *string          `toml:"content" json:"content,omitempty"`
	AllowedMentions *AllowedMentions `toml:"allowed_mentions" json:"allowed_mentions,omitempty"`
	Embeds          *[]Embed         `toml:"embeds" json:"embeds,omitempty"`
	Attachments     *[]Attachment    `toml:"attachments" json:"-"`
}

// AllowedMentions controls which mentions a message may trigger.
type AllowedMentions struct {
	Parse       []string `toml:"parse" json:"parse,omitempty"`
	Users       []string `toml:"users" json:"users,omitempty"`
	Roles       []string `toml:"roles" json:"roles,omitempty"`
	RepliedUser *bool    `toml:"replied_user" json:"replied_user,omitempty"`
}

// Embed represents a Fluxer rich embed.
type Embed struct {
	Title       string       `toml:"title" json:"title,omitempty"`
	Description string       `toml:"description" json:"description,omitempty"`
	URL         string       `toml:"url" json:"url,omitempty"`
	Color       *Color       `toml:"color" json:"color,omitempty"`
	Timestamp   string       `toml:"timestamp" json:"timestamp,omitempty"`
	Author      *EmbedAuthor `toml:"author" json:"author,omitempty"`
	Thumbnail   *EmbedMedia  `toml:"thumbnail" json:"thumbnail,omitempty"`
	Image       *EmbedMedia  `toml:"image" json:"image,omitempty"`
	Footer      *EmbedFooter `toml:"footer" json:"footer,omitempty"`
	Fields      []EmbedField `toml:"fields" json:"fields,omitempty"`
}

// EmbedAuthor represents an embed author.
type EmbedAuthor struct {
	Name    string `toml:"name" json:"name"`
	URL     string `toml:"url" json:"url,omitempty"`
	IconURL string `toml:"icon_url" json:"icon_url,omitempty"`
}

// EmbedMedia represents an embed image or thumbnail.
type EmbedMedia struct {
	URL         string `toml:"url" json:"url"`
	Description string `toml:"description" json:"description,omitempty"`
}

// EmbedFooter represents an embed footer.
type EmbedFooter struct {
	Text    string `toml:"text" json:"text"`
	IconURL string `toml:"icon_url" json:"icon_url,omitempty"`
}

// EmbedField represents an individual embed field.
type EmbedField struct {
	Name   string `toml:"name" json:"name"`
	Value  string `toml:"value" json:"value"`
	Inline bool   `toml:"inline" json:"inline,omitempty"`
}

// Attachment represents a local file to upload to Fluxer.
type Attachment struct {
	File        string `toml:"file" json:"-"`
	Filename    string `toml:"filename,omitempty" json:"-"`
	Title       string `toml:"title,omitempty" json:"-"`
	Description string `toml:"description,omitempty" json:"-"`
	Spoiler     bool   `toml:"spoiler,omitempty" json:"-"`
}

// OutputFilename returns the filename that will be sent to Fluxer.
//
// If a custom filename is provided, it takes precedence.
// Otherwise, the basename of the local file path is used.
func (a Attachment) OutputFilename() string {
	if a.Filename != "" {
		return a.Filename
	}

	value := strings.ReplaceAll(a.File, `\`, "/")

	return value[strings.LastIndex(value, "/")+1:]
}

// Validate checks attachment metadata.
func (a Attachment) Validate() error {
	if strings.TrimSpace(a.File) == "" {
		return fmt.Errorf("file path is required")
	}

	filename := a.OutputFilename()

	if filename == "" ||
		filename == "." ||
		filename == ".." ||
		strings.ContainsAny(filename, `/\`) ||
		characterCount(filename) > MaxAttachmentFilename {
		return fmt.Errorf("invalid attachment filename %q", filename)
	}

	if characterCount(a.Title) > MaxAttachmentTitle {
		return fmt.Errorf(
			"title exceeds %d characters",
			MaxAttachmentTitle,
		)
	}

	if characterCount(a.Description) > MaxAttachmentDesc {
		return fmt.Errorf(
			"description exceeds %d characters",
			MaxAttachmentDesc,
		)
	}

	for _, r := range filename {
		if r < 32 || r == 127 {
			return fmt.Errorf(
				"filename contains control characters",
			)
		}
	}

	return nil
}

// Load reads, parses, normalizes, and validates a TOML message template.
func Load(path string) (MessageTemplate, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return MessageTemplate{}, fmt.Errorf(
			"read template: %w",
			err,
		)
	}

	return Decode(data)
}

// LoadForEdit reads a template using edit-specific validation.
func LoadForEdit(path string) (MessageTemplate, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return MessageTemplate{}, fmt.Errorf(
			"read template: %w",
			err,
		)
	}

	return DecodeForEdit(data)
}

// Decode parses a TOML template intended for creating a new message.
func Decode(data []byte) (MessageTemplate, error) {
	return decode(data, false)
}

// DecodeForEdit parses a TOML template intended for editing an existing message.
func DecodeForEdit(data []byte) (MessageTemplate, error) {
	return decode(data, true)
}

func decode(data []byte, editing bool) (MessageTemplate, error) {
	var tmpl MessageTemplate

	decoder := toml.NewDecoder(bytes.NewReader(data)).
		DisallowUnknownFields()

	if err := decoder.Decode(&tmpl); err != nil {
		return MessageTemplate{}, fmt.Errorf(
			"parse template TOML: %w",
			err,
		)
	}

	tmpl.Normalize()

	var err error

	if editing {
		err = tmpl.ValidateForEdit()
	} else {
		err = tmpl.Validate()
	}

	if err != nil {
		return MessageTemplate{}, err
	}

	return tmpl, nil
}

// Normalize trims optional values and removes empty placeholder sections.
//
// Explicitly empty arrays are preserved:
//   - embeds = [] removes all embeds during editing.
//   - attachments = [] removes all attachments during editing.
//
// Non-empty arrays containing only blank placeholder entries become nil.
func (t *MessageTemplate) Normalize() {
	// Normalize attachment placeholders.
	if t.Attachments != nil {
		originalCount := len(*t.Attachments)

		normalized := make([]Attachment, 0, originalCount)

		for _, attachment := range *t.Attachments {
			attachment.File = strings.TrimSpace(attachment.File)
			attachment.Filename = strings.TrimSpace(attachment.Filename)
			attachment.Title = strings.TrimSpace(attachment.Title)
			attachment.Description = strings.TrimSpace(attachment.Description)

			if attachment.File == "" &&
				attachment.Filename == "" &&
				attachment.Title == "" &&
				attachment.Description == "" &&
				!attachment.Spoiler {
				continue
			}

			normalized = append(normalized, attachment)
		}

		if originalCount > 0 && len(normalized) == 0 {
			t.Attachments = nil
		} else {
			*t.Attachments = normalized
		}
	}

	// Normalize embed placeholders.
	if t.Embeds != nil {
		originalCount := len(*t.Embeds)

		normalized := make([]Embed, 0, originalCount)

		for _, embed := range *t.Embeds {
			embed.Title = strings.TrimSpace(embed.Title)
			embed.Description = strings.TrimSpace(embed.Description)
			embed.URL = strings.TrimSpace(embed.URL)
			embed.Timestamp = strings.TrimSpace(embed.Timestamp)

			// Preserve explicit color values, including black (0).

			if embed.Author != nil {
				embed.Author.Name = strings.TrimSpace(embed.Author.Name)
				embed.Author.URL = strings.TrimSpace(embed.Author.URL)
				embed.Author.IconURL = strings.TrimSpace(embed.Author.IconURL)

				if embed.Author.Name == "" &&
					embed.Author.URL == "" &&
					embed.Author.IconURL == "" {
					embed.Author = nil
				}
			}

			if embed.Thumbnail != nil {
				embed.Thumbnail.URL = strings.TrimSpace(embed.Thumbnail.URL)
				embed.Thumbnail.Description = strings.TrimSpace(
					embed.Thumbnail.Description,
				)

				if embed.Thumbnail.URL == "" {
					embed.Thumbnail = nil
				}
			}

			if embed.Image != nil {
				embed.Image.URL = strings.TrimSpace(embed.Image.URL)
				embed.Image.Description = strings.TrimSpace(
					embed.Image.Description,
				)

				if embed.Image.URL == "" {
					embed.Image = nil
				}
			}

			if embed.Footer != nil {
				embed.Footer.Text = strings.TrimSpace(embed.Footer.Text)
				embed.Footer.IconURL = strings.TrimSpace(embed.Footer.IconURL)

				if embed.Footer.Text == "" && embed.Footer.IconURL == "" {
					embed.Footer = nil
				}
			}

			fields := make([]EmbedField, 0, len(embed.Fields))

			for _, field := range embed.Fields {
				field.Name = strings.TrimSpace(field.Name)
				field.Value = strings.TrimSpace(field.Value)

				if field.Name == "" && field.Value == "" {
					continue
				}

				fields = append(fields, field)
			}

			embed.Fields = fields

			if embedIsEmpty(embed) {
				continue
			}

			normalized = append(normalized, embed)
		}

		if originalCount > 0 && len(normalized) == 0 {
			t.Embeds = nil
		} else {
			*t.Embeds = normalized
		}
	}
}

func embedIsEmpty(embed Embed) bool {
	return embed.Title == "" &&
		embed.Description == "" &&
		embed.URL == "" &&
		embed.Timestamp == "" &&
		embed.Color == nil &&
		embed.Author == nil &&
		embed.Thumbnail == nil &&
		embed.Image == nil &&
		embed.Footer == nil &&
		len(embed.Fields) == 0
}

// Validate checks that the template represents a valid new message.
func (t MessageTemplate) Validate() error {
	if err := t.validateCommon(); err != nil {
		return err
	}

	hasContent := t.Content != nil &&
		strings.TrimSpace(*t.Content) != ""

	hasEmbeds := t.Embeds != nil &&
		len(*t.Embeds) > 0

	hasAttachments := t.Attachments != nil &&
		len(*t.Attachments) > 0

	if !hasContent && !hasEmbeds && !hasAttachments {
		return fmt.Errorf(
			"message must contain content, at least one non-empty embed, or at least one attachment",
		)
	}

	return nil
}

// ValidateForEdit validates a template intended to modify an existing message.
//
// Unlike Validate(), explicitly empty content, embeds, and attachments are
// permitted because they represent clearing existing message properties.
func (t MessageTemplate) ValidateForEdit() error {
	if err := t.validateCommon(); err != nil {
		return err
	}

	if t.MessageID == "" {
		return fmt.Errorf(
			"message_id is required for editing; send the template first",
		)
	}

	hasChanges := t.Content != nil ||
		t.Embeds != nil ||
		t.AllowedMentions != nil ||
		t.Attachments != nil

	if !hasChanges {
		return fmt.Errorf(
			"template does not contain any editable message properties",
		)
	}

	return nil
}

// validateCommon checks properties shared by both send and edit operations.
func (t MessageTemplate) validateCommon() error {
	if !isNumericID(t.ChannelID) {
		return fmt.Errorf(
			"channel_id must be a non-empty numeric ID",
		)
	}

	if t.MessageID != "" {
		if len(t.MessageID) > MaxMessageIDLength ||
			!isNumericID(t.MessageID) {
			return fmt.Errorf(
				"message_id must be a numeric ID of at most %d characters",
				MaxMessageIDLength,
			)
		}
	}

	// Validate allowed mentions.
	if t.AllowedMentions != nil {
		if err := t.AllowedMentions.Validate(); err != nil {
			return fmt.Errorf("allowed_mentions: %w", err)
		}
	}

	// Validate attachments and build a filename lookup.
	attachmentNames := make(map[string]bool)

	if t.Attachments != nil {
		if len(*t.Attachments) > MaxAttachments {
			return fmt.Errorf(
				"a message can contain at most %d attachments",
				MaxAttachments,
			)
		}

		for i, attachment := range *t.Attachments {
			if err := attachment.Validate(); err != nil {
				return fmt.Errorf(
					"attachment %d: %w",
					i+1,
					err,
				)
			}

			filename := attachment.OutputFilename()

			if attachmentNames[filename] {
				return fmt.Errorf(
					"duplicate attachment filename %q",
					filename,
				)
			}

			attachmentNames[filename] = true
		}
	}

	// Validate embeds and their attachment references.
	if t.Embeds != nil {
		if len(*t.Embeds) > MaxEmbeds {
			return fmt.Errorf(
				"a message can contain at most %d embeds",
				MaxEmbeds,
			)
		}

		for i, embed := range *t.Embeds {
			if err := embed.Validate(); err != nil {
				return fmt.Errorf(
					"embed %d: %w",
					i+1,
					err,
				)
			}

			for _, media := range []*EmbedMedia{
				embed.Image,
				embed.Thumbnail,
			} {
				if media == nil ||
					!strings.HasPrefix(media.URL, "attachment://") {
					continue
				}

				filename := strings.TrimPrefix(
					media.URL,
					"attachment://",
				)

				if !attachmentNames[filename] {
					return fmt.Errorf(
						"embed %d: attachment reference %q has no matching attachment",
						i+1,
						filename,
					)
				}
			}
		}
	}

	return nil
}

// Validate checks allowed mention configuration.
func (m AllowedMentions) Validate() error {
	if len(m.Users) > MaxMentionIDs {
		return fmt.Errorf(
			"at most %d user IDs are allowed",
			MaxMentionIDs,
		)
	}

	if len(m.Roles) > MaxMentionIDs {
		return fmt.Errorf(
			"at most %d role IDs are allowed",
			MaxMentionIDs,
		)
	}

	if len(m.Parse) > 0 &&
		(len(m.Users) > 0 || len(m.Roles) > 0) {
		return fmt.Errorf(
			"parse cannot be combined with users or roles",
		)
	}

	seen := make(map[string]bool)

	for _, value := range m.Parse {
		if value != "everyone" &&
			value != "users" &&
			value != "roles" {
			return fmt.Errorf(
				"unsupported parse value %q",
				value,
			)
		}

		if seen[value] {
			return fmt.Errorf(
				"duplicate parse value %q",
				value,
			)
		}

		seen[value] = true
	}

	for _, id := range m.Users {
		if !isNumericID(id) {
			return fmt.Errorf("invalid user ID %q", id)
		}
	}

	for _, id := range m.Roles {
		if !isNumericID(id) {
			return fmt.Errorf("invalid role ID %q", id)
		}
	}

	return nil
}

// Validate checks the contents of an embed.
func (e Embed) Validate() error {
	if characterCount(e.Title) > MaxEmbedTitleLength {
		return fmt.Errorf(
			"title exceeds %d characters",
			MaxEmbedTitleLength,
		)
	}

	if characterCount(e.Description) > MaxEmbedDescription {
		return fmt.Errorf(
			"description exceeds %d characters",
			MaxEmbedDescription,
		)
	}

	if e.URL != "" {
		if err := validateURL(e.URL); err != nil {
			return fmt.Errorf("url: %w", err)
		}
	}

	if e.Timestamp != "" {
		if _, err := time.Parse(time.RFC3339Nano, e.Timestamp); err != nil {
			return fmt.Errorf(
				"timestamp must be an ISO-8601 timestamp: %w",
				err,
			)
		}
	}

	if e.Color != nil {
		if *e.Color < 0 || *e.Color > 0xFFFFFF {
			return fmt.Errorf(
				"color must be between #000000 and #FFFFFF",
			)
		}
	}

	if e.Author != nil {
		if e.Author.Name == "" {
			return fmt.Errorf(
				"author.name is required when the author section is present",
			)
		}

		if characterCount(e.Author.Name) > MaxEmbedAuthorLength {
			return fmt.Errorf(
				"author.name exceeds %d characters",
				MaxEmbedAuthorLength,
			)
		}

		if e.Author.URL != "" {
			if err := validateURL(e.Author.URL); err != nil {
				return fmt.Errorf("author.url: %w", err)
			}
		}

		if e.Author.IconURL != "" {
			if err := validateURL(e.Author.IconURL); err != nil {
				return fmt.Errorf("author.icon_url: %w", err)
			}
		}
	}

	if e.Thumbnail != nil {
		if err := validateMedia(*e.Thumbnail); err != nil {
			return fmt.Errorf("thumbnail: %w", err)
		}
	}

	if e.Image != nil {
		if err := validateMedia(*e.Image); err != nil {
			return fmt.Errorf("image: %w", err)
		}
	}

	if e.Footer != nil {
		if e.Footer.Text == "" {
			return fmt.Errorf(
				"footer.text is required when the footer section is present",
			)
		}

		if characterCount(e.Footer.Text) > MaxEmbedFooterLength {
			return fmt.Errorf(
				"footer.text exceeds %d characters",
				MaxEmbedFooterLength,
			)
		}

		if e.Footer.IconURL != "" {
			if err := validateURL(e.Footer.IconURL); err != nil {
				return fmt.Errorf("footer.icon_url: %w", err)
			}
		}
	}

	if len(e.Fields) > MaxEmbedFields {
		return fmt.Errorf(
			"at most %d fields are allowed",
			MaxEmbedFields,
		)
	}

	totalCharacters := characterCount(e.Title) +
		characterCount(e.Description)

	if e.Author != nil {
		totalCharacters += characterCount(e.Author.Name)
	}

	if e.Footer != nil {
		totalCharacters += characterCount(e.Footer.Text)
	}

	for i, field := range e.Fields {
		if field.Name == "" {
			return fmt.Errorf(
				"field %d: name is required",
				i+1,
			)
		}

		if field.Value == "" {
			return fmt.Errorf(
				"field %d: value is required",
				i+1,
			)
		}

		if characterCount(field.Name) > MaxEmbedFieldName {
			return fmt.Errorf(
				"field %d: name exceeds %d characters",
				i+1,
				MaxEmbedFieldName,
			)
		}

		if characterCount(field.Value) > MaxEmbedFieldValue {
			return fmt.Errorf(
				"field %d: value exceeds %d characters",
				i+1,
				MaxEmbedFieldValue,
			)
		}

		totalCharacters += characterCount(field.Name) +
			characterCount(field.Value)
	}

	if totalCharacters > MaxEmbedCharacters {
		return fmt.Errorf(
			"embed text contains %d characters; maximum is %d",
			totalCharacters,
			MaxEmbedCharacters,
		)
	}

	return nil
}

// validateMedia checks an embed image or thumbnail.
func validateMedia(media EmbedMedia) error {
	if media.URL == "" {
		return fmt.Errorf("url is required")
	}

	if strings.HasPrefix(media.URL, "attachment://") {
		filename := strings.TrimPrefix(
			media.URL,
			"attachment://",
		)

		if filename == "" ||
			strings.ContainsAny(filename, `/\?#`) ||
			filename == "." ||
			filename == ".." {
			return fmt.Errorf(
				"invalid attachment reference",
			)
		}
	} else if err := validateURL(media.URL); err != nil {
		return fmt.Errorf("url: %w", err)
	}

	if characterCount(media.Description) > MaxEmbedDescription {
		return fmt.Errorf(
			"description exceeds %d characters",
			MaxEmbedDescription,
		)
	}

	return nil
}

// validateURL checks that a URL is an absolute HTTP or HTTPS URL.
func validateURL(value string) error {
	if len(value) > MaxEmbedURLLength {
		return fmt.Errorf(
			"URL exceeds %d characters",
			MaxEmbedURLLength,
		)
	}

	parsed, err := url.ParseRequestURI(value)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	if parsed.Host == "" ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.User != nil {
		return fmt.Errorf(
			"URL must be an absolute HTTP or HTTPS URL",
		)
	}

	return nil
}

// characterCount returns the number of Unicode code points in a string.
func characterCount(value string) int {
	return utf8.RuneCountInString(value)
}

// isNumericID verifies that an ID contains only ASCII decimal digits.
func isNumericID(value string) bool {
	if value == "" {
		return false
	}

	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}

	return true
}
