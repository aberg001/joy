# Testing

## Canonical suite

From the repository root:

```bash
./bin/run-canonical.sh
```

That runs every `test/canonical/*.joy` with `goy/bin/goy` and diffs stdout against the sibling `.out` file. Lines `usrlib  is loaded`, `inilib  is loaded`, and `agglib  is loaded` are stripped first. The runner does not check the process exit status. `system.joy` calls `abort` on purpose, so goy now exits 1 after matching `system.out`.

To run the same goldens on joy1, the runner uses `joy1/lib` as the working directory:

```bash
JOY_BIN=bin/joy ./bin/run-canonical.sh
```

One file, from the shell:

```bash
./bin/goy test/canonical/combinators.joy
./bin/run-test.sh test/canonical/combinators.joy   # 10s timeout
```

Shell helpers that assume `F` is the test name:

```bash
alias run='bin/goy $(pwd)/test/canonical/${F}.joy | awk "NR > 3"'
alias check='diff -u test/canonical/${F}.out <(bin/goy $(pwd)/test/canonical/${F}.joy | awk "NR > 3")'
```

Current result and the operator audit: [testing/coverage.md](testing/coverage.md) and [status.md](status.md).

## Primitive and library tests

`goy/test/primitive/*.joy` is one operator (or a small cluster) per file. `goy/test/*.joy` and `joy1/test/*.joy` are the older library tests (`modtst`, `symtst`, `laztst`, `grmtst`, …). These do not have checked-in `.out` goldens. `bin/runtests.sh` treats a non-zero exit as failure. It looks for `./bin/goy` and `test/`, so run it from `goy/`:

```bash
cd goy && ../bin/runtests.sh          # libraries and primitives
cd goy && ../bin/runtests.sh --lib
cd goy && ../bin/runtests.sh --prim
```

`bin/run-term-interactive.sh` drives `term-interactive.joy` under tmux, because those tests need a TTY.

`bin/runtests.sh` feeds each file through stdin by absolute path, so a test that calls `abort` still exits 0. It sets `JOYLIB` to the repository root and the library directories. Running the same file as `goy test/primitive/foo.joy` is a file run: after `abort`, goy exits 1.

## Go tests

From `goy/src`:

```bash
go test
```

That covers the debugger depth breaks (`debugrec_test.go`), shell scripts (`shebang_test.go`), and the library path (`libpath_test.go`): a `#!` line, file abort exiting 1, stdin errors exiting 0, `argv` keeping the shell strings, and the default path, `JOYLIB` replacement, and absolute includes.

## Changing a test

Edit a test only for one of these reasons:

- **Port limit.** The test calls something goy does not implement. Narrow the test, and say so.
- **Test bug.** The test disagrees with joy1.
- **Expected error.** Mark a case that is supposed to fail so the runner counts it as a pass.

Do not change a test to hide a goy bug. Fix the interpreter in its own change.

When a golden must move, record why. The canonical goldens are the joy1-compatible contract.
