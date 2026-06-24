# Joy Library Files

Core libraries in `goy/lib/` and `joy1/lib/`.  Libraries are loaded via
`include "libname.joy"` or `libload`.  User library `usrlib.joy` loaded on
startup from search path.

---

## `lib/inlib.joy` — Include/Definition Infrastructure

**Dependencies:** none (foundation library)

Key definitions:
- `i` → simple `dip`-based implementation of the `i` combinator
- `*` via `dip` and `i` for prefix multiplication
- `dip` → definition (but may be primitive)
- `nullary`, `unary`, `binary`, `ternary` — quotation execution combinators that collect results
- `app2`, `app3` — apply quotation to two/three values
- `construct` — build values from programs
- `branch` — conditionally execute one of two quotations

---

## `lib/lib.joy` — Core Library

**Dependencies:** `inlib.joy` (via `DEFINE` / `LIBDEF`)

Key definitions:
- Arithmetic: `*`, `/`, `rem`, `div`, `pred`, `succ`, `neg`, `abs`, `pow`, `sqrt`, `gcd`, `lcm`, `max`, `min`, `sign`, `odd`, `even`
- List: `first`, `rest`, `cons`, `swons`, `uncons`, `at`, `size`, `reverse`, `concat`, `append`, `take`, `drop`, `split`, `null?`, `unit`
- Comparison: `<`, `>`, `<=`, `>=`, `compare`, `compcase`, `equal`, `notequal`, `less`, `greater`
- Boolean: `and`, `or`, `xor`, `not`
- Combinators: `map`, `step`, `fold`, `filter`, `some`, `all`, `treestep`, `times`, `while`, `linrec`, `tailrec`, `genrec`, `binaryrec`, `primrec`
- `cond`, `case`, `when`, `unless`, `ifte`
- `cleave`, `spread`, `dip`, `sip`
- Stack: `stack`, `unstack`, `choice`
- Set: `setsize`, `sethas`, `setput`, `setremove`, `setand`, `setor`, `setxor`, `setdiff`, `power`
- String: `strlen`, `strconcat`, `strtoint`, `inttostr`, `strtolist`, `listtostr`
- IO: `put`, `puts`, `get`, `fopen`, `fclose`, `fread`, `fwrite`, `fflush`
- Meta: `help`, `helpdetail`, `manual`, `manualfile`, `undefs`, `undeferror`

---

## `lib/name.joy` — Name Library

**Dependencies:** none (simple definitions)

Defines `NAME` dictionary — general-purpose named constants, ansi escape
sequences, character constants, type names, standard sets.

---

## `lib/setstad.joy` — Standard Settings

**Dependencies:** `name.joy`

Defines `STANDARD-SETTING` — standard test settings dictionary with operator
definitions for `unops`, `binops`, `listunops`, `listbinops`, and type
testing predicates.  Used by `symtst.joy` for symbol library testing.

---

## `lib/camtst.joy` — Categorized List Standard

**Dependencies:** `name.joy`

Defines `CATLIS` — list categorizations used in symbol library tests.

---

## `lib/conv.joy` — Conversion Library

**Dependencies:** none

Type conversion operators: `float`, `integer`, `char`, `strtofloat`,
`floattostr`, `format`, `formatf`.

---

## `lib/seq.joy` — Sequence Library

**Dependencies:** none

Sequence operations: `of`, `swat`, `map`, `size`, `take`, `drop`, `split`,
`first`, `rest`, `null?`, `reverse`, `concat`, `append`, `appendto`.

---

## `lib/symlib.joy` — Symbol Library

**Dependencies:** `lib.joy`

Generates comprehensive symbol tables for all operator types (`unops`,
`binops`, etc.) by scanning the optable.  Defines `symbols` function and
tests for symbol membership using `in`.

---

## `lib/joy0.joy` — Joy0 Interpreter

**Dependencies:** `lib.joy`

Implements the joy0 combinator-based interpreter:
- `joy0s` — short version
- `joy0l` — long version (more detailed)
- `case` combinator for type-case analysis
- Full type dispatch: integer, char, boolean, string, list, set, float, map

The `joy0` interpreter uses `cond` (defined in `lib.joy`) for its main
dispatch loop.  Each type has predicates and action quotations.

---

## `lib/joy1.joy` — Joy1 Interpreter

**Dependencies:** `lib.joy`, `symlib.joy`

Extended interpreter that builds on joy0.

---

## `lib/mth.joy` — Math Library

**Dependencies:** none

Additional math: `f+`, `f-`, `f*`, `f/`, `fneg`, `fabs`, `fsqrt`, `fpow`,
`fmax`, `fmin`, `floor`, `ceiling`, `trunc`, `sin`, `cos`, `tan`, `asin`,
`acos`, `atan`, `atan2`, `sinh`, `cosh`, `tanh`, `log`, `log10`, `exp`,
`rand`, `srand`.

---

## `lib/map.joy` — Ordered Map Library

**Dependencies:** none

Ordered map (association list) operations: `mapentry`, `mapget`, `mapput`,
`mapremove`, `mapkeys`, `mapvals`, `maptop`, `pairs`, `unpairs`, `mapmerge`,
`mapsize`, `mapclear?`, `maphas`.

---

## `lib/set.joy` — Set Library

**Dependencies:** none

Set operations: `setsize`, `sethas`, `setput`, `setremove`, `setand`, `setor`,
`setxor`, `setdiff`, `listtoset`, `settolist`, `power`.

---

## `lib/incl.joy` — Include Logic

**Dependencies:** `lib.joy`

Module and include infrastructure: `module`, `hide`, `end`, `public`,
`private`, `include`, `libload`, `transfer`, `interp`.

---

## `lib/agt.joy` — Agent Library

**Dependencies:** none

Agent/process combinators for parallel execution.

---

## `usrlib.joy` — User Library

**Dependencies:** none

Loaded on startup.  Used for user-specific definitions.  Typically empty
or contains personal utility definitions.

---

## Library Dependencies

```
usrlib.joy (autoloaded on startup)
  └─ (may include anything)

inlib.joy (foundation)
  └─ lib.joy (core)
       ├─ name.joy → setstad.joy → camtst.joy (testing infrastructure)
       ├─ symlib.joy (symbol scanning)
       ├─ joy0.joy (joy0 interpreter)
       │    └─ joy1.joy (joy1 interpreter)
       ├─ mth.joy (math)
       ├─ map.joy (ordered maps)
       ├─ set.joy (sets)
       ├─ seq.joy (sequences)
       ├─ conv.joy (conversion)
       ├─ incl.joy (modules, includes)
       └─ agt.joy (agents)
```
