# Changelog

User-visible changes to goy and to this repository's documentation. Newest first. Work that is not committed stays under Unreleased.

## 2026-12-29

Commit `8d7454a`.

### Slim startup

- A bare run still loads `usrlib.joy`. The stock file uses the module names, sets `autoput` and `undeferror`, and leaves `inilib`, `agglib`, and the classic `set*` names unloaded.
- Other primitives live in one-level modules: `math`, `chrono`, `io`, `sys`, `term`, `dbg`, `agg`, `comb`, and `str`.
- Interpreter, option, and symbol words live in `sys`: `sys.setopt`, `sys.getopt`, `sys.help`, `sys.argv`, and the rest. `-L joy1` re-exports the bare names.
- `-L joy1` re-exports the old bare names, defines the classic `set*` names, and loads `inilib` and `agglib`. A re-export keeps the primitive, so `helpdetail` and runtime errors still see the builtin.
- `debug.joy` uses the slim module names and includes no other library. `-d` loads `debug` and does not load `joy1`, so the debugger does not change the program's names or library load order. The canonical runner and the primitive test runners pass `-L joy1`.

## 2026-12-28

Commit `8a376b7`.

### Map on strings and sets, and character lists

- `map` on a string consumes the string and the quotation, and leaves a string of the same length. Each quotation result is stored as the next character, including an integer such as the code from `ord`.
- `test/canonical/higher.joy` dumps the stack after string `map`, so a leftover quotation or original string fails the golden.
- `strtolist` (`S -> L`) and `listtostr` (`L -> S`) convert between a string and a list of characters.
- `map` on a set consumes the set and the quotation, keeps the stack below, and builds the result from each quotation's numeric value. An empty set still consumes both inputs.

## 2026-12-28

Commit `f3b50c3`.

### Primitive catalog

- `docs/primitives.md` lists the names in goy's optable. Words that are not primitives, such as `strtolist` and `mapget`, are gone. Stack effects match the implementations.

### Roadmap

- The names from the generated `lib.joy` list are a work item. Most of that list is already a primitive or a shipping-library word. The missing names are planned as a loadable library.

### Combinator cookbook

- `docs/combinators.md` explains each combinator, when to use it, and gives examples.

## 2026-12-23

Commit `3ad843a`.

### Library search path

- Default `include` path is `.`, `./lib`, `$HOME/.joy/lib`, `/usr/lib/joy`. A non-empty `JOYLIB` replaces that list. `test/` is no longer searched.
- The stock `usrlib.joy` is the repository root file. The copies under `lib/`, `goy/`, and `goy/lib/` are gone.
- Test runners include files by path and set `JOYLIB` to the repository root and library directories.
- `goy/src/libpath_test.go` checks the default path, `JOYLIB` replacement, absolute includes, and finding `lib/inilib.joy`.
- The repository root is the goy tree. Root `inilib.joy` and `agglib.joy` are gone; those libraries load from `lib/`. joy1 stays in `joy1/`, and is run from `joy1/lib`.

Commit `c0b4cd9`.

### Roadmap

- SQLite is planned as a loadable module, so goy can keep structured data without a separate database server.

Commit `c5a6618`.

### `fread` help

- `helpdetail` for `fread` now says `S I -> L`: read I bytes and replace the stream with a list of integers. The old string was `S I -> S S`. The primitive catalog matches that effect.

### `feof`

- `feof` reports a sticky flag. `fgetch`, `fgets`, and `fread` set it only when a read returns no data. Reading the last bytes leaves `feof` false. A successful `fseek` clears it. Documented in `docs/term.md`, the primitive catalog, and the `feof` help string.

### Shell scripts and documentation

Commit `d9fce75`.

### Shell scripts

- A file whose first line is `#!/usr/bin/env goy` can be run by the shell. That line is a `#` comment, as is a `#!` line later in the file or in an include.
- When the main input is a file, a runtime error or `abort` still lets later terms run, then the process exits 1. A clean run exits 0. On stdin, the error is reported, reading continues, and end of input exits 0.
- `argv` keeps the strings the shell passed. `script one` leaves `one`, not a path under the current directory.
- Tests: `goy/src/shebang_test.go`.

### Documentation

- `docs/changelog.md` records user-visible changes.
- The library search path in the docs now matches goy: the name, `lib/`, `test/`, then `JOYLIB`. `$HOME/.joy/lib` and `/usr/lib/joy` are not searched unless `JOYLIB` names them.
- The primitive catalog lists `debugdepth`, `debugforce`, `debugerror`, `argc`, `argv`, `abort`, `quit`, and `putchars`. It no longer lists the classic `set*` names, `libload`, or `undeferror` as primitives.
- `docs/testing.md` records the Go tests, and that the canonical runner diffs stdout without checking exit status.
- `docs/architecture.md` records the file exit status after `abort`.
- `docs/running.md` describes the command line, flags, exit status, and the library path goy uses today.
- `docs/libraries.md` describes `usrlib`, `inilib`, `agglib`, and how the other libraries load.
- The roadmap adds the classic library search path, and a later page for each shipping library.

## 2026-12-21

### Debugger depth breaks

Commit `385dd4f`. While a debug hook is armed, `while`, `linrec`, `tailrec`, `binrec`, `genrec`, `condlinrec`, and `condnestrec` run checked versions. The ceiling is `debugdepth`, default 1000. At the ceiling the hook runs once with `debugforce` set and a message such as `linrec depth 3`. Continuing raises that call's ceiling. Clearing the hook restores the fast operators. `primrec`, `treerec`, `treegenrec`, and `treestep` stay fast.

## 2026-12-18

### Roadmap

Commit `a11e276`. `docs/roadmap.md` records the planned work: slim startup that still loads `usrlib.joy`, joy1 compatibility as `-L joy1`, docstrings, `DECLARETYPE` with runtime guards, the builtin `task` module, and later REPL queries.

### Documentation

Commit `c655839`. Human docs were gathered under `docs/`, with `docs/README.md` as the index. Stale test tables, empty library pages, and the old `goy/doc` tree were removed.
