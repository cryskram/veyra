package theme

import (
	"testing"

	"github.com/cryskram/veyra/internal/registry"
)

const tokyoNightYAML = `
name: Tokyo Night
id: tokyo-night
palette:
  background: "#1a1b26"
  foreground: "#c0caf5"
  primary: "#7aa2f7"
  secondary: "#bb9af7"
  accent: "#7dcfff"
  muted: "#565f89"
  error: "#f7768e"
visual:
  background: solid
  glow:
    intensity: 0.8
    radius: 24
  edges:
    opacity: 0.45
  particles:
    opacity: 0.5
`

func TestParseTheme(t *testing.T) {
	th, err := Parse([]byte(tokyoNightYAML))
	if err != nil {
		t.Fatal(err)
	}
	if th.ID() != "tokyo-night" {
		t.Fatalf("unexpected ID %q", th.ID())
	}
	if th.Color(Primary) != "#7aa2f7" {
		t.Fatalf("unexpected primary color %q", th.Color(Primary))
	}
	if th.Style().Glow.Intensity != 0.8 {
		t.Fatalf("unexpected glow intensity %v", th.Style().Glow.Intensity)
	}
}

func TestParseMissingName(t *testing.T) {
	if _, err := Parse([]byte("palette:\n  primary: \"#fff\"")); err == nil {
		t.Fatalf("expected an error for a theme with no name")
	}
}

func TestParseInvalidColor(t *testing.T) {
	bad := "name: x\npalette:\n  primary: \"not-a-color\"\n"
	if _, err := Parse([]byte(bad)); err == nil {
		t.Fatalf("expected an error for an invalid color")
	}
}

func TestRegistryDeterministic(t *testing.T) {
	r := registry.New[Theme]()
	thA, _ := Parse([]byte("name: A\nid: b\n"))
	thB, _ := Parse([]byte("name: B\nid: a\n"))
	if err := r.Register(thA); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(thB); err != nil {
		t.Fatal(err)
	}

	list := r.List()
	if len(list) != 2 || list[0].ID() != "a" || list[1].ID() != "b" {
		t.Fatalf("expected sorted [a b], got %+v", list)
	}

	if err := r.Register(thA); err == nil {
		t.Fatalf("expected duplicate registration to error")
	}
}
