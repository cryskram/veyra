package raster

import (
	"bytes"
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/cryskram/veyra/internal/render"
	"github.com/cryskram/veyra/internal/scene"
)

func bigScene() *scene.Scene {
	s := scene.New(64, 48, scene.RGBA(26, 27, 38))
	s.AddLayer(scene.Layer{ID: "nodes", Kind: "circles", Visible: true, Circles: []scene.Circle{
		{Center: scene.Point{X: 32, Y: 24}, Radius: 8, Fill: scene.RGBA(122, 162, 247), Opacity: 1},
	}})
	return s
}

func TestDrawDeterministic(t *testing.T) {
	a, err := Draw(bigScene())
	if err != nil {
		t.Fatal(err)
	}
	b, err := Draw(bigScene())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Pix, b.Pix) {
		t.Fatalf("raster output is not deterministic")
	}
}

func TestDrawBackgroundAndContent(t *testing.T) {
	img, err := Draw(bigScene())
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	// Corners must be background, not the node fill.
	corner := img.RGBAAt(b.Min.X, b.Min.Y)
	if corner.R != 26 || corner.G != 27 || corner.B != 38 {
		t.Fatalf("corner is not background: %+v", corner)
	}
	// The circle center must differ from the background.
	center := img.RGBAAt(32, 24)
	if center == corner {
		t.Fatalf("center pixel is background; circle not drawn")
	}
}

func TestRenderWritesPNG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.png")
	r := &Renderer{}
	res, err := r.Render(context.Background(), bigScene(), render.RenderOptions{OutputPath: path})
	if err != nil {
		t.Fatal(err)
	}
	if res.OutputPath != path {
		t.Fatalf("unexpected result path")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("output is not a valid PNG: %v", err)
	}
	if img.Bounds().Dx() != 64 || img.Bounds().Dy() != 48 {
		t.Fatalf("unexpected image size: %v", img.Bounds())
	}
}

func TestGradientBackground(t *testing.T) {
	s := scene.New(64, 48, scene.RGBA(0, 0, 0))
	s.Gradient = &scene.Gradient{
		From:   scene.RGBA(255, 255, 255),
		To:     scene.RGBA(0, 0, 0),
		Center: scene.Point{X: 0, Y: 0},
		Radius: 64,
	}
	img, err := Draw(s)
	if err != nil {
		t.Fatal(err)
	}
	near := img.RGBAAt(0, 0)
	far := img.RGBAAt(63, 47)
	if near.R < 200 {
		t.Fatalf("expected near center to be light, got %+v", near)
	}
	if far.R > 60 {
		t.Fatalf("expected far corner to be dark, got %+v", far)
	}
}

func TestGlowBrightensCenter(t *testing.T) {
	plain := func() *scene.Scene {
		s := scene.New(64, 48, scene.RGBA(10, 10, 10))
		s.AddLayer(scene.Layer{ID: "n", Visible: true, Circles: []scene.Circle{
			{Center: scene.Point{X: 32, Y: 24}, Radius: 4, Fill: scene.RGBA(100, 100, 100), Opacity: 1},
		}})
		return s
	}
	a, _ := Draw(plain())
	glowing := plain()
	glowing.Layers[0].Circles[0].Glow = &scene.Glow{Radius: 12, Intensity: 0.8}
	b, _ := Draw(glowing)

	// The halo is drawn BEHIND the opaque disc, so the disc center is
	// unchanged and the glow appears as a bright ring between r=4 and r=12.
	centerA := a.RGBAAt(32, 24)
	centerB := b.RGBAAt(32, 24)
	if centerA != centerB {
		t.Fatalf("opaque disc center must be unchanged by glow: %+v vs %+v", centerA, centerB)
	}
	haloA := a.RGBAAt(39, 24) // 7px out: inside the glow radius, outside the disc
	haloB := b.RGBAAt(39, 24)
	if haloB.R <= haloA.R+20 {
		t.Fatalf("halo region was not brightened: %+v vs %+v", haloA, haloB)
	}
}

func TestVignetteDarkensCorners(t *testing.T) {
	mk := func(v float64) *scene.Scene {
		s := scene.New(64, 48, scene.RGBA(128, 128, 128))
		s.Vignette = v
		return s
	}
	a, _ := Draw(mk(0))
	b, _ := Draw(mk(0.8))
	ca := a.RGBAAt(0, 0)
	cb := b.RGBAAt(0, 0)
	if cb.R >= ca.R {
		t.Fatalf("vignette did not darken the corner: %+v vs %+v", ca, cb)
	}
	if a.RGBAAt(32, 24) != b.RGBAAt(32, 24) {
		t.Fatalf("vignette should leave the center untouched")
	}
}

func TestDraw4K(t *testing.T) {
	s := scene.New(3840, 2160, scene.RGBA(1, 2, 3))
	s.AddLayer(scene.Layer{ID: "n", Visible: true, Circles: []scene.Circle{
		{Center: scene.Point{X: 1920, Y: 1080}, Radius: 20, Fill: scene.RGBA(200, 100, 50), Opacity: 1},
	}})
	img, err := Draw(s)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 3840 || img.Bounds().Dy() != 2160 {
		t.Fatalf("unexpected 4K size: %v", img.Bounds())
	}
}

func BenchmarkRaster4K(b *testing.B) {
	s := scene.New(3840, 2160, scene.RGBA(1, 2, 3))
	s.Vignette = 0.4
	s.AddLayer(scene.Layer{ID: "stars", Visible: true, Circles: makeStars(2000, 3840, 2160)})
	s.AddLayer(scene.Layer{ID: "n", Visible: true, Circles: []scene.Circle{
		{Center: scene.Point{X: 1920, Y: 1080}, Radius: 20, Fill: scene.RGBA(200, 100, 50), Opacity: 1,
			Glow: &scene.Glow{Radius: 40, Intensity: 0.8}},
	}})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Draw(s); err != nil {
			b.Fatal(err)
		}
	}
}

func makeStars(n, w, h int) []scene.Circle {
	out := make([]scene.Circle, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, scene.Circle{
			Center: scene.Point{X: float64(i * 7 % w), Y: float64(i * 13 % h)},
			Radius: 1,
			Fill:   scene.RGBA(200, 200, 200),
		})
	}
	return out
}
