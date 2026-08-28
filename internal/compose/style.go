// Package compose defines the style extension contract. A style combines layout,
// mapping, geometry, effects, and theme information into a Scene. The data
// mapping stage is intentionally folded into styles for now (see
// docs/adr/ADR-003); styles must not know specific themes.
package compose

import (
	"context"

	"github.com/cryskram/veyra/internal/layout"
	"github.com/cryskram/veyra/internal/model"
	"github.com/cryskram/veyra/internal/scene"
	"github.com/cryskram/veyra/internal/theme"
)

// Effects mirrors config.Effects so styles can consume effect intensities
// without importing the config package.
type Effects struct {
	Glow      float64
	Particles float64
	Noise     float64
	Vignette  float64
}

// ComposeOptions carries deterministic and configuration inputs to a style.
// Width/Height are the final canvas pixels; layouts emit normalized positions
// that styles scale into this space (ADR-006).
type ComposeOptions struct {
	Seed    int64
	Width   int
	Height  int
	Effects Effects
}

// Style is the interface implemented by each visual style.
type Style interface {
	ID() string
	Name() string

	Compose(ctx context.Context, data *model.Data, layout *layout.LayoutResult, th theme.Theme, options ComposeOptions) (*scene.Scene, error)
}
