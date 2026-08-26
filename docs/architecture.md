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

## Phase 0 packages

| Package | Responsibility |
| --- | --- |
| `internal/model` | Semantic Data IR: `Data`, `Entity`, `Relation`, `Group`, `Metric`, `Sequence` |
| `internal/scene` | Renderer-independent Scene IR: `Scene`, `Layer`, `Color` |
| `internal/extractor` | `Extractor` interface + options |
| `internal/layout` | `Layout` interface + `LayoutResult` |
| `internal/compose` | `Style` interface (mapping handled inside styles) |
| `internal/render` | `Renderer` interface |
| `internal/theme` | `Theme` interface, YAML loader, registry |
| `internal/config` | `.veyra.yaml` config + CLI overrides |
| `internal/registry` | Generic deterministic extension registry |
| `internal/randx` | Deterministic seed reconstruction primitives |
| `internal/cli` | Flag parsing (stdlib `flag` + reorder shim) |
| `internal/app` | Orchestration/wiring |
| `cmd/veyra` | CLI entry point |
| `themes/` | Built-in theme YAML (single source) |

## Determinism

The effective seed is resolved once in `app.Run` and flows CLI → config → app.
`randx.Derive(base, name)` yields stable per-subsystem sub-seeds; the named
streams themselves land with their first consumer (Phase 1). See ADR-004.

## Decisions

Architecture decisions live in `docs/adr/` (ADR-001 … ADR-005) with
Context / Decision / Alternatives / Consequences.
