// Package svg implements the SVG renderer: a deterministic emitter that writes
// a Scene as an SVG document. It is a parallel debug/inspection artifact of the
// PNG raster path (ADR-006); it is not a PNG intermediate. Effects are mirrored
// with native SVG equivalents (radialGradient, halo circles), not feGaussianBlur,
// so the markup stays self-contained and byte-deterministic.
package svg

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/cryskram/veyra/internal/render"
	"github.com/cryskram/veyra/internal/scene"
)

// Renderer writes Scenes as SVG documents.
type Renderer struct{}

// ID and Name identify the renderer.
func (r *Renderer) ID() string   { return "svg" }
func (r *Renderer) Name() string { return "SVG" }

// Render encodes the scene and writes it to the output path.
func (r *Renderer) Render(_ context.Context, s *scene.Scene, options render.RenderOptions) (*render.RenderResult, error) {
	data, err := Encode(s)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(options.OutputPath, data, 0o644); err != nil {
		return nil, err
	}
	return &render.RenderResult{OutputPath: options.OutputPath}, nil
}

// Encode renders the scene as an SVG document. Float values use fixed
// three-decimal formatting so output is byte-identical across platforms.
func Encode(s *scene.Scene) ([]byte, error) {
	if s == nil {
		return nil, fmt.Errorf("svg: nil scene")
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s">`+"\n",
		nf(s.Width), nf(s.Height), nf(s.Width), nf(s.Height))

	// Background: radial gradient when set, else solid.
	if g := s.Gradient; g != nil && g.Radius > 0 {
		bgID := "veyra-bg"
		fmt.Fprintf(&buf, `  <defs>`+"\n")
		fmt.Fprintf(&buf, `    <radialGradient id="%s" cx="%s" cy="%s" r="%s">`+"\n",
			bgID, nf(g.Center.X), nf(g.Center.Y), nf(g.Radius))
		fmt.Fprintf(&buf, `      <stop offset="0" stop-color="%s"/>`+"\n", hexColor(g.From))
		fmt.Fprintf(&buf, `      <stop offset="1" stop-color="%s"/>`+"\n", hexColor(g.To))
		fmt.Fprintf(&buf, `    </radialGradient>`+"\n")
		fmt.Fprintf(&buf, `  </defs>`+"\n")
		fmt.Fprintf(&buf, `  <rect width="100%%" height="100%%" fill="url(#%s)"/>`+"\n", bgID)
	} else {
		fmt.Fprintf(&buf, `  <rect width="100%%" height="100%%" fill="%s"/>`+"\n", hexColor(s.Background))
	}

	for _, layer := range s.Layers {
		if !layer.Visible {
			continue
		}
		// Zero layer opacity means unset (fully opaque); otherwise it scales
		// every item, matching the raster renderer.
		fact := layer.Opacity
		if fact == 0 {
			fact = 1
		}
		fmt.Fprintf(&buf, `  <g id="%s">`+"\n", layer.ID)
		for _, l := range layer.Lines {
			fmt.Fprintf(&buf, `    <line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="%s" opacity="%s"/>`+"\n",
				nf(l.From.X), nf(l.From.Y), nf(l.To.X), nf(l.To.Y), hexColor(l.Stroke), nf(l.Width), nf(l.Opacity*fact))
		}
		for _, c := range layer.Circles {
			// Glow is approximated with a larger, low-opacity halo circle so
			// the markup stays byte-deterministic (no feGaussianBlur filters).
			if c.Glow != nil && c.Glow.Radius > 0 {
				fmt.Fprintf(&buf, `    <circle cx="%s" cy="%s" r="%s" fill="%s" opacity="%s"/>`+"\n",
					nf(c.Center.X), nf(c.Center.Y), nf(c.Radius+c.Glow.Radius*0.35),
					hexColor(c.Fill), nf(0.15*c.Glow.Intensity*fact))
			}
			fmt.Fprintf(&buf, `    <circle cx="%s" cy="%s" r="%s" fill="%s" opacity="%s"/>`+"\n",
				nf(c.Center.X), nf(c.Center.Y), nf(c.Radius), hexColor(c.Fill), nf(c.Opacity*fact))
		}
		fmt.Fprintf(&buf, `  </g>`+"\n")
	}

	// Vignette: a radial overlay darkening the outer edge.
	if s.Vignette > 0 {
		fmt.Fprintf(&buf, `  <defs>`+"\n")
		fmt.Fprintf(&buf, `    <radialGradient id="veyra-vi" cx="0.5" cy="0.5" r="0.7">`+"\n")
		fmt.Fprintf(&buf, `      <stop offset="0.55" stop-color="rgba(0,0,0,0)"/>`+"\n")
		fmt.Fprintf(&buf, `      <stop offset="1" stop-color="rgba(0,0,0,%s)"/>`+"\n", nf(s.Vignette))
		fmt.Fprintf(&buf, `    </radialGradient>`+"\n")
		fmt.Fprintf(&buf, `  </defs>`+"\n")
		fmt.Fprintf(&buf, `  <rect width="100%%" height="100%%" fill="url(#veyra-vi)"/>`+"\n")
	}

	buf.WriteString(`</svg>` + "\n")
	return buf.Bytes(), nil
}

// nf formats a float with fixed three decimals, deterministically.
func nf(v float64) string {
	return strconv.FormatFloat(v, 'f', 3, 64)
}

// hexColor renders a color as "#rrggbb".
func hexColor(c scene.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}
