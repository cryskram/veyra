// Package radial implements a deterministic radial layout. Entities are placed
// on rings by tree depth; the root sits at the center. Positions are normalized
// to a unit box [0,1] and are resolution-independent (see docs/adr/ADR-006).
package radial

import (
	"context"
	"math"
	"sort"

	"github.com/cryskram/veyra/internal/layout"
	"github.com/cryskram/veyra/internal/model"
	"github.com/cryskram/veyra/internal/randx"
)

// Layout is the radial layout.
type Layout struct{}

// ID and Name identify the layout.
func (l *Layout) ID() string   { return "radial" }
func (l *Layout) Name() string { return "Radial" }

// Layout arranges entities by depth: ring index = entity depth, angular order
// driven by a deterministic stream derived from the seed with the pinned
// "layout" key (ADR-004). Entity IDs are sorted so input order never reaches
// the output.
func (l *Layout) Layout(ctx context.Context, data *model.Data, options layout.LayoutOptions) (*layout.LayoutResult, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	rng := randx.New(randx.Derive(options.Seed, "layout"))

	// Group entity IDs by depth; IDs are sorted for determinism.
	byDepth := make(map[int][]string)
	depthOf := make(map[string]int)
	ids := make([]string, 0, len(data.Entities))
	for i := range data.Entities {
		e := data.Entities[i]
		sk := string(e.ID)
		if _, ok := depthOf[sk]; ok {
			continue
		}
		d := 0
		if v, ok := e.Attributes["depth"]; ok {
			if iv, ok := v.(int); ok {
				d = iv
			}
		}
		depthOf[sk] = d
		byDepth[d] = append(byDepth[d], sk)
		ids = append(ids, sk)
	}
	for _, list := range byDepth {
		sort.Strings(list)
	}
	sort.Strings(ids)

	const (
		outerRing = 0.42 // largest normalized radius ever used
	)

	result := &layout.LayoutResult{Positions: make(map[model.EntityID]layout.Point, len(ids))}
	for _, sk := range ids {
		d := depthOf[sk]
		if sk == "." {
			// Root: center of the unit box. Every other entity, including
			// depth-0 files, sits on a ring so edges out of the root have
			// non-zero length.
			result.Positions[model.EntityID(sk)] = layout.Point{X: 0.5, Y: 0.5}
			continue
		}
		ring := 0.12 + 0.14*float64(d)
		if ring > outerRing {
			ring = outerRing
		}
		angle := rng.Float64() * 2 * math.Pi
		result.Positions[model.EntityID(sk)] = layout.Point{
			X: 0.5 + ring*math.Cos(angle),
			Y: 0.5 + ring*math.Sin(angle),
		}
	}
	return result, nil
}
