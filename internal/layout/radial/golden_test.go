package radial

import (
	"context"
	"math"
	"testing"

	"github.com/cryskram/veyra/internal/layout"
	"github.com/cryskram/veyra/internal/model"
)

// TestLayoutGoldenSnapshot locks the layout output for a fixed seed against
// code change (ADR-008): Phase 2 adds new random streams ('stars', 'particles',
// 'noise', 'effects'), and this test proves the 'layout' stream output is
// byte-stable across that phase change. Values captured at Phase 1 behavior
// with seed 42 on the package testData fixture.
func TestLayoutGoldenSnapshot(t *testing.T) {
	want := map[model.EntityID][2]float64{
		".": {0.5, 0.5},
		"a": {0.511677, 0.759738},
		"b": {0.347727, 0.130118},
		"c": {0.460628, 0.898058},
	}
	r, err := (&Layout{}).Layout(context.Background(), testData(), layout.LayoutOptions{Seed: 42})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Positions) != len(want) {
		t.Fatalf("position count changed: got %d want %d", len(r.Positions), len(want))
	}
	for id, exp := range want {
		got, ok := r.Positions[id]
		if !ok {
			t.Fatalf("missing position for %q", id)
		}
		if math.Abs(got.X-exp[0]) > 1e-6 || math.Abs(got.Y-exp[1]) > 1e-6 {
			t.Fatalf("layout drift for %q: got (%v,%v) want (%v,%v) — escalating new streams must not perturb layout",
				id, got.X, got.Y, exp[0], exp[1])
		}
	}
}
