# Joy Programming Language Test Plan

## Overview

This document outlines the test suite for the Joy programming language implementation in the `joy1/` directory. The tests are manual and focus on verifying the correctness of various libraries and language features.

## Test Structure

Tests are located in `joy1/test/` with corresponding expected output files in `joy1/src/`.

### Test Files and Coverage

1. **test.joy** → **joytut.out**
   - Basic functionality test
   - Loads core libraries (`inilib`, `numlib`)
   - Tests cube-root calculation
   - Verifies command-line argument handling (`argc`, `argv`)

2. **symtst.joy** → **symtst.out**
   - Symbol library (`symlib`) translator functions
   - Tests 12 different translators:
     - Rev2Cam: Reverse Polish to Cambridge (Lisp-like)
     - Rev2Tre: Reverse Polish to Tree notation
     - Rev2Inf: Reverse Polish to bracketed infix
     - Rev2Pol: Reverse Polish to prefix Polish
     - Cam2Inf, Cam2Pol, Cam2Rev: Cambridge conversions
     - Inf2Pol, Inf2Rev: Infix conversions
     - Pol2Rev: Polish to Reverse Polish
     - Min2Inf, Min2Pol, Min2Cam, Min2Tre, Min2Rev: Minimally bracketed infix conversions
   - Tests evaluation of translated expressions

3. **mtrtst.joy** → **mtrtst.out**
   - Matrix and vector operations (`mtrlib`)
   - Vector creation and operations (n-e-vector, scalar-vector ops)
   - Vector-vector operations (addition, multiplication, inner products)
   - Matrix creation from vectors
   - Matrix-matrix operations (concatenation, transpose, arithmetic)
   - Matrix-scalar operations

4. **plgtst.joy** → **plgtst.out**
   - Propositional logic library (`plglib`)
   - Tests various logical notations:
     - Minimally bracketed infix
     - Compact symbols (&, v, >, =, -)
     - Polish notation (N, K, A, C, E)
     - Reverse Polish (postfix)
   - Tautology checking with different output modes:
     - Show all countermodels
     - Show first countermodel only
     - Collect countermodels
     - Count countermodels
     - Test for tautology only

5. **laztst.joy** → **laztst.out**
   - Lazy list operations (`lazlib`)
   - Tests predefined lazy lists (Naturals, Evens, Powers-of-2, Ones)
   - Operations: Rest, Drop, First, Second, Third, N-th, Take
   - Lazy evaluation of infinite sequences

6. **lsptst.joy** → **lsptst.out**
   - Lisp-related functionality
   - (Specific coverage needs further analysis)

7. **modtst.joy** → **modtst.out**
   - Module system testing
   - (Specific coverage needs further analysis)

8. **jp-joytst.joy** → **jp-joytst.out**
   - JP-JoyJoy tracing functionality (`jp-joyjoy`)
   - Tests tracing versions of joy0: `joy0s` (short) and `joy0l` (long)
   - Nested tracing operations

9. **grmtst.joy** → **grmtst.out**
   - Grammar library (`grmlib`)
   - String generation from regular expressions and grammars
   - Parsing strings according to REs and grammars
   - Operators: concatenation (_), alternation (|), quantifiers (?, *, +)
   - Recursive grammars and parsing

## Running Tests

### Prerequisites
- Build the Joy interpreter: `cd joy1 && make`
- This produces `bin/joy`

### Test Execution
Run individual tests using:
```bash
./bin/joy < joy1/test/<testfile>.joy
```

Compare output manually with expected results in `joy1/src/<testfile>.out`.

### Example
```bash
./bin/joy < joy1/test/test.joy | diff - joy1/src/joytut.out
```

## Test Status
- **Type**: Manual verification
- **Automation**: None
- **Coverage**: Core libraries and language features
- **Output Comparison**: Exact string matching required

## Notes
- Tests include compilation timestamp and library loading messages in expected output
- Some tests enable tracing (`setecho`, `__settracegc`)
- Output includes both input commands (when echo enabled) and results
- No automated test runner or assertion framework used