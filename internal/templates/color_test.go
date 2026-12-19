package templates

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestDecodeEmbedColor(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  Color
	}{
		{
			name:  "six digit hex",
			value: `"#579326"`,
			want:  0x579326,
		},
		{
			name:  "three digit shorthand",
			value: `"#593"`,
			want:  0x559933,
		},
		{
			name:  "uppercase hex",
			value: `"#FF8800"`,
			want:  0xFF8800,
		},
		{
			name:  "quoted 0x hex",
			value: `"0x579326"`,
			want:  0x579326,
		},
		{
			name:  "native TOML hex integer",
			value: "0x579326",
			want:  0x579326,
		},
		{
			name:  "decimal integer",
			value: "5793266",
			want:  5793266,
		},
		{
			name:  "black",
			value: `"#000000"`,
			want:  0,
		},
		{
			name:  "white",
			value: `"#FFFFFF"`,
			want:  0xFFFFFF,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := fmt.Appendf(nil, "\nchannel_id = \"123456789012345678\"\n\n[[embeds]]\ntitle = \"Color test\"\ncolor = %s\n", tt.value)

			tmpl, err := Decode(data)
			if err != nil {
				t.Fatalf("Decode() error: %v", err)
			}

			if tmpl.Embeds == nil || len(*tmpl.Embeds) != 1 {
				t.Fatal("expected exactly one embed")
			}

			color := (*tmpl.Embeds)[0].Color
			if color == nil {
				t.Fatal("expected a color")
			}

			if *color != tt.want {
				t.Errorf("color = #%06X, want #%06X", *color, tt.want)
			}
		})
	}
}

func TestDecodeRejectsInvalidHexColors(t *testing.T) {
	values := []string{
		`"#"`,
		`"#12"`,
		`"#12345"`,
		`"#1234567"`,
		`"#GGGGGG"`,
		`"579326"`,
		`"red"`,
		`"#123456789"`,
	}

	for _, value := range values {
		t.Run(value, func(t *testing.T) {
			data := fmt.Appendf(nil, "\nchannel_id = \"123456789012345678\"\n\n[[embeds]]\ntitle = \"Invalid color\"\ncolor = %s\n", value)

			if _, err := Decode(data); err == nil {
				t.Fatalf("expected color %s to be rejected", value)
			}
		})
	}
}

func TestColorJSONSerialization(t *testing.T) {
	color := Color(0x579326)

	data, err := json.Marshal(color)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "5739302" {
		t.Fatalf("JSON color = %s, want 5739302", data)
	}
}

func TestEmbedColorJSONSerialization(t *testing.T) {
	color := Color(0x579326)

	embed := Embed{
		Title: "Color test",
		Color: &color,
	}

	data, err := json.Marshal(embed)
	if err != nil {
		t.Fatal(err)
	}

	expected := `"color":5739302`

	if !containsJSON(string(data), expected) {
		t.Fatalf("JSON should contain %s, got %s", expected, data)
	}
}

func containsJSON(value, substring string) bool {
	for i := 0; i+len(substring) <= len(value); i++ {
		if value[i:i+len(substring)] == substring {
			return true
		}
	}
	return false
}
