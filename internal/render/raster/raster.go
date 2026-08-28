// Package raster implements the deterministic PNG renderer: an in-house
// rasterizer for the closed primitive set (background fill, circles, lines)
// plus the Phase-2 effects (radial gradient, per-node additive glow, vignette).
// It writes via stdlib image/png. A library rasterizer is reconsidered only at
// the ADR-008 gate (4K budget or curve/label consumers).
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

// Draw rasterizes the scene into an RGBA image as an explicit sequence of
// deterministic passes: background (solid or gradient) -> glows -> layers ->
// vignette. Pixel math uses integer bboxes and distance-based coverage, so
// output is byte-identical across runs and platforms.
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

	drawBackground(img, s)
	drawGlow(img, s)
	drawLayers(img, s)
	applyVignette(img, s)
	return img, nil
}

// drawBackground fills the canvas: a radial gradient when set, else solid.
func drawBackground(img *image.RGBA, s *scene.Scene) {
	if g := s.Gradient; g != nil && g.Radius > 0 {
		b := img.Bounds()
		cx, cy := g.Center.X, g.Center.Y
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
				t := d / g.Radius
				if t > 1 {
					t = 1
				}
				img.SetRGBA(x, y, lerpColor(g.From, g.To, t))
			}
		}
		return
	}
	fillRect(img, img.Bounds(), s.Background)
}

// drawGlow draws additive radial-falloff halos for every glowing circle,
// before the layers pass so node discs cover their halo centers.
func drawGlow(img *image.RGBA, s *scene.Scene) {
	for _, layer := range s.Layers {
		if !layer.Visible {
			continue
		}
		for i := range layer.Circles {
			c := layer.Circles[i]
			if c.Glow == nil || c.Glow.Radius <= 0 {
				continue
			}
			drawHalo(img, c)
		}
	}
}

// drawHalo additively blends a smooth falloff around a circle. The formula
// a/(1+(d/rg)^2) avoids exp and is fully deterministic.
func drawHalo(img *image.RGBA, c scene.Circle) {
	g := c.Glow
	rg := g.Radius
	x0 := int(math.Floor(c.Center.X - rg))
	x1 := int(math.Ceil(c.Center.X + rg))
	y0 := int(math.Floor(c.Center.Y - rg))
	y1 := int(math.Ceil(c.Center.Y + rg))
	b := img.Bounds()
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if x < b.Min.X || x >= b.Max.X || y < b.Min.Y || y >= b.Max.Y {
				continue
			}
			d := math.Hypot(float64(x)+0.5-c.Center.X, float64(y)+0.5-c.Center.Y)
			rel := d / rg
			a := g.Intensity / (1 + rel*rel)
			if a <= 0.003 {
				continue
			}
			blendAdd(img, x, y, c.Fill, a)
		}
	}
}

// drawLayers composites layers in order; a zero layer opacity is unset (1).
func drawLayers(img *image.RGBA, s *scene.Scene) {
	for _, layer := range s.Layers {
		if !layer.Visible {
			continue
		}
		op := layer.Opacity
		if op == 0 {
			op = 1
		}
		for _, l := range layer.Lines {
			drawLine(img, l.From, l.To, l.Width, l.Stroke, l.Opacity*op)
		}
		for _, c := range layer.Circles {
			drawCircle(img, c.Center, c.Radius, c.Fill, c.Opacity*op)
		}
	}
}

// applyVignette darkens the outer edge of the canvas radially.
func applyVignette(img *image.RGBA, s *scene.Scene) {
	v := s.Vignette
	if v <= 0 {
		return
	}
	b := img.Bounds()
	halfW := float64(b.Dx()) / 2
	halfH := float64(b.Dy()) / 2
	cx := float64(b.Min.X) + halfW
	cy := float64(b.Min.Y) + halfH
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			nd := math.Hypot((float64(x)+0.5-cx)/halfW, (float64(y)+0.5-cy)/halfH)
			f := 1 - v*smoothstep(0.55, 1.0, nd)
			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(c.R) * f),
				G: uint8(float64(c.G) * f),
				B: uint8(float64(c.B) * f),
				A: c.A,
			})
		}
	}
}

// smoothstep is the classic hermite smooth interpolation between e0 and e1.
func smoothstep(e0, e1, x float64) float64 {
	t := (x - e0) / (e1 - e0)
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

// lerpColor linearly interpolates between two opaque colors.
func lerpColor(a, b scene.Color, t float64) color.RGBA {
	return color.RGBA{
		R: uint8(math.Round(float64(a.R) + (float64(b.R)-float64(a.R))*t)),
		G: uint8(math.Round(float64(a.G) + (float64(b.G)-float64(a.G))*t)),
		B: uint8(math.Round(float64(a.B) + (float64(b.B)-float64(a.B))*t)),
		A: 255,
	}
}

// fillRect paints a region.
func fillRect(img *image.RGBA, r image.Rectangle, c scene.Color) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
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

// blendAdd saturating-add composites src (with alpha a in [0,1]) onto the
// pixel, used for additive glow halos.
func blendAdd(img *image.RGBA, x, y int, src scene.Color, a float64) {
	dst := img.RGBAAt(x, y)
	r := float64(dst.R) + float64(src.R)*a
	g := float64(dst.G) + float64(src.G)*a
	b := float64(dst.B) + float64(src.B)*a
	img.SetRGBA(x, y, color.RGBA{
		R: sat8(r),
		G: sat8(g),
		B: sat8(b),
		A: dst.A,
	})
}

func sat8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
