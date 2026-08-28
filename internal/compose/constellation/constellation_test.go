package constellation

import (
	"context"
	"testing"

	"github.com/cryskram/veyra/internal/compose"
	"github.com/cryskram/veyra/internal/layout"
	"github.com/cryskram/veyra/internal/model"
	"github.com/cryskram/veyra/internal/scene"
	"github.com/cryskram/veyra/internal/theme"
)

func themeSpec(id, bg, muted, particle string) string {
	return `
name: ` + id + `
id: ` + id + `
palette:
  background: "` + bg + `"
  muted: "` + muted + `"
  primary: "` + bg + `"
  node: "#ffffff"
  edge: "#8899aa"
  particle: "` + particle + `"
visual:
  background: gradient
  glow:
    radius: 24
  edges:
    opacity: 0.45
  particles:
    opacity: 0.5
`
}

func loadTheme(t *testing.T, spec string) theme.Theme {
	t.Helper()
	th, err := theme.Parse([]byte(spec))
	if err != nil {
		t.Fatal(err)
	}
	return th
}

func fixture() (*model.Data, *layout.LayoutResult) {
	data := &model.Data{
		Entities: []model.Entity{
			{ID: ".", Kind: "directory", Label: "root"},
			{ID: "src", Kind: "directory", Label: "src"},
			{ID: "a.go", Kind: "file", Label: "a.go", Metrics: map[string]float64{"size_bytes": 100}},
			{ID: "src/big.go", Kind: "file", Label: "big.go", Metrics: map[string]float64{"size_bytes": 200_000}},
		},
		Relations: []model.Relation{
			{ID: "r1", Source: ".", Target: "src", Kind: "contains"},
			{ID: "r2", Source: ".", Target: "a.go", Kind: "contains"},
			{ID: "r3", Source: "src", Target: "src/big.go", Kind: "contains"},
		},
	}
	pos := func(x, y float64) layout.Point { return layout.Point{X: x, Y: y} }
	res := &layout.LayoutResult{Positions: map[model.EntityID]layout.Point{
		".":          pos(0.5, 0.5),
		"src":        pos(0.3, 0.3),
		"a.go":       pos(0.7, 0.7),
		"src/big.go": pos(0.6, 0.2),
	}}
	return data, res
}

func makeScene(t *testing.T, th theme.Theme, seed int64) *scene.Scene {
	t.Helper()
	data, res := fixture()
	sc, err := (&Style{}).Compose(context.Background(), data, res, th, compose.ComposeOptions{
		Seed:    seed,
		Width:   640,
		Height:  360,
		Effects: compose.Effects{Glow: 0.8, Particles: 0.35, Noise: 0.15, Vignette: 0.4},
	})
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

func layerByID(sc *scene.Scene, id string) *scene.Layer {
	for i := range sc.Layers {
		if sc.Layers[i].ID == id {
			return &sc.Layers[i]
		}
	}
	return nil
}

func TestComposeStructure(t *testing.T) {
	th := loadTheme(t, themeSpec("tokyo", "#111111", "#555555", "#999999"))
	sc := makeScene(t, th, 42)
	if len(sc.Layers) != 3 {
		t.Fatalf("expected 3 layers, got %d", len(sc.Layers))
	}
	nodes := layerByID(sc, "nodes")
	if nodes == nil || len(nodes.Circles) != 4 {
		t.Fatalf("expected 4 node circles in nodes layer")
	}
	stars := layerByID(sc, "stars")
	if stars == nil || len(stars.Circles) == 0 {
		t.Fatalf("expected a non-empty star field")
	}
	if sc.Gradient == nil {
		t.Fatalf("expected a radial gradient background")
	}
}

func TestComposeDeterministic(t *testing.T) {
	th := loadTheme(t, themeSpec("tokyo", "#111111", "#555555", "#999999"))
	a := makeScene(t, th, 7)
	b := makeScene(t, th, 7)
	sa, sb := layerByID(a, "stars"), layerByID(b, "stars")
	na, nb := layerByID(a, "nodes"), layerByID(b, "nodes")
	if len(sa.Circles) != len(sb.Circles) || len(na.Circles) != len(nb.Circles) {
		t.Fatal("counts differ across runs")
	}
	for i := range sa.Circles {
		if sa.Circles[i].Center != sb.Circles[i].Center {
			t.Fatalf("star %d position differs across runs", i)
		}
	}
}

func TestComposeSeedChangesStars(t *testing.T) {
	th := loadTheme(t, themeSpec("tokyo", "#111111", "#555555", "#999999"))
	a := makeScene(t, th, 1)
	b := makeScene(t, th, 2)
	sa, sb := layerByID(a, "stars"), layerByID(b, "stars")
	moved := false
	for i := range sa.Circles {
		if sa.Circles[i].Center != sb.Circles[i].Center {
			moved = true
		}
	}
	if !moved {
		t.Fatal("expected the star field to change with seed")
	}
}

func TestThemeIndependence(t *testing.T) {
	// THE PROOF (AGENTS.md §6): same data + same seed, only the theme changes.
	// Geometry (centers, radii, layer order) must be identical; colors differ.
	a := makeScene(t, loadTheme(t, themeSpec("tokyo", "#111111", "#555555", "#999999")), 11)
	b := makeScene(t, loadTheme(t, themeSpec("nord", "#222222", "#666666", "#aaaaaa")), 11)

	na, nb := layerByID(a, "nodes"), layerByID(b, "nodes")
	if len(na.Circles) != len(nb.Circles) {
		t.Fatal("geometry diverged: node count differs between themes")
	}
	for i := range na.Circles {
		if na.Circles[i].Center != nb.Circles[i].Center || na.Circles[i].Radius != nb.Circles[i].Radius {
			t.Fatalf("geometry diverged at node %d", i)
		}
	}
	sa, sb := layerByID(a, "stars"), layerByID(b, "stars")
	differ := false
	for i := range sa.Circles {
		if sa.Circles[i].Fill != sb.Circles[i].Fill {
			differ = true
		}
	}
	if !differ {
		t.Fatal("independence proof failed: themes produced identical colors")
	}
}
