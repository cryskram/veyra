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
