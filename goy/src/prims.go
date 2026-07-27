package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"bufio"
	"math/rand"
	"time"
)

func dummy(ec *EC) {}

func false_(ec *EC) { ec.Stk = boolNewNode(0, ec.Stk) }
func true_(ec *EC)  { ec.Stk = boolNewNode(1, ec.Stk) }

func maxint_(ec *EC) { ec.Stk = intNewNode(MAXINT, ec.Stk) }
func setsize_(ec *EC) { ec.Stk = intNewNode(SETSIZE, ec.Stk) }

func stack_(ec *EC) { ec.Stk = listNewNode(ec.Stk, ec.Stk) } // note: this pushes copy of current stk as list? wait original pushes the stk list

func id_(ec *EC) { /* nop */ }

func dup_(ec *EC) {
	oneParam("dup")
	ec.Stk = newNode(ec.Stk.Op, ec.Stk.Val, ec.Stk)
}

func pop_(ec *EC) {
	oneParam("pop")
	ec.Stk = ec.Stk.Next
}

func swap_(ec *EC) {
	twoParams("swap")
	a := ec.Stk
	b := a.Next
	a.Next = b.Next
	b.Next = a
	ec.Stk = b
}

func cons_(ec *EC) {
	twoParams("cons")
	aggr := ec.Stk
	elem := ec.Stk.Next
	rest := elem.Next
	switch aggr.Op {
	case LIST_:
		newlis := newNode(elem.Op, elem.Val, aggr.Val.(*Node))
		ec.Stk = listNewNode(newlis, rest)
	case SET_:
		if elem.Op != CHAR_ && elem.Op != INTEGER_ && elem.Op != BOOLEAN_ {
			execError("small numeric", "cons")
		}
		bit := elem.Val.(int64)
		if bit < 0 || bit >= SETSIZE {
			execError("small numeric", "cons")
		}
		s := aggr.Val.(int64) | (1 << bit)
		ec.Stk = setNewNode(s, rest)
	case STRING_:
		if elem.Op != CHAR_ {
			execError("character", "cons")
		}
		s := string(rune(elem.Val.(int64))) + aggr.Val.(string)
		ec.Stk = strNewNode(s, rest)
	default:
		execError("aggregate", "cons")
	}
}

func uncons_(ec *EC) {
	oneParam("uncons")
	switch ec.Stk.Op {
	case STRING_:
		s := ec.Stk.Val.(string)
		if s == "" {
			execError("non-empty string", "uncons")
		}
		first := charNewNode(int64(rune(s[0])), ec.Stk.Next)
		rest := strNewNode(s[1:], first)
		ec.Stk = rest
	case LIST_:
		l := ec.Stk.Val.(*Node)
		if l == nil {
			execError("non-empty list", "uncons")
		}
		rest := l.Next
		elem := &Node{Op: l.Op, Val: l.Val}
		ec.Stk = listNewNode(rest, newNode(elem.Op, elem.Val, ec.Stk.Next))
	default:
		execError("list or string", "uncons")
	}
}

func first_(ec *EC) {
	oneParam("first")
	x := ec.Stk
	ec.Stk = ec.Stk.Next
	switch x.Op {
	case LIST_:
		l := x.Val.(*Node)
		if l == nil {
			execError("non empty", "first")
		}
		ec.Stk = newNode(l.Op, l.Val, ec.Stk)
	case STRING_:
		s := x.Val.(string)
		if s == "" {
			execError("non empty", "first")
		}
		ec.Stk = charNewNode(int64(rune(s[0])), ec.Stk)
	default:
		execError("non-empty aggregate", "first")
	}
}

func rest_(ec *EC) {
	oneParam("rest")
	x := ec.Stk
	ec.Stk = ec.Stk.Next
	switch x.Op {
	case LIST_:
		l := x.Val.(*Node)
		if l == nil {
			execError("non empty", "rest")
		}
		ec.Stk = listNewNode(l.Next, ec.Stk)
	case STRING_:
		s := x.Val.(string)
		if s == "" {
			execError("non empty", "rest")
		}
		ec.Stk = strNewNode(s[1:], ec.Stk)
	default:
		execError("non-empty aggregate", "rest")
	}
}

func i_(ec *EC) {
	oneParam("i")
	oneQuote("i")
	prog := ec.Stk.Val.(*Node)
	ec.Stk = ec.Stk.Next
	exeterm(prog)
}

func dip_(ec *EC) {
	// X [P] -> ... X  — hide X, run P, restore X (Go local, not Dump)
	twoParams("dip")
	oneQuote("dip")
	prog := ec.Stk.Val.(*Node)
	x := ec.Stk.Next
	ec.Stk = x.Next
	exeterm(prog)
	ec.Stk = newNode(x.Op, x.Val, ec.Stk)
}

func dupd_(ec *EC) {
	// Y Z -> Y Y Z  == [dup] dip
	twoParams("dupd")
	z := ec.Stk
	ec.Stk = z.Next
	dup_(ec)
	ec.Stk = newNode(z.Op, z.Val, ec.Stk)
}

func popd_(ec *EC) {
	// Y Z -> Z  == [pop] dip
	twoParams("popd")
	z := ec.Stk
	ec.Stk = z.Next
	pop_(ec)
	ec.Stk = newNode(z.Op, z.Val, ec.Stk)
}

func swapd_(ec *EC) {
	// X Y Z -> Y X Z  == [swap] dip
	threeParams("swapd")
	z := ec.Stk
	ec.Stk = z.Next
	swap_(ec)
	ec.Stk = newNode(z.Op, z.Val, ec.Stk)
}

func rollup_(ec *EC) {
	// X Y Z -> Z X Y  (Y on top). joy1: GTERNARY(Z); GNULLARY(X); GNULLARY(Y)
	threeParams("rollup")
	Z := ec.Stk
	Y := Z.Next
	X := Y.Next
	rest := X.Next
	Y.Next = X
	X.Next = Z
	Z.Next = rest
	ec.Stk = Y
}

func rolldown_(ec *EC) {
	// X Y Z -> Y Z X  (X on top)
	threeParams("rolldown")
	Z := ec.Stk
	Y := Z.Next
	X := Y.Next
	rest := X.Next
	X.Next = Z
	Z.Next = Y
	Y.Next = rest
	ec.Stk = X
}

func rotate_(ec *EC) {
	// X Y Z -> Z Y X  (X on top)
	threeParams("rotate")
	Z := ec.Stk
	Y := Z.Next
	X := Y.Next
	rest := X.Next
	X.Next = Y
	Y.Next = Z
	Z.Next = rest
	ec.Stk = X
}

func choice_(ec *EC) {
	threeParams("choice")
	// B T F -> X
	F := ec.Stk
	T := F.Next
	B := T.Next
	if B.Op != BOOLEAN_ {
		execError("boolean","choice")
	}
	if B.Val.(int64) != 0 {
		ec.Stk = newNode(T.Op, T.Val, B.Next)
	} else {
		ec.Stk = newNode(F.Op, F.Val, B.Next)
	}
}

func or_(ec *EC) {
	twoParams("or")
	same2Types("or")
	switch ec.Stk.Next.Op {
	case SET_:
		a := ec.Stk.Next.Val.(int64)
		b := ec.Stk.Val.(int64)
		ec.Stk = setNewNode(a|b, ec.Stk.Next.Next)
	case BOOLEAN_, CHAR_, INTEGER_:
		a := ec.Stk.Next.Val.(int64) != 0
		b := ec.Stk.Val.(int64) != 0
		res := int64(0)
		if a || b { res=1 }
		ec.Stk = boolNewNode(res, ec.Stk.Next.Next)
	default:
		execError("bool or set","or")
	}
}

func and_(ec *EC) {
	twoParams("and")
	same2Types("and")
	switch ec.Stk.Next.Op {
	case SET_:
		a := ec.Stk.Next.Val.(int64)
		b := ec.Stk.Val.(int64)
		ec.Stk = setNewNode(a&b, ec.Stk.Next.Next)
	case BOOLEAN_, CHAR_, INTEGER_:
		a := ec.Stk.Next.Val.(int64) != 0
		b := ec.Stk.Val.(int64) != 0
		res := int64(0)
		if a && b { res=1 }
		ec.Stk = boolNewNode(res, ec.Stk.Next.Next)
	default:
		execError("bool or set", "and")
	}
}

func xor_(ec *EC) {
	twoParams("xor")
	same2Types("xor")
	switch ec.Stk.Next.Op {
	case SET_:
		a := ec.Stk.Next.Val.(int64)
		b := ec.Stk.Val.(int64)
		ec.Stk = setNewNode(a^b, ec.Stk.Next.Next)
	case BOOLEAN_, CHAR_, INTEGER_:
		a := ec.Stk.Next.Val.(int64) != 0
		b := ec.Stk.Val.(int64) != 0
		res := int64(0)
		if a != b { res = 1 }
		ec.Stk = boolNewNode(res, ec.Stk.Next.Next)
	default:
		execError("bool or set", "xor")
	}
}

func not_(ec *EC) {
	oneParam("not")
	switch ec.Stk.Op {
	case SET_:
		// ~ but within setsize? original uses !? for sets not is complement?
		// in C: for sets not uses ~ but masked? see later
		s := ec.Stk.Val.(int64)
		ec.Stk = setNewNode(^s & ((1<<SETSIZE)-1), ec.Stk.Next)
	case BOOLEAN_, CHAR_, INTEGER_:
		v := ec.Stk.Val.(int64)
		if v == 0 {
			ec.Stk = boolNewNode(1, ec.Stk.Next)
		} else {
			ec.Stk = boolNewNode(0, ec.Stk.Next)
		}
	default:
		execError("bool or set", "not")
	}
}

func plus_(ec *EC) {
	twoParams("+")
	if floatable2() {
		a := numToFloat(ec.Stk.Next)
		b := numToFloat(ec.Stk)
		ec.Stk = floatNewNode(a+b, ec.Stk.Next.Next)
		return
	}
	INTEGERS2("+")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	ec.Stk = intNewNode(a+b, ec.Stk.Next.Next)
}



func minus_(ec *EC) {
	twoParams("-")
	if floatable2() {
		a := numToFloat(ec.Stk.Next)
		b := numToFloat(ec.Stk)
		ec.Stk = floatNewNode(a-b, ec.Stk.Next.Next)
		return
	}
	INTEGERS2("-")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	ec.Stk = intNewNode(a-b, ec.Stk.Next.Next)
}

func mul_(ec *EC) {
	twoParams("*")
	if floatable2() {
		a := numToFloat(ec.Stk.Next)
		b := numToFloat(ec.Stk)
		ec.Stk = floatNewNode(a*b, ec.Stk.Next.Next)
		return
	}
	INTEGERS2("*")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	ec.Stk = intNewNode(a*b, ec.Stk.Next.Next)
}

func divide_(ec *EC) {
	twoParams("/")
	if floatable2() {
		a := numToFloat(ec.Stk.Next)
		b := numToFloat(ec.Stk)
		if b == 0 { execError("non-zero","/") }
		ec.Stk = floatNewNode(a/b, ec.Stk.Next.Next)
		return
	}
	INTEGERS2("/")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	if b == 0 { execError("non-zero","/") }
	ec.Stk = intNewNode(a/b, ec.Stk.Next.Next)
}

func rem_(ec *EC) {
	twoParams("rem")
	INTEGERS2("rem")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	if b == 0 { execError("non-zero","rem") }
	ec.Stk = intNewNode(a%b, ec.Stk.Next.Next)
}

func div_(ec *EC) {
	// I J div -> K L  (quotient K under remainder L)
	twoParams("div")
	INTEGERS2("div")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	if b == 0 {
		execError("non-zero", "div")
	}
	q, r := a/b, a%b
	rest := ec.Stk.Next.Next
	ec.Stk = intNewNode(r, intNewNode(q, rest))
}

func sign_(ec *EC) {
	oneParam("sign")
	NUMERICTYPE("sign")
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
	oneParam("neg")
	switch ec.Stk.Op {
	case INTEGER_, CHAR_, BOOLEAN_:
		ec.Stk = floatNewNode(-float64(ec.Stk.Val.(int64)), ec.Stk.Next)
	case FLOAT_:
		ec.Stk = floatNewNode(-ec.Stk.Val.(float64), ec.Stk.Next)
	default:
		execError("float or integer", "neg")
	}
}

func abs_(ec *EC) {
	oneParam("abs")
	FLOAT("abs") // allows int float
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
	oneParam("ord")
	NUMERICTYPE("ord")
	// result int
	ec.Stk = intNewNode(getNumeric(ec.Stk), ec.Stk.Next)
}

func chr_(ec *EC) {
	oneParam("chr")
	NUMERICTYPE("chr")
	ec.Stk = charNewNode(getNumeric(ec.Stk), ec.Stk.Next)
}

func succ_(ec *EC) {
	oneParam("succ")
	NUMERICTYPE("succ")
	switch ec.Stk.Op {
	case INTEGER_, CHAR_, BOOLEAN_:
		ec.Stk = intNewNode(ec.Stk.Val.(int64)+1, ec.Stk.Next)
	case FLOAT_:
		ec.Stk = floatNewNode(ec.Stk.Val.(float64)+1, ec.Stk.Next)
	}
}

func pred_(ec *EC) {
	oneParam("pred")
	NUMERICTYPE("pred")
	switch ec.Stk.Op {
	case INTEGER_, CHAR_, BOOLEAN_:
		ec.Stk = intNewNode(ec.Stk.Val.(int64)-1, ec.Stk.Next)
	case FLOAT_:
		ec.Stk = floatNewNode(ec.Stk.Val.(float64)-1, ec.Stk.Next)
	}
}

// Add more math funcs using math pkg
func sin_(ec *EC) {
	oneParam("sin")
	FLOAT("sin")
	ec.Stk = floatNewNode(math.Sin(toFloat(ec.Stk)), ec.Stk.Next)
}


func cos_(ec *EC) {
	oneParam("cos"); FLOAT("cos")
	ec.Stk = floatNewNode(math.Cos(toFloat(ec.Stk)), ec.Stk.Next)
}

func sqrt_(ec *EC) {
	oneParam("sqrt"); FLOAT("sqrt")
	ec.Stk = floatNewNode(math.Sqrt(toFloat(ec.Stk)), ec.Stk.Next)
}

// ... we can add dozens more similarly: floor, log, etc.

func floor_(ec *EC) {
	oneParam("floor"); FLOAT("floor")
	ec.Stk = floatNewNode(math.Floor(toFloat(ec.Stk)), ec.Stk.Next)
}

func ceil_(ec *EC) {
	oneParam("ceil"); FLOAT("ceil")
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

func rand_(ec *EC) {
	ec.Stk = intNewNode(int64(rand.Int31()), ec.Stk)
}

func srand_(ec *EC) {
	oneParam("srand"); checkInteger("srand")
	rand.Seed(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
}

// list ops more
func size_(ec *EC) {
	oneParam("size")
	switch ec.Stk.Op {
	case STRING_:
		ec.Stk = intNewNode(int64(len(ec.Stk.Val.(string))), ec.Stk.Next)
	case LIST_:
		n := 0
		for p := ec.Stk.Val.(*Node); p != nil; p = p.Next { n++ }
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
		execError("aggregate","size")
	}
}

func concat_(ec *EC) {
	twoParams("concat")
	same2Types("concat")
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
		execError("two lists or strings", "concat")
	}
}

func enconcat_(ec *EC) {
	// X S T -> U  U is S and T with X inserted between (== swapd cons concat)
	// stack: X under S under T (T on top)
	threeParams("enconcat")
	t := ec.Stk
	s := t.Next
	x := s.Next
	rest := x.Next
	if s.Op != t.Op {
		execError("same types", "enconcat")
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
			execError("char or string", "enconcat")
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
		execError("list, string or set", "enconcat")
	}
}


func swons_(ec *EC) {
	twoParams("swons")
	elem := ec.Stk
	aggr := ec.Stk.Next
	rest := aggr.Next
	ec.Stk = &Node{Op: aggr.Op, Val: aggr.Val, Next: &Node{Op: elem.Op, Val: elem.Val, Next: rest}}
	cons_(ec)
}

func unswons_(ec *EC) {
	oneParam("unswons")
	listOrString("unswons", ec.Stk)
	t := ec.Stk
	ec.Stk = ec.Stk.Next
	if t.Op == STRING_ {
		s := t.Val.(string)
		if s == "" {
			execError("non-empty string", "unswons")
		}
		first := rune(s[0])
		rest := string(s[1:])
		ec.Stk = charNewNode(int64(first), strNewNode(rest, ec.Stk))
		return
	}
	lis := t.Val.(*Node)
	if lis == nil {
		execError("nonempty", "unswons")
	}
	restL := lis.Next
	first := &Node{Op: lis.Op, Val: lis.Val}
	restNode := listNewNode(restL, ec.Stk)
	ec.Stk = newNode(first.Op, first.Val, restNode)
}

func drop_(ec *EC) {
	twoParams("drop")
	INTEGER2("drop")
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
		execError("list or string","drop")
	}
	p := lis.Val.(*Node)
	for i := int64(0); i < k && p != nil; i++ {
		p = p.Next
	}
	ec.Stk = listNewNode(p, ec.Stk)
}


func take_(ec *EC) {
	twoParams("take")
	INTEGER2("take")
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
		if int(k) > len(s) { k = int64(len(s)) }
		ec.Stk = strNewNode(s[:k], ec.Stk)
		return
	}
	if lis.Op != LIST_ {
		ec.Stk = lis.Next
		execError("list", "take")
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
	twoParams("at")
	if ec.Stk.Op != INTEGER_ || ec.Stk.Val.(int64) < 0 {
		execError("non-negative integer", "at")
	}
	idx := ec.Stk.Val.(int64)
	agg := ec.Stk.Next
	rest := agg.Next
	switch agg.Op {
	case STRING_:
		s := agg.Val.(string)
		i := int(idx)
		if i < 0 || i >= len(s) {
			execError("valid index", "at")
		}
		ec.Stk = charNewNode(int64(s[i]), rest)
	case LIST_:
		p := agg.Val.(*Node)
		if p == nil {
			execError("non-empty list", "at")
		}
		for i := int64(0); i < idx; i++ {
			if p.Next == nil {
				execError("valid index", "at")
			}
			p = p.Next
		}
		ec.Stk = newNode(p.Op, p.Val, rest)
	case SET_:
		// I-th member in ascending bit order
		bits := agg.Val.(int64)
		if bits == 0 {
			execError("non-empty set", "at")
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
		execError("valid index", "at")
	default:
		execError("aggregate", "at")
	}
}

func of_(ec *EC) {
	// I A of -> X   (aggregate on top) == swap at
	twoParams("of")
	agg := ec.Stk
	idx := agg.Next
	rest := idx.Next
	ec.Stk = newNode(idx.Op, idx.Val, newNode(agg.Op, agg.Val, rest))
	at_(ec)
}

func index_(ec *EC) { /* alias? */ at_(ec) } // sometimes

func opcase_(ec *EC) {
	// complicated, for type dispatch
	twoParams("opcase")
	oneQuote("opcase")
	// [ [B] [I] [S] [etc] ]  X  opcase   applies the matching
	// for simplicity implement basic
	lis := ec.Stk.Val.(*Node) // the cases list
	X := ec.Stk.Next
	ec.Stk = X.Next
	// find matching type
	typ := X.Op
	for p := lis; p != nil; p = p.Next {
		if p.Op != LIST_ { continue }
		caseL := p.Val.(*Node)
		if caseL == nil { continue }
		if caseL.Op == typ || (caseL.Op == INTEGER_ && (typ == CHAR_ || typ == BOOLEAN_)) { // loose
			// exec the rest of case
			exeterm(caseL.Next)
			return
		}
	}
	// default? or error
}

func ifte_(ec *EC) {
	threeParams("ifte")
	THREEQUOTES("ifte")
	elseB := ec.Stk.Val.(*Node)
	thenB := ec.Stk.Next.Val.(*Node)
	ifB := ec.Stk.Next.Next.Val.(*Node)
	savedStk := ec.Stk.Next.Next.Next
	ec.Stk = savedStk
	exeterm(ifB)
	which := ec.Stk
	ec.Stk = savedStk
	t := false
	if which.Op == BOOLEAN_ {
		t = which.Val.(int64) != 0
	} else {
		t = which != nil
	}
	if t {
		exeterm(thenB)
	} else {
		exeterm(elseB)
	}
}


func branch_(ec *EC) {
	threeParams("branch")
	// B [T] [F] -> ...
	twoQuotes("branch")
	F := ec.Stk.Val.(*Node)
	T := ec.Stk.Next.Val.(*Node)
	B := ec.Stk.Next.Next
	ec.Stk = B.Next
	if (B.Op == BOOLEAN_ && B.Val.(int64) != 0) || B.Op != BOOLEAN_ {
		exeterm(T)
	} else {
		exeterm(F)
	}
}

func ifchar_(ec *EC) { iftype(CHAR_, ec) }
func ifinteger_(ec *EC) { iftype(INTEGER_, ec) }
func iffloat_(ec *EC) { iftype(FLOAT_, ec) }
func ifstring_(ec *EC) { iftype(STRING_, ec) }
func iflist_(ec *EC) { iftype(LIST_, ec) }
func iflogical_(ec *EC) { iftype(BOOLEAN_, ec) }
func ifset_(ec *EC) { iftype(SET_, ec) }
func iffile_(ec *EC) { iftype(FILE_, ec) }

func iftype(typ Operator, ec *EC) {
	twoParams("iftype")
	twoQuotes("iftype")
	F := ec.Stk.Val.(*Node)
	T := ec.Stk.Next.Val.(*Node)
	X := ec.Stk.Next.Next
	ec.Stk = X.Next
	if X.Op == typ {
		exeterm(T)
	} else {
		exeterm(F)
	}
}

func cond_(ec *EC) {
	// joy1: each non-default case is [[B] T1 T2 ...]; run body of [B] as condition;
	// if true, run T1.. as a program. Last case is default [D1 D2 ...] with no B.
	oneParam("cond")
	checkList("cond")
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
			exeterm(body.Val.(*Node))
		} else {
			// single non-quote factor as a one-node program
			nxt := body.Next
			body.Next = nil
			exeterm(body)
			body.Next = nxt
		}
		truthy := stackTruthy(ec.Stk)
		ec.Stk = saved
		if truthy {
			if body.Next != nil {
				exeterm(body.Next)
			}
			return
		}
	}
	// default (last element)
	if p != nil && p.Op == LIST_ && p.Val != nil {
		ec.Stk = saved
		exeterm(p.Val.(*Node))
	} else {
		ec.Stk = saved
	}
}

// stackTruthy matches the Joy convention used by ifte_/branch_: a
// top-of-stack boolean value of 0 (false) is falsy; everything else
// (including non-boolean items left on the stack) is truthy.
func stackTruthy(n *Node) bool {
	if n == nil {
		return false
	}
	if n.Op == BOOLEAN_ {
		return n.Val.(int64) != 0
	}
	return true
}


func while_(ec *EC) {
	// [B] [P] while — B and P are quotes; data under them.
	// Each iteration: restore data, run B; if true restore data, run P, keep result as data.
	twoParams("while")
	twoQuotes("while")
	doQ := ec.Stk.Val.(*Node)
	testQ := ec.Stk.Next.Val.(*Node)
	data := ec.Stk.Next.Next
	for {
		ec.Stk = data
		exeterm(testQ)
		if ec.Stk != nil && ec.Stk.Op == BOOLEAN_ && ec.Stk.Val.(int64) == 0 {
			break
		}
		if ec.Stk == nil {
			break
		}
		ec.Stk = data
		exeterm(doQ)
		data = ec.Stk
	}
	ec.Stk = data
}

func times_(ec *EC) {
	twoParams("times")
	oneQuote("times")
	if ec.Stk.Next.Op != INTEGER_ {
		execError("integer", "times")
	}
	n := ec.Stk.Next.Val.(int64)
	prog := ec.Stk.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next
	for i := int64(0); i < n; i++ {
		exeterm(prog)
	}
}

func infra_(ec *EC) {
	twoParams("infra")
	oneQuote("infra")
	prog := ec.Stk.Val.(*Node)
	lis := ec.Stk.Next
	ec.Stk = lis.Next
	if lis.Op != LIST_ {
		execError("list needed", "infra")
	}
	savedStk := ec.Stk
	ec.Stk = lis.Val.(*Node)
	exeterm(prog)
	resultLis := ec.Stk
	ec.Stk = savedStk
	ec.Stk = listNewNode(resultLis, ec.Stk)
}

func map_(ec *EC) {
	twoParams("map")
	oneQuote("map")
	prog := ec.Stk.Val.(*Node)
	lis := ec.Stk.Next
	if lis.Op != LIST_ && lis.Op != STRING_ && lis.Op != SET_ {
		execError("list needed", "map")
	}
	if lis.Op == STRING_ {
		s := lis.Val.(string)
		var res []rune
		for _, c := range s {
			ec.Stk = charNewNode(int64(c), ec.Stk)
			exeterm(prog)
			if ec.Stk.Op == CHAR_ {
				res = append(res, rune(ec.Stk.Val.(int64)))
			}
			ec.Stk = ec.Stk.Next
		}
		ec.Stk = strNewNode(string(res), ec.Stk)
		return
	}
	if lis.Op == SET_ {
		var result int64
		for i := 0; i < SETSIZE; i++ {
			if lis.Val.(int64)&(1<<i) != 0 {
				ec.Stk = intNewNode(int64(i), nil)
				exeterm(prog)
				if ec.Stk.Op == INTEGER_ {
					result |= 1 << ec.Stk.Val.(int64)
				}
				ec.Stk = nil
			}
		}
		ec.Stk = setNewNode(result, ec.Stk)
		return
	}
	rest := lis.Next
	var head, tail *Node
	for p := lis.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, rest)
		exeterm(prog)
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
	threeParams("fold")
	oneQuote("fold")
	prog := ec.Stk.Val.(*Node)
	v0 := ec.Stk.Next
	lis := v0.Next
	if lis.Op != LIST_ {
		execError("list", "fold")
	}
	below := lis.Next
	ec.Stk = newNode(v0.Op, v0.Val, below)
	for p := lis.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, ec.Stk)
		exeterm(prog)
	}
}

func linrec_(ec *EC) {
	// [P] [T] [R1] [R2] linrec
	// Linear recursion: if P then T else R1; linrec; R2
	// Equivalent to: (R1 × n); T; (R2 × n) where n is how many times P was false.
	fourParams("linrec")
	FOURQUOTES("linrec")
	r2 := ec.Stk.Val.(*Node)
	r1 := ec.Stk.Next.Val.(*Node)
	t := ec.Stk.Next.Next.Val.(*Node)
	i := ec.Stk.Next.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next.Next
	n := 0
	for {
		saved := ec.Stk
		exeterm(i) // P (non-destructive)
		res := ec.Stk
		ec.Stk = saved
		if res != nil && (res.Op != BOOLEAN_ || res.Val.(int64) != 0) {
			exeterm(t) // T
			break
		}
		exeterm(r1) // R1
		n++
	}
	for ; n > 0; n-- {
		exeterm(r2) // R2 once per R1, innermost first
	}
}


func binrec_(ec *EC) {
	fourParams("binrec")
	FOURQUOTES("binrec")
	r := ec.Stk.Val.(*Node)
	t2 := ec.Stk.Next.Val.(*Node)
	t1 := ec.Stk.Next.Next.Val.(*Node)
	i := ec.Stk.Next.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next.Next
	binrecaux(i, t1, t2, r)
}

func binrecaux(b, t, r1, r2 *Node) {
	// joy1 binrecaux: save stk; run B; restore; if true T else
	//   R1 (split: top=second intermediate); save second; pop;
	//   recurse; push second; recurse; R2 combine.
	saved := ec.Stk
	exeterm(b)
	res := ec.Stk
	ec.Stk = saved
	if res != nil && (res.Op != BOOLEAN_ || res.Val.(int64) != 0) {
		exeterm(t)
		return
	}
	exeterm(r1) // split
	if ec.Stk == nil {
		execError("intermediate after split", "binrec")
	}
	secondOp, secondVal := ec.Stk.Op, ec.Stk.Val
	ec.Stk = ec.Stk.Next // pop second; first intermediate is now top
	binrecaux(b, t, r1, r2)
	ec.Stk = newNode(secondOp, secondVal, ec.Stk)
	binrecaux(b, t, r1, r2)
	exeterm(r2)
}

func tailrec_(ec *EC) {
	// [P] [T] [R1] tailrec — if P then T else R1 and repeat (joy1 uses goto, not recursion)
	threeParams("tailrec")
	THREEQUOTES("tailrec")
	r1 := ec.Stk.Val.(*Node)
	t := ec.Stk.Next.Val.(*Node)
	i := ec.Stk.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next
	for {
		saved := ec.Stk
		exeterm(i) // P (non-destructive of data stack)
		res := ec.Stk
		ec.Stk = saved
		if res != nil && res.Op == BOOLEAN_ && res.Val.(int64) != 0 {
			exeterm(t) // T
			return
		}
		exeterm(r1) // R1, then loop
	}
}

func primrec_(ec *EC) {
	// X [I] [C] primrec
	// Integer X: push X..1, run I, then run C X times.
	// Aggregate: push members, run I, then C size times.
	threeParams("primrec")
	// top = [C], next = [I], next = X
	if ec.Stk.Op != LIST_ || ec.Stk.Next.Op != LIST_ {
		execError("two quotations", "primrec")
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
		execError("integer or aggregate", "primrec")
	}
	exeterm(i)
	for k := 0; k < n; k++ {
		exeterm(c)
	}
}

func cleave_(ec *EC) {
	// X [P1] [P2] -> R1 R2
	threeParams("cleave")
	twoQuotes("cleave")
	p2 := ec.Stk.Val.(*Node)
	p1 := ec.Stk.Next.Val.(*Node)
	x := ec.Stk.Next.Next
	below := x.Next
	// run P1 on X
	ec.Stk = newNode(x.Op, x.Val, below)
	exeterm(p1)
	if ec.Stk == nil {
		execError("program left empty stack", "cleave")
	}
	r1op, r1val := ec.Stk.Op, ec.Stk.Val
	// run P2 on X
	ec.Stk = newNode(x.Op, x.Val, below)
	exeterm(p2)
	if ec.Stk == nil {
		execError("program left empty stack", "cleave")
	}
	r2op, r2val := ec.Stk.Op, ec.Stk.Val
	// results on below: R1 under R2 (R2 on top) — joy1 dump order ends with R2 top
	ec.Stk = newNode(r2op, r2val, newNode(r1op, r1val, below))
}

func app1_(ec *EC) {
	// X [P] -> ...  joy1: pop [P], run P with X still on the stack (no restore).
	twoParams("app1")
	oneQuote("app1")
	q := ec.Stk.Val.(*Node)
	ec.Stk = ec.Stk.Next
	exeterm(q)
}

func app2_(ec *EC) {
	unary2_(ec)
}

func app12_(ec *EC) {
	// X Y Z [P] -> R1 R2  — like unary2 on Y Z, discard X
	// combinators2: 5 3 4 [succ] app12 => [5 4] (succ 3 and succ 4; 5 discarded)
	fourParams("app12")
	oneQuote("app12")
	q := ec.Stk.Val.(*Node)
	z := ec.Stk.Next
	y := z.Next
	x := y.Next
	below := x.Next
	_ = x
	applyUnaryN(q, below, y, z)
}

func construct_(ec *EC) {
	// [P] [[P1] [P2] ..] -> R1 R2 ..
	// Save stack under both quotes; run P; for each Pi from post-P stack,
	// take top result and push onto the saved stack (last Pi ends on top).
	twoParams("construct")
	twoQuotes("construct")
	pis := ec.Stk.Val.(*Node)   // list of [Pi]
	p := ec.Stk.Next.Val.(*Node) // [P]
	saved := ec.Stk.Next.Next    // stack under the two quotes
	ec.Stk = saved
	exeterm(p)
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
		exeterm(prog)
		if ec.Stk == nil {
			execError("empty after Pi", "construct")
		}
		results = newNode(ec.Stk.Op, ec.Stk.Val, results)
	}
	ec.Stk = results
}

func unary_(ec *EC) {
	// X [P] -> R  — run P with X available; keep only top result R under original below-X
	twoParams("unary")
	oneQuote("unary")
	q := ec.Stk.Val.(*Node)
	x := ec.Stk.Next
	below := x.Next
	ec.Stk = newNode(x.Op, x.Val, below)
	exeterm(q)
	if ec.Stk == nil {
		execError("empty after P", "unary")
	}
	ec.Stk = newNode(ec.Stk.Op, ec.Stk.Val, below)
}

func unary2_(ec *EC) {
	// X1 X2 [P] -> R1 R2  — P applied to each Xi independently
	threeParams("unary2")
	oneQuote("unary2")
	q := ec.Stk.Val.(*Node)
	x2 := ec.Stk.Next
	x1 := x2.Next
	below := x1.Next
	applyUnaryN(q, below, x1, x2)
}

func unary3_(ec *EC) {
	// X Y Z [P] -> Xp Yp Zp
	fourParams("unary3")
	oneQuote("unary3")
	q := ec.Stk.Val.(*Node)
	z := ec.Stk.Next
	y := z.Next
	x := y.Next
	below := x.Next
	applyUnaryN(q, below, x, y, z)
}

func unary4_(ec *EC) {
	// W X Y Z [P] -> Wp Xp Yp Zp
	fiveParams("unary4")
	oneQuote("unary4")
	q := ec.Stk.Val.(*Node)
	w := ec.Stk.Next
	z := w.Next
	y := z.Next
	x := y.Next
	below := x.Next
	applyUnaryN(q, below, x, y, z, w)
}

// applyUnaryN runs q on each xi alone over below; pushes results with last on top.
func applyUnaryN(q *Node, below *Node, xs ...*Node) {
	type rv struct {
		op  Operator
		val interface{}
	}
	rs := make([]rv, len(xs))
	for i, x := range xs {
		ec.Stk = newNode(x.Op, x.Val, below)
		exeterm(q)
		if ec.Stk == nil {
			execError("empty after P", "unaryN")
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
	threeParams("binary")
	oneQuote("binary")
	q := ec.Stk.Val.(*Node)
	y := ec.Stk.Next
	x := y.Next
	below := x.Next
	ec.Stk = newNode(y.Op, y.Val, newNode(x.Op, x.Val, below))
	exeterm(q)
	if ec.Stk == nil {
		execError("empty after P", "binary")
	}
	ec.Stk = newNode(ec.Stk.Op, ec.Stk.Val, below)
}

func ternary_(ec *EC) {
	// X Y Z [P] -> R
	fourParams("ternary")
	oneQuote("ternary")
	q := ec.Stk.Val.(*Node)
	z := ec.Stk.Next
	y := z.Next
	x := y.Next
	below := x.Next
	ec.Stk = newNode(z.Op, z.Val, newNode(y.Op, y.Val, newNode(x.Op, x.Val, below)))
	exeterm(q)
	if ec.Stk == nil {
		execError("empty after P", "ternary")
	}
	ec.Stk = newNode(ec.Stk.Op, ec.Stk.Val, below)
}

func nullary_(ec *EC) {
	// [P] -> R  — run P, push top R onto restored original stack
	oneParam("nullary")
	oneQuote("nullary")
	q := ec.Stk.Val.(*Node)
	saved := ec.Stk.Next
	ec.Stk = saved
	exeterm(q)
	if ec.Stk == nil {
		execError("empty after P", "nullary")
	}
	rOp, rVal := ec.Stk.Op, ec.Stk.Val
	ec.Stk = newNode(rOp, rVal, saved)
}

// more combinators
func genrec_(ec *EC) {
	fourParams("genrec")
	FOURQUOTES("genrec")
	_ = ec.Stk.Val.(*Node)
	_ = ec.Stk.Next.Val.(*Node)
	_ = ec.Stk.Next.Next.Val.(*Node)
	_ = ec.Stk.Next.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next.Next
	cons_(ec); cons_(ec); cons_(ec) // build [ [I] [T] [R1] [R2] ] ?
	// actually in original: cons cons cons then genrecaux
	genrecaux()
}

func genrecaux() {
	// Top of stack is the consed [[B][T][R1][R2] ...] program list for this call.
	if ec.Stk == nil || ec.Stk.Op != LIST_ {
		execError("quotation", "genrec")
	}
	bundle := ec.Stk
	lis := bundle.Val.(*Node) // chain of [B] [T] [R1] [R2] as list elements
	saved := bundle.Next
	// Element order after genrec_'s three cons: depends on cons order of R2,R1,T,B.
	// joy1 genrec: cons cons cons then aux; aux runs first field as B.
	// Walk: first element of lis is B quotation node (LIST_ body).
	if lis == nil {
		execError("genrec bundle", "genrec")
	}
	b := lis.Val.(*Node)
	t := lis.Next.Val.(*Node)
	r1 := lis.Next.Next.Val.(*Node)
	r2 := lis.Next.Next.Next.Val.(*Node)

	ec.Stk = saved
	exeterm(b)
	res := ec.Stk
	ec.Stk = saved
	if resultBool(res) {
		exeterm(t)
		return
	}
	exeterm(r1)
	// push recurse quotation: bundle + genrecaux, then R2
	ec.Stk = listNewNode(lis, ec.Stk) // push the 4-list again
	ec.Stk = anonNewNode(genrecauxAnon, ec.Stk)
	cons_(ec)
	exeterm(r2)
}

func genrecauxAnon(ec *EC) { genrecaux() }



func treerec_(ec *EC) {
	threeParams("treerec")
	twoQuotes("treerec")
	// [O1] [O2] T treerec
	// similar tree recursion
	o2 := ec.Stk.Val.(*Node)
	o1 := ec.Stk.Next.Val.(*Node)
	t := ec.Stk.Next.Next
	ec.Stk = t.Next
	treerecaux(o1, o2)
}

func treerecaux(o1, o2 *Node) {
	// Stack: T [[O1][O2]…] or similar; joy1 checks if second is LIST (tree node).
	if ec.Stk != nil && ec.Stk.Next != nil && ec.Stk.Next.Op == LIST_ {
		prog := ec.Stk // program bundle on top
		// dip O2 under program
		ec.Stk = prog.Next
		exeterm(o2)
		ec.Stk = newNode(prog.Op, prog.Val, ec.Stk)
		ec.Stk = anonNewNode(func(e *EC) { treerecaux(o1, o2) }, ec.Stk)
		cons_(ec)
		exeterm(ec.Stk.Val.(*Node))
	} else if ec.Stk != nil {
		n := ec.Stk
		ec.Stk = ec.Stk.Next
		if n.Op == LIST_ {
			exeterm(n.Val.(*Node))
		} else {
			exeterm(o1)
		}
	}
}

func treegenrec_(ec *EC) {
	fourParams("treegenrec")
	// T [O1] [O2] [C] treegenrec
	cons_(ec)
	cons_(ec)
	treegenrecaux()
}

func treegenrecaux() {
	if ec.Stk != nil && ec.Stk.Next != nil && ec.Stk.Next.Op == LIST_ {
		prog := ec.Stk
		// O2 under program (dip)
		ec.Stk = prog.Next
		// O2 is second field of bundle
		if prog.Op == LIST_ && prog.Val != nil {
			bundle := prog.Val.(*Node)
			if bundle != nil && bundle.Next != nil {
				o2 := bundle.Next.Val.(*Node)
				exeterm(o2)
			}
		}
		ec.Stk = newNode(prog.Op, prog.Val, ec.Stk)
		ec.Stk = listNewNode(anonNewNode(treegenrecauxAnon, nil), ec.Stk)
		cons_(ec)
		// C is third field
		if prog.Op == LIST_ && prog.Val != nil {
			bundle := prog.Val.(*Node)
			if bundle != nil && bundle.Next != nil && bundle.Next.Next != nil {
				c := bundle.Next.Next.Val.(*Node)
				exeterm(c)
			}
		}
	} else if ec.Stk != nil {
		n := ec.Stk
		ec.Stk = ec.Stk.Next
		if n.Op == LIST_ && n.Val != nil {
			o1 := n.Val.(*Node).Val.(*Node)
			exeterm(o1)
		}
	}
}

func treegenrecauxAnon(ec *EC){ treegenrecaux() }

func treestep_(ec *EC) {
	twoParams("treestep")
	oneQuote("treestep")
	prog := ec.Stk.Val.(*Node)
	lis := ec.Stk.Next
	ec.Stk = lis.Next
	treestepaux(lis.Val.(*Node), prog)
}

func treestepaux(n, prog *Node) {
	if n != nil && n.Op == LIST_ && n.Val.(*Node) != nil && n.Val.(*Node).Op == LIST_ {
		// recurse on members
		for p := n.Val.(*Node); p != nil; p = p.Next {
			treestepaux(p, prog)
		}
	} else {
		// leaf
		if n != nil {
			ec.Stk = newNode(n.Op, n.Val, ec.Stk)
		}
		exeterm(prog)
	}
}

func condlinrec_(ec *EC) {
	// [ [C1] [C2] .. [D] ] condlinrec
	// Each Ci is [[B] [T]] or [[B] [R1] [R2]]; D is [[T]] or [[R1] [R2]].
	oneParam("condlinrec")
	checkList("condlinrec")
	cases := ec.Stk.Val.(*Node)
	data := ec.Stk.Next
	ec.Stk = data
	condlinrecaux(cases)
}

func condlinrecaux(cases *Node) {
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
				exeterm(body.Val.(*Node))
			} else {
				nxt := body.Next
				body.Next = nil
				exeterm(body)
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
			exeterm(chosen.Val.(*Node))
			return
		}
		// [R1] [R2] ...
		if chosen.Op == LIST_ {
			exeterm(chosen.Val.(*Node)) // R1
			if chosen.Next != nil {
				condlinrecaux(cases)
				if chosen.Next.Op == LIST_ {
					exeterm(chosen.Next.Val.(*Node)) // R2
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
			exeterm(r1node.Val.(*Node))
		}
		return
	}
	// [[B] [R1] [R2]]
	if r1node.Op == LIST_ {
		exeterm(r1node.Val.(*Node))
	}
	condlinrecaux(cases)
	r2node := r1node.Next
	if r2node != nil && r2node.Op == LIST_ {
		exeterm(r2node.Val.(*Node))
	}
}

func condnestrec_(ec *EC) {
	// Like condlinrec but each case may have [R1] [R2] .. [Rn]
	// with a recursive call between consecutive Ri.
	oneParam("condnestrec")
	checkList("condnestrec")
	cases := ec.Stk.Val.(*Node)
	data := ec.Stk.Next
	ec.Stk = data
	condnestrecaux(cases)
}

func condnestrecaux(cases *Node) {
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
				exeterm(body.Val.(*Node))
			} else {
				nxt := body.Next
				body.Next = nil
				exeterm(body)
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
		exeterm(rs.Val.(*Node))
	}
	for r := rs.Next; r != nil; r = r.Next {
		condnestrecaux(cases)
		if r.Op == LIST_ {
			exeterm(r.Val.(*Node))
		}
	}
}

func case_(ec *EC) {
	twoParams("case")
	oneQuote("case")
	// [ [V1] [P1] [V2] [P2] ... [D] ]  X case
	// simplistic impl
	cases := ec.Stk.Val.(*Node)
	x := ec.Stk.Next
	ec.Stk = x.Next
	for p := cases; p != nil; p = p.Next {
		if p.Op != LIST_ { continue }
		c := p.Val.(*Node)
		if c == nil { continue }
		if c.Next == nil {
			// default
			exeterm(c)
			return
		}
		// compare val
		if equalNodes(c, x) {  // if first of case == x
			exeterm(c.Next)
			return
		}
	}
}



func compare_(ec *EC) {
	// joy1 COMPREL(compare, INTEGER, +): integers return (X - Y), not clamp to ±1
	twoParams("compare")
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

func equal_(ec *EC) {
	twoParams("=")
	a := ec.Stk.Next
	b := ec.Stk
	ec.Stk = a.Next
	eq := equalNodes(a, b)
	ec.Stk = boolNewNode(b2i(eq), ec.Stk)
}


func neql_(ec *EC) {
	equal_(ec)
	not_(ec)
}

func greater_(ec *EC) {
	twoParams(">")
	compare_(ec)
	oneParam(">")
	v := ec.Stk.Val.(int64)
	ec.Stk = boolNewNode(b2i(v > 0), ec.Stk.Next)
}

func less_(ec *EC) {
	twoParams("<")
	compare_(ec)
	v := ec.Stk.Val.(int64)
	ec.Stk = boolNewNode(b2i(v < 0), ec.Stk.Next)
}

func geql_(ec *EC) {
	twoParams(">=")
	compare_(ec)
	v := ec.Stk.Val.(int64)
	ec.Stk = boolNewNode(b2i(v >= 0), ec.Stk.Next)
}

func leql_(ec *EC) {
	twoParams("<=")
	compare_(ec)
	v := ec.Stk.Val.(int64)
	ec.Stk = boolNewNode(b2i(v <= 0), ec.Stk.Next)
}

func has_(ec *EC) {
	twoParams("has")
	// A X has
	X := ec.Stk
	A := X.Next
	ec.Stk = A.Next
	switch A.Op {
	case STRING_:
		s := A.Val.(string)
		var c rune
		if X.Op == CHAR_ { c = rune(X.Val.(int64)) } else { c = '?' }
		ec.Stk = boolNewNode(b2i(strings.ContainsRune(s, c)), ec.Stk)
	case SET_:
		set := A.Val.(int64)
		bit := X.Val.(int64)
		ec.Stk = boolNewNode(b2i( (set & (1<<bit)) != 0 ), ec.Stk)
	case LIST_:
		for p := A.Val.(*Node); p != nil; p = p.Next {
			if equalNodes(p, X) { // X here is the node
				ec.Stk = boolNewNode(1, ec.Stk)
				return
			}
		}
		ec.Stk = boolNewNode(0, ec.Stk)
	default:
		execError("aggregate","has")
	}
}

func in_(ec *EC) {
	// X A in  => has A X ? swap
	swap_(ec)
	has_(ec)
}

func some_(ec *EC) {
	twoParams("some")
	oneQuote("some")
	prog := ec.Stk.Val.(*Node)
	lis := ec.Stk.Next
	ec.Stk = lis.Next
	for p := lis.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, ec.Stk)
		exeterm(prog)
		if ec.Stk.Op == BOOLEAN_ && ec.Stk.Val.(int64) != 0 {
			ec.Stk = boolNewNode(1, ec.Stk.Next)
			return
		}
		ec.Stk = ec.Stk.Next
	}
	ec.Stk = boolNewNode(0, ec.Stk)
}

func all_(ec *EC) {
	twoParams("all")
	oneQuote("all")
	prog := ec.Stk.Val.(*Node)
	lis := ec.Stk.Next
	ec.Stk = lis.Next
	for p := lis.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, ec.Stk)
		exeterm(prog)
		if ec.Stk.Op == BOOLEAN_ && ec.Stk.Val.(int64) == 0 {
			ec.Stk = boolNewNode(0, ec.Stk.Next)
			return
		}
		ec.Stk = ec.Stk.Next
	}
	ec.Stk = boolNewNode(1, ec.Stk)
}

func null_(ec *EC) {
	oneParam("null")
	switch ec.Stk.Op {
	case STRING_:
		ec.Stk = boolNewNode(b2i(len(ec.Stk.Val.(string))==0), ec.Stk.Next)
	case LIST_:
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(*Node)==nil), ec.Stk.Next)
	case SET_:
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(int64)==0), ec.Stk.Next)
	case FLOAT_:
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(float64)==0.0), ec.Stk.Next)
	case FILE_:
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(*os.File)==nil), ec.Stk.Next)
	default:
		ec.Stk = boolNewNode(b2i(ec.Stk.Val.(int64)==0), ec.Stk.Next)
	}
}

func small_(ec *EC) {
	oneParam("small")
	switch ec.Stk.Op {
	case STRING_:
		ec.Stk = boolNewNode(b2i(len(ec.Stk.Val.(string)) <= 1), ec.Stk.Next)
	case LIST_:
		p := ec.Stk.Val.(*Node)
		small := p == nil || p.Next == nil
		ec.Stk = boolNewNode(b2i(small), ec.Stk.Next)
	case INTEGER_:
		ec.Stk = boolNewNode(b2i( ec.Stk.Val.(int64) <= 1 ), ec.Stk.Next)
	default:
		ec.Stk = boolNewNode(0, ec.Stk.Next)
	}
}

func integer_(ec *EC) {
	oneParam("integer")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == INTEGER_), ec.Stk.Next)
}

func char_(ec *EC) {
	oneParam("char")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == CHAR_), ec.Stk.Next)
}

func logical_(ec *EC) {
	oneParam("logical")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == BOOLEAN_), ec.Stk.Next)
}

func string_(ec *EC) {
	oneParam("string")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == STRING_), ec.Stk.Next)
}

func set_(ec *EC) {
	oneParam("set")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == SET_), ec.Stk.Next)
}

func list_(ec *EC) { // overrides? wait name conflict in Go, but ok since method no
	oneParam("list")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == LIST_), ec.Stk.Next)
}

func float_(ec *EC) {
	oneParam("float")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == FLOAT_), ec.Stk.Next)
}

func file_(ec *EC) {
	oneParam("file")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == FILE_), ec.Stk.Next)
}

func user_(ec *EC) {
	oneParam("user")
	ec.Stk = boolNewNode(b2i(ec.Stk.Op == USR_), ec.Stk.Next)
}

func leaf_(ec *EC) {
	oneParam("leaf")
	o := ec.Stk.Op
	isleaf := o != LIST_
	ec.Stk = boolNewNode(b2i(isleaf), ec.Stk.Next)
}

func get_(ec *EC) {
	// for files or ?
	twoParams("get")
	execError("file get not fully impl in port", "get")
}

func put_(ec *EC) {
	oneParam("put")
	// joy1: writefactor(stk, stdout); printf(" ")
	writefactor(ec.Stk, os.Stdout)
	fmt.Print(" ")
	ec.Stk = ec.Stk.Next
}


func putch_(ec *EC) {
	oneParam("putch")
	c := rune( getNumeric(ec.Stk) )
	fmt.Printf("%c", c)
	ec.Stk = ec.Stk.Next
}

func putchars_(ec *EC) {
	oneParam("putchars")
	if ec.Verbose == 0 && ec.Scanner.ILevel > 0 {
		ec.Stk = ec.Stk.Next
		return
	}
	if ec.Stk.Op == STRING_ {
		fmt.Print(ec.Stk.Val.(string))
	} else if ec.Stk.Op == LIST_ {
		for p:=ec.Stk.Val.(*Node); p!=nil; p=p.Next {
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
	ec.Stk = strNewNode(strings.TrimRight(line,"\n"), ec.Stk)
}

func include_(ec *EC) {
	oneParam("include")
	checkString("include")
	filnam := ec.Stk.Val.(string)
	ec.Stk = ec.Stk.Next
	doInclude(filnam)
}

func argv_(ec *EC) {
	// push list of args
	var n *Node
	for i := len(ec.Argv)-1; i>=0; i-- {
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
	// print time etc
	os.Exit(0)
}

func abortexecution_(ec *EC) {
	abortExecution()
}


// more file ops stubbed for completeness
func fopen_(ec *EC) { twoParams("fopen"); execError("file not fully","fopen") }
func fclose_(ec *EC){ oneParam("fclose"); execError("file not fully","fclose") }
func fremove_(ec *EC){ execError("file not fully","fremove") }
func frename_(ec *EC){ execError("file not fully","frename") }
func fput_(ec *EC){ execError("file not fully","fput") }
func fputch_(ec *EC){ execError("file not fully","fputch") }
func fputchars_(ec *EC){ execError("file not fully","fputchars") }
func fwrite_(ec *EC){ execError("file not fully","fwrite") }
func fread_(ec *EC){ execError("file not fully","fread") }
func fseek_(ec *EC){ execError("file not fully","fseek") }
func ftell_(ec *EC){ execError("file not fully","ftell") }
func fgets_(ec *EC){ execError("file not fully","fgets") }
func fgetch_(ec *EC){ getch_(ec) /* reuse? */ }
func feof_(ec *EC){ oneParam("feof"); ec.Stk = boolNewNode(0, ec.Stk.Next) /* stub */ }
func ferror_(ec *EC){ oneParam("ferror"); ec.Stk = boolNewNode(0, ec.Stk.Next) }
func fflush_(ec *EC){ /*noop*/ ec.Stk=ec.Stk.Next }

func format_(ec *EC) {
	// I [fmt] format or something
	twoParams("format")
	execError("format not impl", "format")
}

func formatf_(ec *EC) {
	twoParams("formatf")
	execError("formatf not impl", "formatf")
}

func strtol_(ec *EC) {
	// S I -> I  parse string as integer in base I
	twoParams("strtol")
	if ec.Stk.Op != INTEGER_ {
		execError("integer", "strtol")
	}
	base := int(ec.Stk.Val.(int64))
	if ec.Stk.Next.Op != STRING_ {
		execError("string", "strtol")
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
	oneParam("strtod")
	checkString("strtod")
	f, _ := strconv.ParseFloat(ec.Stk.Val.(string), 64)
	ec.Stk = floatNewNode(f, ec.Stk.Next)
}

func strftime_(ec *EC) { execError("time format not impl","strftime") }
func localtime_(ec *EC){ execError("time not impl","localtime") }
func gmtime_(ec *EC){ execError("time not impl","gmtime") }
func mktime_(ec *EC){ execError("time not impl","mktime") }

// float more
func exp_(ec *EC){ oneParam("exp"); FLOAT("exp"); ec.Stk = floatNewNode(math.Exp(toFloat(ec.Stk)), ec.Stk.Next) }
func log_(ec *EC){ oneParam("log"); FLOAT("log"); ec.Stk = floatNewNode(math.Log(toFloat(ec.Stk)), ec.Stk.Next) }
func log10_(ec *EC){ oneParam("log10"); FLOAT("log10"); ec.Stk = floatNewNode(math.Log10(toFloat(ec.Stk)), ec.Stk.Next) }
func sinh_(ec *EC){ oneParam("sinh"); FLOAT("sinh"); ec.Stk = floatNewNode(math.Sinh(toFloat(ec.Stk)), ec.Stk.Next) }
func cosh_(ec *EC){ oneParam("cosh"); FLOAT("cosh"); ec.Stk = floatNewNode(math.Cosh(toFloat(ec.Stk)), ec.Stk.Next) }
func tanh_(ec *EC){ oneParam("tanh"); FLOAT("tanh"); ec.Stk = floatNewNode(math.Tanh(toFloat(ec.Stk)), ec.Stk.Next) }
func tan_(ec *EC){ oneParam("tan"); FLOAT("tan"); ec.Stk = floatNewNode(math.Tan(toFloat(ec.Stk)), ec.Stk.Next) }
func asin_(ec *EC){ oneParam("asin"); FLOAT("asin"); ec.Stk = floatNewNode(math.Asin(toFloat(ec.Stk)), ec.Stk.Next) }
func acos_(ec *EC){ oneParam("acos"); FLOAT("acos"); ec.Stk = floatNewNode(math.Acos(toFloat(ec.Stk)), ec.Stk.Next) }
func atan_(ec *EC){ oneParam("atan"); FLOAT("atan"); ec.Stk = floatNewNode(math.Atan(toFloat(ec.Stk)), ec.Stk.Next) }
func atan2_(ec *EC){ twoParams("atan2"); FLOAT2("atan2"); y:=toFloat(ec.Stk.Next); x:=toFloat(ec.Stk); ec.Stk=floatNewNode(math.Atan2(y,x), ec.Stk.Next.Next) }
func pow_(ec *EC){ twoParams("pow"); FLOAT2("pow"); ec.Stk = floatNewNode(math.Pow(toFloat(ec.Stk.Next),toFloat(ec.Stk)), ec.Stk.Next.Next) }
func trunc_(ec *EC) {
	// F -> I  truncate toward zero as integer
	oneParam("trunc")
	FLOAT("trunc")
	ec.Stk = intNewNode(int64(math.Trunc(toFloat(ec.Stk))), ec.Stk.Next)
}
func modf_(ec *EC){ oneParam("modf"); FLOAT("modf"); f:=toFloat(ec.Stk); _, frac := math.Modf(f); ec.Stk = floatNewNode(frac, ec.Stk.Next) }
func frexp_(ec *EC){ oneParam("frexp"); FLOAT("frexp"); f:=toFloat(ec.Stk); frac, exp := math.Frexp(f); ec.Stk = intNewNode(int64(exp), floatNewNode(frac, ec.Stk.Next)) }
func ldexp_(ec *EC){ twoParams("ldexp"); FLOAT("ldexp"); INTEGER2("ldexp"); frac:=toFloat(ec.Stk.Next); exp:=int(ec.Stk.Val.(int64)); ec.Stk = floatNewNode(math.Ldexp(frac, exp), ec.Stk.Next.Next) }

// set ops more? max min for nums
func max_(ec *EC) {
	twoParams("max")
	if floatable2() {
		a:=toFloat(ec.Stk.Next); b:=toFloat(ec.Stk)
		if a > b { ec.Stk = floatNewNode(a, ec.Stk.Next.Next) } else { ec.Stk = floatNewNode(b, ec.Stk.Next.Next) }
		return
	}
	INTEGERS2("max")
	a:=ec.Stk.Next.Val.(int64); b:=ec.Stk.Val.(int64)
	if a>b { ec.Stk = intNewNode(a, ec.Stk.Next.Next)} else {ec.Stk = intNewNode(b,ec.Stk.Next.Next)}
}

func min_(ec *EC) {
	twoParams("min")
	if floatable2() {
		a:=toFloat(ec.Stk.Next); b:=toFloat(ec.Stk)
		if a < b { ec.Stk = floatNewNode(a, ec.Stk.Next.Next) } else { ec.Stk = floatNewNode(b, ec.Stk.Next.Next) }
		return
	}
	INTEGERS2("min")
	a:=ec.Stk.Next.Val.(int64); b:=ec.Stk.Val.(int64)
	if a < b { ec.Stk = intNewNode(a, ec.Stk.Next.Next)} else {ec.Stk = intNewNode(b,ec.Stk.Next.Next)}
}

// symbol table etc
func name_(ec *EC) {
	oneParam("name")
	if ec.Stk.Op == USR_ {
		e := ec.Stk.Val.(*Entry)
		ec.Stk = strNewNode(e.Name, ec.Stk.Next)
	} else {
		// find in optable
		nm := opername(int(ec.Stk.Op))
		ec.Stk = strNewNode(nm, ec.Stk.Next)
	}
}

func intern_(ec *EC) {
	oneParam("intern")
	checkString("intern")
	ec.ID = ec.Stk.Val.(string)
	lookup()
	if ec.Location.Proc != nil {
		ec.Stk = anonNewNode(ec.Location.Proc, ec.Stk.Next)
	} else {
		ec.Stk = usrNewNode(ec.Location, ec.Stk.Next)
	}
}

func body_(ec *EC) {
	oneParam("body")
	if ec.Stk.Op != USR_ {
		execError("user defined","body")
	}
	e := ec.Stk.Val.(*Entry)
	ec.Stk = listNewNode(e.Body, ec.Stk.Next)
}

func undefs_(ec *EC) {
	// push list of undefined
	var n *Node
	for i := 1; i < len(ec.SymTab); i++ {  // skip sentinel
		e := ec.SymTab[i]
		if e.Body == nil && e.Proc == nil && !e.IsModule {
			n = strNewNode(e.Name, n)
		}
	}
	ec.Stk = listNewNode(n, ec.Stk)
}

func setecho_(ec *EC) {
	oneParam("setecho")
	checkInteger("setecho")
	ec.EchoFlag = int(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
}

func help_(ec *EC) {
	// simplistic
	fmt.Println("Use 'help' or 'manual' etc. See lib for more.")
	// original has h_help1_ etc
}

func help1_(ec *EC) { /* */ }
func h_help1_(ec *EC) { help1_(ec) }

func manual_list_(ec *EC) {
	// build list of manuals
	var n *Node
	for i := len(optable)-1; i >= 0; i-- {
		o := optable[i]
		if o.name == "" || strings.HasPrefix(o.name, " ") { continue }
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
		if o.name == "" || o.name[0]==' ' { continue }
		fmt.Printf("%s      :  %s\n%s\n\n", o.name, o.messg1, o.messg2)
	}
}

func html_manual_(ec *EC) { plain_manual_(ec) /* stub */ }
func latex_manual_(ec *EC) { plain_manual_(ec) }

func helpdetail_(ec *EC) {
	oneParam("HELP")
	checkList("HELP")
	for p := ec.Stk.Val.(*Node); p != nil; p = p.Next {
		if p.Op == USR_ {
			e := p.Val.(*Entry)
			fmt.Printf("%s  ==\n    ", e.Name)
			writeterm(e.Body, os.Stdout)
			fmt.Println()
		} else {
			// find by ? since we don't store index, skip detailed
			fmt.Printf("%v\n", p.Op)
		}
	}
	ec.Stk = ec.Stk.Next
}

func symtabmax_(ec *EC) { ec.Stk = intNewNode(1000000, ec.Stk) } // dynamic in Go (no fixed SYMTABMAX)
func symtabindex_(ec *EC) { ec.Stk = intNewNode(int64(ec.SymTabIndex), ec.Stk) }
func memorymax_(ec *EC) { ec.Stk = intNewNode(MEMORYMAX, ec.Stk) }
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
func autoput_(ec *EC) { ec.Stk = intNewNode(int64(ec.AutoPut), ec.Stk) }
func undeferror_(ec *EC) { ec.Stk = intNewNode(int64(ec.UndefError), ec.Stk) }
func echo_(ec *EC) { ec.Stk = intNewNode(int64(ec.EchoFlag), ec.Stk) }
func stdin_(ec *EC) { ec.Stk = fileNewNode(os.Stdin, ec.Stk) }
func stdout_(ec *EC) { ec.Stk = fileNewNode(os.Stdout, ec.Stk) }
func stderr_(ec *EC) { ec.Stk = fileNewNode(os.Stderr, ec.Stk) }
func __dump_(ec *EC) {
	// joy1 exposed the dump scratch stack; goy no longer has one.
	ec.Stk = listNewNode(nil, ec.Stk)
}

// now register all in init
func init() {
	initOptableFull()
	rand.Seed(time.Now().UnixNano())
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
	register(" truth value type", dummy, "->  B", "logical type")
	register(" character type", dummy, "->  C", "char type")
	register(" integer type", dummy, "->  I", "int type")
	register(" set type", dummy, "->  {...}", "set type")
	register(" string type", dummy, "->  \"...\" ", "string type")
	register(" list type", dummy, "->  [...]", "list type")
	register(" float type", dummy, "->  F", "float type")
	register(" file type", dummy, "->  FILE:", "file type")

	register("false", false_, "->  false", "Pushes false")
	register("true", true_, "->  true", "Pushes true")
	register("maxint", maxint_, "->  maxint", "")
	register("setsize", setsize_, "->  setsize", "")
	register("stack", stack_, ".. -> .. [..]", "")
	register("__symtabmax", symtabmax_, "->", "")
	register("__symtabindex", symtabindex_, "->", "")
	register("__dump", __dump_, "->", "")
	register("conts", conts_, "->  [[P]..]", "")
	register("autoput", autoput_, "->  I", "")
	register("undeferror", undeferror_, "->  I", "")
	register("undefs", undefs_, "->", "")
	register("echo", echo_, "->  I", "")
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
	register("tan", func(ec *EC){oneParam("tan");FLOAT("tan");ec.Stk=floatNewNode(math.Tan(toFloat(ec.Stk)),ec.Stk.Next)}, "F->G", "")
	register("tanh", tanh_, "F -> G", "")
	register("trunc", trunc_, "F -> G", "")
	register("localtime", localtime_, "I -> T", "")
	register("gmtime", gmtime_, "I -> T", "")
	register("mktime", mktime_, "T -> I", "")
	register("strftime", strftime_, "T S -> S", "")
	register("strtol", strtol_, "S I -> I", "")
	register("strtod", strtod_, "S -> F", "")
	register("format", format_, "N C I -> S", "")
	register("formatf", formatf_, "F C I -> S", "")
	register("srand", srand_, "I -> ", "")
	register("pred", pred_, "M -> N", "")
	register("succ", succ_, "M -> N", "")
	register("max", max_, "N1 N2 -> N", "")
	register("min", min_, "N1 N2 -> N", "")
	register("fclose", fclose_, "S -> S", "")
	register("feof", feof_, "S -> S B", "")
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
	register("fputchars", fputchars_, "S X -> S", "")
	register("fread", fread_, "S I -> S S", "")
	register("fremove", fremove_, "S -> S B", "")
	register("frename", frename_, "S1 S2 -> S B", "")
	register("frexp", frexp_, "", "")
	register("fseek", fseek_, "S I I -> S B", "")
	register("ftell", ftell_, "S -> S I", "")
	register("fwrite", fwrite_, "S X I -> S", "")
	register("gc", gc_, "->", "")
	register("genrec", genrec_, "[B] [T] [R1] [R2] -> ...", "")
	register("=", equal_, "X Y -> B", "")
	register("equal", equal_, "X Y -> B", "")
	register("!=", neql_, "X Y -> B", "")
	register(">", greater_, "X Y -> B", "")
	register(">=", geql_, "X Y -> B", "")
	register("<", less_, "X Y -> B", "")
	register("<=", leql_, "X Y -> B", "")
	register("geql", geql_, "X Y -> B", "")
	register("get", get_, "F -> X", "")
	register("getenv", getenv_, "S -> S", "")
	register("argc", argc_, "-> I", "")
	register("argv", argv_, "-> A", "")
	register("__settracegc", settracegc_, "I ->", "")
	register("gmtime", gmtime_, "", "")
	register("greater", greater_, "X Y -> B", "")
	register("has", has_, "A X -> B", "")
	register("compare", compare_, "X Y -> I", "")
	register("help", help_, "->", "")
	register("helpdetail", helpdetail_, "[ S1 .. ] ->", "")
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
	register("setautoput", setautoput_, "I ->", "")
	register("setecho", setecho_, "I ->", "")
	register("setsize", setsize_, "", "")
	register("settracegc", settracegc_, "I ->", "")
	register("setundeferror", setundeferror_, "I ->", "")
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
	register("undeferror", undeferror_, "", "")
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
	oneParam("unstack")
	checkList("unstack")
	ec.Stk = ec.Stk.Val.(*Node)
}

func x_(ec *EC) {
	// [P] x -> ... [P]  — execute P without removing the quotation
	oneParam("x")
	oneQuote("x")
	prog := ec.Stk.Val.(*Node)
	// leave [P] on the stack; body runs above it
	exeterm(prog)
}

func app11_(ec *EC) {
	// X Y [P] -> R  — run P with Y only; discard X (and keep only top of P)
	threeParams("app11")
	oneQuote("app11")
	q := ec.Stk.Val.(*Node)
	y := ec.Stk.Next
	x := y.Next
	below := x.Next
	ec.Stk = newNode(y.Op, y.Val, below)
	exeterm(q)
	if ec.Stk == nil {
		execError("empty after P", "app11")
	}
	ec.Stk = newNode(ec.Stk.Op, ec.Stk.Val, below)
}

// Now the main logic for definitions and loop



// *d variants == [op] dip
func rollupd_(ec *EC) {
	// X Y Z W -> Z X Y W
	fourParams("rollupd")
	w := ec.Stk
	ec.Stk = w.Next
	rollup_(ec)
	ec.Stk = newNode(w.Op, w.Val, ec.Stk)
}
func rolldownd_(ec *EC) {
	// X Y Z W -> Y Z X W
	fourParams("rolldownd")
	w := ec.Stk
	ec.Stk = w.Next
	rolldown_(ec)
	ec.Stk = newNode(w.Op, w.Val, ec.Stk)
}
func rotated_(ec *EC) {
	// X Y Z W -> Z Y X W
	fourParams("rotated")
	w := ec.Stk
	ec.Stk = w.Next
	rotate_(ec)
	ec.Stk = newNode(w.Op, w.Val, ec.Stk)
}

// stubs for missing ops to make build succeed
func filter_(ec *EC) {
	// A [B] filter -> A1  keep members for which B yields true
	twoParams("filter")
	oneQuote("filter")
	prog := ec.Stk.Val.(*Node)
	agg := ec.Stk.Next
	below := agg.Next
	if agg.Op != LIST_ {
		execError("list", "filter")
	}
	var head, tail *Node
	for p := agg.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, below)
		exeterm(prog)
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
	oneParam("getenv")
	checkString("getenv")
	val := os.Getenv(ec.Stk.Val.(string))
	ec.Stk = strNewNode(val, ec.Stk.Next)
}
func setautoput_(ec *EC) { oneParam("setautoput"); checkInteger("setautoput"); ec.AutoPut = int(ec.Stk.Val.(int64)); ec.Stk = ec.Stk.Next }
func settracegc_(ec *EC) { oneParam("settracegc"); checkInteger("settracegc"); ec.TraceGC = int(ec.Stk.Val.(int64)); ec.Stk = ec.Stk.Next }
func setundeferror_(ec *EC) { oneParam("setundeferror"); checkInteger("setundeferror"); ec.UndefError = int(ec.Stk.Val.(int64)); ec.Stk = ec.Stk.Next }
func split_(ec *EC) {
	// A [B] split -> A1 A2  (A1 pass B, A2 fail; A2 on top)
	twoParams("split")
	oneQuote("split")
	prog := ec.Stk.Val.(*Node)
	agg := ec.Stk.Next
	below := agg.Next
	if agg.Op != LIST_ {
		execError("list", "split")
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
		exeterm(prog)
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
	twoParams("step")
	oneQuote("step")
	prog := ec.Stk.Val.(*Node)
	agg := ec.Stk.Next
	ec.Stk = agg.Next
	switch agg.Op {
	case LIST_:
		for p := agg.Val.(*Node); p != nil; p = p.Next {
			ec.Stk = newNode(p.Op, p.Val, ec.Stk)
			exeterm(prog)
		}
	case STRING_:
		s := agg.Val.(string)
		for _, c := range s {
			ec.Stk = charNewNode(int64(c), ec.Stk)
			exeterm(prog)
		}
	case SET_:
		s := agg.Val.(int64)
		for i := int64(0); i < SETSIZE; i++ {
			if s&(1<<i) != 0 {
				ec.Stk = intNewNode(i, ec.Stk)
				exeterm(prog)
			}
		}
	default:
		execError("aggregate needed", "step")
	}
}
func system_(ec *EC) { oneParam("system"); checkString("system"); fmt.Println("system:", ec.Stk.Val); ec.Stk = ec.Stk.Next }

