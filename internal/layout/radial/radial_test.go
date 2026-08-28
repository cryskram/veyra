package radial

import (
	"context"
	"testing"

	"github.com/cryskram/veyra/internal/layout"
	"github.com/cryskram/veyra/internal/model"
)

func testData() *model.Data {
	return &model.Data{
		Entities: []model.Entity{
			{ID: ".", Kind: "directory", Attributes: map[string]any{"depth": 0}},
			{ID: "a", Kind: "directory", Attributes: map[string]any{"depth": 1}},
			{ID: "b", Kind: "file", Attributes: map[string]any{"depth": 2}},
			{ID: "c", Kind: "file", Attributes: map[string]any{"depth": 2}},
		},
	}
}

func TestLayoutDeterministic(t *testing.T) {
	a := testData()
	b := testData()
	r1, err := (&Layout{}).Layout(context.Background(), a, layout.LayoutOptions{Seed: 42})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := (&Layout{}).Layout(context.Background(), b, layout.LayoutOptions{Seed: 42})
	if err != nil {
		t.Fatal(err)
	}
	if len(r1.Positions) != len(r2.Positions) {
		t.Fatalf("position count differs")
	}
	for id, p := range r1.Positions {
		q, ok := r2.Positions[id]
		if !ok || p != q {
			t.Fatalf("position for %q differs across runs: %+v vs %+v", id, p, q)
		}
	}
}

func TestLayoutSeededDiffers(t *testing.T) {
	r1, _ := (&Layout{}).Layout(context.Background(), testData(), layout.LayoutOptions{Seed: 1})
	r2, _ := (&Layout{}).Layout(context.Background(), testData(), layout.LayoutOptions{Seed: 2})
	diff := false
	for id, p := range r1.Positions {
		if id == "." {
			continue
		}
		if p != r2.Positions[id] {
			diff = true
		}
	}
	if !diff {
		t.Fatalf("different seeds produced identical non-root positions")
	}
}

func TestLayoutInUnitBoxAndRootCenter(t *testing.T) {
	r, err := (&Layout{}).Layout(context.Background(), testData(), layout.LayoutOptions{Seed: 7})
	if err != nil {
		t.Fatal(err)
	}
	root, ok := r.Positions["."]
	if !ok {
		t.Fatalf("root missing")
	}
	if root.X != 0.5 || root.Y != 0.5 {
		t.Fatalf("root not centered: %+v", root)
	}
	for id, p := range r.Positions {
		if p.X < 0 || p.X > 1 || p.Y < 0 || p.Y > 1 {
			t.Fatalf("position %q out of unit box: %+v", id, p)
		}
	}
}

func TestLayoutCoversAllEntities(t *testing.T) {
	r, _ := (&Layout{}).Layout(context.Background(), testData(), layout.LayoutOptions{Seed: 3})
	for i := range testData().Entities {
		if _, ok := r.Positions[testData().Entities[i].ID]; !ok {
			t.Fatalf("missing position for entity %q", testData().Entities[i].ID)
		}
	}
}

func TestLayoutRootLevelFileNotCentered(t *testing.T) {
	// A depth-0 file is a child of the root, so it must not collapse onto the
	// center (that would produce zero-length edges out of the root).
	data := &model.Data{Entities: []model.Entity{
		{ID: ".", Kind: "directory", Attributes: map[string]any{"depth": 0}},
		{ID: "main.go", Kind: "file", Attributes: map[string]any{"depth": 0}},
	}}
	r, err := (&Layout{}).Layout(context.Background(), data, layout.LayoutOptions{Seed: 5})
	if err != nil {
		t.Fatal(err)
	}
	p := r.Positions["main.go"]
	if p.X == 0.5 && p.Y == 0.5 {
		t.Fatalf("root-level file collapsed onto the center: %+v", p)
	}
	if p.X < 0 || p.X > 1 || p.Y < 0 || p.Y > 1 {
		t.Fatalf("position out of unit box: %+v", p)
	}
}
