# ADR-006: Phase 1 Rendering — Scene to PNG/SVG

## Context

Phase 1 must produce a technically meaningful image from `veyra .` with no
"beautiful yet" requirement (PROJECT.md §31). The Scene IR has no primitives, and
no renderer exists. The contested decision was how to go Scene → PNG: an in-house
rasterizer, a pure-Go graphics dependency, or an external converter.

## Decision

- **PNG = in-house deterministic rasterizer**, writing via stdlib `image/png`.
  The rasterizer implements the closed primitive set (background fill, circles,
  lines) with integer bboxes and distance-based coverage, so output is
  byte-identical across runs and platforms.
- **SVG = separate deterministic emitter** (stdlib only, fixed three-decimal
  float formatting), registered as a parallel debug/snapshot artifact. PNG is
  **never routed through SVG**: there is no mature pure-Go SVG rasterizer, and
  that route would collapse back into an external converter.
- Both renderers are Scene-IR consumers registered as `svg` and `png`. The
  backend is chosen by the `--output` extension (`.svg` → svg, `.png`/empty →
  png; anything else is a descriptive error).
- **Closed primitive set:** `Circle` + `Line` (+ the scene background, which is
  rasterizer-internal). No `Rect`, no `scene.Text` — neither has a Phase-1
  producer; they land with their first consumer (labels and richer geometry,
  Phase 2). A zero `Layer.Opacity` means unset (fully opaque) in both renderers.
- **Coordinate contract:** layouts emit positions normalized to a unit box
  [0,1]; styles scale them into the canvas (`ComposeOptions` gains Width/Height);
  the Scene holds final pixel dimensions; renderers read `scene.Width/Height`.
  `RenderOptions.Width/Height` were therefore **removed** (single source of
  truth, ADR consistency). Node radius is a style-side scalar, never in
  `LayoutResult`.
- **Determinism:** compose iterates entities in sorted-ID order; the radial
  layout derives its stream with the pinned `randx.Derive(seed, "layout")` key
  (ADR-004). Snapshot (SVG) and pixel-presence (PNG) tests lock this in.
- **External converters are rejected** (cross-platform/scriptable CLI).

## Alternatives

- `srwiley/rasterx` + `golang.org/x/image` (or `fogleman/gg`): deferred. The
  first consumers would churn the Scene IR, and AGENTS.md §5/§10 forbid
  premature dependencies. Escalation gate: Phase-2 effects (glow, gradients,
  particles, vignette) or benchmark evidence of the hand-rolled path being a
  bottleneck triggers a fresh dependency review.
- `tdewolff/canvas` as a universal graphics layer: rejected; it absorbs the
  whole graphics domain and shrinks the renderer boundary.
- SVG → PNG via an external binary: rejected (platform dependence).

## Consequences

- Zero new runtime dependencies in Phase 1; rendering is fully deterministic and
  testable.
- Phase 2 will likely revisit the rasterizer with evidence (the deferral is
  explicit, not permanent).
- The primitive set is an ADR-recorded contract shared by both renderers, so
  changes are intentional and coordinate-tracked.
