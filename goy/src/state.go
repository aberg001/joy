// Package main is a Go port of the joy1 C implementation of the Joy language.
// See joy1/src/* for the reference.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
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

// SrcPos is a source location for a parsed token or definition site.
// File strings are interned via EC.internFile.
type SrcPos struct {
	File string
	Line int32
	Col  int32
}

func (p *SrcPos) String() string {
	if p == nil {
		return ""
	}
	if p.File == "" {
		return fmt.Sprintf("line %d:%d", p.Line, p.Col)
	}
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
}

// Node is the basic cons-cell for all Joy values and programs.
type Node struct {
	Op   Operator
	Val  interface{} // int64 for int/bool/char/set, float64, string, *Node for list, *Entry for usr, func for anon
	Next *Node
	Loc  *SrcPos // nil for runtime-created values; set by parser for program text
}

// Entry in symbol table.
type Entry struct {
	Name         string
	IsModule     bool
	Body         *Node     // for user def
	ModuleFields *Entry    // for modules
	Proc         func(*EC) // for primitives
	Alias        *Entry    // joy1 re-export of a module primitive
	Next         *Entry
	DefLoc       *SrcPos // where the name was defined (DEFINE / DECLARE later)
}

// UserType is a stub for DECLARETYPE (Phase 5); registry lives on EC.Types.
type UserType struct {
	Name   string
	Fields []string
	DefLoc *SrcPos
	Entry  *Entry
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

	// PendingCLIOptions holds -O name=value specs until startup includes finish
	// (applied when the include stack returns to the main program, ILevel 0).
	PendingCLIOptions []string

	// scanner state
	Ch      rune
	Sym     int // token type: ATOM etc, or BOOLEAN_ etc for literals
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
	// DefModuleField is the module field read as the latest definition factor.
	// A DEFINE whose body is that one primitive becomes an alias of the field.
	DefModuleField *Entry

	// stacks — Prog/Stk/Conts are real VM state.
	// Scratch that joy1 kept on dump* for GC is now Go locals in combinators.
	Prog  *Node
	Stk   *Node
	Conts *Node

	// CallSite is the Joy program factor location of the current user/primitive
	// call (set while executing a USR_ factor). Used by execError.
	CallSite *SrcPos
	// CurrentDef is the Entry of the user word currently executing (for DefLoc).
	CurrentDef *Entry

	// Types is the user-type registry (DECLARETYPE); empty until Phase 5.
	Types map[string]*UserType

	// fileIntern deduplicates path strings for SrcPos.
	fileIntern map[string]string

	// Debug mode (Perl-style hook before each program factor).
	Debug       int   // 0 = off, non-zero = on
	DebugDepth  int   // reentrancy guard
	DebugHook   *Node // quotation body to run (nil = none)
	DebugFactor *Node // factor about to run (for debugframe)
	// DebugState is a Joy list (LIST_ node) pushed for the hook and updated
	// from the stack top after the hook. Default empty. No public accessor yet.
	DebugState *Node
	// DebugForceStop: when true, the Joy hook should always prompt (runtime error break).
	DebugForceStop bool
	// DebugErrorMsg: last runtime error text for the hook to display (may be empty).
	DebugErrorMsg string
	// DebugRecLimit is the per-activation ceiling for checked recursive
	// operators while a debug hook is armed. setopt/getopt name "debugdepth".
	DebugRecLimit int
	// ExecTerm is the program interpreter: exetermFast (default) or
	// exetermDebug when a hook is armed. Always non-nil after newEC.
	ExecTerm func(*EC, *Node)

	// for error longjmp equiv, use panic/recover

	// FileBufs: optional buffered readers for raw *os.File (legacy helper)
	FileBufs map[*os.File]*bufio.Reader

	// terminal raw mode state (goy extension: term-raw / term.joy)
	TermState     *term.State
	TermOrigState *term.State
	CatchCtrlC    int64
	CatchCtrlZ    int64
}

type Scanner struct {
	InFile     []*bufio.Reader // or keep files
	ILevel     int
	LineNumber int
	LinBuf     string
	LineLength int
	CurrentCol int
	ErrorCount int
	LineReader *bufio.Reader // current
	SrcFile    io.Reader     // top
	FileName   string        // current source path (for includes)
	InBuf      []string      // saved LinBuf per include level
	InCol      []int         // saved CurrentCol per level
	InLen      []int         // saved LineLength per level
	InLine     []int         // saved LineNumber per level
	InName     []string      // saved FileName per include level
	// TokenLine/TokenCol: 1-based start of the most recent token (after getsym).
	TokenLine int
	TokenCol  int
	// NoRead: end of LinBuf yields Ch=0 without reading the next line or
	// quitting (used by evals string parsing).
	NoRead bool
}

// Constants from globals.h
const (
	SHELLESCAPE = '$'
	INPSTACKMAX = 10
	INPLINEMAX  = 255
	ALEN        = 20
	DISPLAYMAX  = 10
	MEMORYMAX   = 20000 // unused
	SETSIZE     = 32
	MAXINT      = 2147483647

	// token syms
	ILLEGAL    = 0
	COPIED     = 1
	USR        = 2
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

// Package-level EC removed: pass *EC explicitly for future multi-goroutine use.

func newEC() *EC {
	e := &EC{
		EchoFlag:      0,
		AutoPut:       1,
		TraceGC:       1,
		Globals:       make(map[string]*Entry),
		SymTab:        []*Entry{{Name: "__sentinel0"}},
		Types:         make(map[string]*UserType),
		fileIntern:    make(map[string]string),
		FileBufs:      make(map[*os.File]*bufio.Reader),
		ExecTerm:      exetermFast,
		DebugRecLimit: 1000,
	}
	e.Scanner.InFile = make([]*bufio.Reader, INPSTACKMAX)
	e.Scanner.InBuf = make([]string, INPSTACKMAX)
	e.Scanner.InCol = make([]int, INPSTACKMAX)
	e.Scanner.InLen = make([]int, INPSTACKMAX)
	e.Scanner.InLine = make([]int, INPSTACKMAX)
	e.Scanner.InName = make([]string, INPSTACKMAX)
	return e
}

func (ec *EC) internFile(name string) string {
	if name == "" {
		return ""
	}
	if s, ok := ec.fileIntern[name]; ok {
		return s
	}
	ec.fileIntern[name] = name
	return name
}

// currentPos returns a SrcPos for the most recently scanned token.
func (ec *EC) currentPos() *SrcPos {
	line := ec.Scanner.TokenLine
	col := ec.Scanner.TokenCol
	if line == 0 && col == 0 {
		line = ec.Scanner.LineNumber
		col = ec.Scanner.CurrentCol
		if col < 1 {
			col = 1
		}
	}
	return &SrcPos{
		File: ec.internFile(ec.Scanner.FileName),
		Line: int32(line),
		Col:  int32(col),
	}
}

func attachLoc(ec *EC, n *Node) *Node {
	if n != nil {
		n.Loc = ec.currentPos()
	}
	return n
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

// JoyFile wraps *os.File with C-like sticky eof/error flags for feof/ferror.
type JoyFile struct {
	F    *os.File
	Name string // "stdin", "stdout", "stderr", path, or ""
	EOF  bool
	Err  bool
}

func fileNewNode(u *JoyFile, r *Node) *Node { return newNode(FILE_, u, r) }

func asJoyFile(n *Node) *JoyFile {
	if n == nil || n.Op != FILE_ {
		return nil
	}
	if jf, ok := n.Val.(*JoyFile); ok {
		return jf
	}
	return nil
}

// Macros translated to funcs
func oneParam(ec *EC, name string) {
	if ec.Stk == nil {
		execError(ec, "one parameter", name)
	}
}
func twoParams(ec *EC, name string) {
	if ec.Stk == nil || ec.Stk.Next == nil {
		execError(ec, "two parameters", name)
	}
}
func threeParams(ec *EC, name string) {
	if ec.Stk == nil || ec.Stk.Next == nil || ec.Stk.Next.Next == nil {
		execError(ec, "three parameters", name)
	}
}
func fourParams(ec *EC, name string) {
	if ec.Stk == nil || ec.Stk.Next == nil || ec.Stk.Next.Next == nil || ec.Stk.Next.Next.Next == nil {
		execError(ec, "four parameters", name)
	}
}

func fiveParams(ec *EC, name string) {
	if ec.Stk == nil || ec.Stk.Next == nil || ec.Stk.Next.Next == nil || ec.Stk.Next.Next.Next == nil || ec.Stk.Next.Next.Next.Next == nil {
		execError(ec, "five parameters", name)
	}
}

func oneQuote(ec *EC, name string) {
	if ec.Stk.Op != LIST_ {
		execError(ec, "quotation as top parameter", name)
	}
}
func twoQuotes(ec *EC, name string) {
	oneQuote(ec, name)
	if ec.Stk.Next.Op != LIST_ {
		execError(ec, "quotation as second parameter", name)
	}
}

func same2Types(ec *EC, name string) {
	if ec.Stk.Op != ec.Stk.Next.Op {
		execError(ec, "two parameters of the same type", name)
	}
}

func checkInteger(ec *EC, name string) {
	if ec.Stk.Op != INTEGER_ {
		execError(ec, "integer", name)
	}
}
func checkString(ec *EC, name string) { // string is keyword
	if ec.Stk.Op != STRING_ {
		execError(ec, "string", name)
	}
}
func checkList(ec *EC, name string) {
	if ec.Stk.Op != LIST_ {
		execError(ec, "list", name)
	}
}
func floatable(ec *EC) bool {
	return ec.Stk.Op == INTEGER_ || ec.Stk.Op == FLOAT_
}
func floatable2(ec *EC) bool {
	a, b := ec.Stk, ec.Stk.Next
	return (a.Op == FLOAT_ && b.Op == FLOAT_) || (a.Op == FLOAT_ && b.Op == INTEGER_) || (a.Op == INTEGER_ && b.Op == FLOAT_)
}

func FLOAT2(ec *EC, name string) {
	if !(floatable2(ec) || (ec.Stk.Op == INTEGER_ && ec.Stk.Next.Op == INTEGER_)) {
		execError(ec, "two floats or integers", name)
	}
}

// debugBreak is panicked by execError when a live debug hook can handle it.
// exeterm recovers it, runs the hook on the failing factor, then retries.
type debugBreak struct {
	Msg string
	Op  string
}

// execError reports a runtime error. If debugging is enabled (hook armed,
// not already inside the hook), it panics debugBreak so exeterm can drop
// into the debugger and retry the factor after the user fixes the stack.
// Otherwise it aborts like joy1.
func execError(ec *EC, msg, op string) {
	loc := ""
	if ec != nil && ec.CallSite != nil {
		loc = " (at " + ec.CallSite.String() + ")"
	}
	fmt.Printf("run time error: %s needed for %s%s\n", msg, op, loc)
	if ec != nil && ec.CurrentDef != nil && ec.CurrentDef.DefLoc != nil {
		fmt.Printf("               defined at %s\n", ec.CurrentDef.DefLoc.String())
	}
	if ec != nil && ec.Debug != 0 && ec.DebugHook != nil && ec.DebugDepth == 0 {
		panic(debugBreak{Msg: msg, Op: op})
	}
	abortExecution(ec)
}

// formatPos is a helper for tests and debug frames.
func formatPos(p *SrcPos) string {
	if p == nil {
		return ""
	}
	return p.String()
}

// panic based abort
func abortExecution(ec *EC) {
	ec.Conts = nil
	panic("abort")
}

func fail() {
	panic("fail")
}

func reportScanError(ec *EC, msg string) {
	// joy1 scan.c error() body without abort
	putLine(ec)
	if ec.EchoFlag > 1 {
		fmt.Print("\t")
	}
	col := ec.Scanner.CurrentCol - 2
	if col < 0 {
		col = 0
	}
	line := ec.Scanner.LinBuf
	for i := 0; i < col && i < len(line); i++ {
		ch := line[i]
		if ch == '\n' {
			break
		}
		if ch <= ' ' {
			fmt.Printf("%c", ch)
		} else {
			fmt.Print(" ")
		}
	}
	fmt.Printf("^\n\t%s\n", msg)
	ec.Scanner.ErrorCount++
}

// softError reports a scan/parse error without aborting (joy1 error() alone).
func softError(ec *EC, msg string) {
	reportScanError(ec, msg)
}

func error_(ec *EC, msg string) {
	// joy1: error() then often abortexecution_(); module fields etc. abort.
	reportScanError(ec, msg)
	abortExecution(ec)
}

func endOfBuffer(ec *EC) bool {
	return ec.Scanner.CurrentCol >= ec.Scanner.LineLength
}

func putLine(ec *EC) {
	// joy1 putline: optional line number / tab, then linbuf + newline.
	// Scanner keeps a trailing space in LinBuf (joy1 does too) — print as-is.
	if ec.EchoFlag > 2 {
		fmt.Printf("%4d", ec.Scanner.LineNumber)
	}
	if ec.EchoFlag > 1 {
		fmt.Print("\t")
	}
	fmt.Printf("%s\n", ec.Scanner.LinBuf)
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

// includeSearchDirs is the library path. A non-empty JOYLIB replaces the
// default list entirely. An empty or unset JOYLIB uses ., lib,
// $HOME/.joy/lib, and /usr/lib/joy.
func includeSearchDirs() []string {
	if joylib := os.Getenv("JOYLIB"); joylib != "" {
		var dirs []string
		for _, dir := range strings.Split(joylib, ":") {
			if dir != "" {
				dirs = append(dirs, dir)
			}
		}
		return dirs
	}
	dirs := []string{".", "lib"}
	if home := os.Getenv("HOME"); home != "" {
		dirs = append(dirs, filepath.Join(home, ".joy", "lib"))
	}
	return append(dirs, "/usr/lib/joy")
}

func includeSearchPaths(filnam string) []string {
	if filepath.IsAbs(filnam) {
		return []string{filnam}
	}
	dirs := includeSearchDirs()
	paths := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		paths = append(paths, filepath.Join(dir, filnam))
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

// updateExecPath selects the fast or debug interpreter based on whether a
// debug hook is armed, and installs or restores the checked recursive
// operators to match. Call after changing Debug or DebugHook.
func updateExecPath(ec *EC) {
	armed := ec.Debug != 0 && ec.DebugHook != nil
	if armed {
		ec.ExecTerm = exetermDebug
	} else {
		ec.ExecTerm = exetermFast
	}
	installDebugRecProcs(ec, armed)
}

// exeterm dispatches through EC.ExecTerm (fast by default; debug when armed).
func exeterm(ec *EC, n *Node) {
	ec.ExecTerm(ec, n)
}

// exetermFast is the normal path: no per-factor hook, no recover.
func exetermFast(ec *EC, n *Node) {
	for n != nil {
		execFactor(ec, n)
		n = n.Next
	}
}

// exetermDebug runs the per-factor hook and recovers debugBreak so a failing
// factor can be retried after the user repairs the stack.
func exetermDebug(ec *EC, n *Node) {
	for n != nil {
		runDebugHook(ec, n)
		for {
			if br := tryExecFactor(ec, n); br != nil {
				if !debugErrorBreak(ec, n, br) {
					abortExecution(ec)
				}
				continue // retry n
			}
			break
		}
		n = n.Next
	}
}

// execFactor runs one program factor with no recover wrapper.
func execFactor(ec *EC, n *Node) {
	switch n.Op {
	case INTEGER_, BOOLEAN_, CHAR_, STRING_, FLOAT_, SET_:
		// Push a runtime value; do not copy Loc (site is the factor, not the value).
		ec.Stk = newNode(n.Op, n.Val, ec.Stk)
	case LIST_:
		ec.Stk = listNewNode(n.Val.(*Node), ec.Stk)
	case USR_:
		invokeUser(ec, n.Val.(*Entry), n)
	case ANON_FUNCT_:
		// Primitive embedded in a program list: still attribute errors to call site.
		prevSite := ec.CallSite
		if n.Loc != nil {
			ec.CallSite = n.Loc
		}
		f := n.Val.(func(*EC))
		f(ec)
		ec.CallSite = prevSite
	default:
		execError(ec, "valid node", "exeterm")
	}
}

// tryExecFactor runs one factor under recover for debugBreak only.
func tryExecFactor(ec *EC, n *Node) (br *debugBreak) {
	defer func() {
		if r := recover(); r != nil {
			if db, ok := r.(debugBreak); ok {
				br = &db
				return
			}
			panic(r)
		}
	}()
	execFactor(ec, n)
	return nil
}

// debugErrorBreak drops into the debug hook after a runtime error so the user
// can inspect/fix the stack. Returns true to retry the factor.
func debugErrorBreak(ec *EC, factor *Node, br *debugBreak) bool {
	if ec.Debug == 0 || ec.DebugHook == nil {
		return false
	}
	ec.DebugErrorMsg = br.Msg + " needed for " + br.Op
	ec.DebugForceStop = true
	fmt.Printf("  (debugger: fix stack with Joy, then s/c to retry %q)\n", br.Op)
	runDebugHook(ec, factor)
	ec.DebugForceStop = false
	ec.DebugErrorMsg = ""
	return true
}

// runDebugHook invokes the Joy debug quotation before a factor when debugging
// is enabled. Re-entrancy is suppressed so the hook does not debug itself.
//
// Protocol: push DebugState (empty list if unset) on top of the data stack,
// run the hook, then if the top is a list, pop it as the new DebugState.
// If the top is missing or not a list, leave the stack alone and keep the
// previous DebugState (sloppy hooks must not kill the session).
//
// The hook body runs via exetermFast so factors inside the hook never pay
// for recover or re-enter the hook (DebugDepth also guards re-entry).
func runDebugHook(ec *EC, factor *Node) {
	if ec.Debug == 0 || ec.DebugHook == nil || ec.DebugDepth > 0 || factor == nil {
		return
	}
	ec.DebugDepth++
	ec.DebugFactor = factor

	// Push debugger state on top: … data  state
	var body *Node
	if ec.DebugState != nil && ec.DebugState.Op == LIST_ {
		body, _ = ec.DebugState.Val.(*Node)
	}
	ec.Stk = listNewNode(body, ec.Stk)

	exetermFast(ec, ec.DebugHook)

	// Pull new state from top if present and well-typed.
	if ec.Stk != nil && ec.Stk.Op == LIST_ {
		newState := ec.Stk
		ec.Stk = ec.Stk.Next
		newState.Next = nil
		ec.DebugState = newState
	}

	ec.DebugFactor = nil
	ec.DebugDepth--
}

// factorDebugName returns a short name for a program factor (for debugframe).
func factorDebugName(n *Node) string {
	if n == nil {
		return "?"
	}
	switch n.Op {
	case USR_:
		if e, ok := n.Val.(*Entry); ok && e != nil {
			return e.Name
		}
		return "usr"
	case ANON_FUNCT_:
		if f, ok := n.Val.(func(*EC)); ok {
			return nameOfProc(f)
		}
		return "prim"
	case INTEGER_:
		return "integer"
	case BOOLEAN_:
		return "boolean"
	case CHAR_:
		return "char"
	case STRING_:
		return "string"
	case FLOAT_:
		return "float"
	case SET_:
		return "set"
	case LIST_:
		return "list"
	default:
		return opername(int(n.Op))
	}
}

// buildDebugFrame builds [ file line col name ] for the current DebugFactor.
func buildDebugFrame(ec *EC) *Node {
	file := ""
	var line, col int64
	name := "?"
	if ec.DebugFactor != nil {
		name = factorDebugName(ec.DebugFactor)
		if loc := ec.DebugFactor.Loc; loc != nil {
			file = loc.File
			line = int64(loc.Line)
			col = int64(loc.Col)
		}
	}
	// list spine: first element is file, then line, col, name
	var body *Node
	body = strNewNode(name, nil)
	body = intNewNode(col, body)
	body = intNewNode(line, body)
	body = strNewNode(file, body)
	return listNewNode(body, nil)
}

// invokeUser runs a user word or primitive Entry. callSite is the program factor (may be nil).
// Later phases add type guards here (debug hook runs per factor in exeterm).
func invokeUser(ec *EC, ent *Entry, callSite *Node) {
	if ent == nil {
		return
	}
	prevSite := ec.CallSite
	prevDef := ec.CurrentDef
	if callSite != nil && callSite.Loc != nil {
		ec.CallSite = callSite.Loc
	}
	ent = resolveEntry(ent)
	if ent.Proc == nil {
		ec.CurrentDef = ent
	}
	defer func() {
		ec.CallSite = prevSite
		ec.CurrentDef = prevDef
	}()

	if ent.Proc != nil {
		ent.Proc(ec)
	} else if ent.Body != nil {
		exeterm(ec, ent.Body)
	} else if ec.UndefError != 0 {
		execError(ec, "definition", ent.Name)
	}
}

func numToFloat(n *Node) float64 {
	if n.Op == FLOAT_ {
		return n.Val.(float64)
	}
	return float64(n.Val.(int64))
}

func INTEGERS2(ec *EC, name string) {
	if ec.Stk.Op != INTEGER_ || ec.Stk.Next.Op != INTEGER_ {
		execError(ec, "two integers", name)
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

func NUMERICTYPE(ec *EC, name string) {
	o := ec.Stk.Op
	if o != INTEGER_ && o != CHAR_ && o != BOOLEAN_ && o != FLOAT_ {
		execError(ec, "numeric", name)
	}
}

func toFloat(n *Node) float64 {
	if n.Op == FLOAT_ {
		return n.Val.(float64)
	}
	return float64(n.Val.(int64))
}

func INTEGER2(ec *EC, name string) {
	if ec.Stk.Op != INTEGER_ {
		execError(ec, "integer as second", name)
	}
}

func FLOAT(ec *EC, name string) {
	if !floatable(ec) {
		execError(ec, "float or integer", name)
	}
}

func listOrString(ec *EC, name string, n *Node) {
	if n.Op != LIST_ && n.Op != STRING_ {
		execError(ec, "list or string", name)
	}
}

func THREEQUOTES(ec *EC, name string) {
	twoQuotes(ec, name)
	if ec.Stk.Next.Next.Op != LIST_ {
		execError(ec, "quotation as third parameter", name)
	}
}

func FOURQUOTES(ec *EC, name string) {
	THREEQUOTES(ec, name)
	if ec.Stk.Next.Next.Next.Op != LIST_ {
		execError(ec, "quotation as fourth parameter", name)
	}
}

func GNULLARY(ec *EC, op Operator, v interface{}) {
	ec.Stk = newNode(op, v, ec.Stk)
}

func POP(n **Node) {
	if *n != nil {
		*n = (*n).Next
	}
}

func equalNodes(a, b *Node) bool {
	// Compare a single factor (does not walk a.Next / b.Next as siblings).
	if a == nil || b == nil {
		return a == b
	}
	if a.Op != b.Op {
		return false
	}
	switch a.Op {
	case INTEGER_, BOOLEAN_, CHAR_, SET_:
		return a.Val.(int64) == b.Val.(int64)
	case FLOAT_:
		return a.Val.(float64) == b.Val.(float64)
	case STRING_:
		return a.Val.(string) == b.Val.(string)
	case LIST_:
		return equalListBody(a.Val.(*Node), b.Val.(*Node))
	case USR_:
		return a.Val.(*Entry) == b.Val.(*Entry)
	case ANON_FUNCT_:
		fa, fb := a.Val.(func(*EC)), b.Val.(func(*EC))
		return fmt.Sprintf("%p", fa) == fmt.Sprintf("%p", fb)
	default:
		return false
	}
}

// equalListBody compares two list bodies (chains linked by Next).
func equalListBody(a, b *Node) bool {
	for a != nil && b != nil {
		if !equalNodes(a, b) {
			return false
		}
		a = a.Next
		b = b.Next
	}
	return a == nil && b == nil
}

func numericPair(a, b *Node) bool {
	return (a.Op == FLOAT_ || a.Op == INTEGER_) && (b.Op == FLOAT_ || b.Op == INTEGER_)
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func writefactor(n *Node, w io.Writer) {
	switch n.Op {
	case BOOLEAN_:
		if n.Val.(int64) != 0 {
			fmt.Fprint(w, "true")
		} else {
			fmt.Fprint(w, "false")
		}
	case INTEGER_:
		fmt.Fprintf(w, "%d", n.Val.(int64))
	case CHAR_:
		c := n.Val.(int64)
		if c < 32 || c > 126 {
			fmt.Fprintf(w, "'\\x%02x", c&0xff)
		} else {
			fmt.Fprintf(w, "'%c", rune(c))
		}
	case STRING_:
		// joy1: "\"%s\"" — raw contents (embedded newlines print as real newlines)
		fmt.Fprintf(w, "\"%s\"", n.Val.(string))
	case FLOAT_:
		// Match joy1's short %g-style printing (≈6 significant digits).
		fmt.Fprintf(w, "%.6g", n.Val.(float64))
	case LIST_:
		fmt.Fprint(w, "[")
		writeterm(n.Val.(*Node), w)
		fmt.Fprint(w, "]")
	case SET_:
		// joy1 prints {0 1 2 …} for members present in the bitset
		fmt.Fprint(w, "{")
		first := true
		bits := n.Val.(int64)
		for i := 0; i < SETSIZE; i++ {
			if bits&(1<<uint(i)) != 0 {
				if !first {
					fmt.Fprint(w, " ")
				}
				fmt.Fprintf(w, "%d", i)
				first = false
			}
		}
		fmt.Fprint(w, "}")
	case USR_:
		fmt.Fprint(w, n.Val.(*Entry).Name)
	case ANON_FUNCT_:
		fmt.Fprint(w, nameOfProc(n.Val.(func(*EC))))
	case FILE_:
		jf := asJoyFile(n)
		if jf == nil || jf.F == nil {
			fmt.Fprint(w, "file:NULL")
		} else if jf.Name != "" {
			fmt.Fprintf(w, "file:%s", jf.Name)
		} else {
			fmt.Fprintf(w, "file:%s", jf.F.Name())
		}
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

// scriptFile is true when goy was started on a file rather than stdin.
// scriptFailed is set when that run aborts or hits a runtime error.
// The stdin REPL leaves scriptFailed false, so quit still exits 0.
var (
	scriptFile   bool
	scriptFailed bool
)

func noteScriptAbort() {
	if scriptFile {
		scriptFailed = true
	}
}

func quit() {
	if scriptFailed {
		os.Exit(1)
	}
	os.Exit(0)
}

// opername returns the optable name for a type/operator index.
// Type tags BOOLEAN_..FILE_ line up with the first optable entries
// (" truth value type", " character type", ...).
func opername(o int) string {
	if o >= 0 && o < len(optable) && optable[o].name != "" {
		return optable[o].name
	}
	return "?"
}

// procNames maps fmt.Sprintf("%p", proc) -> primitive name (filled after optable init).
// First registration wins so aliases like mul for * do not overwrite the primary name.
var procNames map[string]string

func initProcNames() {
	procNames = make(map[string]string, len(optable))
	for _, e := range optable {
		if e.proc == nil {
			continue
		}
		k := fmt.Sprintf("%p", e.proc)
		if _, exists := procNames[k]; !exists {
			procNames[k] = e.name
		}
	}
}

func nameOfProc(f func(*EC)) string {
	if f == nil {
		return "?"
	}
	if procNames != nil {
		if nm, ok := procNames[fmt.Sprintf("%p", f)]; ok {
			return nm
		}
	}
	return "?"
}

// joyTruthy mirrors joy1's (n->u.num != 0) used by branch/ifte/while and
// other control combinators. Empty LIST and empty SET are falsy; any STRING
// (including "") is truthy because joy1 stores a non-null pointer.
func joyTruthy(n *Node) bool {
	if n == nil {
		return false
	}
	switch n.Op {
	case BOOLEAN_, INTEGER_, CHAR_:
		return n.Val.(int64) != 0
	case FLOAT_:
		return n.Val.(float64) != 0.0
	case LIST_:
		return n.Val.(*Node) != nil
	case SET_:
		return n.Val.(int64) != 0
	case STRING_:
		return true // even ""
	case FILE_:
		f, _ := n.Val.(*os.File)
		return f != nil
	default:
		// USR / ANON_FUNCT / etc. — pointer-ish, truthy when present
		return true
	}
}

// resultBool is the historical name used by genrec etc.; same as joyTruthy.
func resultBool(n *Node) bool {
	return joyTruthy(n)
}
