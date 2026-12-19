package templates

import (
	"fmt"
	"strconv"
	"strings"
)

// Color represents a 24-bit RGB embed color.
//
// It is encoded as an integer in JSON, as required by Fluxer.
type Color int

// UnmarshalText supports CSS-style hexadecimal color strings.
//
// Supported formats:
//
//	#RGB
//	#RRGGBB
//	0xRRGGBB
//
// Decimal and native TOML hexadecimal integers are decoded
// directly into the underlying integer type.
func (c *Color) UnmarshalText(text []byte) error {
	value := strings.TrimSpace(string(text))

	if strings.HasPrefix(value, "#") {
		value = value[1:]
	} else if strings.HasPrefix(strings.ToLower(value), "0x") {
		value = value[2:]
	} else {
		return fmt.Errorf(
			"hex color must start with # or 0x",
		)
	}

	if len(value) == 3 {
		var expanded strings.Builder
		expanded.Grow(6)

		for _, char := range value {
			expanded.WriteByte(byte(char))
			expanded.WriteByte(byte(char))
		}

		value = expanded.String()
	}

	if len(value) != 6 {
		return fmt.Errorf(
			"hex color must contain 3 or 6 hexadecimal digits",
		)
	}

	parsed, err := strconv.ParseUint(value, 16, 24)
	if err != nil {
		return fmt.Errorf("invalid hexadecimal color %q: %w", value, err)
	}

	*c = Color(parsed)

	return nil
}
