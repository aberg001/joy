# Libraries

Both interpreters load libraries from `lib/` (see [building.md](building.md)). `usrlib.joy` at the repo root is what startup finds first.

| File | Role |
|------|------|
| `usrlib.joy` | Loaded automatically. Personal definitions, `standard-setting`, option `DEFINE`s, then `inilib` and `agglib`. |
| `inilib.joy` | Initial library: extra combinators and predicates defined in Joy. |
| `agglib.joy` | Aggregate operators. |
| `numlib.joy` | Numeric utilities. |
| `mthlib.joy` | Further math. |
| `seqlib.joy` | Sequence operators. `merge` / `insert` style words use `condlinrec`. |
| `symlib.joy` | Expression translators. Exercised by `symtst`. |
| `lazlib.joy` | Lazy lists. Exercised by `laztst`. |
| `lsplib.joy` | Lisp-flavoured list words. |
| `mtrlib.joy` | Matrices. |
| `plglib.joy` | Propositional logic. |
| `grmlib.joy` | Grammars. Exercised by `grmtst`. |
| `fraclib.joy` | Fractions. |
| `typlib.joy` | Type inference words. Uses `condnestrec`. |
| `tutlib.joy`, `joytut.joy` | Tutorial material. |
| `jp-church.joy`, `jp-joyjoy.joy`, `jp-nestrec.joy` | Combinators from the Joy papers. |
| `debug.joy` | goy interactive stepper. Not part of joy1. See [debug.md](debug.md). |
| `term.joy` | goy terminal words (`term-raw`, `getkey`, …). Link to `goy/lib/term.joy`. See [term.md](term.md). |

`goy/lib/` holds the goy copies, including `debug.joy` and `term.joy`. `joy1/lib/` is the C tree's copy and does not include those two.
