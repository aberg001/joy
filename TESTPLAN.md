# Joy Programming Language Test Plan

## Overview

This document outlines the manual test suite for Joy language implementations in this repository:

- **`joy1/`** — reference C implementation (`bin/joy`)
- **`goy/`** — Go port (`goy/bin/goy`)

Tests live in `joy1/test/` (canonical) and are mirrored in `goy/test/`. Expected output is in `joy1/src/*.out`.

## Test Structure

| Test file | Expected output | Primary focus |
|-----------|-----------------|---------------|
| `test.joy` | `joytut.out` | Core libs, `cube-root`, `argc`/`argv` |
| `modtst.joy` | `modtst.out` | `DEFINE`, `HIDE`, `MODULE`, scoping |
| `symtst.joy` | `symtst.out` | `symlib` expression translators |
| `mtrtst.joy` | `mtrtst.out` | `mtrlib` matrix/vector ops |
| `plgtst.joy` | `plgtst.out` | `plglib` propositional logic |
| `laztst.joy` | `laztst.out` | `lazlib` lazy lists |
| `lsptst.joy` | `lsptst.out` | `lsplib` Lisp interop |
| `jp-joytst.joy` | `jp-joytst.out` | `jp-joyjoy` tracing combinators |
| `grmtst.joy` | `grmtst.out` | `grmlib` grammars / regexes |

---

## modtst.joy — module and scoping test (detailed)

**Source:** `joy1/test/modtst.joy` (same in `goy/test/modtst.joy`)  
**Expected:** `joy1/src/modtst.out`  
**Setup:** `2 setecho.` and `1 setundeferror.` (echo input; undefined symbols abort at runtime)

### Part 1 — nested `DEFINE` / `HIDE` (lines 1–39)

Defines English number words `zero`…`seven` with nested `HIDE`/`IN`/`END` blocks that introduce French (`un`, `deux`, …) and German (`eins`, `zwei`, `drei`, …) names in inner scopes.

| Step | Input | Expected behaviour |
|------|-------|-------------------|
| 0–6 | `zero.` … `six.` | Print `0` … `6` |
| 7 | `seven.` | **Error** — `drei` is out of scope (hidden in inner `HIDE` that ended before `seven` body) |
| | | `run time error: definition needed for drei` |

### Part 2 — top-level `HIDE` (lines 41–48)

| Step | Input | Expected behaviour |
|------|-------|-------------------|
| `fifty.` | Uses `twenty` + `thirty` from enclosing `HIDE` | Prints `50` |
| `thirty.` | `thirty` not visible outside `HIDE` | **Error** — `run time error: definition needed for thirty` |

### Part 3 — `MODULE m1` (lines 50–64)

```
MODULE m1
    PRIVATE  a == "a"; b == "b"
    PUBLIC   ab == a b concat; ba == b a concat; abba == ab ba concat
    END
```

| Access | Expected |
|--------|----------|
| `m1.ab .` | `"ab"` |
| `m1.ba .` | `"ba"` |
| `m1.abba .` | `"abba"` |
| `m1.a .` / `m1.b .` | Parse-time error: `no such field in module` (private fields not exported), caret under field name, then `[]` on stack |

**Parser rule:** `m1.ab` is three tokens — atom `m1`, period `.`, atom `ab`. `readfactor` resolves `m1` as a module, consumes `.` and the field atom, and looks up the field in the module's `PUBLIC` export list.

### Part 4 — `MODULE m2` (lines 66–93)

Like `m1`, but `PUBLIC` contains a nested `HIDE`/`IN` block defining `cd` and `abc` using private `c`/`d`. Also exports `bcd == b cd concat` (field `b` is module-private string `"B"`, not the name `b` alone).

| Access | Expected |
|--------|----------|
| `m2.ab .` | `"AB"` |
| `m2.ba .` | `"BA"` |
| `m2.abba .` | `"ABBA"` |
| `m2.cd .` | `"CD"` |
| `m2.abc .` | `"ABC"` |
| `m2.bcd .` | `"BCD"` |
| `m2.a .` … `m2.d .` | `no such field in module` (single-letter names are not exported) |

### Implementation notes (goy)

- `MODULE` / `PRIVATE` / `PUBLIC` / `HIDE` parsing: `compoundDef()` in `goy/src/joy.go`
- Module export list: `Entry.ModuleFields` set at `MODULE` close
- Field syntax: `readFactor()` module loop (ported from `joy1/src/utils.c`)
- Field errors: `scannerError()` with caret (like C `error()`)

---

## Other tests (summary)

### test.joy → joytut.out
- Loads `inilib.joy`, `numlib.joy`
- `1001.1 cube-root` → ≈ `10.003…`
- `argc` → `1`; `argv` → list containing script path

### symtst.joy → symtst.out
- Loads `symlib.joy`; exercises 12 expression translators and eval of translated forms

### mtrtst.joy → mtrtst.out
- Loads `mtrlib.joy`; vectors, matrices, inner products, transpose, etc.

### plgtst.joy → plgtst.out
- Loads `plglib.joy`; tautology checking, countermodels, multiple logic notations

### laztst.joy → laztst.out
- Loads `lazlib.joy`; infinite lazy lists (`Naturals`, `Evens`, …), `take`, `nth`, etc.

### lsptst.joy → lsptst.out
- Loads `lsplib.joy`; Joy ↔ Lisp data conversion

### jp-joytst.joy → jp-joytst.out
- Loads `jp-joyjoy.joy` and related libs; tracing combinators `joy0s` / `joy0l`

### grmtst.joy → grmtst.out
- See detailed section below

---

## grmtst.joy — grammar library test (detailed)

**Source:** `joy1/test/grmtst.joy` (same in `goy/test/grmtst.joy`)  
**Expected:** `joy1/src/grmtst.out`  
**Depends on:** `grmlib.joy` → `symlib.joy` → `basic-libload` (`agglib`, `seqlib`, `numlib`)

### Operators (from `grmlib.joy`)

| Kind | Symbols | Role |
|------|---------|------|
| Binary | `_` | concatenation |
| Binary | `\|` | alternation |
| Unary | `?` | 0 or 1 |
| Unary | `*` | 0 or more |
| Unary | `+` | 1 or more |
| Unary | `$` | call defined non-terminal |

`unops`, `binops`, `bin1ops`…`bin3ops` lists feed `symlib` translators (`Min2Tre`, etc.).

### Part 1 — GENERATING (lines 13–70)

Numeric prefix (e.g. `8`) limits maximum generated string length.

| Example | Wrapper | Expected (first lines of `grmtst.out`) |
|---------|---------|----------------------------------------|
| `8 ["The" _ ["cat" \| "dog"] _ …] gen-put.` | collect + `put` | Four lines like `["The" "cat" "sat" …]` |
| `7 [ "The" _ ?[ ? "very" _ "big" ] _ "tree" ] gen-put.` | | `["The" "tree"]`, `["The" "big" "tree"]`, … |
| `5 [ "The" _ * "very" _ …] gen-put-step.` | `step` + `put` | Space-separated tokens per line |
| `13 [ $ arith ] gen-putchars-step.` | `putchars` | Arithmetic grammar strings (`x`, `(x+x)`, …) |
| `8 […] gen-accumulate.` | list accumulator | One list of token lists |

Uses `Min2Tre` to convert minimal (infix) grammar notation to tree form, then `generate`.

### Part 2 — PARSING (lines 72–171)

| Construct | Purpose |
|-----------|---------|
| `prs-test` | parse token list; print success/failure |
| `prs-count` | count parses for `?` / `+` / `*` unary forms |
| `prs-string-residues` / `prs-list-residues` | show leftover input after partial parse |
| `string2charlist` + `linrec` | string → char list for Polish grammars |
| `DEFINE sentence / noun-phrase / …` | small English fragment |

### Implementation notes (goy)

Fixes applied for grammar path:

- `cond_` — match joy1 `cond_` against goy’s list spine (elements chained via `Next`, not joy1’s `dump1` cells): use `p.Val` for the test quotation body (`exeterm(test.Val)` when `test` is `LIST_`), `p.Val.Next` for the action via `exeterm(action)` (token chain including `dip`/`swons`, not only `exeterm(action.Val)`); case loop requires `p.Op == LIST_`
- `equalNodes` / `in` — compare `USR_` atoms by name (so `_` ∈ `bin2ops` works)
- `step_` — iterate list/string/set with saved program (for `gen-put-step`, etc.)
- `stack_` — match joy1 (`listNewNode(s, s)`)
- `swapd_` — swap top two stack items without mutating list spines
- `swap_` — rebuild stack without mutating `.Next` on list nodes (fixes `M22T` `swap uncons …` path)
- `rollup_` / `rolldown_` / `rotate_` / `rollupd_` — match C `SAVESTACK`+`GNULLARY`/`GTERNARY` (old versions mutated list spines via `.Next`)
- `readFactor` / `intern_` — always emit `USR_` nodes for atoms (like joy1 `USR_NEWNODE`), not `ANON_FUNCT_` for builtins; required so `first bin2ops in` / `[[ _ ] in]` match operators in data lists
- `goy/lib/grmlib.joy` — `_` concat branch: `pop uncons first swap` + `[ [generate] cons swons ] dip generate` (swap so `dip` saves grammar rest while `[generate] cons` sees the literal); epsilon: joy1 `unswons i`
- `prepareGenerateContinuation` — only on tail `generate` when top is a string/char; supports 4-stack (`lit cont acc limit`) and 5-stack (`lit expr cont acc limit` after `_` `dip`); preserves `expr` below `limit`; empty `cont` → skip body
- `first_` — also handles `STRING_` (first char) and `SET_` (lowest bit), matching joy1
- `dip_` — use `SAVESTACK` / `SAVED1` / `SAVED2` like joy1 (was saving only `X` on `dump`)
- `definition()` — register `ec.Globals[name]` when assigning `Body` (HIDE words like `show-put` kept `Body == nil` at runtime; `generate` could not run `[[show-put]]`)
- `exetermQuot` — `i_` inlines user `Body` at tail position; `prepareGenerateContinuation` reshapes stack after `["The" generate]` (`lit` + `cont` + `acc` + `limit` → prepend literal to `acc`, push `[epsilon]` as `expr`)
- `exeterm` / `exetermQuot` — `USR_` without `Body`/`Proc` pushed as data (grammar symbols `_`, `|`, `epsilon`, …), matching joy1 operator lists / `in` tests

**Status:** Partial. `generate` body runs after fixing tail-call guard (was skipping body when `prepareGenerateContinuation` returned false on normal entry). Simple `8 [] [[show-put]] [_ ["The"] ["cat"]] generate` prints via `show-put` (token order still `["The" ["cat"]]` not flat `["The" "cat"]`). Full first `gen-put` emits one line with parse subtree still in acc, not four enumerated strings; `|` alternation and unary `?`/`*`/`+` cases not matching golden. `run-test.sh test/grmtst.joy` completes (~10s); diff starts at first `gen-put` output (plus banner/comment formatting).

---

## Running tests

### joy1 (C reference)

```bash
cd joy1 && make
./bin/joy < test/modtst.joy 2>&1 | diff - src/modtst.out
```

### goy (Go port)

Build:

```bash
cd goy/src && make    # → goy/bin/goy
```

Bounded runner (256 MB `ulimit`, 10 s kill — use on laptop to avoid runaway memory/CPU):

```bash
cd goy
./run-test.sh test/modtst.joy 2>&1 | diff - ../joy1/src/modtst.out
```

Environment overrides:

```bash
LIMIT_MB=128 GOY=/path/to/goy ./run-test.sh test/test.joy
```

### Comparing output

Exact byte match with `joy1/src/*.out` is the goal, but goy diffs are expected for:

- Missing `JOY` banner / copyright line
- `agglib` load line (joy1 `usrlib` loads more than goy `usrlib`)
- Echo whitespace (tabs vs spaces in echoed source)

Compare **semantics**: numeric results, error messages, module field strings.

---

## goy status (manual, 2026-06)

| Test | Status | Notes |
|------|--------|-------|
| `test.joy` | **Pass** | `cube-root`, `argc`, `argv` |
| `modtst.joy` | **Pass** | DEFINE/HIDE/MODULE; field access; scope errors |
| `symtst.joy` | Not run | Needs `filter`, comparators, full `symlib` |
| `mtrtst.joy` | Not run | Needs `mtrlib` |
| `plgtst.joy` | Not run | Needs `plglib` |
| `laztst.joy` | Not run | Needs `lazlib`, `step`, `split` |
| `lsptst.joy` | Not run | Needs `lsplib` |
| `jp-joytst.joy` | Not run | Needs `jp-joyjoy`, `libload` |
| `grmtst.joy` | **Partial** | `generate` runs; simple `_ ["The"] ["cat"]` uses `show-put`; full `gen-put` one subtree line not four strings; `|`/`?`/`*`/`+` still diverge |

Known goy gaps for later tests: `filter_`, `split_`, `condlinrec_`, `condnestrec_`, `construct_`, some file/time primitives.

---

## Notes

- Tests are **manual** — no CI harness yet; `goy/run-test.sh` adds timeout/memory bounds only.
- Many tests use `setecho` (echo source) and/or `setundeferror` (treat undefined words as errors).
- Library load messages appear in expected `.out` files for joy1; goy may differ slightly in `usrlib` composition.