package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	c := Default()
	if c.Visual.Style != "constellation" || c.Theme != "tokyo-night" {
		t.Fatalf("unexpected defaults: %+v", c.Visual)
	}
	if c.Canvas.Width != 1920 || c.Canvas.Height != 1080 {
		t.Fatalf("unexpected canvas defaults")
	}
}

func TestApplyOverrides(t *testing.T) {
	c := Default()
	seed := int64(12345)
	theme := "nord"
	ov := Overrides{Seed: &seed, Theme: &theme}
	ov.Apply(&c)

	if c.Seed != 12345 || c.Theme != "nord" {
		t.Fatalf("overrides not applied: %+v", c)
	}
	// Unset fields must be unchanged.
	if c.Visual.Style != "constellation" {
		t.Fatalf("unset override clobbered a default")
	}
}

func TestMergePreservesDefaults(t *testing.T) {
	// A file that only sets seed must keep the defaults for everything else.
	file := Config{Seed: 99}
	got := Merge(Default(), file)
	if got.Seed != 99 {
		t.Fatalf("seed not merged")
	}
	if got.Visual.Style != "constellation" || got.Theme != "tokyo-night" || got.Canvas.Width != 1920 {
		t.Fatalf("defaults lost in merge: %+v", got)
	}
}

func TestMergeOverridesDefaults(t *testing.T) {
	file := Config{Theme: "nord", Canvas: Canvas{Width: 2560, Height: 1440}}
	got := Merge(Default(), file)
	if got.Theme != "nord" || got.Canvas.Width != 2560 || got.Canvas.Height != 1440 {
		t.Fatalf("file values did not override defaults: %+v", got)
	}
}

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".veyra.yaml")
	if err := os.WriteFile(path, []byte("theme: nord\nseed: 99\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	c, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.Theme != "nord" || c.Seed != 99 {
		t.Fatalf("unexpected loaded config: %+v", c)
	}
	// Unset keys fall back to zero values, not defaults; merging is the
	// caller's precedence rule.
	if c.Canvas.Width != 0 {
		t.Fatalf("expected zero value for unset key")
	}
}

func TestLoadFileMissing(t *testing.T) {
	if _, err := LoadFile(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
		t.Fatalf("expected an error for a missing file")
	}
}
