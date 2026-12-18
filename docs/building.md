# Building and running

## joy1

```bash
cd joy1 && make
```

Produces `joy1/bin/joy`, also linked as `bin/joy`.

## goy

```bash
cd goy/src && go build -o ../bin/goy .
```

Produces `goy/bin/goy`, also linked as `bin/goy`. Needs the `golang.org/x/term` module in `goy/go.mod`.

## Running a program

From the repository root:

```bash
./bin/joy test/canonical/combinators.joy
./bin/goy test/canonical/combinators.joy
echo '1 2 + .' | ./bin/goy
```

`goy -d script.joy` arms the interactive debugger. See [debug.md](debug.md).

`goy -Oname=value` sets an interpreter option after startup libraries load, so it overrides `usrlib` `standard-setting`. `goy -L name` includes `name.joy` at startup.

With no filename, goy reads stdin. `-v` prints a one-line banner first.

## Libraries

`include "name.joy"` and `libload` search, in order:

1. `.`
2. `./lib`
3. `$HOME/.joy/lib`
4. `/usr/lib/joy`

Override with `JOYLIB` (colon-separated). If `usrlib.joy` is found on that path it is included before the program. The root `usrlib.joy` then includes `inilib.joy` and `libload`s `agglib`.

The shared library tree used by both binaries is `lib/`. `lib/term.joy` is a link to `goy/lib/term.joy`. `lib/debug.joy` is the goy stepper.
