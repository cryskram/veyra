// Package config centralizes project configuration: defaults, the .veyra.yaml
// file, and CLI-flag overrides (defaults < file < flags).
package config

// Visual selects the style and layout.
type Visual struct {
	Style  string `yaml:"style,omitempty"`
	Layout string `yaml:"layout,omitempty"`
}

// Canvas is the output canvas size in pixels.
type Canvas struct {
	Width  int `yaml:"width,omitempty"`
	Height int `yaml:"height,omitempty"`
}

// Effects holds coarse global effect intensities.
type Effects struct {
	Glow      float64 `yaml:"glow,omitempty"`
	Particles float64 `yaml:"particles,omitempty"`
	Noise     float64 `yaml:"noise,omitempty"`
	Vignette  float64 `yaml:"vignette,omitempty"`
}

// Config is the effective runtime configuration.
type Config struct {
	Source  string  `yaml:"source,omitempty"`
	Visual  Visual  `yaml:"visual,omitempty"`
	Theme   string  `yaml:"theme,omitempty"`
	Canvas  Canvas  `yaml:"canvas,omitempty"`
	Seed    int64   `yaml:"seed,omitempty"`
	Effects Effects `yaml:"effects,omitempty"`
}

// Default returns the built-in default configuration.
func Default() Config {
	return Config{
		Source: "auto",
		Visual: Visual{
			Style:  "constellation",
			Layout: "radial",
		},
		Theme: "tokyo-night",
		Canvas: Canvas{
			Width:  1920,
			Height: 1080,
		},
		Effects: Effects{
			Glow:      0.8,
			Particles: 0.35,
			Noise:     0.15,
			Vignette:  0.4,
		},
	}
}

// Merge overlays the non-zero fields of file onto base and returns the result.
// It implements the "defaults < file" precedence step: a file that only sets
// one key must not zero the other defaults. Flag overrides are applied after
// this by Overrides.Apply.
func Merge(base, file Config) Config {
	if file.Source != "" {
		base.Source = file.Source
	}
	if file.Visual.Style != "" {
		base.Visual.Style = file.Visual.Style
	}
	if file.Visual.Layout != "" {
		base.Visual.Layout = file.Visual.Layout
	}
	if file.Theme != "" {
		base.Theme = file.Theme
	}
	if file.Canvas.Width > 0 {
		base.Canvas.Width = file.Canvas.Width
	}
	if file.Canvas.Height > 0 {
		base.Canvas.Height = file.Canvas.Height
	}
	if file.Seed != 0 {
		base.Seed = file.Seed
	}
	if file.Effects.Glow != 0 {
		base.Effects.Glow = file.Effects.Glow
	}
	if file.Effects.Particles != 0 {
		base.Effects.Particles = file.Effects.Particles
	}
	if file.Effects.Noise != 0 {
		base.Effects.Noise = file.Effects.Noise
	}
	if file.Effects.Vignette != 0 {
		base.Effects.Vignette = file.Effects.Vignette
	}
	return base
}

// Overrides carries the explicitly-set CLI flag values. Only non-nil fields
// are applied, so unset flags never clobber file or default values.
type Overrides struct {
	Source *string
	Style  *string
	Layout *string
	Theme  *string
	Width  *int
	Height *int
	Seed   *int64
}

// Apply writes each non-nil override into the config.
func (o Overrides) Apply(c *Config) {
	if o.Source != nil {
		c.Source = *o.Source
	}
	if o.Style != nil {
		c.Visual.Style = *o.Style
	}
	if o.Layout != nil {
		c.Visual.Layout = *o.Layout
	}
	if o.Theme != nil {
		c.Theme = *o.Theme
	}
	if o.Width != nil {
		c.Canvas.Width = *o.Width
	}
	if o.Height != nil {
		c.Canvas.Height = *o.Height
	}
	if o.Seed != nil {
		c.Seed = *o.Seed
	}
}
