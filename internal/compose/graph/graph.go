// Package graph implements the first style: a basic graph drawing that maps
// filesystem semantics onto the Scene IR (PROJECT.md §26): directory depth ->
// radial ring (via the layout), file size -> node radius, tree structure ->
// edges, kind -> color role. It knows no specific theme; it only asks the theme
// for semantic roles.
package graph

import (
	"context"
	"math"
	"sort"

	"github.com/cryskram/veyra/internal/compose"
	"github.com/cryskram/veyra/internal/layout"
	"github.com/cryskram/veyra/internal/model"
	"github.com/cryskram/veyra/internal/scene"
	"github.com/cryskram/veyra/internal/theme"
)

// Style is the graph style.
type Style struct{}

// ID and Name identify the style.
func (s *Style) ID() string   { return "graph" }
func (s *Style) Name() string { return "Graph" }

// Compose builds a Scene from semantic data, a layout, and a theme.
// Determinism: entities are iterated in sorted-ID order; relation order is
// taken directly from the (deterministic) extractor output.
func (s *Style) Compose(ctx context.Context, data *model.Data, res *layout.LayoutResult, th theme.Theme, options compose.ComposeOptions) (*scene.Scene, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	w, h := float64(options.Width), float64(options.Height)
	if w <= 0 || h <= 0 {
		w, h = 1920, 1080
	}

	bg, ok := roleColor(th, theme.Background)
	if !ok {
		bg = scene.RGBA(10, 10, 14)
	}

	sc := scene.New(w, h, bg)
	sc.Vignette = options.Effects.Vignette
	margin := 0.05 * math.Min(w, h)
	px := func(p layout.Point) scene.Point {
		return scene.Point{
			X: margin + p.X*(w-2*margin),
			Y: margin + p.Y*(h-2*margin),
		}
	}

	// Edges layer: one line per "contains" relation whose endpoints exist.
	edgeC, ok := roleColor(th, theme.Edge)
	if !ok {
		edgeC = scene.RGBA(120, 120, 140)
	}
	edgeOpacity := th.Style().Edges.Opacity
	if edgeOpacity == 0 {
		edgeOpacity = 0.5
	}
	edges := scene.Layer{ID: "edges", Kind: "lines", Visible: true}
	for _, r := range data.Relations {
		if r.Kind != "contains" {
			continue
		}
		from, okFrom := res.Positions[r.Source]
		to, okTo := res.Positions[r.Target]
		if !okFrom || !okTo {
			continue
		}
		edges.Lines = append(edges.Lines, scene.Line{
			From:    px(from),
			To:      px(to),
			Width:   1,
			Stroke:  edgeC,
			Opacity: edgeOpacity,
		})
	}
	sc.AddLayer(edges)

	// Nodes layer: one circle per entity, sized by kind and metrics.
	nodeC, _ := roleColor(th, theme.Node)
	dirC, ok := roleColor(th, theme.Primary)
	if !ok {
		dirC = nodeC
	}
	nodes := scene.Layer{ID: "nodes", Kind: "circles", Visible: true}

	ids := make([]string, 0, len(data.Entities))
	for i := range data.Entities {
		ids = append(ids, string(data.Entities[i].ID))
	}
	sort.Strings(ids)
	byID := make(map[string]model.Entity, len(data.Entities))
	for i := range data.Entities {
		byID[string(data.Entities[i].ID)] = data.Entities[i]
	}

	for _, id := range ids {
		e := byID[id]
		p, ok := res.Positions[e.ID]
		if !ok {
			continue
		}
		var r float64
		fill := nodeC
		if e.Kind == "directory" {
			r = 6
			fill = dirC
		} else {
			size := e.Metrics["size_bytes"]
			r = 2 + 1.2*math.Log10(1+size)
			if r > 10 {
				r = 10
			}
		}
		nodes.Circles = append(nodes.Circles, scene.Circle{
			Center:  px(p),
			Radius:  r,
			Fill:    fill,
			Opacity: 1,
		})
	}
	sc.AddLayer(nodes)

	return sc, nil
}

// roleColor resolves a theme role to a Scene color.
func roleColor(th theme.Theme, role theme.ColorRole) (scene.Color, bool) {
	hex := th.Color(role)
	if hex == "" {
		return scene.Color{}, false
	}
	c, err := scene.ParseHexColor(string(hex))
	if err != nil {
		return scene.Color{}, false
	}
	return c, true
}
