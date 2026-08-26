package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeThemes(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	must := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must("tokyo-night.yaml", "name: Tokyo Night\nid: tokyo-night\npalette:\n  background: \"#1a1b26\"\n")
	must("nord.yaml", "name: Nord\nid: nord\npalette:\n  background: \"#2e3440\"\n")
	return dir
}

func TestRunHelp(t *testing.T) {
	var sb strings.Builder
	err := Run(t.Context(), []string{"--help"}, RunOptions{Stdout: &sb})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sb.String(), "Usage:") {
		t.Fatalf("expected usage output, got %q", sb.String())
	}
}

func TestRunLoadsThemesAndResolves(t *testing.T) {
	var sb strings.Builder
	err := Run(t.Context(), []string{".", "--theme", "nord", "--seed", "7"},
		RunOptions{Stdout: &sb, ThemesDir: writeThemes(t)})
	if err != nil {
		t.Fatal(err)
	}
	out := sb.String()
	if !strings.Contains(out, "theme      : nord") {
		t.Fatalf("expected theme resolution in output:\n%s", out)
	}
	if !strings.Contains(out, "seed       : 7") {
		t.Fatalf("expected seed in output:\n%s", out)
	}
}

func TestRunUnknownThemeFails(t *testing.T) {
	var sb strings.Builder
	err := Run(t.Context(), []string{".", "--theme", "missing"}, RunOptions{Stdout: &sb, ThemesDir: writeThemes(t)})
	if err == nil {
		t.Fatalf("expected an error for an unknown theme")
	}
}
