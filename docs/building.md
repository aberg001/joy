# Building

## joy1

```bash
cd joy1 && make
```

Produces `joy1/bin/joy`, also linked as `bin/joy`. joy1 opens `usrlib.joy` and the other libraries in the current directory, so run it from `joy1/lib`:

```bash
cd joy1/lib && ../bin/joy
```

## goy

```bash
cd goy/src && go build -o ../bin/goy .
```

Produces `goy/bin/goy`, also linked as `bin/goy`. Needs the `golang.org/x/term` module in `goy/go.mod`.

## After the build

From the repository root:

```bash
./bin/goy test/canonical/combinators.joy
echo '1 2 + .' | ./bin/goy
```

Command-line flags, exit status, and the library search path: [running.md](running.md).

## Scripts

A file whose first line is `#!/usr/bin/env goy` can be executed by the shell. That line is a `#` comment, as is a `#!` line later in the file or in an include. Arguments are the strings the shell passed (`script one` leaves `one` on `argv`). If the file hits a runtime error or `abort`, goy still runs the later terms, then exits 1. A clean run exits 0. On stdin, an error is reported and reading continues, and end of input exits 0.

```joy
#!/usr/bin/env goy
0 "autoput" sys.setopt.
"hello\n" io.putchars.
```

Startup still loads `usrlib.joy` when the library path finds it. See [libraries.md](libraries.md).
