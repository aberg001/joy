# Debug hook (goy extension)

Perl-style per-factor hook for building steppers, profilers, and coverage tools
in Joy itself.

## Words

| Word | Stack | Meaning |
|------|-------|---------|
| `setopt` | `V "name" ->` | Preferred: set option by name (`"debug"`, `"debughook"`, …) |
| `getopt` | `"name" -> V` | Preferred: get option value by name |
| `setdebug` | `I ->` | Same as `I "debug" setopt` (thin wrapper / classic name) |
| `setdebughook` | `[P] ->` | Same as `[P] "debughook" setopt` |
| `debugframe` | `-> [file line col name]` | Current factor (only meaningful inside the hook) |

Classic `set*` names remain primitives so they work before `inilib` loads.
`inilib` also DEFINEs them as `"name" setopt` sugar for documentation and
future-proofing if a wrapper is ever dropped.

Equivalent forms:

```joy
1 setdebug.                 (* classic *)
1 "debug" setopt.           (* preferred *)
"debug" getopt.             (* -> I *)

[ debugframe putln ] setdebughook.
[ debugframe putln ] "debughook" setopt.
"debughook" getopt.         (* -> [P] or [] *)
```

## Command-line `-O`

```text
goy -Oname=value …          # attached
goy -O name=value …         # separate argument
```

Applied when startup includes (`usrlib`, `-L`) finish and control returns to
the main program, so names resolve and CLI overrides `standard-setting`.
Multiple `-O` flags apply in order.

| Spec | Meaning |
|------|---------|
| `-Oundeferror=1` | Integer option (`autoput`, `echo`, `undeferror`, `tracegc`, `debug`) |
| `-Odebughook=myhook` | Install definition body of symbol `myhook` as the hook |
| `-Odebughook=debug.interactive` | Module field path (`module.field…`) |
| `-Odebughook=` or `-Odebughook=[]` | Clear the hook |

Example (with the [interactive library](debug.md)):

```bash
goy -d script.joy
# same as: -L debug -Odebughook=debug.interactive -Odebug=1
```

See [debug.md](debug.md) for the `p` / `s` / `c` / breakpoint stepper.

## Debugger state

The engine keeps a **debugger state** list (default empty `[]`). On each hook
invocation:

1. Push that list on top of the **real** data stack (`… data  state`)
2. Run the hook
3. If the top of the stack is a **list**, pop it as the new debugger state  
   Otherwise leave the stack as-is and **keep the previous state**

There is no separate word to read/write state outside the hook (add later if
needed). The hook is the only protocol.

### Hook contract

```text
… program-data …   old-state
         →  (hook)  →
… program-data …   new-state
```

Leave program data below unchanged; leave exactly one list (the new state) on
top. A bad top (non-list / empty stack) does not abort the program—the old
state is retained.

## Behaviour

Before each program factor runs in `exeterm`, if `setdebug` is on and a hook
is installed, the protocol above runs once. A reentrancy depth counter ensures
the hook does **not** debug its own factors (so the hook may call `dup`, `+`,
etc. safely).

## Examples

### Print frames (ignore state)

```joy
0 setautoput.
(* pop state, print frame, push state back unchanged *)
[ debugframe putln ] setdebughook.
1 setdebug.
1 2 + .
0 setdebug.
```

Note: after the push, stack is `…  state`. `debugframe` pushes the frame
above state; `putln` consumes the frame and leaves `state` on top so the
engine stores it again.

### Count factors in state

State is a singleton list of the count: `[ n ]`.

```joy
0 setautoput.
(* … data  state → … data  [n+1] *)
[ [null] [pop 1] [first succ] ifte [] cons ] setdebughook.
1 setdebug.
1 2 +
0 setdebug.
(* data stack holds 3; count lived only in debugger state *)
putln.
```

## Runtime errors

If `debug` is on and a hook is installed, `execError` does **not** abort.
It panics an internal `debugBreak` that `exeterm` catches: the hook runs
again on the **failing factor** (with `debugforce` true and `debugerror`
holding the message), then the factor is **retried**. See [debug.md](debug.md).

| Word | Stack | Meaning |
|------|-------|---------|
| `debugforce` | `-> B` | True during an error-break hook entry |
| `debugerror` | `-> S` | Error text (`""` if none) |

## Caveats

- Factors inside the hook are not themselves hooked (by design).
- Locations come from source-location plumbing; runtime-built code may show
  empty file/line.
- Not present in joy1; treat as a goy extension.
- Error retry re-runs the whole factor; primitives that mutate before checking
  may leave a half-updated stack (most check arity first).
