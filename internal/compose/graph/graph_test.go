package graph

import (
	"context"
	"testing"

	"github.com/cryskram/veyra/internal/compose"
	"github.com/cryskram/veyra/internal/layout"
	"github.com/cryskram/veyra/internal/model"
	"github.com/cryskram/veyra/internal/theme"
)

func tokyoNight(t *testing.T) theme.Theme {
	t.Helper()
	th, err := theme.Parse([]byte(`
name: Tokyo Night
id: tokyo-night
palette:
  background: "#1a1b26"
  primary: "#7aa2f7"
  node: "#7aa2f7"
  edge: "#565f89"
visual:
  edges:
    opacity: 0.45
`))
	if err != nil {
		t.Fatal(err)
	}
	return th
}

func testLayout() *layout.LayoutResult {
	pos := func(x, y float64) layout.Point { return layout.Point{X: x, Y: y} }
	return &layout.LayoutResult{Positions: map[model.EntityID]layout.Point{
		".":        pos(0.5, 0.5),
		"src":      pos(0.3, 0.7),
		"a.go":     pos(0.7, 0.2),
		"src/b.go": pos(0.6, 0.8),
	}}
}

func testData() *model.Data {
	return &model.Data{
		Entities: []model.Entity{
			{ID: ".", Kind: "directory", Label: "root"},
			{ID: "src", Kind: "directory", Label: "src"},
			{ID: "a.go", Kind: "file", Label: "a.go", Metrics: map[string]float64{"size_bytes": 100}},
			{ID: "src/b.go", Kind: "file", Label: "b.go", Metrics: map[string]float64{"size_bytes": 5000}},
		},
		Relations: []model.Relation{
			{ID: "r1", Source: ".", Target: "src", Kind: "contains"},
			{ID: "r2", Source: ".", Target: "a.go", Kind: "contains"},
			{ID: "r3", Source: "src", Target: "src/b.go", Kind: "contains"},
		},
	}
}

func TestComposeBuildsScene(t *testing.T) {
	sc, err := (&Style{}).Compose(context.Background(), testData(), testLayout(), tokyoNight(t),
		compose.ComposeOptions{Seed: 0, Width: 1920, Height: 1080})
	if err != nil {
		t.Fatal(err)
	}
	if sc.Width != 1920 || sc.Height != 1080 {
		t.Fatalf("unexpected scene dims")
	}
	// Two layers: edges first, then nodes.
	if len(sc.Layers) != 2 {
		t.Fatalf("expected 2 layers, got %d", len(sc.Layers))
	}
	if len(sc.Layers[0].Lines) != 3 {
		t.Fatalf("expected 3 edge lines, got %d", len(sc.Layers[0].Lines))
	}
	if len(sc.Layers[1].Circles) != 4 {
		t.Fatalf("expected 4 node circles, got %d", len(sc.Layers[1].Circles))
	}

	// Files must sit inside the canvas with a margin.
	for _, c := range sc.Layers[1].Circles {
		if c.Center.X <= 0 || c.Center.X >= 1920 || c.Center.Y <= 0 || c.Center.Y >= 1080 {
			t.Fatalf("circle out of canvas: %+v", c.Center)
		}
	}

	// Theme resolution: a directory node uses the primary role color.
	dirCircle := sc.Layers[1].Circles[1] // sorted IDs: ".", "a.go", "src", "src/b.go"
	if dirCircle.Fill.R != 0x7a {
		t.Fatalf("directory circle did not use primary role: %+v", dirCircle.Fill)
	}
}

func TestComposeDeterministic(t *testing.T) {
	a, _ := (&Style{}).Compose(context.Background(), testData(), testLayout(), tokyoNight(t),
		compose.ComposeOptions{Seed: 0, Width: 100, Height: 100})
	b, _ := (&Style{}).Compose(context.Background(), testData(), testLayout(), tokyoNight(t),
		compose.ComposeOptions{Seed: 0, Width: 100, Height: 100})
	// Compare circle counts and positions.
	if len(a.Layers[1].Circles) != len(b.Layers[1].Circles) {
		t.Fatalf("circle count differs")
	}
	for i := range a.Layers[1].Circles {
		if a.Layers[1].Circles[i] != b.Layers[1].Circles[i] {
			t.Fatalf("scene differs at circle %d", i)
		}
	}
}
