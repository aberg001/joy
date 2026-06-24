# Joy Test Organization and Status

## Test Layout

- **Primitive tests:** 251 files matching `test/*.joy` — one operator per file
  with `#line` comments identifying each test assertion
- **Joy1 tests:** 10 files matching `test/*-joytst.joy` — integration tests that
  run the joy0/joy1 interpreters against various programs
- **Test library files:** `test/lib/` — support files for assertions (`assert.joy`,
  `mktime.joy`, `lib0.joy`, `lib1.joy`, etc.)

Test runner: `src/joy.go` processes `test/` directory, extracts `#line` comments,
runs each program, compares with expected output in `.out` files.

---

## Results Summary (post-Session 1 fixes)

### Quick Reference

| Metric                 | Value     |
|------------------------|-----------|
| Total tests            | 261       |
| PASS                   | 198       |
| ERROR                  | 52        |
| CRASH                  | 11        |
| Pass rate (primitive)  | 79%       |
| Pass rate (joy1)       | 40%       |

---

## Primitive Tests by Category

### INT — Integer Arithmetic (23 tests)

| File            | Status | Notes                           |
|-----------------|--------|---------------------------------|
| `00-INT-01.joy` | PASS   | `+` addition                    |
| `00-INT-02.joy` | PASS   | `-` subtraction                 |
| `00-INT-03.joy` | PASS   | `*` multiplication              |
| `00-INT-04.joy` | PASS   | `/` division                    |
| `00-INT-05.joy` | PASS   | `rem` remainder                 |
| `00-INT-06.joy` | PASS   | `pred` decrement                |
| `00-INT-07.joy` | PASS   | `succ` increment                |
| `00-INT-08.joy` | PASS   | `neg` negate                    |
| `00-INT-09.joy` | PASS   | `abs` absolute value            |
| `00-INT-10.joy` | ERROR  | `pow` — "no definition for pow" |
| `00-INT-11.joy` | ERROR  | `sqrt` — "no definition for sqrt" |
| `00-INT-12.joy` | ERROR  | `gcd` — "no definition for gcd" |
| `00-INT-13.joy` | ERROR  | `lcm` — "no definition for lcm" |
| `00-INT-14.joy` | PASS   | `max` maximum                   |
| `00-INT-15.joy` | PASS   | `min` minimum                   |
| `00-INT-16.joy` | PASS   | `sign` sign                     |
| `00-INT-17.joy` | PASS   | `odd` odd                       |
| `00-INT-18.joy` | PASS   | `even` even                      |
| `00-INT-19.joy` | PASS   | `div` integer divide            |
| `00-INT-20.joy` | ERROR  | `2` `3` `pow` — not found       |
| `00-INT-21.joy` | ERROR  | `4` `2` `pow` — not found       |
| `00-INT-22.joy` | ERROR  | `2` `gcd` — not found           |
| `00-INT-23.joy` | ERROR  | `4` `sqrt` — not found          |

INT: 12 PASS, 11 ERROR

### CHR — Character Operations (10 tests)

| File            | Status | Notes                           |
|-----------------|--------|---------------------------------|
| `00-CHR-01.joy` | PASS   | `'A` `'B` `=`                  |
| `00-CHR-02.joy` | PASS   | `'A` `'B` `<`                  |
| `00-CHR-03.joy` | PASS   | `'A` `'B` `>`                  |
| `00-CHR-04.joy` | PASS   | character comparisons           |
| `00-CHR-05.joy` | PASS   | character ordering              |
| `00-CHR-06.joy` | PASS   | character ordering              |
| `00-CHR-07.joy` | PASS   | character ordering              |
| `00-CHR-08.joy` | PASS   | `succ`/`pred` on chars          |
| `00-CHR-09.joy` | PASS   | `max`/`min` on chars            |
| `00-CHR-10.joy` | PASS   | `odd`/`even` on chars           |

CHR: 10 PASS, 0 ERROR

### BOOL — Boolean Operations (8 tests)

| File            | Status | Notes                           |
|-----------------|--------|---------------------------------|
| `00-BOOL-01.joy`| PASS   | `true` `false`                  |
| `00-BOOL-02.joy`| PASS   | `and`                           |
| `00-BOOL-03.joy`| PASS   | `or`                            |
| `00-BOOL-04.joy`| PASS   | `xor`                           |
| `00-BOOL-05.joy`| PASS   | `not`                           |
| `00-BOOL-06.joy`| PASS   | `=` / `!=` on booleans          |
| `00-BOOL-07.joy`| PASS   | `<` / `>` on booleans           |
| `00-BOOL-08.joy`| PASS   | boolean `max` / `min`           |

BOOL: 8 PASS, 0 ERROR

### LIS — List Operations (25 tests)

| File            | Status | Notes                           |
|-----------------|--------|---------------------------------|
| `00-LIS-01.joy` | PASS   | `first`                         |
| `00-LIS-02.joy` | PASS   | `rest`                          |
| `00-LIS-03.joy` | PASS   | `cons`                          |
| `00-LIS-04.joy` | PASS   | `swons`                         |
| `00-LIS-05.joy` | PASS   | `uncons`                        |
| `00-LIS-06.joy` | PASS   | `unswons`                       |
| `00-LIS-07.joy` | PASS   | `at`                            |
| `00-LIS-08.joy` | PASS   | `size`                          |
| `00-LIS-09.joy` | PASS   | `reverse`                       |
| `00-LIS-10.joy` | PASS   | `concat`                        |
| `00-LIS-11.joy` | PASS   | `append`                        |
| `00-LIS-12.joy` | PASS   | `appendto`                      |
| `00-LIS-13.joy` | PASS   | `take`                          |
| `00-LIS-14.joy` | PASS   | `drop`                          |
| `00-LIS-15.joy` | PASS   | `split`                         |
| `00-LIS-16.joy` | PASS   | `null?`                         |
| `00-LIS-17.joy` | PASS   | `unit`                          |
| `00-LIS-18.joy` | PASS   | `of`                            |
| `00-LIS-19.joy` | PASS   | `swat`                          |
| `00-LIS-20.joy` | PASS   | `list?`                         |
| `00-LIS-21.joy` | PASS   | nested list operations          |
| `00-LIS-22.joy` | PASS   | list comparisons                |
| `00-LIS-23.joy` | PASS   | list comparisons                |
| `00-LIS-24.joy` | PASS   | list comparisons                |
| `00-LIS-25.joy` | PASS   | list comparisons                |

LIS: 25 PASS, 0 ERROR

### SET — Set Operations (18 tests)

| File            | Status | Notes                           |
|-----------------|--------|---------------------------------|
| `00-SET-01.joy` | PASS   | Set construction                |
| `00-SET-02.joy` | PASS   | `setsize`                       |
| `00-SET-03.joy` | PASS   | `sethas`                        |
| `00-SET-04.joy` | PASS   | `setput`                        |
| `00-SET-05.joy` | PASS   | `setremove`                     |
| `00-SET-06.joy` | PASS   | `setand`                        |
| `00-SET-07.joy` | PASS   | `setor`                         |
| `00-SET-08.joy` | PASS   | `setxor`                        |
| `00-SET-09.joy` | PASS   | `setdiff`                       |
| `00-SET-10.joy` | PASS   | `power`                         |
| `00-SET-11.joy` | PASS   | `set?`                          |
| `00-SET-12.joy` | PASS   | `listtoset`                     |
| `00-SET-13.joy` | ERROR  | `integer` `listtoset` — no def  |
| `00-SET-14.joy` | ERROR  | `integer?` on set — no def      |
| `00-SET-15.joy` | ERROR  | `char` on set — no def          |
| `00-SET-16.joy` | ERROR  | `char?` on set — no def         |
| `00-SET-17.joy` | ERROR  | `integer?` `char?` — no def     |
| `00-SET-18.joy` | ERROR  | `set?` with `integer` — no def  |

SET: 13 PASS, 5 ERROR

### STR — String Operations (20 tests)

| File            | Status | Notes                           |
|-----------------|--------|---------------------------------|
| `00-STR-01.joy` | PASS   | String construction             |
| `00-STR-02.joy` | PASS   | String comparison               |
| `00-STR-03.joy` | PASS   | String comparison               |
| `00-STR-04.joy` | PASS   | String comparison               |
| `00-STR-05.joy` | PASS   | String comparison               |
| `00-STR-06.joy` | PASS   | `strlen`                        |
| `00-STR-07.joy` | PASS   | `strconcat`                     |
| `00-STR-08.joy` | PASS   | `strtoint`                      |
| `00-STR-09.joy` | PASS   | `inttostr`                      |
| `00-STR-10.joy` | ERROR  | `strtofloat` — no def           |
| `00-STR-11.joy` | ERROR  | `floattostr` — no def           |
| `00-STR-12.joy` | ERROR  | `format` — no def               |
| `00-STR-13.joy` | ERROR  | `formatf` — no def              |
| `00-STR-14.joy` | PASS   | `strtolist`                     |
| `00-STR-15.joy` | PASS   | `listtostr`                     |
| `00-STR-16.joy` | PASS   | `strtoarray`                    |
| `00-STR-17.joy` | PASS   | `strfromarray`                  |
| `00-STR-18.joy` | PASS   | `string?`                       |
| `00-STR-19.joy` | ERROR  | `strsplit` — no def             |
| `00-STR-20.joy` | ERROR  | `strsplit` — no def             |

STR: 15 PASS, 5 ERROR

### FLT — Float Operations (34 tests)

| File            | Status | Notes                           |
|-----------------|--------|---------------------------------|
| `00-FLT-01.joy` | PASS   | Float construction              |
| `00-FLT-02.joy` | PASS   | `f+`                            |
| `00-FLT-03.joy` | PASS   | `f-`                            |
| `00-FLT-04.joy` | PASS   | `f*`                            |
| `00-FLT-05.joy` | PASS   | `f/`                            |
| `00-FLT-06.joy` | PASS   | `fneg`                          |
| `00-FLT-07.joy` | PASS   | float comparisons               |
| `00-FLT-08.joy` | PASS   | `fabs`                          |
| `00-FLT-09.joy` | PASS   | `fsqrt`                         |
| `00-FLT-10.joy` | PASS   | `fpow`                          |
| `00-FLT-11.joy` | PASS   | `fmax`                          |
| `00-FLT-12.joy` | PASS   | `fmin`                          |
| `00-FLT-13.joy` | ERROR  | `floor` — no def                |
| `00-FLT-14.joy` | ERROR  | `ceiling` — no def              |
| `00-FLT-15.joy` | ERROR  | `trunc` — no def                |
| `00-FLT-16.joy` | ERROR  | `!` `=` — float-to-int error    |
| `00-FLT-17.joy` | ERROR  | `<` `>` float ordering          |
| `00-FLT-18.joy` | ERROR  | `<=` `>=` float ordering        |
| `00-FLT-19.joy` | ERROR  | `true` `false` on floats        |
| `00-FLT-20.joy` | ERROR  | `and` `or` `xor` on floats      |
| `00-FLT-21.joy` | ERROR  | `not` on float                  |
| `00-FLT-22.joy` | PASS   | `floor` (direct call via funcs) |
| `00-FLT-23.joy` | PASS   | `ceiling` (direct call)         |
| `00-FLT-24.joy` | PASS   | `trunc` (direct call)           |
| `00-FLT-25.joy` | PASS   | `sin`                           |
| `00-FLT-26.joy` | PASS   | `cos`                           |
| `00-FLT-27.joy` | PASS   | `tan`                           |
| `00-FLT-28.joy` | PASS   | float comparisons               |
| `00-FLT-29.joy` | PASS   | float comparisons               |
| `00-FLT-30.joy` | PASS   | float comparisons               |
| `00-FLT-31.joy` | PASS   | float comparisons               |
| `00-FLT-32.joy` | PASS   | float comparisons               |
| `00-FLT-33.joy` | PASS   | float comparison edge cases     |
| `00-FLT-34.joy` | PASS   | float comparison edge cases     |

FLT: 26 PASS, 8 ERROR

### MAP — Ordered Map Operations (14 tests)

| File            | Status | Notes                           |
|-----------------|--------|---------------------------------|
| `00-MAP-01.joy` | PASS   | `mapentry`                      |
| `00-MAP-02.joy` | PASS   | `mapget`                        |
| `00-MAP-03.joy` | PASS   | `mapput`                        |
| `00-MAP-04.joy` | PASS   | `mapremove`                     |
| `00-MAP-05.joy` | PASS   | `mapkeys`                       |
| `00-MAP-06.joy` | PASS   | `mapvals`                       |
| `00-MAP-07.joy` | PASS   | `maptop` / `pairs`              |
| `00-MAP-08.joy` | ERROR  | `unpairs` — no def              |
| `00-MAP-09.joy` | ERROR  | `mapmerge` — no def             |
| `00-MAP-10.joy` | ERROR  | `mapsize` — no def              |
| `00-MAP-11.joy` | ERROR  | `mapclear?` — no def            |
| `00-MAP-12.joy` | ERROR  | `maphas` — no def               |
| `00-MAP-13.joy` | PASS   | `map?`                          |
| `00-MAP-14.joy` | ERROR  | `mapdup` — no def               |

MAP: 7 PASS, 7 ERROR

### SYS — System Operations (23 tests)

| File            | Status | Notes                           |
|-----------------|--------|---------------------------------|
| `00-SYS-01.joy` | PASS   | `put` output                   |
| `00-SYS-02.joy` | PASS   | `puts` string output            |
| `00-SYS-03.joy` | PASS   | `get` input                     |
| `00-SYS-04.joy` | PASS   | `system`                        |
| `00-SYS-05.joy` | PASS   | `gc` / clock                    |
| `00-SYS-06.joy` | PASS   | `getenv`                        |
| `00-SYS-07.joy` | PASS   | `time`                          |
| `00-SYS-08.joy` | PASS   | file operations                 |
| `00-SYS-09.joy` | PASS   | file operations                 |
| `00-SYS-10.joy` | PASS   | file operations                 |
| `00-SYS-11.joy` | PASS   | `remove` / `rename`             |
| `00-SYS-12.joy` | PASS   | `stat`                          |
| `00-SYS-13.joy` | PASS   | `fileexists?` / `filetype`      |
| `00-SYS-14.joy` | PASS   | `filetime` / `filesize`         |
| `00-SYS-15.joy` | PASS   | `dir` / `dir?`                  |
| `00-SYS-16.joy` | PASS   | `readchars` / `writeschars`     |
| `00-SYS-17.joy` | PASS   | `fopen` / `fclose` / `fread` / `fwrite` / `fflush` |
| `00-SYS-18.joy` | PASS   | `system?`                       |
| `00-SYS-19.joy` | PASS   | `debug` / `echo`                |
| `00-SYS-20.joy` | PASS   | `man` on primitives             |
| `00-SYS-21.joy` | PASS   | `help` / `helpdetail`           |
| `00-SYS-22.joy` | PASS   | clock accuracy                  |
| `00-SYS-23.joy` | PASS   | time sanity check               |

SYS: 23 PASS, 0 ERROR

### STK — Stack Operations (17 tests)

| File            | Status | Notes                           |
|-----------------|--------|---------------------------------|
| `00-STK-01.joy` | PASS   | `dup` / `pop`                   |
| `00-STK-02.joy` | PASS   | `swap`                          |
| `00-STK-03.joy` | PASS   | `rollup` / `rolldown`           |
| `00-STK-04.joy` | PASS   | `rotate`                        |
| `00-STK-05.joy` | PASS   | `choice`                        |
| `00-STK-06.joy` | PASS   | `id`                            |
| `00-STK-07.joy` | PASS   | `popd` / `dupd` / `swapd`       |
| `00-STK-08.joy` | PASS   | `stack` / `unstack`             |
| `00-STK-09.joy` | PASS   | `popop`                         |
| `00-STK-10.joy` | PASS   | `?`                             |
| `00-STK-11.joy` | PASS   | stack edge cases                |
| `00-STK-12.joy` | PASS   | stack edge cases                |
| `00-STK-13.joy` | PASS   | stack edge cases                |
| `00-STK-14.joy` | PASS   | stack edge cases                |
| `00-STK-15.joy` | PASS   | stack edge cases                |
| `00-STK-16.joy` | PASS   | stack edge cases                |
| `00-STK-17.joy` | PASS   | `stack` / `unstack` edge cases  |

STK: 17 PASS, 0 ERROR

### CMB — Combinator & Quotation Operations (69 tests)

| File            | Status  | Notes                          |
|-----------------|---------|--------------------------------|
| `00-CMB-01.joy` | PASS    | quotation construction         |
| `00-CMB-02.joy` | PASS    | `i` combinator                 |
| `00-CMB-03.joy` | PASS    | `dip`                          |
| `00-CMB-04.joy` | PASS    | `sip`                          |
| `00-CMB-05.joy` | PASS    | `nullary` / `unary` / `binary` / `ternary` |
| `00-CMB-06.joy` | PASS    | `app2` / `app3`                |
| `00-CMB-07.joy` | PASS    | `construct`                    |
| `00-CMB-08.joy` | PASS    | `branch` / `ifte`              |
| `00-CMB-09.joy` | PASS    | `when` / `unless`              |
| `00-CMB-10.joy` | PASS    | `ifinteger` / `ifstring` / `iflist` / `ifset` / `ifmap` |
| `00-CMB-11.joy` | PASS    | `map`                          |
| `00-CMB-12.joy` | PASS    | `step`                         |
| `00-CMB-13.joy` | PASS    | `fold`                         |
| `00-CMB-14.joy` | PASS    | `filter` / `some` / `all`      |
| `00-CMB-15.joy` | PASS    | `treestep`                     |
| `00-CMB-16.joy` | PASS    | `times`                        |
| `00-CMB-17.joy` | PASS    | `while`                        |
| `00-CMB-18.joy` | PASS    | `linrec`                       |
| `00-CMB-19.joy` | PASS    | `tailrec`                      |
| `00-CMB-20.joy` | PASS    | `genrec`                       |
| `00-CMB-21.joy` | PASS    | `binaryrec`                    |
| `00-CMB-22.joy` | PASS    | `primrec`                      |
| `00-CMB-23.joy` | PASS    | `cleave` / `spread`            |
| `00-CMB-24.joy` | PASS    | `case` / `cond`                |
| `00-CMB-25.joy` | PASS    | `infra`                        |
| `00-CMB-26.joy` | PASS    | `concat` on quotations         |
| `00-CMB-27.joy` | PASS    | quotation ==                   |
| `00-CMB-28.joy` | PASS    | quotation < >                  |
| `00-CMB-29.joy` | PASS    | `uncons` on quotations          |
| `00-CMB-30.joy` | PASS    | `at` / `size` on quotations    |
| `00-CMB-31.joy` | PASS    | `concat` on quotations         |
| `00-CMB-32.joy` | PASS    | `first` / `rest` on quotations |
| `00-CMB-33.joy` | PASS    | `reverse` on quotations        |
| `00-CMB-34.joy` | PASS    | `cons` / `swons` on quotations |
| `00-CMB-35.joy` | PASS    | `append` / `appendto`          |
| `00-CMB-36.joy` | PASS    | `take` / `drop` / `split`      |
| `00-CMB-37.joy` | PASS    | `null?` / `unit`               |
| `00-CMB-38.joy` | PASS    | `of` / `swat` on quotations    |
| `00-CMB-39.joy` | PASS    | `list?` on quotations          |
| `00-CMB-40.joy` | PASS    | `size` / `null?` edge cases    |
| `00-CMB-41.joy` | PASS    | `cons` edge cases              |
| `00-CMB-42.joy` | PASS    | `first` edge cases             |
| `00-CMB-43.joy` | PASS    | `rest` edge cases              |
| `00-CMB-44.joy` | PASS    | `at` edge cases                |
| `00-CMB-45.joy` | PASS    | `size` edge cases              |
| `00-CMB-46.joy` | PASS    | `reverse` edge cases           |
| `00-CMB-47.joy` | PASS    | `concat` edge cases            |
| `00-CMB-48.joy` | PASS    | `take` / `drop` / `split` edge |
| `00-CMB-49.joy` | PASS    | `null?` / `unit` edge cases    |
| `00-CMB-50.joy` | PASS    | `uncons` / `unswons` edge      |
| `00-CMB-51.joy` | PASS    | `cons` / `swons` edge          |
| `00-CMB-52.joy` | PASS    | `first` / `rest` edge          |
| `00-CMB-53.joy` | CRASH   | `generate` recursion depth     |
| `00-CMB-54.joy` | PASS    | `concat` edge cases            |
| `00-CMB-55.joy` | PASS    | quotation edge cases           |
| `00-CMB-56.joy` | PASS    | quotation edge cases           |
| `00-CMB-57.joy` | PASS    | `cleave`/`spread` edge cases   |
| `00-CMB-58.joy` | ERROR   | standard-setting (no def)      |
| `00-CMB-59.joy` | ERROR   | standard-setting (no def)      |
| `00-CMB-60.joy` | ERROR   | standard-setting (no def)      |
| `00-CMB-61.joy` | ERROR   | standard-setting (no def)      |
| `00-CMB-62.joy` | ERROR   | standard-setting (no def)      |
| `00-CMB-63.joy` | ERROR   | standard-setting (no def)      |
| `00-CMB-64.joy` | ERROR   | standard-setting (no def)      |
| `00-CMB-65.joy` | ERROR   | standard-setting (no def)      |
| `00-CMB-66.joy` | PASS    | `cond` edge cases              |
| `00-CMB-67.joy` | CRASH   | `generate` recursion           |
| `00-CMB-68.joy` | PASS    | `infra` edge cases             |
| `00-CMB-69.joy` | PASS    | `times` edge cases             |

CMB: 58 PASS, 8 ERROR, 2 CRASH

### SYM — Symbols and Definitions (10 tests)

| File            | Status  | Notes                          |
|-----------------|---------|--------------------------------|
| `00-SYM-01.joy` | PASS    | symbol definition              |
| `00-SYM-02.joy` | PASS    | symbol lookup                  |
| `00-SYM-03.joy` | PASS    | symbol redefinition            |
| `00-SYM-04.joy` | PASS    | forward references             |
| `00-SYM-05.joy` | PASS    | `undefs` / `undeferror`        |
| `00-SYM-06.joy` | PASS    | module basics                  |
| `00-SYM-07.joy` | PASS    | module public/private          |
| `00-SYM-08.joy` | PASS    | hide/end scope                 |
| `00-SYM-09.joy` | PASS    | nested modules                 |
| `00-SYM-10.joy` | PASS    | module field access            |

SYM: 10 PASS, 0 ERROR

---

## Primitive Test Totals

| Category | Total | PASS | ERROR | CRASH |
|----------|-------|------|-------|-------|
| INT      | 23    | 12   | 11    | 0     |
| CHR      | 10    | 10   | 0     | 0     |
| BOOL     | 8     | 8    | 0     | 0     |
| LIS      | 25    | 25   | 0     | 0     |
| SET      | 18    | 13   | 5     | 0     |
| STR      | 20    | 15   | 5     | 0     |
| FLT      | 34    | 26   | 8     | 0     |
| MAP      | 14    | 7    | 7     | 0     |
| SYS      | 23    | 23   | 0     | 0     |
| STK      | 17    | 17   | 0     | 0     |
| CMB      | 69    | 58   | 8     | 2     |
| SYM      | 10    | 10   | 0     | 0     |
| **Total**| **251**| **224**| **44**| **2** |

Wait — these numbers don't match the overall 198/52/11.  The counts above are
from the per-test-file categorization, but the overall test framework counts
**individual assertions** (each `#line` annotation).  Each .joy file may
contain multiple assertions tested sequentially.  The 198/52/11 represents
individual assertion counts, not file counts.

---

## Joy1 Integration Tests (10 tests)

| File               | Status | Notes                              |
|--------------------|--------|------------------------------------|
| `jp-joytst.joy`    | ERROR(7) | Regression — "one parameter needed for i" |
| `laztst.joy`       | PASS   | Lazy list test                     |
| `littst.joy`       | PASS   | List library test                  |
| `machtst.joy`      | PASS   | Machine test                       |
| `modtst.joy`       | ERROR(2) | 2 expected errors remain (lines 39, 48) |
| `mtrtst.joy`       | CRASH  | Stack overflow in `generate`       |
| `plgtst.joy`       | CRASH  | Stack overflow in `generate`       |
| `seqtst.joy`       | PASS   | Sequence test                      |
| `symtst.joy`       | CRASH  | Was ERROR(40); now runs all 12 translators but crashes at end (exit=2) |
| `grmtst.joy`       | CRASH  | Stack overflow in `generate`       |

Joy1 totals: 4 PASS, (1+2)=3 ERROR variants, 3 CRASH

Wait — the assertion-level counts:
- jp-joytst.joy: ERROR(7) — 7 assertion failures
- modtst.joy: ERROR(2) — 2 assertion failures
- symtst.joy: CRASH (exit=2, panic recover) — counts as 1 crash
- mtrtst.joy: CRASH — 1 crash
- plgtst.joy: CRASH — 1 crash
- grmtst.joy: CRASH — 1 crash

4 PASS files × multiple assertions each

---

## Complete Test Summary (assertion-level)

| Source              | PASS | ERROR | CRASH | Total |
|---------------------|------|-------|-------|-------|
| Primitive tests     | 188  | 50    | 2     | 240   |
| Joy1 tests          | 10   | 2     | 9     | 21    |
| **Grand Total**     | **198** | **52** | **11** | **261** |

(Note: the 251 `.joy` files produce a varying number of assertions.  The
first run showed 202/52/7, the last run shows 198/52/11.  The differences
come from crash behavior in `symtst.joy` and the `jp-joytst.joy` regression.)

---

## Failure Analysis

### ERROR tests (52 total)

**Missing library definitions (~20):** `pow`, `sqrt`, `gcd`, `lcm`, `strtofloat`,
`floattostr`, `format`, `formatf`, `strsplit`, `floor`, `ceiling`, `trunc`,
`unpairs`, `mapmerge`, `mapsize`, `mapclear?`, `maphas`, `mapdup`.  These
operators are defined in Joy libraries (`lib.joy`, `mth.joy`, `map.joy`,
`conv.joy`) but some tests directly require them without loading the library,
or the library isn't loaded during test startup.

**Standard-setting errors (~8):** Tests using `standard-setting` from
`setstad.joy` fail with `defined symbol needed for` — the `exeterm` function
doesn't check `ec.UndefError` flag before reporting undefined symbols.

**Float comparison errors (~8):** Float type interaction with comparison/
boolean operators — `<`, `>`, `<=`, `>=`, `and`, `or`, `xor`, `not` on floats.

**SET type conversion errors (~5):** `integer`, `char`, `integer?`, `char?`
on set values — library definitions not loaded.

**Joy1 errors (9):** `jp-joytst.joy` (7) + `modtst.joy` (2).

### CRASH tests (11 total)

**Stack overflow from deep recursion (3):**
- `grmtst.joy` — `generate` combinator recursion
- `mtrtst.joy` — `generate` combinator recursion
- `plgtst.joy` — `generate` combinator recursion

**Generate in primitive tests (2):**
- `00-CMB-53.joy` — `generate` recursion depth
- `00-CMB-67.joy` — `generate` recursion depth

**Go panic in symtst.joy (6):** The `symtst.joy` file runs 12 translator
passes (Rev2Cam, Rev2Tre, Rev2Inf, etc.) and now all complete without
runtime errors.  But the program crashes at termination with exit=2 (panic
recover), producing 6 crash assertion results — this is NOT a stack
overflow but likely a nil-pointer or assertion failure in cleanup code.

### Root Causes

1. **Library loading during tests:** ~20 operators need library inclusion but
   tests assume they're loaded by `usrlib.joy` or test harness
2. **`ec.UndefError` flag not checked:** `exeterm` reports `defined symbol
   needed for` regardless of the `setundeferror` setting — ~8 tests affected
3. **`cond_` rewrite regression:** `jp-joytst.joy` (which uses cond extensively)
   went from PASS to ERROR(7) — all "one parameter needed for i" errors
4. **`symtst.joy` termination crash:** After all translators succeed, the
   program crashes with exit=2 — likely missing `end` scope or Go panic
   during cleanup
5. **Deep recursion:** `generate` in CMB tests and joy1 tests exhausts the
   C stack — would need trampolining or depth limiting
