# Debug hook (goy extension)

Perl-style per-factor hook for building steppers, profilers, and coverage tools
in Joy itself.

## Words

| Word | Stack | Meaning |
|------|-------|---------|
| `setdebug` | `I ->` | Non-zero enables the hook; `0` disables |
| `setdebughook` | `[P] ->` | Install quotation body `P` as the debug hook |
| `debugframe` | `-> [file line col name]` | Current factor (only meaningful inside the hook) |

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

## Caveats

- Factors inside the hook are not themselves hooked (by design).
- Locations come from source-location plumbing; runtime-built code may show
  empty file/line.
- Not present in joy1; treat as a goy extension.
