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

func TestSceneWithPrimitives(t *testing.T) {
	s := New(1920, 1080, RGBA(26, 27, 38))
	s.AddLayer(Layer{
		ID:      "edges",
		Kind:    "paths",
		Visible: true,
		Lines:   []Line{{From: Point{0, 0}, To: Point{10, 10}, Width: 1}},
	})
	s.AddLayer(Layer{
		ID:      "nodes",
		Kind:    "circles",
		Visible: true,
		Circles: []Circle{{Center: Point{5, 5}, Radius: 2, Fill: RGBA(1, 2, 3)}},
	})

	if len(s.Layers) != 2 {
		t.Fatalf("expected 2 layers, got %d", len(s.Layers))
	}
	if s.Width != 1920 || s.Height != 1080 {
		t.Fatalf("dimensions not preserved: %v x %v", s.Width, s.Height)
	}
	if len(s.Layers[0].Lines) != 1 || len(s.Layers[1].Circles) != 1 {
		t.Fatalf("primitive slices not preserved")
	}
}

func TestParseHexColor(t *testing.T) {
	c, err := ParseHexColor("#7aa2f7")
	if err != nil {
		t.Fatal(err)
	}
	if c.R != 0x7a || c.G != 0xa2 || c.B != 0xf7 || c.A != 255 {
		t.Fatalf("unexpected color: %+v", c)
	}
	if _, err := ParseHexColor("nope"); err == nil {
		t.Fatalf("expected error for invalid color")
	}
}

func TestEffectsFields(t *testing.T) {
	s := New(640, 360, RGBA(1, 2, 3))
	s.Gradient = &Gradient{
		From:   RGBA(26, 27, 38),
		To:     RGBA(86, 95, 137),
		Center: Point{X: 320, Y: 180},
		Radius: 500,
	}
	s.Vignette = 0.5
	s.AddLayer(Layer{ID: "n", Visible: true, Circles: []Circle{
		{Center: Point{X: 1, Y: 1}, Radius: 2, Fill: RGBA(9, 9, 9), Glow: &Glow{Radius: 10, Intensity: 0.8}},
	}})

	if s.Gradient == nil || s.Gradient.From.R != 26 || s.Gradient.Radius != 500 {
		t.Fatalf("gradient not preserved: %+v", s.Gradient)
	}
	if s.Vignette != 0.5 {
		t.Fatalf("vignette not preserved: %v", s.Vignette)
	}
	g := s.Layers[0].Circles[0].Glow
	if g == nil || g.Radius != 10 || g.Intensity != 0.8 {
		t.Fatalf("glow not preserved: %+v", g)
	}
}
