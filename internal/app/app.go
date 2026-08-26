// Package app orchestrates the pipeline: it wires configuration, registries,
// and the CLI. It is intentionally thin and does not contain the system.
package app

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/cryskram/veyra/internal/cli"
	"github.com/cryskram/veyra/internal/config"
	"github.com/cryskram/veyra/internal/randx"
	"github.com/cryskram/veyra/internal/registry"
	"github.com/cryskram/veyra/internal/theme"
)

// Version is the current veyra version.
const Version = "0.1.0-dev"

// RunOptions controls a single run.
type RunOptions struct {
	// ThemesDir is where built-in theme YAML files live. When empty it defaults
	// to "themes" relative to the current directory.
	ThemesDir string
	// Stdout receives normal output.
	Stdout io.Writer
}

// Run executes the CLI. It returns nil for a successful run and a descriptive
// error otherwise; main converts that into an exit code.
func Run(ctx context.Context, args []string, ro RunOptions) error {
	if ro.Stdout == nil {
		ro.Stdout = io.Discard
	}
	if ro.ThemesDir == "" {
		ro.ThemesDir = "themes"
	}

	opts, err := cli.Parse(args)
	if err != nil {
		return fmt.Errorf("cli: %w", err)
	}
	if opts.ShowHelp {
		printUsage(ro.Stdout)
		return nil
	}

	// Resolve effective config: defaults < .veyra.yaml < CLI flags.
	cfg := config.Default()
	if c, err := config.LoadFile(".veyra.yaml"); err == nil {
		cfg = c
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("config: %w", err)
	}
	opts.Overrides.Apply(&cfg)

	// Build the theme registry from the on-disk theme files.
	themes := registry.New[theme.Theme]()
	builtins, err := theme.LoadAll(ro.ThemesDir)
	if err != nil {
		return err
	}
	for _, t := range builtins {
		if err := themes.Register(t); err != nil {
			return err
		}
	}

	if _, ok := themes.Get(cfg.Theme); !ok {
		return fmt.Errorf("theme: %q not found (available: %s)", cfg.Theme, themeIDs(themes))
	}

	// Deterministic seed foundation: the effective seed is resolved here as the
	// single derivation point (see docs/adr/ADR-004).
	seed := cfg.Seed
	if ro.Stdout != nil {
		fmt.Fprintf(ro.Stdout, "veyra %s\n", Version)
		fmt.Fprintf(ro.Stdout, "  source     : %s\n", cfg.Source)
		fmt.Fprintf(ro.Stdout, "  style      : %s\n", cfg.Visual.Style)
		fmt.Fprintf(ro.Stdout, "  layout     : %s\n", cfg.Visual.Layout)
		fmt.Fprintf(ro.Stdout, "  theme      : %s\n", cfg.Theme)
		fmt.Fprintf(ro.Stdout, "  canvas     : %dx%d\n", cfg.Canvas.Width, cfg.Canvas.Height)
		fmt.Fprintf(ro.Stdout, "  seed       : %d\n", seed)
		fmt.Fprintf(ro.Stdout, "Phase 0 foundation ready; rendering lands in Phase 1 (first deterministic stream seed: %d)\n", randx.Derive(seed, "layout"))
	}
	return nil
}

func themeIDs(r *registry.Registry[theme.Theme]) []string {
	list := r.List()
	ids := make([]string, 0, len(list))
	for _, t := range list {
		ids = append(ids, t.ID())
	}
	return ids
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `veyra %s
Procedural wallpapers from the structure of software.

Usage:
  veyra <path> [flags]

Flags:
  --source <name>   source to visualize (auto, git, filesystem, deps)
  --style <name>    visual style (constellation, circuit, minimal)
  --layout <name>   layout (force, radial, hierarchical)
  --theme <name>    theme id
  --size WxH        canvas size, e.g. 3840x2160
  --seed N          explicit deterministic seed
  --output <path>   output file path
  -h, --help        show this help

Phase 0: foundation only. Rendering is added in Phase 1.
`, Version)
}
