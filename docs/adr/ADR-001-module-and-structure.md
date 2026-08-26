# ADR-001: Module Path and Package Structure

## Context

Veyra starts Phase 0 with no remote, no org, and no `go.mod`. The Go toolchain
is `go1.26.4`. PROJECT.md §20 proposes a starting repository tree; AGENTS.md
demands minimal, non-speculative structure and no future functionality.

## Decision

- Module path: `github.com/cryskram/veyra` (a **provisional placeholder**, to be set
  to the real remote path before the first public release). A dot-qualified path
  keeps the module fetchable/distributable; `internal/` keeps every consumer
  private, so renaming is a go.mod edit plus mechanical import rewrites.
- `go` directive: `1.24` (satisfied by the installed toolchain; enables
  `math/rand/v2`).
- Only **non-empty** packages are created now: `cmd/veyra`,
  `internal/{model,scene,extractor,layout,compose,render,theme,config,app,cli,registry,randx}`,
  plus `themes/` and `docs/`.
- No `pkg/` (external plugin API is a later concern). No implementation
  subdirectories (`extractor/filesystem`, `layout/force`, `compose/constellation`,
  `render/svg`, `discovery`) until their implementations land. No separate
  `mapping` package (folded into `compose`, see ADR-003).

## Alternatives

- A bare `veyra` module path: rejected because dotless paths are local-only and
  cannot be `go install`/`go get`/tag-distributed.
- The full PROJECT.md §20 tree immediately: rejected; empty dirs are premature
  and would mislead.

## Consequences

- Cheap future rename; the scaffold is self-consistent and greenfield tests pass.
- New packages (a CLI adapter, a generic registry) were added beyond §20 where
  justified and testable; none speculative.
