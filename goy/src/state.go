// Package main is a Go port of the joy2 C implementation of the Joy language.
// See joy2/src/* for original.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// Operator codes, matching original order somewhat for optable.
const (
	ILLEGAL_ = iota
	COPIED_
	USR_
	ANON_FUNCT_
	BOOLEAN_
	CHAR_
	INTEGER_
	SET_
	STRING_
	LIST_
	FLOAT_
	FILE_

	// symbols for parser, not stored in nodes usually
	LBRACK = 900 + iota - 12 // adjust
	// ... many more not needed as runtime ops
)

// Use int for Operator to match original.
type Operator int

// Node is the basic cons-cell for all Joy values and programs.
type Node struct {
	Op   Operator
	Val  interface{} // int64 for int/bool/char/set, float64, string, *Node for list, *Entry for usr, func for anon
	Next *Node
}

// Entry in symbol table.
type Entry struct {
	Name         string
	IsModule     bool
	Body         *Node   // for user def
	ModuleFields *Entry  // for modules
	Proc         func(*EC) // for primitives
	Next         *Entry
}

// EC is the ExecutionContext, holds all global state like original.
type EC struct {
	SrcFile io.Reader // for main, but we use bufio etc.

	Argc int
	Argv []string

	EchoFlag   int
	AutoPut    int
	UndefError int
	TraceGC    int // unused in Go
	Verbose    int

	// scanner state
	Ch             rune
	Sym            int // token type: ATOM etc, or BOOLEAN_ etc for literals
	Num     int64
	Dbl     float64
	ID      string
	Scanner Scanner

	// symtab - globals use Go map for lookup (simpler + idiomatic);
	// SymTab slice preserves definition order for symtabindex/undefs/firstlibra.
	// Display chains kept for lexical scoping (HIDE/MODULE etc).
	Globals     map[string]*Entry
	SymTab      []*Entry
	SymTabIndex int
	FirstLibra  int

	DisplayEnter  int
	DisplayLookup int
	Display       [DISPLAYMAX]*Entry
	Location      *Entry

	// stacks
	Prog  *Node
	Stk   *Node
	Conts *Node
	Dump  *Node
	Dump1 *Node
	Dump2 *Node
	Dump3 *Node
	Dump4 *Node
	Dump5 *Node

	// for error longjmp equiv, use panic/recover

	FileBufs map[*os.File]*bufio.Reader // per-file buffered readers

	// terminal raw mode state
	TermState     *term.State
	TermOrigState *term.State
	CatchCtrlC    int64
	CatchCtrlZ    int64
}

type Scanner struct {
	InFile       []*bufio.Reader // or keep files
	ILevel       int
	LineNumber   int
	LinBuf       string
	LineLength   int
	CurrentCol   int
	ErrorCount   int
	LineReader   *bufio.Reader // current
	SrcFile      io.Reader     // top
	InBuf        []string      // saved LinBuf per include level
	InCol        []int         // saved CurrentCol per level
	InLen        []int         // saved LineLength per level
	InLine       []int         // saved LineNumber per level
	Eof          bool          // true when stdin/file EOF reached
}

// Constants from globals.h
const (
	SHELLESCAPE = '$'
	INPSTACKMAX = 10
	INPLINEMAX  = 255
	ALEN       = 20
	DISPLAYMAX = 10
	MEMORYMAX   = 20000 // unused
	SETSIZE     = 32
	MAXINT      = 2147483647

	// token syms
	ILLEGAL  = 0
	COPIED   = 1
	USR      = 2
	ANON_FUNCT = 3
	// BOOLEAN_ =4 etc already
	// ...
	LBRACK_  = 900
	LBRACE_  = 901
	LPAREN_  = 902
	ATOM     = 999
	RBRACK   = 1001
	RPAREN   = 1003
	RBRACE   = 1005
	PERIOD   = 1006
	SEMICOL  = 1007
	LIBRA    = 1100
	EQDEF    = 1101
	HIDE     = 1102
	IN       = 1103
	END      = 1104
	MODULE   = 1105
	JPRIVATE = 1106
	JPUBLIC  = 1107
)

// optable entry
type optEntry struct {
	name   string
	proc   func(*EC)
	messg1 string
	messg2 string
}

var optable []optEntry

var (
	ec *EC // the one global context, for simplicity like C
)

func newEC() *EC {
	e := &EC{
		EchoFlag: 0,
		AutoPut:  1,
		TraceGC:  1,
		Globals:  make(map[string]*Entry),
		SymTab:   []*Entry{{Name: "__sentinel0"}},
		FileBufs: make(map[*os.File]*bufio.Reader),
	}
	e.Scanner.InFile = make([]*bufio.Reader, INPSTACKMAX)
	e.Scanner.InBuf = make([]string, INPSTACKMAX)
	e.Scanner.InCol = make([]int, INPSTACKMAX)
	e.Scanner.InLen = make([]int, INPSTACKMAX)
	e.Scanner.InLine = make([]int, INPSTACKMAX)
	return e
}

// newnode allocates a node. In Go we just &Node{}
func newNode(o Operator, v interface{}, r *Node) *Node {
	return &Node{Op: o, Val: v, Next: r}
}

// The many NEWNODE helpers
func usrNewNode(u *Entry, r *Node) *Node     { return newNode(USR_, u, r) }
func anonNewNode(u func(*EC), r *Node) *Node { return newNode(ANON_FUNCT_, u, r) }
func boolNewNode(u int64, r *Node) *Node     { return newNode(BOOLEAN_, u, r) }
func charNewNode(u int64, r *Node) *Node     { return newNode(CHAR_, u, r) }
func intNewNode(u int64, r *Node) *Node      { return newNode(INTEGER_, u, r) }
func setNewNode(u int64, r *Node) *Node      { return newNode(SET_, u, r) }
func strNewNode(u string, r *Node) *Node     { return newNode(STRING_, u, r) }
func listNewNode(u *Node, r *Node) *Node     { return newNode(LIST_, u, r) }
func floatNewNode(u float64, r *Node) *Node  { return newNode(FLOAT_, u, r) }
func fileNewNode(f *os.File, r *Node) *Node {
	if f != nil {
		if _, ok := ec.FileBufs[f]; !ok {
			ec.FileBufs[f] = bufio.NewReader(f)
		}
	}
	return newNode(FILE_, f, r)
}

// Macros translated to funcs
func oneParam(name string) {
	if ec.Stk == nil {
		execError("one parameter", name)
	}
}
func twoParams(name string) {
	if ec.Stk == nil || ec.Stk.Next == nil {
		execError("two parameters", name)
	}
}
func threeParams(name string) {
	if ec.Stk == nil || ec.Stk.Next == nil || ec.Stk.Next.Next == nil {
		execError("three parameters", name)
	}
}
func fourParams(name string) {
	if ec.Stk == nil || ec.Stk.Next == nil || ec.Stk.Next.Next == nil || ec.Stk.Next.Next.Next == nil {
		execError("four parameters", name)
	}
}

func fiveParams(name string) {
	if ec.Stk == nil || ec.Stk.Next == nil || ec.Stk.Next.Next == nil || ec.Stk.Next.Next.Next == nil || ec.Stk.Next.Next.Next.Next == nil {
		execError("five parameters", name)
	}
}

func oneQuote(name string) {
	if ec.Stk.Op != LIST_ {
		execError("quotation as top parameter", name)
	}
}
func twoQuotes(name string) {
	oneQuote(name)
	if ec.Stk.Next.Op != LIST_ {
		execError("quotation as second parameter", name)
	}
}

func same2Types(name string) {
	if ec.Stk.Op != ec.Stk.Next.Op {
		execError("two parameters of the same type", name)
	}
}

func checkInteger(name string) {
	if ec.Stk.Op != INTEGER_ {
		execError("integer", name)
	}
}
func checkString(name string) { // string is keyword
	if ec.Stk.Op != STRING_ {
		execError("string", name)
	}
}
func checkList(name string) {
	if ec.Stk.Op != LIST_ {
		execError("list", name)
	}
}
func floatable() bool {
	return ec.Stk.Op == INTEGER_ || ec.Stk.Op == FLOAT_
}
func floatable2() bool {
	a, b := ec.Stk, ec.Stk.Next
	return (a.Op == FLOAT_ && b.Op == FLOAT_) || (a.Op == FLOAT_ && b.Op == INTEGER_) || (a.Op == INTEGER_ && b.Op == FLOAT_)
}

func FLOAT2(name string) {
	if !(floatable2() || (ec.Stk.Op == INTEGER_ && ec.Stk.Next.Op == INTEGER_)) {
		execError("two floats or integers", name)
	}
}

// execError aborts like original
func execError(msg, op string) {
	fmt.Printf("run time error: %s needed for %s\n", msg, op)
	abortExecution()
}

// panic based abort
func abortExecution() {
	ec.Conts = nil
	ec.Dump = nil
	ec.Dump1 = nil
	ec.Dump2 = nil
	ec.Dump3 = nil
	ec.Dump4 = nil
	ec.Dump5 = nil
	panic("abort")
}

func fail() {
	panic("fail")
}

func error_(msg string) {
	fmt.Printf("error: %s\n", msg)
	// in real, use scanner to show position
	abortExecution()
}

func endOfBuffer() bool {
	return ec.Scanner.CurrentCol >= ec.Scanner.LineLength
}

func putLine() {
	fmt.Printf("%s", ec.Scanner.LinBuf)
}

func reverseList(n *Node) *Node {
	var prev *Node
	for n != nil {
		next := n.Next
		n.Next = prev
		prev = n
		n = next
	}
	return prev
}

func parseMode(mode string) int {
	switch mode {
	case "r":
		return os.O_RDONLY
	case "w":
		return os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	case "a":
		return os.O_WRONLY | os.O_CREATE | os.O_APPEND
	case "r+":
		return os.O_RDWR
	case "w+":
		return os.O_RDWR | os.O_CREATE | os.O_TRUNC
	case "a+":
		return os.O_RDWR | os.O_CREATE | os.O_APPEND
	default:
		return os.O_RDONLY
	}
}

func includeSearchPaths(filnam string) []string {
	paths := []string{filnam, "lib/" + filnam, "test/" + filnam}
	if joylib := os.Getenv("JOYLIB"); joylib != "" {
		for _, dir := range strings.Split(joylib, ":") {
			if dir != "" {
				paths = append(paths, dir+"/"+filnam)
			}
		}
	}
	return paths
}

func findIncludeFile(filnam string) (string, error) {
	for _, p := range includeSearchPaths(filnam) {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", os.ErrNotExist
}

func openIncludeFile(filnam string) (*os.File, error) {
	p, err := findIncludeFile(filnam)
	if err != nil {
		return nil, err
	}
	return os.Open(p)
}

func exeterm(n *Node) {
	for n != nil {
		switch n.Op {
		case INTEGER_, BOOLEAN_, CHAR_, STRING_, FLOAT_, SET_:
			ec.Stk = newNode(n.Op, n.Val, ec.Stk)
		case LIST_:
			ec.Stk = listNewNode(n.Val.(*Node), ec.Stk)
		case USR_:
			ent := n.Val.(*Entry)
			if ent.Proc != nil {
				ent.Proc(ec)
			} else if ent.Body != nil {
				exeterm(ent.Body)
			} else if ec.UndefError != 0 {
				if ent.Name == "Min2Tre" {
					fmt.Printf("DEBUG Min2Tre: nil Body, ec.DisplayEnter=%d DisplayLookup=%d\n", ec.DisplayEnter, ec.DisplayLookup)
					// Check display
					for i := ec.DisplayLookup; i > 0; i-- {
						for e := ec.Display[i]; e != nil; e = e.Next {
							if e.Name == "Min2Tre" {
								fmt.Printf("DEBUG Min2Tre: found in Display[%d], Body=%v\n", i, e.Body != nil)
							}
						}
					}
					// Check globals
					if e, ok := ec.Globals["Min2Tre"]; ok {
						fmt.Printf("DEBUG Min2Tre: found in Globals, Body=%v\n", e.Body != nil)
					} else {
						fmt.Printf("DEBUG Min2Tre: NOT in Globals\n")
					}
				}
				execError("defined symbol", ent.Name)
			} else {
				ec.Stk = usrNewNode(ent, ec.Stk)
			}
		case ANON_FUNCT_:
			f := n.Val.(func(*EC))
			f(ec)
		default:
			execError("valid node", "exeterm")
		}
		n = n.Next
	}
}

func numToFloat(n *Node) float64 {
	if n.Op == FLOAT_ {
		return n.Val.(float64)
	}
	return float64(n.Val.(int64))
}

func INTEGERS2(name string) {
	if ec.Stk.Op != INTEGER_ || ec.Stk.Next.Op != INTEGER_ {
		execError("two integers", name)
	}
}

func getNumeric(n *Node) int64 {
	if n.Op == INTEGER_ || n.Op == BOOLEAN_ || n.Op == CHAR_ {
		return n.Val.(int64)
	}
	if n.Op == FLOAT_ {
		f := n.Val.(float64)
		return int64(f)
	}
	return 0
}

func NUMERICTYPE(name string) {
	o := ec.Stk.Op
	if o != INTEGER_ && o != CHAR_ && o != BOOLEAN_ && o != FLOAT_ {
		execError("numeric", name)
	}
}

func toFloat(n *Node) float64 {
	if n.Op == FLOAT_ { return n.Val.(float64) }
	return float64(n.Val.(int64))
}

func INTEGER2(name string) {
	if ec.Stk.Op != INTEGER_ {
		execError("integer as second", name)
	}
}

func FLOAT(name string) {
	if !floatable() {
		execError("float or integer", name)
	}
}

func listOrString(name string, n *Node) {
	if n.Op != LIST_ && n.Op != STRING_ {
		execError("list or string", name)
	}
}

func THREEQUOTES(name string) {
	twoQuotes(name)
	if ec.Stk.Next.Next.Op != LIST_ {
		execError("quotation as third parameter", name)
	}
}

func FOURQUOTES(name string) {
	THREEQUOTES(name)
	if ec.Stk.Next.Next.Next.Op != LIST_ {
		execError("quotation as fourth parameter", name)
	}
}

func SAVESTACK() {
	ec.Dump = listNewNode(ec.Stk, ec.Dump)
}

func RESTORESTACK() {
	ec.Stk = ec.Dump.Val.(*Node)
	ec.Dump = ec.Dump.Next
}

func SAVED1() *Node {
	return ec.Dump.Val.(*Node)
}

func SAVED2() *Node { return SAVED1().Next }

func SAVED3() *Node { return SAVED2().Next }

func SAVED4() *Node { return SAVED3().Next }

func setSAVED3(stk *Node) {
	head := ec.Dump.Val.(*Node)
	if head.Next != nil {
		head.Next.Next = stk
	}
}

func POPDUMP() { ec.Dump = ec.Dump.Next }

func GNULLARY(op Operator, v interface{}) {
	ec.Stk = newNode(op, v, ec.Stk)
}

func POP(n **Node) { if *n != nil { *n = (*n).Next } }

func equalNodes(a, b *Node) bool {
	if a == nil || b == nil { return a==b }
	if a.Op != b.Op { return false }
	switch a.Op {
	case INTEGER_, BOOLEAN_, CHAR_, SET_:
		return a.Val.(int64) == b.Val.(int64)
	case FLOAT_:
		return a.Val.(float64) == b.Val.(float64)
	case STRING_:
		return a.Val.(string) == b.Val.(string)
	case LIST_:
		return equalNodes(a.Val.(*Node), b.Val.(*Node)) && equalNodes(a.Next, b.Next)
	case USR_:
		return a.Val.(*Entry) == b.Val.(*Entry)
	case ANON_FUNCT_:
		fa, fb := a.Val.(func(*EC)), b.Val.(func(*EC))
		// compare by formatting the pointer since Go disallows func ==
		return fmt.Sprintf("%p", fa) == fmt.Sprintf("%p", fb)
	}
	return false
}

func numericPair(a, b *Node) bool {
	return (a.Op == FLOAT_ || a.Op == INTEGER_) && (b.Op == FLOAT_ || b.Op == INTEGER_)
}

func b2i(b bool) int64 { if b {return 1}; return 0 }

func writefactor(n *Node, w io.Writer) {
	switch n.Op {
	case BOOLEAN_:
		if n.Val.(int64) != 0 { fmt.Fprint(w, "true") } else { fmt.Fprint(w, "false") }
	case INTEGER_:
		fmt.Fprintf(w, "%d", n.Val.(int64))
	case CHAR_:
		c := rune(n.Val.(int64))
		if c < 32 || c > 126 {
			fmt.Fprintf(w, "'\\x%02x", c)
		} else {
			fmt.Fprintf(w, "'%c", c)
		}
	case STRING_:
		fmt.Fprintf(w, "%q", n.Val.(string))
	case FLOAT_:
		fmt.Fprintf(w, "%g", n.Val.(float64))
	case SET_:
		fmt.Fprint(w, "{")
		s := n.Val.(int64)
		first := true
		for i := 0; i < SETSIZE; i++ {
			if s&(1<<i) != 0 {
				if !first { fmt.Fprint(w, " ") }
				fmt.Fprintf(w, "%d", i)
				first = false
			}
		}
		fmt.Fprint(w, "}")
	case LIST_:
		fmt.Fprint(w, "[")
		writeterm(n.Val.(*Node), w)
		fmt.Fprint(w, "]")
	case FILE_:
		f := n.Val.(*os.File)
		if f == nil {
			fmt.Fprint(w, "file:NULL")
		} else {
			fmt.Fprintf(w, "file:%p", f)
		}
	case USR_:
		e := n.Val.(*Entry)
		fmt.Fprint(w, e.Name)
	default:
		fmt.Fprintf(w, "<%v>", n.Op)
	}
}

func writeterm(n *Node, w io.Writer) {
	for ; n != nil; n = n.Next {
		writefactor(n, w)
		if n.Next != nil {
			fmt.Fprint(w, " ")
		}
	}
}

func quit() {
	os.Exit(0)
}

func opername(o int) string {
	for _, e := range optable {
		if e.proc != nil && /* rough */ strings.HasPrefix(e.name, " ") == false {
			// not good match
		}
	}
	// better: keep a map from proc to name? or since index based?
	// original uses index in optable as the op value? Wait no, for primitives the Op is the index?
	// Important: in original, for builtin the node op = the index in optable !
	// See: the BOOLEAN_ =4 , but the false is at position say 13 in table.
	// The type tags are small, the actual "false" 's proc is stored, but when pushing false_ it is BOOLEAN_ type with val 0.
	// But for operators like dup the node for code has op = index of "dup" in optable array.
	// Look back.
	// In getsym for ATOM, it looks up, if < firstlibra then it's builtin, GUNARY( LOC2INT(location) , bucket)
	// So the Operator for builtin is the index in symtab which is the index in optable.
	// That's why "THESE MUST BE DEFINED IN THE ORDER OF THEIR VALUES"
	// So Operator for 'dup' is its position in optable, say 30 or whatever.
	// The low numbers 0-11 are special for data types.
	// In our Go, we used const iota for data, but for builtins we will assign Operator = the index in optable.
	// So we need to adjust: when creating anon or usr we use the table index as Op for builtins?
	// To simplify, for execution we use the Val for proc always for builtins.
	// Since we have the proc in Val for ANON_FUNCT, and for USR we lookup.
	// For code lists, when reading ATOM that is builtin, we can store ANON_FUNCT with the proc in Val.
	// That works, and avoids needing exact indices.
	// Good, our earlier readFactor does: if location has Proc, use anonNewNode( proc )
	// Yes, in my earlier sketch: ec.Stk = anonNewNode(ec.Location.Proc , ...)
	// Perfect, no need for op numbers for exec.
	return "?"
}

func resultBool(n *Node) bool {
	if n == nil { return false }
	if n.Op == BOOLEAN_ { return n.Val.(int64) != 0 }
	return true
}
