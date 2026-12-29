# Running goy

Build first: [building.md](building.md). Libraries and startup: [libraries.md](libraries.md).

## Command line

```bash
goy [flags] [script [args...]]
```

Flags come first. The first non-flag argument is the script. Later arguments stay on `argv` as the shell passed them. With no script, goy reads stdin.

```bash
./bin/goy
./bin/goy script.joy
./bin/goy script.joy one two
echo '1 2 + .' | ./bin/goy
```

`argv` includes the script path, then the extra arguments. `argc` is the length of that list. `#!` scripts are described in [building.md](building.md).

## Flags

| Flag | Meaning |
|------|---------|
| `-v` | Verbose. Prints the stdin banner, and lets `putchars` print while a file is being included. |
| `-d` | Interactive debugger. Same as `-L debug -Odebughook=debug.interactive -Odebug=1`. See [debug.md](debug.md). |
| `-L name` | Include `name.joy` at startup, after `usrlib.joy`. `.joy` is added if the name does not already end in it. Repeatable. `-L joy1` restores the flat primitive names, `inilib`, `agglib`, and the classic `set*` names. |
| `-O name=value` | Set an interpreter option. |
| `-Oname=value` | Same, with no space. |

`-O` is applied after the startup includes, so it overrides `usrlib` `standard-setting` and can name a library word as a debug hook.

There is no `-h`. An unknown flag, a missing `-L` or `-O` argument, or a bad option exits 1.

## Options

| Name | Value | Default before `usrlib` |
|------|--------|-------------------------|
| `autoput` | integer. `0` prints nothing, `1` prints the top, `2` prints the stack | `1` |
| `echo` | integer | `0` |
| `undeferror` | integer. `0` ignores an undefined name; nonzero raises an error | `0` |
| `tracegc` | integer | `1`, unused in Go |
| `debug` | integer | `0` |
| `debugdepth` | integer ceiling for checked recursive operators | `1000` |
| `debughook` | symbol path, or empty / `[]` to clear | none |

```bash
./bin/goy -Oautoput=0 script.joy
./bin/goy -Odebugdepth=3 -d script.joy
```

The same names work at runtime with `sys.setopt` and `sys.getopt`. After `-L joy1`, the classic names (`setautoput`, `autoput`, …) are `DEFINE`s over those primitives, and `setopt` / `getopt` are re-exported.

## Files, errors, and exit status

When the main input is a file, a runtime error or `abort` still lets later terms run, then the process exits 1. A clean run exits 0. `quit` uses that same status.

On stdin, an error is reported, reading continues, and end of input exits 0.

A failed open of the script exits 1. A missing `-L` library exits 1.

## Startup

1. Parse flags.
2. Open the script, or stdin.
3. Include `usrlib.joy` if the library path finds it.
4. Include each `-L` library.
5. Apply `-O`.
6. Run the script or the REPL.

A bare run keeps a small global table: stack and control words, integer arithmetic, comparisons, boolean words, type predicates, and `include`. Other primitives live in one-level modules, such as `math.sqrt`, `io.putchars`, `comb.map`, `sys.setopt`, and `sys.getopt`. The stock `usrlib.joy` uses those module names. It does not load `inilib` or `agglib`, and it does not define the classic `set*` names.

`-L joy1` loads `lib/joy1.joy`, which re-exports the old bare names, defines the classic `set*` names, and then loads `inilib` and `agglib`. Existing scripts that use `sqrt`, `putchars`, or `setautoput` run with that flag.

If `usrlib.joy` is not found, startup continues with the slim primitives and modules only. Words such as `setautoput` and `libload` are then undefined. With the default `undeferror` of `0`, those names are ignored. A script that begins `0 setautoput.` leaves `0` on the stack and keeps going.

On a normal run, `putchars` inside an include is silent, so the `usrlib  is loaded` banner does not appear. `-v` prints it. `-L joy1` also prints the `inilib` and `agglib` banners under `-v`.

## Library search path

`include`, and the startup search for `usrlib.joy`, try each directory on the library path and take the first file that exists. An absolute name is opened as given.

When `JOYLIB` is unset or empty, the path is:

```text
. : ./lib : $HOME/.joy/lib : /usr/lib/joy
```

`$HOME` is the `HOME` environment variable. A non-empty `JOYLIB` replaces that list entirely. It is a colon-separated list of directories.

From the repository root, `usrlib.joy` is found in `.` and `joy1.joy` is found in `./lib`. From another directory, those files are found only if they are in `./lib`, `$HOME/.joy/lib`, `/usr/lib/joy`, or a directory named by `JOYLIB`:

```bash
JOYLIB=/path/to/joy:/path/to/joy/lib goy script.joy
```

The first `JOYLIB` directory finds the root `usrlib.joy`. The second finds `inilib.joy` and the other files in `lib/`.

`test/` is not on the path. Include a test file by its path, such as `"test/primitive/a1.joy"`.

`libload` is an `inilib` word. It appends `.joy` and calls `include`, and skips the load if `_<name>` is already defined.
