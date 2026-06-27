# goy TODO: Remaining Work vs C Reference

## Explicit Stubs (will error at runtime if called)

1. **`condlinrec_`** (`prims.go:1498`) — "not impl" error
   - Used by `seqlib.joy`: `merge`, `insert-old`, `delete`
   - Porting is blocked by different list representation (Go wraps lists in LIST_ nodes; C uses flat chains)
   - Not exercised by any test, so all 217 tests pass

2. **`condnestrec_`** (`prims.go:1504`) — "not impl" error
   - Used by `typlib.joy` for type inference
   - Same porting challenge as `condlinrec_`

3. **`html_manual_`** (`prims.go:2383`) — harmless stub that delegates to `plain_manual_`

## Partial/Minimal Implementations

4. **`system_`** (`prims.go:2938`) — prints command instead of executing it
   - C version calls `system()` from libc
   - Go version should use `os/exec`

5. **`gc_`** — no-op (`gc (noop in Go)`)
   - Intentional: Go uses automatic GC

6. **`help_`** / **`help1_`** — simplistic/empty help
   - C version lists all defined symbols from symbol table

## Counts

- C reference: 218 primitives, 0 stubs
- Go port: ~208 primitives, 2 real stubs + 1 harmless stub

## Registration Gap

All Go functions are registered in `initOptableFull()`. No missing registrations.
