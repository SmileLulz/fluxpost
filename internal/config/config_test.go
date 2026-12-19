package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/SmileLulz/fluxpost/internal/appdirs"
)

func testPaths(t *testing.T) appdirs.Paths {
	t.Helper()

	root := t.TempDir()
	home := filepath.Join(root, "home")
	configDir := filepath.Join(root, "config")
	dataDir := filepath.Join(root, "data")

	return appdirs.Paths{
		HomeDir:             home,
		ConfigDir:           configDir,
		ConfigFile:          filepath.Join(configDir, "config.toml"),
		DataDir:             dataDir,
		DefaultTemplatesDir: filepath.Join(dataDir, "templates"),
	}
}

func TestLoadOrCreateCreatesDefaults(t *testing.T) {
	paths := testPaths(t)

	cfg, err := LoadOrCreate(paths)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.TemplatesDirectory != paths.DefaultTemplatesDir {
		t.Errorf(
			"TemplatesDirectory = %q, want %q",
			cfg.TemplatesDirectory,
			paths.DefaultTemplatesDir,
		)
	}

	for _, path := range []string{
		paths.ConfigDir,
		paths.DataDir,
		paths.ConfigFile,
		paths.DefaultTemplatesDir,
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected %q to exist: %v", path, err)
		}
	}

	data, err := os.ReadFile(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(data), "templates_directory") {
		t.Fatal("generated config does not contain templates_directory")
	}
}

func TestLoadOrCreateRelativeTemplateDirectory(t *testing.T) {
	paths := testPaths(t)

	if err := os.MkdirAll(paths.ConfigDir, 0700); err != nil {
		t.Fatal(err)
	}

	content := `templates_directory = "custom templates"` + "\n"

	if err := os.WriteFile(
		paths.ConfigFile,
		[]byte(content),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadOrCreate(paths)
	if err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(paths.ConfigDir, "custom templates")

	if cfg.TemplatesDirectory != want {
		t.Errorf(
			"TemplatesDirectory = %q, want %q",
			cfg.TemplatesDirectory,
			want,
		)
	}

	info, err := os.Stat(want)
	if err != nil {
		t.Fatalf("templates directory was not created: %v", err)
	}

	if !info.IsDir() {
		t.Fatalf("%q is not a directory", want)
	}
}

func TestLoadOrCreateAbsoluteTemplateDirectory(t *testing.T) {
	paths := testPaths(t)
	custom := filepath.Join(t.TempDir(), "external-templates")

	if err := os.MkdirAll(paths.ConfigDir, 0700); err != nil {
		t.Fatal(err)
	}

	content := "templates_directory = " +
		quoteTOML(custom) + "\n"

	if err := os.WriteFile(paths.ConfigFile, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadOrCreate(paths)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.TemplatesDirectory != custom {
		t.Errorf(
			"TemplatesDirectory = %q, want %q",
			cfg.TemplatesDirectory,
			custom,
		)
	}
}

func TestResolveTemplatesDirectory(t *testing.T) {
	paths := testPaths(t)

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{
			name:  "empty uses default",
			value: "",
			want:  paths.DefaultTemplatesDir,
		},
		{
			name:  "relative",
			value: "my-templates",
			want:  filepath.Join(paths.ConfigDir, "my-templates"),
		},
		{
			name:  "tilde",
			value: "~",
			want:  paths.HomeDir,
		},
		{
			name:  "tilde subdirectory",
			value: "~/Documents/Fluxpost",
			want:  filepath.Join(paths.HomeDir, "Documents", "Fluxpost"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveTemplatesDirectory(tt.value, paths)
			if err != nil {
				t.Fatal(err)
			}

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadOrCreateDefaultsEmptyTemplateDirectory(t *testing.T) {
	paths := testPaths(t)

	if err := os.MkdirAll(paths.ConfigDir, 0700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		paths.ConfigFile,
		[]byte(`templates_directory = ""`),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadOrCreate(paths)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.TemplatesDirectory != paths.DefaultTemplatesDir {
		t.Errorf(
			"got %q, want %q",
			cfg.TemplatesDirectory,
			paths.DefaultTemplatesDir,
		)
	}
}

func TestLoadOrCreateRejectsUnknownFields(t *testing.T) {
	paths := testPaths(t)

	if err := os.MkdirAll(paths.ConfigDir, 0700); err != nil {
		t.Fatal(err)
	}

	content := `
templates_directory = "/tmp/templates"
unknown_setting = true
`

	if err := os.WriteFile(
		paths.ConfigFile,
		[]byte(content),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadOrCreate(paths); err == nil {
		t.Fatal("expected unknown configuration field to be rejected")
	}
}

func TestLoadOrCreateRejectsInvalidTOML(t *testing.T) {
	paths := testPaths(t)

	if err := os.MkdirAll(paths.ConfigDir, 0700); err != nil {
		t.Fatal(err)
	}

	content := `templates_directory = [invalid`

	if err := os.WriteFile(
		paths.ConfigFile,
		[]byte(content),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadOrCreate(paths); err == nil {
		t.Fatal("expected invalid TOML to be rejected")
	}
}

func TestSaveRoundTrip(t *testing.T) {
	paths := testPaths(t)

	cfg := Config{
		TemplatesDirectory: "~/Documents/Fluxpost",
	}

	if err := Save(paths, cfg); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadOrCreate(paths)
	if err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(paths.HomeDir, "Documents", "Fluxpost")

	if loaded.TemplatesDirectory != want {
		t.Errorf(
			"TemplatesDirectory = %q, want %q",
			loaded.TemplatesDirectory,
			want,
		)
	}
}

func TestSaveCreatesPrivateConfigFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not use Unix file permission bits")
	}

	paths := testPaths(t)

	if err := Save(paths, Config{
		TemplatesDirectory: paths.DefaultTemplatesDir,
	}); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}

	if got := info.Mode().Perm(); got != 0600 {
		t.Errorf("config permissions = %04o, want 0600", got)
	}
}

// quoteTOML returns a quoted TOML basic string.
func quoteTOML(value string) string {
	return `"` + strings.ReplaceAll(
		strings.ReplaceAll(value, `\`, `\\`),
		`"`,
		`\"`,
	) + `"`
}
