package templates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestGenerateDefaults(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "templates")

	files, err := GenerateDefaults(directory)
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 2 {
		t.Fatalf("expected 2 generated files, got %d", len(files))
	}

	for _, file := range files {
		if !file.Created {
			t.Errorf("%s was not created", file.Name)
		}

		if _, err := os.Stat(file.Path); err != nil {
			t.Errorf("%s does not exist: %v", file.Name, err)
		}
	}
}

func TestGenerateDefaultsDoesNotOverwrite(t *testing.T) {
	directory := t.TempDir()

	smallPath := filepath.Join(directory, "small.toml")
	original := []byte("my existing template")

	if err := os.WriteFile(smallPath, original, 0600); err != nil {
		t.Fatal(err)
	}

	files, err := GenerateDefaults(directory)
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 2 {
		t.Fatalf("expected 2 results, got %d", len(files))
	}

	if files[0].Created {
		t.Error("existing small.toml should not be overwritten")
	}

	if !files[1].Created {
		t.Error("complete.toml should have been created")
	}

	got, err := os.ReadFile(smallPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != string(original) {
		t.Fatal("existing template contents were changed")
	}
}

func TestGenerateDefaultsProducesValidTOML(t *testing.T) {
	directory := t.TempDir()

	files, err := GenerateDefaults(directory)
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range files {
		t.Run(file.Name, func(t *testing.T) {
			data, err := os.ReadFile(file.Path)
			if err != nil {
				t.Fatal(err)
			}

			var parsed map[string]any

			if err := toml.Unmarshal(data, &parsed); err != nil {
				t.Errorf("%s contains invalid TOML: %v", file.Name, err)
			}
		})
	}
}

func TestCompleteTemplateDocumentsAllCategories(t *testing.T) {
	if !strings.Contains(completeTemplate, "[allowed_mentions]") {
		t.Error("missing allowed_mentions category")
	}

	sections := []string{
		"[[embeds]]",
		"[embeds.author]",
		"[embeds.thumbnail]",
		"[embeds.image]",
		"[embeds.footer]",
		"[[embeds.fields]]",
	}

	for _, section := range sections {
		if !strings.Contains(completeTemplate, section) {
			t.Errorf("missing template section %q", section)
		}
	}
}

func TestCompleteTemplateContainsTwoEmbeds(t *testing.T) {
	count := 0

	for line := range strings.SplitSeq(completeTemplate, "\n") {
		if strings.TrimSpace(line) == "[[embeds]]" {
			count++
		}
	}

	if count != 2 {
		t.Fatalf("expected 2 embed sections, got %d", count)
	}
}

func TestCompleteTemplateDocumentsAttachments(t *testing.T) {
	sections := []string{
		"[[attachments]]",
		"file = ",
		"filename = ",
		"spoiler = ",
		"attachment://",
	}

	for _, section := range sections {
		if !strings.Contains(completeTemplate, section) {
			t.Errorf("missing attachment documentation %q", section)
		}
	}
}

func TestGenerateDefaultsRequiresAbsolutePath(t *testing.T) {
	if _, err := GenerateDefaults("relative/templates"); err == nil {
		t.Fatal("expected relative directory to be rejected")
	}
}

func TestGenerateDefaultsCanRunRepeatedly(t *testing.T) {
	directory := t.TempDir()

	first, err := GenerateDefaults(directory)
	if err != nil {
		t.Fatal(err)
	}

	second, err := GenerateDefaults(directory)
	if err != nil {
		t.Fatal(err)
	}

	for i := range first {
		if !first[i].Created {
			t.Errorf("first run: %s should have been created", first[i].Name)
		}

		if second[i].Created {
			t.Errorf("second run: %s should have been skipped", second[i].Name)
		}
	}
}
