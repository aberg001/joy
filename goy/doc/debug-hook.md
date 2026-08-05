# Debug hook (goy extension)

Perl-style per-factor hook for building steppers, profilers, and coverage tools
in Joy itself.

## Words

| Word | Stack | Meaning |
|------|-------|---------|
| `setdebug` | `I ->` | Non-zero enables the hook; `0` disables |
| `setdebughook` | `[P] ->` | Install quotation body `P` as the hook |
| `debugframe` | `-> [file line col name]` | Current factor (only meaningful inside the hook) |

## Behaviour

Before each program factor runs in `exeterm`, if `setdebug` is on and a hook
is installed, the hook runs once. A reentrancy depth counter ensures the hook
does **not** debug its own factors (so the hook may call `dup`, `+`, etc.
safely).

The hook shares the **real** data stack with the program (powerful and sharp).
Prefer side-effect-only hooks (`putln`, counters) or restore the stack before
returning.

## Example

```joy
0 setautoput.
[ debugframe putln ] setdebughook.
1 setdebug.
1 2 + .
0 setdebug.
```

Typical output:

```
["demo.joy" 4 1 "integer"]
["demo.joy" 4 3 "integer"]
["demo.joy" 4 5 "+"]
3
```

## Caveats

- Factors inside the hook are not themselves hooked (by design).
- Locations come from the Phase 1 `SrcPos` plumbing; runtime-built code may
  show empty file/line.
- Not present in joy1; treat as a goy extension.
