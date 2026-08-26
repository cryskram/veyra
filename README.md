# Veyra

> Procedural wallpapers generated from the structure of software, systems, and
> technical data.

Veyra is a developer-centric procedural visualization engine in Go. A project,
repository, dependency graph, cluster, AST, or other structured data becomes a
visual fingerprint you can use as a wallpaper.

**Status:** Phase 0 (foundation). The module, Data & Scene IRs, extension
interfaces, registries, config, theme loader, and CLI skeleton exist. Actual
extraction and rendering land in Phase 1+.

## Build & test

```bash
go build ./...
go test ./...
go vet ./...
```

## Usage

Phase 0 ships a CLI skeleton that resolves configuration and validates the wiring:

```bash
go run ./cmd/veyra -- . --seed 12345 --theme nord
```

Rendering is added in Phase 1; until then the command prints the resolved,
deterministic configuration.

## Layout

- `internal/model` — semantic Data IR
- `internal/scene` — renderer-independent Scene IR
- `internal/extractor|layout|compose|render` — extension interfaces
- `internal/theme` — theme system (data-driven, YAML)
- `internal/registry` — deterministic extension registry
- `internal/config` — `.veyra.yaml` configuration
- `internal/randx` — deterministic seed primitives
- `internal/cli`, `internal/app`, `cmd/veyra` — CLI orchestration
- `themes/` — built-in theme YAML (single source)
- `docs/` — architecture notes and ADRs

See `docs/architecture.md` and `PROJECT.md`.
