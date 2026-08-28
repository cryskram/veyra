# ADR-008: Phase 2 Effects — Constellation, Glow, Particles, Gradient, Vignette

## Context

Phase 2's goal is an image "one would actually want as a wallpaper" (PROJECT.md
§31): Constellation style plus glow, particles, gradient, and vignette. ADR-006
set an explicit escalation gate: Phase-2 effects are the trigger to re-review
adopting a raster dependency (`srwiley/rasterx` + `golang.org/x/image`, `gg`, or
`tdewolff/canvas`). This ADR records that the gate was exercised and the verdict.

## Decision

- **Stay in-house (option (a)); no new dependencies.** A council (oracle +
  reviewer, two passes) cost-modeled 4K (3840×2160 ≈ 8.29 MP): the Phase-2
  effects are buffer/pixel work (gradient lerp, radial falloff, per-pixel
  vignette) that must be hand-written on any path; rasterx/gg/x-image buy path
  curves and fonts, none of which Phase 2 consumes. Their only unmissable trap —
  a naive radius-24 kernel blur over 8.29 MP (~2×10^10 ops) — is avoided by
  design, not by a library.
- **Glow = per-node additive radial-falloff halo**, drawn over each node's
  clamped bbox immediately before the nodes pass, using the saturating additive
  blend (sibling of the alpha-over `blend` in `raster.go`). Falloff is
  `a = Intensity / (1 + (d/rg)^2)` — no `exp`, fully deterministic, and visually
  it is the analytic result of blurring a small emissive disc (point-sprite
  bloom). Cost is O(glowing nodes × bbox px); with the ADR-007 entity cap and a
  glowing subset (directories + large files), painted area stays ~10^6–10^7 px
  at 4K.
- **Render passes are an explicit sequence** in `raster.Draw`:
  `drawBackground` (solid or radial gradient) → `drawGlow` → `drawLayers`
  (alpha-over, layer order) → `applyVignette`. No pipeline abstraction, no
  per-layer buffers (none has a layer-level blur producer yet).
- **Scene IR additions (consumer-backed, additive):** `Scene.Gradient` (nil =
  solid), `Circle.Glow` (nil = none), `Scene.Vignette` (0 = off). Particles
  reuse `Circle` — no new type. No `Rect`, no `Text`.
- **Background gradient is a composition choice over existing roles**
  (`Background` → `Muted`, radial, centered on the root node), gated by the
  existing `visual.background` string (`"solid"` | `"gradient"`, both themes set
  `gradient`). No new palette role; style/theme independence preserved.
- **Per-subsystem streams now live:** `stars` (star field), `effects`
  (appearance jitter), and the existing `layout`. `particles`/`noise` remain
  reserved keys for their first consumers. Streams are independent by
  construction (`randx.Derive` is a pure keyed function; every consumer seeds
  its own PCG), and the **golden layout snapshot test** (`radial/golden_test.go`)
  locks Phase-1 `layout` output against any future stream addition.
- **Effects config:** `config.Effects` (Glow, Particles, Noise, Vignette) is
  carried into styles via a mirror `compose.Effects` in `ComposeOptions` —
  closing the producer-without-consumer. **No new CLI flags**; effects are tuned
  via `.veyra.yaml` and theme `visual:` settings (AGENTS.md §11 flag list is
  unchanged).
- **Text/labels deferred again** (no consumer; font rasterization would break
  byte-determinism and force a dependency). A font path gets its own ADR when a
  producer exists.
- **4K budget gate (ADR-006 restated):** if a dense 4K pipeline render
  (layout+compose+raster, full-scene effects) exceeds ~4 s single-threaded on
  reference hardware, re-open the dependency review. CI asserts **functional**
  4K only (render, decode, dimensions, determinism) — timing is machine-flaky;
  `BenchmarkRaster4K` is the measured release artifact.
- **Plan B (recorded, not built):** if the visual gate rejects the halo look
  (dense overlapping glows), the fallback is a bbox-bounded 3-pass separable
  stack blur over a glow layer — O(N), still in-house.

## Alternatives

- Adopt rasterx/gg/x-image now: rejected (no curve/font consumer; buffer effects
  must be hand-written on any path; AGENTS.md §5/§10).
- Per-layer RGBA buffers + blur as the Phase-2 glow: rejected in cross-exam; the
  per-node falloff is a smaller diff, byte-deterministic, SVG-parallel, and
  bounded at 4K. Buffers+blur is Plan B behind the visual gate.
- A `background_alt` palette role for gradients: rejected; deriving endpoints
  from existing roles is a smaller, schema-free change (Phase 6 theme ecosystem
  can add distinct gradient tones when a theme author needs one).

## Consequences

- Phase 2 stays zero-dependency and byte-deterministic; the dependency deferral
  from ADR-006 is now evidence-backed and falsifiable (benchmark + visual gate).
- Both renderers implement the same scene contract for effects; SVG mirrors glow
  with halo circles and gradient/vignette with native radial gradients (no
  feGaussianBlur), so the debug artifact stays self-contained and deterministic.
- The independence proof (AGENTS.md §6) is now a CI test: same data + seed with
  Tokyo Night vs Nord yields identical geometry and different colors.
- Future effect consumers (layer-level blur, labels, curves) each get their own
  ADR decision; the in-house path is not presumed permanent.
