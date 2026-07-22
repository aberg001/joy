# Joy Test Coverage Plan

## Overview

This document tracks **canonical** test coverage for the joy1 operator set
(`optable` in `joy1/src/interp.c`, ~205 named operators after filtering
internal/`__*` and type-description entries).

**How to re-audit:**

```bash
# Suite green against joy1?
./bin/run-canonical.sh

# Remaining stub markers
rg -n "to be implemented" test/canonical/
```

Golden outputs live beside the tests as `test/canonical/*.out`. The runner
strips auto-include banners (`usrlib` / `inilib` / `agglib`) before diffing.

---

## Current status (audited against the tests, 2026-07-22)

| Metric | Value |
|--------|-------|
| Canonical files | **25** (all with `.out`) |
| joy1 suite result | **25 / 25 PASS** |
| Optable operators classified | **~205** |
| **COVERED** (exercised by executable Joy in the suite) | **~169** (~82%) |
| **STUB** (section exists, no real exercise) | **~30** |
| **PARTIAL** (used incidentally, dedicated section still stub) | **2** (`feof`, `system`) |
| **MISSING** (not in any test body) | **4** (`enconcat`, `gc`, `quit`, `_help`) |
| `(* to be implemented *)` markers | **47** lines (includes 8 explicit *duplicate* markers in `combinators3.joy`) |

Status legend used below:

| Tag | Meaning |
|-----|---------|
| ✅ | Real executable coverage (stack/output assertions) |
| 🟡 | Partial — exercised somewhere, or weak/smoke-only check |
| 📝 | Stub section only (header + comments / `to be implemented`) |
| 🔁 | Duplicate placeholder (covered in another file) |
| ❌ | No presence in the suite at all |

---

## Per-file status

| File | Sections | Status | Notes |
|------|----------|--------|-------|
| `aggs.joy` | 6 | ✅ | cons/swons, first/rest, uncons/unswons, at/of/size, drop/take |
| `arith.joy` | (flat) | ✅ | `+ - * / rem div neg pred succ sign abs max min ord chr trunc` |
| `combinators.joy` | 12 | ✅ | i, dip, app1, unary + comparison / error cases |
| `combinators2.joy` | 11 | ✅ | binary, ternary, app11/12, app2–4 / unary2–4, cleave |
| `combinators3.joy` | 17 | 🟡 | **6 real** (app2–4, unary2–4); **3 stubs** (construct, infra, nullary); **8 dups** |
| `control.joy` | 7 | ✅ | branch, ifte, while, x, cond, **condlinrec, condnestrec** |
| `dispatch.joy` | 5 | ✅ | opcase, case (+ defaults / comparison) |
| `fileio.joy` | 21 | 📝 | Entirely stubs. Overlaps with `io.joy` for put*/fopen/fclose/feof |
| `higher.joy` | 21 | ✅ | times/step/fold/map/filter/split/some/all + aggregate ops |
| `ifx.joy` | 8 | ✅ | ifinteger…iffile |
| `introspect.joy` | 4 | ✅ | body, name, intern |
| `io.joy` | 2 | ✅ | putch/putln/put/putchars; fopen/fclose (+ feof smoke) |
| `loading.joy` | 8 | ✅ | echo/setecho, undeferror, undefs, help*, include (smoke) |
| `logicals.joy` | 6 | ✅ | not/and/or/xor/true/false |
| `math1.joy` | 6 | ✅ | abs/neg/max/min/sign/pred/succ |
| `math2.joy` | 22 | ✅ | sqrt…srand (trig, exp/log, frexp/ldexp/modf, rand) |
| `misc.joy` | 14 | ✅ | autoput, maxint, std*, unstack, size, of, format, **formatf** (has real cases; leftover stub comment is stale), manual/help smoke |
| `preds.joy` | 3 | ✅ | comparisons |
| `recursion.joy` | 8 | ✅ | **All 8 covered**: linrec, binrec, genrec, primrec, tailrec, treestep, treerec, treegenrec |
| `sets.joy` | 9 | ✅ | set ops + setsize/has/in |
| `stack.joy` | 16 | ✅ | id/dup/swap/roll*/pop*/choice/conts/stack… |
| `strings.joy` | 7 | 🟡 | ord/chr/size/cons/equality/strtol ✅; **strtod, format** 📝 (format is covered in `misc.joy`) |
| `system.joy` | 12 | 🟡 | argc/argv/clock/getenv/gmtime/localtime/mktime/strftime/time ✅; **abort** 📝; **system** 🟡 (used inside time test, section still stub); **gc** commented out |
| `typepreds.joy` | 5 | ✅ | integer/char/logical/set/string/list/leaf/user/float/file/null/small |
| `while.joy` | 1 | ✅ | while (also covered in `control.joy`) |

---

## Gaps worth tracking

### A. Recursive combinators — highest value remaining gap

All of `recursion.joy` plus two control entries. These are core Joy, pure,
deterministic, and already documented with example shapes in comments:

| Operator | File | Comment already suggests |
|----------|------|--------------------------|
| `linrec` | recursion.joy | ✅ covered (fact, sum, list length/sum) |
| `binrec` | recursion.joy | ✅ covered (fib, qsort) |
| `primrec` | recursion.joy | ✅ covered (int/list/string/set + below-stack) |
| `tailrec` | recursion.joy | ✅ covered (countdown, acc sum/fact, list length) |
| `genrec` | recursion.joy | ✅ covered (fact/sum/list via i-combine) |
| `treerec` | recursion.joy | ✅ covered (treemap-style) |
| `treegenrec` | recursion.joy | ✅ covered (map, reverse+map) |
| `treestep` | recursion.joy | ✅ covered (sum/product/collect leaves) |
| `condlinrec` | control.joy | ✅ covered (fact, multi-branch) |
| `condnestrec` | control.joy | ✅ covered (fact, mcc91, even/abs) |

### B. Advanced combinators still stubbed in `combinators3.joy`

| Operator | Notes |
|----------|-------|
| `construct` | Apply several programs to the same base value |
| `infra` | Run a quotation with a list as the stack |
| `nullary` | Run quotation for its result without consuming stack args |

(The other `combinators3.joy` “to be implemented - duplicate” markers are
noise — those ops are already covered in `combinators.joy` /
`combinators2.joy` and should be deleted when convenient.)

### C. File I/O (`fileio.joy`) — large but lower priority for pure semantics

21 sections, all stubs. Partial coverage already lives in `io.joy`:

- ✅ `put`, `putch`, `putchars`, `fopen`, `fclose`
- 🟡 `feof` (smoke via `/dev/null` open)

Still untested:

`ferror`, `fflush`, `fgetch`, `fgets`, `fread`, `fwrite`, `fremove`,
`frename`, `fput`, `fputch`, `fputchars`, `fputstring`, `fseek`, `ftell`,
`get`

These need a temp-file fixture strategy (create under `/tmp`, cleanup, avoid
host-dependent paths in `.out`).

### D. Small remaining holes

| Operator | Status | Notes |
|----------|--------|-------|
| `strtod` | 📝 | Float parse; natural next line after `strtol` in `strings.joy` |
| `format` (in strings.joy) | 🔁 | Already tested properly in `misc.joy` — delete stub section |
| `formatf` | ✅ | Real cases in `misc.joy`; remove stale `(* to be implemented *)` |
| `system` | 🟡 | Used as `"sleep 1" system` in the `time` test; dedicated section empty |
| `abort` | 📝 | Terminates — needs EXPECTED-ERROR / subprocess convention |
| `gc` | ❌ | Only a comment; intentionally skipped (non-deterministic / no-op-ish) |
| `enconcat` | ❌ | Not present anywhere |
| `quit` | ❌ | Terminates process; same class as abort |
| `_help` | ❌ | Internal helper name in optable; skip |

---

## Recommended next attack: recursive combinators

**Target:** fill `test/canonical/recursion.joy` (and then
`condlinrec` / `condnestrec` in `control.joy`).

**Why this over file I/O or strtod:**

1. **Semantic heart of Joy.** Recursion combinators are what the language is
   known for; they exercise dump stacks, quotation nesting, and combinator
   calling conventions that arithmetic/string tests never touch.
2. **Best goy-compat signal.** Ports often get stack ops right and recursion
   wrong. Turning these into golden tests will surface goy bugs early.
3. **Deterministic golden output.** No clocks, env, paths, or GC noise.
4. **Examples already written** in section comments — implementation is mostly
   “uncomment + pin `.out` via joy1”.
5. **`fileio.joy` is plumbing**; useful later, but it needs temp-file harness
   design first and won’t stress the evaluator core.
6. **`strtod` / cleanup of combinators3 dups** are good *small* follow-ups,
   not the main thrust.

### Suggested fill order (easiest → hardest)

1. ~~**`primrec`**~~ — **done** (int/list/string/set + below-stack).
2. ~~**`tailrec`**~~ — **done** (countdown, acc sum/fact, list length).
3. ~~**`linrec`**~~ — **done** (fact, sum, list length/sum).
4. ~~**`binrec`**~~ — **done** (fib, qsort).
5. ~~**`genrec`**~~ — **done** (fact/sum/list via i-combine).
6. ~~**`treestep` / `treerec` / `treegenrec`**~~ — **done** (leaf walk, treemap, reverse+map).
7. ~~**`condlinrec` / `condnestrec`**~~ — **done** in `control.joy`.

### Workflow for each operator

```bash
# 1. Write a small, labeled case in recursion.joy (use dumpstack / putln).
# 2. Capture joy1 golden output:
./bin/joy test/canonical/recursion.joy 2>&1 \
  | awk '!/^usrlib  is loaded$/ && !/^inilib  is loaded$/ && !/^agglib  is loaded$/' \
  > test/canonical/recursion.out

# 3. Confirm suite still green:
./bin/run-canonical.sh

# 4. (Later) run the same file under goy and diff.
```

Keep cases tiny and labeled with `"=== name" putln.` so failures localize.

### After recursion

| Priority | Work |
|----------|------|
| 2 | `construct`, `nullary`, `infra` in `combinators3.joy` |
| 3 | `strtod` + delete duplicate stub sections (format in strings, dups in combinators3, stale formatf marker) |
| 4 | Temp-file fixture + fill `fileio.joy` for fput/fgets/fseek/… |
| 5 | Convention for terminating ops (`abort` / `quit`) if goy-compat needs them |

---

## Complete operator coverage table

Statuses below are **as exercised by `test/canonical/`**, not as claimed by older
notes. Primary file is the best place to look; incidental use may also exist.

| Operator | Primary file | Status |
|----------|--------------|--------|
| abort | system.joy | 📝 |
| abs | math1.joy | ✅ |
| acos | math2.joy | ✅ |
| all | higher.joy | ✅ |
| and | logicals.joy | ✅ |
| app1 | combinators.joy | ✅ |
| app11 | combinators2.joy | ✅ |
| app12 | combinators2.joy | ✅ |
| app2 | combinators2.joy / combinators3.joy | ✅ |
| app3 | combinators2.joy / combinators3.joy | ✅ |
| app4 | combinators2.joy / combinators3.joy | ✅ |
| argc | system.joy | ✅ |
| argv | system.joy | ✅ |
| asin | math2.joy | ✅ |
| at | aggs.joy / higher.joy | ✅ |
| atan | math2.joy | ✅ |
| atan2 | math2.joy | ✅ |
| autoput | misc.joy | ✅ |
| binary | combinators2.joy | ✅ |
| binrec | recursion.joy | ✅ |
| body | introspect.joy | ✅ |
| branch | control.joy | ✅ |
| case | dispatch.joy | ✅ |
| ceil | math2.joy | ✅ |
| char | typepreds.joy | ✅ |
| choice | stack.joy | ✅ |
| chr | arith.joy / strings.joy | ✅ |
| cleave | combinators2.joy | ✅ |
| clock | system.joy | ✅ |
| compare | higher.joy | ✅ |
| concat | higher.joy | ✅ |
| cond | control.joy | ✅ |
| condlinrec | control.joy | ✅ |
| condnestrec | control.joy | ✅ |
| cons | aggs.joy / higher.joy | ✅ |
| construct | combinators3.joy | 📝 |
| conts | stack.joy | ✅ |
| cos | math2.joy | ✅ |
| cosh | math2.joy | ✅ |
| dip | combinators.joy | ✅ |
| div | arith.joy | ✅ |
| drop | aggs.joy / higher.joy | ✅ |
| dup | stack.joy | ✅ |
| dupd | stack.joy | ✅ |
| echo | loading.joy | ✅ |
| enconcat | — | ❌ |
| equal | higher.joy | ✅ |
| exp | math2.joy | ✅ |
| false | logicals.joy | ✅ |
| fclose | io.joy | ✅ |
| feof | io.joy (smoke) / fileio.joy stub | 🟡 |
| ferror | fileio.joy | 📝 |
| fflush | fileio.joy | 📝 |
| fgetch | fileio.joy | 📝 |
| fgets | fileio.joy | 📝 |
| file | typepreds.joy | ✅ |
| filter | higher.joy | ✅ |
| first | aggs.joy / higher.joy | ✅ |
| float | typepreds.joy | ✅ |
| floor | math2.joy | ✅ |
| fold | higher.joy | ✅ |
| fopen | io.joy | ✅ |
| format | misc.joy | ✅ |
| formatf | misc.joy | ✅ |
| fput | fileio.joy | 📝 |
| fputch | fileio.joy | 📝 |
| fputchars | fileio.joy | 📝 |
| fputstring | fileio.joy | 📝 |
| fread | fileio.joy | 📝 |
| fremove | fileio.joy | 📝 |
| frename | fileio.joy | 📝 |
| frexp | math2.joy | ✅ |
| fseek | fileio.joy | 📝 |
| ftell | fileio.joy | 📝 |
| fwrite | fileio.joy | 📝 |
| gc | system.joy (commented) | ❌ |
| genrec | recursion.joy | ✅ |
| get | fileio.joy | 📝 |
| getenv | system.joy | ✅ |
| gmtime | system.joy | ✅ |
| has | sets.joy / typepreds.joy | ✅ |
| help | loading.joy | ✅ |
| helpdetail | loading.joy / misc.joy | ✅ |
| i | combinators.joy | ✅ |
| id | stack.joy | ✅ |
| ifchar | ifx.joy | ✅ |
| iffile | ifx.joy | ✅ |
| iffloat | ifx.joy | ✅ |
| ifinteger | ifx.joy | ✅ |
| iflist | ifx.joy | ✅ |
| iflogical | ifx.joy | ✅ |
| ifset | ifx.joy | ✅ |
| ifstring | ifx.joy | ✅ |
| ifte | control.joy | ✅ |
| in | sets.joy | ✅ |
| include | loading.joy | 🟡 smoke |
| infra | combinators3.joy | 📝 |
| integer | typepreds.joy | ✅ |
| intern | introspect.joy | ✅ |
| ldexp | math2.joy | ✅ |
| leaf | typepreds.joy | ✅ |
| linrec | recursion.joy | ✅ |
| list | typepreds.joy | ✅ |
| localtime | system.joy | ✅ |
| log | math2.joy | ✅ |
| log10 | math2.joy | ✅ |
| logical | typepreds.joy | ✅ |
| manual | misc.joy | 🟡 smoke (intern name only) |
| map | higher.joy | ✅ |
| max | math1.joy | ✅ |
| maxint | misc.joy | ✅ |
| min | math1.joy | ✅ |
| mktime | system.joy | ✅ |
| modf | math2.joy | ✅ |
| name | introspect.joy | ✅ |
| neg | math1.joy / arith.joy | ✅ |
| not | logicals.joy | ✅ |
| null | typepreds.joy | ✅ |
| nullary | combinators3.joy | 📝 |
| of | aggs.joy / misc.joy | ✅ |
| opcase | dispatch.joy | ✅ |
| or | logicals.joy | ✅ |
| ord | arith.joy / strings.joy | ✅ |
| pop | stack.joy | ✅ |
| popd | stack.joy | ✅ |
| pow | math2.joy | ✅ |
| pred | math1.joy / arith.joy | ✅ |
| primrec | recursion.joy | ✅ |
| put | io.joy | ✅ |
| putch | io.joy | ✅ |
| putchars | io.joy | ✅ |
| quit | — | ❌ |
| rand | math2.joy | ✅ |
| rem | arith.joy | ✅ |
| rest | aggs.joy / higher.joy | ✅ |
| rolldown | stack.joy | ✅ |
| rolldownd | stack.joy | ✅ |
| rollup | stack.joy | ✅ |
| rollupd | stack.joy | ✅ |
| rotate | stack.joy | ✅ |
| rotated | stack.joy | ✅ |
| set | typepreds.joy / sets.joy | ✅ |
| setautoput | misc.joy (used everywhere) | ✅ |
| setecho | loading.joy | ✅ |
| setsize | sets.joy | ✅ |
| setundeferror | loading.joy | ✅ |
| sign | math1.joy / arith.joy | ✅ |
| sin | math2.joy | ✅ |
| sinh | math2.joy | ✅ |
| size | aggs.joy / misc.joy / strings.joy | ✅ |
| small | typepreds.joy | ✅ |
| some | higher.joy | ✅ |
| split | higher.joy | ✅ |
| sqrt | math2.joy | ✅ |
| srand | math2.joy | ✅ |
| stack | stack.joy | ✅ |
| stderr | misc.joy | ✅ |
| stdin | misc.joy | ✅ |
| stdout | misc.joy | ✅ |
| step | higher.joy | ✅ |
| strftime | system.joy | ✅ |
| string | typepreds.joy | ✅ |
| strtod | strings.joy | 📝 |
| strtol | strings.joy | ✅ |
| succ | math1.joy / arith.joy | ✅ |
| swap | stack.joy | ✅ |
| swapd | stack.joy | ✅ |
| swons | aggs.joy / higher.joy | ✅ |
| system | system.joy | 🟡 (used by time test) |
| tailrec | recursion.joy | ✅ |
| take | aggs.joy / higher.joy | ✅ |
| tan | math2.joy | ✅ |
| tanh | math2.joy | ✅ |
| ternary | combinators2.joy | ✅ |
| time | system.joy | ✅ |
| times | higher.joy | ✅ |
| treegenrec | recursion.joy | ✅ |
| treerec | recursion.joy | ✅ |
| treestep | recursion.joy | ✅ |
| true | logicals.joy | ✅ |
| trunc | arith.joy | ✅ |
| unary | combinators.joy | ✅ |
| unary2 | combinators2.joy / combinators3.joy | ✅ |
| unary3 | combinators2.joy / combinators3.joy | ✅ |
| unary4 | combinators2.joy / combinators3.joy | ✅ |
| uncons | aggs.joy / higher.joy | ✅ |
| undeferror | loading.joy | ✅ |
| undefs | loading.joy | ✅ |
| unstack | misc.joy | ✅ |
| unswons | aggs.joy / higher.joy | ✅ |
| user | typepreds.joy | ✅ |
| while | control.joy / while.joy | ✅ |
| x | control.joy | ✅ |
| xor | logicals.joy | ✅ |
| `+` `-` `*` `/` | arith.joy | ✅ |
| `=` `!=` `<` `<=` `>` `>=` | preds.joy | ✅ |
| `_help` | — | ❌ (internal; skip) |

---

## Housekeeping (optional, low effort)

1. Remove the 8 `(* to be implemented - duplicate, remove later *)` blocks in
   `combinators3.joy` (or the whole duplicate sections).
2. Remove the stub `format` section from `strings.joy` (covered in `misc.joy`).
3. Drop the stale `(* to be implemented *)` above the live `formatf` cases in
   `misc.joy`.
4. Either promote the incidental `"sleep 1" system` use into a real
   `=== system` case, or accept 🟡 and document it.

---

## Historical note

Earlier versions of this document claimed “~20 stubs + ~38 unplaced operators”
and marked many fully-tested ops (stack, typepreds, math2, format, mktime, …)
as TODO. That reflected an incomplete pass over stub *files*, not the suite as
it exists now. This revision is based on grepping section bodies, cross-file
operator use, and a green `./bin/run-canonical.sh` run against joy1.
