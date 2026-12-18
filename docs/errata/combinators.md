# Joy Combinator Errata

`app11` and `app12` are still primitives in joy1 and goy. A later note in this file sketches moving them into a library; that was not done.

## app11 and app12 - Detailed Analysis

### Implementation

**app11** (from `joy1/src/interp.c`):
```c
PRIVATE void app11_()
{
    THREEPARAMS("app11");
    ONEQUOTE("app11");
    app1_();
    stk->next = stk->next->next;  // delete second item below top
}
```

**app12** (from `joy1/src/interp.c`):
```c
PRIVATE void app12_()
{
    THREEPARAMS("app12");
    ONEQUOTE("app12");
    unary2_();
    stk->next->next = stk->next->next->next;  // delete third item below top
}
```

### Behavior

**app11**: `W X Y Z [P] app11 → R X W`
1. Calls `app1_()` which applies P to the top item Z
2. Removes the second item below the result (Y)
3. **Important**: P can consume items below Z during execution

**app12**: `X Y Z [P] app12 → R1 R2`
1. Calls `unary2_()` which applies P to top TWO items (Z and Y) independently
2. Removes the third item below the result (X)
3. **Important**: P can consume items below its target during execution

### Key Insight

The program P can consume items below its "target" item(s), which affects what's available for subsequent operations. This is why programs like `[5 + +]` give surprising results - the first `+` consumes the target, the second `+` consumes what was below it.

### Examples

```joy
(* app11 examples *)
1 2 3 4 [5 +] app11      (* [9 2 1] - 4+5=9, removes 3 *)
1 2 3 4 [5 + +] app11    (* [12 1] - (4+5)+3=12, removes 2 *)
1 2 3 [4 5 6] app11      (* [6 4 3 2 1] - pushes 4,5,6, removes 5 *)

(* app12 examples *)
1 2 3 4 [5 +] app12      (* [9 8 1] - 4+5=9, 3+5=8, removes 2 *)
1 2 3 4 [5 + +] app12    (* [11 10 1] - (4+5)+2=11, (3+5)+2=10, removes 2 *)
1 2 3 [4 5 6] app12      (* [6 6] - pushes 4,5,6 twice, captures top 6 each time *)
```

### Usage in Standard Library

**app11 and app12 are NEVER used in the standard library** (0 occurrences in lib/*.joy).

By comparison:
- `unary2`: 11 occurrences (used in inilib, lsplib, mthlib, numlib, seqlib)
- `cleave`: 8 occurrences (used in agglib, fraclib, mtrlib, numlib, seqlib)
- `binary`: used occasionally
- `ternary`: used occasionally

This suggests that `app11` and `app12` are either:
1. Obsolete combinators that were superseded by `unary2` and related combinators
2. Specialized combinators that rarely have practical use cases
3. Combinators whose behavior is too subtle/error-prone for regular use

### Recommendation

Given their complexity and lack of usage in the standard library, users should:
- Prefer `unary2`/`unary3`/`unary4` for applying a program to multiple items
- Prefer `cleave` for applying different programs to the same item
- Use `app11` and `app12` only when their specific deletion behavior is required
- Be extremely careful when using programs that consume multiple stack items with these combinators

---

## TODO: Consider Removing app11 and app12 from Core

### Proposal

Remove `app11` and `app12` from the core interpreter (joy1/src/interp.c and goy/src/prims.go) and re-implement them as library functions in `inilib.joy`.

### Rationale

1. **Zero usage in standard library** - Neither combinator appears in any of the 19 library files
2. **Complex semantics** - Their behavior of deleting specific stack items is subtle and error-prone
3. **Can be expressed in terms of other combinators** - Likely implementable using `unary2`, `dip`, and stack manipulation
4. **Simplify core** - Reduces the number of primitive combinators that must be maintained across all implementations

### Implementation Plan

1. **Analyze if they can be implemented in pure Joy**
   - Try to express `app11` and `app12` using existing combinators
   - Document the equivalent definitions

2. **Add definitions to inilib.joy** (if step 1 succeeds)
   ```joy
   (* Potential definitions - to be verified *)
   app11 == ...definition...
   app12 == ...definition...
   ```

3. **Update optable in joy1** to remove C implementation
   - Remove `app11_` and `app12_` from interp.c
   - Remove entries from optable array

4. **Update goy implementation**
   - Remove `app11_` and `app12_` from prims.go
   - Remove from optable

5. **Update documentation**
   - Note that these are now library combinators, not primitives
   - Update stack effect diagrams

6. **Test thoroughly**
   - Ensure all existing tests still pass
   - Verify performance is acceptable

### Risks

- **Performance** - Library implementation may be slower than primitive
- **Breaking change** - Any external code using app11/app12 would need to update library loading
- **Circular dependencies** - Must ensure definitions don't depend on themselves

### Success Criteria

- [ ] Pure Joy definitions found for both combinators
- [ ] All canonical tests pass with library implementations
- [ ] No performance regression on typical workloads
- [ ] Documentation updated to reflect new status