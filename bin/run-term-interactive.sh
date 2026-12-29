#!/bin/sh
# Run a Joy term test inside tmux so stdin/stdout are a real TTY.
# Usage: bin/run-term-interactive.sh [test.joy]
# Default: goy/test/primitive/term-interactive.joy
#
# If the test waits for getkey ("press a key"), this script feeds 'x'
# after the prompt appears so it can finish unattended.
set -e
BIN_DIR="$(CDPATH= cd -- "$(dirname "$0")" && pwd)"
ROOT="$(CDPATH= cd -- "$BIN_DIR/.." && pwd)"
GOY="${GOY:-$BIN_DIR/goy}"
TEST="${1:-goy/test/primitive/term-interactive.joy}"
case "$TEST" in
  /*) ;;
  *) TEST="$ROOT/$TEST" ;;
esac
SESSION="${GOY_TMUX_SESSION:-goy-term}"
export JOYLIB="${JOYLIB:-$ROOT:$ROOT/lib:$ROOT/goy/lib}"

tmux has-session -t "$SESSION" 2>/dev/null && tmux kill-session -t "$SESSION"

tmux new-session -d -s "$SESSION" -x 100 -y 30 -c "$ROOT"

# Run goy with the test as argv so stdin remains the pane TTY
tmux send-keys -t "$SESSION" "export JOYLIB='$JOYLIB'; clear; '$GOY' -L joy1 '$TEST'; echo EXIT:\$?" Enter

# Wait for getkey prompt or EXIT; send a key if still waiting
i=0
sent_key=0
while [ "$i" -lt 80 ]; do
  sleep 0.25
  pane="$(tmux capture-pane -t "$SESSION" -p 2>/dev/null || true)"
  if echo "$pane" | grep -q 'EXIT:'; then
    break
  fi
  if [ "$sent_key" -eq 0 ] && echo "$pane" | grep -q 'press a key'; then
    # Literal key into the pane (stdin of goy in raw mode)
    tmux send-keys -t "$SESSION" -l 'x'
    sent_key=1
  fi
  i=$((i + 1))
done

echo "======== tmux pane capture ($SESSION 100x30) ========"
tmux capture-pane -t "$SESSION" -p -S -100
echo "======== end capture ========"
if [ "$sent_key" -eq 1 ]; then
  echo "(fed key 'x' after 'press a key' prompt)"
fi
echo "Attach with: tmux attach -t $SESSION"
echo "Kill with:   tmux kill-session -t $SESSION"
