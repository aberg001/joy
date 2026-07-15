# Joy Test Coverage Plan

## Phase 1: Create Test File Stubs

Create stub test files for all operators. Each section has:

```joy
"=== <operator>" putln.
(* to be implemented *)
```

This allows grepping for "to be implemented" to find gaps.

---

### test/canonical/aggs.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== at" putln.
(* to be implemented *)

"=== cons" putln.
(* to be implemented *)

"=== drop" putln.
(* to be implemented *)

"=== first" putln.
(* to be implemented *)

"=== in" putln.
(* to be implemented *)

"=== manual" putln.
(* to be implemented *)

"=== of" putln.
(* to be implemented *)

"=== rest" putln.
(* to be implemented *)

"=== setautoput" putln.
(* to be implemented *)

"=== size" putln.
(* to be implemented *)

"=== swons" putln.
(* to be implemented *)

"=== take" putln.
(* to be implemented *)

"=== uncons" putln.
(* to be implemented *)

"=== unswons" putln.
(* to be implemented *)

```

### test/canonical/arith.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== abs" putln.
(* to be implemented *)

"=== and" putln.
(* to be implemented *)

"=== div" putln.
(* to be implemented *)

"=== integer" putln.
(* to be implemented *)

"=== max" putln.
(* to be implemented *)

"=== min" putln.
(* to be implemented *)

"=== neg" putln.
(* to be implemented *)

"=== pred" putln.
(* to be implemented *)

"=== rem" putln.
(* to be implemented *)

"=== sign" putln.
(* to be implemented *)

"=== succ" putln.
(* to be implemented *)

"=== trunc" putln.
(* to be implemented *)

```

### test/canonical/combinators3.joy (NEW FILE)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== app1" putln.
(* to be implemented *)

"=== app11" putln.
(* to be implemented *)

"=== app12" putln.
(* to be implemented *)

"=== app2" putln.
(* to be implemented *)

"=== app3" putln.
(* to be implemented *)

"=== app4" putln.
(* to be implemented *)

"=== binary" putln.
(* to be implemented *)

"=== cleave" putln.
(* to be implemented *)

"=== construct" putln.
(* to be implemented *)

"=== infra" putln.
(* to be implemented *)

"=== nullary" putln.
(* to be implemented *)

"=== ternary" putln.
(* to be implemented *)

"=== unary" putln.
(* to be implemented *)

"=== unary2" putln.
(* to be implemented *)

"=== unary3" putln.
(* to be implemented *)

"=== unary4" putln.
(* to be implemented *)

```

### test/canonical/control.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== branch" putln.
(* to be implemented *)

"=== cond" putln.
(* to be implemented *)

"=== condlinrec" putln.
(* to be implemented *)

"=== condnestrec" putln.
(* to be implemented *)

"=== false" putln.
(* to be implemented *)

"=== i" putln.
(* to be implemented *)

"=== ifte" putln.
(* to be implemented *)

"=== or" putln.
(* to be implemented *)

"=== true" putln.
(* to be implemented *)

"=== while" putln.
(* to be implemented *)

"=== x" putln.
(* to be implemented *)

```

### test/canonical/dispatch.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== all" putln.
(* to be implemented *)

"=== body" putln.
(* to be implemented *)

"=== case" putln.
(* to be implemented *)

"=== concat" putln.
(* to be implemented *)

"=== dip" putln.
(* to be implemented *)

"=== dup" putln.
(* to be implemented *)

"=== format" putln.
(* to be implemented *)

"=== has" putln.
(* to be implemented *)

"=== not" putln.
(* to be implemented *)

"=== opcase" putln.
(* to be implemented *)

"=== pop" putln.
(* to be implemented *)

"=== sqrt" putln.
(* to be implemented *)

"=== stack" putln.
(* to be implemented *)

"=== string" putln.
(* to be implemented *)

"=== swap" putln.
(* to be implemented *)

"=== times" putln.
(* to be implemented *)

```

### test/canonical/fileio.joy (NEW FILE)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== ferror" putln.
(* to be implemented *)

"=== fflush" putln.
(* to be implemented *)

"=== fgetch" putln.
(* to be implemented *)

"=== fgets" putln.
(* to be implemented *)

"=== fput" putln.
(* to be implemented *)

"=== fputch" putln.
(* to be implemented *)

"=== fputchars" putln.
(* to be implemented *)

"=== fputstring" putln.
(* to be implemented *)

"=== fread" putln.
(* to be implemented *)

"=== fremove" putln.
(* to be implemented *)

"=== frename" putln.
(* to be implemented *)

"=== fseek" putln.
(* to be implemented *)

"=== ftell" putln.
(* to be implemented *)

"=== fwrite" putln.
(* to be implemented *)

"=== get" putln.
(* to be implemented *)

```

### test/canonical/higher.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== char" putln.
(* to be implemented *)

"=== chr" putln.
(* to be implemented *)

"=== compare" putln.
(* to be implemented *)

"=== enconcat" putln.
(* to be implemented *)

"=== filter" putln.
(* to be implemented *)

"=== fold" putln.
(* to be implemented *)

"=== list" putln.
(* to be implemented *)

"=== map" putln.
(* to be implemented *)

"=== some" putln.
(* to be implemented *)

"=== split" putln.
(* to be implemented *)

"=== step" putln.
(* to be implemented *)

```

### test/canonical/ifx.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== ifchar" putln.
(* to be implemented *)

"=== iffile" putln.
(* to be implemented *)

"=== iffloat" putln.
(* to be implemented *)

"=== ifinteger" putln.
(* to be implemented *)

"=== iflist" putln.
(* to be implemented *)

"=== iflogical" putln.
(* to be implemented *)

"=== ifset" putln.
(* to be implemented *)

"=== ifstring" putln.
(* to be implemented *)

"=== stdin" putln.
(* to be implemented *)

```

### test/canonical/introspect.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== file" putln.
(* to be implemented *)

"=== float" putln.
(* to be implemented *)

"=== intern" putln.
(* to be implemented *)

"=== name" putln.
(* to be implemented *)

"=== set" putln.
(* to be implemented *)

"=== user" putln.
(* to be implemented *)

```

### test/canonical/io.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== fclose" putln.
(* to be implemented *)

"=== feof" putln.
(* to be implemented *)

"=== fopen" putln.
(* to be implemented *)

"=== null" putln.
(* to be implemented *)

"=== put" putln.
(* to be implemented *)

"=== putch" putln.
(* to be implemented *)

"=== putchars" putln.
(* to be implemented *)

```

### test/canonical/loading.joy (NEW FILE)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== echo" putln.
(* to be implemented *)

"=== help" putln.
(* to be implemented *)

"=== helpdetail" putln.
(* to be implemented *)

"=== include" putln.
(* to be implemented *)

"=== setecho" putln.
(* to be implemented *)

"=== setundeferror" putln.
(* to be implemented *)

"=== undeferror" putln.
(* to be implemented *)

"=== undefs" putln.
(* to be implemented *)

```

### test/canonical/logicals.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== xor" putln.
(* to be implemented *)

```

### test/canonical/math2.joy (NEW FILE)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== acos" putln.
(* to be implemented *)

"=== asin" putln.
(* to be implemented *)

"=== atan" putln.
(* to be implemented *)

"=== atan2" putln.
(* to be implemented *)

"=== ceil" putln.
(* to be implemented *)

"=== cos" putln.
(* to be implemented *)

"=== cosh" putln.
(* to be implemented *)

"=== exp" putln.
(* to be implemented *)

"=== floor" putln.
(* to be implemented *)

"=== frexp" putln.
(* to be implemented *)

"=== ldexp" putln.
(* to be implemented *)

"=== log" putln.
(* to be implemented *)

"=== log10" putln.
(* to be implemented *)

"=== modf" putln.
(* to be implemented *)

"=== pow" putln.
(* to be implemented *)

"=== rand" putln.
(* to be implemented *)

"=== sin" putln.
(* to be implemented *)

"=== sinh" putln.
(* to be implemented *)

"=== srand" putln.
(* to be implemented *)

"=== tan" putln.
(* to be implemented *)

"=== tanh" putln.
(* to be implemented *)

```

### test/canonical/misc.joy (NEW FILE)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== autoput" putln.
(* to be implemented *)

"=== formatf" putln.
(* to be implemented *)

"=== maxint" putln.
(* to be implemented *)

"=== stderr" putln.
(* to be implemented *)

"=== unstack" putln.
(* to be implemented *)

```

### test/canonical/preds.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== equal" putln.
(* to be implemented *)

```

### test/canonical/recursion.joy (NEW FILE)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== binrec" putln.
(* to be implemented *)

"=== genrec" putln.
(* to be implemented *)

"=== linrec" putln.
(* to be implemented *)

"=== primrec" putln.
(* to be implemented *)

"=== tailrec" putln.
(* to be implemented *)

"=== treegenrec" putln.
(* to be implemented *)

"=== treerec" putln.
(* to be implemented *)

"=== treestep" putln.
(* to be implemented *)

```

### test/canonical/sets.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== setsize" putln.
(* to be implemented *)

```

### test/canonical/stack.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== choice" putln.
(* to be implemented *)

"=== conts" putln.
(* to be implemented *)

"=== dupd" putln.
(* to be implemented *)

"=== id" putln.
(* to be implemented *)

"=== popd" putln.
(* to be implemented *)

"=== rolldown" putln.
(* to be implemented *)

"=== rolldownd" putln.
(* to be implemented *)

"=== rollup" putln.
(* to be implemented *)

"=== rollupd" putln.
(* to be implemented *)

"=== rotate" putln.
(* to be implemented *)

"=== rotated" putln.
(* to be implemented *)

"=== swapd" putln.
(* to be implemented *)

```

### test/canonical/strings.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== ord" putln.
(* to be implemented *)

"=== strtod" putln.
(* to be implemented *)

"=== strtol" putln.
(* to be implemented *)

```

### test/canonical/system.joy (NEW FILE)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== abort" putln.
(* to be implemented *)

"=== argc" putln.
(* to be implemented *)

"=== argv" putln.
(* to be implemented *)

"=== clock" putln.
(* to be implemented *)

"=== gc" putln.
(* to be implemented *)

"=== getenv" putln.
(* to be implemented *)

"=== gmtime" putln.
(* to be implemented *)

"=== localtime" putln.
(* to be implemented *)

"=== mktime" putln.
(* to be implemented *)

"=== quit" putln.
(* to be implemented *)

"=== strftime" putln.
(* to be implemented *)

"=== system" putln.
(* to be implemented *)

"=== time" putln.
(* to be implemented *)

```

### test/canonical/typepreds.joy (EXISTING - add missing operators)

```joy
0 setautoput.

DEFINE dumpstack == stack [stack size [pop] times] dip putln.

"=== leaf" putln.
(* to be implemented *)

"=== logical" putln.
(* to be implemented *)

"=== small" putln.
(* to be implemented *)

"=== stdout" putln.
(* to be implemented *)

```


---

## Phase 2 Onwards: Implement Tests

After all stubs are created, implement each test systematically.

## Complete Operator Coverage Table

| Operator | Test File | Status |
|----------|-----------|--------|
| abort | system.joy | ❌ TODO |
| abs | arith.joy | ✅ COVERED |
| acos | math2.joy | ❌ TODO |
| all | combinators2.joy | ✅ COVERED |
| and | arith.joy | ✅ COVERED |
| app1 | combinators3.joy | ❌ TODO |
| app11 | combinators3.joy | ❌ TODO |
| app12 | combinators3.joy | ❌ TODO |
| app2 | combinators3.joy | ❌ TODO |
| app3 | combinators3.joy | ❌ TODO |
| app4 | combinators3.joy | ❌ TODO |
| argc | system.joy | ❌ TODO |
| argv | system.joy | ❌ TODO |
| asin | math2.joy | ❌ TODO |
| at | aggs.joy | ✅ COVERED |
| atan | math2.joy | ❌ TODO |
| atan2 | math2.joy | ❌ TODO |
| autoput | misc.joy | ❌ TODO |
| binary | combinators.joy | ✅ COVERED |
| binrec | recursion.joy | ❌ TODO |
| body | dispatch.joy | ✅ COVERED |
| branch | control.joy | ✅ COVERED |
| case | dispatch.joy | ✅ COVERED |
| ceil | math2.joy | ❌ TODO |
| char | higher.joy | ✅ COVERED |
| choice | stack.joy | ❌ TODO |
| chr | higher.joy | ✅ COVERED |
| cleave | combinators2.joy | ✅ COVERED |
| clock | system.joy | ❌ TODO |
| compare | higher.joy | ❌ TODO |
| concat | dispatch.joy | ✅ COVERED |
| cond | control.joy | ✅ COVERED |
| condlinrec | control.joy | ❌ TODO |
| condnestrec | control.joy | ❌ TODO |
| cons | aggs.joy | ✅ COVERED |
| construct | combinators3.joy | ❌ TODO |
| conts | stack.joy | ❌ TODO |
| cos | math2.joy | ❌ TODO |
| cosh | math2.joy | ❌ TODO |
| dip | combinators.joy | ✅ COVERED |
| div | arith.joy | ✅ COVERED |
| drop | aggs.joy | ✅ COVERED |
| dup | combinators.joy | ✅ COVERED |
| dupd | stack.joy | ✅ COVERED |
| echo | loading.joy | ❌ TODO |
| enconcat | higher.joy | ❌ TODO |
| equal | preds.joy | ✅ COVERED |
| exp | math2.joy | ❌ TODO |
| false | control.joy | ✅ COVERED |
| fclose | io.joy | ✅ COVERED |
| feof | io.joy | ✅ COVERED |
| ferror | fileio.joy | ❌ TODO |
| fflush | fileio.joy | ❌ TODO |
| fgetch | fileio.joy | ❌ TODO |
| fgets | fileio.joy | ❌ TODO |
| file | introspect.joy | ✅ COVERED |
| filter | higher.joy | ✅ COVERED |
| first | aggs.joy | ✅ COVERED |
| float | introspect.joy | ✅ COVERED |
| floor | math2.joy | ❌ TODO |
| fold | higher.joy | ✅ COVERED |
| fopen | io.joy | ✅ COVERED |
| format | dispatch.joy | ✅ COVERED |
| formatf | misc.joy | ❌ TODO |
| fput | fileio.joy | ❌ TODO |
| fputch | fileio.joy | ❌ TODO |
| fputchars | fileio.joy | ❌ TODO |
| fputstring | fileio.joy | ❌ TODO |
| fread | fileio.joy | ❌ TODO |
| fremove | fileio.joy | ❌ TODO |
| frename | fileio.joy | ❌ TODO |
| frexp | math2.joy | ❌ TODO |
| fseek | fileio.joy | ❌ TODO |
| ftell | fileio.joy | ❌ TODO |
| fwrite | fileio.joy | ❌ TODO |
| gc | system.joy | ❌ TODO |
| genrec | recursion.joy | ❌ TODO |
| get | fileio.joy | ❌ TODO |
| getenv | system.joy | ❌ TODO |
| gmtime | system.joy | ❌ TODO |
| has | dispatch.joy | ✅ COVERED |
| help | loading.joy | ❌ TODO |
| helpdetail | loading.joy | ❌ TODO |
| i | control.joy | ❌ TODO |
| id | combinators.joy | ✅ COVERED |
| ifchar | ifx.joy | ✅ COVERED |
| iffile | ifx.joy | ✅ COVERED |
| iffloat | ifx.joy | ✅ COVERED |
| ifinteger | ifx.joy | ✅ COVERED |
| iflist | ifx.joy | ✅ COVERED |
| iflogical | ifx.joy | ✅ COVERED |
| ifset | ifx.joy | ✅ COVERED |
| ifstring | ifx.joy | ✅ COVERED |
| ifte | control.joy | ✅ COVERED |
| in | aggs.joy | ✅ COVERED |
| include | loading.joy | ❌ TODO |
| infra | combinators3.joy | ❌ TODO |
| integer | arith.joy | ✅ COVERED |
| intern | introspect.joy | ✅ COVERED |
| ldexp | math2.joy | ❌ TODO |
| leaf | typepreds.joy | ✅ COVERED |
| linrec | recursion.joy | ❌ TODO |
| list | higher.joy | ✅ COVERED |
| localtime | system.joy | ❌ TODO |
| log | math2.joy | ❌ TODO |
| log10 | math2.joy | ❌ TODO |
| logical | typepreds.joy | ✅ COVERED |
| manual | aggs.joy | ✅ COVERED |
| map | higher.joy | ✅ COVERED |
| max | arith.joy | ✅ COVERED |
| maxint | misc.joy | ❌ TODO |
| min | arith.joy | ✅ COVERED |
| mktime | system.joy | ❌ TODO |
| modf | math2.joy | ❌ TODO |
| name | introspect.joy | ✅ COVERED |
| neg | arith.joy | ✅ COVERED |
| not | combinators.joy | ✅ COVERED |
| null | io.joy | ✅ COVERED |
| nullary | combinators3.joy | ❌ TODO |
| of | aggs.joy | ✅ COVERED |
| opcase | dispatch.joy | ✅ COVERED |
| or | control.joy | ✅ COVERED |
| ord | strings.joy | ✅ COVERED |
| pop | combinators.joy | ✅ COVERED |
| popd | stack.joy | ✅ COVERED |
| pow | math2.joy | ❌ TODO |
| pred | arith.joy | ✅ COVERED |
| primrec | recursion.joy | ❌ TODO |
| put | io.joy | ✅ COVERED |
| putch | io.joy | ✅ COVERED |
| putchars | io.joy | ✅ COVERED |
| quit | system.joy | ❌ TODO |
| rand | math2.joy | ❌ TODO |
| rem | arith.joy | ✅ COVERED |
| rest | aggs.joy | ✅ COVERED |
| rolldown | stack.joy | ✅ COVERED |
| rolldownd | stack.joy | ✅ COVERED |
| rollup | stack.joy | ✅ COVERED |
| rollupd | stack.joy | ✅ COVERED |
| rotate | stack.joy | ✅ COVERED |
| rotated | stack.joy | ✅ COVERED |
| set | introspect.joy | ✅ COVERED |
| setautoput | aggs.joy | ✅ COVERED |
| setecho | loading.joy | ❌ TODO |
| setsize | sets.joy | ✅ COVERED |
| setundeferror | loading.joy | ❌ TODO |
| sign | arith.joy | ✅ COVERED |
| sin | math2.joy | ❌ TODO |
| sinh | math2.joy | ❌ TODO |
| size | aggs.joy | ✅ COVERED |
| small | typepreds.joy | ✅ COVERED |
| some | higher.joy | ✅ COVERED |
| split | higher.joy | ✅ COVERED |
| sqrt | dispatch.joy | ✅ COVERED |
| srand | math2.joy | ❌ TODO |
| stack | combinators.joy | ✅ COVERED |
| stderr | misc.joy | ❌ TODO |
| stdin | ifx.joy | ✅ COVERED |
| stdout | typepreds.joy | ✅ COVERED |
| step | higher.joy | ✅ COVERED |
| strftime | system.joy | ❌ TODO |
| string | dispatch.joy | ✅ COVERED |
| strtod | strings.joy | ❌ TODO |
| strtol | strings.joy | ✅ COVERED |
| succ | arith.joy | ✅ COVERED |
| swap | dispatch.joy | ✅ COVERED |
| swapd | stack.joy | ✅ COVERED |
| swons | aggs.joy | ✅ COVERED |
| system | system.joy | ❌ TODO |
| tailrec | recursion.joy | ❌ TODO |
| take | aggs.joy | ✅ COVERED |
| tan | math2.joy | ❌ TODO |
| tanh | math2.joy | ❌ TODO |
| ternary | combinators2.joy | ✅ COVERED |
| time | system.joy | ❌ TODO |
| times | combinators.joy | ✅ COVERED |
| treegenrec | recursion.joy | ❌ TODO |
| treerec | recursion.joy | ❌ TODO |
| treestep | recursion.joy | ❌ TODO |
| true | control.joy | ✅ COVERED |
| trunc | arith.joy | ❌ TODO |
| unary | combinators.joy | ✅ COVERED |
| unary2 | combinators3.joy | ❌ TODO |
| unary3 | combinators3.joy | ❌ TODO |
| unary4 | combinators3.joy | ❌ TODO |
| uncons | aggs.joy | ✅ COVERED |
| undeferror | loading.joy | ❌ TODO |
| undefs | loading.joy | ❌ TODO |
| unstack | combinators.joy | ✅ COVERED |
| unswons | aggs.joy | ✅ COVERED |
| user | introspect.joy | ✅ COVERED |
| while | control.joy | ✅ COVERED |
| x | control.joy | ❌ TODO |
| xor | logicals.joy | ✅ COVERED |
