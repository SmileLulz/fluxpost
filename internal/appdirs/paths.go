package appdirs

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const appName = "fluxpost"

type Paths struct {
	HomeDir             string
	ConfigDir           string
	ConfigFile          string
	DataDir             string
	DefaultTemplatesDir string
}

// Resolve discovers the appropriate directories for the current OS.
func Resolve() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, fmt.Errorf("determine home directory: %w", err)
	}

	return resolveFor(runtime.GOOS, home, os.Getenv)
}

// resolveFor separates platform-specific logic from environment access.
// This also allows deterministic platform-path testing.
func resolveFor(
	goos string,
	home string,
	getenv func(string) string,
) (Paths, error) {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}

	var configBase string
	var dataBase string

	switch goos {
	case "windows":
		configBase = getenv("APPDATA")
		if configBase == "" {
			return Paths{}, fmt.Errorf(
				"APPDATA environment variable is not defined",
			)
		}

		dataBase = getenv("LOCALAPPDATA")
		if dataBase == "" {
			dataBase = configBase
		}

	case "darwin", "ios":
		if home == "" || !filepath.IsAbs(home) {
			return Paths{}, fmt.Errorf(
				"invalid home directory: %q",
				home,
			)
		}

		base := filepath.Join(
			home,
			"Library",
			"Application Support",
		)

		configBase = base
		dataBase = base

	default:
		if home == "" || !filepath.IsAbs(home) {
			return Paths{}, fmt.Errorf(
				"invalid home directory: %q",
				home,
			)
		}

		configBase = xdgDirectory(
			getenv("XDG_CONFIG_HOME"),
			filepath.Join(home, ".config"),
		)

		dataBase = xdgDirectory(
			getenv("XDG_DATA_HOME"),
			filepath.Join(home, ".local", "share"),
		)
	}

	if !filepath.IsAbs(configBase) {
		return Paths{}, fmt.Errorf(
			"configuration base directory must be absolute: %q",
			configBase,
		)
	}

	if !filepath.IsAbs(dataBase) {
		return Paths{}, fmt.Errorf(
			"data base directory must be absolute: %q",
			dataBase,
		)
	}

	configDir := filepath.Join(configBase, appName)
	dataDir := filepath.Join(dataBase, appName)

	return Paths{
		HomeDir:             home,
		ConfigDir:           configDir,
		ConfigFile:          filepath.Join(configDir, "config.toml"),
		DataDir:             dataDir,
		DefaultTemplatesDir: filepath.Join(dataDir, "templates"),
	}, nil
}

// xdgDirectory returns a valid absolute XDG path or its fallback.
// Relative XDG paths are ignored as required by the specification.
func xdgDirectory(value, fallback string) string {
	if value != "" && filepath.IsAbs(value) {
		return filepath.Clean(value)
	}

	return filepath.Clean(fallback)
}

// Ensure creates the application configuration and data directories.
// Directories are created with owner-only permissions where supported.
func (p Paths) Ensure() error {
	directories := []string{
		p.ConfigDir,
		p.DataDir,
	}

	for _, dir := range directories {
		if dir == "" || !filepath.IsAbs(dir) {
			return fmt.Errorf(
				"invalid application directory: %q",
				dir,
			)
		}

		if err := os.MkdirAll(dir, 0700); err != nil {
			return fmt.Errorf(
				"create directory %q: %w",
				dir,
				err,
			)
		}
	}

	return nil
}
