# Libraries

Joy libraries are `.joy` files. `include` runs a file by the name you give. `libload` is the usual way to load a named library: it is defined in `inilib`, appends `.joy`, and skips a library whose `_<name>` guard is already true.

How goy finds those files, and the command-line flags, are in [running.md](running.md).

## Startup

goy includes `usrlib.joy` when the library path finds it, then any `-L` libraries, then the script or stdin. Details of that sequence are in [running.md](running.md).

A bare run keeps a small global table and the builtin modules `math`, `chrono`, `io`, `sys`, `term`, `dbg`, `agg`, `comb`, and `str`. The stock `usrlib.joy` uses those module names. `-L joy1` restores the flat prelude: the old bare primitive names, the classic `set*` names, `inilib`, and `agglib`. A bare interpreter with no `usrlib` has the slim primitives and modules only.

## usrlib

`usrlib.joy` is the personal library. Startup loads the first `usrlib.joy` found on the library path. The repository copy is at the root. A run from the repository root finds it in `.`.

That file currently:

- Defines `_usrlib`, so a later load can tell it is present.
- Leaves personal definitions commented out (`myname`, and the unix / vms helpers). The helpers use the slim module names, such as `io.putchars` and `sys.system`.
- Prints `usrlib  is loaded` with `io.putchars`. On a normal run that line is silent, because `putchars` does not print inside an include. `-v` shows it.
- Runs `standard-setting`: `1 "autoput" sys.setopt` and `1 "undeferror" sys.setopt`.

The stock file is the repository root `usrlib.joy`. It does not load `inilib` or `agglib`, and it does not define the classic `set*` names. To restore that prelude on every run, add `"joy1.joy" include.` to `usrlib`, or start with `-L joy1`. `inilib.joy`, `agglib.joy`, and `joy1.joy` live in `lib/`. joy1's libraries, including its own `usrlib.joy`, stay in `joy1/lib/`.

## joy1

`lib/joy1.joy` is the compatibility library. `-L joy1` loads it after `usrlib`. It re-exports the moved primitives under their old bare names (`sqrt`, `putchars`, `map`, `help`, `setopt`, `getopt`, and the rest), defines the classic option names over `setopt` / `getopt`, then includes `inilib.joy` and loads `agglib`. A re-export such as `DEFINE sqrt == math.sqrt` keeps the primitive: `helpdetail`, `intern`, and runtime errors still see the builtin.

`inilib` and `agglib` are written in those flat names, so they load from `joy1.joy`. The canonical runner passes `-L joy1` itself.

## inilib

`lib/inilib.joy` is the initial library. It defines `_inilib`, printing and combinator words (`putln`, `newline`, `dup2`, …), date helpers, and the library words:

- `libload` — load `name.joy` unless `_<name>` is already defined
- `basic-libload` — `agglib`, `seqlib`, `numlib`
- `special-libload` — `mtrlib`, `tutlib`, `lazlib`, `lsplib`, `symlib`
- `all-libload` — both of those
- `verbose` — starts false. When true, `libload` prints `name  is already loaded`

`inilib` itself prints `inilib  is loaded` at the end. A partial extract of the published manual is [language/lib/inilib.md](language/lib/inilib.md).

## agglib

`lib/agglib.joy` is the aggregate library: words over lists, strings, and sets (`concat`, `map`, `fold`, `split`, and the rest). It defines `_agglib` and prints `agglib  is loaded`. `joy1.joy` loads it after `inilib`, because `libload` lives in `inilib`.

Several other libraries load `agglib` themselves (`seqlib`, and through it `mtrlib` and `fraclib`).

## Loading another library

After `-L joy1`, from a directory where `inilib` is already loaded:

```joy
"numlib" libload.
"debug.joy" include.
```

`libload` needs `inilib`. `include` needs the `.joy` suffix and does not check the `_<name>` guard. `inilib`, `agglib`, and the other shipping libraries besides `debug.joy` are written in the flat names, so load `joy1` first. `debug.joy` uses the slim module names and loads without `joy1`.

`-L name` loads a library at startup, after `usrlib`. `-d` loads `debug`.

## Shipping libraries

| File | Role |
|------|------|
| `usrlib.joy` | Personal startup library. Slim: module names, `autoput`, and `undeferror`. |
| `joy1.joy` | Flat primitive names, classic `set*` names, `inilib`, and `agglib`. Load with `-L joy1`. |
| `inilib.joy` | Initial library: `libload`, printing helpers, extra combinators. Loaded by `joy1.joy`. |
| `agglib.joy` | Aggregate operators. Loaded by `joy1.joy`. |
| `numlib.joy` | Numeric utilities. |
| `mthlib.joy` | Further math. Calls `basic-libload`. |
| `seqlib.joy` | Sequence operators. Loads `agglib`. `merge` / `insert` style words use `condlinrec`. |
| `symlib.joy` | Expression translators. Calls `basic-libload`. Exercised by `symtst`. |
| `lazlib.joy` | Lazy lists. Exercised by `laztst`. |
| `lsplib.joy` | Lisp-flavoured list words. Calls `basic-libload`. |
| `mtrlib.joy` | Matrices. Loads `seqlib` and `numlib`. |
| `plglib.joy` | Propositional logic. Loads `symlib`. |
| `grmlib.joy` | Grammars. Loads `symlib`. Exercised by `grmtst`. |
| `fraclib.joy` | Fractions. Loads `seqlib`. |
| `typlib.joy` | Type inference words. Uses `condnestrec`. |
| `tutlib.joy`, `joytut.joy` | Tutorial material. `joytut` loads `tutlib`. |
| `jp-church.joy`, `jp-joyjoy.joy`, `jp-nestrec.joy` | Combinators from the Joy papers. |
| `debug.joy` | goy interactive stepper. Not part of joy1. See [debug.md](debug.md). |
| `term.joy` | goy terminal words (`term-raw`, `getkey`, …). See [term.md](term.md). |

The goy libraries are in `lib/`. `lib/term.joy` is a link to `goy/lib/term.joy`. `lib/debug.joy` is the goy stepper. `goy/lib/` holds another copy of those files, including `joy1.joy`. `joy1/lib/` is the C tree's copy and does not include `debug.joy`, `term.joy`, or `joy1.joy`.

Each shipping library is meant to get its own page. That work is on [roadmap.md](roadmap.md). `debug.joy` and `term.joy` already have notes. `inilib` has a manual extract, not a current goy page.

A generated catalog once listed `lib.joy`. The missing names from that list are a roadmap work item.
