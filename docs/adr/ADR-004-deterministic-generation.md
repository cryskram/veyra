# ADR-004: Deterministic Generation Foundation

## Context

Veyra must be reproducible: same data + same config + same seed ⇒ same output.
AGENTS.md §7 requires explicit seeds, no global random state, and independent
deterministic streams per subsystem (layout, particles, noise, stars, effects).

## Decision

- The effective seed flows CLI → config → app as a single `int64` carried by
  `config.Seed`.
- `internal/randx` provides the **foundation hook only**:
  - `randx.Derive(base int64, name string) int64` — a stable per-subsystem sub-seed
    (FNV-1a over the name XORed with the base, then a splitmix64 finalizer).
    Offered for testing determinism and to lock the derivation contract.
  - `randx.New(seed int64) *rand.Rand` — a `math/rand/v2` PCG source for future use.
- The **named per-subsystem stream tree is NOT built yet**. The name keys
  (`layout`, `particles`, `noise`, `stars`, `effects`) are a naming contract
  pinned here and in AGENTS.md §7; the streams themselves land with their first
  consumer (Phase 1 layouts).
- Derivation is done at the single point where the effective config is resolved
  (currently `app.Run`), never scattered.

## Alternatives

- Build the full per-subsystem stream framework now: rejected; that is future
  functionality with no Phase 0 consumer (AGENTS.md §5).
- A doc-only "guarantee" with no code: rejected; PROJECT.md §30 wants foundational
  mechanics unit-tested, and an untested guarantee would drift.

## Consequences

- Determinism is testable today (`randx` unit tests) and reproducibly maintainable.
- Changing one subsystem's randomness cannot reorder another's once the streams
  exist, because derivation is keyed and centralized.
