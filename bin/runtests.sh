#!/bin/bash
# Test runner for goy
# Usage: ./runtests.sh [--all | --lib | --prim]

set -e

GOY="./bin/goy"
OUTFILE="testout.txt"
# Run from goy/. JOYLIB replaces the default path, so name the repo root
# (usrlib.joy) and the library directories.
ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
export JOYLIB="${JOYLIB:-$ROOT:$ROOT/lib:$ROOT/goy/lib}"
: > "$OUTFILE"

lib_tests=(test/*.joy)
prim_tests=(test/primitive/*.joy)

run_all=false
run_lib=false
run_prim=false

case "${1:---all}" in
  --all)  run_all=true ;;
  --lib)  run_lib=true ;;
  --prim) run_prim=true ;;
  *) echo "Usage: $0 [--all | --lib | --prim]"; exit 1 ;;
esac

if $run_all; then run_lib=true; run_prim=true; fi

total=0
passed=0
failures=()

run_tests() {
  local dir="$1" prefix="$2"
  shift 2
  for f in "$@"; do
    base=$(basename "$f")
    name="${prefix}${base}"
    abs="$(CDPATH= cd -- "$(dirname "$f")" && pwd)/$base"
    echo "=== $name ===" >> "$OUTFILE"
    total=$((total + 1))
    if output=$(echo "\"$abs\" include" | "$GOY" -L joy1 2>&1); then
      echo "$output" >> "$OUTFILE"
      passed=$((passed + 1))
    else
      echo "$output" >> "$OUTFILE"
      failures+=("$name")
    fi
  done
}

if $run_lib; then
  run_tests "test" "" "${lib_tests[@]}"
fi

if $run_prim; then
  run_tests "test/primitive" "primitive/" "${prim_tests[@]}"
fi

echo "====================" >> "$OUTFILE"
echo "Results: $total tests, $passed passed, $((total - passed)) failed" >> "$OUTFILE"

if [ ${#failures[@]} -gt 0 ]; then
  echo "${#failures[@]} test(s) failed:"
  for f in "${failures[@]}"; do echo "  $f"; done
  echo "Full output in $OUTFILE"
  exit 1
else
  echo "All $total tests passed. Full output in $OUTFILE."
  exit 0
fi
