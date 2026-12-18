# Terminal library notes (goy)

See `goy/lib/term.joy` (linked from `lib/term.joy`).

## File stream stack effects

Joy file ops mostly treat the stream as a **mutable handle that stays on the
stack** (like C `FILE *` kept in a variable):

| Op | Stack effect | Notes |
|----|----------------|-------|
| `fgetch` | `S -> S C` | **Does not consume S** |
| `fgets` | `S -> S L` | leaves S under the line |
| `feof` / `ferror` | `S -> S B` | leave S |
| `fflush` | `S -> S` | leave S |
| `fput` / `fputch` / `fputchars` | `S X -> S` | leave S |
| `fseek` | `S pos whence -> S B` | leave S under bool |
| `fclose` | `S ->` | **consumes** S |
| `fread` (goy) | `S I -> L` | **replaces** S with byte list (unlike some docs that say `S L`) |

### Pitfall: `stdin fgetch`

```joy
stdin fgetch        (* stack:  …  stdin  char  *)
```

If you only wanted the character:

```joy
stdin fgetch swap pop     (* …  char  *)
```

If you will read many times from the same stream, keep one handle underneath
and use `dip`:

```joy
stdin
[ fgetch ] dip      (* …  stdin  char  without re-pushing stdin *)
```

### Where this showed up

| Location | Pattern | Status |
|----------|---------|--------|
| `term.joy` `getkey` | was leaving `stdin` under each key | use `swap pop` after `fgetch` |
| `term.joy` `cursor-pos` | reuses one `stdin` with `[fgetch] dip` / final `popd` | correct |
| `test/canonical/fileio.joy` | `fgetch swap` then later `fclose` | correct (FILE kept) |
| `goy/test/primitive/fiotst.joy` | `dup fgetch` | correct (FILE under char) |
| `goy/test/primitive/term-interactive.joy` | `getkey` only | OK if getkey drops FILE |

### Audit tip

Search for `fgetch` without a following `swap pop`, `dip`, or intentional `dup`
before further file ops / `fclose`. Especially avoid loops that do
`stdin fgetch` every iteration without popping the handle.
