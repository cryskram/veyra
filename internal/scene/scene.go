// Package scene defines the renderer-independent Scene IR: graphical intent
// after composition, before any concrete raster/vector backend.
package scene

import (
	"fmt"
	"strconv"
)

// Color is a compact RGBA color.
type Color struct {
	R, G, B, A uint8
}

// RGBA builds an opaque color.
func RGBA(r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: 255} }

// ARGB builds a color with explicit alpha.
func ARGB(a, r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: a} }

// ParseHexColor parses a "#rrggbb" hex string into an opaque Color.
func ParseHexColor(s string) (Color, error) {
	if len(s) != 7 || s[0] != '#' {
		return Color{}, fmt.Errorf("scene: invalid color %q", s)
	}
	var c Color
	for i, off := range []int{1, 3, 5} {
		v, err := strconv.ParseUint(s[off:off+2], 16, 8)
		if err != nil {
			return Color{}, fmt.Errorf("scene: invalid color %q", s)
		}
		switch i {
		case 0:
			c.R = uint8(v)
		case 1:
			c.G = uint8(v)
		case 2:
			c.B = uint8(v)
		}
	}
	c.A = 255
	return c, nil
}

// Point is a 2D position in pixel space.
type Point struct {
	X, Y float64
}

// Circle is a filled disc. Fill is resolved by a style from theme roles; a
// renderer never sees a theme. A non-nil Glow adds an additive halo around
// the disc (color = Fill, radius/intensity from the style).
type Circle struct {
	Center  Point
	Radius  float64
	Fill    Color
	Opacity float64
	Glow    *Glow
}

// Glow describes an additive radial-falloff halo. Zero value means no halo.
type Glow struct {
	Radius    float64
	Intensity float64
}

// Line is a stroked segment.
type Line struct {
	From    Point
	To      Point
	Width   float64
	Stroke  Color
	Opacity float64
}

// Layer is a named, ordered container of graphical items. Renderers draw layers
// in slice order. The primitive set is deliberately closed: background fill,
// circles, and lines. New primitives are added when a consumer needs them.
type Layer struct {
	ID      string
	Kind    string
	Opacity float64
	Visible bool
	Circles []Circle
	Lines   []Line
}

// Gradient is a radial color gradient in pixel space. When non-nil it replaces
// the solid background: From at Center fades to To at Radius.
type Gradient struct {
	From   Color
	To     Color
	Center Point
	Radius float64
}

// Scene is the root of the scene IR. It carries the final pixel dimensions and
// background and a stack of layers. It contains no knowledge of any data source.
type Scene struct {
	Width      float64
	Height     float64
	Background Color
	Gradient   *Gradient // non-nil replaces Background
	Vignette   float64   // 0 = off; 0..1 darkening of the outer edge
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
