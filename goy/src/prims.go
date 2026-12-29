package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"
)

func dummy(ec *EC) {}

func false_(ec *EC) { ec.Stk = boolNewNode(0, ec.Stk) }
func true_(ec *EC)  { ec.Stk = boolNewNode(1, ec.Stk) }

func maxint_(ec *EC)  { ec.Stk = intNewNode(MAXINT, ec.Stk) }
func setsize_(ec *EC) { ec.Stk = intNewNode(SETSIZE, ec.Stk) }

func stack_(ec *EC) { ec.Stk = listNewNode(ec.Stk, ec.Stk) } // note: this pushes copy of current stk as list? wait original pushes the stk list

func id_(ec *EC) { /* nop */ }

func dup_(ec *EC) {
	oneParam(ec, "dup")
	ec.Stk = newNode(ec.Stk.Op, ec.Stk.Val, ec.Stk)
}

func pop_(ec *EC) {
	oneParam(ec, "pop")
	ec.Stk = ec.Stk.Next
}

func swap_(ec *EC) {
	// Rebuild — never mutate Next in place (tailrec/ifte snapshot safety).
	twoParams(ec, "swap")
	a := ec.Stk
	b := a.Next
	ec.Stk = newNode(b.Op, b.Val, newNode(a.Op, a.Val, b.Next))
}

func cons_(ec *EC) {
	twoParams(ec, "cons")
	aggr := ec.Stk
	elem := ec.Stk.Next
	rest := elem.Next
	switch aggr.Op {
	case LIST_:
		newlis := newNode(elem.Op, elem.Val, aggr.Val.(*Node))
		ec.Stk = listNewNode(newlis, rest)
	case SET_:
		if elem.Op != CHAR_ && elem.Op != INTEGER_ && elem.Op != BOOLEAN_ {
			execError(ec, "small numeric", "cons")
		}
		bit := elem.Val.(int64)
		if bit < 0 || bit >= SETSIZE {
			execError(ec, "small numeric", "cons")
		}
		s := aggr.Val.(int64) | (1 << bit)
		ec.Stk = setNewNode(s, rest)
	case STRING_:
		if elem.Op != CHAR_ {
			execError(ec, "character", "cons")
		}
		s := string(rune(elem.Val.(int64))) + aggr.Val.(string)
		ec.Stk = strNewNode(s, rest)
	default:
		execError(ec, "aggregate", "cons")
	}
}

func uncons_(ec *EC) {
	oneParam(ec, "uncons")
	switch ec.Stk.Op {
	case STRING_:
		s := ec.Stk.Val.(string)
		if s == "" {
			execError(ec, "non-empty string", "uncons")
		}
		first := charNewNode(int64(rune(s[0])), ec.Stk.Next)
		rest := strNewNode(s[1:], first)
		ec.Stk = rest
	case LIST_:
		l := ec.Stk.Val.(*Node)
		if l == nil {
			execError(ec, "non-empty list", "uncons")
		}
		rest := l.Next
		elem := &Node{Op: l.Op, Val: l.Val}
		ec.Stk = listNewNode(rest, newNode(elem.Op, elem.Val, ec.Stk.Next))
	default:
		execError(ec, "list or string", "uncons")
	}
}

func first_(ec *EC) {
	oneParam(ec, "first")
	x := ec.Stk
	ec.Stk = ec.Stk.Next
	switch x.Op {
	case LIST_:
		l := x.Val.(*Node)
		if l == nil {
			execError(ec, "non empty", "first")
		}
		ec.Stk = newNode(l.Op, l.Val, ec.Stk)
	case STRING_:
		s := x.Val.(string)
		if s == "" {
			execError(ec, "non empty", "first")
		}
		ec.Stk = charNewNode(int64(rune(s[0])), ec.Stk)
	default:
		execError(ec, "non-empty aggregate", "first")
	}
}

func rest_(ec *EC) {
	oneParam(ec, "rest")
	x := ec.Stk
	ec.Stk = ec.Stk.Next
	switch x.Op {
	case LIST_:
		l := x.Val.(*Node)
		if l == nil {
			execError(ec, "non empty", "rest")
		}
		ec.Stk = listNewNode(l.Next, ec.Stk)
	case STRING_:
		s := x.Val.(string)
		if s == "" {
			execError(ec, "non empty", "rest")
		}
		ec.Stk = strNewNode(s[1:], ec.Stk)
	default:
		execError(ec, "non-empty aggregate", "rest")
	}
}

func i_(ec *EC) {
	oneParam(ec, "i")
	oneQuote(ec, "i")
	prog := ec.Stk.Val.(*Node)
	ec.Stk = ec.Stk.Next
	exeterm(ec, prog)
}

func dip_(ec *EC) {
	// X [P] -> ... X  — hide X, run P, restore X (Go local, not Dump)
	twoParams(ec, "dip")
	oneQuote(ec, "dip")
	prog := ec.Stk.Val.(*Node)
	x := ec.Stk.Next
	ec.Stk = x.Next
	exeterm(ec, prog)
	ec.Stk = newNode(x.Op, x.Val, ec.Stk)
}

func dupd_(ec *EC) {
	// Y Z -> Y Y Z  == [dup] dip
	twoParams(ec, "dupd")
	z := ec.Stk
	ec.Stk = z.Next
	dup_(ec)
	ec.Stk = newNode(z.Op, z.Val, ec.Stk)
}

func popd_(ec *EC) {
	// Y Z -> Z  == [pop] dip
	twoParams(ec, "popd")
	z := ec.Stk
	ec.Stk = z.Next
	pop_(ec)
	ec.Stk = newNode(z.Op, z.Val, ec.Stk)
}

func swapd_(ec *EC) {
	// X Y Z -> Y X Z  == [swap] dip
	threeParams(ec, "swapd")
	z := ec.Stk
	ec.Stk = z.Next
	swap_(ec)
	ec.Stk = newNode(z.Op, z.Val, ec.Stk)
}

func rollup_(ec *EC) {
	// X Y Z -> Z X Y  (Y on top)
	// Rebuild with new nodes — do not mutate Next in place. Mutating breaks
	// tailrec/linrec/ifte stack snapshots that hold pointers into the chain
	// (lsplib lookup uses rolldown under tailrec).
	threeParams(ec, "rollup")
	Z := ec.Stk
	Y := Z.Next
	X := Y.Next
	rest := X.Next
	ec.Stk = newNode(Y.Op, Y.Val, newNode(X.Op, X.Val, newNode(Z.Op, Z.Val, rest)))
}

func rolldown_(ec *EC) {
	// X Y Z -> Y Z X  (X on top)
	threeParams(ec, "rolldown")
	Z := ec.Stk
	Y := Z.Next
	X := Y.Next
	rest := X.Next
	ec.Stk = newNode(X.Op, X.Val, newNode(Z.Op, Z.Val, newNode(Y.Op, Y.Val, rest)))
}

func rotate_(ec *EC) {
	// X Y Z -> Z Y X  (X on top)
	threeParams(ec, "rotate")
	Z := ec.Stk
	Y := Z.Next
	X := Y.Next
	rest := X.Next
	ec.Stk = newNode(X.Op, X.Val, newNode(Y.Op, Y.Val, newNode(Z.Op, Z.Val, rest)))
}

func choice_(ec *EC) {
	threeParams(ec, "choice")
	// B T F -> X
	F := ec.Stk
	T := F.Next
	B := T.Next
	if B.Op != BOOLEAN_ {
		execError(ec, "boolean", "choice")
	}
	if B.Val.(int64) != 0 {
		ec.Stk = newNode(T.Op, T.Val, B.Next)
	} else {
		ec.Stk = newNode(F.Op, F.Val, B.Next)
	}
}

func or_(ec *EC) {
	twoParams(ec, "or")
	same2Types(ec, "or")
	switch ec.Stk.Next.Op {
	case SET_:
		a := ec.Stk.Next.Val.(int64)
		b := ec.Stk.Val.(int64)
		ec.Stk = setNewNode(a|b, ec.Stk.Next.Next)
	case BOOLEAN_, CHAR_, INTEGER_:
		a := ec.Stk.Next.Val.(int64) != 0
		b := ec.Stk.Val.(int64) != 0
		res := int64(0)
		if a || b {
			res = 1
		}
		ec.Stk = boolNewNode(res, ec.Stk.Next.Next)
	default:
		execError(ec, "bool or set", "or")
	}
}

func and_(ec *EC) {
	twoParams(ec, "and")
	same2Types(ec, "and")
	switch ec.Stk.Next.Op {
	case SET_:
		a := ec.Stk.Next.Val.(int64)
		b := ec.Stk.Val.(int64)
		ec.Stk = setNewNode(a&b, ec.Stk.Next.Next)
	case BOOLEAN_, CHAR_, INTEGER_:
		a := ec.Stk.Next.Val.(int64) != 0
		b := ec.Stk.Val.(int64) != 0
		res := int64(0)
		if a && b {
			res = 1
		}
		ec.Stk = boolNewNode(res, ec.Stk.Next.Next)
	default:
		execError(ec, "bool or set", "and")
	}
}

func xor_(ec *EC) {
	twoParams(ec, "xor")
	same2Types(ec, "xor")
	switch ec.Stk.Next.Op {
	case SET_:
		a := ec.Stk.Next.Val.(int64)
		b := ec.Stk.Val.(int64)
		ec.Stk = setNewNode(a^b, ec.Stk.Next.Next)
	case BOOLEAN_, CHAR_, INTEGER_:
		a := ec.Stk.Next.Val.(int64) != 0
		b := ec.Stk.Val.(int64) != 0
		res := int64(0)
		if a != b {
			res = 1
		}
		ec.Stk = boolNewNode(res, ec.Stk.Next.Next)
	default:
		execError(ec, "bool or set", "xor")
	}
}

func not_(ec *EC) {
	// joy1: SET → complement; STRING → non-empty?; BOOL/CHAR/INT/LIST → !u.num
	oneParam(ec, "not")
	switch ec.Stk.Op {
	case SET_:
		s := ec.Stk.Val.(int64)
		ec.Stk = setNewNode(^s&((1<<SETSIZE)-1), ec.Stk.Next)
	case STRING_:
		// joy1: *(str) != '\0' — true iff non-empty (not logical null-negation)
		ec.Stk = boolNewNode(b2i(len(ec.Stk.Val.(string)) != 0), ec.Stk.Next)
	case BOOLEAN_, CHAR_, INTEGER_:
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(int64) == 0), ec.Stk.Next)
	case LIST_:
		// empty list (nil) is falsy → not yields true
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(*Node) == nil), ec.Stk.Next)
	default:
		execError(ec, "bool or set", "not")
	}
}

func plus_(ec *EC) {
	// M I + -> N   top I must be integer; M may be integer or char.
	// joy1: if M is CHAR, result is CHAR (e.g. '0 1 + => '1).
	twoParams(ec, "+")
	if floatable2(ec) {
		a := numToFloat(ec.Stk.Next)
		b := numToFloat(ec.Stk)
		ec.Stk = floatNewNode(a+b, ec.Stk.Next.Next)
		return
	}
	if ec.Stk.Op != INTEGER_ {
		execError(ec, "integer", "+")
	}
	if ec.Stk.Next.Op != INTEGER_ && ec.Stk.Next.Op != CHAR_ {
		execError(ec, "numeric second parameter", "+")
	}
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	rest := ec.Stk.Next.Next
	if ec.Stk.Next.Op == CHAR_ {
		ec.Stk = charNewNode(a+b, rest)
	} else {
		ec.Stk = intNewNode(a+b, rest)
	}
}

func minus_(ec *EC) {
	// M I - -> N   same type rule as +
	twoParams(ec, "-")
	if floatable2(ec) {
		a := numToFloat(ec.Stk.Next)
		b := numToFloat(ec.Stk)
		ec.Stk = floatNewNode(a-b, ec.Stk.Next.Next)
		return
	}
	if ec.Stk.Op != INTEGER_ {
		execError(ec, "integer", "-")
	}
	if ec.Stk.Next.Op != INTEGER_ && ec.Stk.Next.Op != CHAR_ {
		execError(ec, "numeric second parameter", "-")
	}
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	rest := ec.Stk.Next.Next
	if ec.Stk.Next.Op == CHAR_ {
		ec.Stk = charNewNode(a-b, rest)
	} else {
		ec.Stk = intNewNode(a-b, rest)
	}
}

func mul_(ec *EC) {
	twoParams(ec, "*")
	if floatable2(ec) {
		a := numToFloat(ec.Stk.Next)
		b := numToFloat(ec.Stk)
		ec.Stk = floatNewNode(a*b, ec.Stk.Next.Next)
		return
	}
	INTEGERS2(ec, "*")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	ec.Stk = intNewNode(a*b, ec.Stk.Next.Next)
}

func divide_(ec *EC) {
	twoParams(ec, "/")
	if floatable2(ec) {
		a := numToFloat(ec.Stk.Next)
		b := numToFloat(ec.Stk)
		if b == 0 {
			execError(ec, "non-zero", "/")
		}
		ec.Stk = floatNewNode(a/b, ec.Stk.Next.Next)
		return
	}
	INTEGERS2(ec, "/")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	if b == 0 {
		execError(ec, "non-zero", "/")
	}
	ec.Stk = intNewNode(a/b, ec.Stk.Next.Next)
}

func rem_(ec *EC) {
	twoParams(ec, "rem")
	INTEGERS2(ec, "rem")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	if b == 0 {
		execError(ec, "non-zero", "rem")
	}
	ec.Stk = intNewNode(a%b, ec.Stk.Next.Next)
}

func div_(ec *EC) {
	// I J div -> K L  (quotient K under remainder L)
	twoParams(ec, "div")
	INTEGERS2(ec, "div")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	if b == 0 {
		execError(ec, "non-zero", "div")
	}
	q, r := a/b, a%b
	rest := ec.Stk.Next.Next
	ec.Stk = intNewNode(r, intNewNode(q, rest))
}

func sign_(ec *EC) {
	oneParam(ec, "sign")
	NUMERICTYPE(ec, "sign")
	v := getNumeric(ec.Stk)
	if v > 0 {
		ec.Stk = intNewNode(1, ec.Stk.Next)
	} else if v < 0 {
		ec.Stk = intNewNode(-1, ec.Stk.Next)
	} else {
		ec.Stk = intNewNode(0, ec.Stk.Next)
	}
}

func neg_(ec *EC) {
	// joy1 FLOAT_U(-): integers become floats (so 0 neg => -0.0)
	oneParam(ec, "neg")
	switch ec.Stk.Op {
	case INTEGER_, CHAR_, BOOLEAN_:
		ec.Stk = floatNewNode(-float64(ec.Stk.Val.(int64)), ec.Stk.Next)
	case FLOAT_:
		ec.Stk = floatNewNode(-ec.Stk.Val.(float64), ec.Stk.Next)
	default:
		execError(ec, "float or integer", "neg")
	}
}

func abs_(ec *EC) {
	oneParam(ec, "abs")
	FLOAT(ec, "abs") // allows int float
	switch ec.Stk.Op {
	case INTEGER_:
		v := ec.Stk.Val.(int64)
		if v < 0 {
			ec.Stk = intNewNode(-v, ec.Stk.Next)
		}
	case FLOAT_:
		v := ec.Stk.Val.(float64)
		ec.Stk = floatNewNode(math.Abs(v), ec.Stk.Next)
	}
}

func ord_(ec *EC) {
	oneParam(ec, "ord")
	NUMERICTYPE(ec, "ord")
	// result int
	ec.Stk = intNewNode(getNumeric(ec.Stk), ec.Stk.Next)
}

func chr_(ec *EC) {
	oneParam(ec, "chr")
	NUMERICTYPE(ec, "chr")
	ec.Stk = charNewNode(getNumeric(ec.Stk), ec.Stk.Next)
}

func succ_(ec *EC) {
	// joy1 PREDSUCC: CHAR_ result stays CHAR; otherwise INTEGER
	// (boolean succ yields integer 2, not boolean).
	oneParam(ec, "succ")
	NUMERICTYPE(ec, "succ")
	switch ec.Stk.Op {
	case CHAR_:
		ec.Stk = charNewNode(ec.Stk.Val.(int64)+1, ec.Stk.Next)
	case INTEGER_, BOOLEAN_:
		ec.Stk = intNewNode(ec.Stk.Val.(int64)+1, ec.Stk.Next)
	case FLOAT_:
		ec.Stk = floatNewNode(ec.Stk.Val.(float64)+1, ec.Stk.Next)
	}
}

func pred_(ec *EC) {
	// joy1 PREDSUCC: CHAR_ result stays CHAR; otherwise INTEGER
	oneParam(ec, "pred")
	NUMERICTYPE(ec, "pred")
	switch ec.Stk.Op {
	case CHAR_:
		ec.Stk = charNewNode(ec.Stk.Val.(int64)-1, ec.Stk.Next)
	case INTEGER_, BOOLEAN_:
		ec.Stk = intNewNode(ec.Stk.Val.(int64)-1, ec.Stk.Next)
	case FLOAT_:
		ec.Stk = floatNewNode(ec.Stk.Val.(float64)-1, ec.Stk.Next)
	}
}

// Add more math funcs using math pkg
func sin_(ec *EC) {
	oneParam(ec, "sin")
	FLOAT(ec, "sin")
	ec.Stk = floatNewNode(math.Sin(toFloat(ec.Stk)), ec.Stk.Next)
}

func cos_(ec *EC) {
	oneParam(ec, "cos")
	FLOAT(ec, "cos")
	ec.Stk = floatNewNode(math.Cos(toFloat(ec.Stk)), ec.Stk.Next)
}

func sqrt_(ec *EC) {
	oneParam(ec, "sqrt")
	FLOAT(ec, "sqrt")
	ec.Stk = floatNewNode(math.Sqrt(toFloat(ec.Stk)), ec.Stk.Next)
}

// ... we can add dozens more similarly: floor, log, etc.

func floor_(ec *EC) {
	oneParam(ec, "floor")
	FLOAT(ec, "floor")
	ec.Stk = floatNewNode(math.Floor(toFloat(ec.Stk)), ec.Stk.Next)
}

func ceil_(ec *EC) {
	oneParam(ec, "ceil")
	FLOAT(ec, "ceil")
	ec.Stk = floatNewNode(math.Ceil(toFloat(ec.Stk)), ec.Stk.Next)
}

// time etc
func time_(ec *EC) {
	ec.Stk = intNewNode(time.Now().Unix(), ec.Stk)
}

func clock_(ec *EC) {
	// simplistic cpu , use time since start?
	ec.Stk = intNewNode(time.Now().UnixNano()/1e7, ec.Stk) // hundredths ?
}

// Park–Miller MINSTD (joy1 / classic C: seed = seed*16807 % 2147483647)
var joyRandSeed int64 = 1

func rand_(ec *EC) {
	joyRandSeed = (joyRandSeed * 16807) % 2147483647
	if joyRandSeed <= 0 {
		joyRandSeed += 2147483647
	}
	ec.Stk = intNewNode(joyRandSeed, ec.Stk)
}

func srand_(ec *EC) {
	oneParam(ec, "srand")
	checkInteger(ec, "srand")
	joyRandSeed = ec.Stk.Val.(int64)
	if joyRandSeed <= 0 {
		joyRandSeed = 1
	}
	ec.Stk = ec.Stk.Next
}

// list ops more
func size_(ec *EC) {
	oneParam(ec, "size")
	switch ec.Stk.Op {
	case STRING_:
		ec.Stk = intNewNode(int64(len(ec.Stk.Val.(string))), ec.Stk.Next)
	case LIST_:
		n := 0
		for p := ec.Stk.Val.(*Node); p != nil; p = p.Next {
			n++
		}
		ec.Stk = intNewNode(int64(n), ec.Stk.Next)
	case SET_:
		s := ec.Stk.Val.(int64)
		n := 0
		for s != 0 {
			n++
			s &= s - 1
		}
		ec.Stk = intNewNode(int64(n), ec.Stk.Next)
	default:
		execError(ec, "aggregate", "size")
	}
}

func concat_(ec *EC) {
	twoParams(ec, "concat")
	same2Types(ec, "concat")
	switch ec.Stk.Op {
	case STRING_:
		a := ec.Stk.Next.Val.(string)
		b := ec.Stk.Val.(string)
		ec.Stk = strNewNode(a+b, ec.Stk.Next.Next)
	case LIST_:
		a := ec.Stk.Next.Val.(*Node)
		b := ec.Stk.Val.(*Node)
		if a == nil {
			ec.Stk = listNewNode(b, ec.Stk.Next.Next)
			return
		}
		// copy a and append b
		head := &Node{Op: a.Op, Val: a.Val}
		tail := head
		for p := a.Next; p != nil; p = p.Next {
			tail.Next = &Node{Op: p.Op, Val: p.Val}
			tail = tail.Next
		}
		tail.Next = b
		ec.Stk = listNewNode(head, ec.Stk.Next.Next)
	default:
		execError(ec, "two lists or strings", "concat")
	}
}

func enconcat_(ec *EC) {
	// X S T -> U  U is S and T with X inserted between (== swapd cons concat)
	// stack: X under S under T (T on top)
	threeParams(ec, "enconcat")
	t := ec.Stk
	s := t.Next
	x := s.Next
	rest := x.Next
	if s.Op != t.Op {
		execError(ec, "same types", "enconcat")
	}
	switch s.Op {
	case LIST_:
		var head, tail *Node
		appendN := func(p *Node) {
			for ; p != nil; p = p.Next {
				nn := &Node{Op: p.Op, Val: p.Val}
				if head == nil {
					head, tail = nn, nn
				} else {
					tail.Next = nn
					tail = nn
				}
			}
		}
		appendN(s.Val.(*Node))
		xn := &Node{Op: x.Op, Val: x.Val}
		if head == nil {
			head, tail = xn, xn
		} else {
			tail.Next = xn
			tail = xn
		}
		appendN(t.Val.(*Node))
		ec.Stk = listNewNode(head, rest)
	case STRING_:
		ss, ts := s.Val.(string), t.Val.(string)
		var mid string
		switch x.Op {
		case CHAR_:
			mid = string(rune(x.Val.(int64)))
		case STRING_:
			mid = x.Val.(string)
		default:
			execError(ec, "char or string", "enconcat")
		}
		ec.Stk = strNewNode(ss+mid+ts, rest)
	case SET_:
		// insert member x into union of s and t
		bits := s.Val.(int64) | t.Val.(int64)
		if x.Op == INTEGER_ || x.Op == CHAR_ || x.Op == BOOLEAN_ {
			bit := x.Val.(int64)
			if bit >= 0 && bit < SETSIZE {
				bits |= 1 << uint(bit)
			}
		}
		ec.Stk = setNewNode(bits, rest)
	default:
		execError(ec, "list, string or set", "enconcat")
	}
}

func swons_(ec *EC) {
	twoParams(ec, "swons")
	elem := ec.Stk
	aggr := ec.Stk.Next
	rest := aggr.Next
	ec.Stk = &Node{Op: aggr.Op, Val: aggr.Val, Next: &Node{Op: elem.Op, Val: elem.Val, Next: rest}}
	cons_(ec)
}

func unswons_(ec *EC) {
	oneParam(ec, "unswons")
	listOrString(ec, "unswons", ec.Stk)
	t := ec.Stk
	ec.Stk = ec.Stk.Next
	if t.Op == STRING_ {
		s := t.Val.(string)
		if s == "" {
			execError(ec, "non-empty string", "unswons")
		}
		first := rune(s[0])
		rest := string(s[1:])
		ec.Stk = charNewNode(int64(first), strNewNode(rest, ec.Stk))
		return
	}
	lis := t.Val.(*Node)
	if lis == nil {
		execError(ec, "nonempty", "unswons")
	}
	restL := lis.Next
	first := &Node{Op: lis.Op, Val: lis.Val}
	restNode := listNewNode(restL, ec.Stk)
	ec.Stk = newNode(first.Op, first.Val, restNode)
}

func drop_(ec *EC) {
	twoParams(ec, "drop")
	INTEGER2(ec, "drop")
	k := ec.Stk.Val.(int64)
	lis := ec.Stk.Next
	ec.Stk = lis.Next // pop num
	if k <= 0 {
		return // keep as is
	}
	if lis.Op == STRING_ {
		s := lis.Val.(string)
		if int(k) >= len(s) {
			ec.Stk = strNewNode("", ec.Stk)
			return
		}
		ec.Stk = strNewNode(s[k:], ec.Stk)
		return
	}
	if lis.Op != LIST_ {
		execError(ec, "list or string", "drop")
	}
	p := lis.Val.(*Node)
	for i := int64(0); i < k && p != nil; i++ {
		p = p.Next
	}
	ec.Stk = listNewNode(p, ec.Stk)
}

func take_(ec *EC) {
	twoParams(ec, "take")
	INTEGER2(ec, "take")
	k := ec.Stk.Val.(int64)
	lis := ec.Stk.Next
	if k <= 0 {
		ec.Stk = lis.Next
		if lis.Op == STRING_ {
			ec.Stk = strNewNode("", ec.Stk)
		} else {
			ec.Stk = listNewNode(nil, ec.Stk)
		}
		return
	}
	if lis.Op == STRING_ {
		ec.Stk = lis.Next
		s := lis.Val.(string)
		if int(k) > len(s) {
			k = int64(len(s))
		}
		ec.Stk = strNewNode(s[:k], ec.Stk)
		return
	}
	if lis.Op != LIST_ {
		ec.Stk = lis.Next
		execError(ec, "list", "take")
	}
	ec.Stk = lis.Next
	p := lis.Val.(*Node)
	var head, tail *Node
	for i := int64(0); i < k && p != nil; i++ {
		nn := &Node{Op: p.Op, Val: p.Val}
		if head == nil {
			head = nn
			tail = nn
		} else {
			tail.Next = nn
			tail = nn
		}
		p = p.Next
	}
	ec.Stk = listNewNode(head, ec.Stk)
}

func at_(ec *EC) {
	// A I at -> X   (index on top)
	twoParams(ec, "at")
	if ec.Stk.Op != INTEGER_ || ec.Stk.Val.(int64) < 0 {
		execError(ec, "non-negative integer", "at")
	}
	idx := ec.Stk.Val.(int64)
	agg := ec.Stk.Next
	rest := agg.Next
	switch agg.Op {
	case STRING_:
		s := agg.Val.(string)
		i := int(idx)
		if i < 0 || i >= len(s) {
			execError(ec, "valid index", "at")
		}
		ec.Stk = charNewNode(int64(s[i]), rest)
	case LIST_:
		p := agg.Val.(*Node)
		if p == nil {
			execError(ec, "non-empty list", "at")
		}
		for i := int64(0); i < idx; i++ {
			if p.Next == nil {
				execError(ec, "valid index", "at")
			}
			p = p.Next
		}
		ec.Stk = newNode(p.Op, p.Val, rest)
	case SET_:
		// I-th member in ascending bit order
		bits := agg.Val.(int64)
		if bits == 0 {
			execError(ec, "non-empty set", "at")
		}
		n := idx
		for i := int64(0); i < SETSIZE; i++ {
			if bits&(1<<uint(i)) != 0 {
				if n == 0 {
					ec.Stk = intNewNode(i, rest)
					return
				}
				n--
			}
		}
		execError(ec, "valid index", "at")
	default:
		execError(ec, "aggregate", "at")
	}
}

func of_(ec *EC) {
	// I A of -> X   (aggregate on top) == swap at
	twoParams(ec, "of")
	agg := ec.Stk
	idx := agg.Next
	rest := idx.Next
	ec.Stk = newNode(idx.Op, idx.Val, newNode(agg.Op, agg.Val, rest))
	at_(ec)
}

func index_(ec *EC) { /* alias? */ at_(ec) } // sometimes

// opcaseTypeMatch mirrors joy1's n->u.lis->op == X->op.
// joy1 gives each builtin a distinct op (LOC2INT(entry)); goy stores all
// builtins as ANON_FUNCT_, so we further require equal proc identity for
// ANON samples — otherwise every primitive collapses to the first ANON arm.
func opcaseTypeMatch(sample, x *Node) bool {
	if sample == nil || x == nil || sample.Op != x.Op {
		return false
	}
	if sample.Op == ANON_FUNCT_ {
		sf, sok := sample.Val.(func(*EC))
		xf, xok := x.Val.(func(*EC))
		if !sok || !xok {
			return false
		}
		return fmt.Sprintf("%p", sf) == fmt.Sprintf("%p", xf)
	}
	return true
}

func opcase_(ec *EC) {
	// X [[T1 B1] [T2 B2] ... [D]] opcase -> X [Bi or D]
	// Matches on TYPE of X against the type of each branch's first factor.
	// Non-default: push rest of branch as a list. Default (last): push whole body as list.
	// Does not execute the body (unlike case).
	twoParams(ec, "opcase")
	oneQuote(ec, "opcase")
	lis := ec.Stk.Val.(*Node)
	X := ec.Stk.Next
	if lis == nil {
		execError(ec, "non-empty list", "opcase")
	}
	n := lis
	for n.Next != nil {
		if n.Op == LIST_ && n.Val != nil {
			first := n.Val.(*Node)
			if opcaseTypeMatch(first, X) {
				break
			}
		}
		n = n.Next
	}
	if n.Op != LIST_ {
		execError(ec, "list", "opcase")
	}
	body := n.Val.(*Node)
	var selected *Node
	if n.Next != nil {
		// match: rest of branch after the type sample
		if body != nil {
			selected = body.Next
		}
	} else {
		// default: whole body
		selected = body
	}
	// replace the cases list; leave X underneath
	ec.Stk = listNewNode(selected, X)
}

func ifte_(ec *EC) {
	threeParams(ec, "ifte")
	THREEQUOTES(ec, "ifte")
	elseB := ec.Stk.Val.(*Node)
	thenB := ec.Stk.Next.Val.(*Node)
	ifB := ec.Stk.Next.Next.Val.(*Node)
	savedStk := ec.Stk.Next.Next.Next
	ec.Stk = savedStk
	exeterm(ec, ifB)
	which := ec.Stk
	ec.Stk = savedStk
	if joyTruthy(which) {
		exeterm(ec, thenB)
	} else {
		exeterm(ec, elseB)
	}
}

func branch_(ec *EC) {
	threeParams(ec, "branch")
	// B [T] [F] -> ...
	twoQuotes(ec, "branch")
	F := ec.Stk.Val.(*Node)
	T := ec.Stk.Next.Val.(*Node)
	B := ec.Stk.Next.Next
	ec.Stk = B.Next
	if joyTruthy(B) {
		exeterm(ec, T)
	} else {
		exeterm(ec, F)
	}
}

func ifchar_(ec *EC)    { iftype(CHAR_, ec) }
func ifinteger_(ec *EC) { iftype(INTEGER_, ec) }
func iffloat_(ec *EC)   { iftype(FLOAT_, ec) }
func ifstring_(ec *EC)  { iftype(STRING_, ec) }
func iflist_(ec *EC)    { iftype(LIST_, ec) }
func iflogical_(ec *EC) { iftype(BOOLEAN_, ec) }
func ifset_(ec *EC)     { iftype(SET_, ec) }
func iffile_(ec *EC)    { iftype(FILE_, ec) }

func iftype(typ Operator, ec *EC) {
	// joy1: X [T] [E] — leave X on the stack, then execute T or E
	twoParams(ec, "iftype")
	twoQuotes(ec, "iftype")
	F := ec.Stk.Val.(*Node)
	T := ec.Stk.Next.Val.(*Node)
	X := ec.Stk.Next.Next
	ec.Stk = X // keep X; drop the two quotes only
	if X.Op == typ {
		exeterm(ec, T)
	} else {
		exeterm(ec, F)
	}
}

func cond_(ec *EC) {
	// joy1: each non-default case is [[B] T1 T2 ...]; run body of [B] as condition;
	// if true, run T1.. as a program. Last case is default [D1 D2 ...] with no B.
	oneParam(ec, "cond")
	checkList(ec, "cond")
	cases := ec.Stk.Val.(*Node)
	saved := ec.Stk.Next
	var p *Node
	for p = cases; p != nil && p.Next != nil; p = p.Next {
		if p.Op != LIST_ {
			continue
		}
		body := p.Val.(*Node) // first factor of this case
		if body == nil {
			continue
		}
		// condition: first factor; if it is a quotation, execute its body
		ec.Stk = saved
		if body.Op == LIST_ {
			exeterm(ec, body.Val.(*Node))
		} else {
			// single non-quote factor as a one-node program
			nxt := body.Next
			body.Next = nil
			exeterm(ec, body)
			body.Next = nxt
		}
		truthy := stackTruthy(ec.Stk)
		ec.Stk = saved
		if truthy {
			if body.Next != nil {
				exeterm(ec, body.Next)
			}
			return
		}
	}
	// default (last element)
	if p != nil && p.Op == LIST_ && p.Val != nil {
		ec.Stk = saved
		exeterm(ec, p.Val.(*Node))
	} else {
		ec.Stk = saved
	}
}

// stackTruthy is joy1 u.num!=0 truthiness (same as joyTruthy).
func stackTruthy(n *Node) bool {
	return joyTruthy(n)
}

func while_(ec *EC) {
	// [B] [P] while — B and P are quotes; data under them.
	// Each iteration: restore data, run B; if true restore data, run P, keep result as data.
	twoParams(ec, "while")
	twoQuotes(ec, "while")
	doQ := ec.Stk.Val.(*Node)
	testQ := ec.Stk.Next.Val.(*Node)
	data := ec.Stk.Next.Next
	for {
		ec.Stk = data
		exeterm(ec, testQ)
		if !joyTruthy(ec.Stk) {
			break
		}
		ec.Stk = data
		exeterm(ec, doQ)
		data = ec.Stk
	}
	ec.Stk = data
}

func times_(ec *EC) {
	twoParams(ec, "times")
	oneQuote(ec, "times")
	if ec.Stk.Next.Op != INTEGER_ {
		execError(ec, "integer", "times")
	}
	n := ec.Stk.Next.Val.(int64)
	prog := ec.Stk.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next
	for i := int64(0); i < n; i++ {
		exeterm(ec, prog)
	}
}

func infra_(ec *EC) {
	twoParams(ec, "infra")
	oneQuote(ec, "infra")
	prog := ec.Stk.Val.(*Node)
	lis := ec.Stk.Next
	ec.Stk = lis.Next
	if lis.Op != LIST_ {
		execError(ec, "list needed", "infra")
	}
	savedStk := ec.Stk
	ec.Stk = lis.Val.(*Node)
	exeterm(ec, prog)
	resultLis := ec.Stk
	ec.Stk = savedStk
	ec.Stk = listNewNode(resultLis, ec.Stk)
}

func map_(ec *EC) {
	twoParams(ec, "map")
	oneQuote(ec, "map")
	prog := ec.Stk.Val.(*Node)
	lis := ec.Stk.Next
	if lis.Op != LIST_ && lis.Op != STRING_ && lis.Op != SET_ {
		execError(ec, "list needed", "map")
	}
	if lis.Op == STRING_ {
		// joy1: consume the string and quotation, run P on each
		// character with the stack below visible, and store the
		// numeric top of each run as the next byte of a new string.
		s := lis.Val.(string)
		below := lis.Next
		out := make([]byte, len(s))
		for i := 0; i < len(s); i++ {
			ec.Stk = charNewNode(int64(s[i]), below)
			exeterm(ec, prog)
			if ec.Stk == nil {
				execError(ec, "value needed", "map")
			}
			out[i] = byte(getNumeric(ec.Stk))
		}
		ec.Stk = strNewNode(string(out), below)
		return
	}
	if lis.Op == SET_ {
		// joy1: consume the set and quotation, run P on each
		// member with the stack below visible, and set the bit
		// given by the numeric top of each run. joy1 shifts a
		// 32-bit 1, so the member index wraps modulo SETSIZE.
		s := lis.Val.(int64)
		below := lis.Next
		var result int64
		for i := int64(0); i < SETSIZE; i++ {
			if s&(1<<uint(i)) != 0 {
				ec.Stk = intNewNode(i, below)
				exeterm(ec, prog)
				if ec.Stk == nil {
					execError(ec, "value needed", "map")
				}
				bit := getNumeric(ec.Stk) & (SETSIZE - 1)
				result |= 1 << uint(bit)
			}
		}
		ec.Stk = setNewNode(result, below)
		return
	}
	rest := lis.Next
	var head, tail *Node
	for p := lis.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, rest)
		exeterm(ec, prog)
		if head == nil {
			head = newNode(ec.Stk.Op, ec.Stk.Val, nil)
			tail = head
		} else {
			tail.Next = newNode(ec.Stk.Op, ec.Stk.Val, nil)
			tail = tail.Next
		}
	}
	ec.Stk = listNewNode(head, rest)
}

func fold_(ec *EC) {
	// A V0 [P] fold -> V   (stack: A under V0 under [P])
	threeParams(ec, "fold")
	oneQuote(ec, "fold")
	prog := ec.Stk.Val.(*Node)
	v0 := ec.Stk.Next
	lis := v0.Next
	if lis.Op != LIST_ {
		execError(ec, "list", "fold")
	}
	below := lis.Next
	ec.Stk = newNode(v0.Op, v0.Val, below)
	for p := lis.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, ec.Stk)
		exeterm(ec, prog)
	}
}

func linrec_(ec *EC) {
	// [P] [T] [R1] [R2] linrec
	// Linear recursion: if P then T else R1; linrec; R2
	// Equivalent to: (R1 × n); T; (R2 × n) where n is how many times P was false.
	fourParams(ec, "linrec")
	FOURQUOTES(ec, "linrec")
	r2 := ec.Stk.Val.(*Node)
	r1 := ec.Stk.Next.Val.(*Node)
	t := ec.Stk.Next.Next.Val.(*Node)
	i := ec.Stk.Next.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next.Next
	n := 0
	for {
		saved := ec.Stk
		exeterm(ec, i) // P (non-destructive)
		res := ec.Stk
		ec.Stk = saved
		if res != nil && (res.Op != BOOLEAN_ || res.Val.(int64) != 0) {
			exeterm(ec, t) // T
			break
		}
		exeterm(ec, r1) // R1
		n++
	}
	for ; n > 0; n-- {
		exeterm(ec, r2) // R2 once per R1, innermost first
	}
}

func binrec_(ec *EC) {
	fourParams(ec, "binrec")
	FOURQUOTES(ec, "binrec")
	r := ec.Stk.Val.(*Node)
	t2 := ec.Stk.Next.Val.(*Node)
	t1 := ec.Stk.Next.Next.Val.(*Node)
	i := ec.Stk.Next.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next.Next
	binrecaux(ec, i, t1, t2, r)
}

func binrecaux(ec *EC, b, t, r1, r2 *Node) {
	// joy1 binrecaux: save stk; run B; restore; if true T else
	//   R1 (split: top=second intermediate); save second; pop;
	//   recurse; push second; recurse; R2 combine.
	saved := ec.Stk
	exeterm(ec, b)
	res := ec.Stk
	ec.Stk = saved
	if res != nil && (res.Op != BOOLEAN_ || res.Val.(int64) != 0) {
		exeterm(ec, t)
		return
	}
	exeterm(ec, r1) // split
	if ec.Stk == nil {
		execError(ec, "intermediate after split", "binrec")
	}
	secondOp, secondVal := ec.Stk.Op, ec.Stk.Val
	ec.Stk = ec.Stk.Next // pop second; first intermediate is now top
	binrecaux(ec, b, t, r1, r2)
	ec.Stk = newNode(secondOp, secondVal, ec.Stk)
	binrecaux(ec, b, t, r1, r2)
	exeterm(ec, r2)
}

func tailrec_(ec *EC) {
	// [P] [T] [R1] tailrec — if P then T else R1 and repeat (joy1 uses goto, not recursion)
	threeParams(ec, "tailrec")
	THREEQUOTES(ec, "tailrec")
	r1 := ec.Stk.Val.(*Node)
	t := ec.Stk.Next.Val.(*Node)
	i := ec.Stk.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next
	for {
		saved := ec.Stk
		exeterm(ec, i) // P (non-destructive of data stack)
		res := ec.Stk
		ec.Stk = saved
		if joyTruthy(res) {
			exeterm(ec, t) // T
			return
		}
		exeterm(ec, r1) // R1, then loop
	}
}

func primrec_(ec *EC) {
	// X [I] [C] primrec
	// Integer X: push X..1, run I, then run C X times.
	// Aggregate: push members, run I, then C size times.
	threeParams(ec, "primrec")
	// top = [C], next = [I], next = X
	if ec.Stk.Op != LIST_ || ec.Stk.Next.Op != LIST_ {
		execError(ec, "two quotations", "primrec")
	}
	c := ec.Stk.Val.(*Node)
	i := ec.Stk.Next.Val.(*Node)
	x := ec.Stk.Next.Next
	below := x.Next
	ec.Stk = below
	n := 0
	switch x.Op {
	case INTEGER_:
		for j := x.Val.(int64); j > 0; j-- {
			ec.Stk = intNewNode(j, ec.Stk)
			n++
		}
	case LIST_:
		// push first..last so last ends on top (joy1 walks list forward)
		for p := x.Val.(*Node); p != nil; p = p.Next {
			ec.Stk = newNode(p.Op, p.Val, ec.Stk)
			n++
		}
	case STRING_:
		for _, ch := range x.Val.(string) {
			ec.Stk = charNewNode(int64(ch), ec.Stk)
			n++
		}
	case SET_:
		bits := x.Val.(int64)
		for j := 0; j < SETSIZE; j++ {
			if bits&(1<<uint(j)) != 0 {
				ec.Stk = intNewNode(int64(j), ec.Stk)
				n++
			}
		}
	default:
		execError(ec, "integer or aggregate", "primrec")
	}
	exeterm(ec, i)
	for k := 0; k < n; k++ {
		exeterm(ec, c)
	}
}

func cleave_(ec *EC) {
	// X [P1] [P2] -> R1 R2
	threeParams(ec, "cleave")
	twoQuotes(ec, "cleave")
	p2 := ec.Stk.Val.(*Node)
	p1 := ec.Stk.Next.Val.(*Node)
	x := ec.Stk.Next.Next
	below := x.Next
	// run P1 on X
	ec.Stk = newNode(x.Op, x.Val, below)
	exeterm(ec, p1)
	if ec.Stk == nil {
		execError(ec, "program left empty stack", "cleave")
	}
	r1op, r1val := ec.Stk.Op, ec.Stk.Val
	// run P2 on X
	ec.Stk = newNode(x.Op, x.Val, below)
	exeterm(ec, p2)
	if ec.Stk == nil {
		execError(ec, "program left empty stack", "cleave")
	}
	r2op, r2val := ec.Stk.Op, ec.Stk.Val
	// results on below: R1 under R2 (R2 on top) — joy1 dump order ends with R2 top
	ec.Stk = newNode(r2op, r2val, newNode(r1op, r1val, below))
}

func app1_(ec *EC) {
	// X [P] -> ...  joy1: pop [P], run P with X still on the stack (no restore).
	twoParams(ec, "app1")
	oneQuote(ec, "app1")
	q := ec.Stk.Val.(*Node)
	ec.Stk = ec.Stk.Next
	exeterm(ec, q)
}

func app2_(ec *EC) {
	unary2_(ec)
}

func app12_(ec *EC) {
	// X Y1 Y2 [P] app12 -> R1 R2
	// joy1: unary2 then delete X under the two results.
	threeParams(ec, "app12")
	oneQuote(ec, "app12")
	unary2_(ec)
	// stack: R2 R1 X ...  — drop X
	if ec.Stk != nil && ec.Stk.Next != nil && ec.Stk.Next.Next != nil {
		ec.Stk.Next.Next = ec.Stk.Next.Next.Next
	}
}

func construct_(ec *EC) {
	// [P] [[P1] [P2] ..] -> R1 R2 ..
	// Save stack under both quotes; run P; for each Pi from post-P stack,
	// take top result and push onto the saved stack (last Pi ends on top).
	twoParams(ec, "construct")
	twoQuotes(ec, "construct")
	pis := ec.Stk.Val.(*Node)    // list of [Pi]
	p := ec.Stk.Next.Val.(*Node) // [P]
	saved := ec.Stk.Next.Next    // stack under the two quotes
	ec.Stk = saved
	exeterm(ec, p)
	afterP := ec.Stk
	// walk Pi list in order; each result is consed onto saved (so last on top)
	results := saved
	for q := pis; q != nil; q = q.Next {
		var prog *Node
		if q.Op == LIST_ {
			prog = q.Val.(*Node)
		} else {
			continue
		}
		ec.Stk = afterP
		exeterm(ec, prog)
		if ec.Stk == nil {
			execError(ec, "empty after Pi", "construct")
		}
		results = newNode(ec.Stk.Op, ec.Stk.Val, results)
	}
	ec.Stk = results
}

func unary_(ec *EC) {
	// X [P] -> R  — run P with X available; keep only top result R under original below-X
	twoParams(ec, "unary")
	oneQuote(ec, "unary")
	q := ec.Stk.Val.(*Node)
	x := ec.Stk.Next
	below := x.Next
	ec.Stk = newNode(x.Op, x.Val, below)
	exeterm(ec, q)
	if ec.Stk == nil {
		execError(ec, "empty after P", "unary")
	}
	ec.Stk = newNode(ec.Stk.Op, ec.Stk.Val, below)
}

func unary2_(ec *EC) {
	// Y Z [P] -> Y' Z'   (and works under an extra X for app12)
	// joy1: run P with Y on top of whatever is under Y; save top;
	// run P with Z over (under Y); save top; results over (under Y).
	threeParams(ec, "unary2")
	oneQuote(ec, "unary2")
	q := ec.Stk.Val.(*Node)
	z := ec.Stk.Next
	y := z.Next
	underY := y.Next
	// P(Y) with full stack under Y
	ec.Stk = newNode(y.Op, y.Val, underY)
	exeterm(ec, q)
	if ec.Stk == nil {
		execError(ec, "value to push", "unary2")
	}
	r1op, r1val := ec.Stk.Op, ec.Stk.Val
	// P(Z) over underY (same under-stack Y had)
	ec.Stk = newNode(z.Op, z.Val, underY)
	exeterm(ec, q)
	if ec.Stk == nil {
		execError(ec, "value to push", "unary2")
	}
	r2op, r2val := ec.Stk.Op, ec.Stk.Val
	// Z' on top, Y' under, then underY
	ec.Stk = newNode(r2op, r2val, newNode(r1op, r1val, underY))
}

func unary3_(ec *EC) {
	// X Y Z [P] -> Xp Yp Zp
	fourParams(ec, "unary3")
	oneQuote(ec, "unary3")
	q := ec.Stk.Val.(*Node)
	z := ec.Stk.Next
	y := z.Next
	x := y.Next
	below := x.Next
	applyUnaryN(ec, q, below, x, y, z)
}

func unary4_(ec *EC) {
	// W X Y Z [P] -> Wp Xp Yp Zp
	fiveParams(ec, "unary4")
	oneQuote(ec, "unary4")
	q := ec.Stk.Val.(*Node)
	w := ec.Stk.Next
	z := w.Next
	y := z.Next
	x := y.Next
	below := x.Next
	applyUnaryN(ec, q, below, x, y, z, w)
}

// applyUnaryN runs q on each xi alone over below; pushes results with last on top.
func applyUnaryN(ec *EC, q *Node, below *Node, xs ...*Node) {
	type rv struct {
		op  Operator
		val interface{}
	}
	rs := make([]rv, len(xs))
	for i, x := range xs {
		ec.Stk = newNode(x.Op, x.Val, below)
		exeterm(ec, q)
		if ec.Stk == nil {
			execError(ec, "empty after P", "unaryN")
		}
		rs[i] = rv{ec.Stk.Op, ec.Stk.Val}
	}
	ec.Stk = below
	for i := 0; i < len(rs); i++ {
		ec.Stk = newNode(rs[i].op, rs[i].val, ec.Stk)
	}
}

func binary_(ec *EC) {
	// X Y [P] -> R  — run P with X Y on stack; result is top R only (unary-style arity)
	// Manual: binary : X Y [P] -> R
	threeParams(ec, "binary")
	oneQuote(ec, "binary")
	q := ec.Stk.Val.(*Node)
	y := ec.Stk.Next
	x := y.Next
	below := x.Next
	ec.Stk = newNode(y.Op, y.Val, newNode(x.Op, x.Val, below))
	exeterm(ec, q)
	if ec.Stk == nil {
		execError(ec, "empty after P", "binary")
	}
	ec.Stk = newNode(ec.Stk.Op, ec.Stk.Val, below)
}

func ternary_(ec *EC) {
	// X Y Z [P] -> R
	fourParams(ec, "ternary")
	oneQuote(ec, "ternary")
	q := ec.Stk.Val.(*Node)
	z := ec.Stk.Next
	y := z.Next
	x := y.Next
	below := x.Next
	ec.Stk = newNode(z.Op, z.Val, newNode(y.Op, y.Val, newNode(x.Op, x.Val, below)))
	exeterm(ec, q)
	if ec.Stk == nil {
		execError(ec, "empty after P", "ternary")
	}
	ec.Stk = newNode(ec.Stk.Op, ec.Stk.Val, below)
}

func nullary_(ec *EC) {
	// [P] -> R  — run P, push top R onto restored original stack
	oneParam(ec, "nullary")
	oneQuote(ec, "nullary")
	q := ec.Stk.Val.(*Node)
	saved := ec.Stk.Next
	ec.Stk = saved
	exeterm(ec, q)
	if ec.Stk == nil {
		execError(ec, "empty after P", "nullary")
	}
	rOp, rVal := ec.Stk.Op, ec.Stk.Val
	ec.Stk = newNode(rOp, rVal, saved)
}

// more combinators
// genrec: [B] [T] [R1] [R2] -> ...
// joy1: cons cons cons then genrecaux. After three cons the stack top is
//
//	[[B] [T] [R1] <R2 body nodes...>]
//
// genrecaux: if B then T else R1; push [[bundle] genrecaux]; R2
// (R2 typically starts with i to invoke the recursive quotation.)
func genrec_(ec *EC) {
	fourParams(ec, "genrec")
	FOURQUOTES(ec, "genrec")
	cons_(ec)
	cons_(ec)
	cons_(ec)
	genrecaux(ec)
}

func genrecaux(ec *EC) {
	// Top of stack is the program bundle [[B] [T] [R1] R2...].
	if ec.Stk == nil || ec.Stk.Op != LIST_ {
		execError(ec, "quotation", "genrec")
	}
	bundle := ec.Stk
	lis := bundle.Val.(*Node) // [B] [T] [R1] R2...
	data := bundle.Next
	if lis == nil || lis.Next == nil || lis.Next.Next == nil {
		execError(ec, "genrec bundle", "genrec")
	}
	// B, T, R1 are LIST_ elements; R2 is the tail chain after R1.
	b := lis.Val.(*Node)            // body of [B]
	t := lis.Next.Val.(*Node)       // body of [T]
	r1 := lis.Next.Next.Val.(*Node) // body of [R1]
	r2 := lis.Next.Next.Next        // R2 program chain (not wrapped)

	// Run B non-destructively (restore data stack below the bundle).
	ec.Stk = data
	exeterm(ec, b)
	res := ec.Stk
	ec.Stk = data
	if resultBool(res) {
		exeterm(ec, t)
		return
	}
	exeterm(ec, r1)
	// Push recurse quotation: [ bundle-body  genrecaux ], then run R2.
	// joy1: NULLARY(LIST_NEWNODE, SAVED1->u.lis);
	//       NULLARY(LIST_NEWNODE, ANON_FUNCT_NEWNODE(genrecaux,NULL));
	//       cons_();
	ec.Stk = listNewNode(lis, ec.Stk)
	ec.Stk = listNewNode(anonNewNode(genrecaux, nil), ec.Stk)
	cons_(ec)
	exeterm(ec, r2)
}

// treerec: T [O] [C] -> ...
// joy1: cons then treerecaux. After cons: T [[O] C...]
// If T is a list (internal node): push [treerecaux], cons → T [[[O] C...] treerecaux], run C.
// If T is a leaf: pop program, run O with leaf on stack.
func treerec_(ec *EC) {
	threeParams(ec, "treerec")
	cons_(ec)
	treerecaux(ec)
}

func treerecaux(ec *EC) {
	if ec.Stk == nil {
		return
	}
	if ec.Stk.Next != nil && ec.Stk.Next.Op == LIST_ {
		// internal tree node: push [treerecaux], cons onto program, run C
		ec.Stk = listNewNode(anonNewNode(treerecaux, nil), ec.Stk)
		cons_(ec)
		// After cons, top is [ [[O] C...] treerecaux ].
		// C body = stk.u.lis.u.lis.next  (tail after the [O] element)
		progBody := ec.Stk.Val.(*Node) // first elem = LIST_ holding [O] C...
		if progBody == nil || progBody.Val == nil {
			execError(ec, "treerec program", "treerec")
		}
		// progBody is LIST_ node (the nested [[O] C...]); its Val is [O] then C...
		oAndC := progBody.Val.(*Node)
		c := oAndC.Next // C program chain
		exeterm(ec, c)
	} else {
		// leaf: pop program, run O
		n := ec.Stk
		ec.Stk = ec.Stk.Next
		// n is [[O] C...]; n.u.lis is [O] element (LIST_), its u.lis is O body
		if n.Op == LIST_ && n.Val != nil {
			oElem := n.Val.(*Node)
			if oElem != nil && oElem.Op == LIST_ {
				exeterm(ec, oElem.Val.(*Node))
			}
		}
	}
}

// treegenrec: T [O1] [O2] [C] -> ...
// joy1: cons cons then treegenrecaux. After two cons: T [[O1] [O2] C...]
// Leaf: run O1. Internal: dip O2 under program, push [treegenrecaux], cons, run C.
func treegenrec_(ec *EC) {
	fourParams(ec, "treegenrec")
	cons_(ec)
	cons_(ec)
	treegenrecaux(ec)
}

func treegenrecaux(ec *EC) {
	if ec.Stk == nil {
		return
	}
	if ec.Stk.Next != nil && ec.Stk.Next.Op == LIST_ {
		// internal: DIP O2, push recurse, run C
		prog := ec.Stk
		// begin DIP
		ec.Stk = prog.Next
		// O2 body = prog.u.lis.next.u.lis  (second element is [O2])
		bundle := prog.Val.(*Node) // [O1] [O2] C...
		if bundle != nil && bundle.Next != nil && bundle.Next.Op == LIST_ {
			o2 := bundle.Next.Val.(*Node)
			exeterm(ec, o2)
		}
		// end DIP — restore program
		ec.Stk = newNode(prog.Op, prog.Val, ec.Stk)
		// push [treegenrecaux], cons
		ec.Stk = listNewNode(anonNewNode(treegenrecaux, nil), ec.Stk)
		cons_(ec)
		// C body = stk.u.lis.u.lis.next.next
		// After cons: top = [ [[O1][O2] C...] treegenrecaux ]
		progBody := ec.Stk.Val.(*Node) // nested list element
		if progBody != nil && progBody.Val != nil {
			o1o2c := progBody.Val.(*Node) // [O1] [O2] C...
			if o1o2c != nil && o1o2c.Next != nil {
				c := o1o2c.Next.Next // C program chain
				exeterm(ec, c)
			}
		}
	} else {
		// leaf: pop program, run O1
		n := ec.Stk
		ec.Stk = ec.Stk.Next
		// n is [[O1] [O2] C...]; first element [O1], its body is O1
		if n.Op == LIST_ && n.Val != nil {
			o1Elem := n.Val.(*Node)
			if o1Elem != nil && o1Elem.Op == LIST_ {
				exeterm(ec, o1Elem.Val.(*Node))
			}
		}
	}
}

// treestep: T [P] -> ...
// Recursively walk leaves of tree T; for each leaf push it and run P.
// Leaf = any non-LIST_ node. Empty list produces nothing.
func treestep_(ec *EC) {
	twoParams(ec, "treestep")
	oneQuote(ec, "treestep")
	prog := ec.Stk.Val.(*Node) // body of [P]
	item := ec.Stk.Next        // T (may be leaf or list)
	ec.Stk = item.Next         // data below T
	treestepaux(ec, item, prog)
}

func treestepaux(ec *EC, item *Node, prog *Node) {
	if item == nil {
		return
	}
	if item.Op != LIST_ {
		// leaf
		ec.Stk = newNode(item.Op, item.Val, ec.Stk)
		exeterm(ec, prog)
		return
	}
	// internal node: walk list members
	for p := item.Val.(*Node); p != nil; p = p.Next {
		treestepaux(ec, p, prog)
	}
}

func condlinrec_(ec *EC) {
	// [ [C1] [C2] .. [D] ] condlinrec
	// Each Ci is [[B] [T]] or [[B] [R1] [R2]]; D is [[T]] or [[R1] [R2]].
	oneParam(ec, "condlinrec")
	checkList(ec, "condlinrec")
	cases := ec.Stk.Val.(*Node)
	data := ec.Stk.Next
	ec.Stk = data
	condlinrecaux(ec, cases)
}

func condlinrecaux(ec *EC, cases *Node) {
	// walk non-default cases (have a next sibling)
	saved := ec.Stk
	var chosen *Node // body of the matched case (program chain)
	var isDefault bool
	for p := cases; p != nil; p = p.Next {
		if p.Op != LIST_ {
			continue
		}
		body := p.Val.(*Node)
		if body == nil {
			continue
		}
		if p.Next != nil {
			// non-default: first factor is [B]
			ec.Stk = saved
			if body.Op == LIST_ {
				exeterm(ec, body.Val.(*Node))
			} else {
				nxt := body.Next
				body.Next = nil
				exeterm(ec, body)
				body.Next = nxt
			}
			ok := stackTruthy(ec.Stk)
			ec.Stk = saved
			if ok {
				chosen = body
				isDefault = false
				break
			}
		} else {
			// default
			chosen = body
			isDefault = true
			break
		}
	}
	if chosen == nil {
		ec.Stk = saved
		return
	}
	ec.Stk = saved
	if isDefault {
		// [[T]] or [[R1] [R2]] — factors are quotations
		if chosen.Op == LIST_ && chosen.Next == nil {
			// single [T]
			exeterm(ec, chosen.Val.(*Node))
			return
		}
		// [R1] [R2] ...
		if chosen.Op == LIST_ {
			exeterm(ec, chosen.Val.(*Node)) // R1
			if chosen.Next != nil {
				condlinrecaux(ec, cases)
				if chosen.Next.Op == LIST_ {
					exeterm(ec, chosen.Next.Val.(*Node)) // R2
				}
			}
		}
		return
	}
	// non-default: [[B] [T]] or [[B] [R1] [R2]]
	// body first is [B], rest are [T] or [R1] [R2]
	if chosen.Next == nil {
		return
	}
	r1node := chosen.Next
	if r1node.Next == nil {
		// [[B] [T]] terminal
		if r1node.Op == LIST_ {
			exeterm(ec, r1node.Val.(*Node))
		}
		return
	}
	// [[B] [R1] [R2]]
	if r1node.Op == LIST_ {
		exeterm(ec, r1node.Val.(*Node))
	}
	condlinrecaux(ec, cases)
	r2node := r1node.Next
	if r2node != nil && r2node.Op == LIST_ {
		exeterm(ec, r2node.Val.(*Node))
	}
}

func condnestrec_(ec *EC) {
	// Like condlinrec but each case may have [R1] [R2] .. [Rn]
	// with a recursive call between consecutive Ri.
	oneParam(ec, "condnestrec")
	checkList(ec, "condnestrec")
	cases := ec.Stk.Val.(*Node)
	data := ec.Stk.Next
	ec.Stk = data
	condnestrecaux(ec, cases)
}

func condnestrecaux(ec *EC, cases *Node) {
	saved := ec.Stk
	var rs *Node // chain of [Ri] quotation nodes for the chosen case
	for p := cases; p != nil; p = p.Next {
		if p.Op != LIST_ {
			continue
		}
		body := p.Val.(*Node)
		if body == nil {
			continue
		}
		if p.Next != nil {
			// non-default: first factor [B], rest are [Ri]
			ec.Stk = saved
			if body.Op == LIST_ {
				exeterm(ec, body.Val.(*Node))
			} else {
				nxt := body.Next
				body.Next = nil
				exeterm(ec, body)
				body.Next = nxt
			}
			ok := stackTruthy(ec.Stk)
			ec.Stk = saved
			if ok {
				rs = body.Next // skip [B]
				break
			}
		} else {
			// default: entire body is [R1] [R2] ...
			rs = body
			break
		}
	}
	ec.Stk = saved
	if rs == nil {
		return
	}
	// execute first R
	if rs.Op == LIST_ {
		exeterm(ec, rs.Val.(*Node))
	}
	for r := rs.Next; r != nil; r = r.Next {
		condnestrecaux(ec, cases)
		if r.Op == LIST_ {
			exeterm(ec, r.Val.(*Node))
		}
	}
}

// recCeiling is the activation's starting debugdepth. Negative options
// break before the first recursive step.
func recCeiling(ec *EC) int {
	if ec.DebugRecLimit < 0 {
		return 0
	}
	return ec.DebugRecLimit
}

// recDepthBreak stops one checked activation at its ceiling. The hook runs
// with debugforce set and DebugErrorMsg naming the operator and the depth.
// The data stack is left as the caller had it. Continuing raises *limit so
// the next step of this activation does not break again. A later activation
// starts from recCeiling again.
func recDepthBreak(ec *EC, op string, depth int, limit *int) {
	add := ec.DebugRecLimit
	if add < 1 {
		add = 1
	}
	if ec.Debug != 0 && ec.DebugHook != nil && ec.DebugDepth == 0 {
		msg := fmt.Sprintf("%s depth %d", op, depth)
		ec.DebugErrorMsg = msg
		ec.DebugForceStop = true
		fmt.Printf("  (debugger: %s; s/c to continue)\n", msg)
		runDebugHook(ec, recBreakFactor(ec, op))
		ec.DebugForceStop = false
		ec.DebugErrorMsg = ""
		add = ec.DebugRecLimit
		if add < 1 {
			add = 1
		}
	}
	next := depth + add
	if next <= *limit {
		next = *limit + add
	}
	*limit = next
}

func recBreakFactor(ec *EC, op string) *Node {
	if e := primitiveEntry(ec, op); e != nil {
		return usrNewNode(e, nil)
	}
	return usrNewNode(&Entry{Name: op}, nil)
}

// recEnter stops a recursive call whose depth (steps already taken, root is
// 0) has passed the ceiling, before that call does any work.
func recEnter(ec *EC, op string, depth int, limit *int) {
	if depth > *limit {
		recDepthBreak(ec, op, depth-1, limit)
	}
}

type debugRecSwap struct {
	name  string
	fast  func(*EC)
	check func(*EC)
}

// debugRecSwaps are the operators whose repetition is a Go loop or Go call,
// so the per-factor hook never sees it. primrec and the tree recursions are
// bounded by a value or a tree and stay on the fast proc.
var debugRecSwaps = []debugRecSwap{
	{"while", while_, whileChecked},
	{"linrec", linrec_, linrecChecked},
	{"tailrec", tailrec_, tailrecChecked},
	{"binrec", binrec_, binrecChecked},
	{"genrec", genrec_, genrecChecked},
	{"condlinrec", condlinrec_, condlinrecChecked},
	{"condnestrec", condnestrec_, condnestrecChecked},
}

// installDebugRecProcs swaps those Entries while a hook is armed, and puts
// the fast procs back when it is cleared. An Entry whose Proc is neither the
// fast nor the checked function is left alone (a definition that replaced it).
func installDebugRecProcs(ec *EC, checked bool) {
	if ec == nil || ec.Globals == nil {
		return
	}
	for _, s := range debugRecSwaps {
		e := primitiveEntry(ec, s.name)
		if e == nil {
			continue
		}
		if checked {
			if sameProc(e.Proc, s.fast) {
				e.Proc = s.check
			}
		} else if sameProc(e.Proc, s.check) {
			e.Proc = s.fast
		}
	}
}

func sameProc(a, b func(*EC)) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return fmt.Sprintf("%p", a) == fmt.Sprintf("%p", b)
}

func whileChecked(ec *EC) {
	twoParams(ec, "while")
	twoQuotes(ec, "while")
	doQ := ec.Stk.Val.(*Node)
	testQ := ec.Stk.Next.Val.(*Node)
	data := ec.Stk.Next.Next
	depth := 0
	limit := recCeiling(ec)
	for {
		ec.Stk = data
		exeterm(ec, testQ)
		if !joyTruthy(ec.Stk) {
			break
		}
		ec.Stk = data
		if depth >= limit {
			recDepthBreak(ec, "while", depth, &limit)
		}
		exeterm(ec, doQ)
		data = ec.Stk
		depth++
	}
	ec.Stk = data
}

func linrecChecked(ec *EC) {
	fourParams(ec, "linrec")
	FOURQUOTES(ec, "linrec")
	r2 := ec.Stk.Val.(*Node)
	r1 := ec.Stk.Next.Val.(*Node)
	t := ec.Stk.Next.Next.Val.(*Node)
	i := ec.Stk.Next.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next.Next
	n := 0
	depth := 0
	limit := recCeiling(ec)
	for {
		saved := ec.Stk
		exeterm(ec, i)
		res := ec.Stk
		ec.Stk = saved
		if res != nil && (res.Op != BOOLEAN_ || res.Val.(int64) != 0) {
			exeterm(ec, t)
			break
		}
		if depth >= limit {
			recDepthBreak(ec, "linrec", depth, &limit)
		}
		exeterm(ec, r1)
		depth++
		n++
	}
	for ; n > 0; n-- {
		exeterm(ec, r2)
	}
}

func tailrecChecked(ec *EC) {
	threeParams(ec, "tailrec")
	THREEQUOTES(ec, "tailrec")
	r1 := ec.Stk.Val.(*Node)
	t := ec.Stk.Next.Val.(*Node)
	i := ec.Stk.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next
	depth := 0
	limit := recCeiling(ec)
	for {
		saved := ec.Stk
		exeterm(ec, i)
		res := ec.Stk
		ec.Stk = saved
		if joyTruthy(res) {
			exeterm(ec, t)
			return
		}
		if depth >= limit {
			recDepthBreak(ec, "tailrec", depth, &limit)
		}
		exeterm(ec, r1)
		depth++
	}
}

func binrecChecked(ec *EC) {
	fourParams(ec, "binrec")
	FOURQUOTES(ec, "binrec")
	r := ec.Stk.Val.(*Node)
	t2 := ec.Stk.Next.Val.(*Node)
	t1 := ec.Stk.Next.Next.Val.(*Node)
	i := ec.Stk.Next.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next.Next
	limit := recCeiling(ec)
	binrecauxChecked(ec, i, t1, t2, r, 0, &limit)
}

func binrecauxChecked(ec *EC, b, t, r1, r2 *Node, depth int, limit *int) {
	recEnter(ec, "binrec", depth, limit)
	saved := ec.Stk
	exeterm(ec, b)
	res := ec.Stk
	ec.Stk = saved
	if res != nil && (res.Op != BOOLEAN_ || res.Val.(int64) != 0) {
		exeterm(ec, t)
		return
	}
	exeterm(ec, r1)
	if ec.Stk == nil {
		execError(ec, "intermediate after split", "binrec")
	}
	secondOp, secondVal := ec.Stk.Op, ec.Stk.Val
	ec.Stk = ec.Stk.Next
	binrecauxChecked(ec, b, t, r1, r2, depth+1, limit)
	ec.Stk = newNode(secondOp, secondVal, ec.Stk)
	binrecauxChecked(ec, b, t, r1, r2, depth+1, limit)
	exeterm(ec, r2)
}

func genrecChecked(ec *EC) {
	fourParams(ec, "genrec")
	FOURQUOTES(ec, "genrec")
	cons_(ec)
	cons_(ec)
	cons_(ec)
	limit := recCeiling(ec)
	var makeAux func(depth int) func(*EC)
	makeAux = func(depth int) func(*EC) {
		return func(ec *EC) {
			recEnter(ec, "genrec", depth, &limit)
			if ec.Stk == nil || ec.Stk.Op != LIST_ {
				execError(ec, "quotation", "genrec")
			}
			bundle := ec.Stk
			lis := bundle.Val.(*Node)
			data := bundle.Next
			if lis == nil || lis.Next == nil || lis.Next.Next == nil {
				execError(ec, "genrec bundle", "genrec")
			}
			b := lis.Val.(*Node)
			t := lis.Next.Val.(*Node)
			r1 := lis.Next.Next.Val.(*Node)
			r2 := lis.Next.Next.Next

			ec.Stk = data
			exeterm(ec, b)
			res := ec.Stk
			ec.Stk = data
			if resultBool(res) {
				exeterm(ec, t)
				return
			}
			exeterm(ec, r1)
			ec.Stk = listNewNode(lis, ec.Stk)
			ec.Stk = listNewNode(anonNewNode(makeAux(depth+1), nil), ec.Stk)
			cons_(ec)
			exeterm(ec, r2)
		}
	}
	makeAux(0)(ec)
}

func condlinrecChecked(ec *EC) {
	oneParam(ec, "condlinrec")
	checkList(ec, "condlinrec")
	cases := ec.Stk.Val.(*Node)
	data := ec.Stk.Next
	ec.Stk = data
	limit := recCeiling(ec)
	condlinrecauxChecked(ec, cases, 0, &limit)
}

func condlinrecauxChecked(ec *EC, cases *Node, depth int, limit *int) {
	recEnter(ec, "condlinrec", depth, limit)
	saved := ec.Stk
	var chosen *Node
	var isDefault bool
	for p := cases; p != nil; p = p.Next {
		if p.Op != LIST_ {
			continue
		}
		body := p.Val.(*Node)
		if body == nil {
			continue
		}
		if p.Next != nil {
			ec.Stk = saved
			if body.Op == LIST_ {
				exeterm(ec, body.Val.(*Node))
			} else {
				nxt := body.Next
				body.Next = nil
				exeterm(ec, body)
				body.Next = nxt
			}
			ok := stackTruthy(ec.Stk)
			ec.Stk = saved
			if ok {
				chosen = body
				isDefault = false
				break
			}
		} else {
			chosen = body
			isDefault = true
			break
		}
	}
	if chosen == nil {
		ec.Stk = saved
		return
	}
	ec.Stk = saved
	if isDefault {
		if chosen.Op == LIST_ && chosen.Next == nil {
			exeterm(ec, chosen.Val.(*Node))
			return
		}
		if chosen.Op == LIST_ {
			exeterm(ec, chosen.Val.(*Node))
			if chosen.Next != nil {
				condlinrecauxChecked(ec, cases, depth+1, limit)
				if chosen.Next.Op == LIST_ {
					exeterm(ec, chosen.Next.Val.(*Node))
				}
			}
		}
		return
	}
	if chosen.Next == nil {
		return
	}
	r1node := chosen.Next
	if r1node.Next == nil {
		if r1node.Op == LIST_ {
			exeterm(ec, r1node.Val.(*Node))
		}
		return
	}
	if r1node.Op == LIST_ {
		exeterm(ec, r1node.Val.(*Node))
	}
	condlinrecauxChecked(ec, cases, depth+1, limit)
	r2node := r1node.Next
	if r2node != nil && r2node.Op == LIST_ {
		exeterm(ec, r2node.Val.(*Node))
	}
}

func condnestrecChecked(ec *EC) {
	oneParam(ec, "condnestrec")
	checkList(ec, "condnestrec")
	cases := ec.Stk.Val.(*Node)
	data := ec.Stk.Next
	ec.Stk = data
	limit := recCeiling(ec)
	condnestrecauxChecked(ec, cases, 0, &limit)
}

func condnestrecauxChecked(ec *EC, cases *Node, depth int, limit *int) {
	recEnter(ec, "condnestrec", depth, limit)
	saved := ec.Stk
	var rs *Node
	for p := cases; p != nil; p = p.Next {
		if p.Op != LIST_ {
			continue
		}
		body := p.Val.(*Node)
		if body == nil {
			continue
		}
		if p.Next != nil {
			ec.Stk = saved
			if body.Op == LIST_ {
				exeterm(ec, body.Val.(*Node))
			} else {
				nxt := body.Next
				body.Next = nil
				exeterm(ec, body)
				body.Next = nxt
			}
			ok := stackTruthy(ec.Stk)
			ec.Stk = saved
			if ok {
				rs = body.Next
				break
			}
		} else {
			rs = body
			break
		}
	}
	ec.Stk = saved
	if rs == nil {
		return
	}
	if rs.Op == LIST_ {
		exeterm(ec, rs.Val.(*Node))
	}
	for r := rs.Next; r != nil; r = r.Next {
		condnestrecauxChecked(ec, cases, depth+1, limit)
		if r.Op == LIST_ {
			exeterm(ec, r.Val.(*Node))
		}
	}
}

func case_(ec *EC) {
	// X [[V body...] ... [default...]] case -> ...
	// Match on VALUE of X against first factor of each non-default branch.
	// Match: consume X, execute rest of branch.
	// Default (last branch): leave X, execute whole default as a program.
	twoParams(ec, "case")
	oneQuote(ec, "case")
	cases := ec.Stk.Val.(*Node)
	x := ec.Stk.Next
	if cases == nil {
		execError(ec, "non-empty list", "case")
	}
	n := cases
	for n.Next != nil {
		if n.Op == LIST_ && n.Val != nil {
			first := n.Val.(*Node)
			if first != nil && equalNodes(first, x) {
				break
			}
		}
		n = n.Next
	}
	if n.Next != nil {
		// match: drop X and cases; run body after the value
		ec.Stk = x.Next
		body := n.Val.(*Node)
		if body != nil {
			exeterm(ec, body.Next)
		}
	} else {
		// default: drop only cases; leave X; run whole default body
		ec.Stk = x
		if n.Op == LIST_ {
			exeterm(ec, n.Val.(*Node))
		}
	}
}

func compare_(ec *EC) {
	// joy1 COMPREL(compare, INTEGER, +): integers return (X - Y), not clamp to ±1
	twoParams(ec, "compare")
	a := ec.Stk.Next // X
	b := ec.Stk      // Y
	ec.Stk = a.Next
	var res int64
	if numericPair(a, b) && (a.Op == FLOAT_ || b.Op == FLOAT_) {
		d := numToFloat(a) - numToFloat(b)
		if d < 0 {
			res = -1
		} else if d > 0 {
			res = 1
		}
	} else if a.Op == b.Op {
		switch a.Op {
		case INTEGER_, BOOLEAN_, CHAR_:
			res = a.Val.(int64) - b.Val.(int64)
		case SET_:
			ia, ib := a.Val.(int64), b.Val.(int64)
			if ia < ib {
				res = -1
			} else if ia > ib {
				res = 1
			}
		case STRING_:
			sa, sb := a.Val.(string), b.Val.(string)
			if sa < sb {
				res = -1
			} else if sa > sb {
				res = 1
			}
		}
	}
	ec.Stk = intNewNode(res, ec.Stk)
}

// getString is joy1 GETSTRING: string value, USR name, or type/operator name.
func getString(n *Node) string {
	if n == nil {
		return ""
	}
	switch n.Op {
	case STRING_:
		return n.Val.(string)
	case USR_:
		return n.Val.(*Entry).Name
	case ANON_FUNCT_:
		return nameOfProc(n.Val.(func(*EC)))
	default:
		return opername(int(n.Op))
	}
}

// eql_ implements joy1 "=" (COMPREL): numeric compare for numbers/chars/bools;
// strcmp of GETSTRING for other non-list types; lists are invalid for "=".
func eql_(ec *EC) {
	twoParams(ec, "=")
	y := ec.Stk      // top
	x := ec.Stk.Next // second
	rest := x.Next
	var eq bool
	switch y.Op {
	case BOOLEAN_, CHAR_, INTEGER_:
		if x.Op == FLOAT_ || y.Op == FLOAT_ {
			eq = numToFloat(x) == numToFloat(y)
		} else if x.Op == BOOLEAN_ || x.Op == CHAR_ || x.Op == INTEGER_ {
			eq = x.Val.(int64) == y.Val.(int64)
		} else {
			eq = false
		}
	case FLOAT_:
		if x.Op == FLOAT_ || x.Op == INTEGER_ || x.Op == CHAR_ || x.Op == BOOLEAN_ {
			eq = numToFloat(x) == numToFloat(y)
		} else {
			eq = false
		}
	case SET_:
		if x.Op == SET_ {
			eq = x.Val.(int64) == y.Val.(int64)
		} else {
			eq = false
		}
	case LIST_:
		// joy1 BADDATA for list with "="; treat as not equal rather than abort
		// so library code that soft-compares via "=" is more resilient.
		eq = false
	default:
		if x.Op == LIST_ {
			eq = false
		} else {
			eq = getString(x) == getString(y)
		}
	}
	ec.Stk = boolNewNode(b2i(eq), rest)
}

// equal_ is structural equality (joy1 equal / equal_aux).
func equal_(ec *EC) {
	twoParams(ec, "equal")
	a := ec.Stk.Next
	b := ec.Stk
	ec.Stk = a.Next
	eq := equalNodes(a, b)
	// joy1 equal_aux default: strcmp(GETSTRING) for non-matching-type-handled ops
	if !eq && a != nil && b != nil && a.Op != LIST_ && b.Op != LIST_ {
		// For USR/string etc. when ops differ, try string form (joy1 default case)
		if a.Op != b.Op || a.Op == USR_ || a.Op == STRING_ || a.Op == ANON_FUNCT_ {
			if a.Op == BOOLEAN_ || a.Op == CHAR_ || a.Op == INTEGER_ || a.Op == SET_ || a.Op == FLOAT_ {
				// already handled by equalNodes for same types
			} else {
				eq = getString(a) == getString(b)
			}
		}
	}
	ec.Stk = boolNewNode(b2i(eq), ec.Stk)
}

func neql_(ec *EC) {
	// joy1 "!=" is COMPREL like "="
	twoParams(ec, "!=")
	eql_(ec)
	not_(ec)
}

func greater_(ec *EC) {
	twoParams(ec, ">")
	compare_(ec)
	oneParam(ec, ">")
	v := ec.Stk.Val.(int64)
	ec.Stk = boolNewNode(b2i(v > 0), ec.Stk.Next)
}

func less_(ec *EC) {
	twoParams(ec, "<")
	compare_(ec)
	v := ec.Stk.Val.(int64)
	ec.Stk = boolNewNode(b2i(v < 0), ec.Stk.Next)
}

func geql_(ec *EC) {
	twoParams(ec, ">=")
	compare_(ec)
	v := ec.Stk.Val.(int64)
	ec.Stk = boolNewNode(b2i(v >= 0), ec.Stk.Next)
}

func leql_(ec *EC) {
	twoParams(ec, "<=")
	compare_(ec)
	v := ec.Stk.Val.(int64)
	ec.Stk = boolNewNode(b2i(v <= 0), ec.Stk.Next)
}

func has_(ec *EC) {
	twoParams(ec, "has")
	// A X has
	X := ec.Stk
	A := X.Next
	ec.Stk = A.Next
	switch A.Op {
	case STRING_:
		s := A.Val.(string)
		var c rune
		if X.Op == CHAR_ {
			c = rune(X.Val.(int64))
		} else {
			c = '?'
		}
		ec.Stk = boolNewNode(b2i(strings.ContainsRune(s, c)), ec.Stk)
	case SET_:
		set := A.Val.(int64)
		bit := X.Val.(int64)
		ec.Stk = boolNewNode(b2i((set&(1<<bit)) != 0), ec.Stk)
	case LIST_:
		for p := A.Val.(*Node); p != nil; p = p.Next {
			if equalNodes(p, X) { // X here is the node
				ec.Stk = boolNewNode(1, ec.Stk)
				return
			}
		}
		ec.Stk = boolNewNode(0, ec.Stk)
	default:
		execError(ec, "aggregate", "has")
	}
}

func in_(ec *EC) {
	// X A in  => has A X ? swap
	swap_(ec)
	has_(ec)
}

func some_(ec *EC) {
	twoParams(ec, "some")
	oneQuote(ec, "some")
	prog := ec.Stk.Val.(*Node)
	lis := ec.Stk.Next
	ec.Stk = lis.Next
	for p := lis.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, ec.Stk)
		exeterm(ec, prog)
		if joyTruthy(ec.Stk) {
			ec.Stk = boolNewNode(1, ec.Stk.Next)
			return
		}
		ec.Stk = ec.Stk.Next
	}
	ec.Stk = boolNewNode(0, ec.Stk)
}

func all_(ec *EC) {
	twoParams(ec, "all")
	oneQuote(ec, "all")
	prog := ec.Stk.Val.(*Node)
	lis := ec.Stk.Next
	ec.Stk = lis.Next
	for p := lis.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, ec.Stk)
		exeterm(ec, prog)
		if !joyTruthy(ec.Stk) {
			ec.Stk = boolNewNode(0, ec.Stk.Next)
			return
		}
		ec.Stk = ec.Stk.Next
	}
	ec.Stk = boolNewNode(1, ec.Stk)
}

func null_(ec *EC) {
	oneParam(ec, "null")
	switch ec.Stk.Op {
	case STRING_:
		ec.Stk = boolNewNode(b2i(len(ec.Stk.Val.(string)) == 0), ec.Stk.Next)
	case LIST_:
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(*Node) == nil), ec.Stk.Next)
	case SET_:
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(int64) == 0), ec.Stk.Next)
	case FLOAT_:
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(float64) == 0.0), ec.Stk.Next)
	case FILE_:
		// Match joy1: null file (failed open / closed) is true.
		jf := asJoyFile(ec.Stk)
		ec.Stk = boolNewNode(b2i(jf == nil || jf.F == nil), ec.Stk.Next)
	default:
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(int64) == 0), ec.Stk.Next)
	}
}

func small_(ec *EC) {
	oneParam(ec, "small")
	switch ec.Stk.Op {
	case STRING_:
		ec.Stk = boolNewNode(b2i(len(ec.Stk.Val.(string)) <= 1), ec.Stk.Next)
	case LIST_:
		p := ec.Stk.Val.(*Node)
		small := p == nil || p.Next == nil
		ec.Stk = boolNewNode(b2i(small), ec.Stk.Next)
	case INTEGER_:
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(int64) <= 1), ec.Stk.Next)
	default:
		ec.Stk = boolNewNode(0, ec.Stk.Next)
	}
}

func integer_(ec *EC) {
	oneParam(ec, "integer")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == INTEGER_), ec.Stk.Next)
}

func char_(ec *EC) {
	oneParam(ec, "char")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == CHAR_), ec.Stk.Next)
}

func logical_(ec *EC) {
	oneParam(ec, "logical")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == BOOLEAN_), ec.Stk.Next)
}

func string_(ec *EC) {
	oneParam(ec, "string")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == STRING_), ec.Stk.Next)
}

func set_(ec *EC) {
	oneParam(ec, "set")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == SET_), ec.Stk.Next)
}

func list_(ec *EC) { // overrides? wait name conflict in Go, but ok since method no
	oneParam(ec, "list")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == LIST_), ec.Stk.Next)
}

func float_(ec *EC) {
	oneParam(ec, "float")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == FLOAT_), ec.Stk.Next)
}

func file_(ec *EC) {
	oneParam(ec, "file")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == FILE_), ec.Stk.Next)
}

func user_(ec *EC) {
	oneParam(ec, "user")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == USR_), ec.Stk.Next)
}

func leaf_(ec *EC) {
	oneParam(ec, "leaf")
	o := ec.Stk.Op
	isleaf := o != LIST_
	ec.Stk = boolNewNode(b2i(isleaf), ec.Stk.Next)
}

func get_(ec *EC) {
	// get: -> F
	// joy1: getsym(); readfactor();
	// Read one factor from the current input stream and push it.
	// Used by the lsplib Lisp REPL (and similar read loops): after the
	// current term's '.' has been scanned, get consumes the next factor
	// that appears in the file (Lisp forms are not separate Joy terms).
	getsym(ec)
	readFactor(ec)
}

// evals: S -> ...
// Parse string S as a Joy term (factors, optional trailing '.') and execute it
// on the current stack. Does not disturb the program input scanner — used by
// the interactive debugger for lines like  [ 2 3 + ] i
func evals_(ec *EC) {
	oneParam(ec, "evals")
	checkString(ec, "evals")
	s := ec.Stk.Val.(string)
	ec.Stk = ec.Stk.Next
	if err := evalJoyString(ec, s); err != nil {
		fmt.Printf("evals: %v\n", err)
	}
}

// scannerSnap holds enough scanner/lexer state to restore after evals.
type scannerSnap struct {
	ch         rune
	sym        int
	num        int64
	dbl        float64
	id         string
	linBuf     string
	lineLength int
	currentCol int
	lineNumber int
	fileName   string
	noRead     bool
	tokenLine  int
	tokenCol   int
}

func snapScanner(ec *EC) scannerSnap {
	return scannerSnap{
		ch: ec.Ch, sym: ec.Sym, num: ec.Num, dbl: ec.Dbl, id: ec.ID,
		linBuf: ec.Scanner.LinBuf, lineLength: ec.Scanner.LineLength,
		currentCol: ec.Scanner.CurrentCol, lineNumber: ec.Scanner.LineNumber,
		fileName: ec.Scanner.FileName, noRead: ec.Scanner.NoRead,
		tokenLine: ec.Scanner.TokenLine, tokenCol: ec.Scanner.TokenCol,
	}
}

func restoreScanner(ec *EC, s scannerSnap) {
	ec.Ch, ec.Sym, ec.Num, ec.Dbl, ec.ID = s.ch, s.sym, s.num, s.dbl, s.id
	ec.Scanner.LinBuf = s.linBuf
	ec.Scanner.LineLength = s.lineLength
	ec.Scanner.CurrentCol = s.currentCol
	ec.Scanner.LineNumber = s.lineNumber
	ec.Scanner.FileName = s.fileName
	ec.Scanner.NoRead = s.noRead
	ec.Scanner.TokenLine = s.tokenLine
	ec.Scanner.TokenCol = s.tokenCol
}

// evalJoyString parses and runs a one-line Joy term from s without reading
// the main program stream. Recoverable aborts are reported, not fatal.
func evalJoyString(ec *EC, s string) (err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	// Ensure a term terminator for readTerm.
	if !strings.HasSuffix(s, ".") {
		s = s + " ."
	}
	snap := snapScanner(ec)
	defer restoreScanner(ec, snap)

	// Buffer-only scan: never pull the next program/include line.
	ec.Scanner.NoRead = true
	ec.Scanner.LinBuf = s + " "
	ec.Scanner.LineLength = len(ec.Scanner.LinBuf)
	ec.Scanner.CurrentCol = 0
	ec.Scanner.LineNumber = 0
	ec.Scanner.FileName = ec.internFile("<evals>")
	ec.Ch = 0
	getch(ec)

	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(string); ok && (msg == "abort" || msg == "fail") {
				err = fmt.Errorf("aborted")
				return
			}
			panic(r)
		}
	}()

	getsym(ec)
	// Ordinary term path (same as main): readterm then exeterm.
	if ec.Sym == LIBRA || ec.Sym == HIDE || ec.Sym == MODULE {
		return fmt.Errorf("definitions not allowed in evals")
	}
	readterm(ec)
	if ec.Stk != nil && ec.Stk.Op == LIST_ {
		prog := ec.Stk.Val.(*Node)
		ec.Stk = ec.Stk.Next
		// Fast path: evals runs under the hook (DebugDepth>0) and should not
		// pay recover or re-enter the per-factor debugger.
		exetermFast(ec, prog)
	}
	return nil
}

func put_(ec *EC) {
	oneParam(ec, "put")
	// joy1: writefactor(stk, stdout); printf(" ")
	writefactor(ec.Stk, os.Stdout)
	fmt.Print(" ")
	ec.Stk = ec.Stk.Next
}

func putch_(ec *EC) {
	oneParam(ec, "putch")
	c := rune(getNumeric(ec.Stk))
	fmt.Printf("%c", c)
	ec.Stk = ec.Stk.Next
}

func putchars_(ec *EC) {
	oneParam(ec, "putchars")
	if ec.Verbose == 0 && ec.Scanner.ILevel > 0 {
		ec.Stk = ec.Stk.Next
		return
	}
	if ec.Stk.Op == STRING_ {
		fmt.Print(ec.Stk.Val.(string))
	} else if ec.Stk.Op == LIST_ {
		for p := ec.Stk.Val.(*Node); p != nil; p = p.Next {
			fmt.Printf("%c", rune(getNumeric(p)))
		}
	}
	ec.Stk = ec.Stk.Next
}

func getch_(ec *EC) {
	// read one char from stdin
	var buf [1]byte
	os.Stdin.Read(buf[:])
	ec.Stk = charNewNode(int64(buf[0]), ec.Stk)
}

func gets_(ec *EC) {
	// read line?
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	ec.Stk = strNewNode(strings.TrimRight(line, "\n"), ec.Stk)
}

func include_(ec *EC) {
	oneParam(ec, "include")
	checkString(ec, "include")
	filnam := ec.Stk.Val.(string)
	ec.Stk = ec.Stk.Next
	doInclude(ec, filnam)
}

func argv_(ec *EC) {
	// push list of args
	var n *Node
	for i := len(ec.Argv) - 1; i >= 0; i-- {
		n = strNewNode(ec.Argv[i], n)
	}
	ec.Stk = listNewNode(n, ec.Stk)
}

func argc_(ec *EC) {
	ec.Stk = intNewNode(int64(ec.Argc), ec.Stk)
}

func gc_(ec *EC) {
	// no-op in go
	fmt.Println("gc (noop in Go)")
}

func quit_(ec *EC) {
	// Same status as falling off the end of a file: 1 if this run already
	// aborted, otherwise 0. The REPL never sets scriptFailed.
	quit()
}

func abortexecution_(ec *EC) {
	abortExecution(ec)
}

// --- file I/O (joy1-compatible) ---

func requireFile(ec *EC, name string) *JoyFile {
	oneParam(ec, name)
	jf := asJoyFile(ec.Stk)
	if jf == nil || jf.F == nil {
		execError(ec, "file", name)
	}
	return jf
}

func fopen_(ec *EC) {
	// path mode fopen -> FILE
	twoParams(ec, "fopen")
	if ec.Stk.Op != STRING_ {
		execError(ec, "string", "fopen")
	}
	if ec.Stk.Next.Op != STRING_ {
		execError(ec, "string", "fopen")
	}
	mode := ec.Stk.Val.(string)
	path := ec.Stk.Next.Val.(string)
	var flag int
	switch mode {
	case "r":
		flag = os.O_RDONLY
	case "w":
		flag = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	case "a":
		flag = os.O_WRONLY | os.O_CREATE | os.O_APPEND
	case "r+":
		flag = os.O_RDWR
	case "w+":
		flag = os.O_RDWR | os.O_CREATE | os.O_TRUNC
	case "a+":
		flag = os.O_RDWR | os.O_CREATE | os.O_APPEND
	default:
		// allow raw modes loosely
		flag = os.O_RDWR | os.O_CREATE
	}
	f, err := os.OpenFile(path, flag, 0644)
	var jf *JoyFile
	if err != nil {
		jf = &JoyFile{F: nil, Name: "", Err: true}
	} else {
		jf = &JoyFile{F: f, Name: path}
	}
	ec.Stk = fileNewNode(jf, ec.Stk.Next.Next)
}

func fclose_(ec *EC) {
	oneParam(ec, "fclose")
	jf := asJoyFile(ec.Stk)
	if jf == nil {
		execError(ec, "file", "fclose")
	}
	if jf.F != nil {
		_ = jf.F.Close()
		jf.F = nil
	}
	ec.Stk = ec.Stk.Next
}

func fremove_(ec *EC) {
	oneParam(ec, "fremove")
	checkString(ec, "fremove")
	path := ec.Stk.Val.(string)
	err := os.Remove(path)
	ec.Stk = boolNewNode(b2i(err == nil), ec.Stk.Next)
}

func frename_(ec *EC) {
	// old new frename -> bool
	twoParams(ec, "frename")
	if ec.Stk.Op != STRING_ || ec.Stk.Next.Op != STRING_ {
		execError(ec, "two strings", "frename")
	}
	newp := ec.Stk.Val.(string)
	oldp := ec.Stk.Next.Val.(string)
	err := os.Rename(oldp, newp)
	ec.Stk = boolNewNode(b2i(err == nil), ec.Stk.Next.Next)
}

func fput_(ec *EC) {
	// FILE X fput -> FILE   (write factor + space)
	twoParams(ec, "fput")
	jf := asJoyFile(ec.Stk.Next)
	if jf == nil || jf.F == nil {
		execError(ec, "file", "fput")
	}
	writefactor(ec.Stk, jf.F)
	fmt.Fprint(jf.F, " ")
	ec.Stk = ec.Stk.Next // pop X, leave FILE
}

func fputch_(ec *EC) {
	// FILE N fputch -> FILE
	twoParams(ec, "fputch")
	if ec.Stk.Op != INTEGER_ && ec.Stk.Op != CHAR_ && ec.Stk.Op != BOOLEAN_ {
		execError(ec, "integer", "fputch")
	}
	ch := byte(getNumeric(ec.Stk))
	ec.Stk = ec.Stk.Next
	jf := requireFile(ec, "fputch")
	_, err := jf.F.Write([]byte{ch})
	if err != nil {
		jf.Err = true
	}
}

func fputchars_(ec *EC) {
	// FILE "s" fputchars -> FILE
	twoParams(ec, "fputchars")
	if ec.Stk.Op != STRING_ {
		execError(ec, "string", "fputchars")
	}
	s := ec.Stk.Val.(string)
	ec.Stk = ec.Stk.Next
	jf := asJoyFile(ec.Stk)
	if jf == nil || jf.F == nil {
		execError(ec, "file", "fputchars")
	}
	_, err := jf.F.WriteString(s)
	if err != nil {
		jf.Err = true
	}
}

func fputstring_(ec *EC) { fputchars_(ec) } // alias

func fwrite_(ec *EC) {
	// FILE [bytes] fwrite -> FILE
	twoParams(ec, "fwrite")
	if ec.Stk.Op != LIST_ {
		execError(ec, "list", "fwrite")
	}
	var buf []byte
	for p := ec.Stk.Val.(*Node); p != nil; p = p.Next {
		if p.Op != INTEGER_ && p.Op != CHAR_ {
			execError(ec, "numeric list", "fwrite")
		}
		buf = append(buf, byte(getNumeric(p)))
	}
	ec.Stk = ec.Stk.Next
	jf := requireFile(ec, "fwrite")
	_, err := jf.F.Write(buf)
	if err != nil {
		jf.Err = true
	}
}

func fread_(ec *EC) {
	// FILE n fread -> [bytes]   (replaces FILE)
	twoParams(ec, "fread")
	checkInteger(ec, "fread")
	count := int(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	jf := requireFile(ec, "fread")
	buf := make([]byte, count)
	n, err := jf.F.Read(buf)
	if err == io.EOF {
		jf.EOF = true
	} else if err != nil {
		jf.Err = true
	}
	// build list in order [b0 b1 ...]; joy1 builds reverse then list
	var lis *Node
	for i := n - 1; i >= 0; i-- {
		lis = intNewNode(int64(buf[i]), lis)
	}
	ec.Stk = listNewNode(lis, ec.Stk.Next)
}

func fseek_(ec *EC) {
	// FILE pos whence fseek -> FILE bool
	// joy1 pushes !!fseek so success (C 0) yields false.
	threeParams(ec, "fseek")
	checkInteger(ec, "fseek")
	whence := int(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	INTEGER2(ec, "fseek")
	pos := ec.Stk.Val.(int64)
	ec.Stk = ec.Stk.Next
	jf := requireFile(ec, "fseek")
	var w int
	switch whence {
	case 0:
		w = io.SeekStart
	case 1:
		w = io.SeekCurrent
	case 2:
		w = io.SeekEnd
	default:
		w = io.SeekStart
	}
	_, err := jf.F.Seek(pos, w)
	if err == nil {
		jf.EOF = false
	}
	// true if failed (matches !!fseek)
	ec.Stk = boolNewNode(b2i(err != nil), ec.Stk)
}

func ftell_(ec *EC) {
	// FILE ftell -> FILE I
	jf := requireFile(ec, "ftell")
	off, err := jf.F.Seek(0, io.SeekCurrent)
	if err != nil {
		jf.Err = true
		off = -1
	}
	ec.Stk = intNewNode(off, ec.Stk)
}

func fgets_(ec *EC) {
	// FILE fgets -> FILE "line"   (NULLARY — file stays under string)
	jf := requireFile(ec, "fgets")
	var b strings.Builder
	buf := make([]byte, 1)
	got := false
	for {
		n, err := jf.F.Read(buf)
		if n > 0 {
			got = true
			b.WriteByte(buf[0])
			if buf[0] == '\n' {
				break
			}
		}
		if err == io.EOF {
			jf.EOF = true
			break
		}
		if err != nil {
			jf.Err = true
			break
		}
	}
	s := b.String()
	if !got && jf.EOF {
		s = ""
	}
	ec.Stk = strNewNode(s, ec.Stk)
}

func fgetch_(ec *EC) {
	// FILE fgetch -> FILE C
	jf := requireFile(ec, "fgetch")
	var buf [1]byte
	n, err := jf.F.Read(buf[:])
	var ch int64
	if n > 0 {
		ch = int64(buf[0])
	}
	if err == io.EOF {
		jf.EOF = true
	} else if err != nil {
		jf.Err = true
	}
	ec.Stk = charNewNode(ch, ec.Stk)
}

func feof_(ec *EC) {
	// FILE feof -> FILE bool  (NULLARY)
	jf := requireFile(ec, "feof")
	ec.Stk = boolNewNode(b2i(jf.EOF), ec.Stk)
}

func ferror_(ec *EC) {
	// FILE ferror -> FILE bool
	jf := requireFile(ec, "ferror")
	ec.Stk = boolNewNode(b2i(jf.Err), ec.Stk)
}

func fflush_(ec *EC) {
	// FILE fflush -> FILE
	jf := requireFile(ec, "fflush")
	_ = jf.F.Sync()
}

func format_(ec *EC) {
	// N C width prec format -> S   (C one of d i o x X)
	fourParams(ec, "format")
	checkInteger(ec, "format")
	prec := int(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	INTEGER2(ec, "format")
	width := int(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	if ec.Stk.Op != CHAR_ {
		execError(ec, "character", "format")
	}
	spec := rune(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	NUMERICTYPE(ec, "format")
	num := getNumeric(ec.Stk)
	var verb string
	switch spec {
	case 'd', 'i':
		verb = "d"
	case 'o':
		verb = "o"
	case 'x':
		verb = "x"
	case 'X':
		verb = "X"
	default:
		execError(ec, "one of: d i o x X", "format")
	}
	// C: sprintf("%*.*ld" with last letter = spec) — Go's width/prec match.
	s := fmt.Sprintf("%*.*"+verb, width, prec, num)
	ec.Stk = strNewNode(s, ec.Stk.Next)
}

func formatf_(ec *EC) {
	// F C width prec formatf -> S   (C one of e E f g G)
	fourParams(ec, "formatf")
	checkInteger(ec, "formatf")
	prec := int(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	INTEGER2(ec, "formatf")
	width := int(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	if ec.Stk.Op != CHAR_ {
		execError(ec, "character", "formatf")
	}
	spec := rune(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	FLOAT(ec, "formatf")
	f := toFloat(ec.Stk)
	var verb string
	switch spec {
	case 'e', 'E', 'f', 'g', 'G':
		verb = string(spec)
	default:
		execError(ec, "one of: e E f g G", "formatf")
	}
	s := fmt.Sprintf("%*.*"+verb, width, prec, f)
	ec.Stk = strNewNode(s, ec.Stk.Next)
}

func strtol_(ec *EC) {
	// S I -> I  parse string as integer in base I
	twoParams(ec, "strtol")
	if ec.Stk.Op != INTEGER_ {
		execError(ec, "integer", "strtol")
	}
	base := int(ec.Stk.Val.(int64))
	if ec.Stk.Next.Op != STRING_ {
		execError(ec, "string", "strtol")
	}
	s := ec.Stk.Next.Val.(string)
	n, err := strconv.ParseInt(s, base, 64)
	if err != nil {
		// joy1 still converts a prefix; use 0 on total failure
		n = 0
	}
	ec.Stk = intNewNode(n, ec.Stk.Next.Next)
}

func strtod_(ec *EC) {
	oneParam(ec, "strtod")
	checkString(ec, "strtod")
	f, _ := strconv.ParseFloat(ec.Stk.Val.(string), 64)
	ec.Stk = floatNewNode(f, ec.Stk.Next)
}

func strtolist_(ec *EC) {
	// S -> L  list of the string's characters, first character first
	oneParam(ec, "strtolist")
	checkString(ec, "strtolist")
	s := ec.Stk.Val.(string)
	var head, tail *Node
	for i := 0; i < len(s); i++ {
		n := charNewNode(int64(s[i]), nil)
		if head == nil {
			head = n
			tail = n
		} else {
			tail.Next = n
			tail = n
		}
	}
	ec.Stk = listNewNode(head, ec.Stk.Next)
}

func listtostr_(ec *EC) {
	// L -> S  string of the list's characters
	oneParam(ec, "listtostr")
	checkList(ec, "listtostr")
	var b []byte
	for p := ec.Stk.Val.(*Node); p != nil; p = p.Next {
		if p.Op != CHAR_ {
			execError(ec, "character", "listtostr")
		}
		b = append(b, byte(p.Val.(int64)))
	}
	ec.Stk = strNewNode(string(b), ec.Stk.Next)
}

// unmktimeList builds joy time-struct list from a time.Time:
// [year mon mday hour min sec isdst yday wday]  (wday: Sun=7, Mon=1..Sat=6; yday 0-based)
func unmktimeList(t time.Time, isdst bool) *Node {
	wday := int64(t.Weekday()) // Sunday=0
	if wday == 0 {
		wday = 7
	}
	yday := int64(t.YearDay() - 1) // C tm_yday is 0-based
	// build list front-to-back by consing in reverse order
	var lis *Node
	lis = intNewNode(wday, lis)
	lis = intNewNode(yday, lis)
	lis = boolNewNode(b2i(isdst), lis)
	lis = intNewNode(int64(t.Second()), lis)
	lis = intNewNode(int64(t.Minute()), lis)
	lis = intNewNode(int64(t.Hour()), lis)
	lis = intNewNode(int64(t.Day()), lis)
	lis = intNewNode(int64(t.Month()), lis)
	lis = intNewNode(int64(t.Year()), lis)
	return lis
}

func decodeTimeList(lis *Node) time.Time {
	// defaults zero; fill from list fields in joy order
	year, mon, mday := 1900, 1, 1
	hour, min, sec := 0, 0, 0
	p := lis
	if p != nil && p.Op == INTEGER_ {
		year = int(p.Val.(int64))
		p = p.Next
	}
	if p != nil && p.Op == INTEGER_ {
		mon = int(p.Val.(int64))
		p = p.Next
	}
	if p != nil && p.Op == INTEGER_ {
		mday = int(p.Val.(int64))
		p = p.Next
	}
	if p != nil && p.Op == INTEGER_ {
		hour = int(p.Val.(int64))
		p = p.Next
	}
	if p != nil && p.Op == INTEGER_ {
		min = int(p.Val.(int64))
		p = p.Next
	}
	if p != nil && p.Op == INTEGER_ {
		sec = int(p.Val.(int64))
		p = p.Next
	}
	// isdst, yday, wday ignored by mktime-equivalent Date
	return time.Date(year, time.Month(mon), mday, hour, min, sec, 0, time.Local)
}

func localIsDST(t time.Time) bool {
	// Go has no Time.IsDST; compare offset to the standard (non-DST) offset for the year.
	jan := time.Date(t.Year(), 1, 1, 12, 0, 0, 0, t.Location())
	jul := time.Date(t.Year(), 7, 1, 12, 0, 0, 0, t.Location())
	_, janOff := jan.Zone()
	_, julOff := jul.Zone()
	_, off := t.Zone()
	std := janOff
	if julOff < janOff {
		std = julOff // southern hemisphere: standard is the smaller offset
	}
	// northern: standard is winter (jan) offset
	if janOff <= julOff {
		std = janOff
	}
	return off != std
}

func localtime_(ec *EC) {
	oneParam(ec, "localtime")
	checkInteger(ec, "localtime")
	sec := ec.Stk.Val.(int64)
	t := time.Unix(sec, 0).Local()
	ec.Stk = listNewNode(unmktimeList(t, localIsDST(t)), ec.Stk.Next)
}

func gmtime_(ec *EC) {
	oneParam(ec, "gmtime")
	checkInteger(ec, "gmtime")
	sec := ec.Stk.Val.(int64)
	t := time.Unix(sec, 0).UTC()
	ec.Stk = listNewNode(unmktimeList(t, false), ec.Stk.Next)
}

func mktime_(ec *EC) {
	oneParam(ec, "mktime")
	checkList(ec, "mktime")
	lis := ec.Stk.Val.(*Node)
	t := decodeTimeList(lis)
	ec.Stk = intNewNode(t.Unix(), ec.Stk.Next)
}

func strftime_(ec *EC) {
	// [time-struct] S strftime -> S'
	twoParams(ec, "strftime")
	checkString(ec, "strftime")
	fmtStr := ec.Stk.Val.(string)
	ec.Stk = ec.Stk.Next
	checkList(ec, "strftime")
	t := decodeTimeList(ec.Stk.Val.(*Node))
	// Map a few POSIX conversion specs used in tests / common code
	repl := []struct{ from, layout string }{
		{"%Y", "2006"},
		{"%m", "01"},
		{"%d", "02"},
		{"%H", "15"},
		{"%M", "04"},
		{"%S", "05"},
		{"%y", "06"},
	}
	out := fmtStr
	for _, r := range repl {
		out = strings.ReplaceAll(out, r.from, t.Format(r.layout))
	}
	ec.Stk = strNewNode(out, ec.Stk.Next)
}

// float more
func exp_(ec *EC) {
	oneParam(ec, "exp")
	FLOAT(ec, "exp")
	ec.Stk = floatNewNode(math.Exp(toFloat(ec.Stk)), ec.Stk.Next)
}
func log_(ec *EC) {
	oneParam(ec, "log")
	FLOAT(ec, "log")
	ec.Stk = floatNewNode(math.Log(toFloat(ec.Stk)), ec.Stk.Next)
}
func log10_(ec *EC) {
	oneParam(ec, "log10")
	FLOAT(ec, "log10")
	ec.Stk = floatNewNode(math.Log10(toFloat(ec.Stk)), ec.Stk.Next)
}
func sinh_(ec *EC) {
	oneParam(ec, "sinh")
	FLOAT(ec, "sinh")
	ec.Stk = floatNewNode(math.Sinh(toFloat(ec.Stk)), ec.Stk.Next)
}
func cosh_(ec *EC) {
	oneParam(ec, "cosh")
	FLOAT(ec, "cosh")
	ec.Stk = floatNewNode(math.Cosh(toFloat(ec.Stk)), ec.Stk.Next)
}
func tanh_(ec *EC) {
	oneParam(ec, "tanh")
	FLOAT(ec, "tanh")
	ec.Stk = floatNewNode(math.Tanh(toFloat(ec.Stk)), ec.Stk.Next)
}
func tan_(ec *EC) {
	oneParam(ec, "tan")
	FLOAT(ec, "tan")
	ec.Stk = floatNewNode(math.Tan(toFloat(ec.Stk)), ec.Stk.Next)
}
func asin_(ec *EC) {
	oneParam(ec, "asin")
	FLOAT(ec, "asin")
	ec.Stk = floatNewNode(math.Asin(toFloat(ec.Stk)), ec.Stk.Next)
}
func acos_(ec *EC) {
	oneParam(ec, "acos")
	FLOAT(ec, "acos")
	ec.Stk = floatNewNode(math.Acos(toFloat(ec.Stk)), ec.Stk.Next)
}
func atan_(ec *EC) {
	oneParam(ec, "atan")
	FLOAT(ec, "atan")
	ec.Stk = floatNewNode(math.Atan(toFloat(ec.Stk)), ec.Stk.Next)
}
func atan2_(ec *EC) {
	twoParams(ec, "atan2")
	FLOAT2(ec, "atan2")
	y := toFloat(ec.Stk.Next)
	x := toFloat(ec.Stk)
	ec.Stk = floatNewNode(math.Atan2(y, x), ec.Stk.Next.Next)
}
func pow_(ec *EC) {
	twoParams(ec, "pow")
	FLOAT2(ec, "pow")
	ec.Stk = floatNewNode(math.Pow(toFloat(ec.Stk.Next), toFloat(ec.Stk)), ec.Stk.Next.Next)
}
func trunc_(ec *EC) {
	// F -> I  truncate toward zero as integer
	oneParam(ec, "trunc")
	FLOAT(ec, "trunc")
	ec.Stk = intNewNode(int64(math.Trunc(toFloat(ec.Stk))), ec.Stk.Next)
}
func modf_(ec *EC) {
	// F -> G H  (G fractional, H integer-as-float on top)
	oneParam(ec, "modf")
	FLOAT(ec, "modf")
	f := toFloat(ec.Stk)
	integ, frac := math.Modf(f)
	// joy1: UNARY frac, then NULLARY integer part
	ec.Stk = floatNewNode(frac, ec.Stk.Next)
	ec.Stk = floatNewNode(integ, ec.Stk)
}
func frexp_(ec *EC) {
	oneParam(ec, "frexp")
	FLOAT(ec, "frexp")
	f := toFloat(ec.Stk)
	frac, exp := math.Frexp(f)
	ec.Stk = intNewNode(int64(exp), floatNewNode(frac, ec.Stk.Next))
}
func ldexp_(ec *EC) {
	twoParams(ec, "ldexp")
	FLOAT(ec, "ldexp")
	INTEGER2(ec, "ldexp")
	frac := toFloat(ec.Stk.Next)
	exp := int(ec.Stk.Val.(int64))
	ec.Stk = floatNewNode(math.Ldexp(frac, exp), ec.Stk.Next.Next)
}

// set ops more? max min for nums
func max_(ec *EC) {
	// joy1: floats as float; same types; CHAR pair stays CHAR
	twoParams(ec, "max")
	if floatable2(ec) {
		a := toFloat(ec.Stk.Next)
		b := toFloat(ec.Stk)
		if a > b {
			ec.Stk = floatNewNode(a, ec.Stk.Next.Next)
		} else {
			ec.Stk = floatNewNode(b, ec.Stk.Next.Next)
		}
		return
	}
	same2Types(ec, "max")
	NUMERICTYPE(ec, "max")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	rest := ec.Stk.Next.Next
	var v int64
	if a > b {
		v = a
	} else {
		v = b
	}
	if ec.Stk.Op == CHAR_ {
		ec.Stk = charNewNode(v, rest)
	} else {
		ec.Stk = intNewNode(v, rest)
	}
}

func min_(ec *EC) {
	twoParams(ec, "min")
	if floatable2(ec) {
		a := toFloat(ec.Stk.Next)
		b := toFloat(ec.Stk)
		if a < b {
			ec.Stk = floatNewNode(a, ec.Stk.Next.Next)
		} else {
			ec.Stk = floatNewNode(b, ec.Stk.Next.Next)
		}
		return
	}
	same2Types(ec, "min")
	NUMERICTYPE(ec, "min")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	rest := ec.Stk.Next.Next
	var v int64
	if a < b {
		v = a
	} else {
		v = b
	}
	if ec.Stk.Op == CHAR_ {
		ec.Stk = charNewNode(v, rest)
	} else {
		ec.Stk = intNewNode(v, rest)
	}
}

// symbol table etc
func name_(ec *EC) {
	// name: sym -> "sym"  (USR name, ANON/builtin name, or type label for literals)
	oneParam(ec, "name")
	var nm string
	switch ec.Stk.Op {
	case USR_:
		nm = ec.Stk.Val.(*Entry).Name
	case ANON_FUNCT_:
		nm = nameOfProc(ec.Stk.Val.(func(*EC)))
	default:
		nm = opername(int(ec.Stk.Op))
	}
	ec.Stk = strNewNode(nm, ec.Stk.Next)
}

func intern_(ec *EC) {
	oneParam(ec, "intern")
	checkString(ec, "intern")
	ec.ID = ec.Stk.Val.(string)
	lookup(ec)
	loc := resolveEntry(ec.Location)
	if loc.Proc != nil {
		ec.Stk = anonNewNode(loc.Proc, ec.Stk.Next)
	} else {
		ec.Stk = usrNewNode(loc, ec.Stk.Next)
	}
}

func body_(ec *EC) {
	oneParam(ec, "body")
	if ec.Stk.Op != USR_ {
		execError(ec, "user defined", "body")
	}
	e := ec.Stk.Val.(*Entry)
	ec.Stk = listNewNode(e.Body, ec.Stk.Next)
}

func undefs_(ec *EC) {
	// push list of undefined
	var n *Node
	for i := 1; i < len(ec.SymTab); i++ { // skip sentinel
		e := ec.SymTab[i]
		if e.Body == nil && e.Proc == nil && e.Alias == nil && !e.IsModule {
			n = strNewNode(e.Name, n)
		}
	}
	ec.Stk = listNewNode(n, ec.Stk)
}

// setopt: V "name" setopt  (name on top)
// getopt: "name" getopt -> V
// Options: autoput, echo, undeferror, tracegc, debug, debugdepth (int);
//
//	debughook (quotation list — body stored, empty list clears).
func setopt_(ec *EC) {
	twoParams(ec, "setopt")
	if ec.Stk.Op != STRING_ {
		execError(ec, "string", "setopt")
	}
	name := strings.ToLower(ec.Stk.Val.(string))
	val := ec.Stk.Next
	ec.Stk = ec.Stk.Next.Next
	setoptApply(ec, name, val)
}

func getopt_(ec *EC) {
	oneParam(ec, "getopt")
	if ec.Stk.Op != STRING_ {
		execError(ec, "string", "getopt")
	}
	name := strings.ToLower(ec.Stk.Val.(string))
	ec.Stk = ec.Stk.Next
	getoptPush(ec, name)
}

func setoptApply(ec *EC, name string, val *Node) {
	switch name {
	case "autoput":
		if val.Op != INTEGER_ && val.Op != BOOLEAN_ && val.Op != CHAR_ {
			execError(ec, "integer", "setopt autoput")
		}
		ec.AutoPut = int(getNumeric(val))
	case "echo":
		if val.Op != INTEGER_ && val.Op != BOOLEAN_ && val.Op != CHAR_ {
			execError(ec, "integer", "setopt echo")
		}
		ec.EchoFlag = int(getNumeric(val))
	case "undeferror":
		if val.Op != INTEGER_ && val.Op != BOOLEAN_ && val.Op != CHAR_ {
			execError(ec, "integer", "setopt undeferror")
		}
		ec.UndefError = int(getNumeric(val))
	case "tracegc":
		if val.Op != INTEGER_ && val.Op != BOOLEAN_ && val.Op != CHAR_ {
			execError(ec, "integer", "setopt tracegc")
		}
		ec.TraceGC = int(getNumeric(val))
	case "debug":
		if val.Op != INTEGER_ && val.Op != BOOLEAN_ && val.Op != CHAR_ {
			execError(ec, "integer", "setopt debug")
		}
		ec.Debug = int(getNumeric(val))
		updateExecPath(ec)
	case "debugdepth":
		if val.Op != INTEGER_ && val.Op != BOOLEAN_ && val.Op != CHAR_ {
			execError(ec, "integer", "setopt debugdepth")
		}
		ec.DebugRecLimit = int(getNumeric(val))
	case "debughook":
		if val.Op != LIST_ {
			execError(ec, "quotation", "setopt debughook")
		}
		// Store program body of the quotation (same as former setdebughook).
		ec.DebugHook = val.Val.(*Node)
		updateExecPath(ec)
	default:
		execError(ec, "known option name", "setopt")
	}
}

func getoptPush(ec *EC, name string) {
	switch name {
	case "autoput":
		ec.Stk = intNewNode(int64(ec.AutoPut), ec.Stk)
	case "echo":
		ec.Stk = intNewNode(int64(ec.EchoFlag), ec.Stk)
	case "undeferror":
		ec.Stk = intNewNode(int64(ec.UndefError), ec.Stk)
	case "tracegc":
		ec.Stk = intNewNode(int64(ec.TraceGC), ec.Stk)
	case "debug":
		ec.Stk = intNewNode(int64(ec.Debug), ec.Stk)
	case "debugdepth":
		ec.Stk = intNewNode(int64(ec.DebugRecLimit), ec.Stk)
	case "debughook":
		// Push a quotation list wrapping the hook body (or empty []).
		ec.Stk = listNewNode(ec.DebugHook, ec.Stk)
	default:
		execError(ec, "known option name", "getopt")
	}
}

// debugframe: -> [ file line col name ]
// Describes the factor about to run (only meaningful inside the debug hook).
func debugframe_(ec *EC) {
	frame := buildDebugFrame(ec)
	if frame != nil {
		frame.Next = ec.Stk
		ec.Stk = frame
	}
}

// debugforce: -> B  true when the hook was entered for a runtime error break.
func debugforce_(ec *EC) {
	ec.Stk = boolNewNode(b2i(ec.DebugForceStop), ec.Stk)
}

// debugerror: -> S  last runtime error message ("" if none).
func debugerror_(ec *EC) {
	ec.Stk = strNewNode(ec.DebugErrorMsg, ec.Stk)
}

func help_(ec *EC) {
	// joy1 help1_: list all symbol names whose first char != '_'
	helpList(ec, false)
}

func help1_(ec *EC)   { helpList(ec, false) }
func h_help1_(ec *EC) { helpList(ec, true) } // names that start with '_'

func helpList(ec *EC, underscoreOnly bool) {
	// joy1: walk symtab from end to start, print names with name[0] REL '_'.
	// We also skip re-registrations of the same name so the first definition
	// (closest to joy1's single optable entry) is the one that appears,
	// and print in reverse of that first-seen order.
	seen := make(map[string]bool)
	var names []string
	for i := 1; i < len(ec.SymTab); i++ {
		e := ec.SymTab[i]
		if e == nil || e.Name == "" {
			continue
		}
		isUnder := e.Name[0] == '_'
		if underscoreOnly != isUnder {
			continue
		}
		if seen[e.Name] {
			continue
		}
		seen[e.Name] = true
		names = append(names, e.Name)
	}
	column := 0
	for i := len(names) - 1; i >= 0; i-- {
		nm := names[i]
		nameLen := len(nm) + 1
		if column+nameLen > 72 {
			fmt.Println()
			column = 0
		}
		fmt.Printf("%s ", nm)
		column += nameLen
	}
	fmt.Println()
}

func manual_list_(ec *EC) {
	// build list of manuals
	var n *Node
	for i := len(optable) - 1; i >= 0; i-- {
		o := optable[i]
		if o.name == "" || strings.HasPrefix(o.name, " ") {
			continue
		}
		tmp := strNewNode(o.messg2, nil)
		tmp = strNewNode(o.messg1, tmp)
		tmp = strNewNode(o.name, tmp)
		n = listNewNode(tmp, n)
	}
	ec.Stk = listNewNode(n, ec.Stk)
}

func manual_list_aux_(ec *EC) { manual_list_(ec) }

func plain_manual_(ec *EC) {
	// print all
	for _, o := range optable {
		if o.name == "" || o.name[0] == ' ' {
			continue
		}
		fmt.Printf("%s      :  %s\n%s\n\n", o.name, o.messg1, o.messg2)
	}
}

func html_manual_(ec *EC)  { plain_manual_(ec) /* stub */ }
func latex_manual_(ec *EC) { plain_manual_(ec) }

func helpdetail_(ec *EC) {
	// [S1 S2 ..] helpdetail  — print brief help for each symbol
	// joy1: USR_ prints body; otherwise optable[op] (type tag index!),
	// so a string factor shows the " string type" entry, not a name lookup.
	oneParam(ec, "HELP")
	checkList(ec, "HELP")
	fmt.Println()
	for p := ec.Stk.Val.(*Node); p != nil; p = p.Next {
		if p.Op == USR_ {
			e := p.Val.(*Entry)
			fmt.Printf("%s  ==\n    ", e.Name)
			writeterm(e.Body, os.Stdout)
			fmt.Println()
		} else if p.Op == ANON_FUNCT_ {
			// goy stores builtins as ANON_FUNCT_; resolve by proc name
			printHelpdetailName(nameOfProc(p.Val.(func(*EC))))
		} else {
			// joy1: optable[(int)n->op]
			printHelpdetailOp(int(p.Op))
		}
		fmt.Println()
	}
	ec.Stk = ec.Stk.Next
}

func printHelpdetailName(nm string) {
	for _, o := range optable {
		if o.name == nm {
			fmt.Printf("%s        :   %s.\n%s\n", o.name, o.messg1, o.messg2)
			return
		}
	}
	fmt.Printf("%s\n", nm)
}

func printHelpdetailOp(op int) {
	if op >= 0 && op < len(optable) {
		o := optable[op]
		fmt.Printf("%s        :   %s.\n%s\n", o.name, o.messg1, o.messg2)
		return
	}
	fmt.Printf("?\n")
}

func symtabmax_(ec *EC)   { ec.Stk = intNewNode(1000000, ec.Stk) } // dynamic in Go (no fixed SYMTABMAX)
func symtabindex_(ec *EC) { ec.Stk = intNewNode(int64(ec.SymTabIndex), ec.Stk) }
func memorymax_(ec *EC)   { ec.Stk = intNewNode(MEMORYMAX, ec.Stk) }
func memoryindex_(ec *EC) { ec.Stk = intNewNode(0, ec.Stk) /* no mem in go */ }
func conts_(ec *EC) {
	// joy1: LIST_NEWNODE(LIST_NEWNODE(conts->u.lis->next, conts->next), stk)
	// At top level that yields [[]], which is non-null. Match that when Conts is unset.
	if ec.Conts == nil {
		empty := &Node{Op: LIST_, Val: (*Node)(nil)}
		ec.Stk = listNewNode(empty, ec.Stk)
		return
	}
	ec.Stk = listNewNode(ec.Conts, ec.Stk)
}
func stdin_(ec *EC) {
	ec.Stk = fileNewNode(&JoyFile{F: os.Stdin, Name: "stdin"}, ec.Stk)
}
func stdout_(ec *EC) {
	ec.Stk = fileNewNode(&JoyFile{F: os.Stdout, Name: "stdout"}, ec.Stk)
}
func stderr_(ec *EC) {
	ec.Stk = fileNewNode(&JoyFile{F: os.Stderr, Name: "stderr"}, ec.Stk)
}
func __dump_(ec *EC) {
	// joy1 exposed the dump scratch stack; goy no longer has one.
	ec.Stk = listNewNode(nil, ec.Stk)
}

// now register all in init
func init() {
	initOptableFull()
	initProcNames()
}

func initOptableFull() {
	optable = []optEntry{} // reset
	register := func(name string, proc func(*EC), m1, m2 string) {
		optable = append(optable, optEntry{name, proc, m1, m2})
	}
	// register in order, the first 12 are special, but we don't care much
	register("__ILLEGAL", dummy, "->", "internal")
	register("__COPIED", dummy, "->", "gc")
	register("__USR", dummy, "usg", "user")
	register("__ANON_FUNCT", dummy, "->", "anon")
	register(" truth value type", dummy, "->  B",
		"The type of truth values false and true.")
	register(" character type", dummy, "->  C",
		"The type of characters.")
	register(" integer type", dummy, "->  I",
		"The type of negative, zero or positive integers.")
	register(" set type", dummy, "->  {...}",
		"The type of sets of small non-negative integers.")
	register(" string type", dummy, "->  \"...\" ",
		"The type of strings of characters. Literals are written inside double quotes.\nExamples: \"\"  \"A\"  \"hello world\" \"123\".\nUnix style escapes are accepted.")
	register(" list type", dummy, "->  [...]",
		"The type of lists of values of any type (including lists),\nor of expressions consisting of operators that eventually reduce to values.")
	register(" float type", dummy, "->  F",
		"The type of floating-point numbers.")
	register(" file type", dummy, "->  FILE:",
		"The type of references to open I/O streams.")

	register("false", false_, "->  false", "Pushes false")
	register("true", true_, "->  true", "Pushes true")
	register("maxint", maxint_, "->  maxint", "")
	register("setsize", setsize_, "->  setsize", "")
	register("stack", stack_, ".. -> .. [..]", "")
	register("__symtabmax", symtabmax_, "->", "")
	register("__symtabindex", symtabindex_, "->", "")
	register("__dump", __dump_, "->", "")
	register("conts", conts_, "->  [[P]..]", "")
	// autoput/echo/undeferror getters: inilib  "name" getopt  DEFINEs
	register("undefs", undefs_, "->", "")
	register("clock", clock_, "->  I", "")
	register("time", time_, "->  I", "")
	register("rand", rand_, "-> I", "")
	register("__memorymax", memorymax_, "->", "")
	register("stdin", stdin_, "->  S", "")
	register("stdout", stdout_, "->  S", "")
	register("stderr", stderr_, "->  S", "")

	// operators start
	register("id", id_, "->", "id")
	register("dup", dup_, "X -> X X", "")
	register("swap", swap_, "X Y -> Y X", "")
	register("rollup", rollup_, "X Y Z -> Z X Y", "")
	register("rolldown", rolldown_, "X Y Z -> Y Z X", "")
	register("rotate", rotate_, "X Y Z -> Z Y X", "")
	register("popd", popd_, "X Y -> X", "")
	register("dupd", dupd_, "X Y -> X X Y", "")
	register("swapd", swapd_, "X Y Z -> Y X Z", "")
	register("rollupd", rollupd_, "", "")
	register("rolldownd", rolldownd_, "", "")
	register("rotated", rotated_, "", "")
	register("pop", pop_, "X ->", "")
	register("body", body_, "U -> [P]", "")
	register("choice", choice_, "B T F -> X", "")
	register("cons", cons_, "A X -> B", "")
	register("or", or_, "X Y -> Z", "")
	register("xor", xor_, "X Y -> Z", "")
	register("and", and_, "X Y -> Z", "")
	register("not", not_, "X -> Y", "")
	register("+", plus_, "M I -> N", "")
	register("-", minus_, "M I -> N", "")
	register("*", mul_, "I J -> K", "")
	register("/", divide_, "I J -> K", "")
	register("rem", rem_, "I J -> K", "")
	register("div", div_, "I J -> K L", "")
	register("sign", sign_, "N1 -> N2", "")
	register("neg", neg_, "I -> J", "")
	register("ord", ord_, "C -> I", "")
	register("chr", chr_, "I -> C", "")
	register("abs", abs_, "N1 -> N2", "")
	register("acos", acos_, "F -> G", "")
	register("asin", asin_, "F -> G", "")
	register("atan", atan_, "F -> G", "")
	register("atan2", atan2_, "F G -> H", "")
	register("ceil", ceil_, "F -> G", "")
	register("cos", cos_, "F -> G", "")
	register("cosh", cosh_, "F -> G", "")
	register("exp", exp_, "F -> G", "")
	register("floor", floor_, "F -> G", "")
	register("frexp", frexp_, "F -> G I", "")
	register("ldexp", ldexp_, "F I -> G", "")
	register("log", log_, "F -> G", "")
	register("log10", log10_, "F -> G", "")
	register("modf", modf_, "F -> G H", "")
	register("pow", pow_, "F G -> H", "")
	register("sin", sin_, "F -> G", "")
	register("sinh", sinh_, "F -> G", "")
	register("sqrt", sqrt_, "F -> G", "")
	register("tan", func(ec *EC) {
		oneParam(ec, "tan")
		FLOAT(ec, "tan")
		ec.Stk = floatNewNode(math.Tan(toFloat(ec.Stk)), ec.Stk.Next)
	}, "F->G", "")
	register("tanh", tanh_, "F -> G", "")
	register("trunc", trunc_, "F -> G", "")
	register("localtime", localtime_, "I -> T", "")
	register("gmtime", gmtime_, "I -> T", "")
	register("mktime", mktime_, "T -> I", "")
	register("strftime", strftime_, "T S -> S", "")
	register("strtol", strtol_, "S I -> I", "")
	register("strtod", strtod_, "S -> F", "")
	register("strtolist", strtolist_, "S -> L", "List of the characters in S, first character first.")
	register("listtostr", listtostr_, "L -> S", "String of the characters in L.")
	register("format", format_, "N C I -> S", "")
	register("formatf", formatf_, "F C I -> S", "")
	register("srand", srand_, "I -> ", "")
	register("pred", pred_, "M -> N", "")
	register("succ", succ_, "M -> N", "")
	register("max", max_, "N1 N2 -> N", "")
	register("min", min_, "N1 N2 -> N", "")
	register("fclose", fclose_, "S -> S", "")
	register("feof", feof_, "S -> S B", "True after a read on S returned no data because the stream ended. A read that returns the last bytes leaves this false. fseek clears it.")
	register("ferror", ferror_, "S -> S B", "")
	register("fflush", fflush_, "S -> S", "")
	register("fgetch", fgetch_, "S -> S C", "")
	register("fgets", fgets_, "S I -> S S", "")
	register("file", file_, "->  F", "file type")
	register("filter", filter_, "A [B] -> A", "")
	register("first", first_, "A -> X", "")
	register("float", float_, "->  F", "")
	register("floor", floor_, "F -> G", "")
	register("fold", fold_, "A [C] V0 -> V", "")
	register("fopen", fopen_, "S S -> S", "")
	register("format", format_, "", "")
	register("formatf", formatf_, "", "")
	register("fput", fput_, "S X -> S", "")
	register("fputch", fputch_, "S C -> S", "")
	register("fputchars", fputchars_, "S \"abc..\" -> S", "The string abc.. is written to the current position of stream S.")
	register("fputstring", fputchars_, "S \"abc..\" -> S", "alias of fputchars")
	register("fread", fread_, "S I -> L", "I bytes are read from stream S and returned as a list of integers. The stream is replaced by that list. A short read does not set feof.")
	register("fremove", fremove_, "S -> S B", "")
	register("frename", frename_, "S1 S2 -> S B", "")
	register("frexp", frexp_, "", "")
	register("fseek", fseek_, "S I I -> S B", "Seek stream S. A successful seek clears the end-of-file flag.")
	register("ftell", ftell_, "S -> S I", "")
	register("fwrite", fwrite_, "S X I -> S", "")
	register("gc", gc_, "->", "")
	register("genrec", genrec_, "[B] [T] [R1] [R2] -> ...", "")
	register("=", eql_, "X Y -> B", "Numeric or string-form equality (joy1 COMPREL).")
	register("equal", equal_, "X Y -> B", "Structural equality.")
	register("!=", neql_, "X Y -> B", "")
	register(">", greater_, "X Y -> B", "")
	register(">=", geql_, "X Y -> B", "")
	register("<", less_, "X Y -> B", "")
	register("<=", leql_, "X Y -> B", "")
	register("geql", geql_, "X Y -> B", "")
	register("get", get_, "F -> X", "")
	register("evals", evals_, "S -> ...", "Parse and execute Joy term from string (does not use program input).")
	register("getenv", getenv_, "S -> S", "")
	register("argc", argc_, "-> I", "")
	register("argv", argv_, "-> A", "")
	// __settracegc / settracegc: inilib DEFINEs → "tracegc" setopt
	register("gmtime", gmtime_, "", "")
	register("greater", greater_, "X Y -> B", "")
	register("has", has_, "A X -> B", "")
	register("compare", compare_, "X Y -> I", "")
	register("help", help_, "->", "")
	register("helpdetail", helpdetail_, "[ S1  S2  .. ]", "Gives brief help on each symbol S in the list.")
	register("i", i_, " [P] -> ...", "")
	register("id", id_, "", "")
	register("ifchar", ifchar_, "X [T] [E] ->", "")
	register("iffile", iffile_, "", "")
	register("iffloat", iffloat_, "", "")
	register("ifinteger", ifinteger_, "", "")
	register("iflist", iflist_, "", "")
	register("iflogical", iflogical_, "", "")
	register("ifset", ifset_, "", "")
	register("ifstring", ifstring_, "", "")
	register("ifte", ifte_, "[B] [T] [E] ->", "")
	register("in", in_, "X A -> B", "")
	register("include", include_, "S ->", "")
	register("infra", infra_, "L1 [P] -> L2", "")
	register("integer", integer_, "X -> B", "")
	register("char", char_, "X -> B", "")
	register("intern", intern_, "S -> X", "")
	register("ldexp", ldexp_, "", "")
	register("leaf", leaf_, "X -> B", "")
	register("leql", leql_, "X Y -> B", "")
	register("less", less_, "X Y -> B", "")
	register("linrec", linrec_, "[I] [T] [R1] [R2] ->", "")
	register("binrec", binrec_, "[B] [T] [R1] [R2] ->", "")
	register("list", list_, "->  L", "")
	register("localtime", localtime_, "", "")
	register("log10", log10_, "", "")
	register("log", log_, "", "")
	register("logical", logical_, "->  B", "")
	register("manual_list", manual_list_aux_, "->", "")
	register("map", map_, "A [P] -> A", "")
	register("max", max_, "", "")
	register("maxint", maxint_, "", "")
	register("min", min_, "", "")
	register("minus", minus_, "", "")
	register("mktime", mktime_, "", "")
	register("modf", modf_, "", "")
	register("mul", mul_, "", "")
	register("name", name_, "X -> S", "")
	register("neg", neg_, "", "")
	register("neql", neql_, "X Y -> B", "")
	register("not", not_, "", "")
	register("null", null_, "X -> B", "")
	register("nullary", nullary_, "X [P] -> X R", "")
	register("of", of_, "I A -> X", "")
	register("at", at_, "A I -> X", "")
	register("opcase", opcase_, "X [..] -> Y", "")
	register("or", or_, "", "")
	register("ord", ord_, "", "")
	register("plus", plus_, "", "")
	register("pop", pop_, "", "")
	register("popd", popd_, "", "")
	register("pow", pow_, "", "")
	register("pred", pred_, "", "")
	register("primrec", primrec_, "X [I] [C] -> R", "")
	register("put", put_, "X ->", "")
	register("putch", putch_, "C ->", "")
	register("putchars", putchars_, "X ->", "")
	register("quit", quit_, "->", "")
	register("rand", rand_, "", "")
	register("rem", rem_, "", "")
	register("rest", rest_, "A -> R", "")
	register("rolldown", rolldown_, "", "")
	register("rolldownd", rolldownd_, "", "")
	register("rollup", rollup_, "", "")
	// rollupd etc dup removed
	register("rotate", rotate_, "", "")
	register("rotated", rotated_, "", "")
	register("set", set_, "->  {...}", "")
	// setautoput/setecho/setdebug/… : inilib  "name" setopt  DEFINEs
	register("debugframe", debugframe_, "-> [file line col name]", "Current factor location/name inside the debug hook.")
	register("debugforce", debugforce_, "-> B", "True when the debug hook was entered for a runtime error.")
	register("debugerror", debugerror_, "-> S", "Last runtime error message (empty if none).")
	register("setopt", setopt_, "V \"name\" ->", "Set interpreter option (autoput,echo,undeferror,tracegc,debug,debughook).")
	register("getopt", getopt_, "\"name\" -> V", "Get interpreter option value.")
	register("setsize", setsize_, "", "")
	register("sign", sign_, "", "")
	register("sin", sin_, "", "")
	register("sinh", sinh_, "", "")
	register("size", size_, "A -> I", "")
	register("small", small_, "X -> B", "")
	register("some", some_, "A [B] -> B", "")
	register("all", all_, "A [B] -> B", "")
	register("split", split_, "A [B] -> A1 A2", "")
	register("abort", abortexecution_, "->", "")
	register("sqrt", sqrt_, "", "")
	register("srand", srand_, "", "")
	register("stack", stack_, "", "")
	register("stderr", stderr_, "", "")
	register("stdin", stdin_, "", "")
	register("stdout", stdout_, "", "")
	register("step", step_, "A [P] ->", "")
	register("strftime", strftime_, "", "")
	register("string", string_, "->  S", "")
	register("strtod", strtod_, "", "")
	register("strtolist", strtolist_, "S -> L", "")
	register("listtostr", listtostr_, "L -> S", "")
	register("strtol", strtol_, "", "")
	register("succ", succ_, "", "")
	register("swap", swap_, "", "")
	register("swapd", swapd_, "", "")
	register("swons", swons_, "A X -> B", "")
	register("symtabindex", symtabindex_, "", "")
	register("symtabmax", symtabmax_, "", "")
	register("system", system_, "S ->", "")
	register("tailrec", tailrec_, "[I] [T] [R1] ->", "")
	register("take", take_, "A I -> A1", "")
	register("drop", drop_, "A I -> A1", "")
	register("tan", tan_, "", "")
	register("tanh", tanh_, "", "")
	register("term-flag", term_flag_, "I -> I", "")
	register("term-raw", term_raw_, "->", "")
	register("term-restore", term_restore_, "->", "")
	register("term-setflag", term_setflag_, "I I -> I", "")
	register("term-size", term_size_, "-> I I", "")
	register("term-suspend", term_suspend_, "->", "")
	register("ternary", ternary_, "X Y Z [P] -> X Y Zp", "")
	register("time", time_, "", "")
	register("times", times_, "N [P] ->", "")
	register("treegenrec", treegenrec_, "T [O1] [O2] [C] -> ...", "")
	register("treerec", treerec_, "T [O1] [O2] -> ...", "")
	register("treestep", treestep_, "T [P] ->", "")
	register("true", true_, "", "")
	register("trunc", trunc_, "", "")
	register("unary", unary_, "X [P] -> R", "")
	register("unary2", unary2_, "X1 X2 [P] -> R1 R2", "")
	register("unary3", unary3_, "", "")
	register("unary4", unary4_, "", "")
	register("uncons", uncons_, "A -> X R", "")
	register("undefs", undefs_, "", "")
	register("unstack", unstack_, "[X Y ..] -> ..Y X", "")
	register("unswons", unswons_, "A -> R X", "")
	register("user", user_, "X -> B", "")
	register("while", while_, "[B] [D] ->", "")
	register("x", x_, "[P] -> ...", "")
	register("xor", xor_, "", "")

	// some missing like app11 app12 etc, add a few more
	register("app1", app1_, "X [P] -> R", "")
	register("app2", app2_, "X Y [P] -> R1 R2", "")
	register("app3", unary3_, "X Y Z [P] -> R1 R2 R3", "")
	register("app4", unary4_, "W X Y Z [P] -> R1 R2 R3 R4", "")
	register("app11", app11_, "X Y [P] -> R", "")
	register("app12", app12_, "X Y Z [P] -> R1 R2", "")
	register("binary", binary_, "X Y [P] -> X Yp", "")
	register("cleave", cleave_, "X [P] [Q] -> Xp Xq", "")
	register("construct", construct_, "[P1]..[Pn] [Q] -> R1..Rn", "")
	register("dip", dip_, "X [P] -> ... X", "")
	register("enconcat", enconcat_, "S1 X S2 -> S3", "")
	register("concat", concat_, "S1 S2 -> S3", "")
	// branch already
	register("branch", branch_, "B [T] [F] ->", "")
	// case etc
	register("case", case_, "X [..] -> R", "")
	register("cond", cond_, "[..] ->", "")
	register("condlinrec", condlinrec_, "", "")
	register("condnestrec", condnestrec_, "", "")
	register("_", uscore_, "-> S", "")
}

func uscore_(ec *EC) {
	ec.Stk = strNewNode("_", ec.Stk)
}

// remaining missing simple ones can be added, e.g.
func unstack_(ec *EC) {
	oneParam(ec, "unstack")
	checkList(ec, "unstack")
	ec.Stk = ec.Stk.Val.(*Node)
}

func x_(ec *EC) {
	// [P] x -> ... [P]  — execute P without removing the quotation
	oneParam(ec, "x")
	oneQuote(ec, "x")
	prog := ec.Stk.Val.(*Node)
	// leave [P] on the stack; body runs above it
	exeterm(ec, prog)
}

func app11_(ec *EC) {
	// X Y [P] -> R  — joy1: app1 then drop one item under the top result
	threeParams(ec, "app11")
	oneQuote(ec, "app11")
	app1_(ec)
	if ec.Stk != nil && ec.Stk.Next != nil {
		ec.Stk.Next = ec.Stk.Next.Next
	}
}

// Now the main logic for definitions and loop

// *d variants == [op] dip
func rollupd_(ec *EC) {
	// X Y Z W -> Z X Y W
	fourParams(ec, "rollupd")
	w := ec.Stk
	ec.Stk = w.Next
	rollup_(ec)
	ec.Stk = newNode(w.Op, w.Val, ec.Stk)
}
func rolldownd_(ec *EC) {
	// X Y Z W -> Y Z X W
	fourParams(ec, "rolldownd")
	w := ec.Stk
	ec.Stk = w.Next
	rolldown_(ec)
	ec.Stk = newNode(w.Op, w.Val, ec.Stk)
}
func rotated_(ec *EC) {
	// X Y Z W -> Z Y X W
	fourParams(ec, "rotated")
	w := ec.Stk
	ec.Stk = w.Next
	rotate_(ec)
	ec.Stk = newNode(w.Op, w.Val, ec.Stk)
}

// stubs for missing ops to make build succeed
func filter_(ec *EC) {
	// A [B] filter -> A1  keep members for which B yields true
	twoParams(ec, "filter")
	oneQuote(ec, "filter")
	prog := ec.Stk.Val.(*Node)
	agg := ec.Stk.Next
	below := agg.Next
	if agg.Op != LIST_ {
		execError(ec, "list", "filter")
	}
	var head, tail *Node
	for p := agg.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, below)
		exeterm(ec, prog)
		ok := ec.Stk != nil && (ec.Stk.Op != BOOLEAN_ || ec.Stk.Val.(int64) != 0)
		// drop the boolean (or whatever B left on top)
		if ec.Stk != nil {
			ec.Stk = ec.Stk.Next
		}
		if ok {
			nn := newNode(p.Op, p.Val, nil)
			if head == nil {
				head = nn
				tail = nn
			} else {
				tail.Next = nn
				tail = nn
			}
		}
	}
	ec.Stk = listNewNode(head, below)
}
func getenv_(ec *EC) {
	oneParam(ec, "getenv")
	checkString(ec, "getenv")
	val, ok := os.LookupEnv(ec.Stk.Val.(string))
	if !ok {
		// joy1 pushes getenv's NULL as the string "(null)" when printed / stored
		val = "(null)"
	}
	ec.Stk = strNewNode(val, ec.Stk.Next)
}
func split_(ec *EC) {
	// A [B] split -> A1 A2  (A1 pass B, A2 fail; A2 on top)
	twoParams(ec, "split")
	oneQuote(ec, "split")
	prog := ec.Stk.Val.(*Node)
	agg := ec.Stk.Next
	below := agg.Next
	if agg.Op != LIST_ {
		execError(ec, "list", "split")
	}
	var yesH, yesT, noH, noT *Node
	append := func(yes bool, p *Node) {
		nn := newNode(p.Op, p.Val, nil)
		if yes {
			if yesH == nil {
				yesH, yesT = nn, nn
			} else {
				yesT.Next = nn
				yesT = nn
			}
		} else {
			if noH == nil {
				noH, noT = nn, nn
			} else {
				noT.Next = nn
				noT = nn
			}
		}
	}
	for p := agg.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, below)
		exeterm(ec, prog)
		ok := ec.Stk != nil && (ec.Stk.Op != BOOLEAN_ || ec.Stk.Val.(int64) != 0)
		if ec.Stk != nil {
			ec.Stk = ec.Stk.Next
		}
		append(ok, p)
	}
	// yes under, no on top
	ec.Stk = listNewNode(noH, listNewNode(yesH, below))
}
func step_(ec *EC) {
	twoParams(ec, "step")
	oneQuote(ec, "step")
	prog := ec.Stk.Val.(*Node)
	agg := ec.Stk.Next
	ec.Stk = agg.Next
	switch agg.Op {
	case LIST_:
		for p := agg.Val.(*Node); p != nil; p = p.Next {
			ec.Stk = newNode(p.Op, p.Val, ec.Stk)
			exeterm(ec, prog)
		}
	case STRING_:
		s := agg.Val.(string)
		for _, c := range s {
			ec.Stk = charNewNode(int64(c), ec.Stk)
			exeterm(ec, prog)
		}
	case SET_:
		s := agg.Val.(int64)
		for i := int64(0); i < SETSIZE; i++ {
			if s&(1<<i) != 0 {
				ec.Stk = intNewNode(i, ec.Stk)
				exeterm(ec, prog)
			}
		}
	default:
		execError(ec, "aggregate needed", "step")
	}
}

// --- terminal primitives (goy extension; used by goy/lib/term.joy) ---

func term_raw_(ec *EC) {
	fd := int(os.Stdin.Fd())
	// Soft no-op when stdin is not a terminal (pipes, batch tests).
	if !term.IsTerminal(fd) {
		return
	}
	state, err := term.GetState(fd)
	if err != nil {
		execError(ec, "terminal", "term-raw")
		return
	}
	if ec.TermOrigState == nil {
		ec.TermOrigState = state
	}
	raw, err := term.MakeRaw(fd)
	if err != nil {
		execError(ec, "raw terminal", "term-raw")
		return
	}
	ec.TermState = raw
	ec.CatchCtrlC = 1
	ec.CatchCtrlZ = 1
}

func term_restore_(ec *EC) {
	if ec.TermOrigState == nil {
		return
	}
	fd := int(os.Stdin.Fd())
	_ = term.Restore(fd, ec.TermOrigState)
	ec.TermState = nil
	ec.TermOrigState = nil
}

func term_flag_(ec *EC) {
	oneParam(ec, "term-flag")
	checkInteger(ec, "term-flag")
	slot := int(ec.Stk.Val.(int64))
	var val int64
	switch slot {
	case 0:
		val = ec.CatchCtrlC
	case 1:
		val = ec.CatchCtrlZ
	}
	ec.Stk = intNewNode(val, ec.Stk.Next)
}

func term_setflag_(ec *EC) {
	twoParams(ec, "term-setflag")
	checkInteger(ec, "term-setflag")
	// top = value, next = slot (match remote order: I I term-setflag with value on top)
	value := getNumeric(ec.Stk)
	if ec.Stk.Next.Op != INTEGER_ && ec.Stk.Next.Op != CHAR_ && ec.Stk.Next.Op != BOOLEAN_ {
		execError(ec, "integer", "term-setflag")
	}
	slot := int(ec.Stk.Next.Val.(int64))
	var old int64
	switch slot {
	case 0:
		old = ec.CatchCtrlC
		ec.CatchCtrlC = value
	case 1:
		old = ec.CatchCtrlZ
		ec.CatchCtrlZ = value
	}
	ec.Stk = intNewNode(old, ec.Stk.Next.Next)
}

func term_suspend_(ec *EC) {
	_ = syscall.Kill(syscall.Getpid(), syscall.SIGSTOP)
}

func term_size_(ec *EC) {
	w, h, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		w, h = 80, 24
	}
	ec.Stk = intNewNode(int64(h), ec.Stk)
	ec.Stk = intNewNode(int64(w), ec.Stk)
}

func system_(ec *EC) {
	// "command" system ->  (runs shell command; no result pushed)
	oneParam(ec, "system")
	checkString(ec, "system")
	cmd := ec.Stk.Val.(string)
	ec.Stk = ec.Stk.Next
	c := exec.Command("sh", "-c", cmd)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	_ = c.Run()
}
