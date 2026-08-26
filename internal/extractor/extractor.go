// Package extractor defines the extractor extension contract. Extractors turn
// a source into semantic data and must not know anything about pixels,
// rendering, styles, or themes.
package extractor

import (
	"context"

	"github.com/cryskram/veyra/internal/model"
)

// Source is what an extractor inspects.
type Source struct {
	Path string
}

// Detection reports whether an extractor can operate on a source.
type Detection struct {
	Detected bool
	Priority int
	Reason   string
}

// Extractor is the interface implemented by each data source.
type Extractor interface {
	ID() string
	Name() string

	// Detect reports whether this extractor can operate on source.
	Detect(ctx context.Context, source Source) Detection

	// Extract produces semantic data from source.
	Extract(ctx context.Context, source Source) (*model.Data, error)
}
