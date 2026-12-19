package templates

import (
	"os"
	"path/filepath"
	"testing"
)

func createTemplate(t *testing.T, root, relative string) string {
	t.Helper()

	path := filepath.Join(root, relative)

	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte("channel_id = \"123\"\ncontent = \"Hello\"\n"), 0600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestResolveRootTemplate(t *testing.T) {
	root := t.TempDir()
	expected := createTemplate(t, root, "announcement.toml")

	got, err := Resolve(root, []string{"announcement"})
	if err != nil {
		t.Fatal(err)
	}

	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestResolveWithExtension(t *testing.T) {
	root := t.TempDir()
	expected := createTemplate(t, root, "announcement.toml")

	got, err := Resolve(root, []string{"announcement.toml"})
	if err != nil {
		t.Fatal(err)
	}

	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestResolveNestedTemplate(t *testing.T) {
	root := t.TempDir()
	expected := createTemplate(t, root, "game/minecraft/update.toml")

	got, err := Resolve(
		root,
		[]string{"game", "minecraft", "update"},
	)
	if err != nil {
		t.Fatal(err)
	}

	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestResolvePreservesCase(t *testing.T) {
	root := t.TempDir()
	expected := createTemplate(t, root, "server/Server-UpdaTES.toml")

	got, err := Resolve(
		root,
		[]string{"server", "Server-UpdaTES"},
	)
	if err != nil {
		t.Fatal(err)
	}

	if got != expected {
		t.Errorf("got %q, want %q", got, expected)
	}
}

func TestResolveRejectsTraversal(t *testing.T) {
	root := t.TempDir()

	tests := [][]string{
		{"..", "secret"},
		{"server", ".."},
		{"server", "../secret"},
		{"/etc", "passwd"},
		{`server\..\secret`},
		{`C:\Windows`, "secret"},
	}

	for _, segments := range tests {
		t.Run(filepath.Join(segments...), func(t *testing.T) {
			if _, err := Resolve(root, segments); err == nil {
				t.Fatalf("expected path %v to be rejected", segments)
			}
		})
	}
}

func TestResolveRejectsWrongExtension(t *testing.T) {
	root := t.TempDir()

	if _, err := Resolve(root, []string{"announcement.json"}); err == nil {
		t.Fatal("expected non-TOML extension to be rejected")
	}
}

func TestResolveRejectsMissingTemplate(t *testing.T) {
	root := t.TempDir()

	if _, err := Resolve(root, []string{"missing"}); err == nil {
		t.Fatal("expected missing template to be rejected")
	}
}

func TestResolveRejectsDirectory(t *testing.T) {
	root := t.TempDir()

	if err := os.Mkdir(filepath.Join(root, "directory.toml"), 0700); err != nil {
		t.Fatal(err)
	}

	if _, err := Resolve(root, []string{"directory.toml"}); err == nil {
		t.Fatal("expected directory to be rejected as a template")
	}
}

func TestResolveRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()

	external := createTemplate(t, outside, "secret.toml")

	link := filepath.Join(root, "external.toml")

	if err := os.Symlink(external, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	if _, err := Resolve(root, []string{"external"}); err == nil {
		t.Fatal("expected symlink escaping the template directory to be rejected")
	}
}
