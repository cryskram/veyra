#!/usr/bin/env bash
#
# render.sh — test Veyra on a folder: build once, render, and verify
# determinism (and theme independence by rendering both built-in themes).
#
# Usage:
#   scripts/render.sh <folder> [options]
#
# Options:
#   --seed N        deterministic seed                          (default 42)
#   --size WxH      canvas size                                 (default 1920x1080)
#   --style NAME    constellation (default) | graph
#   --theme NAME    render only this theme; omit to render BOTH tokyo-night and
#                   nord so you can compare theme independence visually
#   --out DIR       output directory                            (default .renders/)
#   --no-check      skip the byte-for-byte determinism check
#   --keep-binary   reuse the built binary pinned in $OUTDIR/.bin
#   -h, --help      show this help
#
# Exit code is non-zero if a render fails or a determinism check fails.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

SEED=42
SIZE="1920x1080"
STYLE="constellation"
THEME=""
OUTDIR="$ROOT/.renders"
CHECK=1
KEEP=0

case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) EXE=.exe ;;
  *) EXE="" ;;
esac

fail(){ printf '✗ %s\n' "$*" >&2; exit 1; }
say(){ printf '✓ %s\n' "$*"; }

usage() {
  sed -n 's/^# \?//p' "$0" | sed -n '3,/^$/p'
  exit 0
}

while [[ "$#" -gt 0 ]]; do
  case "$1" in
    --seed) SEED="$2"; shift 2 ;;
    --size) SIZE="$2"; shift 2 ;;
    --style) STYLE="$2"; shift 2 ;;
    --theme) THEME="$2"; shift 2 ;;
    --out) OUTDIR="$2"; shift 2 ;;
    --no-check) CHECK=0; shift ;;
    --keep-binary) KEEP=1; shift ;;
    -h|--help) usage ;;
    -*) fail "unknown option: $1 (see --help)" ;;
    *) FOLDER="$1"; shift ;;
  esac
done

[[ -n "${FOLDER:-}" ]] || usage
[[ -d "$FOLDER" ]] || fail "not a directory: $FOLDER"

if [[ -n "$THEME" ]]; then
  THEMES=("$THEME")
else
  THEMES=(tokyo-night nord)
fi

mkdir -p "$OUTDIR"
if [[ "$KEEP" == 1 && -x "$OUTDIR/.bin/veyra$EXE" ]]; then
  BIN="$OUTDIR/.bin/veyra$EXE"
else
  BINDIR="$(mktemp -d)" || fail "mktemp failed"
  trap 'rm -rf "$BINDIR"' EXIT
  printf 'building veyra... '
  go build -o "$BINDIR/veyra$EXE" ./cmd/veyra || fail "build failed"
  BIN="$BINDIR/veyra$EXE"
  echo "done"
fi

say "folder: $FOLDER"
say "config: style=$STYLE size=$SIZE seed=$SEED themes=${THEMES[*]}"
echo

status=0
for th in "${THEMES[@]}"; do
  base="$OUTDIR/${th}-${STYLE}-${SIZE}-seed${SEED}"
  out="$base.png"

  "$BIN" "$FOLDER" --seed "$SEED" --size "$SIZE" --style "$STYLE" --theme "$th" \
      --output "$out" >/dev/null || fail "render failed for theme $th"
  say "rendered $th -> $out"

  if [[ "$CHECK" == 1 ]]; then
    check="$base.DETERMINISM.png"
    "$BIN" "$FOLDER" --seed "$SEED" --size "$SIZE" --style "$STYLE" --theme "$th" \
        --output "$check" >/dev/null
    if cmp -s "$out" "$check"; then
      say "determinism ($th): byte-identical ✓"
      rm -f "$check"
    else
      printf '✗ determinism FAILED for theme %s (outputs differ)\n' "$th" >&2
      status=1
    fi
  fi
done

echo
if [[ "$status" == 0 ]]; then
  say "done. outputs in $OUTDIR/ (open them to inspect)."
else
  fail "one or more checks failed"
fi
exit 0