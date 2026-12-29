package main

import "testing"

func TestDebugRecProcsSwapWithHook(t *testing.T) {
	ec := newEC()
	initSymbolTable(ec)

	if got := primitiveEntry(ec, "linrec").Proc; !sameProc(got, linrec_) {
		t.Fatal("linrec should start on the fast proc")
	}
	prim := primitiveEntry(ec, "primrec").Proc

	ec.Debug = 1
	ec.DebugHook = anonNewNode(func(*EC) {}, nil)
	updateExecPath(ec)
	if !sameProc(primitiveEntry(ec, "linrec").Proc, linrecChecked) {
		t.Fatal("armed hook should install linrecChecked")
	}
	if !sameProc(primitiveEntry(ec, "while").Proc, whileChecked) ||
		!sameProc(primitiveEntry(ec, "tailrec").Proc, tailrecChecked) ||
		!sameProc(primitiveEntry(ec, "binrec").Proc, binrecChecked) ||
		!sameProc(primitiveEntry(ec, "genrec").Proc, genrecChecked) ||
		!sameProc(primitiveEntry(ec, "condlinrec").Proc, condlinrecChecked) ||
		!sameProc(primitiveEntry(ec, "condnestrec").Proc, condnestrecChecked) {
		t.Fatal("armed hook should install every checked recursive proc")
	}
	if !sameProc(primitiveEntry(ec, "primrec").Proc, prim) {
		t.Fatal("primrec stays on the fast proc")
	}

	// A definition that replaced the primitive proc is not swapped.
	custom := func(*EC) {}
	primitiveEntry(ec, "linrec").Proc = custom
	updateExecPath(ec)
	if !sameProc(primitiveEntry(ec, "linrec").Proc, custom) {
		t.Fatal("hook toggle overwrote a replaced linrec proc")
	}

	primitiveEntry(ec, "linrec").Proc = linrecChecked
	ec.Debug = 0
	updateExecPath(ec)
	if !sameProc(primitiveEntry(ec, "linrec").Proc, linrec_) {
		t.Fatal("clearing debug should restore linrec_")
	}
	if ec.ExecTerm == nil {
		t.Fatal("ExecTerm cleared")
	}
}

func TestDebugDepthOption(t *testing.T) {
	ec := newEC()
	if ec.DebugRecLimit != 1000 {
		t.Fatalf("default debugdepth = %d, want 1000", ec.DebugRecLimit)
	}
	setoptApply(ec, "debugdepth", intNewNode(3, nil))
	if ec.DebugRecLimit != 3 {
		t.Fatalf("setopt debugdepth = %d, want 3", ec.DebugRecLimit)
	}
	getoptPush(ec, "debugdepth")
	if ec.Stk == nil || ec.Stk.Op != INTEGER_ || ec.Stk.Val.(int64) != 3 {
		t.Fatalf("getopt debugdepth pushed %#v", ec.Stk)
	}
}

func TestLinrecDepthBreakRaisesCeiling(t *testing.T) {
	ec := newEC()
	initSymbolTable(ec)
	var msgs []string
	var names []string
	var at []int64
	armDepthHook(ec, 3, func(ec *EC) {
		msgs = append(msgs, ec.DebugErrorMsg)
		names = append(names, factorDebugName(ec.DebugFactor))
		if ec.Stk != nil && ec.Stk.Next != nil && ec.Stk.Next.Op == INTEGER_ {
			at = append(at, ec.Stk.Next.Val.(int64))
		}
	})

	// 10 [0 =] [] [pred] [] linrec — ten R1s to reach 0.
	pushLinrec(ec, 10, false)
	linrecChecked(ec)
	if len(msgs) != 3 || msgs[0] != "linrec depth 3" || msgs[1] != "linrec depth 6" || msgs[2] != "linrec depth 9" {
		t.Fatalf("messages = %v, want breaks at 3, 6, 9", msgs)
	}
	for _, n := range names {
		if n != "linrec" {
			t.Fatalf("debug factor %q, want linrec", n)
		}
	}
	if len(at) != 3 || at[0] != 7 {
		t.Fatalf("stack at breaks = %v, want first value 7", at)
	}
	if top := topInt(t, ec); top != 0 {
		t.Fatalf("linrec result = %d, want 0", top)
	}
	if ec.DebugForceStop || ec.DebugErrorMsg != "" {
		t.Fatal("depth break left force-stop or error message set")
	}

	// A later activation counts from zero again.
	msgs = nil
	ec.Stk = nil
	pushLinrec(ec, 4, false)
	linrecChecked(ec)
	if len(msgs) != 1 || msgs[0] != "linrec depth 3" {
		t.Fatalf("second activation messages = %v, want one break at 3", msgs)
	}
}

func TestCheckedRecursionMatchesFast(t *testing.T) {
	cases := []struct {
		name string
		run  func(ec *EC, checked bool)
		want int64
	}{
		{"linrec", runFactLinrec, 120},
		{"tailrec", runCountdownTailrec, 0},
		{"while", runCountdownWhile, 0},
		{"binrec", runFibBinrec, 8},
		{"genrec", runFactGenrec, 120},
		{"condlinrec", runFactCondlinrec, 120},
		{"condnestrec", runFactCondnestrec, 120},
	}
	for _, c := range cases {
		fast := newEC()
		initSymbolTable(fast)
		c.run(fast, false)
		if got := topInt(t, fast); got != c.want {
			t.Fatalf("%s fast = %d, want %d", c.name, got, c.want)
		}
		slow := newEC()
		initSymbolTable(slow)
		slow.DebugRecLimit = 3
		var msgs []string
		armDepthHook(slow, 3, func(ec *EC) {
			msgs = append(msgs, ec.DebugErrorMsg)
		})
		c.run(slow, true)
		if got := topInt(t, slow); got != c.want {
			t.Fatalf("%s checked = %d, want %d (breaks %v)", c.name, got, c.want, msgs)
		}
		if len(msgs) == 0 || msgs[0] != c.name+" depth 3" {
			t.Fatalf("%s breaks = %v, want first %q", c.name, msgs, c.name+" depth 3")
		}
	}
}

func armDepthHook(ec *EC, limit int, onBreak func(*EC)) {
	ec.Debug = 1
	ec.DebugRecLimit = limit
	ec.DebugHook = anonNewNode(func(ec *EC) {
		if ec.DebugForceStop && onBreak != nil {
			onBreak(ec)
		}
	}, nil)
	updateExecPath(ec)
}

func atom(ec *EC, name string) *Node {
	e := primitiveEntry(ec, name)
	if e == nil {
		e = ec.Globals[name]
	}
	if e == nil {
		panic("missing " + name)
	}
	return usrNewNode(e, nil)
}

func chain(ns ...*Node) *Node {
	for i := len(ns) - 1; i > 0; i-- {
		ns[i-1].Next = ns[i]
	}
	if len(ns) == 0 {
		return nil
	}
	return ns[0]
}

func pushQuote(ec *EC, body *Node) {
	ec.Stk = listNewNode(body, ec.Stk)
}

func topInt(t *testing.T, ec *EC) int64 {
	t.Helper()
	if ec.Stk == nil || ec.Stk.Op != INTEGER_ {
		t.Fatalf("stack top = %#v, want integer", ec.Stk)
	}
	return ec.Stk.Val.(int64)
}

func pushLinrec(ec *EC, n int64, fact bool) {
	ec.Stk = intNewNode(n, ec.Stk)
	pushQuote(ec, chain(intNewNode(0, nil), atom(ec, "=")))
	if fact {
		pushQuote(ec, chain(atom(ec, "pop"), intNewNode(1, nil)))
		pushQuote(ec, chain(atom(ec, "dup"), atom(ec, "pred")))
		pushQuote(ec, atom(ec, "*"))
		return
	}
	pushQuote(ec, nil)
	pushQuote(ec, atom(ec, "pred"))
	pushQuote(ec, nil)
}

func runFactLinrec(ec *EC, checked bool) {
	pushLinrec(ec, 5, true)
	if checked {
		linrecChecked(ec)
	} else {
		linrec_(ec)
	}
}

func runCountdownTailrec(ec *EC, checked bool) {
	// 5 [0 =] [] [pred] tailrec
	ec.Stk = intNewNode(5, nil)
	pushQuote(ec, chain(intNewNode(0, nil), atom(ec, "=")))
	pushQuote(ec, nil)
	pushQuote(ec, atom(ec, "pred"))
	if checked {
		tailrecChecked(ec)
	} else {
		tailrec_(ec)
	}
}

func runCountdownWhile(ec *EC, checked bool) {
	// 5 [0 >] [pred] while
	ec.Stk = intNewNode(5, nil)
	pushQuote(ec, chain(intNewNode(0, nil), atom(ec, ">")))
	pushQuote(ec, atom(ec, "pred"))
	if checked {
		whileChecked(ec)
	} else {
		while_(ec)
	}
}

func runFibBinrec(ec *EC, checked bool) {
	// 6 [small] [] [pred dup pred] [+] binrec
	ec.Stk = intNewNode(6, nil)
	pushQuote(ec, atom(ec, "small"))
	pushQuote(ec, nil)
	pushQuote(ec, chain(atom(ec, "pred"), atom(ec, "dup"), atom(ec, "pred")))
	pushQuote(ec, atom(ec, "+"))
	if checked {
		binrecChecked(ec)
	} else {
		binrec_(ec)
	}
}

func runFactGenrec(ec *EC, checked bool) {
	// 5 [0 =] [pop 1] [dup pred] [i *] genrec
	ec.Stk = intNewNode(5, nil)
	pushQuote(ec, chain(intNewNode(0, nil), atom(ec, "=")))
	pushQuote(ec, chain(atom(ec, "pop"), intNewNode(1, nil)))
	pushQuote(ec, chain(atom(ec, "dup"), atom(ec, "pred")))
	pushQuote(ec, chain(atom(ec, "i"), atom(ec, "*")))
	if checked {
		genrecChecked(ec)
	} else {
		genrec_(ec)
	}
}

func factCondCases(ec *EC, predName string) *Node {
	// [ [[0 =] [pop 1]] [[dup pred] [*]] ]  or null in place of 0 =
	var test *Node
	if predName == "=" {
		test = listNewNode(chain(intNewNode(0, nil), atom(ec, "=")), nil)
	} else {
		test = listNewNode(atom(ec, predName), nil)
	}
	term := listNewNode(chain(atom(ec, "pop"), intNewNode(1, nil)), nil)
	c1 := listNewNode(chain(test, term), nil)
	r1 := listNewNode(chain(atom(ec, "dup"), atom(ec, "pred")), nil)
	r2 := listNewNode(atom(ec, "*"), nil)
	c2 := listNewNode(chain(r1, r2), nil)
	c1.Next = c2
	return c1
}

func runFactCondlinrec(ec *EC, checked bool) {
	ec.Stk = intNewNode(5, nil)
	ec.Stk = listNewNode(factCondCases(ec, "="), ec.Stk)
	if checked {
		condlinrecChecked(ec)
	} else {
		condlinrec_(ec)
	}
}

func runFactCondnestrec(ec *EC, checked bool) {
	ec.Stk = intNewNode(5, nil)
	ec.Stk = listNewNode(factCondCases(ec, "null"), ec.Stk)
	if checked {
		condnestrecChecked(ec)
	} else {
		condnestrec_(ec)
	}
}
