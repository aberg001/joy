# Joy Language — Architecture

## Overview

Joy is a purely functional, stack-based programming language. There are no
variables, no assignments, and no lambda expressions.  Program execution
consists of pushing values onto a stack and applying operators (primitives)
that consume and produce stack values.  The **goy** (Go) implementation
closely follows the C **joy1** reference implementation.

## Implementation (Go)

Source is split across 4 files in `goy/src/`:

| File       | Contents                                      |
|------------|-----------------------------------------------|
| `state.go` | Types, constants, EC, node helpers, I/O, SAVE/RESTORE |
| `parse.go` | Scanner, parser, symbol table, definitions, includes  |
| `prims.go` | All ~212 primitive operators + optable + init          |
| `joy.go`   | `main()` entry point, CLI flags                       |

## Core Data Types

All values are represented by the `Node` struct (`state.go:22`):

```go
type Node struct {
    Op   int         // type tag (one of the N_ constants)
    Val  int64       // integer payload (also holds boolean, char, set bits)
    Lt   *Node       // pointer to next node in a list/set chain
    Fun  *Node       // quoted program pointer (for QUOTATION_)
    Str  string      // string payload (for STRING_, SYMBOL_, IDENT_)
    Name string      // module name (for MODULE_)
    Fil  string      // source filename (for SAVED_)
    Line int         // source line number (for SAVED_)
    FunP int         // function pointer index (for ANON_FUNCT_)
}
```

### Type Tags (constants in `state.go`)

| Constant       | Literal notation    | Description                    |
|----------------|---------------------|--------------------------------|
| `N_LIST = 0`   | `[...]`             | List / quotation               |
| `N_INT = 1`    | `123`               | Integer (64-bit signed)        |
| `N_CHAR = 2`   | `'X`                | Character                      |
| `N_STRING = 3` | `"hello"`           | String                         |
| `N_TRUE = 4`   | `true`              | Boolean true                   |
| `N_FALSE = 5`  | `false`             | Boolean false                  |
| `N_SET = 6`    | `{0 3 7}`           | Set (bitmask of small ints)    |
| `N_SYMBOL = 7` | `sym`               | Symbol (unquoted name)         |
| `N_QUOTE = 8`  | `[quote]`           | Quotation (list literal)       |
| `N_MODULE = 9` | —                   | Module (internal)              |
| `N_FLOAT = 10` | `3.14`              | Floating-point number          |
| `N_CONT = 11`  | —                   | Continuation (internal)        |
| `N_SAVED = 12` | —                   | Saved state (internal)         |
| `N_MAP = 13`   | `[["key" "val"]]`   | Ordered map                    |
| `N_ID = 14`    | —                   | Identifier (internal)          |
| `N_ANON_FUNCT = 15` | —               | Anonymous function (internal)  |
| `N_BIGNUM = 16`| —                   | Big integer (internal)         |

Aliases: `N_BOOLEAN = N_TRUE`, `N_QUOTATION = N_LIST`.

### `N_OP` Constants

The runtime also uses `N_OP` (opcode, stored in `Node.Val`) internally during
parsing and `exeterm`.  These are NOT values on the stack.

## Execution Model

The machine has two stacks:

1. **Value Stack (`stk`)** — holds program data (integers, lists, strings, etc.)
2. **Program Stack (`pgm`)** — holds the current program to execute

Execution loop (`joy.go:46`):

```
while pgm is not empty:
    pop node from pgm
    if node is a quotation or passive value:
        push node onto stk
    else if node is an opcode:
        call the corresponding primitive function
```

Primitives consume arguments from `stk` and push results back.  Combinators
(like `i`, `dip`, `map`, `step`, `fold`, `linrec`, `genrec`) push program
material onto `pgm` for subsequent execution.

### Quotations and Combinators

A quotation `[...]` is a **passive** list value.  When pushed onto the stack,
it is not executed.  Combinators take quotations from the stack and execute
them:

```
[1 2 3] [dup *] map   →   [1 4 9]
```

`map` pops the program `[dup *]` and the list, iterates over each element,
applies `dup *` to each, and collects results.

## Parser

The scanner/parser (`parse.go`) reads Joy source and builds a linked list of
`Node` values (the parse tree).  Key entry points:

- `lexer(file)` — tokenizer (lines 30–90)
- `readFactor()` — parse a single factor (number, string, symbol, quotation, set, map, char, module)
- `symbol()` — parse a sequence of non-whitespace characters into a symbol, string, or float
- `readProgram()` — parse an entire file

### Module Field Access

Module-qualified field access (e.g. `mymod : fieldname`) is handled in
`readFactor()` (line 101).  After reading a symbol, if the next token is `:`,
the parser reads the field name and creates a chain: `mymod -> MODULE -> fieldname`.
The while loop handles chained access like `a : b : c`.

## Symbol Table and Definitions

The symbol table stores operator definitions in a linked list.  Key operations:

- `def()` — define a new symbol (`parse.go:200`): redefines existing symbols to avoid duplicates
- `lookup()` — find a symbol in the table (`parse.go:215`)
- `undeferror()` — set the undefined-symbol error flag (`parse.go:110`)

Symbols defined with `DEFINE` or `LIBDEF` are stored as `N_ID` nodes with the
quoted program as their `Fun` pointer.

## Includes and Library Loading

- `include` — parse and execute another Joy file inline
- `libload` — search the library path for a file to include
- Search path: `.:./lib:$HOME/.joy/lib:/usr/lib/joy` (overridable via `JOYLIB`)
- User library: `usrlib.joy` loaded on startup from search path

## Modules

Modules provide namespace isolation:

```
MODULE mymod
    PRIVATE
        5 => secret;
    PUBLIC
        getsecret => secret;
END
```

Modules create `N_MODULE` entries in the symbol table with separate public and
private field tables.  `HIDE`/`IN`/`END` scoping is also supported.

## Error Handling

Errors in primitives use `ec.Out`, `ec.Term`, or `panic`/`recover`:

- `ec.Out = stderr` — used for error messages
- `ec.Term = true` — set when a terminal error occurs
- Go `panic`/`recover` — used in `exeterm` to catch errors and continue
- The `saverecover` mechanism saves/restores state for error recovery in combinators

## I/O

- `put` / `puts` — output values
- `get` — read a value from stdin
- `fopen` / `fclose` / `fread` / `fwrite` — file operations
- `readchars` / `writeschars` — character I/O
