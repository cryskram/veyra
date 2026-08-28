# Architecture

> Veyra is a developer-centric procedural visualization engine in Go that turns
> technical data into high-resolution wallpapers.

## Pipeline

```text
Data Source
  → Extractor        (meaning)
  → Semantic Data IR (internal/model)
  → Layout           (structure)
  → Style / Compose  (visual interpretation; theme input)
  → Scene IR         (internal/scene)
  → Renderer         (graphics)
  → Wallpaper Export
```

## Boundary rules (AGENTS.md §3 / PROJECT.md §6)

- **Extractors** understand data; never pixels, renderers, styles, or themes.
- **Semantic IR** describes *meaning*; has no coordinates, colors, or SVG.
- **Layouts** determine spatial structure; no rendering logic.
- **Styles** reinterpret data visually; work across themes; know no specific theme.
- **Themes** supply semantic color roles; independent of source and style.
- **Renderers** consume the Scene IR; know nothing about data sources.

## Package map

| Package | Responsibility |
| --- | --- |
| `internal/model` | Semantic Data IR: `Data`, `Entity`, `Relation`, `Group`, `Metric`, `Sequence` |
| `internal/scene` | Scene IR: `Scene`, `Layer`, `Color`, closed primitives `Circle` + `Line` |
| `internal/extractor` | `Extractor` interface + options |
| `internal/extractor/filesystem` | Filesystem extractor (dirs/files, `contains` edges, caps) |
| `internal/layout` | `Layout` interface + `LayoutResult` (normalized positions) |
| `internal/layout/radial` | Deterministic radial layout (rings by depth, seeded) |
| `internal/compose` | `Style` interface (mapping handled inside styles) |
| `internal/compose/graph` | First style: graph drawing (size → radius, tree → edges, roles → colors) |
| `internal/render` | `Renderer` interface |
| `internal/render/svg` | Deterministic SVG emitter (parallel debug/snapshot artifact) |
| `internal/render/raster` | In-house deterministic PNG rasterizer |
| `internal/theme` | `Theme` interface, YAML loader, registry |
| `internal/config` | `.veyra.yaml` config, defaults, merge, CLI overrides |
| `internal/registry` | Generic deterministic extension registry |
| `internal/randx` | Deterministic seed primitives |
| `internal/cli` | Flag parsing (stdlib `flag` + reorder shim) |
| `internal/app` | Orchestration/wiring |
| `cmd/veyra` | CLI entry point |
| `themes/` | Built-in theme YAML (single source) |

## Coordinates

Layouts emit positions normalized to a unit box [0,1]; styles scale them into
the canvas (`ComposeOptions.Width/Height`); the Scene holds final pixel
dimensions; renderers read `scene.Width/Height` (ADR-006).

## Determinism

The effective seed is resolved once in `app.Run` and flows CLI → config → app.
`randx.Derive(base, name)` yields stable per-subsystem sub-seeds; the radial
layout is the first real consumer of the pinned `"layout"` key (ADR-004).
Same seed ⇒ byte-identical PNG/SVG output.

## Decisions

Architecture decisions live in `docs/adr/` (ADR-001 … ADR-007) with
Context / Decision / Alternatives / Consequences.
