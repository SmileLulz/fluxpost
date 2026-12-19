package appdirs

import (
	"os"
	"path/filepath"
	"testing"
)

func envMap(values map[string]string) func(string) string {
	return func(key string) string {
		return values[key]
	}
}

func TestResolveLinuxDefaults(t *testing.T) {
	home := filepath.Join(t.TempDir(), "home")

	paths, err := resolveFor("linux", home, envMap(nil))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		got  string
		want string
	}{
		{
			name: "config directory",
			got:  paths.ConfigDir,
			want: filepath.Join(home, ".config", "fluxpost"),
		},
		{
			name: "config file",
			got:  paths.ConfigFile,
			want: filepath.Join(home, ".config", "fluxpost", "config.toml"),
		},
		{
			name: "data directory",
			got:  paths.DataDir,
			want: filepath.Join(home, ".local", "share", "fluxpost"),
		},
		{
			name: "templates directory",
			got:  paths.DefaultTemplatesDir,
			want: filepath.Join(home, ".local", "share", "fluxpost", "templates"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestResolveLinuxXDGOverrides(t *testing.T) {
	home := t.TempDir()
	configHome := filepath.Join(home, "custom-config")
	dataHome := filepath.Join(home, "custom-data")

	paths, err := resolveFor(
		"linux",
		home,
		envMap(map[string]string{
			"XDG_CONFIG_HOME": configHome,
			"XDG_DATA_HOME":   dataHome,
		}),
	)
	if err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(configHome, "fluxpost"); paths.ConfigDir != want {
		t.Errorf("ConfigDir = %q, want %q", paths.ConfigDir, want)
	}

	if want := filepath.Join(dataHome, "fluxpost"); paths.DataDir != want {
		t.Errorf("DataDir = %q, want %q", paths.DataDir, want)
	}
}

func TestResolveIgnoresRelativeXDGPaths(t *testing.T) {
	home := t.TempDir()

	paths, err := resolveFor(
		"linux",
		home,
		envMap(map[string]string{
			"XDG_CONFIG_HOME": "relative-config",
			"XDG_DATA_HOME":   "relative-data",
		}),
	)
	if err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(home, ".config", "fluxpost"); paths.ConfigDir != want {
		t.Errorf("ConfigDir = %q, want %q", paths.ConfigDir, want)
	}

	if want := filepath.Join(home, ".local", "share", "fluxpost"); paths.DataDir != want {
		t.Errorf("DataDir = %q, want %q", paths.DataDir, want)
	}
}

func TestResolveWindows(t *testing.T) {
	root := t.TempDir()
	roaming := filepath.Join(root, "Roaming")
	local := filepath.Join(root, "Local")

	paths, err := resolveFor(
		"windows",
		root,
		envMap(map[string]string{
			"APPDATA":      roaming,
			"LOCALAPPDATA": local,
		}),
	)
	if err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(roaming, "fluxpost"); paths.ConfigDir != want {
		t.Errorf("ConfigDir = %q, want %q", paths.ConfigDir, want)
	}

	if want := filepath.Join(local, "fluxpost"); paths.DataDir != want {
		t.Errorf("DataDir = %q, want %q", paths.DataDir, want)
	}
}

func TestResolveWindowsWithoutLocalAppData(t *testing.T) {
	root := t.TempDir()

	paths, err := resolveFor(
		"windows",
		root,
		envMap(map[string]string{
			"APPDATA": root,
		}),
	)
	if err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(root, "fluxpost"); paths.DataDir != want {
		t.Errorf("DataDir = %q, want %q", paths.DataDir, want)
	}
}

func TestResolveMacOS(t *testing.T) {
	home := t.TempDir()

	paths, err := resolveFor("darwin", home, envMap(nil))
	if err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(
		home,
		"Library",
		"Application Support",
		"fluxpost",
	)

	if paths.ConfigDir != want {
		t.Errorf("ConfigDir = %q, want %q", paths.ConfigDir, want)
	}

	if paths.DataDir != want {
		t.Errorf("DataDir = %q, want %q", paths.DataDir, want)
	}
}

func TestResolveRejectsMissingWindowsAppData(t *testing.T) {
	_, err := resolveFor("windows", t.TempDir(), envMap(nil))
	if err == nil {
		t.Fatal("expected missing APPDATA to return an error")
	}
}

func TestEnsureCreatesDirectories(t *testing.T) {
	root := t.TempDir()

	paths := Paths{
		ConfigDir: filepath.Join(root, "config"),
		DataDir:   filepath.Join(root, "data"),
	}

	if err := paths.Ensure(); err != nil {
		t.Fatal(err)
	}

	for _, dir := range []string{paths.ConfigDir, paths.DataDir} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("directory %q was not created: %v", dir, err)
		}

		if !info.IsDir() {
			t.Fatalf("%q is not a directory", dir)
		}
	}
}
