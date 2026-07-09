#!/usr/bin/env bash
# run-canonical.sh — execute all test/canonical/*.joy tests via the
# provided joy1 binary and diff against expected ${name}.out files.
#
# Requires:
#   - /Users/aberg/Dev/joy/goy/test/canonical/{*.joy,*.out}
#   - $JOY_BIN (default /Users/aberg/Dev/joy/joy1/bin/joy) executable
#
# Each test is run from joy1/lib/ so usrlib.joy's "include usrlib" find
# path resolves.  Banner lines emitted by auto-included usrlib /
# inilib / agglib are stripped before comparison.

set -u

ROOT="${ROOT:-/Users/aberg/Dev/joy/goy}"
TEST_DIR="${TEST_DIR:-$ROOT/test/canonical}"
JOY_LIB_DIR="${JOY_LIB_DIR:-/Users/aberg/Dev/joy/joy1/lib}"
JOY_BIN="${JOY_BIN:-/Users/aberg/Dev/joy/joy1/bin/joy}"
JOY_OUT="$TEST_DIR/.run.tmp.joy"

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
  cp "$tf" "$JOY_LIB_DIR/$name.joy"
  actual=$( ( cd "$JOY_LIB_DIR" && "$JOY_BIN" "$name.joy" 2>&1 ) | strip_banner )
  rm -f "$JOY_LIB_DIR/$name.joy"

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
