# AGENTS.md

## Architecture

- `joy1/` is the C reference. `make` in that directory produces `joy1/bin/joy`.
- `goy/` is the Go port. Source is `goy/src/`:
  - `state.go` — `Node`, `Entry`, `EC`, constructors, I/O, debug-frame helpers
  - `parse.go` — scanner, parser, symbol table, definitions, includes
  - `prims.go` — primitives and the optable
  - `joy.go` — `main`
- There is no C++ tree. An old `jx` experiment was deleted.

Human documentation lives in `docs/`. Start at `docs/README.md`.

## Building

- `goy`: `cd goy/src && go build -o ../bin/goy .`
- `joy1`: `make` in `joy1/`
- No lint or typecheck is configured.

## Running

From the repo root, `./bin/goy script.joy` or `./bin/joy script.joy`.

Libraries: `include "libname.joy"` or `libload`. Search path `.:./lib:$HOME/.joy/lib:/usr/lib/joy`, overridable with `JOYLIB`. `usrlib.joy` is included at startup when found.

## Testing

- Canonical goldens: `./bin/run-canonical.sh` (goy). `JOY_BIN=bin/joy` runs them on joy1.
- One file: `./bin/run-test.sh test/canonical/combinators.joy`
- Primitive and library scripts: `goy/test/`. From `goy/`, `../bin/runtests.sh`.
- Smoke: `echo '1 2 + .' | ./bin/goy` prints `3`.

Details and the rules for editing tests are in `docs/testing.md`.
