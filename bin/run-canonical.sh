#!/usr/bin/env bash
# run-canonical.sh — execute all test/canonical/*.joy tests and diff
# against expected ${name}.out files.
#
# Requires:
#   - test/canonical/{*.joy,*.out}
#   - goy/bin/goy executable
#
# Banner lines emitted by auto-included usrlib / inilib / agglib
# are stripped before comparison.
# JOY_BIN=bin/joy runs the same goldens on joy1, from joy1/lib.

set -u

# Default ROOT = repo root (parent of bin/), overridable via env.
SCRIPT_DIR="$(CDPATH= cd -- "$(dirname "$0")" && pwd)"
ROOT="${ROOT:-$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)}"
TEST_DIR="${TEST_DIR:-$ROOT/test/canonical}"
JOY_LIB_DIR="${JOY_LIB_DIR:-$ROOT/lib}"
JOY_BIN="${JOY_BIN:-$ROOT/goy/bin/goy}"
export JOYLIB="${JOYLIB:-$ROOT:$ROOT/lib}"

pass=0
fail=0
miss=0

if [ ! -d "$TEST_DIR" ]; then
  echo "no canonical test dir at $TEST_DIR" >&2
  exit 2
fi

if [ ! -x "$JOY_BIN" ]; then
  echo "no interpreter at $JOY_BIN" >&2
  exit 2
fi

resolve_bin() {
  local bin="$1" dir target
  dir="$(CDPATH= cd -- "$(dirname "$bin")" && pwd)"
  bin="$dir/$(basename "$bin")"
  if [ -L "$bin" ]; then
    target="$(readlink "$bin")"
    case "$target" in
      /*) bin="$target" ;;
      *) bin="$dir/$target" ;;
    esac
    dir="$(CDPATH= cd -- "$(dirname "$bin")" && pwd)"
    bin="$dir/$(basename "$bin")"
  fi
  printf '%s\n' "$bin"
}

JOY_BIN_ABS="$(resolve_bin "$JOY_BIN")"
RUN_DIR="$ROOT"
if [ "$JOY_BIN_ABS" = "$ROOT/joy1/bin/joy" ]; then
  RUN_DIR="$ROOT/joy1/lib"
fi

strip_banner() {
  awk '
    /^usrlib  is loaded$/ || /^inilib  is loaded$/ || /^agglib  is loaded$/ { next }
    { print }
  '
}

for tf in "$TEST_DIR"/*.joy; do
  [ -f "$tf" ] || continue
  name="$(basename "$tf" .joy)"
  expected="$TEST_DIR/$name.out"
  if [ ! -f "$expected" ]; then
    printf "  %-40s [no expected]\n" "$name"
    miss=$((miss+1))
    continue
  fi
  # goy runs from ROOT with the joy1 prelude. joy1 runs from joy1/lib.
  if [ "$JOY_BIN_ABS" = "$ROOT/joy1/bin/joy" ]; then
    actual=$( ( cd "$RUN_DIR" && "$JOY_BIN_ABS" "$tf" 2>&1 ) | strip_banner )
  else
    actual=$( ( cd "$RUN_DIR" && "$JOY_BIN_ABS" -L joy1 "$tf" 2>&1 ) | strip_banner )
  fi

  printf "  %-40s" "$name"
  if [ "$actual" = "$(cat "$expected")" ]; then
    echo "PASS"
    pass=$((pass+1))
  else
    echo "FAIL"
    fail=$((fail+1))
  fi
done

echo "---"
echo "Results: $pass pass / $fail fail / $miss missing  (total $((pass+fail+miss)))"
