# Debugger

goy can stop before every program factor and run a Joy hook. joy1 does not have this. The interactive stepper in `lib/debug.joy` is one hook; the same mechanism can count factors or trace.

Two executors exist. `exetermFast` is the default. Arming a hook selects `exetermDebug`, so a normal run does not pay for a per-factor recover.

## Options

The builtins are `sys.setopt` and `sys.getopt`. After `-L joy1`, these `DEFINE`s also work:

```joy
1 setdebug.
[ debugframe putln ] setdebughook.
```

They are sugar for `"debug" sys.setopt` and `[P] "debughook" sys.setopt`. At slim startup, use `sys.setopt` / `sys.getopt` or `-O`. `debugframe` is `dbg.debugframe` until `joy1` re-exports it.

| Spec | Meaning |
|------|---------|
| `-Odebug=1` | Turn the hook on |
| `-Odebugdepth=1000` | Ceiling for checked recursive operators (default 1000) |
| `-Odebughook=myhook` | Install the body of `myhook` |
| `-Odebughook=debug.interactive` | Module field (`module.field…`) |
| `-Odebughook=` or `-Odebughook=[]` | Clear the hook |

`-O` is applied when startup includes finish, so it overrides `standard-setting` and can see library symbols.

```bash
goy -d script.joy
# same as: -L debug -Odebughook=debug.interactive -Odebug=1
```

`debug.joy` uses the slim module names and includes no other library. `-d` loads only `debug.joy`. The debugger runs in the same environment as the program. Loading `joy1`, `inilib`, or `agglib` would add names and change library load order, which can hide bugs that appear only when the program is not being debugged.

Private helpers stay inside `MODULE debug`. A program can still define `putln` or `start` after the library loads.

`debugframe` pushes `[ file line col name ]` for the factor about to run. It is only meaningful inside the hook.

## Hook contract

The engine keeps a debugger-state list, initially `[]`. Before each program factor, if `debug` is on and a hook is installed:

1. Push that list on the real data stack (`… data  state`).
2. Run the hook.
3. If the top of the stack is a list, pop it and store it as the new state. Otherwise keep the previous state.

```text
… program-data …   old-state
         →  (hook)  →
… program-data …   new-state
```

A reentrancy counter means factors inside the hook are not themselves hooked, so the hook may call `dup` and `+`. A bad top does not abort the program.

Locations come from the parser. Values built at runtime often have an empty file and line.

The examples below use the slim names.

### Print each factor

```joy
0 "autoput" sys.setopt.
[ dbg.debugframe io.put '\n io.putch ] "debughook" sys.setopt.
1 "debug" sys.setopt.
1 2 + .
0 "debug" sys.setopt.
```

`dbg.debugframe` pushes the frame above the state list. `io.put` and `io.putch` consume the frame and leave the state, which the engine stores again.

### Count factors

State is `[ n ]`.

```joy
0 "autoput" sys.setopt.
[ [null] [pop 1] [first succ] ifte [] cons ] "debughook" sys.setopt.
1 "debug" sys.setopt.
1 2 +
0 "debug" sys.setopt.
io.put '\n io.putch.
```

The count lives only in debugger state. The data stack holds `3`.

## Interactive stepper

```joy
"debug.joy" include.
debug.start.
```

`debug.stop` clears the hook. Public fields of `MODULE debug` are `debug.interactive` (the hook body), `debug.start`, and `debug.stop`. Other helpers are private.

At each stop, goy prints a location line and reads one line from stdin at `dbg>`:

| Input | Action |
|-------|--------|
| `p` | Print the data stack under the debugger state |
| `s` | Step; stop before the next factor |
| `c` | Continue until a breakpoint or the end |
| `file line b` | Toggle a breakpoint at that source line |
| `b file line` | Same, other order |
| `h` or `?` | Help |
| empty line or EOF | Treat as `c` |
| anything else | Parse and run as Joy on the data stack (`evals`) |

Hidden state is `[ mode breakpoints ]`. `mode` is `"s"` or `"c"`. `breakpoints` is a list of `[ file line ]`. A breakpoint matches file path plus line, so every factor on that line stops while mode is continue. User words such as `putln` are stepped into.

```text
  @ script.joy:3   "+"
dbg> p
  stack: [2 1]
dbg> s
  @ script.joy:4   "putln"
dbg> c
```

## Runtime errors

If `debug` is on and a hook is installed, a runtime error does not abort. `execError` panics an internal `debugBreak`. `exetermDebug` catches it, runs the hook again on the failing factor, then retries that factor.

| Word | Stack | Meaning |
|------|-------|---------|
| `debugforce` | `-> B` | True on the error-break entry |
| `debugerror` | `-> S` | Error text, or `""` |

The stepper prints the usual `run time error:` line, then `dbg>` with `!` showing the message. After `s` or `c` it retries the same factor, so the stack can be repaired first:

```text
run time error: two parameters needed for +
  @ script.joy:1   "+"
dbg> 0
dbg> p
  stack: [0 1]
dbg> c
```

Without a hook, errors still abort. Retry runs the whole factor again. A primitive that mutates the stack before it checks its arguments can leave a half-updated stack; most check arity first.

## Depth breaks

`while`, `linrec`, `tailrec`, `binrec`, `genrec`, `condlinrec`, and `condnestrec` repeat inside one primitive, so the per-factor hook never gets control back from a loop that does not terminate. While a hook is armed, those names run checked procs. Clearing the hook puts the fast procs back. `primrec`, `treerec`, `treegenrec`, and `treestep` stay fast; a value or a tree already bounds them.

Each call starts at depth 0. Another `while` body, `linrec` or `tailrec` `R1`, or nested `binrec` / `genrec` / `condlinrec` / `condnestrec` step increments it. The ceiling is `debugdepth` (default 1000):

```joy
3 "debugdepth" sys.setopt.
"debugdepth" sys.getopt.
```

At the ceiling the checked proc stops once. It runs the hook with `debugforce` true and `debugerror` set to a message like `linrec depth 3`, and leaves the data stack as it is at that step. `s` or `c` continues that call and raises its ceiling, so the next step does not break immediately. The next call of the operator counts from zero again. Turning the debugger off during a call leaves the checked proc on that call; the next top-level call uses the fast proc.
