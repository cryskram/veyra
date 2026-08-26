package theme

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// spec mirrors the theme YAML layout.
type spec struct {
	Name    string            `yaml:"name"`
	ID      string            `yaml:"id"`
	Palette map[string]string `yaml:"palette"`
	Visual  ThemeStyle        `yaml:"visual"`
}

// Parse decodes theme YAML bytes into a Theme.
func Parse(data []byte) (Theme, error) {
	var s spec
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("theme: parse: %w", err)
	}
	if s.Name == "" {
		return nil, fmt.Errorf("theme: missing name")
	}

	palette := make(map[ColorRole]Color, len(s.Palette))
	for role, hex := range s.Palette {
		if !validHex(hex) {
			return nil, fmt.Errorf("theme %q: role %q has invalid color %q", s.Name, role, hex)
		}
		palette[ColorRole(role)] = Color(hex)
	}

	return &builtinTheme{
		id:      s.ID,
		name:    s.Name,
		palette: palette,
		style:   s.Visual,
	}, nil
}

// Load reads and parses a single theme file.
func Load(path string) (Theme, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("theme: read %s: %w", path, err)
	}
	t, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("theme: load %s: %w", path, err)
	}
	return t, nil
}

// LoadAll loads every *.yaml theme file in a directory. Missing directories
// yield an empty slice (the caller decides what an empty set means).
func LoadAll(dir string) ([]Theme, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("theme: list %s: %w", dir, err)
	}

	var out []Theme
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		th, err := Load(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, th)
	}
	return out, nil
}

func validHex(c string) bool {
	if len(c) != 7 || c[0] != '#' {
		return false
	}
	for _, r := range c[1:] {
		switch {
		case r >= '0' && r <= '9':
		case r >= 'a' && r <= 'f':
		case r >= 'A' && r <= 'F':
		default:
			return false
		}
	}
	return true
}
