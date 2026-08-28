package svg

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/cryskram/veyra/internal/render"
	"github.com/cryskram/veyra/internal/scene"
)

func sampleScene() *scene.Scene {
	s := scene.New(32, 24, scene.RGBA(26, 27, 38))
	s.AddLayer(scene.Layer{ID: "edges", Kind: "lines", Visible: true, Lines: []scene.Line{
		{From: scene.Point{X: 1, Y: 2}, To: scene.Point{X: 30, Y: 22}, Width: 1.5, Stroke: scene.RGBA(86, 95, 137), Opacity: 0.45},
	}})
	s.AddLayer(scene.Layer{ID: "nodes", Kind: "circles", Visible: true, Circles: []scene.Circle{
		{Center: scene.Point{X: 16, Y: 12}, Radius: 3.25, Fill: scene.RGBA(122, 162, 247), Opacity: 1},
	}})
	return s
}

func TestEncodeDeterministic(t *testing.T) {
	a, err := Encode(sampleScene())
	if err != nil {
		t.Fatal(err)
	}
	b, err := Encode(sampleScene())
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatalf("svg encode is not deterministic")
	}
}

func TestEncodeShape(t *testing.T) {
	out, err := Encode(sampleScene())
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		`<svg xmlns="http://www.w3.org/2000/svg"`,
		`<rect width="100%" height="100%" fill="#1a1b26"/>`,
		`<line x1="1.000" y1="2.000" x2="30.000" y2="22.000" stroke="#565f89" stroke-width="1.500" opacity="0.450"/>`,
		`<circle cx="16.000" cy="12.000" r="3.250" fill="#7aa2f7" opacity="1.000"/>`,
		`</svg>`,
	} {
		if !contains(s, want) {
			t.Fatalf("expected %q in output:\n%s", want, s)
		}
	}
}

func TestRenderWritesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.svg")
	r := &Renderer{}
	res, err := r.Render(context.Background(), sampleScene(), render.RenderOptions{OutputPath: path})
	if err != nil {
		t.Fatal(err)
	}
	if res.OutputPath != path {
		t.Fatalf("unexpected result path %q", res.OutputPath)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 || data[0] != '<' {
		t.Fatalf("expected svg content")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
