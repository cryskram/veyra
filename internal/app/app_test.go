package app

import (
	"image/png"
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
	must("tokyo-night.yaml", "name: Tokyo Night\nid: tokyo-night\npalette:\n  background: \"#1a1b26\"\n  primary: \"#7aa2f7\"\n  node: \"#7aa2f7\"\n  edge: \"#565f89\"\n")
	must("nord.yaml", "name: Nord\nid: nord\npalette:\n  background: \"#2e3440\"\n  primary: \"#88c0d0\"\n  node: \"#88c0d0\"\n  edge: \"#4c566a\"\n")
	return dir
}

func writeProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	must := func(rel, body string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must("main.go", "package main\n")
	must("src/engine.go", "package src\n")
	must("src/util/helper.go", "package util\n")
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

func TestRunNoPathFails(t *testing.T) {
	var sb strings.Builder
	err := Run(t.Context(), nil, RunOptions{Stdout: &sb, ThemesDir: writeThemes(t)})
	if err == nil {
		t.Fatalf("expected an error when no path is given")
	}
}

func TestRunPipelineProducesPNG(t *testing.T) {
	proj := writeProject(t)
	out := filepath.Join(t.TempDir(), "out.png")
	var sb strings.Builder
	err := Run(t.Context(), []string{proj, "--output", out, "--theme", "nord", "--seed", "7"},
		RunOptions{Stdout: &sb, ThemesDir: writeThemes(t)})
	if err != nil {
		t.Fatal(err)
	}
	text := sb.String()
	for _, want := range []string{"style      : constellation", "theme      : nord", "seed       : 7", "output     : " + out} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected %q in output:\n%s", want, text)
		}
	}

	f, err := os.Open(out)
	if err != nil {
		t.Fatalf("expected output file: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("output is not a valid PNG: %v", err)
	}
	if img.Bounds().Dx() != 1920 || img.Bounds().Dy() != 1080 {
		t.Fatalf("unexpected canvas: %v", img.Bounds())
	}
}

func TestRunPipeline4K(t *testing.T) {
	proj := writeProject(t)
	out := filepath.Join(t.TempDir(), "4k.png")
	var sb strings.Builder
	err := Run(t.Context(), []string{proj, "--output", out, "--size", "3840x2160", "--seed", "1"},
		RunOptions{Stdout: &sb, ThemesDir: writeThemes(t)})
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatalf("expected 4K output file: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("4K output is not a valid PNG: %v", err)
	}
	if img.Bounds().Dx() != 3840 || img.Bounds().Dy() != 2160 {
		t.Fatalf("unexpected 4K canvas: %v", img.Bounds())
	}
}

func TestRunPipelineProducesSVG(t *testing.T) {
	proj := writeProject(t)
	out := filepath.Join(t.TempDir(), "debug.svg")
	var sb strings.Builder
	err := Run(t.Context(), []string{proj, "--output", out}, RunOptions{Stdout: &sb, ThemesDir: writeThemes(t)})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 || data[0] != '<' {
		t.Fatalf("expected svg content, got %d bytes", len(data))
	}
}

func TestRunUnknownThemeFails(t *testing.T) {
	var sb strings.Builder
	err := Run(t.Context(), []string{".", "--theme", "missing"}, RunOptions{Stdout: &sb, ThemesDir: writeThemes(t)})
	if err == nil {
		t.Fatalf("expected an error for an unknown theme")
	}
}

func TestRunUnknownStyleFails(t *testing.T) {
	proj := writeProject(t)
	var sb strings.Builder
	err := Run(t.Context(), []string{proj, "--style", "nope"}, RunOptions{Stdout: &sb, ThemesDir: writeThemes(t)})
	if err == nil {
		t.Fatalf("expected an error for an unknown style")
	}
	if !strings.Contains(err.Error(), "style") {
		t.Fatalf("expected error to mention style, got %v", err)
	}
}

func TestRunUnknownOutputExtFails(t *testing.T) {
	proj := writeProject(t)
	var sb strings.Builder
	err := Run(t.Context(), []string{proj, "--output", "out.bmp"}, RunOptions{Stdout: &sb, ThemesDir: writeThemes(t)})
	if err == nil {
		t.Fatalf("expected an error for an unsupported extension")
	}
}
