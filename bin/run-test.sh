#!/bin/sh
# Bounded test runner: memory cap + 10s wall-clock kill.
set -e
ROOT="$(CDPATH= cd -- "$(dirname "$0")" && pwd)"
GOY="${GOY:-$ROOT/bin/goy}"
TEST="${1:?usage: run-test.sh <test.joy>}"
LIMIT_MB="${LIMIT_MB:-256}"

(
  ulimit -v "$((LIMIT_MB * 1024))" 2>/dev/null || true
  ulimit -m "$((LIMIT_MB * 1024))" 2>/dev/null || true
  # shellcheck disable=SC2086
  exec "$GOY" $GOY_FLAGS "$TEST"
) &
pid=$!
(sleep 10; kill -9 "$pid" 2>/dev/null) &
watch=$!
wait "$pid" 2>/dev/null
rc=$?
kill "$watch" 2>/dev/null || true
if [ "$rc" -eq 137 ] || [ "$rc" -eq 143 ]; then
  echo "KILLED after 10s (rc=$rc)"
  exit 124
fi
exit "$rc"