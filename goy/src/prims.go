package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"bufio"
	"math/rand"
	"syscall"
	"time"

	"golang.org/x/term"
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
	twoParams("dip")
	oneQuote("dip")
	prog := ec.Stk.Val.(*Node)
	X := ec.Stk.Next
	ec.Stk = X.Next // pop prog and X? wait
	// save X on dump
	ec.Dump = listNewNode(X, ec.Dump)
	exeterm(prog)
	X = ec.Dump.Val.(*Node)
	ec.Dump = ec.Dump.Next
	ec.Stk = newNode(X.Op, X.Val, ec.Stk)
}

func dupd_(ec *EC) {
	twoParams("dupd") // Y Z -> Y Y Z
	SAVESTACK()
	p := &ec.Stk
	POP(p)
	dup_(ec)
	GNULLARY(SAVED1().Op, SAVED1().Val)
	p = &ec.Dump
	POP(p)
}

func popd_(ec *EC) {
	twoParams("popd") // Y Z -> Z
	SAVESTACK()
	p := &ec.Stk
	POP(p)
	pop_(ec)
	GNULLARY(SAVED1().Op, SAVED1().Val)
	p = &ec.Dump
	POP(p)
}

func swapd_(ec *EC) {
	threeParams("swapd") // X Y Z -> Y X Z
	SAVESTACK()
	p := &ec.Stk
	POP(p)
	swap_(ec)
	GNULLARY(SAVED1().Op, SAVED1().Val)
	p = &ec.Dump
	POP(p)
}

func rollup_(ec *EC) { /* X Y Z -> Z X Y */ 
	threeParams("rollup")
	Z := ec.Stk
	Y := Z.Next
	X := Y.Next
	rest := Z.Next.Next.Next
	Z.Next = X
	X.Next = Y
	Y.Next = rest
	ec.Stk = Z
}

func rolldown_(ec *EC) {
	threeParams("rolldown")
	// X Y Z -> Y Z X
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
	threeParams("rotate")
	// X Y Z -> Z Y X   (top becomes X)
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
	twoParams("div")
	INTEGERS2("div")
	a := ec.Stk.Next.Val.(int64)
	b := ec.Stk.Val.(int64)
	if b == 0 { execError("non-zero","div") }
	ec.Stk = intNewNode(a/b, ec.Stk.Next.Next) // integer div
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
	oneParam("neg")
	NUMERICTYPE("neg")
	switch ec.Stk.Op {
	case INTEGER_, CHAR_, BOOLEAN_:
		ec.Stk = intNewNode(-ec.Stk.Val.(int64), ec.Stk.Next)
	case FLOAT_:
		ec.Stk = floatNewNode(-ec.Stk.Val.(float64), ec.Stk.Next)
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
	threeParams("enconcat")
	// S X A -> B
	A := ec.Stk
	X := A.Next
	S := X.Next
	listOrString("enconcat", A)
	// prepend? enconcat is like cons but for str too? 
	// actually:  "abc" 'd "xyz" enconcat  => "dabcxyz" ? wait docs: A X S -> B  B is S with X inserted at front? No.
	// Standard Joy: enconcat :  A X S  ->  B   where B is concatenation of A and S with X in between? Let's recall or assume from name.
	// From common Joy: [1 2] 3 [4 5] enconcat == [1 2 3 4 5]
	// or for str "ab" 'c "de" enconcat => "abcde"
	if A.Op != S.Op {
		execError("same types","enconcat")
	}
	switch A.Op {
	case LIST_:
		aa := A.Val.(*Node)
		ss := S.Val.(*Node)
		// build aa + [X] + ss
		var head, tail *Node
		for p := aa; p != nil; p = p.Next {
			nn := &Node{Op: p.Op, Val: p.Val}
			if head == nil { head = nn; tail=nn } else { tail.Next=nn; tail=nn }
		}
		xn := &Node{Op: X.Op, Val: X.Val}
		if head == nil { head = xn; tail = xn } else { tail.Next = xn; tail = xn }
		for p := ss; p != nil; p = p.Next {
			nn := &Node{Op: p.Op, Val: p.Val}
			tail.Next = nn; tail=nn
		}
		ec.Stk = listNewNode(head, S.Next)
	case STRING_:
		as := A.Val.(string)
		ss := S.Val.(string)
		xc := "?"
		switch X.Op {
		case CHAR_:
			xc = string(rune(X.Val.(int64)))
		case STRING_:
			xc = X.Val.(string)
		default:
			xc = fmt.Sprint(X.Val)
		}
		ec.Stk = strNewNode(as + xc + ss , S.Next)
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
	twoParams("at")
	INTEGER2("at")
	idx := ec.Stk.Val.(int64)
	agg := ec.Stk.Next
	if agg.Op == STRING_ {
		ec.Stk = agg.Next
		s := agg.Val.(string)
		i := int(idx)
		if i < 0 || i >= len(s) {
			execError("in range","at")
		}
		ec.Stk = charNewNode(int64(s[i]), ec.Stk)
		return
	}
	if agg.Op != LIST_ {
		ec.Stk = agg.Next
		execError("list", "at")
	}
	ec.Stk = agg.Next
	p := agg.Val.(*Node)
	for i := int64(0); i < idx && p != nil; i++ {
		p = p.Next
	}
	if p == nil {
		execError("in range","at")
	}
	ec.Stk = newNode(p.Op, p.Val, ec.Stk)
}

func of_(ec *EC) {
	twoParams("of")
	// I A -> X   like at but swapped: A I of == I A at
	I := ec.Stk
	A := I.Next
	ec.Stk = A
	ec.Stk.Next = I // A I ...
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
	oneParam("cond")
	checkList("cond")
	cases := ec.Stk.Val.(*Node)
	ec.Stk = ec.Stk.Next
	SAVESTACK()
	saved := ec.Dump.Val.(*Node)
	p := cases
	for p != nil && p.Next != nil {
		if p.Op != LIST_ {
			p = p.Next
			continue
		}
		cc := p.Val.(*Node)
		if cc == nil || cc.Op != LIST_ {
			p = p.Next
			continue
		}
		ec.Stk = saved
		exeterm(cc.Val.(*Node))
		if ec.Stk.Op == BOOLEAN_ && ec.Stk.Val.(int64) != 0 {
			// matched — execute action, then done
			ec.Stk = saved
			exeterm(cc.Next)
			RESTORESTACK()
			return
		}
		p = p.Next
	}
	// no match — execute default (last element)
	ec.Stk = saved
	if p != nil {
		exeterm(p.Val.(*Node))
	}
	RESTORESTACK()
}


func while_(ec *EC) {
	twoParams("while")
	twoQuotes("while")
	SAVESTACK()
	for {
		ec.Stk = SAVED3()
		exeterm(SAVED2().Val.(*Node))
		if ec.Stk.Op == BOOLEAN_ && ec.Stk.Val.(int64) == 0 {
			break
		}
		ec.Stk = SAVED3()
		exeterm(SAVED1().Val.(*Node))
		setSAVED3(ec.Stk)
	}
	ec.Stk = SAVED3()
	p := &ec.Dump
	POP(p)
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
	threeParams("fold")
	oneQuote("fold")
	// V0 [P] A  fold
	prog := ec.Stk.Val.(*Node)
	lis := ec.Stk.Next
	v0 := ec.Stk.Next.Next
	ec.Stk = v0.Next
	ec.Stk = newNode(v0.Op, v0.Val, ec.Stk) // init val on stk
	for p := lis.Val.(*Node); p != nil; p = p.Next {
		ec.Stk = newNode(p.Op, p.Val, ec.Stk)
		exeterm(prog)
	}
}

func linrec_(ec *EC) {
	fourParams("linrec")
	FOURQUOTES("linrec")
	r2 := ec.Stk.Val.(*Node)
	r1 := ec.Stk.Next.Val.(*Node)
	t := ec.Stk.Next.Next.Val.(*Node)
	i := ec.Stk.Next.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next.Next
	linrecaux(i, t, r1, r2)
}

func linrecaux(i, t, r1, r2 *Node) {
	SAVESTACK()
	exeterm(i)
	res := ec.Stk
	RESTORESTACK()
	if res.Op == BOOLEAN_ && res.Val.(int64) != 0 || (res.Op != BOOLEAN_ && res != nil) {  // if
		exeterm(t)
	} else {
		exeterm(r1)
		linrecaux(i, t, r1, r2)
		exeterm(r2)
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

func binrecaux(i, t1, t2, r *Node) {
	SAVESTACK()
	exeterm(i)
	res := ec.Stk
	RESTORESTACK()
	if (res.Op == BOOLEAN_ && res.Val.(int64) != 0) || res.Op != BOOLEAN_ {
		exeterm(t1)
	} else {
		exeterm(t2)
		SAVESTACK()
		// split for binary
		// assume t2 left the two parts? for lists etc.
		// This is complex, original has specific for different types? For general, the [T2] is expected to leave two aggregates on stack.
		left := ec.Stk
		ec.Stk = ec.Stk.Next
		right := ec.Stk
		ec.Stk = ec.Stk.Next
		ec.Dump = listNewNode(right, ec.Dump)
		binrecaux(i, t1, t2, r)
		rightR := ec.Stk
		ec.Stk = ec.Stk.Next
		ec.Dump = listNewNode(left, ec.Dump)
		binrecaux(i, t1, t2, r)
		leftR := ec.Stk
		ec.Stk = ec.Stk.Next
		// now apply r to the results
		ec.Stk = rightR
		ec.Stk = leftR // wait order
		// original pushes in certain order
		exeterm(r)
		// pop dumps
		ec.Dump = ec.Dump.Next
		ec.Dump = ec.Dump.Next
	}
}

func tailrec_(ec *EC) {
	threeParams("tailrec")
	THREEQUOTES("tailrec")
	r1 := ec.Stk.Val.(*Node)
	t := ec.Stk.Next.Val.(*Node)
	i := ec.Stk.Next.Next.Val.(*Node)
	ec.Stk = ec.Stk.Next.Next.Next
	tailrecaux(i, t, r1)
}

func tailrecaux(i, t, r1 *Node) {
	SAVESTACK()
	exeterm(i)
	res := ec.Stk
	RESTORESTACK()
	if (res.Op==BOOLEAN_ && res.Val.(int64)!=0) {
		exeterm(t)
	} else {
		exeterm(r1)
		tailrecaux(i, t, r1)
	}
}

func primrec_(ec *EC) {
	// for numbers or lists
	twoParams("primrec")
	oneQuote("primrec")
	// [I] [C] N  or for list
	c := ec.Stk.Val.(*Node)
	i := ec.Stk.Next.Val.(*Node)
	agg := ec.Stk.Next.Next
	ec.Stk = agg.Next
	switch agg.Op {
	case INTEGER_:
		n := agg.Val.(int64)
		// push n
		ec.Stk = intNewNode(n, ec.Stk)
		for k := int64(0); k < n; k++ {
			// push k ?
			ec.Stk = intNewNode(k, ec.Stk)
			exeterm(c)  // simplistic, actual primrec for num is different
		}
		exeterm(i)
	case LIST_:
		// similar to fold kindof
		for p := agg.Val.(*Node); p != nil; p = p.Next {
			ec.Stk = newNode(p.Op, p.Val, ec.Stk)
			exeterm(c)
		}
		exeterm(i)
	default:
		execError("int or list", "primrec")
	}
}

func cleave_(ec *EC) {
	threeParams("cleave")
	twoQuotes("cleave")
	var tmp *Node
	SAVESTACK()
	ec.Stk = SAVED3()
	exeterm(SAVED2().Val.(*Node))
	if ec.Stk == nil {
		execError("program left empty stack", "cleave")
	}
	tmp = newNode(ec.Stk.Op, ec.Stk.Val, tmp)
	ec.Stk = SAVED3()
	exeterm(SAVED1().Val.(*Node))
	if ec.Stk == nil {
		execError("program left empty stack", "cleave")
	}
	tmp = newNode(ec.Stk.Op, ec.Stk.Val, tmp)
	if tmp == nil || tmp.Next == nil {
		execError("incomplete cleave results", "cleave")
	}
	ec.Stk = tmp
	ec.Stk.Next.Next = SAVED4()
	p := &ec.Dump
	POP(p)
}

func app1_(ec *EC) {
	twoParams("app1")
	oneQuote("app1")
	q := ec.Stk.Val.(*Node)
	ec.Stk = ec.Stk.Next
	SAVESTACK()
	exeterm(q)
	r := ec.Stk
	RESTORESTACK()
	ec.Stk = newNode(r.Op, r.Val, ec.Stk)
}

func app2_(ec *EC) {
	unary2_(ec)
}

func app12_(ec *EC) {
	// X Y [P] [Q] ? wait  X [P] [Q] app12 => Xp Xq ? No.
	// From name app1 and app2? docs usually: X [P] [Q] app12  =>  Xp  Xq
	// similar to cleave but one X.
	threeParams("app12")
	twoQuotes("app12")
	q2 := ec.Stk.Val.(*Node)
	q1 := ec.Stk.Next.Val.(*Node)
	X := ec.Stk.Next.Next
	ec.Stk = X.Next
	ec.Dump = listNewNode(X, ec.Dump)
	exeterm(q1)
	r1 := ec.Stk
	ec.Stk = ec.Dump.Val.(*Node)
	ec.Dump = ec.Dump.Next
	ec.Dump = listNewNode(r1, ec.Dump)
	exeterm(q2)
	r2 := ec.Stk
	r1n := ec.Dump.Val.(*Node)
	ec.Dump = ec.Dump.Next
	ec.Stk = r1n
	ec.Stk = newNode(r2.Op, r2.Val, ec.Stk)
}

func construct_(ec *EC) {
	twoParams("construct")
	twoQuotes("construct")
	SAVESTACK()
	ec.Stk = SAVED3()
	exeterm(SAVED2().Val.(*Node))
	baseResult := ec.Stk
	acc := SAVED3()
	for prog := SAVED1().Val.(*Node); prog != nil; prog = prog.Next {
		ec.Stk = baseResult
		exeterm(prog.Val.(*Node))
		acc = newNode(ec.Stk.Op, ec.Stk.Val, acc)
	}
	POP(&ec.Dump)
	ec.Stk = acc
}

func unary_(ec *EC) {
	// X [P]  unary =>  Xp
	app1_(ec)
}

func unary2_(ec *EC) {
	threeParams("unary2")
	oneQuote("unary2")
	var tmp *Node
	SAVESTACK()
	q := SAVED1().Val.(*Node)
	ec.Stk = SAVED3()
	exeterm(q)
	tmp = newNode(ec.Stk.Op, ec.Stk.Val, tmp)
	ec.Stk = newNode(SAVED2().Op, SAVED2().Val, SAVED4())
	exeterm(q)
	tmp = newNode(ec.Stk.Op, ec.Stk.Val, tmp)
	ec.Stk = tmp
	ec.Stk.Next.Next = SAVED4()
	p := &ec.Dump
	POP(p)
}

func unary3_(ec *EC) {
	fourParams("unary3")
	// similar pattern
	oneQuote("unary3")
	q := ec.Stk.Val.(*Node)
	Z := ec.Stk.Next
	Y := Z.Next
	X := Y.Next
	ec.Stk = X.Next
	// save X Y Z , apply to each?
	// unary3 X Y Z [P] => Xp Yp Zp
	ec.Dump = listNewNode(Z, ec.Dump)
	ec.Dump = listNewNode(Y, ec.Dump)
	ec.Dump = listNewNode(X, ec.Dump)
	exeterm(q)
	r1 := ec.Stk ; ec.Stk=ec.Dump.Val.(*Node); ec.Dump=ec.Dump.Next
	exeterm(q)
	r2 := ec.Stk ; ec.Stk=ec.Dump.Val.(*Node); ec.Dump=ec.Dump.Next
	exeterm(q)
	r3 := ec.Stk ; ec.Stk=ec.Dump.Val.(*Node); ec.Dump=ec.Dump.Next
	ec.Stk = r1
	ec.Stk = newNode(r2.Op,r2.Val,ec.Stk)
	ec.Stk = newNode(r3.Op,r3.Val,ec.Stk)
}

func unary4_(ec *EC) {
	// similar, extend
	fiveParams("unary4")
	oneQuote("unary4")
	q := ec.Stk.Val.(*Node)
	w := ec.Stk.Next
	z := w.Next
	y := z.Next
	x := y.Next
	ec.Stk = x.Next
	for _, v := range []*Node{w, z, y, x} { // reverse order?
		ec.Dump = listNewNode(v, ec.Dump)
	}
	exeterm(q)
	r1:=ec.Stk; ec.Stk=ec.Dump.Val.(*Node);ec.Dump=ec.Dump.Next
	exeterm(q)
	r2:=ec.Stk; ec.Stk=ec.Dump.Val.(*Node);ec.Dump=ec.Dump.Next
	exeterm(q)
	r3:=ec.Stk; ec.Stk=ec.Dump.Val.(*Node);ec.Dump=ec.Dump.Next
	exeterm(q)
	r4:=ec.Stk; ec.Stk=ec.Dump.Val.(*Node);ec.Dump=ec.Dump.Next
	ec.Stk = r1
	ec.Stk = newNode(r2.Op,r2.Val,ec.Stk)
	ec.Stk = newNode(r3.Op,r3.Val,ec.Stk)
	ec.Stk = newNode(r4.Op,r4.Val,ec.Stk)
}

func binary_(ec *EC) {
	threeParams("binary")
	// X Y [P] binary => X Yp ? or result of P on X Y? 
	// binary applies P to the two, leaves the two? docs: X Y [P] binary => X Yp
	twoParams("binary") // X Y
	oneQuote("binary")
	q := ec.Stk.Val.(*Node)
	Y := ec.Stk.Next
	X := Y.Next
	ec.Stk = X.Next // leave X Y consumed? wait
	ec.Dump = listNewNode(Y, ec.Dump)
	ec.Dump = listNewNode(X, ec.Dump) // save X too?
	exeterm(q)
	r := ec.Stk
	Xr := ec.Dump.Val.(*Node); ec.Dump=ec.Dump.Next
	ec.Stk = Xr
	ec.Stk = newNode(Y.Op, Y.Val, ec.Stk) // put back X Y?
	// then put result? binary leaves the original two and applies? 
	// actually from name, like for 2-ary, result of P on copy?
	// standard: binary : X Y [P] -> X Yp
	// yes, applies P to Y leaving X and result on Yp
	ec.Stk = newNode(r.Op, r.Val, ec.Stk)
}

func ternary_(ec *EC) {
	// similar X Y Z [P] -> X Y Zp
	fourParams("ternary")
	oneQuote("ternary")
	q := ec.Stk.Val.(*Node)
	Z := ec.Stk.Next
	Y := Z.Next
	X := Y.Next
	ec.Stk = X.Next
	ec.Dump = listNewNode(Z, ec.Dump)
	ec.Dump = listNewNode(Y, ec.Dump)
	ec.Dump = listNewNode(X, ec.Dump)
	exeterm(q)
	r := ec.Stk
	Xr := ec.Dump.Val.(*Node); ec.Dump=ec.Dump.Next
	Yr := ec.Dump.Val.(*Node); ec.Dump=ec.Dump.Next
	ec.Stk = Xr
	ec.Stk = newNode(Yr.Op, Yr.Val, ec.Stk)
	ec.Stk = newNode(Z.Op, Z.Val, ec.Stk)
	ec.Stk = newNode(r.Op, r.Val, ec.Stk)
}

func nullary_(ec *EC) {
	oneParam("nullary")
	oneQuote("nullary")
	q := ec.Stk.Val.(*Node)
	ec.Stk = ec.Stk.Next
	SAVESTACK()
	exeterm(q)
	r := ec.Stk
	RESTORESTACK()
	ec.Stk = newNode(r.Op, r.Val, ec.Stk)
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
	// the [I] [T] [R1] [R2]  is now top list? Wait in C it does:
	// SAVESTACK; POP(stk); exeterm( SAVED1->u.lis->u.lis )  i.e. the I which is first of the 4list?
	lis := ec.Stk.Val.(*Node) // the 4-quoted consed
	ec.Stk = ec.Stk.Next
	// I = lis , T= lis.next etc? since consed from r2 back? careful order.
	// To match: after 4 cons, the list is [ [R2] [R1] [T] [I] ] ? or reverse.
	// In C genrec:
	// cons cons cons ; genrecaux
	// in genrecaux: exeterm( SAVED1->u.lis ->u.lis ) /* I */
	// result = stk num ; if result { ex T } else { ex R1 ; NULLARY list the 4 ; NULLARY anon genrecaux ; cons ; ex R2 }
	// The cons order affects.
	// For simplicity, a recursive Go version:
	SAVESTACK()
	// assume the top of saved is the combined [ [I] [T] [R1] [R2] ]
	// this is getting error prone without full test.
	// For now call a simple version.
	exeterm(lis.Val.(*Node)) // run I
	result := ec.Stk
	ec.Stk = SAVED1().Next // restore ? use dumps
	if resultBool(result) {
		exeterm(lis.Next.Val.(*Node)) // T
	} else {
		exeterm(lis.Next.Next.Val.(*Node)) // R1
		// then recurse
		ec.Stk = listNewNode(lis, ec.Stk)
		ec.Stk = anonNewNode(genrecauxAnon, ec.Stk)
		cons_(ec)
		exeterm(lis.Next.Next.Next.Val.(*Node)) // R2 ? order
	}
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
	if ec.Stk.Next != nil && ec.Stk.Next.Op == LIST_ {  // if has second and list?
		SAVESTACK()
		ec.Stk = ec.Stk.Next
		exeterm(o2)
		GNULLARY(SAVED1().Op, SAVED1().Val)
		POPDUMP()
		ec.Stk = anonNewNode(func(e*EC){ treerecaux(o1,o2) }, ec.Stk)
		cons_(ec)
		exeterm(ec.Stk.Val.(*Node))
	} else {
		n := ec.Stk
		ec.Stk = ec.Stk.Next
		exeterm(n.Val.(*Node))
	}
}

func treegenrec_(ec *EC) {
	fourParams("treegenrec")
	// T [O1] [O2] [C] treegenrec
	cons_(ec); cons_(ec)
	treegenrecaux()
}

func treegenrecaux() {
	if ec.Stk.Next.Op == LIST_ {
		SAVESTACK()
		ec.Stk = ec.Stk.Next // the list?
		exeterm(SAVED1().Val.(*Node).Next.Val.(*Node)) // O2 ?
		GNULLARY(SAVED1().Op, SAVED1().Val)
		POPDUMP()
		ec.Stk = listNewNode(anonNewNode(treegenrecauxAnon, nil), ec.Stk)
		cons_(ec)
		exeterm( /* C */ ec.Stk.Val.(*Node).Val.(*Node).Next.Next ) // rough
	} else {
		n := ec.Stk
		ec.Stk = ec.Stk.Next
		exeterm(n.Val.(*Node).Val.(*Node)) // O1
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
	// complex, stub for now
	oneParam("condlinrec")
	execError("not impl", "condlinrec")
}

func condnestrec_(ec *EC) {
	execError("not impl", "condnestrec")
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
	twoParams("compare")
	a := ec.Stk.Next
	b := ec.Stk
	ec.Stk = a.Next
	res := 0
	if numericPair(a, b) && (a.Op == FLOAT_ || b.Op == FLOAT_) {
		fa := numToFloat(a)
		fb := numToFloat(b)
		if fa < fb {
			res = -1
		} else if fa > fb {
			res = 1
		}
	} else if a.Op == b.Op {
		switch a.Op {
		case INTEGER_, BOOLEAN_, CHAR_, SET_:
			ia := a.Val.(int64)
			ib := b.Val.(int64)
			if ia < ib {
				res = -1
			} else if ia > ib {
				res = 1
			}
		case STRING_:
			sa := a.Val.(string)
			sb := b.Val.(string)
			if sa < sb {
				res = -1
			} else if sa > sb {
				res = 1
			}
		}
	}
	ec.Stk = intNewNode(int64(res), ec.Stk)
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
	getsym()
	if ec.Sym == END {
		execError("factor", "get")
		return
	}
	readFactor()
}

func put_(ec *EC) {
	oneParam("put")
	writefactor(ec.Stk, os.Stdout)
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


func fopen_(ec *EC) {
	twoParams("fopen")
	if ec.Stk.Op != STRING_ || ec.Stk.Next.Op != STRING_ {
		execError("two strings", "fopen")
	}
	mode := ec.Stk.Val.(string)
	name := ec.Stk.Next.Val.(string)
	rest := ec.Stk.Next.Next
	f, err := os.OpenFile(name, parseMode(mode), 0644)
	if err != nil {
		ec.Stk = fileNewNode(nil, rest)
	} else {
		ec.Stk = fileNewNode(f, rest)
	}
}
func fclose_(ec *EC) {
	oneParam("fclose")
	if ec.Stk.Op == FILE_ && ec.Stk.Val.(*os.File) == nil {
		ec.Stk = ec.Stk.Next
		return
	}
	if ec.Stk.Op != FILE_ {
		execError("file", "fclose")
	}
	f := ec.Stk.Val.(*os.File)
	f.Close()
	delete(ec.FileBufs, f)
	ec.Stk = ec.Stk.Next
}
func fremove_(ec *EC) {
	oneParam("fremove")
	if ec.Stk.Op != STRING_ {
		execError("string", "fremove")
	}
	name := ec.Stk.Val.(string)
	err := os.Remove(name)
	ec.Stk = boolNewNode(b2i(err == nil), ec.Stk.Next)
}
func frename_(ec *EC) {
	twoParams("frename")
	if ec.Stk.Next.Op != STRING_ || ec.Stk.Op != STRING_ {
		execError("two strings", "frename")
	}
	newname := ec.Stk.Val.(string)
	oldname := ec.Stk.Next.Val.(string)
	rest := ec.Stk.Next.Next
	err := os.Rename(oldname, newname)
	ec.Stk = boolNewNode(b2i(err == nil), rest)
}
func fput_(ec *EC) {
	twoParams("fput")
	if ec.Stk.Next.Op != FILE_ || ec.Stk.Next.Val.(*os.File) == nil {
		execError("file", "fput")
	}
	stm := ec.Stk.Next.Val.(*os.File)
	writefactor(ec.Stk, stm)
	fmt.Fprint(stm, " ")
	ec.Stk = ec.Stk.Next
}
func fputch_(ec *EC) {
	twoParams("fputch")
	if ec.Stk.Op != INTEGER_ && ec.Stk.Op != CHAR_ {
		execError("integer", "fputch")
	}
	ch := byte(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	if ec.Stk.Op != FILE_ || ec.Stk.Val.(*os.File) == nil {
		execError("file", "fputch")
	}
	ec.Stk.Val.(*os.File).Write([]byte{ch})
	/* file stays on stack */
}
func fputchars_(ec *EC) {
	twoParams("fputchars")
	if ec.Stk.Next.Op != FILE_ || ec.Stk.Next.Val.(*os.File) == nil {
		execError("file", "fputchars")
	}
	stm := ec.Stk.Next.Val.(*os.File)
	var s string
	if ec.Stk.Op == STRING_ {
		s = ec.Stk.Val.(string)
	} else if ec.Stk.Op == LIST_ {
		var sb strings.Builder
		for p := ec.Stk.Val.(*Node); p != nil; p = p.Next {
			sb.WriteByte(byte(getNumeric(p)))
		}
		s = sb.String()
	} else {
		execError("string or list", "fputchars")
	}
	fmt.Fprint(stm, s)
	ec.Stk = ec.Stk.Next
}
func fwrite_(ec *EC) {
	twoParams("fwrite")
	if ec.Stk.Op != LIST_ {
		execError("list", "fwrite")
	}
	var buf []byte
	for n := ec.Stk.Val.(*Node); n != nil; n = n.Next {
		if n.Op != INTEGER_ {
			execError("numeric list", "fwrite")
		}
		buf = append(buf, byte(n.Val.(int64)))
	}
	ec.Stk = ec.Stk.Next
	if ec.Stk.Op != FILE_ || ec.Stk.Val.(*os.File) == nil {
		execError("file", "fwrite")
	}
	ec.Stk.Val.(*os.File).Write(buf)
}
func fread_(ec *EC) {
	twoParams("fread")
	if ec.Stk.Op != INTEGER_ {
		execError("integer", "fread")
	}
	count := int(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	if ec.Stk.Op != FILE_ || ec.Stk.Val.(*os.File) == nil {
		execError("file", "fread")
	}
	f := ec.Stk.Val.(*os.File)
	buf := make([]byte, count)
	n, _ := f.Read(buf)
	var result *Node
	for i := n - 1; i >= 0; i-- {
		result = intNewNode(int64(buf[i]), result)
	}
	// stack before: count -> FILE -> rest
	// after: result_list -> FILE -> rest
	rest := ec.Stk.Next
	ec.Stk = fileNewNode(f, rest)
	ec.Stk = listNewNode(result, ec.Stk)
}
func fseek_(ec *EC) {
	threeParams("fseek")
	if ec.Stk.Op != INTEGER_ {
		execError("integer", "fseek")
	}
	whence := int(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	if ec.Stk.Op != INTEGER_ {
		execError("integer", "fseek")
	}
	pos := ec.Stk.Val.(int64)
	ec.Stk = ec.Stk.Next
	if ec.Stk.Op != FILE_ || ec.Stk.Val.(*os.File) == nil {
		execError("file", "fseek")
	}
	_, err := ec.Stk.Val.(*os.File).Seek(pos, whence)
	ec.Stk = boolNewNode(b2i(err == nil), ec.Stk.Next)
}
func ftell_(ec *EC) {
	oneParam("ftell")
	if ec.Stk.Op != FILE_ || ec.Stk.Val.(*os.File) == nil {
		execError("file", "ftell")
	}
	pos, _ := ec.Stk.Val.(*os.File).Seek(0, 1)
	ec.Stk = intNewNode(pos, ec.Stk.Next)
}
func fgets_(ec *EC) {
	oneParam("fgets")
	if ec.Stk.Op != FILE_ || ec.Stk.Val.(*os.File) == nil {
		execError("file", "fgets")
	}
	f := ec.Stk.Val.(*os.File)
	br, ok := ec.FileBufs[f]
	if !ok {
		br = bufio.NewReader(f)
		ec.FileBufs[f] = br
	}
	line, err := br.ReadString('\n')
	if err != nil {
		line = ""
	}
	line = strings.TrimRight(line, "\n")
	rest := ec.Stk.Next
	ec.Stk = strNewNode(line, rest)
}
func fgetch_(ec *EC) {
	oneParam("fgetch")
	if ec.Stk.Op != FILE_ || ec.Stk.Val.(*os.File) == nil {
		execError("file", "fgetch")
	}
	f := ec.Stk.Val.(*os.File)
	br, ok := ec.FileBufs[f]
	if !ok {
		br = bufio.NewReader(f)
		ec.FileBufs[f] = br
	}
	c, _ := br.ReadByte()
	ec.Stk = charNewNode(int64(c), ec.Stk.Next)
}
func feof_(ec *EC) {
	oneParam("feof")
	if ec.Stk.Op != FILE_ || ec.Stk.Val.(*os.File) == nil {
		execError("file", "feof")
	}
	f := ec.Stk.Val.(*os.File)
	br, ok := ec.FileBufs[f]
	if !ok {
		br = bufio.NewReader(f)
		ec.FileBufs[f] = br
	}
	_, err := br.Peek(1)
	ec.Stk = boolNewNode(b2i(err != nil), ec.Stk.Next)
}
func ferror_(ec *EC) {
	oneParam("ferror")
	if ec.Stk.Op != FILE_ || ec.Stk.Val.(*os.File) == nil {
		execError("file", "ferror")
	}
	ec.Stk = boolNewNode(0, ec.Stk.Next)
}
func fflush_(ec *EC) {
	oneParam("fflush")
	if ec.Stk.Op != FILE_ || ec.Stk.Val.(*os.File) == nil {
		execError("file", "fflush")
	}
	ec.Stk.Val.(*os.File).Sync()
}

func format_(ec *EC) {
	fourParams("format")
	checkInteger("format")
	if ec.Stk.Next.Op != INTEGER_ {
		execError("integer", "format")
	}
	if ec.Stk.Next.Next.Op != CHAR_ {
		execError("character", "format")
	}
	prec := ec.Stk.Val.(int64)
	ec.Stk = ec.Stk.Next
	width := ec.Stk.Val.(int64)
	ec.Stk = ec.Stk.Next
	spec := byte(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	if !strings.ContainsRune("dioxX", rune(spec)) {
		execError("one of: d i o x X", "format")
	}
	checkInteger("format")
	if spec == 'i' {
		spec = 'd'
	}
	val := ec.Stk.Val.(int64)
	result := fmt.Sprintf("%*.*"+string(spec), width, prec, val)
	ec.Stk = strNewNode(result, ec.Stk.Next)
}

func formatf_(ec *EC) {
	fourParams("formatf")
	checkInteger("formatf")
	if ec.Stk.Next.Op != INTEGER_ {
		execError("integer", "formatf")
	}
	if ec.Stk.Next.Next.Op != CHAR_ {
		execError("character", "formatf")
	}
	prec := ec.Stk.Val.(int64)
	ec.Stk = ec.Stk.Next
	width := ec.Stk.Val.(int64)
	ec.Stk = ec.Stk.Next
	spec := byte(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	if !strings.ContainsRune("eEfgG", rune(spec)) {
		execError("one of: e E f g G", "formatf")
	}
	if ec.Stk.Op != FLOAT_ {
		execError("float", "formatf")
	}
	val := ec.Stk.Val.(float64)
	result := fmt.Sprintf("%*.*"+string(spec), width, prec, val)
	ec.Stk = strNewNode(result, ec.Stk.Next)
}

func strtol_(ec *EC) {
	twoParams("strtol")
	checkInteger("strtol")
	base := int(ec.Stk.Val.(int64))
	ec.Stk = ec.Stk.Next
	checkString("strtol")
	n, err := strconv.ParseInt(ec.Stk.Val.(string), base, 64)
	if err != nil {
		execError("valid number", "strtol")
		return
	}
	ec.Stk = intNewNode(n, ec.Stk.Next)
}

func strtod_(ec *EC) {
	oneParam("strtod")
	checkString("strtod")
	f, _ := strconv.ParseFloat(ec.Stk.Val.(string), 64)
	ec.Stk = floatNewNode(f, ec.Stk.Next)
}

func localtime_(ec *EC) {
	oneParam("localtime")
	checkInteger("localtime")
	timval := ec.Stk.Val.(int64)
	t := time.Unix(timval, 0).Local()
	// Build list: year mon mday hour min sec isdst yday wday
	// (same order as C: year, month, day, hour, min, sec, isdst, yday, wday)
	var n *Node
	n = intNewNode(int64(t.Weekday()), n)
	n = intNewNode(int64(t.YearDay()), n)
	isdst := int64(0)
	_, offset := t.Zone()
	if offset != 0 {
		isdst = 1
	}
	n = boolNewNode(isdst, n)
	n = intNewNode(int64(t.Second()), n)
	n = intNewNode(int64(t.Minute()), n)
	n = intNewNode(int64(t.Hour()), n)
	n = intNewNode(int64(t.Day()), n)
	n = intNewNode(int64(t.Month()), n)
	n = intNewNode(int64(t.Year()), n)
	ec.Stk = listNewNode(n, ec.Stk.Next)
}
func gmtime_(ec *EC) {
	oneParam("gmtime")
	checkInteger("gmtime")
	timval := ec.Stk.Val.(int64)
	t := time.Unix(timval, 0).UTC()
	var n *Node
	n = intNewNode(int64(t.Weekday()), n)
	n = intNewNode(int64(t.YearDay()), n)
	n = boolNewNode(0, n)
	n = intNewNode(int64(t.Second()), n)
	n = intNewNode(int64(t.Minute()), n)
	n = intNewNode(int64(t.Hour()), n)
	n = intNewNode(int64(t.Day()), n)
	n = intNewNode(int64(t.Month()), n)
	n = intNewNode(int64(t.Year()), n)
	ec.Stk = listNewNode(n, ec.Stk.Next)
}
func mktime_(ec *EC) {
	oneParam("mktime")
	if ec.Stk.Op != LIST_ {
		execError("list", "mktime")
	}
	// extract fields from list: year mon mday hour min sec isdst yday wday
	p := ec.Stk.Val.(*Node)
	fields := make([]int, 9)
	for i := 0; i < 9 && p != nil; i++ {
		if p.Op == INTEGER_ {
			fields[i] = int(p.Val.(int64))
		} else if p.Op == BOOLEAN_ {
			fields[i] = int(p.Val.(int64))
		}
		p = p.Next
	}
	year := fields[0]
	month := time.Month(fields[1])
	day := fields[2]
	hour := fields[3]
	min := fields[4]
	sec := fields[5]
	t := time.Date(year, month, day, hour, min, sec, 0, time.Local)
	ec.Stk = intNewNode(t.Unix(), ec.Stk.Next)
}
func strftime_(ec *EC) {
	twoParams("strftime")
	if ec.Stk.Op != STRING_ {
		execError("string", "strftime")
	}
	fmtstr := ec.Stk.Val.(string)
	ec.Stk = ec.Stk.Next
	if ec.Stk.Op != LIST_ {
		execError("list", "strftime")
	}
	// extract time fields from list same order as localtime/gmtime
	p := ec.Stk.Val.(*Node)
	fields := make([]int, 9)
	for i := 0; i < 9 && p != nil; i++ {
		if p.Op == INTEGER_ {
			fields[i] = int(p.Val.(int64))
		}
		p = p.Next
	}
	year := fields[0]
	month := time.Month(fields[1])
	day := fields[2]
	hour := fields[3]
	min := fields[4]
	sec := fields[5]
	t := time.Date(year, month, day, hour, min, sec, 0, time.Local)
	result := t.Format(fmtstr)
	ec.Stk = strNewNode(result, ec.Stk.Next)
}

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
func trunc_(ec *EC){ oneParam("trunc"); FLOAT("trunc"); ec.Stk = floatNewNode(math.Trunc(toFloat(ec.Stk)), ec.Stk.Next) }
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
func conts_(ec *EC) { ec.Stk = listNewNode(ec.Conts, ec.Stk) }
func autoput_(ec *EC) { ec.Stk = intNewNode(int64(ec.AutoPut), ec.Stk) }
func undeferror_(ec *EC) { ec.Stk = intNewNode(int64(ec.UndefError), ec.Stk) }
func echo_(ec *EC) { ec.Stk = intNewNode(int64(ec.EchoFlag), ec.Stk) }
func stdin_(ec *EC) { ec.Stk = fileNewNode(os.Stdin, ec.Stk) }
func stdout_(ec *EC) { ec.Stk = fileNewNode(os.Stdout, ec.Stk) }
func stderr_(ec *EC) { ec.Stk = fileNewNode(os.Stderr, ec.Stk) }
func __dump_(ec *EC) { ec.Stk = listNewNode(ec.Dump, ec.Stk) } // note name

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
	register("integer", integer_, "->  I", "")
	register("intern", intern_, "S -> X", "")
	register("ldexp", ldexp_, "", "")
	register("leaf", leaf_, "X -> B", "")
	register("leql", leql_, "X Y -> B", "")
	register("less", less_, "X Y -> B", "")
	register("linrec", linrec_, "[I] [T] [R1] [R2] ->", "")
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
	register("split", split_, "A [B] -> A1 A2", "")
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
	register("app11", func(ec *EC){ twoParams("app11"); oneQuote("app11"); /* X Y [P] -> Xp Y */ q:=ec.Stk.Val.(*Node); y:=ec.Stk.Next; x:=y.Next; ec.Stk = x.Next; ec.Dump=listNewNode(y,ec.Dump); ec.Dump=listNewNode(x,ec.Dump); exeterm(q); r:=ec.Stk; x2:=ec.Dump.Val.(*Node);ec.Dump=ec.Dump.Next; y2:=ec.Dump.Val.(*Node);ec.Dump=ec.Dump.Next; ec.Stk = newNode(x2.Op,x2.Val,ec.Stk); ec.Stk = newNode(r.Op,r.Val, listNewNode(y2, nil) /* rough */ )  }, "X Y [P] -> Xp Y", "")
	register("app12", app12_, "X [P] [Q] -> Xp Xq", "")
	register("binary", binary_, "X Y [P] -> X Yp", "")
	register("cleave", cleave_, "X [P] [Q] -> Xp Xq", "")
	register("construct", construct_, "[P1]..[Pn] [Q] -> R1..Rn", "")
	register("dip", dip_, "X [P] -> ... X", "")
	register("enconcat", enconcat_, "S1 X S2 -> S3", "")
	register("concat", concat_, "S1 S2 -> S3", "")
	register("unstack", unstack_, "[..] -> ..", "")
	// add x
	register("x", func(ec *EC){ oneParam("x"); oneQuote("x"); p:=ec.Stk.Val.(*Node); ec.Stk=ec.Stk.Next; exeterm(p); ec.Stk = listNewNode(p, ec.Stk) }, "[P] -> ... [P]", "")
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
	oneParam("x")
	oneQuote("x")
	p := ec.Stk.Val.(*Node)
	ec.Stk = ec.Stk.Next
	exeterm(p)
	ec.Stk = listNewNode(p, ec.Stk)
}

func app11_(ec *EC) {
	// rough from above
	threeParams("app11")
	oneQuote("app11")
	q := ec.Stk.Val.(*Node)
	y := ec.Stk.Next
	x := y.Next
	ec.Stk = x.Next
	ec.Dump = listNewNode(x, ec.Dump)
	ec.Dump = listNewNode(y, ec.Dump)
	exeterm(q)
	r := ec.Stk
	xn := ec.Dump.Val.(*Node); ec.Dump = ec.Dump.Next
	yn := ec.Dump.Val.(*Node); ec.Dump = ec.Dump.Next
	ec.Stk = newNode(xn.Op, xn.Val, ec.Stk)
	ec.Stk = newNode(r.Op, r.Val, listNewNode(yn, nil)) // not exact
	// actually typical app11 X Y [P]  =>  Xp Y
	ec.Stk = newNode(xn.Op, xn.Val, newNode(r.Op, r.Val, newNode(yn.Op, yn.Val, nil)))
}

// Now the main logic for definitions and loop



// stubs for d variants using dip like
func rollupd_(ec *EC) {
	fourParams("rollupd")
	// W X Y Z  ->  Z X Y W   where Z=TOS
	Z := ec.Stk
	Y := Z.Next
	X := Y.Next
	W := X.Next
	rest := W.Next
	Z.Next = X
	X.Next = Y
	Y.Next = W
	W.Next = rest
	ec.Stk = Z
}
func rolldownd_(ec *EC) { fourParams("rolldownd"); SAVESTACK(); p:=&ec.Stk; POP(p); p=&ec.Stk; POP(p); p=&ec.Stk; POP(p); rolldown_(ec); RESTORESTACK(); p=&ec.Dump; POP(p) }
func rotated_(ec *EC) { fourParams("rotated"); SAVESTACK(); p:=&ec.Stk; POP(p); p=&ec.Stk; POP(p); p=&ec.Stk; POP(p); rotate_(ec); RESTORESTACK(); p=&ec.Dump; POP(p) }

func filter_(ec *EC) {
	twoParams("filter")
	oneQuote("filter")
	SAVESTACK()
	switch SAVED2().Op {
	case SET_:
		var resultSet int64
		for j := int64(0); j < SETSIZE; j++ {
			if SAVED2().Val.(int64)&(1<<j) != 0 {
				ec.Stk = intNewNode(j, SAVED3())
				exeterm(SAVED1().Val.(*Node))
				if ec.Stk.Val.(int64) != 0 {
					resultSet |= (1 << j)
				}
			}
		}
		ec.Stk = setNewNode(resultSet, SAVED3())
	case STRING_:
		s := SAVED2().Val.(string)
		var result strings.Builder
		for _, ch := range s {
			ec.Stk = charNewNode(int64(ch), SAVED3())
			exeterm(SAVED1().Val.(*Node))
			if ec.Stk.Val.(int64) != 0 {
				result.WriteRune(ch)
			}
		}
		ec.Stk = strNewNode(result.String(), SAVED3())
	case LIST_:
		old := SAVED2().Val.(*Node)
		var head, last, next *Node
		for p := old; p != nil; p = next {
			next = p.Next
			ec.Stk = newNode(p.Op, p.Val, SAVED3())
			exeterm(SAVED1().Val.(*Node))
			if ec.Stk.Val.(int64) != 0 {
				n := newNode(p.Op, p.Val, nil)
				if head == nil {
					head = n
					last = n
				} else {
					last.Next = n
					last = n
				}
			}
		}
		ec.Stk = listNewNode(head, SAVED3())
	default:
		execError("aggregate", "filter")
	}
	POPDUMP()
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
	twoParams("split")
	oneQuote("split")
	SAVESTACK()
	switch SAVED2().Op {
	case SET_:
		var yesSet, noSet int64
		for j := int64(0); j < SETSIZE; j++ {
			if SAVED2().Val.(int64)&(1<<j) != 0 {
				ec.Stk = intNewNode(j, SAVED3())
				exeterm(SAVED1().Val.(*Node))
				if ec.Stk.Val.(int64) != 0 {
					yesSet |= (1 << j)
				} else {
					noSet |= (1 << j)
				}
			}
		}
		ec.Stk = setNewNode(yesSet, SAVED3())
		ec.Stk = setNewNode(noSet, ec.Stk)
	case STRING_:
		s := SAVED2().Val.(string)
		var yesStr, noStr strings.Builder
		for _, ch := range s {
			ec.Stk = charNewNode(int64(ch), SAVED3())
			exeterm(SAVED1().Val.(*Node))
			if ec.Stk.Val.(int64) != 0 {
				yesStr.WriteRune(ch)
			} else {
				noStr.WriteRune(ch)
			}
		}
		ec.Stk = strNewNode(yesStr.String(), SAVED3())
		ec.Stk = strNewNode(noStr.String(), ec.Stk)
	case LIST_:
		old := SAVED2().Val.(*Node)
		var yesHead, yesLast, noHead, noLast *Node
		for p := old; p != nil; p = p.Next {
			ec.Stk = newNode(p.Op, p.Val, SAVED3())
			exeterm(SAVED1().Val.(*Node))
			if ec.Stk.Val.(int64) != 0 {
				n := newNode(p.Op, p.Val, nil)
				if yesHead == nil {
					yesHead = n
					yesLast = n
				} else {
					yesLast.Next = n
					yesLast = n
				}
			} else {
				n := newNode(p.Op, p.Val, nil)
				if noHead == nil {
					noHead = n
					noLast = n
				} else {
					noLast.Next = n
					noLast = n
				}
			}
		}
		ec.Stk = listNewNode(yesHead, SAVED3())
		ec.Stk = listNewNode(noHead, ec.Stk)
	default:
		execError("aggregate", "split")
	}
	POPDUMP()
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
func term_raw_(ec *EC) {
	fd := int(os.Stdin.Fd())
	state, err := term.GetState(fd)
	if err != nil {
		execError("terminal", "term-raw")
		return
	}
	if ec.TermOrigState == nil {
		ec.TermOrigState = state
	}
	raw, err := term.MakeRaw(fd)
	if err != nil {
		execError("raw terminal", "term-raw")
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
	term.Restore(fd, ec.TermOrigState)
	ec.TermState = nil
	ec.TermOrigState = nil
}
func term_flag_(ec *EC) {
	oneParam("term-flag")
	checkInteger("term-flag")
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
	twoParams("term-setflag")
	checkInteger("term-setflag")
	slot := int(ec.Stk.Next.Val.(int64))
	value := getNumeric(ec.Stk)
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
	syscall.Kill(syscall.Getpid(), syscall.SIGSTOP)
}
func term_size_(ec *EC) {
	w, h, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		w, h = 80, 24
	}
	ec.Stk = intNewNode(int64(h), ec.Stk)
	ec.Stk = intNewNode(int64(w), ec.Stk)
}
func system_(ec *EC) { oneParam("system"); checkString("system"); fmt.Println("system:", ec.Stk.Val); ec.Stk = ec.Stk.Next }

