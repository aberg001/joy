#!/bin/sh
# Test runner for Joy (goy).
# Usage: runtests.sh [test-dir...]
# Runs all .joy files in each test-dir, categorises pass/error/crash.
# Exits non-zero if any test fails.
# Environment: GOY_FLAGS holds extra flags for goy (e.g. GOY_FLAGS="-L grmlib").

ROOT="$(CDPATH= cd -- "$(dirname "$0")" && pwd)"
GOY="${GOY:-$ROOT/bin/goy}"
LIMIT_MB="${LIMIT_MB:-256}"

if [ ! -x "$GOY" ]; then
  echo "goy binary not found at $GOY" >&2
  echo "Run  make  first" >&2
  exit 1
fi

pass=0
error=0
crash=0

run_one() {
  tf="$1"
  (
    ulimit -v "$((LIMIT_MB * 1024))" 2>/dev/null || true
    ulimit -m "$((LIMIT_MB * 1024))" 2>/dev/null || true
    # shellcheck disable=SC2086
    exec "$GOY" $GOY_FLAGS "$tf"
  ) &
  pid=$!
  (sleep 10; kill -9 "$pid" 2>/dev/null) &
  watch=$!
  wait "$pid" 2>/dev/null
  rc=$?
  kill "$watch" 2>/dev/null || true
  name="$(basename "$tf")"
  if [ "$rc" -ge 124 ]; then
    echo "  CRASH $name  (killed, rc=$rc)"
    crash=$((crash + 1))
  else
    if [ "$rc" -ne 0 ]; then
      echo "  CRASH $name  (exit=$rc)"
      crash=$((crash + 1))
    fi
  fi
}

for dir in "$@"; do
  for tf in "$dir"/*.joy; do
    [ -f "$tf" ] || continue
    name="$(basename "$tf")"
    printf "  %-40s" "$name"
    # shellcheck disable=SC2086
    output=$("$GOY" $GOY_FLAGS "$tf" 2>&1)
    rc=$?
    if [ "$rc" -ne 0 ]; then
      echo "CRASH (exit=$rc)"
      crash=$((crash + 1))
      [ "${VERBOSE:-0}" != 0 ] && echo "$output" | head -20
    elif echo "$output" | grep -q 'run time error'; then
      err_count=$(echo "$output" | grep -c 'run time error')
      echo "ERROR($err_count)"
      error=$((error + 1))
      [ "${VERBOSE:-0}" != 0 ] && echo "$output" | head -20
    else
      echo "PASS"
      pass=$((pass + 1))
    fi
  done
done

total=$((pass + error + crash))
echo "---"
echo "Results: $pass pass / $error error / $crash crash  (total $total)"

# exit non-zero if any test failed
[ "$error" -eq 0 ] && [ "$crash" -eq 0 ]
