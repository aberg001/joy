#!/usr/bin/env bash
# run-canonical.sh — execute all test/canonical/*.joy tests via the
# joy1 binary and diff against expected ${name}.out files.
#
# Requires:
#   - test/canonical/{*.joy,*.out}
#   - bin/joy executable
#
# Banner lines emitted by auto-included usrlib / inilib / agglib
# are stripped before comparison.

set -u

# Default ROOT = repo root (parent of bin/), overridable via env.
SCRIPT_DIR="$(CDPATH= cd -- "$(dirname "$0")" && pwd)"
ROOT="${ROOT:-$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)}"
TEST_DIR="${TEST_DIR:-$ROOT/test/canonical}"
JOY_LIB_DIR="${JOY_LIB_DIR:-$ROOT/lib}"
JOY_BIN="${JOY_BIN:-$ROOT/goy/bin/goy}"

pass=0
fail=0
miss=0

if [ ! -d "$TEST_DIR" ]; then
  echo "no canonical test dir at $TEST_DIR" >&2
  exit 2
fi

if [ ! -x "$JOY_BIN" ]; then
  echo "no joy1 binary at $JOY_BIN" >&2
  exit 2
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
  # Run from ROOT directory so paths in argv are consistent
  actual=$( ( cd "$ROOT" && "$JOY_BIN" "$tf" 2>&1 ) | strip_banner )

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
