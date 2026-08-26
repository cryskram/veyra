# ADR-002: Semantic Data IR and Scene IR

## Context

The semantic model is the most important architectural component. It must
represent *meaning*, never pixels, coordinates, renderers, or themes. The Scene
IR is renderer-independent graphical intent produced after composition.

## Decision

- `internal/model` defines the semantic IR as in PROJECT.md §7: `Data`
  (Metadata, Entities, Relations, Groups, Sequences, Metrics), with typed
  `EntityID` and `RelationID` (string aliases for safety without machinery).
  Attribute/metric maps stay `map[string]any` / `map[string]float64` and are
  intentionally flexible.
- `internal/scene` defines a minimal renderer-independent Scene IR: `Scene`
  (dimensions, background, ordered `Layer`s) and `Color`. Geometry, effects,
  primitives are deferred until the first style/renderer consumes them.
- Neither IR imports the other's domain or any rendering/theme package.

## Alternatives

- Single mega `model` package hosting everything: rejected; violates package
  boundaries.
- Rigid typed IRs for every concept now: rejected; PROJECT.md warns against
  creating hundreds of rigid types too early.

## Consequences

- Extractors stay data-only; renderers stay graphics-only; the gap between them
  is filled by layouts and styles.
- The IRs are intentionally thin and will grow only when a consumer needs the
  next field.
