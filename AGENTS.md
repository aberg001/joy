# AGENTS.md

## Architecture
- Joy programming language with multiple C/C++ implementations
- `src/`: C++ implementation, build with `make` in that dir, produces `joy`
- `joy1/`: C implementation, build with `make` in that dir, produces `bin/joy`
- `jx/`: C++ implementation with CMake, `cd jx/build && cmake .. && make`, produces `jx`

## Building
- Run `make` in `src/`, `joy1/`, or `jx/build/` (after cmake)
- joy1 build auto-detects GC support; falls back to no-GC if BDW GC unavailable
- No linting or typechecking tools configured

## Running Joy Programs
- `./joy script.joy` or `./jx script.joy`
- Libraries loaded via `include "libname.joy"`
- Search path: `.:./lib:$HOME/.joy/lib:/usr/lib/joy` (set via `JOYLIB` env var)

## Testing
- Build-only tests; no automated verification
- Manual test scripts in `joy1/test/` (e.g., `./bin/joy < joy1/test/test.joy`)
- Expected outputs in `.out` files for comparison

## Libraries
- Core libs in `lib/` and `joy1/lib/`
- User lib loaded on startup from `usrlib.joy` in search path
- Use `libload` for loading additional libraries</content>
<parameter name="filePath">/Users/aberg/Dev/joy/AGENTS.md