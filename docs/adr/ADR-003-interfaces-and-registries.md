# ADR-003: Extension Interfaces and Registries

## Context

Veyra must make extension boring: a new extractor, layout, style, renderer, or
theme should be added by implementing and registering it, never by editing a big
central switch statement. AGENTS.md prefers registries and small interfaces.

## Decision

- Define exactly the five interfaces with PROJECT.md's signatures (all serialize
  `context.Context`): `extractor.Extractor` (`Detect`/`Extract`),
  `layout.Layout`, `compose.Style`, `render.Renderer`, `theme.Theme`. Each has
  `ID() string` / `Name() string`. No extra methods; options structs carry only
  what Phase 0 needs (e.g. `Seed`).
- One small generic `registry.Registry[T]` (`Register`/`Get`/`List`) shared
  across domains. `List()` returns items sorted by ID for deterministic output.
  `Register` **errors on a duplicate ID** (a Phase 0 duplicate is a wiring bug
  and must fail fast).
- No package-level global state and no mutex in Phase 0: registration is a
  single-threaded wiring step under an explicit register-before-use contract.
  A mutex is added when Phase 1 introduces concurrent consumers.
- The "data mapping" stage (PROJECT.md §8) is **folded into styles** for now:
  mapping has no standalone Phase 0 consumer. It lives conceptually inside
  `compose.Style.Compose` and is revisited when a second mapping consumer exists.

## Alternatives

- A non-generic registry per domain: rejected as five copies of identical logic.
- Package-level globals with mutexes: rejected (global mutable state, AGENTS.md §1).
- A dedicated `mapping` package now: rejected (no consumer; premature).

## Consequences

- Adding a domain implementation is one type + one `Register` call.
- Duplicate-ID fail-fast and deterministic listing are guaranteed and tested.
- The no-mutex contract is documented and enforced by discipline until Phase 1.
