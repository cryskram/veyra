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

func TestDeriveStreamKeysPairwiseDistinct(t *testing.T) {
	// All pinned per-subsystem keys (ADR-004) must yield distinct sub-seeds so
	// launching a new stream in Phase 2 provably cannot perturb an existing one
	// (layout output is locked by the radial golden snapshot).
	keys := []string{"layout", "stars", "particles", "noise", "effects"}
	seen := map[int64]string{}
	for _, k := range keys {
		v := Derive(7, k)
		if other, dup := seen[v]; dup {
			t.Fatalf("stream keys %q and %q collided on sub-seed %d", other, k, v)
		}
		seen[v] = k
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
