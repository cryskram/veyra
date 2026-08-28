// Package constellation implements the Phase-2 style: a star-field graph
// composition (PROJECT.md §27/§31). It maps tree metrics onto star-like nodes,
// scatters a seeded particle star field, applies a radial background gradient,
// per-node glow on structural emphasis, a vignette, and semantic theme roles.
// It knows no specific theme and never touches the "layout" random stream.
package constellation

import (
	"context"
	"math"
	"sort"

	"github.com/cryskram/veyra/internal/compose"
	"github.com/cryskram/veyra/internal/layout"
	"github.com/cryskram/veyra/internal/model"
	"github.com/cryskram/veyra/internal/randx"
	"github.com/cryskram/veyra/internal/scene"
	"github.com/cryskram/veyra/internal/theme"
)

// Style is the constellation style.
type Style struct{}

// ID and Name identify the style.
func (s *Style) ID() string   { return "constellation" }
func (s *Style) Name() string { return "Constellation" }

// Compose builds the star-field Scene. Randomness is confined to the pinned
// "stars" (star field) and "effects" (appearance jitter) streams; entity
// geometry comes from the layout and deterministic metrics only, so effects
// never move nodes.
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

	// Radial gradient background: Background at the root fades to Muted at the
	// edge. This is a composition choice over existing theme roles (no new
	// palette role), so theme independence is preserved.
	if th.Style().Background == "gradient" {
		if muted, ok := roleColor(th, theme.Muted); ok {
			root := scene.Point{X: w / 2, Y: h / 2}
			if p, okp := res.Positions["."]; okp {
				root = toPixels(p, w, h)
			}
			sc.Gradient = &scene.Gradient{
				From:   bg,
				To:     muted,
				Center: root,
				Radius: math.Hypot(w, h) * 0.7,
			}
		}
	}
	sc.Vignette = options.Effects.Vignette

	// Star field: seeded scatter on the "stars" stream.
	starRng := randx.New(randx.Derive(options.Seed, "stars"))
	appearRng := randx.New(randx.Derive(options.Seed, "effects"))
	starFill, _ := roleColor(th, theme.Particle)
	starOpacity := th.Style().Particles.Opacity
	if starOpacity == 0 {
		starOpacity = 0.5
	}
	noiseAmp := options.Effects.Noise
	stars := scene.Layer{ID: "stars", Kind: "particles", Visible: true}
	nf := starCount(w, h, options.Effects.Particles)
	for i := 0; i < nf; i++ {
		op := starOpacity * (1 - noiseAmp/2 + noiseAmp*appearRng.Float64())
		stars.Circles = append(stars.Circles, scene.Circle{
			Center:  scene.Point{X: starRng.Float64() * w, Y: starRng.Float64() * h},
			Radius:  0.5 + starRng.Float64()*1.3,
			Fill:    starFill,
			Opacity: clamp01(op),
		})
	}
	sc.AddLayer(stars)

	// Edges: faint tree relations.
	edgeC, _ := roleColor(th, theme.Edge)
	edgeOpacity := th.Style().Edges.Opacity
	if edgeOpacity == 0 {
		edgeOpacity = 0.45
	}
	margin := 0.05 * math.Min(w, h)
	px := func(p layout.Point) scene.Point {
		return scene.Point{X: margin + p.X*(w-2*margin), Y: margin + p.Y*(h-2*margin)}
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

	// Nodes: stars sized/brightened by metrics, dirs emphasized with glow.
	nodeC, _ := roleColor(th, theme.Node)
	dirC, ok := roleColor(th, theme.Primary)
	if !ok {
		dirC = nodeC
	}
	glowCfg := th.Style().Glow
	glowScale := options.Effects.Glow
	if glowScale == 0 {
		glowScale = 1
	}
	glowRadius := glowCfg.Radius
	if glowRadius == 0 {
		glowRadius = 24
	}

	ids := make([]string, 0, len(data.Entities))
	byID := make(map[string]model.Entity, len(data.Entities))
	for i := range data.Entities {
		ids = append(ids, string(data.Entities[i].ID))
		byID[string(data.Entities[i].ID)] = data.Entities[i]
	}
	sort.Strings(ids)

	nodes := scene.Layer{ID: "nodes", Kind: "circles", Visible: true}
	for _, id := range ids {
		e := byID[id]
		p, ok := res.Positions[e.ID]
		if !ok {
			continue
		}
		var r float64
		fill := nodeC
		hasGlow := false
		if e.Kind == "directory" {
			r = 6
			fill = dirC
			hasGlow = true
		} else {
			size := e.Metrics["size_bytes"]
			r = 2 + 1.2*math.Log10(1+size)
			if r > 10 {
				r = 10
			}
			if size > 50*1024 {
				hasGlow = true
			}
		}
		c := scene.Circle{Center: px(p), Radius: r, Fill: fill, Opacity: 1}
		if hasGlow {
			// Additive halo; color is the node fill (point-sprite bloom).
			br := glowRadius * glowScale
			if e.ID == "." {
				br *= 1.4 // the root anchors the composition
			}
			c.Glow = &scene.Glow{Radius: br, Intensity: 0.6 * glowScale}
		}
		nodes.Circles = append(nodes.Circles, c)
	}
	sc.AddLayer(nodes)

	return sc, nil
}

// starCount scales the star field with canvas area and the particle effect.
// Density keeps ~180 stars at 1920x1080 with the default particle setting
// (~8.7e-5 stars/pixel), scaling to 4K.
func starCount(w, h, particles float64) int {
	factor := particles
	if factor == 0 {
		factor = 0.35
	}
	return int(w * h * 1.4468e-4 * (0.25 + factor))
}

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

func toPixels(p layout.Point, w, h float64) scene.Point {
	m := 0.05 * math.Min(w, h)
	return scene.Point{X: m + p.X*(w-2*m), Y: m + p.Y*(h-2*m)}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
