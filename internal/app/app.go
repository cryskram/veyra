// Package app orchestrates the pipeline: it wires configuration, registries,
// and the CLI. It is intentionally thin and does not contain the system.
package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/cryskram/veyra/internal/cli"
	"github.com/cryskram/veyra/internal/compose"
	"github.com/cryskram/veyra/internal/compose/constellation"
	"github.com/cryskram/veyra/internal/compose/graph"
	"github.com/cryskram/veyra/internal/config"
	"github.com/cryskram/veyra/internal/extractor"
	"github.com/cryskram/veyra/internal/extractor/filesystem"
	"github.com/cryskram/veyra/internal/layout"
	"github.com/cryskram/veyra/internal/layout/radial"
	"github.com/cryskram/veyra/internal/randx"
	"github.com/cryskram/veyra/internal/registry"
	"github.com/cryskram/veyra/internal/render"
	"github.com/cryskram/veyra/internal/render/raster"
	"github.com/cryskram/veyra/internal/render/svg"
	"github.com/cryskram/veyra/internal/theme"
)

// Version is the current veyra version.
const Version = "0.1.1-dev"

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
	if opts.Path == "" {
		return fmt.Errorf("usage: veyra <path> [flags]; see --help")
	}

	// Resolve effective config: defaults < .veyra.yaml < CLI flags.
	cfg := config.Default()
	if c, err := config.LoadFile(".veyra.yaml"); err == nil {
		cfg = config.Merge(cfg, c)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("config: %w", err)
	}
	opts.Overrides.Apply(&cfg)

	// Extension registries.
	extractors := registry.New[extractor.Extractor]()
	if err := extractors.Register(filesystem.New()); err != nil {
		return err
	}
	layouts := registry.New[layout.Layout]()
	if err := layouts.Register(&radial.Layout{}); err != nil {
		return err
	}
	styles := registry.New[compose.Style]()
	if err := styles.Register(&graph.Style{}); err != nil {
		return err
	}
	if err := styles.Register(&constellation.Style{}); err != nil {
		return err
	}
	renderers := registry.New[render.Renderer]()
	if err := renderers.Register(&svg.Renderer{}); err != nil {
		return err
	}
	if err := renderers.Register(&raster.Renderer{}); err != nil {
		return err
	}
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

	// Fail fast on a misconfigured pipeline, mirroring the theme check.
	th, ok := themes.Get(cfg.Theme)
	if !ok {
		return fmt.Errorf("theme: %q not found (available: %s)", cfg.Theme, listIDs(themes))
	}
	if _, ok := layouts.Get(cfg.Visual.Layout); !ok {
		return fmt.Errorf("layout: %q not found (available: %s)", cfg.Visual.Layout, listIDs(layouts))
	}
	if _, ok := styles.Get(cfg.Visual.Style); !ok {
		return fmt.Errorf("style: %q not found (available: %s)", cfg.Visual.Style, listIDs(styles))
	}
	// Output path and backend: infer from the extension; empty defaults to
	// veyra.png (rendering is skipped nowhere; the default is a real file).
	out := opts.Output
	if out == "" {
		out = "veyra.png"
	}
	renderID, err := rendererForPath(out)
	if err != nil {
		return err
	}
	rend, ok := renderers.Get(renderID)
	if !ok {
		return fmt.Errorf("renderer: %q not found (available: %s)", renderID, listIDs(renderers))
	}

	// The effective seed resolves here as the single derivation point; the
	// layout derives its own stream with the pinned "layout" key (ADR-004).
	src := extractor.Source{Path: opts.Path}
	if cfg.Source != "" && cfg.Source != "auto" {
		if _, ok := extractors.Get(cfg.Source); !ok {
			return fmt.Errorf("source: %q not found (available: %s)", cfg.Source, listIDs(extractors))
		}
	}
	ex, detected := pickExtractor(ctx, extractors, src)
	if !detected {
		return fmt.Errorf("source: %s: no extractor detected (expected a directory)", opts.Path)
	}

	// Extract -> layout -> compose -> render.
	data, err := ex.Extract(ctx, src)
	if err != nil {
		return fmt.Errorf("extract: %w", err)
	}
	lay, _ := layouts.Get(cfg.Visual.Layout)
	layoutRes, err := lay.Layout(ctx, data, layout.LayoutOptions{Seed: cfg.Seed})
	if err != nil {
		return fmt.Errorf("layout: %w", err)
	}
	sty, _ := styles.Get(cfg.Visual.Style)
	sc, err := sty.Compose(ctx, data, layoutRes, th, compose.ComposeOptions{
		Seed:   cfg.Seed,
		Width:  cfg.Canvas.Width,
		Height: cfg.Canvas.Height,
		Effects: compose.Effects{
			Glow:      cfg.Effects.Glow,
			Particles: cfg.Effects.Particles,
			Noise:     cfg.Effects.Noise,
			Vignette:  cfg.Effects.Vignette,
		},
	})
	if err != nil {
		return fmt.Errorf("compose: %w", err)
	}
	res, err := rend.Render(ctx, sc, render.RenderOptions{OutputPath: out})
	if err != nil {
		return fmt.Errorf("render: %w", err)
	}

	fmt.Fprintf(ro.Stdout, "veyra %s\n", Version)
	fmt.Fprintf(ro.Stdout, "  source     : %s\n", cfg.Source)
	fmt.Fprintf(ro.Stdout, "  style      : %s\n", cfg.Visual.Style)
	fmt.Fprintf(ro.Stdout, "  layout     : %s\n", cfg.Visual.Layout)
	fmt.Fprintf(ro.Stdout, "  theme      : %s\n", cfg.Theme)
	fmt.Fprintf(ro.Stdout, "  canvas     : %dx%d\n", cfg.Canvas.Width, cfg.Canvas.Height)
	fmt.Fprintf(ro.Stdout, "  seed       : %d\n", cfg.Seed)
	fmt.Fprintf(ro.Stdout, "  entities   : %d\n", len(data.Entities))
	fmt.Fprintf(ro.Stdout, "  output     : %s\n", res.OutputPath)
	fmt.Fprintf(ro.Stdout, "  layout rng : %d\n", randx.Derive(cfg.Seed, "layout"))
	return nil
}

// pickExtractor returns the first extractor that detects the source.
func pickExtractor(ctx context.Context, reg *registry.Registry[extractor.Extractor], src extractor.Source) (extractor.Extractor, bool) {
	for _, e := range reg.List() {
		if e.Detect(ctx, src).Detected {
			return e, true
		}
	}
	return nil, false
}

// rendererForPath infers the renderer ID from the output path extension:
// ".svg" -> svg, ".png" -> png, no extension -> png.
func rendererForPath(output string) (string, error) {
	if output == "" {
		return "png", nil
	}
	switch filepath.Ext(output) {
	case ".png":
		return "png", nil
	case ".svg":
		return "svg", nil
	default:
		return "", fmt.Errorf("output %q: unsupported extension (use .png or .svg)", output)
	}
}

func listIDs[T registry.Item](r *registry.Registry[T]) []string {
	items := r.List()
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID())
	}
	return ids
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `veyra %s
Procedural wallpapers from the structure of software.

Usage:
  veyra <path> [flags]

Flags:
  --source <name>   source to visualize (auto, filesystem)
  --style <name>    visual style (constellation, graph)
  --layout <name>   layout (radial)
  --theme <name>    theme id (tokyo-night, nord)
  --size WxH        canvas size, e.g. 3840x2160
  --seed N          explicit deterministic seed
  --output <path>   output file (.png or .svg; default veyra.png)
  -h, --help        show this help

Phase 2: constellation with glow, particles, gradient, and vignette.
`, Version)
}
