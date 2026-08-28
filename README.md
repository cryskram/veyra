# Veyra

> Procedural wallpapers generated from the structure of software, systems, and
> technical data.

Veyra is a developer-centric procedural visualization engine in Go. A project,
repository, dependency graph, cluster, AST, or other structured data becomes a
visual fingerprint you can use as a wallpaper.

**Status:** Phase 2 (constellation + effects). `veyra <path>` extracts a
filesystem tree, lays it out radially, and renders a deterministic constellation
wallpaper — seeded star field, radial gradient background, per-node glow,
particles, and vignette — via a zero-dependency in-house PNG rasterizer. Git and
dependency sources land in Phases 3–4.

## Build & test

```bash
go build ./...
go test ./...
go vet ./...
go test -bench=BenchmarkRaster4K ./internal/render/raster
```

## Usage

```bash
go run ./cmd/veyra -- . --seed 12345 --theme tokyo-night   # → veyra.png (constellation)
go run ./cmd/veyra -- . --style graph                      # explicit graph style
go run ./cmd/veyra -- . --output debug.svg                 # parallel SVG debug artifact
go run ./cmd/veyra -- . --size 3840x2160 --seed 7          # 4K, deterministic
```

Same seed ⇒ byte-identical output (PNG and SVG). Flags override `.veyra.yaml`
values. Supported flags: `--source`, `--style`, `--layout`, `--theme`, `--size`,
`--seed`, `--output`, `-h/--help`. Effects (glow, particles, noise, vignette)
are tuned via `.veyra.yaml` and theme `visual:` settings — no effect flags.

## Layout

- `internal/model` — semantic Data IR
- `internal/scene` — renderer-independent Scene IR (circles + lines; gradient/glow/vignette)
- `internal/extractor/...` — extractors (filesystem)
- `internal/layout/...` — layouts (radial)
- `internal/compose/...` — styles (constellation, graph)
- `internal/render/...` — renderers (svg, raster/png)
- `internal/theme` — theme system (data-driven, YAML)
- `internal/registry` — deterministic extension registry
- `internal/config` — `.veyra.yaml` configuration
- `internal/randx` — deterministic seed primitives
- `internal/cli`, `internal/app`, `cmd/veyra` — CLI orchestration
- `themes/` — built-in theme YAML (single source)
- `docs/` — architecture notes and ADRs

See `docs/architecture.md` and `PROJECT.md`.
