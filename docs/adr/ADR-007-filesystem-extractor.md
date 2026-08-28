# ADR-007: Filesystem Extractor Semantics

## Context

Phase 1 needs a filesystem extractor whose output is deterministic, bounded, and
semantically useful for a "visual fingerprint" (PROJECT.md §4, §26). Large
repositories must not blow up the graph, and walk order must never leak into
output (PROJECT.md §23, AGENTS.md §7).

## Decision

- **Walk:** `filepath.WalkDir` (lexical order per directory → deterministic).
  Symlinks are never followed (skipped); non-regular files are skipped.
- **Skipped directories** (by base name, at any depth): `.git`, `.hg`, `.svn`,
  `.veyra`, `node_modules`. The parent directory of a skipped subtree remains a
  real entity (e.g. a project root containing `.git` still shows the root).
- **Entities:** directories and files. Attributes: `name`, `ext` (files),
  `depth` (slash-count of the relative path; root = `0`). Metrics:
  `size_bytes` (files), `file_count` (per-directory subtree file count, computed
  post-order so the root counts every kept file). No `line_count` yet
  (profile first, AGENTS.md §9).
- **Relations:** one `contains` edge per kept entity to its parent directory.
- **Entity cap:** `DefaultMaxEntities` (5000). When exceeded, entities are
  truncated deterministically — root always kept, then the lexicographically
  first entities by ID — and `Metadata.Extra["truncated"]` is set.
- **IDs:** relative slash paths (`"."` for the root). IDs are stable across
  runs and platforms because they come from paths, not walk order.
- **Detection:** any directory detects; `Detect` returns `Detected: true` with
  priority 1 (PROJECT.md §11).

## Alternatives

- Unbounded collection for repositories with millions of files: rejected;
  unbounded graphs would dominate layout/compose and memory.
- Reading `line_count` in Phase 1: rejected; no consumer yet and cheap to add
  later (AGENTS.md §5).
- Following symlinks: rejected; cycles would break determinism.

## Consequences

- Extraction is deterministic and bounded; the same tree always yields the same
  semantic graph.
- Hidden config directories (e.g. `.git`) stay out of the visual graph while
  their parent remains visible, which matches the "project fingerprint" intent.
- The cap and skip list are documented defaults; making them configurable is a
  later-phase change (do not build it now).
