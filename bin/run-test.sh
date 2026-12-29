#!/bin/sh
# Bounded test runner: memory cap + 10s wall-clock kill.
# goy runs in the foreground via exec so it keeps the caller's TTY
# (needed for term-size / term-raw). A background sleep kills this
# process (same PID after exec) if the test hangs.
set -e
BIN_DIR="$(CDPATH= cd -- "$(dirname "$0")" && pwd)"
# Script lives in repo/bin/; goy binary is bin/goy -> ../goy/bin/goy
ROOT="$(CDPATH= cd -- "$BIN_DIR/.." && pwd)"
GOY="${GOY:-$BIN_DIR/goy}"
TEST="${1:?usage: run-test.sh <test.joy>}"
# Resolve test path relative to repo root when not absolute
case "$TEST" in
  /*) ;;
  *) TEST="$ROOT/$TEST" ;;
esac
LIMIT_MB="${LIMIT_MB:-256}"

ulimit -v "$((LIMIT_MB * 1024))" 2>/dev/null || true
ulimit -m "$((LIMIT_MB * 1024))" 2>/dev/null || true

cd "$ROOT" || exit 1
export JOYLIB="${JOYLIB:-$ROOT:$ROOT/lib}"

# After exec, this shell is replaced by goy but keeps the same PID.
# The watch only fires kill if that PID is still alive after 10s.
target_pid=$$
(
  sleep 10
  if kill -0 "$target_pid" 2>/dev/null; then
    kill -9 "$target_pid" 2>/dev/null || true
    echo "Test $TEST killed after watchdog timeout."
  fi
) &

# shellcheck disable=SC2086
exec "$GOY" -L joy1 $GOY_FLAGS "$TEST"
