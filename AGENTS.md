# AGENTS.md

## Architecture

- The repository root is goy: `usrlib.joy`, `lib/`, `goy/`, `docs/`, `bin/`, and `test/`.
- `joy1/` is the C reference, kept in that directory. `make` there produces `joy1/bin/joy`. joy1 opens library names in the current directory, so run it from `joy1/lib`.
- `goy/` is the Go port. Source is `goy/src/`:
  - `state.go` — `Node`, `Entry`, `EC`, constructors, I/O, debug-frame helpers
  - `parse.go` — scanner, parser, symbol table, definitions, includes
  - `prims.go` — primitives and the optable
  - `namespace.go` — slim globals, builtin modules, and primitive homes
  - `joy.go` — `main`
- There is no C++ tree. An old `jx` experiment was deleted.

Human documentation lives in `docs/`. Start at `docs/README.md`.

## Documentation

When a change alters behavior, options, startup, tests, or the plan:

- Update the page that describes that behavior.
- Update `docs/status.md` if compatibility, or what is finished, changed.
- Update `docs/roadmap.md` if an item finished, moved, or was added. Mark finished items Done in the order list.
- Add an entry to `docs/changelog.md`. Work that is not committed stays under Unreleased. When it is committed, move that entry under the commit date.

`docs/changelog.md` is the user-facing history.

Write the docs for goy. Describe what goy does. Leave out `(goy)` labels and joy1 comparisons unless the page is specifically about joy1.

## Building

- `goy`: `cd goy/src && go build -o ../bin/goy .`
- `joy1`: `make` in `joy1/`
- No lint or typecheck is configured.

## Running

From the repo root, `./bin/goy script.joy`. joy1: `cd joy1/lib && ../bin/joy`. Flags, exit status, and the library path: `docs/running.md`.

Libraries: goy `include` searches `.`, `lib`, `$HOME/.joy/lib`, and `/usr/lib/joy`. A non-empty `JOYLIB` replaces that list. `libload` is an `inilib` word that appends `.joy` and calls `include`. `usrlib.joy` is included at startup when that search finds it. A bare run uses the slim modules. `-L joy1` restores the flat names. Startup libraries: `docs/libraries.md`.

## Testing

- Canonical goldens: `./bin/run-canonical.sh` (goy). `JOY_BIN=bin/joy` runs them on joy1.
- One file: `./bin/run-test.sh test/canonical/combinators.joy`
- Primitive and library scripts: `goy/test/`. From `goy/`, `../bin/runtests.sh`.
- Go tests: `cd goy/src && go test` (depth breaks, shell scripts, the library path, the slim namespace, and debugger isolation).
- Smoke: `echo '1 2 + .' | ./bin/goy` prints `3`.

Details and the rules for editing tests are in `docs/testing.md`.
