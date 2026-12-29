# Primitive operators

Catalog of goy primitives. `goy/src/prims.go` (`initOptableFull`) is the source of truth if this list drifts. Stack notation: `A B -> C` means A and B are consumed and C is produced. The top of the stack is on the right.

`DEFINE`, `LIBRA`, `HIDE`, `IN`, `MODULE`, `PRIVATE`, `PUBLIC`, and `END` are syntax, not primitives. `libload` is an `inilib` word. Classic option names such as `setautoput` and `autoput` are `DEFINE`s in `joy1.joy`. See [libraries.md](libraries.md).

At slim startup, stack and control words, integer arithmetic, comparisons, boolean words, type predicates, and `include` are global. The other primitives live in one-level modules: `math.sqrt`, `chrono.time`, `io.fopen`, `sys.argv`, `sys.setopt`, `sys.help`, `term.term-size`, `dbg.debugframe`, `agg.size`, `comb.map`, `str.ord`. The tables below use the bare names. `-L joy1` re-exports those names.

Names such as `mapget`, `gcd`, `f+`, `null?`, `sip`, `when`, and `unless` are not primitives.

---

## Stack

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `id` | `->` | No-op |
| `dup` | `X -> X X` | Duplicate the top |
| `dupd` | `X Y -> X X Y` | Duplicate under the top |
| `pop` | `X ->` | Drop the top |
| `popd` | `X Y -> Y` | Drop the item under the top |
| `swap` | `X Y -> Y X` | Swap the top two |
| `swapd` | `X Y Z -> Y X Z` | Swap under the top |
| `rollup` | `X Y Z -> Z X Y` | Roll the third item to the top |
| `rolldown` | `X Y Z -> Y Z X` | Roll the top to third |
| `rotate` | `X Y Z -> Z Y X` | Reverse the top three |
| `rollupd` | `W X Y Z -> W Z X Y` | `rollup` under the top |
| `rolldownd` | `W X Y Z -> W Y Z X` | `rolldown` under the top |
| `rotated` | `W X Y Z -> W Z Y X` | `rotate` under the top |
| `choice` | `B T F -> X` | If B is true, leave T; otherwise leave F |
| `stack` | `.. -> .. [..]` | Push the current stack as a list. The first element is the former top |
| `unstack` | `[X Y ..] -> .. Y X` | Replace the stack with the list elements |
| `conts` | `-> [[P] ..]` | Push the continuation list |

---

## Arithmetic

`+` and `-` also accept a character under an integer, and then leave a character. If either argument is a float, `+`, `-`, `/`, `max`, and `min` compute in floating point.

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `+` `plus` | `M I -> N` | Add |
| `-` `minus` | `M I -> N` | Subtract |
| `*` `mul` | `I J -> K` | Multiply |
| `/` | `I J -> K` | Divide. Integer division truncates toward zero |
| `rem` | `I J -> K` | Remainder |
| `div` | `I J -> K L` | Quotient K under remainder L |
| `pred` | `M -> N` | Decrement |
| `succ` | `M -> N` | Increment |
| `neg` | `I -> J` | Negate |
| `abs` | `N -> N` | Absolute value |
| `sign` | `N -> I` | -1, 0, or 1 |
| `max` | `N N -> N` | Maximum |
| `min` | `N N -> N` | Minimum |
| `maxint` | `-> I` | Largest integer |
| `rand` | `-> I` | Next Park–Miller value |
| `srand` | `I ->` | Set the random seed |

---

## Floating point

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `sqrt` | `F -> G` | Square root |
| `pow` | `F G -> H` | Power |
| `sin` `cos` `tan` | `F -> G` | Trig |
| `asin` `acos` `atan` | `F -> G` | Inverse trig |
| `atan2` | `F G -> H` | Two-argument arctangent |
| `sinh` `cosh` `tanh` | `F -> G` | Hyperbolic |
| `exp` | `F -> G` | Exponential |
| `log` | `F -> G` | Natural log |
| `log10` | `F -> G` | Base-10 log |
| `floor` | `F -> G` | Floor |
| `ceil` | `F -> G` | Ceiling |
| `trunc` | `F -> G` | Truncate toward zero |
| `frexp` | `F -> G I` | Fraction and exponent |
| `ldexp` | `F I -> G` | Scale by a power of two |
| `modf` | `F -> G H` | Fractional and integer parts |

---

## Comparison

`=` compares numbers, characters, and booleans numerically, and other non-list values by string form. Lists are not equal under `=`. `equal` is structural equality, including lists.

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `=` | `X Y -> B` | Equality |
| `equal` | `X Y -> B` | Structural equality |
| `!=` `neql` | `X Y -> B` | Not equal |
| `<` `less` | `X Y -> B` | Less than |
| `>` `greater` | `X Y -> B` | Greater than |
| `<=` `leql` | `X Y -> B` | Less than or equal |
| `>=` `geql` | `X Y -> B` | Greater than or equal |
| `compare` | `X Y -> I` | Integers, characters, and booleans: `X - Y`. Floats, strings, and sets: -1, 0, or 1 |

---

## Logic

`and`, `or`, and `xor` also work on sets, as intersection, union, and symmetric difference. `not` on a set is the complement.

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `and` | `X Y -> Z` | Logical and, or set intersection |
| `or` | `X Y -> Z` | Logical or, or set union |
| `xor` | `X Y -> Z` | Logical xor, or set symmetric difference |
| `not` | `X -> Y` | Logical not, or set complement |
| `true` | `-> true` | Push true |
| `false` | `-> false` | Push false |

---

## Aggregates

Lists, strings, and sets share several of these words. `cons`, `swons`, `first`, `rest`, `uncons`, `unswons`, `concat`, `size`, `null`, `at`, `of`, `take`, `drop`, `in`, and `has` accept more than one aggregate type.

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `first` | `A -> X` | First element, or first character |
| `rest` | `A -> A` | All but the first |
| `cons` | `X A -> A` | Prepend |
| `swons` | `A X -> A` | Prepend, arguments swapped |
| `uncons` | `A -> X A` | First under the rest |
| `unswons` | `A -> A X` | Rest under the first |
| `concat` | `A A -> A` | Concatenate two lists or two strings |
| `enconcat` | `X A A -> A` | Insert X between two aggregates |
| `at` | `A I -> X` | Element at a 0-based index |
| `of` | `I A -> X` | Same as `at`, arguments swapped |
| `size` | `A -> I` | Length or set cardinality |
| `null` | `X -> B` | Empty aggregate, zero, or a closed file |
| `small` | `X -> B` | Size at most 1, for a list, string, or integer |
| `take` | `A I -> A` | First I elements |
| `drop` | `A I -> A` | All but the first I elements |
| `in` | `X A -> B` | Membership |
| `has` | `A X -> B` | Membership, arguments swapped |
| `setsize` | `-> I` | Number of bits in a set, 64 |

---

## Strings, characters, and formatting

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `ord` | `C -> I` | Character code |
| `chr` | `I -> C` | Character from a code |
| `strtol` | `S I -> I` | Parse S in base I |
| `strtod` | `S -> F` | Parse a float |
| `strtolist` | `S -> L` | List of the characters in S, first character first |
| `listtostr` | `L -> S` | String of the characters in L |
| `format` | `N C I I -> S` | Integer format. C is `'d`, `'i`, `'o`, `'x`, or `'X`. Then width and precision |
| `formatf` | `F C I I -> S` | Float format. C is `'e`, `'E`, `'f`, `'g`, or `'G`. Then width and precision |
| `strftime` | `T S -> S` | Format a time list |

---

## Time

A time list is `[year mon mday hour min sec isdst yday wday]`.

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `time` | `-> I` | Seconds since the epoch |
| `clock` | `-> I` | Hundredths of a second since the epoch |
| `localtime` | `I -> T` | Local time list |
| `gmtime` | `I -> T` | UTC time list |
| `mktime` | `T -> I` | Seconds from a time list |

---

## Type predicates

These replace the top value with a boolean. `integer`, `char`, and `float` are predicates, not converters.

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `integer` | `X -> B` | Integer |
| `char` | `X -> B` | Character |
| `logical` | `X -> B` | Boolean |
| `float` | `X -> B` | Float |
| `string` | `X -> B` | String |
| `list` | `X -> B` | List |
| `set` | `X -> B` | Set |
| `file` | `X -> B` | File |
| `user` | `X -> B` | User definition |
| `leaf` | `X -> B` | Not a list |

---

## Input, output, and files

File operations that leave the stream on the stack are described in [term.md](term.md). `putchars` prints a string, or a list of character codes. Inside an include it is silent unless verbose.

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `put` | `X ->` | Print a value and a space |
| `putch` | `C ->` | Print one character |
| `putchars` | `X ->` | Print a string or a list of character codes |
| `get` | `-> X` | Read the next factor from the current input |
| `fopen` | `S S -> FILE` | Open path with mode `"r"`, `"w"`, `"a"`, `"r+"`, `"w+"`, or `"a+"`. A failed open still pushes a file; `null` on that file is true |
| `fclose` | `FILE ->` | Close the file and consume it |
| `fread` | `FILE I -> L` | Read I bytes and replace the file with a list of integers. A short read does not set `feof` |
| `fwrite` | `FILE L -> FILE` | Write a list of bytes |
| `fgetch` | `FILE -> FILE C` | Read one byte. The file stays |
| `fgets` | `FILE -> FILE S` | Read one line. The file stays |
| `fput` | `FILE X -> FILE` | Write a value and a space |
| `fputch` | `FILE C -> FILE` | Write one character |
| `fputchars` `fputstring` | `FILE S -> FILE` | Write a string |
| `feof` | `FILE -> FILE B` | True after a read on this file returned no data |
| `ferror` | `FILE -> FILE B` | True after an I/O error on this file |
| `fflush` | `FILE -> FILE` | Flush |
| `fseek` | `FILE I I -> FILE B` | Seek. The boolean is true if the seek failed. A successful seek clears `feof` |
| `ftell` | `FILE -> FILE I` | Current position |
| `fremove` | `S -> B` | Delete a file. True on success |
| `frename` | `S S -> B` | Rename. True on success |
| `stdin` `stdout` `stderr` | `-> FILE` | Standard streams |
| `include` | `S ->` | Include a file. Search path: [running.md](running.md) |
| `evals` | `S -> ...` | Parse and execute Joy text from a string |

`feof` reports a flag on the open file. `fgetch`, `fgets`, and `fread` set that flag only when a read returns no data. Reading the last bytes leaves `feof` false. A successful `fseek` clears it. Details: [term.md](term.md).

---

## System

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `system` | `S ->` | Run the string with `sh -c` |
| `getenv` | `S -> S` | Environment value, or `"(null)"` if unset |
| `argc` | `-> I` | Length of `argv` |
| `argv` | `-> [S ..]` | Argument strings after the interpreter name. The script path is first |
| `abort` | `->` | Stop the current term. Later terms still run |
| `quit` | `->` | Exit. After a file abort, status is 1; otherwise 0 |
| `gc` | `->` | Prints `gc (noop in Go)` |

---

## Combinators

How to choose among these, with examples, is in [combinators.md](combinators.md).

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `i` | `[P] -> ...` | Execute P |
| `x` | `[P] -> ... [P]` | Execute P and leave the quotation |
| `dip` | `X [P] -> ... X` | Save X, execute P, restore X |
| `app1` | `X [P] -> ...` | Execute P with X on the stack |
| `app2` `unary2` | `X Y [P] -> R S` | Apply P to X and to Y, keep each top result |
| `app3` `unary3` | `X Y Z [P] -> R S T` | Same for three values |
| `app4` `unary4` | `W X Y Z [P] -> ...` | Same for four values |
| `app11` | `X Y [P] -> R` | `app1`, then drop X |
| `app12` | `X Y Z [P] -> R S` | `unary2`, then drop X |
| `nullary` | `[P] -> R` | Execute P on the current stack, keep the top result |
| `unary` | `X [P] -> R` | Execute P with X, keep the top result |
| `binary` | `X Y [P] -> R` | Execute P with X and Y, keep the top result |
| `ternary` | `X Y Z [P] -> R` | Execute P with three values, keep the top result |
| `cleave` | `X [P] [Q] -> R S` | Apply P and Q to X |
| `construct` | `[P] [[P1] ..] -> R1 ..` | Run P, then collect the top result of each Pi |
| `infra` | `L [P] -> L` | Run P on the elements of L as a stack, collect the result list |
| `map` | `A [P] -> A` | Apply P to each element. On a string, each numeric result is stored as the next character. On a set, each numeric result is taken modulo 32 as the next member |
| `step` | `A [P] -> ...` | Apply P to each element in turn |
| `fold` | `[...] V [P] -> V` | Fold. P sees the accumulator under the element |
| `filter` | `[...] [P] -> [...]` | Keep elements for which P leaves true |
| `split` | `[...] [P] -> A1 A2` | A1 passes P, A2 fails. A2 is on top |
| `some` | `[...] [P] -> B` | True if any element satisfies P |
| `all` | `[...] [P] -> B` | True if every element satisfies P |
| `times` | `I [P] -> ...` | Execute P I times |
| `ifte` | `[B] [T] [E] -> ...` | Run B. If the top is true, run T; otherwise run E |
| `branch` | `B [T] [F] -> ...` | Branch on a boolean already on the stack |
| `cond` | `[[B1 T1] .. [D]] -> ...` | First true Bi runs Ti. The last clause is the default |
| `case` | `X [[V1 P1] .. [D]] -> ...` | Match X against each Vi. The last clause is the default and leaves X |
| `opcase` | `X [[T1 P1] .. [D]] -> X [P]` | Match the type of X. Push the chosen body; do not run it |
| `ifinteger` `ifchar` `iffloat` `iflogical` `ifstring` `iflist` `ifset` `iffile` | `X [T] [E] -> X ...` | Leave X, then run T or E according to its type |
| `while` | `[B] [D] -> ...` | While B leaves true, run D |
| `linrec` | `[P] [T] [R1] [R2] -> ...` | Linear recursion |
| `tailrec` | `[P] [T] [R] -> ...` | Tail recursion |
| `binrec` | `[P] [T] [R1] [R2] -> ...` | Binary recursion |
| `genrec` | `[P] [T] [R1] [R2] -> ...` | General recursion |
| `primrec` | `X [I] [C] -> R` | Primitive recursion |
| `condlinrec` | `[..] -> ...` | Linear recursion with condition clauses |
| `condnestrec` | `[..] -> ...` | Nested recursion with condition clauses |
| `treestep` | `T [P] -> ...` | Apply P to each leaf |
| `treerec` | `T [O1] [O2] -> ...` | Tree recursion |
| `treegenrec` | `T [O1] [O2] [C] -> ...` | General tree recursion |

While a debug hook is armed, `while`, `linrec`, `tailrec`, `binrec`, `genrec`, `condlinrec`, and `condnestrec` use checked versions with a `debugdepth` ceiling. See [debug.md](debug.md).

---

## Symbols, help, and options

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `name` | `X -> S` | Name of a definition, or a type label |
| `intern` | `S -> X` | Look up a name and push the symbol |
| `body` | `U -> [P]` | Body of a user definition |
| `undefs` | `-> [S ..]` | Names that are interned and not yet defined |
| `help` | `->` | Print symbol names |
| `helpdetail` | `[..] ->` | Help for each symbol in the list |
| `manual_list` | `-> [..]` | Optable entries as `[name effect text]` lists |
| `_` | `-> "_"` | Push the underscore string |
| `setopt` | `V "name" ->` | Set `autoput`, `echo`, `undeferror`, `tracegc`, `debug`, `debugdepth`, or `debughook` |
| `getopt` | `"name" -> V` | Read an option |
| `debugframe` | `-> [file line col name]` | Factor about to run, inside the debug hook |
| `debugforce` | `-> B` | True when the hook was entered for a forced stop |
| `debugerror` | `-> S` | Message for that forced stop, or `""` |

---

## Terminal

These are used by `lib/term.joy`. See [term.md](term.md).

| Operator | Stack effect | Description |
|----------|--------------|-------------|
| `term-raw` | `->` | Put stdin in raw mode |
| `term-restore` | `->` | Restore the saved terminal state |
| `term-size` | `-> I I` | Height under width |
| `term-flag` | `I -> I` | Read catch-Ctrl-C (0) or catch-Ctrl-Z (1) |
| `term-setflag` | `I I -> I` | Set a catch flag. Slot under the new value. Pushes the old value |
| `term-suspend` | `->` | Send `SIGSTOP` to this process |

---

## Internal names

The optable also holds type descriptions (` integer type` and the rest), `__ILLEGAL`, `__COPIED`, `__USR`, `__ANON_FUNCT`, `__dump`, `__memorymax`, `__symtabmax`, `__symtabindex`, `symtabmax`, and `symtabindex`. They are not part of the user language.

---

## Notes

- Sets are bitmasks of small non-negative integers, 0 through 63.
- `put` prints Joy syntax. `putchars` prints raw characters.
- `cond` takes predicate-action pairs and an optional default.
- `helpdetail` needs a list: `[fread] helpdetail.`
