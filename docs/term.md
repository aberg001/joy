# Terminal library notes

See `goy/lib/term.joy` (linked from `lib/term.joy`).

## File stream stack effects

Joy file ops mostly treat the stream as a **mutable handle that stays on the
stack** (like C `FILE *` kept in a variable):

| Op | Stack effect | Notes |
|----|----------------|-------|
| `fgetch` | `S -> S C` | **Does not consume S** |
| `fgets` | `S -> S L` | leaves S under the line |
| `feof` / `ferror` | `S -> S B` | leave S. `feof` reports a sticky flag, not the current file position |
| `fflush` | `S -> S` | leave S |
| `fput` / `fputch` / `fputchars` | `S X -> S` | leave S |
| `fseek` | `S pos whence -> S B` | leave S under bool. A successful seek clears the end-of-file flag |
| `fclose` | `S ->` | **consumes** S |
| `fread` | `S I -> L` | **replaces** S with a list of bytes |

## `feof`

`feof` reports a flag kept on the open file. It does not ask whether the current position is at the end of the file.

The flag starts false. `fgetch`, `fgets`, and `fread` set it only when a read returns no data because the stream has ended. A read that returns the last bytes leaves the flag false, even though the position is then at the end. The flag stays true until a successful `fseek`.

On a 4-byte file, each line starts from a freshly opened file:

```joy
dup 4 fread pop feof.                    (* false: those 4 bytes were returned *)
dup 10 fread pop feof.                   (* false: the short read returned those 4 bytes *)
dup 4 [fgetch pop] times feof.           (* false: the last byte was returned *)
```

`feof` becomes true only after a further read that returns no data:

```joy
dup 10 fread pop fgetch pop feof.        (* true *)
dup 4 [fgetch pop] times fgetch pop feof. (* true *)
```

So `feof` means "a read on this file already came back empty." It does not mean "the next read will come back empty," and it does not mean "the position is at the end."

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
