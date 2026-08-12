# Interactive debugger (`debug` module)

Joy-level stepper built on the [debug hook](debug-hook.md).

## Load / start

```joy
"debug.joy" include.
debug.start.
```

Or from the shell:

```bash
goy -d script.joy
# equivalent to:
# goy -L debug -Odebughook=debug.interactive -Odebug=1 script.joy
```

`debug.start` prints a banner, installs the hook, and enables stepping.
`debug.stop` clears the hook and disables debugging.

## Commands

At each stop you get a location line and a `dbg>` prompt. Commands are
**one line** read from `stdin` (so they work when the program is a file):

| Input | Action |
|-------|--------|
| `p` | Print the data stack (under the debugger state) |
| `s` | Step — stop before the next factor |
| `c` | Continue — run until a breakpoint (or end) |
| `file line b` | Toggle a breakpoint at that source line |
| `b file line` | Same, alternate order |
| `h` or `?` | Help |
| empty / EOF | Treat as `c` (avoids spinning when stdin ends) |
| *anything else* | Parsed and run as a Joy term on the data stack (via `evals`) |

So you can evaluate at the prompt without `get` (which would steal from the program stream):

```text
dbg> [ 2 3 + ] i
dbg> p
  stack: [5 ...]
dbg> 10 *
dbg> stack rest putln
```

Example session:

```text
  @ script.joy:3   "+"
dbg> p
  stack: [2 1]
dbg> s
  @ script.joy:4   "putln"
dbg> c
```

## State

Debugger state (hidden) is `[ mode breakpoints ]`:

- `mode`: `"s"` (step) or `"c"` (continue)
- `breakpoints`: list of `[ file line ]`

Starts in step mode with no breakpoints.

## Layout

Most helpers live in `MODULE debug` **PRIVATE**. Public fields:

| Field | Role |
|-------|------|
| `debug.interactive` | Hook body (for `setdebughook` / `-Odebughook=`) |
| `debug.start` | Arm stepper |
| `debug.stop` | Disarm |

## Runtime errors

When debugging is on (`-d` / `debug.start`) and a factor raises a runtime
error (e.g. `+` without two numbers), goy:

1. Prints the usual `run time error: …` line  
2. Drops into `dbg>` with that factor as the current frame (`!` shows the message)  
3. After you `s` or `c`, **retries** the same factor  

So you can repair the stack and resume:

```text
run time error: two parameters needed for +
  (debugger: fix stack with Joy, then s/c to retry "+")
  ! two parameters needed for +
  @ script.joy:1   "+"
dbg> 0          (* push a missing operand *)
dbg> p
  stack: [0 1]
dbg> c
1
```

Without an active debug hook, errors still abort as usual.

## Notes

- Breakpoints match **file path + line** from `debugframe` (every factor on
  that line will stop while mode is continue).
- User-defined words (e.g. `putln`) step into their bodies.
- Commands use `stdin fgets` + `evals`, not program-stream `get`.
- Error breaks force a stop even in continue mode; the factor is retried after
  the prompt.
