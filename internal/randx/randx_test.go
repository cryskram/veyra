package randx

import "testing"

func TestDeriveDeterministic(t *testing.T) {
	if Derive(42, "layout") != Derive(42, "layout") {
		t.Fatalf("Derive is not deterministic for same input")
	}
}

func TestDeriveSeparatesSubsystems(t *testing.T) {
	// Different subsystem names must yield different sub-seeds.
	if Derive(1, "layout") == Derive(1, "particles") {
		t.Fatalf("different subsystems produced the same sub-seed")
	}
}

func TestDeriveSeparatesBases(t *testing.T) {
	if Derive(1, "layout") == Derive(2, "layout") {
		t.Fatalf("different base seeds produced the same sub-seed")
	}
}

func TestNewReproducible(t *testing.T) {
	a := New(12345)
	b := New(12345)
	for i := 0; i < 100; i++ {
		if a.Float64() != b.Float64() {
			t.Fatalf("seeded sources diverged at step %d", i)
		}
	}
}

func TestNewDiffersBySeed(t *testing.T) {
	a := New(1)
	b := New(2)
	diff := false
	for i := 0; i < 100; i++ {
		if a.Float64() != b.Float64() {
			diff = true
			break
		}
	}
	if !diff {
		t.Fatalf("different seeds produced identical streams")
	}
}
