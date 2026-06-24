# AGENTS.md

## Architecture
- Joy programming language with multiple C/C++ implementations
- `joy1/`: C implementation, build with `make` in that dir, produces `bin/joy`
- `jx/`: C++ implementation with CMake, `cd jx/build && cmake .. && make`, produces `jx`
- `goy/`: Go port. Source split across 4 files in `goy/src/`:
  - `state.go` — types, constants, EC, node helpers, I/O utilities, SAVED/RESTORE
  - `parse.go` — scanner, parser, symbol table, definitions, include handling
  - `prims.go` — all ~200 primitive operator functions + optable + init
  - `joy.go` — `main()` entry point

## Building
- `goy`: `cd goy/src && go build -o ../bin/goy .`
- `joy1`: `make` in `joy1/`
- `jx`: `cd jx/build && cmake .. && make`
- No linting or typechecking configured

## Running Joy Programs
- `./goy script.joy` (from `goy/` dir)
- Libraries loaded via `include "libname.joy"` or `libload`
- Search path: `.:./lib:$HOME/.joy/lib:/usr/lib/joy` (set via `JOYLIB` env var)

## Testing
- No automated test runner; manual verification
- Quick smoke test: `echo '1 2 + .' | ./goy` → prints `3`
- Lazy list test: `echo '"laztst.joy" include' | ./goy` — should complete without errors
- Test cases in `goy/test/` (.joy files with expected .out output)

## Libraries
- Core libs in `goy/lib/` and `joy1/lib/`
- User lib loaded on startup from `usrlib.joy` in search path
- Use `libload` for loading additional libraries</content>
<parameter name="filePath">/Users/aberg/Dev/joy/AGENTS.md
