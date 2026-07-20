# Joy Test Coverage Plan

## Overview

This document tracks test coverage for all 194 operators documented in `joy1/src/interp.c`.

**Status:**
- ✅ Covered by existing tests: ~100 operators
- 📝 Stub files created: 7 new files (combinators3, fileio, loading, math2, misc, recursion, system)
- ❌ Not yet tested: ~94 operators (marked "to be implemented" in stub files)

---

## Phase 1: Create Test File Stubs ✅ COMPLETE

Created stub test files for all operators. Each test section has:

```joy
"=== <operator>" putln.
(* to be implemented *)
```

This allows grepping for "to be implemented" to find gaps:
```bash
grep -r "to be implemented" test/canonical/*.joy | wc -l
```

### New Test Files Created

1. **combinators3.joy** (17 operators) - app1-4, unary2-4, nullary, binary, ternary, cleave, construct, infra
2. **fileio.joy** (21 operators) - fopen, fclose, fgetch, fgets, fput*, fread, fwrite, etc.
3. **loading.joy** (8 operators) - include, echo, setecho, undeferror, setundeferror, help
4. **math2.joy** (22 operators) - sin, cos, tan, exp, log, pow, floor, ceil, rand, srand
5. **misc.joy** (11 operators) - autoput, maxint, stdin, stdout, stderr, manual
6. **recursion.joy** (8 operators) - linrec, binrec, genrec, primrec, tailrec, treerec
7. **system.joy** (13 operators) - argc, argv, getenv, system, quit, abort, gc, time functions

### Existing Test Files

- aggs.joy, arith.joy, math1.joy, preds.joy, io.joy, sets.joy, strings.joy
- higher.joy, stack.joy, typepreds.joy, introspect.joy, control.joy, dispatch.joy, while.joy, ifx.joy
- combinators.joy, combinators2.joy

---

## Phase 2: Implement Tests in New Files

Systematically implement each "to be implemented" test in:
1. recursion.joy (8 operators)
2. loading.joy (8 operators) 
3. misc.joy (11 operators)
4. system.joy (13 operators)
5. math2.joy (22 operators)
6. fileio.joy (21 operators)
7. combinators3.joy (17 operators)

---

## Phase 3: Update Existing Test Files

Add missing operators to existing test files and implement their tests.

---

## Phase 4: Module Semantics

- Implement test of LIBRA .. HIDE .. IN .. END.

---

## Phase 5: Verification & Documentation

- Run all tests against joy1
- Generate .out files for all new tests
- Update plain-manual-errata.md for any discrepancies
- Create final coverage summary

---

## Complete Operator Coverage Table

| Operator | Test File | Status |
|----------|-----------|--------|
| abort | system.joy | 📝 STUB |
| abs | math1.joy | ✅ COVERED |
| acos | math2.joy | 📝 STUB |
| all | higher.joy | ❌ TODO |
| and | logicals.joy | ✅ COVERED |
| app1 | combinators.joy | ✅ COVERED |
| app11 | combinators2.joy | ✅ COVERED |
| app12 | combinators2.joy | ✅ COVERED |
| app2 | combinators3.joy | 📝 STUB |
| app3 | combinators3.joy | 📝 STUB |
| app4 | combinators3.joy | 📝 STUB |
| argc | system.joy | 📝 STUB |
| argv | system.joy | 📝 STUB |
| asin | math2.joy | 📝 STUB |
| at | higher.joy | ❌ TODO |
| atan | math2.joy | 📝 STUB |
| atan2 | math2.joy | 📝 STUB |
| autoput | misc.joy | 📝 STUB |
| binary | combinators2.joy | ✅ COVERED |
| binrec | recursion.joy | 📝 STUB |
| body | introspect.joy | ✅ COVERED |
| branch | control.joy | ✅ COVERED |
| case | dispatch.joy | ✅ COVERED |
| ceil | math2.joy | 📝 STUB |
| char | typepreds.joy | ❌ TODO |
| choice | stack.joy | ❌ TODO |
| chr | arith.joy | ❌ TODO |
| cleave | combinators2.joy | ✅ COVERED |
| clock | system.joy | 📝 STUB |
| compare | higher.joy | ❌ TODO |
| concat | higher.joy | ❌ TODO |
| cond | control.joy | ❌ TODO |
| condlinrec | control.joy | ❌ TODO |
| condnestrec | control.joy | ❌ TODO |
| cons | higher.joy | ❌ TODO |
| construct | combinators3.joy | 📝 STUB |
| conts | stack.joy | ❌ TODO |
| cos | math2.joy | 📝 STUB |
| cosh | math2.joy | 📝 STUB |
| dip | combinators.joy | ✅ COVERED |
| div | arith.joy | ❌ TODO |
| drop | stack.joy | ❌ TODO |
| dup | stack.joy | ✅ COVERED |
| dupd | stack.joy | ❌ TODO |
| echo | loading.joy | 📝 STUB |
| enconcat | higher.joy | ❌ TODO |
| equal | higher.joy | ❌ TODO |
| exp | math2.joy | 📝 STUB |
| false | logicals.joy | ❌ TODO |
| fclose | fileio.joy | 📝 STUB |
| feof | fileio.joy | 📝 STUB |
| ferror | fileio.joy | 📝 STUB |
| fflush | fileio.joy | 📝 STUB |
| fgetch | fileio.joy | 📝 STUB |
| fgets | fileio.joy | 📝 STUB |
| file | typepreds.joy | ❌ TODO |
| filter | higher.joy | ✅ COVERED |
| first | higher.joy | ❌ TODO |
| float | typepreds.joy | ❌ TODO |
| floor | math2.joy | 📝 STUB |
| fold | higher.joy | ✅ COVERED |
| fopen | fileio.joy | 📝 STUB |
| format | strings.joy | ❌ TODO |
| formatf | misc.joy | 📝 STUB |
| fput | fileio.joy | 📝 STUB |
| fputch | fileio.joy | 📝 STUB |
| fputchars | fileio.joy | 📝 STUB |
| fputstring | fileio.joy | 📝 STUB |
| fread | fileio.joy | 📝 STUB |
| fremove | fileio.joy | 📝 STUB |
| frename | fileio.joy | 📝 STUB |
| frexp | math2.joy | 📝 STUB |
| fseek | fileio.joy | 📝 STUB |
| ftell | fileio.joy | 📝 STUB |
| fwrite | fileio.joy | 📝 STUB |
| gc | system.joy | 📝 STUB |
| genrec | recursion.joy | 📝 STUB |
| get | fileio.joy | 📝 STUB |
| getenv | system.joy | 📝 STUB |
| gmtime | system.joy | 📝 STUB |
| has | sets.joy | ❌ TODO |
| help | loading.joy | 📝 STUB |
| helpdetail | loading.joy | 📝 STUB |
| i | combinators.joy | ✅ COVERED |
| id | stack.joy | ✅ COVERED |
| ifchar | ifx.joy | ✅ COVERED |
| iffile | ifx.joy | ✅ COVERED |
| iffloat | ifx.joy | ✅ COVERED |
| ifinteger | ifx.joy | ✅ COVERED |
| iflist | ifx.joy | ✅ COVERED |
| iflogical | ifx.joy | ✅ COVERED |
| ifset | ifx.joy | ✅ COVERED |
| ifstring | ifx.joy | ✅ COVERED |
| ifte | control.joy | ✅ COVERED |
| in | sets.joy | ❌ TODO |
| include | loading.joy | 📝 STUB |
| infra | combinators3.joy | 📝 STUB |
| integer | typepreds.joy | ❌ TODO |
| intern | introspect.joy | ✅ COVERED |
| ldexp | math2.joy | 📝 STUB |
| leaf | typepreds.joy | ❌ TODO |
| linrec | recursion.joy | 📝 STUB |
| list | typepreds.joy | ❌ TODO |
| localtime | system.joy | 📝 STUB |
| log | math2.joy | 📝 STUB |
| log10 | math2.joy | 📝 STUB |
| logical | typepreds.joy | ❌ TODO |
| manual | misc.joy | 📝 STUB |
| map | higher.joy | ✅ COVERED |
| max | math1.joy | ✅ COVERED |
| maxint | misc.joy | 📝 STUB |
| min | math1.joy | ✅ COVERED |
| mktime | system.joy | 📝 STUB |
| modf | math2.joy | 📝 STUB |
| name | introspect.joy | ❌ TODO |
| neg | math1.joy | ✅ COVERED |
| not | logicals.joy | ✅ COVERED |
| null | typepreds.joy | ❌ TODO |
| nullary | combinators3.joy | 📝 STUB |
| of | misc.joy | 📝 STUB |
| opcase | dispatch.joy | ✅ COVERED |
| or | logicals.joy | ✅ COVERED |
| ord | arith.joy | ❌ TODO |
| pop | stack.joy | ❌ TODO |
| popd | stack.joy | ❌ TODO |
| pow | math2.joy | 📝 STUB |
| pred | arith.joy | ❌ TODO |
| primrec | recursion.joy | 📝 STUB |
| put | fileio.joy | 📝 STUB |
| putch | fileio.joy | 📝 STUB |
| putchars | fileio.joy | 📝 STUB |
| quit | system.joy | 📝 STUB |
| rand | math2.joy | 📝 STUB |
| rem | arith.joy | ❌ TODO |
| rest | higher.joy | ❌ TODO |
| rolldown | stack.joy | ❌ TODO |
| rolldownd | stack.joy | ❌ TODO |
| rollup | stack.joy | ❌ TODO |
| rollupd | stack.joy | ❌ TODO |
| rotate | stack.joy | ❌ TODO |
| rotated | stack.joy | ❌ TODO |
| set | typepreds.joy | ❌ TODO |
| setautoput | misc.joy | 📝 STUB |
| setecho | loading.joy | 📝 STUB |
| setsize | sets.joy | ❌ TODO |
| setundeferror | loading.joy | 📝 STUB |
| sign | math1.joy | ✅ COVERED |
| sin | math2.joy | 📝 STUB |
| sinh | math2.joy | 📝 STUB |
| size | misc.joy | 📝 STUB |
| small | typepreds.joy | ❌ TODO |
| some | higher.joy | ❌ TODO |
| split | higher.joy | ✅ COVERED |
| sqrt | math2.joy | 📝 STUB |
| srand | math2.joy | 📝 STUB |
| stack | stack.joy | ❌ TODO |
| stderr | misc.joy | 📝 STUB |
| stdin | misc.joy | 📝 STUB |
| stdout | misc.joy | 📝 STUB |
| step | higher.joy | ✅ COVERED |
| strftime | system.joy | 📝 STUB |
| string | typepreds.joy | ❌ TODO |
| strtod | strings.joy | ❌ TODO |
| strtol | strings.joy | ✅ COVERED |
| succ | arith.joy | ❌ TODO |
| swap | stack.joy | ✅ COVERED |
| swapd | stack.joy | ❌ TODO |
| swons | higher.joy | ❌ TODO |
| system | system.joy | 📝 STUB |
| tailrec | recursion.joy | 📝 STUB |
| take | higher.joy | ❌ TODO |
| tan | math2.joy | 📝 STUB |
| tanh | math2.joy | 📝 STUB |
| ternary | combinators2.joy | ✅ COVERED |
| time | system.joy | 📝 STUB |
| times | higher.joy | ✅ COVERED |
| treegenrec | recursion.joy | 📝 STUB |
| treerec | recursion.joy | 📝 STUB |
| treestep | recursion.joy | 📝 STUB |
| true | logicals.joy | ❌ TODO |
| trunc | arith.joy | ❌ TODO |
| unary | combinators.joy | ✅ COVERED |
| unary2 | combinators3.joy | 📝 STUB |
| unary3 | combinators3.joy | 📝 STUB |
| unary4 | combinators3.joy | 📝 STUB |
| uncons | aggs.joy | ✅ COVERED |
| undeferror | loading.joy | 📝 STUB |
| undefs | loading.joy | 📝 STUB |
| unstack | misc.joy | 📝 STUB |
| unswons | aggs.joy | ✅ COVERED |
| user | typepreds.joy | ❌ TODO |
| while | control.joy | ❌ TODO |
| x | control.joy | ❌ TODO |
| xor | logicals.joy | ✅ COVERED |
