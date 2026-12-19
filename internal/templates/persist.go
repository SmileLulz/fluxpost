package templates

import (
	"bytes"
	"fmt"
	"os"
	"strconv"

	"github.com/SmileLulz/fluxpost/internal/fileutil"
	"github.com/pelletier/go-toml/v2/unstable"
)

// UpdateMessageID changes only the root-level message_id value in a
// template, preserving all other source bytes.
func UpdateMessageID(path, messageID string) error {
	if !isNumericID(messageID) {
		return fmt.Errorf("message ID must be a numeric snowflake")
	}

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("inspect template: %w", err)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("template is not a regular file")
	}

	source, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read template: %w", err)
	}

	updated, err := replaceRootMessageID(source, messageID)
	if err != nil {
		return err
	}

	if bytes.Equal(source, updated) {
		return nil
	}

	if err := fileutil.WriteAtomic(
		path,
		updated,
		info.Mode().Perm(),
	); err != nil {
		return fmt.Errorf("persist message ID: %w", err)
	}

	return nil
}

func replaceRootMessageID(source []byte, messageID string) ([]byte, error) {
	parser := &unstable.Parser{}
	parser.Reset(source)

	start, end := -1, -1
	matches := 0

	for parser.NextExpression() {
		expression := parser.Expression()

		if expression.Kind != unstable.KeyValue {
			continue
		}

		keyIterator := expression.Key()

		if !keyIterator.Next() {
			continue
		}

		key := keyIterator.Node()

		if key == nil || string(key.Data) != "message_id" {
			continue
		}

		// Only accept a root-level, non-dotted key.
		if keyIterator.Next() {
			continue
		}

		value := expression.Value()
		shape := parser.Shape(value.Raw)

		start = shape.Start.Offset
		end = shape.End.Offset
		matches++
	}

	if err := parser.Error(); err != nil {
		return nil, fmt.Errorf("parse template for message ID update: %w", err)
	}

	if matches == 0 {
		return nil, fmt.Errorf(
			"template does not contain a root-level message_id property",
		)
	}

	if matches > 1 {
		return nil, fmt.Errorf(
			"template contains multiple root-level message_id properties",
		)
	}

	if start < 0 || end < start || end > len(source) {
		return nil, fmt.Errorf("TOML parser returned invalid source positions")
	}

	encoded := []byte(strconv.Quote(messageID))

	updated := make([]byte, 0, len(source)-(end-start)+len(encoded))
	updated = append(updated, source[:start]...)
	updated = append(updated, encoded...)
	updated = append(updated, source[end:]...)

	return updated, nil
}
