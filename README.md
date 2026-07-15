# Joy Programming Language

This repository contains multiple implementations of the Joy programming language.

## Directory Structure

```
joy/
├── bin/                    # Executables and test scripts
│   ├── joy        → ../joy1/bin/joy
│   ├── goy        → ../goy/bin/goy
│   ├── run-canonical.sh   # Run all canonical tests
│   ├── run-test.sh        # Run single test with timeout
│   └── runtests.sh        # Run tests with categorization
├── doc/                    # Documentation
│   └── COMBINATORS_ERRATA.md
├── lib/                    # Core libraries (19 .joy files)
├── test/
│   ├── canonical/          # Canonical test suite (18 tests)
│   └── *.joy               # Historical joy1 tests
├── goy/                    # Go implementation
└── joy1/                   # C implementation (reference)
```

## Building

### joy1 (C reference implementation)
```bash
cd joy1 && make
```

Produces: `joy1/bin/joy`

### goy (Go port)
```bash
cd goy/src && go build -o ../bin/goy .
```

Produces: `goy/bin/goy`

## Running Tests

### Run all canonical tests
```bash
./bin/run-canonical.sh
```

### Run single test with joy1
```bash
./bin/joy test/canonical/combinators.joy
```

### Run single test with goy
```bash
./bin/goy test/canonical/combinators.joy
```

### Run test with bounded resources (10s timeout, 256MB limit)
```bash
./bin/run-test.sh test/canonical/combinators.joy
```

## Library Loading

Libraries are loaded from the `lib/` directory. The search path is:
- `.` (current directory)
- `./lib`
- `$HOME/.joy/lib`
- `/usr/lib/joy`

Can be overridden with `JOYLIB` environment variable:
```bash
JOYLIB=lib ./bin/joy script.joy
```

## Test Suite

The canonical test suite in `test/canonical/` contains 18 tests covering:
- Basic arithmetic and aggregates
- Stack manipulation
- Control structures
- Combinators (i, dip, app1, unary, binary, ternary, cleave, etc.)
- Higher-order operations
- Type predicates
- And more

All tests pass against the joy1 reference implementation.

## Documentation

- `doc/COMBINATORS_ERRATA.md` - Detailed analysis of app11/app12 combinators
- `TESTPLAN.md` - Comprehensive test plan for the repository
- `joy1/docs/` - Additional documentation from the original distribution

## Status

- ✅ Canonical test suite: 18/18 passing
- ✅ Directory structure reorganized
- ✅ Libraries consolidated in root lib/
- ✅ Test runner scripts in root bin/
- 🔄 goy implementation: being validated against canonical tests
