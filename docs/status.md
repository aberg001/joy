# Status

joy1 is the oracle. goy follows it except where a file under [errata/](errata/) records a deliberate choice, and except for the goy-only extensions.

## Compatibility

`./bin/run-canonical.sh` runs `test/canonical/*.joy` on goy with `-L joy1` and diffs against the `.out` files (startup banners stripped). Checked again on 29 Dec 2026: **28 pass / 1 fail** out of 29. The failure is `loading`: `help` dumps the symbol table, and goy's order does not match the golden file. The golden also predates debugger and terminal names (`debugframe`, `getopt`, `term-raw`, and the rest), and the builtin module names. The runner compares output. It does not check the process exit status.

The historic library tests (`modtst`, `symtst`, `laztst`, `grmtst`, and the others under `goy/test/` and `joy1/test/`) were the other half of the compatibility push. `goy/test/` is mostly one primitive per file. Treat a green canonical run plus those library tests as the bar, not the old pass/fail tables that used to live next to the source.

## Still different from joy1

- `gc` prints `gc (noop in Go)` and does not collect. Go's collector is the memory manager.
- `html_manual` calls `plain_manual`.
- Symbol-list order (`help`, and therefore `loading`) does not match joy1.
- Slim startup keeps a small global table. Other primitives live in one-level modules. `-L joy1` re-exports the old bare names.
- `sys.setopt` / `sys.getopt` are the real option primitives. Classic names (`setautoput`, `setdebug`, `autoput`, …) are `DEFINE`s in `joy1.joy`, so they exist after `-L joy1`. `-L joy1` also re-exports `setopt` and `getopt`.
- When the main input is a file, a runtime error or `abort` still lets later terms run, then goy exits 1. joy1 exits 0 at end of file. On stdin both keep reading, and goy still exits 0.
- `include` searches `.`, `./lib`, `$HOME/.joy/lib`, and `/usr/lib/joy`. A non-empty `JOYLIB` replaces that list. See [running.md](running.md).
- `strtolist` and `listtostr` convert between a string and a list of characters. joy1 does not have those names.

`condlinrec` and `condnestrec` are implemented and covered by `test/canonical/control.joy`. `system` runs the string with `sh -c`.

## Next language work

The plan is [roadmap.md](roadmap.md). Debugger depth breaks and shell scripts are in: a `#!` line is skipped with `#`, a file that hits a runtime error or `abort` exits 1 after the rest of the file runs, and `argv` keeps the strings the shell passed. The library search path is in. Slim startup is in: a bare run still loads `usrlib.joy`, the stock file leaves `inilib` and `agglib` unloaded, and `-L joy1` restores the flat prelude. Next: docstrings, `DECLARETYPE` with runtime guards, a builtin `task` module (`task.do`, `task.isfinished`, `task.result`), and later a REPL that can answer doc and source-location queries. SQLite is planned as a loadable module. The names from the generated `lib.joy` list that are still missing are planned as a library. A page for each shipping library is later documentation work.

The only piece started in the source is the empty user-type registry:

- `UserType` in `goy/src/state.go` is the `DECLARETYPE` record (name, fields, definition site).
- `EC.Types` is created empty and nothing fills it.
- `invokeUser` is marked as the place later type guards should run.

`Entry.DefLoc` is already stored for `DEFINE`.
