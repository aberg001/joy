# Status

joy1 is the oracle. goy follows it except where a file under [errata/](errata/) records a deliberate choice, and except for the goy-only extensions.

## Compatibility

`./bin/run-canonical.sh` runs `test/canonical/*.joy` on goy and diffs against the `.out` files (startup banners stripped). On the binary built 2026-08-12 that is **28 pass / 1 fail** out of 29. The failure is `loading`: `help` dumps the symbol table, and goy's order does not match the golden file. The golden also predates debugger and terminal names (`debugframe`, `getopt`, `term-raw`, and the rest).

The historic library tests (`modtst`, `symtst`, `laztst`, `grmtst`, and the others under `goy/test/` and `joy1/test/`) were the other half of the compatibility push. `goy/test/` is mostly one primitive per file. Treat a green canonical run plus those library tests as the bar, not the old pass/fail tables that used to live next to the source.

## Still different from joy1

- `gc` prints `gc (noop in Go)` and does not collect. Go's collector is the memory manager.
- `html_manual` calls `plain_manual`.
- Symbol-list order (`help`, and therefore `loading`) does not match joy1.
- `setopt` / `getopt` are the real option primitives. Classic names (`setautoput`, `setdebug`, `autoput`, …) are `DEFINE`s in `usrlib.joy`, so they exist only after that library loads.

`condlinrec` and `condnestrec` are implemented and covered by `test/canonical/control.joy`. `system` runs the string with `sh -c`.

## Next language work

The plan is [roadmap.md](roadmap.md). In short: debugger depth breaks on the recursive primitives, then a slim default namespace that still loads `usrlib.joy`, with the joy1 prelude available as `-L joy1` or from that file, docstrings, `DECLARETYPE` with runtime guards, a builtin `task` module (`task.do`, `task.isfinished`, `task.result`), and later a REPL that can answer doc and source-location queries.

The only piece started in the source is the empty user-type registry:

- `UserType` in `goy/src/state.go` is the `DECLARETYPE` record (name, fields, definition site).
- `EC.Types` is created empty and nothing fills it.
- `invokeUser` is marked as the place later type guards should run.

`Entry.DefLoc` is already stored for `DEFINE`.
