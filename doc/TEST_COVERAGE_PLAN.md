# Joy Test Coverage Plan

## Current Status

**Total operators in plain-manual.html:** 193  
**Currently covered by canonical tests:** 100 (52%)  
**Not yet covered:** 93 (48%)

## Coverage Gaps by Category

### 1. Combinators (app*, unary*) - 10 operators
**Priority: HIGH** - Core language features

- app1, app11, app12, app2, app3, app4
- unary2, unary3, unary4  
- nullary

**Status:** Partially tested in combinators2.joy but need verification  
**Action:** Review existing tests, add missing coverage

---

### 2. Recursive Combinators - 10 operators
**Priority: HIGH** - Essential for functional programming

- linrec (linear recursion)
- binrec (binary recursion)
- genrec (general recursion)
- condlinrec (conditional linear recursion)
- primrec (primitive recursion)
- reegenrec, reerec, reestep (regular expression recursion)
- ailrec, ake (tail recursion variants)

**Action:** Create `test/canonical/recursion.joy` with examples of each

---

### 3. File I/O - 14 operators
**Priority: MEDIUM** - Important for practical use

- Basic: fgetch, fgets, fput, fputch, fputchars, fputstring, fread, fwrite
- File ops: fseek, ftell, fremove, frename
- Error/flush: ferror, fflush

**Action:** Create `test/canonical/fileio.joy` (may need temporary files)

---

### 4. Math Functions - 19 operators
**Priority: MEDIUM** - Scientific computing

- Trig: sin, cos, tan (asin, acos, atan, atan2), sinh, cosh
- Exp/Log: exp, log, log10, pow
- Rounding: floor, ceil
- Other: frexp, ldexp, modf
- Random: rand, srand

**Action:** Create `test/canonical/math2.joy` for advanced math

---

### 5. System/Environment - 8 operators
**Priority: MEDIUM** - System integration

- Args: argc, argv
- Env: getenv
- System: system, quit, abort
- Misc: gc, stderr

**Action:** Create `test/canonical/system.joy`

---

### 6. Library/Loading - 8 operators
**Priority: HIGH** - Needed for modular programs

- include (library loading)
- echo, setecho (input echoing)
- undeferror, setundeferror (error handling)
- undefs (undefined symbols)
- help, helpdetail (help system)

**Action:** Create `test/canonical/loading.joy`

---

### 7. Stack/Control - 9 operators
**Priority: MEDIUM** - Advanced stack manipulation

- choice (conditional)
- compare (comparison)
- enconcat (concatenation with separator)
- construct, conts (construction operators)
- ernary, infra, rue, runc (obscure combinators)

**Action:** Create `test/canonical/advanced_stack.joy`

---

### 8. Time Functions - 5 operators
**Priority: LOW** - Specialized

- localtime, gmtime, mktime, strftime, clock

**Action:** Add to math2.joy or create separate time test

---

### 9. Formatting - 2 operators
**Priority: LOW** - Specialized

- formatf, strtod

**Action:** Add to io.joy or strings.joy

---

### 10. Miscellaneous - 5 operators
**Priority: LOW**

- autoput, maxint, get, ime, imes, anh

**Action:** Investigate and categorize appropriately

---

## Implementation Plan

### Phase 1: Critical Gaps (Week 1-2)
1. **Combinators** - Verify/fix combinators2.joy coverage
2. **Recursive combinators** - Create recursion.joy
3. **Library loading** - Create loading.joy

### Phase 2: Important Features (Week 3-4)
4. **File I/O** - Create fileio.joy
5. **System/Environment** - Create system.joy
6. **Advanced math** - Create math2.joy

### Phase 3: Complete Coverage (Week 5-6)
7. **Stack/Control** - Create advanced_stack.joy
8. **Time functions** - Add to appropriate file
9. **Formatting** - Add to appropriate file
10. **Miscellaneous** - Investigate and test

### Phase 4: Documentation (Week 7)
11. Update TESTPLAN.md with new test files
12. Update plain-manual-errata.md for any discrepancies
13. Create coverage summary document

---

## Notes

- Some operators may be obsolete or deprecated - verify with joy1 source
- File I/O tests may need cleanup of temporary files
- Some system operators may have platform-specific behavior
- Time functions may produce different output on each run - need special handling

---

## Tracking

Create a spreadsheet or table to track:
- Operator name
- Test file
- Line numbers
- Status (tested/verified/needs work)
- Notes

