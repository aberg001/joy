# goy architecture

goy is a Go port of joy1. Source is five files in `goy/src/`:

| File | Role |
|------|------|
| `state.go` | `Node`, `Entry`, `EC`, constructors, errors, debug-frame helpers |
| `parse.go` | Scanner, parser, symbol table, `DEFINE` / `HIDE` / `MODULE`, includes |
| `prims.go` | Primitive functions and the optable |
| `namespace.go` | Slim globals, builtin modules, and primitive homes |
| `joy.go` | `main`, flags, the execute loop |

## Values

Every value and every program factor is a `Node`:

```go
type Node struct {
    Op   Operator
    Val  interface{} // int64, float64, string, *Node, *Entry, or a Go func
    Next *Node
    Loc  *SrcPos // set by the parser; nil for values built at runtime
}
```

`Operator` tags include `BOOLEAN_`, `CHAR_`, `INTEGER_`, `SET_`, `STRING_`, `LIST_`, `FLOAT_`, `FILE_`, `USR_`, and `ANON_FUNCT_`. A quotation is a `LIST_` node. A user word on the program is `USR_` and points at an `Entry`.

`Entry` holds a name, an `IsModule` flag, either a `Body` or a `Proc`, an optional `Alias` to a module primitive, the module's public field chain, and `DefLoc`.

## Machine

`EC` is the whole interpreter state: scanner, symbol table and display (for `HIDE` / `MODULE`), and three stacks.

- `Stk` is the data stack.
- `Prog` is the program being executed.
- `Conts` holds continuations.

Combinators keep their scratch in ordinary Go locals. joy1's dump stacks for the garbage collector are gone.

The default executor is `exetermFast`. When a debug hook is installed, `EC.ExecTerm` switches to `exetermDebug`, which runs the hook before each factor. Runs without a hook do not pay for that.

## Options and types

Interpreter flags (`autoput`, `echo`, `undeferror`, `tracegc`, `debug`, `debugdepth`, `debughook`) are set with `sys.setopt` and read with `sys.getopt`. `-O` specs sit in `PendingCLIOptions` until startup includes finish, then apply, so they override `usrlib`. While a debug hook is armed, `debugdepth` is the ceiling for the checked recursive operators. See [debug.md](debug.md).

`EC.Types` is a `map[string]*UserType` reserved for `DECLARETYPE`. Nothing registers a type yet. See [status.md](status.md).

## Startup

`registerOptable` installs the core names as globals and the other primitives as fields of the builtin modules. `joy.go` includes `usrlib.joy` if the library path finds it, then any `-L` libraries, then the script or stdin. The stock `usrlib` sets `autoput` and `undeferror`. `-L joy1` re-exports the old bare names and loads `inilib` and `agglib`. See [libraries.md](libraries.md) and [running.md](running.md).

When the main input is a file, a runtime error or `abort` still lets later terms run. Falling off the end, or `quit`, then exits 1 if that run already aborted, and 0 otherwise. The stdin REPL keeps reading and exits 0. See [running.md](running.md).
