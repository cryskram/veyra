// Package theme defines the data-driven theme system. A theme exposes semantic
// color roles rather than renderer-specific values, so one style can pair with
// any theme without modification.
package theme

// Color is a semantic color expressed as a CSS-style hex string (e.g. "#7aa2f7").
type Color string

// ColorRole is a semantic visual role a theme fills. Renderers ask a theme for
// a role; they must never hard-code a theme name or palette.
type ColorRole string

const (
	Background ColorRole = "background"
	Foreground ColorRole = "foreground"
	Primary    ColorRole = "primary"
	Secondary  ColorRole = "secondary"
	Accent     ColorRole = "accent"
	Muted      ColorRole = "muted"
	Success    ColorRole = "success"
	Warning    ColorRole = "warning"
	Error      ColorRole = "error"
	Node       ColorRole = "node"
	Edge       ColorRole = "edge"
	Grid       ColorRole = "grid"
	Glow       ColorRole = "glow"
	Particle   ColorRole = "particle"
)

// GlowCfg describes global glow effect defaults.
type GlowCfg struct {
	Intensity float64 `yaml:"intensity,omitempty"`
	Radius    float64 `yaml:"radius,omitempty"`
}

// EdgesCfg describes edge rendering defaults.
type EdgesCfg struct {
	Opacity float64 `yaml:"opacity,omitempty"`
}

// NodesCfg describes node rendering defaults.
type NodesCfg struct {
	Saturation float64 `yaml:"saturation,omitempty"`
}

// ParticlesCfg describes particle rendering defaults.
type ParticlesCfg struct {
	Opacity float64 `yaml:"opacity,omitempty"`
}

// ThemeStyle holds non-color visual defaults. It mirrors the nested `visual:`
// block of a theme file and is coarse on purpose; it will evolve once styles
// exist.
type ThemeStyle struct {
	Background string       `yaml:"background,omitempty"` // background type, e.g. "solid"
	Glow       GlowCfg      `yaml:"glow,omitempty"`
	Edges      EdgesCfg     `yaml:"edges,omitempty"`
	Nodes      NodesCfg     `yaml:"nodes,omitempty"`
	Particles  ParticlesCfg `yaml:"particles,omitempty"`
}

// Theme is the interface exposed to styles and renderers.
type Theme interface {
	ID() string
	Name() string
	Color(role ColorRole) Color
	Style() ThemeStyle
}

// builtinTheme is the concrete implementation produced by the YAML loader.
type builtinTheme struct {
	id      string
	name    string
	palette map[ColorRole]Color
	style   ThemeStyle
}

func (t *builtinTheme) ID() string              { return t.id }
func (t *builtinTheme) Name() string            { return t.name }
func (t *builtinTheme) Color(r ColorRole) Color { return t.palette[r] }
func (t *builtinTheme) Style() ThemeStyle       { return t.style }
