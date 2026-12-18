# Roadmap

Joy stays concatenative and dynamically checked. Type guards and promises are runtime behavior, in the same family as `ifte` and `infra`. They are not a static type system. The editor work is a channel a SLIME-like client could use, not an editor plugin inside goy.

Nothing in this file is implemented yet. The order at the bottom is the sequence to build it in.

## Decisions

- **Slim startup is the default.** A bare `goy` still loads `usrlib.joy` when the library path finds it. That file is the user's. The stock `usrlib` does not load `inilib` or `agglib`, and it does not define the classic `set*` names. `autoput` stays on so a REPL still prints, via the option. The user turns the rest back on from `usrlib`, including the joy1 library below, or leaves it out.
- **joy1 compatibility is a library.** `-L joy1` restores today's flat prelude: `inilib`, `agglib`, the classic `set*` names, and the banners the canonical goldens expect. The same load belongs in `usrlib` for someone who wants it on every run. `-L` already exists. The canonical runner passes `-L joy1` itself, so the suite does not depend on what a personal `usrlib` contains.
- **One module level, not a package tree.** `math.sqrt`, `io.fopen`. `MODULE`, `PRIVATE`, and `PUBLIC` are the mechanism. No nested package names.
- **`task.result` pushes one list,** the routine's final data stack, and consumes the promise. Same idea as `infra`. The caller uses `first` or `unstack` for a single value.
- **The concurrency words live in a builtin `task` module:** `task.do`, `task.isfinished`, `task.result`. `do` is too good a name to spend in the global table. The module is present at slim startup. `-L joy1` does not copy those names into the global table, because joy1 never had them.

## What stays global

The words a short script should not have to qualify or shadow:

- Stack and control that library Joy is written in: `dup`, `swap`, `pop`, the `roll*` family, `choice`, `i`, `dip`, `ifte`, `branch`, `while`, `cons`, `first`, `rest`, `swons`.
- Integer arithmetic, comparisons, and the boolean words.
- `include` and `setopt` / `getopt`.

`task` is a builtin module, so those three names are `task.do`, `task.isfinished`, and `task.result`. They are not copied into the global table.

`DEFINE`, `MODULE`, `HIDE`, `PRIVATE`, and `PUBLIC` stay syntax, not values. Everything else (trig, time, files, `system`, `help`, the terminal and debugger libraries) moves into a one-level module or is loaded on purpose. The joy1 library re-exports the old global names, so existing scripts do not change when they pass `-L joy1`.

## Docstrings

Primitives already carry two help strings on each optable entry, and `helpdetail` prints them. A user word only prints its body.

Add an optional string between the name and `==`. `definition` does not accept that today:

```joy
DEFINE
  square  "n -> n squared"  == dup * ;
```

Store it on the symbol-table entry. `helpdetail` prints it, then the body. A definition with no string is unchanged. Filling in the empty primitive blurbs is separate, later editing.

## Types and polymorphic definitions

`UserType` and `EC.Types` in `goy/src/state.go` are an empty registry. `invokeUser` is the place guards will run. A user type is a new value tag, not a plain list, so a point is not equal to `[x y]`. `DECLARETYPE` adds a predicate and a constructor. Representation stays private to the type's module.

Guards are extra clauses on one name, checked at call time against the top of the stack. Stack diagrams put the top on the right, and the guard is written the same way (the top is the last name):

```joy
DEFINE
  [integer integer] add == + ;
  [point point]     add == (* point add *) ;
  add == (* default if no guard matches *) ;
```

The first matching clause wins. An unguarded clause is the default. A later guarded `DEFINE` for the same name adds a clause. A later unguarded `DEFINE` replaces the whole word, which is what redefinition does now. Builtin predicates (`integer`, `list`, and the rest) and user-type predicates are the only guards in the first version. This is Common Lisp generic-function dispatch, not compile-time checking.

## Promises

`[fn] task.do` copies `fn` onto a new execution context with an empty data stack and runs it on a goroutine. The context is already passed explicitly, with a note in `state.go` that this was for later goroutines. The quotation is copied so the routine does not share a mutable node spine with the caller. Field access is the existing `module.field` parse, so the quotation is already on the stack when `task.do` runs.

- `task.isfinished` leaves the promise and pushes a boolean (`P -> P B`), the same pattern as `feof`.
- `task.result` blocks, consumes the promise, and pushes the final data stack as one list.
- A panic in the routine fails the promise. `task.result` then raises a normal runtime error, and does not kill the process.

## Debugger depth breaks

A bad `linrec`, `tailrec`, `binrec`, `genrec`, `condlinrec`, `condnestrec`, or `while` never returns to the hook. The predicate and the step are Joy, and those factors do step while the hook is armed, but the repetition itself is a Go loop or a Go call inside the primitive. `linrec` and `tailrec` loop. `binrec` recurs through `binrecaux`. The stepper cannot stop the primitive from outside.

When `updateExecPath` selects the debug interpreter, it also installs checked procs for those names. When the hook is cleared, it puts the fast procs back. The fast procs are what a normal run calls. The checked procs are the same operators with a per-activation depth.

Each entry into the operator starts at depth 0. Each recursive step (another `R1`, another `binrecaux`, another `while` body) increments it. The default ceiling is 1000, readable and settable with `setopt` / `getopt` as `"debugdepth"`. At the ceiling the checked proc stops once: it runs the hook with the force-stop flag set and a message naming the operator and the depth, leaving the data stack as it is at that step. `s` or `c` continues that activation and raises its ceiling, so continue does not break again on the next iteration. A later activation still counts from zero. Disabling the debugger mid-loop leaves the checked proc on the call already running. The next top-level call uses the fast proc.

`primrec`, `treerec`, `treegenrec`, and `treestep` are bounded by a value or a tree, so they are not in this swap. A bad `binrec` split is, because the split is what feeds the next call.

## REPL

The stdin loop is already a REPL. An editor needs answers the process can give: the docstring, and the definition location, which is already stored on the symbol entry. First add words for those. A structured channel for an editor (evaluate, complete, doc, jump to source) comes after those words exist. That channel is the SLIME-shaped piece. An editor plugin is not part of goy.

## Order

1. **Debugger depth breaks.** They only change the procs installed while the hook is armed, and they do not depend on the prelude.
2. **Slim default and the joy1 library.** Type predicates and constructors are then born in the small core, and `task` is born as a module, instead of being moved later.
3. **Docstrings.** Independent of the prelude, and in place before the new words so those words can carry docs.
4. **`DECLARETYPE` and guards.**
5. **Promises** (`task.do`, `task.isfinished`, `task.result`).
6. **REPL queries, then the editor channel.**

The canonical suite keeps using `-L joy1` and stays the compatibility check. `loading` remains a known golden mismatch until that prelude's `help` listing is frozen on purpose.
