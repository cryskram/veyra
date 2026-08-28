// Package render defines the renderer extension contract. Renderers consume a
// Scene and turn it into an image. They must not understand data sources.
package render

import (
	"context"

	"github.com/cryskram/veyra/internal/scene"
)

// RenderOptions carries output configuration. Scene dimensions are the single
// source of truth for the canvas (ADR-006); renderers read scene.Width/Height.
type RenderOptions struct {
	OutputPath string
}

// RenderResult describes the produced image.
type RenderResult struct {
	OutputPath string
}

// Renderer is the interface implemented by each rendering backend.
type Renderer interface {
	ID() string
	Name() string

	Render(ctx context.Context, scene *scene.Scene, options RenderOptions) (*RenderResult, error)
}
