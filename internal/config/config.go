package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SmileLulz/fluxpost/internal/appdirs"
	"github.com/SmileLulz/fluxpost/internal/fileutil"
	"github.com/pelletier/go-toml/v2"
)

const configHeader = `# Fluxpost configuration.
# Relative paths are resolved relative to this config file's directory.

`

type Config struct {
	TemplatesDirectory string `toml:"templates_directory"`
}

// LoadOrCreate loads the configuration, creating a default configuration
// and required directories on the first run.
func LoadOrCreate(paths appdirs.Paths) (Config, error) {
	if err := paths.Ensure(); err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(paths.ConfigFile)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf(
				"read configuration %q: %w",
				paths.ConfigFile,
				err,
			)
		}

		cfg := Config{
			TemplatesDirectory: paths.DefaultTemplatesDir,
		}

		if err := Save(paths, cfg); err != nil {
			return Config{}, fmt.Errorf(
				"create default configuration: %w",
				err,
			)
		}

		if err := os.MkdirAll(cfg.TemplatesDirectory, 0700); err != nil {
			return Config{}, fmt.Errorf(
				"create templates directory: %w",
				err,
			)
		}

		return cfg, nil
	}

	var cfg Config

	decoder := toml.NewDecoder(bytes.NewReader(data)).
		DisallowUnknownFields()

	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf(
			"parse configuration %q: %w",
			paths.ConfigFile,
			err,
		)
	}

	resolved, err := ResolveTemplatesDirectory(
		cfg.TemplatesDirectory,
		paths,
	)
	if err != nil {
		return Config{}, err
	}

	cfg.TemplatesDirectory = resolved

	if err := os.MkdirAll(cfg.TemplatesDirectory, 0700); err != nil {
		return Config{}, fmt.Errorf(
			"create templates directory %q: %w",
			cfg.TemplatesDirectory,
			err,
		)
	}

	return cfg, nil
}

// ResolveTemplatesDirectory resolves the configured template path.
//
// Supported forms:
//   - Absolute path
//   - Relative path, based on ConfigDir
//   - ~
//   - ~/some/directory
func ResolveTemplatesDirectory(value string, paths appdirs.Paths) (string, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		if !filepath.IsAbs(paths.DefaultTemplatesDir) {
			return "", fmt.Errorf("default templates directory is not absolute")
		}

		return filepath.Clean(paths.DefaultTemplatesDir), nil
	}

	if value == "~" {
		if paths.HomeDir == "" || !filepath.IsAbs(paths.HomeDir) {
			return "", fmt.Errorf("cannot expand ~: home directory is unavailable")
		}
		value = paths.HomeDir
	} else if strings.HasPrefix(value, "~/") ||
		strings.HasPrefix(value, `~\`) {
		if paths.HomeDir == "" {
			return "", fmt.Errorf("cannot expand ~: home directory is unavailable")
		}

		relative := strings.TrimLeft(value[2:], `/\`)
		value = filepath.Join(paths.HomeDir, filepath.FromSlash(relative))
	}

	if !filepath.IsAbs(value) {
		value = filepath.Join(paths.ConfigDir, value)
	}

	absolute, err := filepath.Abs(value)
	if err != nil {
		return "", fmt.Errorf(
			"resolve templates directory %q: %w",
			value,
			err,
		)
	}

	return filepath.Clean(absolute), nil
}

// Save writes the configuration using an atomic replacement.
func Save(paths appdirs.Paths, cfg Config) error {
	if err := paths.Ensure(); err != nil {
		return err
	}

	resolved, err := ResolveTemplatesDirectory(
		cfg.TemplatesDirectory,
		paths,
	)
	if err != nil {
		return err
	}

	cfg.TemplatesDirectory = resolved

	encoded, err := toml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode configuration: %w", err)
	}

	data := append([]byte(configHeader), encoded...)

	if err := fileutil.WriteAtomic(paths.ConfigFile, data, 0600); err != nil {
		return fmt.Errorf(
			"write configuration %q: %w",
			paths.ConfigFile,
			err,
		)
	}

	return nil
}

// writeAtomic writes a file through a temporary file in the destination
// directory, then replaces the destination.
func writeAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)

	file, err := os.CreateTemp(dir, ".fluxpost-config-*")
	if err != nil {
		return err
	}

	tempPath := file.Name()
	defer os.Remove(tempPath)

	if err := file.Chmod(mode); err != nil {
		file.Close()
		return err
	}

	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}

	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	if err := os.Rename(tempPath, path); err != nil {
		return err
	}

	return nil
}
