(* FILE:  lsptst.lsp *)
(* Lisp tests for use with lsplib.joy (subset — full golden has more DEFUN tests) *)
	[ DEF  NIL  [QUOTE []] ]
	NIL
	[ ATOM NIL ]
	[ NULL NIL ]
	[ DEF  PI  3.14 ]
	[ * PI 100.1 ]
	[ DEF  NAMELIST [QUOTE [Peter Paul Mary]] ]
	NAMELIST
	[ CDR NAMELIST ]
	[ DEF  PAIR [ LAMBDA [x y] CONS x [CONS y NIL]] ]
	PAIR
	[ PAIR 11 22]
	[ DEF  SECOND [ LAMBDA [lis] [CAR [CDR lis]] ] ]
	SECOND
	[ SECOND  [QUOTE [11 22 33 44]] ]
	[ DEF  PRIME [ LAMBDA [n] prime n ] ]
	PRIME
	[ PRIME 13 ]
	[ PRIME 14 ]
(* END:  lsptst.lsp *)
