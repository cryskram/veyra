# Veyra

> Procedural wallpapers generated from the structure of software, systems, and
> technical data.

Veyra is a developer-centric procedural visualization engine in Go. A project,
repository, dependency graph, cluster, AST, or other structured data becomes a
visual fingerprint you can use as a wallpaper.

**Status:** Phase 1 (filesystem graphs). `veyra <path>` extracts a filesystem
tree, lays it out radially, composes a themed graph scene, and renders a
deterministic PNG (or debuggable SVG). Rendering is intentionally basic;
constellation, glow, and particles land in Phase 2.

## Build & test

```bash
go build ./...
go test ./...
go vet ./...
```

## Usage

```bash
go run ./cmd/veyra -- . --seed 12345 --theme tokyo-night
# produces veyra.png in the current directory (1920x1080 default)

go run ./cmd/veyra -- . --output graph.svg        # parallel SVG debug artifact
go run ./cmd/veyra -- . --size 3840x2160 --seed 7 # 4K, deterministic
```

Same seed ⇒ byte-identical output (PNG and SVG). Flags override `.veyra.yaml`
values; supported flags: `--source`, `--style`, `--layout`, `--theme`, `--size`,
`--seed`, `--output`, `-h/--help`.

## Layout

- `internal/model` — semantic Data IR
- `internal/scene` — renderer-independent Scene IR (circles + lines)
- `internal/extractor/...` — extractors (filesystem)
- `internal/layout/...` — layouts (radial)
- `internal/compose/...` — styles (graph)
- `internal/render/...` — renderers (svg, raster/png)
- `internal/theme` — theme system (data-driven, YAML)
- `internal/registry` — deterministic extension registry
- `internal/config` — `.veyra.yaml` configuration
- `internal/randx` — deterministic seed primitives
- `internal/cli`, `internal/app`, `cmd/veyra` — CLI orchestration
- `themes/` — built-in theme YAML (single source)
- `docs/` — architecture notes and ADRs

See `docs/architecture.md` and `PROJECT.md`.
