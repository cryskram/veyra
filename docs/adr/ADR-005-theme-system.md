# ADR-005: Theme System

## Context

Themes must be first-class, data-driven, and independent of styles, extractors,
and renderers. A renderer must ask a theme for semantic roles and never hard-code
a theme name or palette. AGENTS.md requires two visually *distinct* themes to
demonstrate that one style works with many themes.

## Decision

- `internal/theme` defines `ColorRole` semantic roles (background, foreground,
  primary, secondary, accent, muted, node, edge, grid, glow, particle, ...) and a
  `Theme` interface: `ID()`, `Name()`, `Color(role)`, `Style()`.
- `themes/*.yaml` at the repo root is the **single source of truth**, tracked in
  git. The loader (`internal/theme.Load*`) parses YAML into a palette of semantic
  roles plus a coarse `ThemeStyle` (glow, edges, nodes, particles defaults).
- Built-in pair for Phase 0 is **Tokyo Night + Nord**: two genuinely distinct
  palettes (cool indigo-blue vs muted arctic-blue), chosen to satisfy the
  distinctness proof rather than two Tokyo Night variants. The formal
  "shared style across themes" proof happens in Phase 2 once a style/renderer
  exists; Phase 0 commits the pair, parsed, validated, and registered.
- Colors are validated as `#rrggbb`. Unknown palette roles are tolerated so the
  schema can evolve without breaking later files.
- `go:embed` of themes is **deferred**: no binary is shipped in Phase 0, and a
  separate embed copy under `internal/` would duplicate the single source. Embed
  lands in Phase 1 with the first distributable binary.

## Alternatives

- Tokyo Night + Tokyo Night Storm as the pair: rejected; not visually distinct
  enough to be evidence for style/theme independence.
- Embedding a copy in `internal/theme`: rejected; violates single-source and adds
  nothing until a binary ships.

## Consequences

- Renderers stay theme-agnostic; adding a theme is adding one YAML file and
  registering it.
- User/project theme discovery, precedence/override, and validation are Phase 6
  (PROJECT.md §5.3) and do not change this Phase 0 registry contract.
