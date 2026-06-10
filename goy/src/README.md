This is a Go rewrite/port of the joy2 C implementation (from joy2/src/*.c + headers).

It is not 100% complete or bug-free (some advanced combinators, file I/O, time formatting, module fields are stubbed or partial), but covers the core of the language: parsing, most primitives, combinators, autoput, includes, symbol defs, etc.

To build and run (requires Go 1.18+):
  cd joy2/goy
  go build -o ../bin/goy .
  ../bin/goy
  # or with script: ../bin/goy ../test/test.joy

From joy2/ dir:
  make goy
  ./bin/goy

The lib/ dir has .joy libs; you may need to include "../lib/xxx.joy" or copy usrlib etc to cwd, or enhance the include path logic.

Differences from C version:
- Uses Go GC, no custom memory or BDW.
- No LOC2INT etc, entries allocated dynamically.
- Some numeric limits use 64bit.
- Shell escape $ only prints, doesn't exec.
- No full module.field support in parser.
- Error recovery uses panic/defer instead of setjmp.

See original plain-manual.html for language.
See AGENTS.md in parent for project.
