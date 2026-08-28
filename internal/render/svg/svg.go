// Package svg implements the SVG renderer: a deterministic emitter that writes
// a Scene as an SVG document. It is a parallel debug/inspection artifact of the
// PNG raster path (ADR-006); it is not a PNG intermediate.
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
	fmt.Fprintf(&buf, `  <rect width="100%%" height="100%%" fill="%s"/>`+"\n", hexColor(s.Background))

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
			fmt.Fprintf(&buf, `    <circle cx="%s" cy="%s" r="%s" fill="%s" opacity="%s"/>`+"\n",
				nf(c.Center.X), nf(c.Center.Y), nf(c.Radius), hexColor(c.Fill), nf(c.Opacity*fact))
		}
		fmt.Fprintf(&buf, `  </g>`+"\n")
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
