package model

import "testing"

func TestEntityLookup(t *testing.T) {
	d := &Data{
		Entities: []Entity{
			{ID: "a", Kind: "file", Label: "main.go"},
			{ID: "b", Kind: "dir", Label: "src"},
		},
	}

	e, ok := d.Entity("b")
	if !ok {
		t.Fatalf("expected entity b to be found")
	}
	if e.Label != "src" {
		t.Fatalf("unexpected label: %q", e.Label)
	}

	if _, ok := d.Entity("missing"); ok {
		t.Fatalf("did not expect a missing entity to be found")
	}
}

func TestDataHoldsRelations(t *testing.T) {
	d := &Data{
		Relations: []Relation{
			{ID: "r1", Source: "a", Target: "b", Kind: "depends_on", Weight: 2.0},
		},
	}
	if len(d.Relations) != 1 {
		t.Fatalf("expected 1 relation, got %d", len(d.Relations))
	}
}
