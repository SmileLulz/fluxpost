package templates

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Resolve finds a TOML template from its positional path segments.
//
// Examples:
//
//	Resolve(root, []string{"announcement"})
//	Resolve(root, []string{"server", "update"})
//	Resolve(root, []string{"game", "minecraft", "update.toml"})
func Resolve(root string, segments []string) (string, error) {
	if len(segments) == 0 {
		return "", fmt.Errorf("template path is required")
	}

	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve template directory: %w", err)
	}

	realRoot, err := filepath.EvalSymlinks(absoluteRoot)
	if err != nil {
		return "", fmt.Errorf("resolve template directory: %w", err)
	}

	info, err := os.Stat(realRoot)
	if err != nil {
		return "", err
	}

	if !info.IsDir() {
		return "", fmt.Errorf("template root is not a directory")
	}

	cleanSegments := make([]string, len(segments))

	for i, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return "", fmt.Errorf("invalid template path segment %q", segment)
		}

		if strings.ContainsAny(segment, `/\:`) ||
			strings.ContainsRune(segment, '\x00') {
			return "", fmt.Errorf(
				"template path segment contains an invalid path separator: %q",
				segment,
			)
		}

		cleanSegments[i] = segment
	}

	last := cleanSegments[len(cleanSegments)-1]
	extension := filepath.Ext(last)

	if extension == "" {
		cleanSegments[len(cleanSegments)-1] += ".toml"
	} else if !strings.EqualFold(extension, ".toml") {
		return "", fmt.Errorf(
			"template file must have a .toml extension",
		)
	}

	candidateParts := append([]string{absoluteRoot}, cleanSegments...)
	candidate := filepath.Clean(filepath.Join(candidateParts...))

	realCandidate, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("template not found: %s", filepath.Join(cleanSegments...))
		}

		return "", fmt.Errorf("resolve template path: %w", err)
	}

	rel, err := filepath.Rel(realRoot, realCandidate)
	if err != nil {
		return "", fmt.Errorf("check template path: %w", err)
	}

	if rel == ".." ||
		strings.HasPrefix(rel, ".."+string(filepath.Separator)) ||
		filepath.IsAbs(rel) {
		return "", fmt.Errorf("template path escapes the configured templates directory")
	}

	info, err = os.Stat(realCandidate)
	if err != nil {
		return "", fmt.Errorf("inspect template: %w", err)
	}

	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("template is not a regular file")
	}

	return candidate, nil
}
