# Joy

This repository is the goy tree. goy is the Go implementation, with a debugger, a terminal library, and `setopt` / `getopt`. The C reference lives in `joy1/`.

An earlier C++ attempt (`jx`, sometimes called joy2 in old comments) was removed. It is not part of this tree.

## Read this

| Doc | What it is |
|-----|------------|
| [building.md](building.md) | How to build joy1 and goy |
| [running.md](running.md) | Command line, flags, exit status, library search path |
| [status.md](status.md) | Where compatibility stands |
| [roadmap.md](roadmap.md) | Planned work: library path, namespaces, types, tasks, SQLite, `lib.joy` words, REPL, library pages |
| [changelog.md](changelog.md) | What changed, newest first |
| [architecture.md](architecture.md) | How goy is put together |
| [libraries.md](libraries.md) | `usrlib`, the startup libraries, and the libraries that ship |
| [testing.md](testing.md) | How to run the suites, including Go tests |
| [testing/coverage.md](testing/coverage.md) | Operator-level canonical coverage notes |
| [debug.md](debug.md) | goy debug hook and interactive stepper |
| [term.md](term.md) | Terminal library, file-handle stack effects, and `feof` |
| [primitives.md](primitives.md) | Primitive catalog from goy's optable |
| [combinators.md](combinators.md) | Combinator cookbook: when to use each one, with examples |
| [errata/plain-manual.md](errata/plain-manual.md) | Where the published manual and joy1 disagree |
| [errata/combinators.md](errata/combinators.md) | `app11` / `app12` |
| [language/manual.md](language/manual.md) | Factor manual (extract of the plain manual) |
| [language/syntax.md](language/syntax.md) | Incomplete syntax sketch |
| [joy1/structures.md](joy1/structures.md) | joy1 `Node` / `Entry` |
| [joy1/execution-context.md](joy1/execution-context.md) | joy1 `ExecutionContext` |

Language factor pages (`language/fx-*.md`) and `language/lib/inilib.md` are partial extracts, not a second manual. The published HTML is `joy1/plain-manual.html`.
