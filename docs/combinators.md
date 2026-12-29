# Combinator cookbook

A combinator takes quotations and runs them. The quotations are ordinary Joy programs. The combinator decides how many times to run them, what stays on the stack while they run, and what happens to the stack afterward.

Stack diagrams put the top on the right. `X [P] unary` means X is under the quotation. Examples assume `autoput` is off, and a following `.` or `putln` prints the top. `stack` prints the whole stack as a list whose first element is the former top.

The catalog of names and stack effects is in [primitives.md](primitives.md). This page is about when to reach for each one.

At slim startup, `i`, `dip`, `ifte`, `branch`, and `while` are global. The other combinators on this page are in `comb`: `comb.map`, `comb.unary`, `comb.linrec`. `-L joy1` restores the bare names used in the examples below.

## Choosing a combinator

Start from the shape of the work.

- Run a quotation once, and let it see the current stack: `i`. Use `x` when the quotation itself must still be on the stack while it runs.
- Hide one value, run a quotation on the rest, then put the value back: `dip`.
- Run a quotation and keep one result, discarding whatever else it left: `unary`, `binary`, `ternary`, or `nullary`, according to how many arguments belong to the call.
- Run the same quotation on each of several values: `unary2`, `unary3`, `unary4`.
- Run two quotations on the same value: `cleave`. Run one setup quotation, then collect a result from each of several quotations: `construct`.
- Treat a list as a stack for one quotation: `infra`.
- Walk an aggregate: `map` to collect results, `step` to run a quotation for its effect, `fold` to combine into one value, `filter` or `split` to keep members, `some` or `all` to ask a yes-or-no question.
- Choose a branch: `ifte` when the test is a quotation, `branch` when the boolean is already on the stack, `cond` for several quoted tests, `case` for a literal match, `opcase` for a type match, `ifinteger` and the other `if*` words for one type test that leaves the value in place.
- Repeat: `times` for a known count, `while` for a test, `primrec` when the count comes from an integer or an aggregate and each step combines the next member.
- Recurse: `tailrec` when nothing happens after the recursive call, `linrec` when something happens after it, `binrec` when the problem splits in two, `genrec` when the recursive call is an ordinary quotation that the combining step can invoke, `condlinrec` or `condnestrec` when several tests choose the recursive shape, and the `tree*` words when the value is a tree.

A quotation used as a test does not keep its stack changes. `ifte`, `while`, `linrec`, `tailrec`, `binrec`, `genrec`, `cond`, `condlinrec`, and `condnestrec` run the test, look at the top, and put the stack back before the next quotation runs. The body quotations do keep their changes.

Truthiness: `false`, `0`, `0.0`, the empty list, and the empty set are false. A non-empty list or set is true. Every string is true, including `""`.

## Running a quotation

### `i`

`[P] -> ...`

`i` pops the quotation and runs it. `[P] i` does the same thing as writing `P` in the program. Use `i` when the quotation is already on the stack: it came from `body`, from `opcase`, or from a combinator that pushed a continuation.

```joy
[1 2 +] i.          (* 3 *)
```

```joy
5 [10 +] i.         (* 15 *)
```

### `x`

`[P] -> ... [P]`

`x` runs the quotation and leaves the quotation on the stack. While `P` runs, that quotation is the top item, so `P` sees it. Use `x` when the quotation has to stay available, usually so the body can call itself. Use `i` when the quotation should be gone before the body runs.

```joy
[1 2 +] x.          (* leaves 3, with [1 2 +] still on top *)
```

```joy
10 [pop dup *] x.   (* 100. pop removes the quotation that x left *)
```

## Saving a value

### `dip`

`X [P] -> ... X`

`dip` removes `X` and the quotation, runs `P` on the stack underneath, then pushes `X` back on top. `P` cannot see `X`. Use `dip` to work on the value under the top and keep the top. `dupd`, `swapd`, and the other `*d` words are this pattern with one stack word.

```joy
2 3 'A [+] dip.     (* leaves 5, with 'A on top *)
```

```joy
6 10 [1 +] dip.     (* leaves 7, with 10 on top *)
```

`5 [dup *] dip` fails when the stack under `5` is empty, because `dup` runs while `5` is hidden.

## Applying a quotation and keeping a result

`unary`, `binary`, `ternary`, and `nullary` run a quotation and then keep only the top result. Values under the arguments are restored, so extra results and leftover arguments disappear. The quotation can still read and change the stack under the arguments while it runs; those changes are discarded when the combinator finishes.

### `app1`

`X [P] -> ...`

`app1` checks that `X` is present, pops the quotation, and runs `P` with `X` still on the stack. Nothing is restored. When `P` consumes `X` and leaves one result, `app1` and `unary` agree. When `P` leaves `X` in place, `app1` leaves it there and `unary` does not.

```joy
5 [dup *] app1.     (* 25 *)
```

```joy
5 [10] app1.        (* leaves 5, with 10 on top *)
```

Use `i` when there is no separate argument to check. Use `unary` when the call must leave exactly one result in place of `X`.

### `unary`

`X [P] -> R`

`unary` runs `P` with `X` available, then replaces `X` and everything `P` left with the single top result. Use `unary` when a quotation is a function of one value and the caller wants one answer.

```joy
5 [dup *] unary.    (* 25 *)
```

```joy
2 3 [4 +] unary.    (* leaves 2, with 7 on top. 3 is gone *)
```

```joy
5 [10] unary.       (* 10. The 5 is replaced even though [10] never used it *)
```

### `binary`

`X Y [P] -> R`

Same rule for two arguments. `P` runs with `X` and `Y` on the stack, and only the top result remains.

```joy
2 3 [+] binary.     (* 5 *)
```

```joy
2 3 4 [+] binary.   (* leaves 2, with 7 on top *)
```

### `ternary`

`X Y Z [P] -> R`

Same rule for three arguments.

```joy
2 3 4 [*] ternary.  (* 12. * uses 3 and 4, and the top result is kept *)
```

```joy
2 3 4 [+] ternary.  (* 7. + uses 3 and 4; 2 is consumed by ternary *)
```

### `nullary`

`[P] -> R`

`nullary` runs `P` on the current stack, then pushes the top result back onto the stack as it was before `P`. The stack under the quotation is unchanged, and one result is added. Use `nullary` to sample a result without committing the quotation's stack changes.

```joy
2 3 [+] nullary.    (* leaves 2 and 3, with 5 on top *)
```

```joy
[1 2 3] [size] nullary.
(* leaves the list, with 3 on top *)
```

## Several values, or several quotations

### `unary2`, `unary3`, `unary4`

`X Y [P] -> R S`
`X Y Z [P] -> R S T`
`W X Y Z [P] -> ...`

Each of these runs `P` once per argument. For each run, that argument is placed on the stack that was under the whole group, `P` runs, and the top result is kept. The results are pushed in the original order, so the result for the former top ends on top. While `P` runs on one argument, the other arguments in the group are hidden. The stack under the group is visible.

Use these to apply one quotation to two, three, or four values and keep every answer. `cleave` is the other direction: two quotations, one value.

```joy
2 3 [dup *] unary2.     (* leaves 4, with 9 on top *)
```

```joy
2 3 4 [dup *] unary3.   (* leaves 4 and 9, with 16 on top *)
```

`app2`, `app3`, and `app4` are the same operations as `unary2`, `unary3`, and `unary4`.

### `cleave`

`X [P] [Q] -> R S`

`cleave` runs `P` on `X`, keeps the top result, runs `Q` on the same `X`, keeps that top result, and leaves the first result under the second. `X` is gone. Use `cleave` when one value feeds two computations.

```joy
5 [dup *] [succ] cleave.    (* leaves 25, with 6 on top *)
```

```joy
[1 2 3 4] [0 [+] fold] [size] cleave.
(* leaves 10, with 4 on top *)
```

### `construct`

`[P] [[P1] [P2] ..] -> R1 R2 ..`

`construct` saves the stack, runs `P`, then runs each `Pi` on the stack that `P` left. From each run it keeps the top result. Those results are pushed onto the saved stack, so the original stack is still there and the last result is on top. Each `Pi` must leave a value. Use `construct` when one setup feeds several questions. `cleave` is the two-quotation case that also consumes the value.

```joy
2 3 [+] [[dup] [succ]] construct.
(* leaves 2 and 3, then 5, then 6 *)
```

```joy
[1 2 3] [dup] [[first] [rest] [size]] construct.
(* leaves the list, then 1, then [2 3], then 3 *)
```

## `app11` and `app12`

### `app11`

`X Y [P] -> R`

`app11` runs `P` the way `app1` does, then drops the item that sits under the top result. Use it only when that deletion is the point. `unary` is the usual way to apply a quotation to one value and keep one result.

```joy
1 2 3 4 [5 +] app11.
(* leaves 1 and 2, with 9 on top. 3 was dropped *)
```

### `app12`

`X Y Z [P] -> R S`

`app12` runs `unary2` on `Y` and `Z`, then drops `X`. Use `unary2` when `X` should stay.

```joy
1 2 3 4 [5 +] app12.
(* leaves 1, then 8, with 9 on top. 2 was dropped *)
```

## Inside a list

### `infra`

`L [P] -> L`

`infra` takes the list apart as a stack, runs `P` once, and gathers the resulting stack back into a list. The first element of the list is the top of that inner stack. The top of the inner stack becomes the first element of the result. The stack under the list is hidden while `P` runs. Use `infra` to run ordinary stack words on the members of a list without writing a walk. Use `map` when the same quotation should run once per member.

```joy
[1 2 3] [+] infra.      (* [3 3]. 1 and 2 were the top two items *)
```

```joy
[1 2 3] [dup +] infra.  (* [2 2 3]. dup + doubled the first element *)
```

```joy
[1 2 3] [pop pop] infra. (* [3] *)
```

## Walking an aggregate

`map` and `step` accept a list, a string, or a set. `fold`, `filter`, `split`, `some`, and `all` accept a list. On a string, `step` and `map` see characters. On a set, they see the integer members.

While a member quotation runs, the stack under the aggregate is visible. `map` consumes the aggregate and the quotation, and leaves the result on the stack that was under them.

### `map`

`A [P] -> A`

`map` runs `P` once per member, with that member on top, and collects the top result of each run into an aggregate of the same type. Use `map` to transform every member. Use `step` when the quotation is there for its effect, such as printing. Use `fold` when the members should become one value.

```joy
[1 2 3] [dup *] map.    (* [1 4 9] *)
```

```joy
"abc" [succ] map stack.
(* ["bcd"] *)
```

On a string, `map` always leaves a string of the same length. Each run of `P` contributes one character: the numeric value on top of the stack is stored as that character. `"abc" [ord] map` is still `"abc"`, because `ord` leaves the same code the character already had. To collect those codes as a list, convert the string to a list of characters first:

```joy
"abc" strtolist [ord] map.    (* [97 98 99] *)
```

On a set, each run of `P` contributes one member: the numeric value on top of the stack, taken modulo 32. `{1 3} [succ] map` leaves `{2 4}`. `{1 3} [pop 'A] map` leaves `{1}`, because `'A` has code 65.

### `step`

`A [P] -> ...`

`step` pushes each member and runs `P`. It collects nothing. Whatever `P` leaves stays on the stack. Use `step` for printing, or for a fold written by hand.

```joy
[1 2 3] [put] step.     (* prints 1 2 3 *)
```

```joy
0 [1 2 3 4] [+] step.   (* 10 *)
```

### `fold`

`A V [P] -> V`

`fold` starts with the accumulator `V`. For each member it pushes the member on top of the accumulator and runs `P`. `P` sees the accumulator underneath the member. Use `fold` to reduce a list to one value. The quotation has to leave the next accumulator on top.

```joy
[1 2 3 4] 0 [+] fold.   (* 10 *)
```

```joy
[1 2 3] 1 [*] fold.     (* 6 *)
```

```joy
[1 2 3] 0 [swap -] fold. (* 2. swap makes the subtraction left to right *)
```

### `filter`

`A [P] -> A`

`filter` runs `P` on each member and keeps the member when the top result is anything other than boolean `false`. Integer `0` is kept. After the test, `filter` drops only that top result, so the predicate should consume the member. Use `filter` to keep a sublist. Write a predicate that leaves `true` or `false`, such as `[2 rem 0 =]`, so the test matches ordinary truthiness.

```joy
[1 2 3 4 5] [3 >] filter.       (* [4 5] *)
```

```joy
[1 2 3 4] [2 rem 0 =] filter.   (* [2 4] *)
```

```joy
[1 2 3 4] [2 rem] filter.       (* [1 2 3 4]. rem leaves 0 or 1, and 0 is kept *)
```

### `split`

`A [P] -> A1 A2`

`split` uses the same test as `filter`. Members that pass become `A1`. Members that fail become `A2`. `A2` is left on top. Use `split` when both halves are needed. The quicksort in the examples below uses that pair.

```joy
[1 2 3 4 5] [3 >] split.
(* leaves [4 5], with [1 2 3] on top *)
```

### `some`

`A [P] -> B`

`some` runs `P` on members until one result is true, then leaves `true`. If every result is false, it leaves `false`. The empty list leaves `false`. `some` uses ordinary truthiness, so a result of `0` counts as false. It stops at the first true result. After the test it drops only the top result, so a predicate should consume the member and leave one boolean.

```joy
[1 2 3] [2 >] some.     (* true *)
```

```joy
[] [0 >] some.          (* false *)
```

```joy
[0 0 1] [0 >] some.     (* true *)
```

### `all`

`A [P] -> B`

`all` runs `P` until one result is false, then leaves `false`. If every result is true, it leaves `true`. The empty list leaves `true`.

```joy
[1 2 3] [0 >] all.      (* true *)
```

```joy
[] [0 >] all.           (* true *)
```

```joy
[1 2 0] [0 >] all.      (* false *)
```

## Choosing a branch

### `ifte`

`[B] [T] [E] -> ...`

`ifte` runs `B`, restores the stack, and runs `T` or `E` according to the test. The test can inspect the stack. The chosen branch sees the stack as it was before the test. Use `ifte` when the decision is a quotation. Use `branch` when the boolean is already on the stack.

```joy
'b ['a >=] [32 -] [] ifte.     (* 'B. The else branch is empty *)
```

```joy
5 [dup 4 >] [pop "big"] [pop "small"] ifte.   (* "big" *)
```

### `branch`

`B [T] [F] -> ...`

`branch` consumes the boolean and both quotations, then runs one of them.

```joy
3 4 < ["less"] ["not"] branch.    (* "less" *)
```

```joy
5 4 < ["less"] ["not"] branch.    (* "not" *)
```

### `cond`

`[[ [B1] ... ] [ [B2] ... ] ... [D] ] -> ...`

Each clause except the last begins with a test. `cond` runs the test, restores the stack, and on the first true test runs the rest of that clause. The last clause is the default and runs when every test fails. Use `cond` for a chain of quoted tests. Use `ifte` when there is one test and two branches.

```joy
0 [[[dup 0 <] pop "neg"]
   [[dup 0 =] pop "zero"]
   [pop "pos"]] cond.            (* "zero" *)
```

```joy
4 [[[dup 0 <] pop "neg"]
   [[dup 0 =] pop "zero"]
   [pop "pos"]] cond.            (* "pos" *)
```

### `case`

`X [[V1 ...] [V2 ...] ... [D]] -> ...`

`case` compares `X` with the first factor of each clause except the last. On a match it consumes `X` and runs the rest of that clause. The last clause is the default: `X` stays, and the whole default clause runs. Use `case` to branch on a literal value.

```joy
2 [[1 "one"] [2 "two"] [pop "other"]] case.   (* "two" *)
```

```joy
9 [[1 "one"] [2 "two"] [pop "other"]] case.   (* "other" *)
```

### `opcase`

`X [[T1 ...] [T2 ...] ... [D]] -> X [P]`

`opcase` compares the type of `X` with the type of the first factor of each clause. The first factor is a sample value: `0` for an integer, `'z` for a character, `[]` for a list. On a match it pushes the rest of that clause as a quotation. The default pushes the whole default clause. `X` stays, and the quotation is not run. Use `i` to run the quotation `opcase` leaves.

```joy
'a [[0 "int"] ['z "ch"] ["other"]] opcase i.   (* "ch" *)
```

```joy
3 [[0 pop "int"] ['z pop "ch"] [pop "other"]] opcase i.  (* "int" *)
```

### `ifinteger`, `ifchar`, `iffloat`, `iflogical`, `ifstring`, `iflist`, `ifset`, `iffile`

`X [T] [E] -> X ...`

Each of these leaves `X` on the stack and runs `T` or `E` according to the type of `X`. The branch sees `X`. Use one of these when the next step depends on the type and the value is still needed. Use `opcase` when several types each choose a quotation.

```joy
[1 2] [size] [pop 0] iflist.    (* 2 *)
```

```joy
'a [pop "char"] [pop "other"] ifchar.   (* "char" *)
```

## Repeating

### `times`

`I [P] -> ...`

`times` runs `P` exactly `I` times. A count of zero runs `P` zero times. Use `times` when the count is known. Use `while` when a test decides when to stop.

```joy
3 4 [dup +] times.    (* 48. 3 doubled four times *)
```

```joy
7 0 [1 +] times.      (* 7 *)
```

### `while`

`[B] [D] -> ...`

`while` runs `B`, restores the stack, and stops when the test is false. When the test is true it runs `D` and keeps the stack that `D` leaves. Use `while` for a loop whose length is not known in advance. The body has to move the state toward a false test.

```joy
1 [dup 10 <] [dup +] while.    (* 16 *)
```

```joy
48 18 [dup 0 >] [dup rollup rem] while pop.   (* 6. gcd *)
```

### `primrec`

`X [I] [C] -> R`

`primrec` pushes the members of `X`, runs the initial quotation `I`, then runs the combining quotation `C` once per member. For an integer `X`, the members are `X` down to `1`, so `1` is on top when `I` runs. For a list, string, or set, the members are pushed from the first toward the last, so the last member is on top. Use `primrec` when the number of combining steps is the size of a value. Use `fold` when the list and the starting accumulator are already in the `fold` order.

```joy
5 [1] [*] primrec.              (* 120. factorial *)
```

```joy
[10 20 30] [0] [+] primrec.     (* 60 *)
```

```joy
"abc" [""] [cons] primrec.      (* "abc" *)
```

## Recursion

In `linrec`, `tailrec`, `binrec`, and `genrec`, the first quotation is a test. The test is restored away before the terminal quotation or the recursive step runs.

### `tailrec`

`[P] [T] [R] -> ...`

If the test is true, `tailrec` runs `T`. Otherwise it runs `R` and starts again. Nothing is waiting to run after the recursive call. Use `tailrec` when the recursive step finishes the work, often by carrying an accumulator.

```joy
[] [1 2 3] [null] [pop] [uncons [swons] dip] tailrec.
(* [3 2 1] *)
```

```joy
48 18 [dup 0 =] [pop] [dup rollup rem] tailrec.   (* 6 *)
```

### `linrec`

`[P] [T] [R1] [R2] -> ...`

If the test is true, `linrec` runs `T`. Otherwise it runs `R1`, recurses, and then runs `R2`. The `R2` steps run from the inside out, once for each time `R1` ran. Use `linrec` when each step has work to do on the way back, such as `cons` or `concat`. Use `tailrec` when there is no work after the recursive call.

```joy
[1 2 3] [null] [] [uncons] [cons] linrec.    (* [1 2 3] *)
```

```joy
[[1 2] [3] [4 5]] [null] [] [uncons] [concat] linrec.
(* [1 2 3 4 5] *)
```

```joy
[] [1 2 3] [null] [pop] [uncons [swons] dip] [] linrec.
(* [3 2 1] *)
```

### `binrec`

`[P] [T] [R1] [R2] -> ...`

If the test is true, `binrec` runs `T`. Otherwise it runs `R1`, which must leave two values. `binrec` recurses on the lower value, then on the upper value, then runs `R2` to combine the two results. Use `binrec` for a split, such as quicksort. `uncons` and `split` are the usual ways to produce the two halves.

```joy
[3 1 4 1 5] [small] [] [uncons [>] split] [swapd cons concat] binrec.
(* [1 1 3 4 5] *)
```

### `genrec`

`[B] [T] [R1] [R2] -> ...`

If the test is true, `genrec` runs `T`. Otherwise it runs `R1`, pushes a quotation that continues the same recursion, and runs `R2`. `R2` decides when to run that continuation, usually with `i`. Use `genrec` when the combining step needs to call the recursion itself, including more than once. Use `linrec` when the recursion should simply happen, with `R2` afterward.

```joy
5 [null] [pop 1] [dup pred] [i *] genrec.    (* 120 *)
```

```joy
[1 2 3] [null] [pop 0] [rest] [i] genrec.    (* 0. rest walks to the empty list *)
```

### `condlinrec`

`[ [[B] [T]] ... [[T]] ] -> ...`
`[ [[B] [R1] [R2]] ... [[R1] [R2]] ] -> ...`

`condlinrec` is `linrec` with a `cond`-style list of clauses. A clause is either a terminal `[T]` or a recursive pair `[R1] [R2]`. The last clause is the default and has no test. The first true test selects a clause. A terminal clause runs and stops. A recursive clause runs `R1`, recurses, and runs `R2`. Use `condlinrec` when several tests choose among those shapes. `merge` in `seqlib` is this pattern. The words `unswons2` and `unconsd` come from `agglib`.

```joy
[1 3 5] [2 4 6]
[ [[null] [pop]]
  [[pop null] [popd]]
  [[unswons2 <] [unconsd] [cons]]
  [[unswons2 >] [uncons swapd] [cons]]
  [[uncons2] [cons cons]] ]
condlinrec.                     (* [1 2 3 4 5 6] *)
```

### `condnestrec`

`[ [[B] [R1] [R2] ... [Rn]] ... [[R1] [R2] ... [Rn]] ] -> ...`

`condnestrec` chooses a clause the same way. It then runs the clause's quotations in order, with a recursive call between each consecutive pair. A clause with one quotation is terminal. A clause with two quotations is the `linrec` shape. More quotations nest further recursive calls. Use `condnestrec` when one step has to recurse more than once, as Ackermann's function does.

```joy
1 2
[ [[pop null] [popd succ]]
  [[null] [pop pred 1] []]
  [[[dup pred swap] dip pred] [] []] ]
condnestrec.                    (* 4 *)
```

## Trees

A tree is a list whose members are leaves or further lists. A leaf is any value that is not a list. The empty list has no leaves.

### `treestep`

`T [P] -> ...`

`treestep` walks the tree and runs `P` once per leaf, with that leaf on the stack. Use `treestep` for the same jobs as `step`, when the value can contain nested lists.

```joy
[1 [2 3] 4] [put] treestep.     (* prints 1 2 3 4 *)
```

### `treerec`

`T [O] [C] -> ...`

If `T` is a leaf, `treerec` runs `O` with the leaf on the stack. If `T` is a list, `C` runs and is expected to use the recursive call. A common `C` is `[map]`, which applies that recursion across the members. Use `treerec` to rebuild a tree with one quotation for leaves and one for internal nodes.

```joy
[1 [2 3] 4] [dup *] [map] treerec.    (* [1 [4 9] 16] *)
```

```joy
5 [dup *] [map] treerec.              (* 25. A leaf runs the leaf quotation *)
```

### `treegenrec`

`T [O1] [O2] [C] -> ...`

If `T` is a leaf, `treegenrec` runs `O1`. If `T` is a list, it runs `O2` on the tree, then runs `C`, which can invoke the recursion. Use `treegenrec` when an internal node needs its own quotation before the members are walked. `seqlib` uses it to reverse a tree: `O2` is `[reverse]`, and `C` is `[map]`.

```joy
[1 [2 3] 4] [dup *] [] [map] treegenrec.   (* [1 [4 9] 16] *)
```

```joy
"seqlib.joy" include.
[1 [2 3] 4] [] [reverse] [map] treegenrec. (* [4 [3 2] 1] *)
```

## A short recipe list

| Want | Use |
|------|-----|
| Run a quotation that is on the stack | `i` |
| Keep that quotation while it runs | `x` |
| Work under the top | `dip` |
| One argument, one result | `unary` |
| Two arguments, one result | `binary` |
| Sample a result and keep the stack | `nullary` |
| Same quotation, several values | `unary2`, `unary3`, `unary4` |
| Two quotations, one value | `cleave` |
| One setup, several results | `construct` |
| Stack words inside a list | `infra` |
| Transform every member | `map` |
| Do something with every member | `step` |
| Reduce a list to one value | `fold` |
| Keep members that pass a test | `filter` |
| Keep both the passes and the failures | `split` |
| Ask whether any or every member passes | `some`, `all` |
| Quoted test, two branches | `ifte` |
| Boolean already on the stack | `branch` |
| Several quoted tests | `cond` |
| Match a literal | `case` |
| Match a type and get a quotation | `opcase` |
| Repeat a known number of times | `times` |
| Repeat until a test fails | `while` |
| Combine once per member, with an initial value | `primrec` |
| Recurse with no work afterward | `tailrec` |
| Recurse, then finish each step | `linrec` |
| Split in two and combine | `binrec` |
| Hand the recursive call to the combining quotation | `genrec` |
| Several tests, linear recursion | `condlinrec` |
| Several recursive calls in one step | `condnestrec` |
| Visit every leaf | `treestep` |
| Rebuild a tree | `treerec`, `treegenrec` |
