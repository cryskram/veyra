package scene

import "testing"

func TestSceneAddLayer(t *testing.T) {
	s := New(1920, 1080, RGBA(26, 27, 38))
	s.AddLayer(Layer{ID: "stars", Kind: "particles", Visible: true})
	s.AddLayer(Layer{ID: "edges", Kind: "paths", Visible: true})

	if len(s.Layers) != 2 {
		t.Fatalf("expected 2 layers, got %d", len(s.Layers))
	}
	if s.Width != 1920 || s.Height != 1080 {
		t.Fatalf("dimensions not preserved: %v x %v", s.Width, s.Height)
	}
}

func TestColorAlpha(t *testing.T) {
	c := ARGB(128, 1, 2, 3)
	if c.A != 128 || c.R != 1 || c.G != 2 || c.B != 3 {
		t.Fatalf("unexpected color: %+v", c)
	}
}
