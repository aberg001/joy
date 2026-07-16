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

1. **combinators3.joy** (17 operators) - app1-4, unary2-4, nullary, binary, ternary, cleave, construct, infra, dip variants
2. **fileio.joy** (21 operators) - fopen, fclose, fgetch, fgets, fput, fputch, fputchars, fread, fwrite, etc.
3. **loading.joy** (8 operators) - include, echo, setecho, undeferror, setundeferror, undefs, help, helpdetail
4. **math2.joy** (22 operators) - sin, cos, tan, exp, log, pow, floor, ceil, rand, srand, etc.
5. **misc.joy** (11 operators) - autoput, maxint, stdin, stdout, stderr, manual, format, etc.
6. **recursion.joy** (8 operators) - linrec, binrec, genrec, primrec, tailrec, treerec, treegenrec, treestep
7. **system.joy** (13 operators) - argc, argv, getenv, system, quit, abort, gc, time, clock, localtime, etc.

### Existing Test Files (to be updated)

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

## Phase 4: Verification & Documentation

- Run all tests against joy1
- Generate .out files for all new tests
- Update plain-manual-errata.md for any discrepancies
- Create final coverage summary

---

## Complete Operator Coverage Table

| Operator | Test File | Status |
|----------|-----------|--------|
