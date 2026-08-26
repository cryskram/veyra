// Package layout defines the layout extension contract. Layouts turn semantic
// structure into a spatial arrangement. They contain no rendering logic.
package layout

import (
	"context"

	"github.com/cryskram/veyra/internal/model"
)

// Point is a 2D position.
type Point struct {
	X, Y float64
}

// LayoutOptions carries deterministic and configuration inputs to a layout.
type LayoutOptions struct {
	Seed int64
}

// LayoutResult is the spatial output of a layout.
type LayoutResult struct {
	Positions map[model.EntityID]Point
}

// Layout is the interface implemented by each layout.
type Layout interface {
	ID() string
	Name() string

	Layout(ctx context.Context, data *model.Data, options LayoutOptions) (*LayoutResult, error)
}
