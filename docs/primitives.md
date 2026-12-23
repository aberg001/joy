# Joy Primitive Operators

Catalog of primitive operators in goy. `goy/src/prims.go` (`initOptable` / `register`) is the source of truth if this list drifts.
Organized by category.  Stack notation: `A B -> C` means A and B are consumed,
C is produced.

---

## Stack Operations (15)

| Operator   | Stack Effect                          | Description                          |
|------------|---------------------------------------|--------------------------------------|
| `id`       | `->`                                  | Identity (no-op)                     |
| `dup`      | `X -> X X`                            | Duplicate top of stack               |
| `dupd`     | `X Y -> X X Y`                        | Duplicate under top                  |
| `pop`      | `X ->`                                | Pop top of stack                     |
| `popd`     | `X Y -> Y`                            | Pop under top                        |
| `popop`    | `X Y Z -> Z`                          | Pop two under top                    |
| `swap`     | `X Y -> Y X`                          | Swap top two                         |
| `swapd`    | `X Y Z -> Y X Z`                      | Swap under top                       |
| `rollup`   | `X Y Z -> Z X Y`                      | Roll third to top                    |
| `rolldown` | `X Y Z -> Y Z X`                      | Roll top to third                    |
| `rotate`   | `X Y Z -> Y Z X`                      | Rotate (synonym for rolldown)        |
| `choice`   | `T F B -> X`                          | If B is true, push T; else push F    |
| `?`        | `->`                                  | Print stack (debug)                  |
| `stack`    | `-> [...]`                            | Push copy of entire stack as list     |
| `unstack`  | `[...] ->`                            | Replace stack with list elements     |

---

## Integer Arithmetic (19)

| Operator | Stack Effect                | Description                      |
|----------|-----------------------------|----------------------------------|
| `+`      | `Int Int -> Int`            | Add                              |
| `-`      | `Int Int -> Int`            | Subtract                         |
| `*`      | `Int Int -> Int`            | Multiply                         |
| `/`      | `Int Int -> Int`            | Integer divide (floor)           |
| `rem`    | `Int Int -> Int`            | Remainder                        |
| `div`    | `Int Int -> Int`            | Integer divide (truncate toward 0)|
| `pred`   | `Int -> Int`                | Decrement                        |
| `succ`   | `Int -> Int`                | Increment                        |
| `neg`    | `Int -> Int`                | Negate                           |
| `abs`    | `Int -> Int`                | Absolute value                   |
| `pow`    | `Int Int -> Int`            | Exponentiation                   |
| `sqrt`   | `Int -> Int`                | Integer square root              |
| `gcd`    | `Int Int -> Int`            | Greatest common divisor          |
| `lcm`    | `Int Int -> Int`            | Least common multiple            |
| `max`    | `Int Int -> Int`            | Maximum                          |
| `min`    | `Int Int -> Int`            | Minimum                          |
| `sign`   | `Int -> Int`                | Sign (-1, 0, 1)                  |
| `odd`    | `Int -> Boolean`            | Is odd?                          |
| `even`   | `Int -> Boolean`            | Is even?                         |

---

## Floating-Point Arithmetic (13)

| Operator   | Stack Effect                    | Description                    |
|------------|---------------------------------|--------------------------------|
| `f+`       | `Float Float -> Float`          | Float add                      |
| `f-`       | `Float Float -> Float`          | Float subtract                 |
| `f*`       | `Float Float -> Float`          | Float multiply                 |
| `f/`       | `Float Float -> Float`          | Float divide                   |
| `fneg`     | `Float -> Float`                | Float negate                   |
| `fabs`     | `Float -> Float`                | Float absolute value           |
| `fsqrt`    | `Float -> Float`                | Float square root              |
| `fpow`     | `Float Float -> Float`          | Float power                    |
| `fmax`     | `Float Float -> Float`          | Float maximum                  |
| `fmin`     | `Float Float -> Float`          | Float minimum                  |
| `floor`    | `Float -> Float`                | Floor                          |
| `ceiling`  | `Float -> Float`                | Ceiling                        |
| `trunc`    | `Float -> Float`                | Truncate                       |

---

## Comparison (14)

| Operator        | Stack Effect               | Description                     |
|-----------------|----------------------------|---------------------------------|
| `=`             | `X X -> Boolean`           | Equal                           |
| `!=`            | `X X -> Boolean`           | Not equal                       |
| `<`             | `X X -> Boolean`           | Less than                       |
| `>`             | `X X -> Boolean`           | Greater than                    |
| `<=`            | `X X -> Boolean`           | Less than or equal              |
| `>=`            | `X X -> Boolean`           | Greater than or equal           |
| `equal`         | `X X -> Boolean`           | Deep equal (alias for `=`)      |
| `notequal`      | `X X -> Boolean`           | Not equal (alias for `!=`)      |
| `less`          | `X X -> Boolean`           | Less than (alias for `<`)       |
| `greater`       | `X X -> Boolean`           | Greater than (alias for `>`)    |
| `compare`       | `X X -> -1|0|1`            | Comparison (-1, 0, 1)           |
| `compcase`      | `X X [P] [Z] [N] -> ...`  | Three-way case (positive/zero/negative) |
| `min`           | `X X -> X`                 | Minimum                         |
| `max`           | `X X -> X`                 | Maximum                         |

---

## Boolean Logic (6)

| Operator | Stack Effect          | Description              |
|----------|-----------------------|--------------------------|
| `and`    | `B B -> B`            | Logical AND             |
| `or`     | `B B -> B`            | Logical OR              |
| `xor`    | `B B -> B`            | Logical XOR             |
| `not`    | `B -> B`              | Logical NOT             |
| `true`   | `-> true`             | Push boolean true       |
| `false`  | `-> false`            | Push boolean false      |

---

## List Operations (20)

| Operator    | Stack Effect                          | Description                               |
|-------------|---------------------------------------|-------------------------------------------|
| `first`     | `[...] -> X`                          | First element of list                     |
| `rest`      | `[...] -> [...]`                      | All but first element                     |
| `cons`      | `X [...] -> [X ...]`                  | Prepend element to list                   |
| `swons`     | `[...] X -> [X ...]`                  | Prepend (swapped args)                    |
| `uncons`    | `[...] -> X [...]`                    | Split first element from rest             |
| `unswons`   | `[...] -> [...] X`                    | Split rest from first (swapped)           |
| `at`        | `[...] Int -> X`                      | Element at index (0-based)                |
| `size`      | `[...] -> Int`                        | List length                               |
| `reverse`   | `[...] -> [...]`                      | Reverse list                              |
| `concat`    | `[...] [...] -> [...]`                | Concatenate two lists                     |
| `append`    | `[...] X -> [...]`                    | Append element to end of list             |
| `appendto`  | `X [...] -> [...]`                    | Append element (swapped args)             |
| `take`      | `[...] Int -> [...]`                  | Take first N elements                     |
| `drop`      | `[...] Int -> [...]`                  | Drop first N elements                     |
| `split`     | `[...] Int -> [...] [...]`            | Split at index                            |
| `null?`     | `[...] -> Boolean`                    | Is list empty?                            |
| `unit`      | `X -> [X]`                            | Wrap in singleton list                    |
| `of`        | `Int [...] -> X`                      | Element at index (alias for at)           |
| `swat`      | `[...] Int -> X`                      | Element at index (swapped)                |
| `list?`     | `X -> Boolean`                        | Is value a list?                          |

---

## Set Operations (12)

| Operator    | Stack Effect                  | Description                      |
|-------------|-------------------------------|----------------------------------|
| `setsize`   | `{...} -> Int`                | Number of elements in set        |
| `sethas`    | `Int {...} -> Boolean`        | Does set contain element?        |
| `setput`    | `{...} Int -> {...}`          | Add element to set               |
| `setremove` | `{...} Int -> {...}`          | Remove element from set          |
| `setop`     | `{...} {...} -> {...}`        | Abstract set operation (via N_op field) |
| `setand`    | `{...} {...} -> {...}`        | Set intersection                 |
| `setor`     | `{...} {...} -> {...}`        | Set union                        |
| `setxor`    | `{...} {...} -> {...}`        | Set symmetric difference         |
| `setdiff`   | `{...} {...} -> {...}`        | Set difference                   |
| `power`     | `{...} -> {{...}...}`         | Power set (all subsets)          |
| `listtoset` | `[...] -> {...}`              | Convert list to set              |
| `set?`      | `X -> Boolean`                | Is value a set?                  |

---

## String Operations (14)

| Operator      | Stack Effect                  | Description                     |
|---------------|-------------------------------|---------------------------------|
| `strlen`      | `"..." -> Int`                | String length                   |
| `strtoint`    | `"..." -> Int`                | Parse string to integer         |
| `inttostr`    | `Int -> "..."`                | Format integer as string        |
| `strconcat`   | `"..." "..." -> "..."`        | Concatenate strings             |
| `strsplit`    | `"..." "..." -> [...]`        | Split string by delimiter       |
| `strtolist`   | `"..." -> [...]`              | Convert string to char list     |
| `listtostr`   | `[...] -> "..."`              | Convert char list to string     |
| `strtofloat`  | `"..." -> Float`              | Parse string to float           |
| `floattostr`  | `Float -> "..."`              | Format float as string          |
| `strtoarray`  | `"..." -> {...}`              | Convert string to set of chars  |
| `strfromarray`| `{...} -> "..."`              | Convert set of chars to string  |
| `format`      | `"..." [...] -> "..."`        | Format string (C-style)         |
| `formatf`     | `"..." [...] -> "..."`        | Format float (C-style)          |
| `string?`     | `X -> Boolean`                | Is value a string?              |

---

## Ordered Map Operations (15)

| Operator      | Stack Effect                          | Description                         |
|---------------|---------------------------------------|-------------------------------------|
| `mapentry`    | `Key Val -> [[Key Val]]`              | Create single-entry map             |
| `mapget`      | `Map Key -> [Val]`                    | Lookup key, return list (0 or 1)    |
| `mapput`      | `Map Key Val -> Map`                  | Insert/update key-value             |
| `mapremove`   | `Map Key -> Map`                      | Remove key                          |
| `mapkeys`     | `Map -> [Key...]`                     | List of keys                        |
| `mapvals`     | `Map -> [Val...]`                     | List of values                      |
| `maptop`      | `Map -> [[Key Val]]`                  | Convert map to list of entries      |
| `pairs`       | `Map -> [[Key Val]...]`              | Same as maptop                      |
| `unpairs`     | `[[Key Val]...] -> Map`              | Convert list of entries to map      |
| `mapmerge`    | `Map Map -> Map`                      | Merge two maps (last wins)          |
| `mapsize`     | `Map -> Int`                          | Number of entries                   |
| `mapclear?`   | `Map -> Boolean`                      | Is map empty?                       |
| `maphas`      | `Map Key -> Boolean`                  | Does key exist?                     |
| `mapdup`      | `Map -> Map Map`                      | Duplicate map                       |
| `map?`        | `X -> Boolean`                        | Is value a map?                     |

---

## I/O and System Operations (36)

| Operator       | Stack Effect                     | Description                        |
|----------------|----------------------------------|------------------------------------|
| `put`          | `X ->`                           | Print value                        |
| `puts`         | `"..." ->`                       | Print string                       |
| `putchars`     | `X ->`                           | Print a string, or a list of character codes. Silent inside an include unless verbose |
| `get`          | `-> X`                           | Read a Joy value from stdin        |
| `readchars`    | `-> [...]`                       | Read all chars from stdin          |
| `writeschars`  | `[...] ->`                       | Write char list to stdout          |
| `fopen`        | `"..." "..." -> File`            | Open file (mode: "r", "w", etc.)   |
| `fclose`       | `File ->`                        | Close file                         |
| `fread`        | `File Int -> [...]`              | Read Int bytes. Replaces the file with a list of integers. A short read does not set `feof` |
| `fwrite`       | `File [...] ->`                  | Write char list to file            |
| `fgetch`       | `File -> File Char`              | Read one byte. The file stays on the stack |
| `fgets`        | `File -> File "..."`             | Read one line. The file stays on the stack |
| `feof`         | `File -> File Boolean`           | True after a read on this file returned no data. See below |
| `fseek`        | `File Int Int -> File Boolean`   | Seek. A successful seek clears `feof` |
| `fflush`       | `File ->`                        | Flush file buffer                  |
| `remove`       | `"..." ->`                       | Delete file                        |
| `rename`       | `"..." "..." ->`                 | Rename file                        |
| `stat`         | `"..." -> [...]`                 | File stat (list of properties)     |
| `fileexists?`  | `"..." -> Boolean`               | Does file exist?                   |
| `filetype`     | `"..." -> "..."`                 | File type string                   |
| `filetime`     | `"..." -> Int`                   | File modification time             |
| `filesize`     | `"..." -> Int`                   | File size in bytes                 |
| `dir`          | `"..." -> [...]`                 | List directory contents            |
| `dir?`         | `"..." -> Boolean`              | Is path a directory?               |
| `system`       | `"..." -> Int`                   | Execute shell command               |
| `system?`      | `"..." -> Boolean`              | Can system() be called?            |
| `gc`           | `->`                             | Prints `gc (noop in Go)`           |
| `getenv`       | `"..." -> "..."`                 | Get environment variable            |
| `argc`         | `-> Int`                         | Length of `argv`                   |
| `argv`         | `-> [...]`                       | Argument strings after the interpreter name, as passed. The script path is first |
| `abort`        | `->`                             | Stop the current term; later terms still run |
| `quit`         | `->`                             | Exit. After a file abort, status is 1; otherwise 0 |
| `clock`        | `-> Int`                         | Get milliseconds since epoch       |
| `time`         | `-> Int`                         | Get seconds since epoch            |

`feof` reports a flag on the open file. `fgetch`, `fgets`, and `fread` set that flag only when a read returns no data. Reading the last bytes leaves `feof` false. A successful `fseek` clears it. Details: [term.md](term.md).

---

## Combinators (54)

Combinators execute quoted programs on the stack.

### Basic Combinators (6)

| Operator   | Stack Effect                        | Description                          |
|------------|-------------------------------------|--------------------------------------|
| `i`        | `[P] -> ...`                        | Execute quotation P                  |
| `dip`      | `X [P] -> ...`                      | Save X, execute P, restore X         |
| `sip`      | `X [P] -> X ...`                    | Execute P while X on stack           |
| `app2`     | `X Y [P] -> ...`                    | Apply P to X, apply P to Y           |
| `app3`     | `X Y Z [P] -> ...`                  | Apply P to X, Y, Z                   |
| `apply`    | `[P] -> ...`                        | Same as i (alias)                    |

### Mapping and Iteration (8)

| Operator   | Stack Effect                        | Description                          |
|------------|-------------------------------------|--------------------------------------|
| `map`      | `[...] [P] -> [...]`                | Apply P to each element              |
| `step`     | `[...] [P] -> ...`                  | Apply P to each element sequentially |
| `fold`     | `[...] V [P] -> V`                  | Fold left (accumulator V, P: A X -> A)|
| `treestep` | `[...] [P] -> ...`                  | Tree step (recursive on sublists)    |
| `times`    | `Int [P] -> ...`                    | Execute P N times                    |
| `some`     | `[...] [P] -> Boolean`             | Does any element satisfy P?          |
| `all`      | `[...] [P] -> Boolean`             | Do all elements satisfy P?           |
| `filter`   | `[...] [P] -> [...]`               | Keep elements satisfying P           |

### Conditional Combinators (7)

| Operator   | Stack Effect                        | Description                          |
|------------|-------------------------------------|--------------------------------------|
| `ifte`     | `[Pred] [Then] [Else] -> ...`      | If-then-else                         |
| `branch`   | `B [Then] [Else] -> ...`           | Branch on boolean                    |
| `when`     | `B [P] -> ...`                      | If true, execute P                   |
| `unless`   | `B [P] -> ...`                      | If false, execute P                  |
| `cond`     | `[...] [P1] [Q1] ... [Default] ->` | Case analysis (pred-action pairs)    |
| `case`     | `X [[P1 Q1] [P2 Q2] ... [D]] ->`   | Pattern match (library definition)   |
| `ifinteger`| `X [P] [Q] -> ...`                  | If X is integer, execute P; else Q   |
| `ifstring` | `X [P] [Q] -> ...`                  | If X is string, execute P; else Q    |
| `iflist`   | `X [P] [Q] -> ...`                  | If X is list, execute P; else Q      |
| `ifset`    | `X [P] [Q] -> ...`                  | If X is set, execute P; else Q       |
| `ifmap`    | `X [P] [Q] -> ...`                  | If X is map, execute P; else Q       |

### Recursion Combinators (10)

| Operator    | Stack Effect                        | Description                          |
|-------------|-------------------------------------|--------------------------------------|
| `linrec`    | `[P] [T] [R1] [R2] -> ...`         | Linear recursion                     |
| `tailrec`   | `[P] [T] [R] -> ...`               | Tail recursion                       |
| `genrec`    | `[P] [T] [R1] [R2] -> ...`         | General recursion                    |
| `binaryrec` | `[P] [T] [R] -> ...`               | Binary recursion                     |
| `primrec`   | `[P] [R] -> ...`                   | Primitive recursion                  |
| `step`      | `[...] [P] -> ...`                  | Step over list (also iteration)      |
| `fold`      | `[...] V [P] -> V`                  | Fold (also iteration)                |
| `treestep`  | `[...] [P] -> ...`                  | Tree step (also iteration)           |
| `while`     | `[Pred] [Body] -> ...`             | While loop                           |
| `generate`  | `X [P] [Q] -> ...`                 | Generate (unfold) — produces lazy list|

### Quotation Combinators (5)

| Operator   | Stack Effect                        | Description                          |
|------------|-------------------------------------|--------------------------------------|
| `nullary`  | `[P] -> [R]`                        | Execute P, collect results in list  |
| `unary`    | `X [P] -> [R]`                      | Execute P with 1 param, collect     |
| `binary`   | `X Y [P] -> [R]`                    | Execute P with 2 params, collect    |
| `ternary`  | `X Y Z [P] -> [R]`                  | Execute P with 3 params, collect    |
| `cleave`   | `X [P] [Q] -> R1 R2`               | Apply two programs to same value    |
| `spread`   | `[X Y] [P] -> ...`                  | Spread pair as two args to P        |

### Meta Combinators (5)

| Operator    | Stack Effect                        | Description                          |
|-------------|-------------------------------------|--------------------------------------|
| `interp`    | `->`                                | Interactive interpreter              |
| `transfer`  | `[...] ->`                          | Transfer to another Joy program      |
| `float`     | `X -> Float`                        | Convert to float                     |
| `help`      | `->`                                | Print help summary                   |
| `helpdetail`| `"..." ->`                          | Print detailed help for operator     |

### Module Combinators (5)

| Operator    | Stack Effect                        | Description                          |
|-------------|-------------------------------------|--------------------------------------|
| `module`    | `[...] -> Module`                   | Define module                        |
| `hide`      | `[P] -> ...`                        | Execute P with hidden definitions    |
| `end`       | `->`                                | End current scope                    |
| `public`    | `->`                                | Set public access                    |
| `private`   | `->`                                | Set private access                   |

### Library Combinators (2)

| Operator    | Stack Effect                        | Description                          |
|-------------|-------------------------------------|--------------------------------------|
| `include`   | `"..." ->`                          | Include and execute file             |
| `undefs`    | `-> [...]`                          | List undefined symbols               |

`libload` is an `inilib` word, not a primitive. `undeferror` is a `usrlib` `DEFINE` over `getopt`. See [libraries.md](libraries.md).

### Interpreter options

Prefer `setopt` / `getopt`. Classic `set*` and getter names are `DEFINE`s in `usrlib.joy`, not primitives. They exist only after that library loads.

| Operator         | Stack Effect              | Description |
|------------------|---------------------------|-------------|
| `setopt`         | `V "name" ->`             | Set option (`autoput`, `echo`, `undeferror`, `tracegc`, `debug`, `debugdepth`, `debughook`) |
| `getopt`         | `"name" -> V`             | Get option value |
| `debugframe`     | `-> [file line col name]` | Factor about to run (inside debug hook) |
| `debugforce`     | `-> B`                    | True when the hook was entered for a forced stop |
| `debugerror`     | `-> S`                    | Message for that forced stop, or `""` |

### Type Testing (4)

| Operator   | Stack Effect          | Description              |
|------------|-----------------------|--------------------------|
| `integer?` | `X -> Boolean`        | Is value an integer?    |
| `char?`    | `X -> Boolean`        | Is value a character?   |
| `float?`   | `X -> Boolean`        | Is value a float?       |
| `boolean?` | `X -> Boolean`        | Is value a boolean?     |

### Type Conversion (3)

| Operator   | Stack Effect          | Description              |
|------------|-----------------------|--------------------------|
| `float`    | `X -> Float`          | Convert to float         |
| `integer`  | `X -> Int`            | Convert to integer       |
| `char`     | `X -> Char`           | Convert to character     |

---

## Internal / Debug (7)

| Operator    | Stack Effect               | Description                       |
|-------------|----------------------------|-----------------------------------|
| `saved`     | `-> SAVED`                 | Create saved state snapshot       |
| `restore`   | `SAVED ->`                 | Restore saved state               |
| `saverecover`| `[P] SAVED -> ...`        | Execute P, restore on error       |
| `gc`        | `->`                       | Prints `gc (noop in Go)`          |
| `clock`     | `-> Int`                   | Millisecond timestamp             |

## Operators by N_op constant (optable order)

The optable (`prims.go`) defines each primitive with:
- String name
- Integer arity (0 or 1 for most)
- Function pointer

Total: ~212 entries.  The complete list in optable order includes all of the above,
plus synonyms and library-loading infrastructure primitives.

### Notes

- `pop` frees the node (decrements reference-like tracking).
- `dup` creates a new node with `newNode(o.Op, o.Val, ec.Stk)`.
- Arithmetic: `+`, `-`, `*`, `/`, `rem`, `div` work on integers; `f+`, `f-`, etc. on floats.
- Comparison operators work across types (integers, chars, strings, booleans, sets).
- `compare` returns `-1`, `0`, or `1` (like C's `strcmp`/`memcmp` semantics).
- Sets are limited to small non-negative integers (fits in 64-bit bitmask).
- `put` outputs Joy-syntax representation; `puts` outputs raw string.
- `cond` semantics: predicate-action pairs followed by optional default action.
