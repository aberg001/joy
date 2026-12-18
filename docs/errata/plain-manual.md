# plain-manual errata

This file records places where the published Joy manual (`joy1/plain-manual.html`; a factor extract is [language/manual.md](../language/manual.md))
disagrees with the reference joy1 implementation (`joy1/src/interp.c`).
We follow joy1 as the primary oracle for goy semantics; where it diverges from
the manual we note it here so the divergence is auditable.

Format per entry:
- Subject: the primitive or combinator
- Manual says: ...
- joy1 does:  ...
- goy does: ...
- Decision: ... (and a tag if we keep a manual-faithful or joy1-faithful choice)

## CRITICAL PATTERN: `cond` argument layout

Manual: (see plain-manual.html: `cond: [..[[Bi] Ti]..[D]] -> ...`).
joy1: same layout, but each `Bi` is run as a Joy program.  See existing tests.
goy: as documented in our `cond_`.
Decision: documented.

## `case` and `opcase` default behaviour and stack consumption

Manual (`plain-manual.html` lines 404-408):
- `opcase: X [..[X Y]..] -> [Y] i`  — "Indexing on type of X, returns the list [Ys]."
- `case:   X [..[X Y]..] -> Y i`   — "Indexing on the value of X, execute the matching Y."

joy1: dispatch as documented, but **the LAST branch acts as a default** if no
preceding branch matches.  Specifically:

- `opcase`: scans pairs left to right, comparing each pair's first element's
  *type* against X's type.  When a type matches, the matching branch's Y is
  produced.  If nothing matches, the LAST branch's Y is returned instead.
  **Stack consumption**: `opcase` *never* consumes X. Whether matching or
  default, X remains on the stack below the result Y.
  
- `case`: scans pairs left to right, comparing each pair's first element's
  *value* against X's value.  When a value matches, that branch's Y body
  *runs*, leaving its result on the stack.  If no match, the LAST branch's Y
  body *runs* as a default.
  **Stack consumption**: 
  - **Matching branch**: `case` consumes X *before* executing Y. The Y body
    runs with X already removed from the stack.
  - **Default branch**: X is *not* consumed. The default Y body runs with X
    still on the stack, allowing error messages to include the unmatched value.

This default-branch and stack-consumption behavior is NOT in the manual.
We document it here so the divergence is auditable.

Decision: goy should match joy1's actual behaviour; the canonical tests
`test/canonical/dispatch.joy` exercise this.  Subjects may update the
plain-manual to mention the default behaviour and stack consumption at some point.

```
cond  [ [ [B1] T1 ]  [ [B2] T2 ]  ...  [ D ] ]  ->   ...
```

A **cond-branch** is a list:

- The **first element** is a list, `B`.  Joy executes `B` as a program.
  Whatever value `B` leaves on top of the stack is checked for truthiness.
- The **remainder of the list is T**, the *tail*.  T sits at positions
  1..end of the branch list and consists of the action statements
  written as raw Joy *items*: a literal pushes, a USR_ invokes, a
  LIST_-quote is pushed as a value.  There is no enclosing `[ ]`
  around `T` — those statements are direct children of the branch,
  not wrapped in another list.  We do *not* run `i` on T automatically;
  doing so would make it impossible for T to "take as its action" the
  pushing of a list onto the stack, which is a legitimate cond-branch
  outcome.

A **default branch** is `[ D ]` — a *one-element* list whose only item
is a single list `D` (the "default program").  Depending on the desired
effect, that one item may itself be a list (which `cond` will execute
when no other branch matches) or a single symbol or literal.  In
practice the canonical form is `<default-as-list>` followed by `i`, so
that the contents of `D` actually run.

Examples:

```
[ [[ false ] "no" putln ]
  [[ true ] "yes" putln ]
  [ "default" putln i ] ] cond
```
Will always print "yes", because the second branch's `B` (= `[ true ]`)
evaluates to truthy and T (`"yes" putln`) runs.

```
[ [[ false ] [ false-side ] i ]
  [[ true ] [ true-side ] i ]
  [ [ "default" putln ] i ] ] cond
```
Will leave the list `[ true-side ]` on the stack.  (T as written here is
a list-content with `i` to invoke it, not bare statements.)

**Put T's logic at the tail of the branch list, NOT inside another `[ ]`.**
This is the only pattern our `cond_` recognizes; if you want a single
quoted-action, end that quote with `i` so the runtime actually executes
its body.

If you ever change `cond_`, remember: a cond-branch is a list
whose head is a list (the condition program) and whose tail is the
action program. The default branch is one extra list `[D]` (mandatory
trailing item) and is run only when no branch's `B` is truthy.

## The default branch `[D]` is mandatory

A `cond` argument that has the "0 or more branches followed by default" form
implemented here.  cond iterates over the list from the front, evaluating a
branch's `B` and (if truthy) running that branch's `T`.  It keeps
going until exactly one item is left (the last item); once only one
item remains cond simply executes that last item's contents as the
default program `D`.  The "default branch `[D]`" is therefore
*mandatory* — the last list-item in the argument to `cond` is always
treated as the default and is run if no other branch matches.

```
empty:            [ [] ] cond.                         -> no-op
zero branches:    error (no default present)
one branch+def:   [ [ B1 T1 ] [ D ] ] cond
n branches+def:   [ [ [B1] T1 ] [ [B2] T2 ] ... [ [Bn] Tn ] [ D ] ] cond
```

The "1-item-left sentinel" is the loop's terminator in our reference
implementation (`p != nil && p.Next != nil`).  When we land on the
last item the loop exits and the `else` arm runs the contents of
that last item as `D`.

## CRITICAL PATTERN: control-flow truthiness vs `null`

Manual (`plain-manual.html`): describes `branch`, `ifte`, `while`, and related
combinators in terms of a boolean condition (`B`), without spelling out what
counts as true for non-boolean stack values.  `null` is documented as a
separate emptiness / zero-ness predicate.

joy1 (`interp.c`): control combinators do **not** call `null`. They test the
condition node as **`u.num != 0`** (C union field shared by integers, booleans,
list/set pointers, etc.):

| Site | joy1 test |
|------|-----------|
| `branch` | `SAVED3->u.num ? T : F` |
| `ifte` | after running `[B]`, `result = stk->u.num` then `result ? T : F` |
| `while` | after test quote, `if (! stk->u.num) break` |
| `cond` / `condlinrec` / `genrec` / `some` / `all` / … | same `u.num` rule |

Practical matrix (also exercised by `test/canonical/truthiness.joy`):

| Value | `null` | `branch` / `ifte` (truth) |
|-------|--------|---------------------------|
| `0` | true | **falsy** |
| `1` | false | truthy |
| `false` | true | falsy |
| `true` | false | truthy |
| `[]` | true | **falsy** (nil list pointer) |
| `[1]` | false | truthy |
| `{}` | true | **falsy** (empty bitset) |
| `{1}` | false | truthy |
| `""` | **true** | **truthy** |
| `"a"` | false | truthy |

**Famous quirk — empty string:** `"" null` is true (empty C string), but
`"" ["T"] ["F"] branch` takes the true branch because joy1 stores a non-null
`char *` and reads it via `u.num`.  So emptiness and control-flow truth are
**not** the same predicate.

Related: `not` is also not a simple logical inverse of `null`:

- `BOOLEAN_` / `CHAR_` / `INTEGER_` / `LIST_`: `! u.num` (so `0 not` and `[] not` → true)
- `STRING_`: **non-empty?** — `"" not` → false, `"a" not` → true
- `SET_`: bitwise complement (not a boolean)

goy: matches joy1 via a shared `joyTruthy` helper used by `branch`, `ifte`,
`while`, `tailrec`, `cond*`, `genrec`, `some`, `all`, etc.  `null` and `not`
keep their type-specific joy1 rules.

Decision: joy1-faithful.  Canonical coverage: `test/canonical/truthiness.joy`
(and control paths in `control.joy` / `while.joy` that use real booleans).

Do **not** “fix” empty-string branch-truthiness to match `null`; that would
break joy1 compatibility.  If the published manual is updated, it should state
explicitly that control combinators use numeric/pointer non-zero-ness, not
`null`.

## `grmlib` `generate` and `ifte` branch order

Manual: `ifte` is `[B] [T] [E] ifte` — run `B`; if true execute `T`, else `E`.
joy1 (`interp.c` `ifte_`): after `B`, `result ? T : E` (top of stack is `E`,
next is `T`, then `B`).  goy matches that.

**Library bug (not an interpreter bug):** historical `lib/grmlib.joy` defined
`generate` roughly as:

```joy
generate ==
  [ pop pop size > ]       (* B: room left when limit > size(acc) *)
  [ pop pop pop pop ]      (* was T — "got enough" / stop *)
  [ …work… ]               (* was E — expand grammar *)
  ifte;
```

Stack at entry is bottom→top: `limit  acc  cont  expr`.  Condition
`pop pop size >` leaves **true** when the accumulator still has room
(`limit > size(acc)`), which is the **normal start** (`acc = []`).

Because `ifte` takes **T when true**, the old T/E order meant every call with
an empty accumulator hit the stop arm immediately: **no strings generated**.
Both modern joy1 and goy agreed (optrace-identical); the historic
`joy1/src/grmtst.out` (2002) shows generate working, so either an older
`grmlib` had the arms correct or the golden was produced under a different
library layout.

**Fix (in-tree `lib/grmlib.joy`, mirrored to `goy/lib` and `joy1/lib`):** put
the work quotation in **T** and the stop quotation in **E**:

```joy
generate ==
  [ pop pop size > ]       (* true ⇒ room left *)
  [ …work… ]               (* T *)
  [ pop pop pop pop ]      (* E: size ≥ limit *)
  ifte;
```

After this change, `grmtst` generation matches the golden again
(`["The" "cat" …]`, arith strings, etc.) on both interpreters.

**Lesson for optrace debugging:** when joy1 and goy traces match but a
library feature is dead, suspect Joy source (`ifte` arm order, `cond` layout)
before the C/Go runtime.  Confirm `ifte` with a tiny probe
(`[true] ["T"] ["E"] ifte` → `"T"`).

Decision: keep joy1-faithful `ifte`; correct `grmlib` so B’s true arm is the
work path.  Regression: `goy/test/grmtst.joy` / historic gen lines in
`joy1/src/grmtst.out`.

## Canonical test suite — status

The `test/canonical/` directory holds small self-contained Joy tests
that exercise each documented primitive (per `plain-manual.html`)
against the joy1 reference implementation.  Each test file
`()` is paired with a `.out` file capturing the expected stdout.

A side runner, ../test-canonical-runner.sh (kept in /tmp), uses
goy's symlinked binary and compares outputs.

Authoritative test runs (joy1 source-of-truth oracle):

  17 pass under joy1: aggs, arith, combinators, combinators2, control,
                     dispatch, ifx, introspect, io, logicals, math1,
                     preds, sets, stack, strings, typepreds, while.
   1 ignored:       higher — joy1 passes; goy's `fold_` panics
                     on the underlying panic; documented goy bug
                     pending fix.

Updates to plain-manual semantics tracked here, with each test
matching the joy1 behaviour tested in ../test/canonical/.

## Canonical test cosmetic conventions

Each `.joy` file in `test/canonical/` is grouped into named sections
sectioned by `"=== <label>" putln.` markers.  These labels travel to
stdout and live in the matching `.out` file with the rest of the
output, so humans inspecting `.out` files can orient themselves
without having to lookup the `.joy` source.  The runner
`test/canonical/run-canonical.sh` treats the markers as opaque
content (literal lines in the diff); the markers carry no semantic
meaning to the runner.

No joy1 `cond`, `case`, or `opcase` semantics are documented in
`plain-manual.html`; see the entries above for the joy1-faithful
behaviour our tests exercise.

