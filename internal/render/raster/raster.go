// Package raster implements the deterministic PNG renderer: an in-house
// rasterizer for the closed primitive set (background fill, circles, lines)
// writing via stdlib image/png. It is the Phase-1 PNG backend (ADR-006); a
// library rasterizer is reconsidered in Phase 2 with benchmark evidence.
package raster

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"

	"github.com/cryskram/veyra/internal/render"
	"github.com/cryskram/veyra/internal/scene"
)

// Renderer writes Scenes as PNG images.
type Renderer struct{}

// ID and Name identify the renderer.
func (r *Renderer) ID() string   { return "png" }
func (r *Renderer) Name() string { return "PNG" }

// Render rasterizes the scene and writes a PNG to the output path.
func (r *Renderer) Render(ctx context.Context, s *scene.Scene, options render.RenderOptions) (*render.RenderResult, error) {
	img, err := Draw(s)
	if err != nil {
		return nil, err
	}
	f, err := os.Create(options.OutputPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		return nil, err
	}
	return &render.RenderResult{OutputPath: options.OutputPath}, nil
}

// Draw rasterizes the scene into an RGBA image. Pixel math is deterministic
// (integer bboxes, coverage from distance), so output is byte-identical across
// runs and platforms.
func Draw(s *scene.Scene) (*image.RGBA, error) {
	if s == nil {
		return nil, fmt.Errorf("raster: nil scene")
	}
	w := int(math.Round(s.Width))
	h := int(math.Round(s.Height))
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("raster: invalid scene size %dx%d", w, h)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRect(img, 0, 0, w, h, s.Background)

	// Rasterize layers. A zero layer opacity means unset (fully opaque).
	for _, layer := range s.Layers {
		if !layer.Visible {
			continue
		}
		op := layer.Opacity
		if op == 0 {
			op = 1
		}
		for _, l := range layer.Lines {
			opa := l.Opacity * op
			drawLine(img, l.From, l.To, l.Width, l.Stroke, opa)
		}
		for _, c := range layer.Circles {
			opa := c.Opacity * op
			drawCircle(img, c.Center, c.Radius, c.Fill, opa)
		}
	}
	return img, nil
}

// fillRect paints an opaque/alpha region.
func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c scene.Color) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			img.SetRGBA(x, y, color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A})
		}
	}
}

// drawCircle blends a filled disc with soft edges derived from coverage.
func drawCircle(img *image.RGBA, c scene.Point, r float64, fill scene.Color, opacity float64) {
	if r <= 0 {
		return
	}
	x0 := int(math.Floor(c.X - r))
	x1 := int(math.Ceil(c.X + r))
	y0 := int(math.Floor(c.Y - r))
	y1 := int(math.Ceil(c.Y + r))
	b := img.Bounds()
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if x < b.Min.X || x >= b.Max.X || y < b.Min.Y || y >= b.Max.Y {
				continue
			}
			dist := math.Hypot(float64(x)+0.5-c.X, float64(y)+0.5-c.Y)
			cov := r - dist + 0.5
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			blend(img, x, y, fill, cov*opacity)
		}
	}
}

// drawLine blends a thick segment between two points.
func drawLine(img *image.RGBA, a, b scene.Point, width float64, stroke scene.Color, opacity float64) {
	half := width / 2
	if half <= 0 {
		half = 0.5
	}
	minX := int(math.Floor(math.Min(a.X, b.X) - half))
	maxX := int(math.Ceil(math.Max(a.X, b.X) + half))
	minY := int(math.Floor(math.Min(a.Y, b.Y) - half))
	maxY := int(math.Ceil(math.Max(a.Y, b.Y) + half))
	br := img.Bounds()
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if x < br.Min.X || x >= br.Max.X || y < br.Min.Y || y >= br.Max.Y {
				continue
			}
			px := float64(x) + 0.5
			py := float64(y) + 0.5
			d := segDist(px, py, a.X, a.Y, b.X, b.Y)
			cov := half - d + 0.5
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			blend(img, x, y, stroke, cov*opacity)
		}
	}
}

// segDist returns the distance from point p to segment (a,b).
func segDist(px, py, ax, ay, bx, by float64) float64 {
	dx := bx - ax
	dy := by - ay
	// Degenerate segment: distance to the single point.
	if dx == 0 && dy == 0 {
		return math.Hypot(px-ax, py-ay)
	}
	t := ((px-ax)*dx + (py-ay)*dy) / (dx*dx + dy*dy)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

// blend alpha-over composites src (with alpha a in [0,1]) onto the pixel.
func blend(img *image.RGBA, x, y int, src scene.Color, a float64) {
	if a <= 0 {
		return
	}
	if a > 1 {
		a = 1
	}
	dst := img.RGBAAt(x, y)
	sa := float64(src.A) / 255 * a
	da := float64(dst.A) / 255
	oa := sa + da*(1-sa)
	if oa <= 0 {
		return
	}
	img.SetRGBA(x, y, color.RGBA{
		R: uint8((float64(src.R)*sa + float64(dst.R)*da*(1-sa)) / oa),
		G: uint8((float64(src.G)*sa + float64(dst.G)*da*(1-sa)) / oa),
		B: uint8((float64(src.B)*sa + float64(dst.B)*da*(1-sa)) / oa),
		A: uint8(oa * 255),
	})
}
