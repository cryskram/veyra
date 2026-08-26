package cli

import (
	"flag"
	"testing"
)

func TestParsePathAndSeed(t *testing.T) {
	// The documented `veyra . --seed 12345` form, with flags after the path.
	o, err := Parse([]string{".", "--seed", "12345"})
	if err != nil {
		t.Fatal(err)
	}
	if o.Path != "." {
		t.Fatalf("expected path '.', got %q", o.Path)
	}
	if o.Overrides.Seed == nil || *o.Overrides.Seed != 12345 {
		t.Fatalf("seed override not parsed: %+v", o.Overrides)
	}
}

func TestParseFlagsBeforePath(t *testing.T) {
	o, err := Parse([]string{"--theme", "nord", "."})
	if err != nil {
		t.Fatal(err)
	}
	if o.Path != "." || o.Overrides.Theme == nil || *o.Overrides.Theme != "nord" {
		t.Fatalf("unexpected parse: %+v", o)
	}
}

func TestParseBoolFlagAfterPath(t *testing.T) {
	// A bool flag after the path must not swallow the following token.
	o, err := Parse([]string{".", "--help"})
	if err != nil {
		t.Fatal(err)
	}
	if o.Path != "." || !o.ShowHelp {
		t.Fatalf("expected show help: %+v", o)
	}
}

func TestParseEqForm(t *testing.T) {
	o, err := Parse([]string{".", "--style=minimal"})
	if err != nil {
		t.Fatal(err)
	}
	if o.Overrides.Style == nil || *o.Overrides.Style != "minimal" {
		t.Fatalf("expected style=minimal, got %+v", o.Overrides)
	}
}

func TestParseSize(t *testing.T) {
	o, err := Parse([]string{".", "--size", "2560x1440"})
	if err != nil {
		t.Fatal(err)
	}
	if o.Overrides.Width == nil || *o.Overrides.Width != 2560 {
		t.Fatalf("width not parsed: %+v", o.Overrides.Width)
	}
	if o.Overrides.Height == nil || *o.Overrides.Height != 1440 {
		t.Fatalf("height not parsed: %+v", o.Overrides.Height)
	}
}

func TestParseInvalidSize(t *testing.T) {
	if _, err := Parse([]string{".", "--size", "bogus"}); err == nil {
		t.Fatalf("expected error for invalid size")
	}
}

func TestParseUnknownFlagErrors(t *testing.T) {
	if _, err := Parse([]string{".", "--nope"}); err == nil {
		t.Fatalf("expected error for unknown flag")
	}
}

func TestReorderPlacement(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	word := fs.String("word", "", "")
	on := fs.Bool("on", false, "")

	got := reorderFlags([]string{".", "pos2", "--word", "val", "--on"}, fs)
	// Expect all flags (and value) first, then positionals.
	want := []string{"--word", "val", "--on", ".", "pos2"}
	if len(got) != len(want) {
		t.Fatalf("length mismatch: got %v", got)
	}
	if err := fs.Parse(got); err != nil {
		t.Fatal(err)
	}
	if *word != "val" || !*on {
		t.Fatalf("unexpected parse: word=%q on=%v", *word, *on)
	}
	rest := fs.Args()
	if len(rest) != 2 || rest[0] != "." || rest[1] != "pos2" {
		t.Fatalf("unexpected positionals: %v", rest)
	}
}
