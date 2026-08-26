// Package scene defines the renderer-independent Scene IR: graphical intent
// after composition, before any concrete raster/vector backend.
package scene

// Color is a compact RGBA color.
type Color struct {
	R, G, B, A uint8
}

// RGBA builds an opaque color.
func RGBA(r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: 255} }

// ARGB builds a color with explicit alpha.
func ARGB(a, r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: a} }

// Layer is a named, ordered container of graphical items. Renderers draw layers
// in slice order.
type Layer struct {
	ID      string
	Kind    string
	Opacity float64
	Visible bool
}

// Scene is the root of the scene IR. It carries dimensions and background and
// a stack of layers. It contains no knowledge of any data source.
type Scene struct {
	Width      float64
	Height     float64
	Background Color
	Layers     []Layer
}

// New returns an empty scene with the given dimensions.
func New(width, height float64, background Color) *Scene {
	return &Scene{Width: width, Height: height, Background: background}
}

// AddLayer appends a layer and returns it.
func (s *Scene) AddLayer(l Layer) *Scene {
	s.Layers = append(s.Layers, l)
	return s
}
