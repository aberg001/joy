package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// lookup and symbol table.
// Globals use native map (simpler, no manual tiny hashtable).
// Display linked lists retained for correct shadowing in HIDE/MODULE/PRIVATE.
func enterglobal() {
	e := &Entry{Name: ec.ID}
	ec.SymTab = append(ec.SymTab, e)
	ec.Globals[ec.ID] = e
	ec.Location = e
	ec.SymTabIndex = len(ec.SymTab)
}

func lookup() {
	for i := ec.DisplayLookup; i > 0; i-- {
		ec.Location = ec.Display[i]
		for ec.Location != nil && ec.Location.Name != ec.ID {
			ec.Location = ec.Location.Next
		}
		if ec.Location != nil {
			return
		}
	}
	if e, ok := ec.Globals[ec.ID]; ok {
		ec.Location = e
		return
	}
	enterglobal()
}

func enteratom() {
	if ec.DisplayEnter > 0 {
		e := &Entry{Name: ec.ID}
		ec.SymTab = append(ec.SymTab, e)
		ec.SymTabIndex = len(ec.SymTab)
		e.Next = ec.Display[ec.DisplayEnter]
		ec.Display[ec.DisplayEnter] = e
		ec.Location = e
	} else {
		lookup()
	}
}

// readterm and readfactor for parsing Joy code into list of nodes
func readFactor() {
	switch ec.Sym {
	case LBRACK_:
		{
			getsym()
			readTerm()
			if ec.Sym != RBRACK {
				error_("']' expected")
			}
			// after readTerm, stk is a LIST_ node , sym still RBRACK (no consume)
			// the readTerm's caller will handle
			return
		}
	case LBRACE_:
		// set
		getsym()
		var s int64 = 0
		for ec.Sym != RBRACE {
			if ec.Sym != INTEGER_ && ec.Sym != CHAR_ && ec.Sym != BOOLEAN_ {
				error_("member must be small numeric")
			}
			bit := ec.Num
			if bit < 0 || bit >= SETSIZE {
				error_("small numeric expected in set")
			}
			s |= (1 << bit)
			getsym()
		}
		ec.Stk = setNewNode(s, ec.Stk)
		// do not consume RBRACE here, like C; caller of readTerm will see it
		return
	case INTEGER_:
		ec.Stk = intNewNode(ec.Num, ec.Stk)
		// getsym done by readTerm caller loop
		return
	case FLOAT_:
		ec.Stk = floatNewNode(ec.Dbl, ec.Stk)
		return
	case STRING_:
		ec.Stk = strNewNode(stringFromSym(), ec.Stk)
		return
	case CHAR_:
		ec.Stk = charNewNode(ec.Num, ec.Stk)
		return
	case BOOLEAN_:
		ec.Stk = boolNewNode(ec.Num, ec.Stk)
		return
	case ATOM:
		lookup()
		for ec.Location.IsModule {
			modFields := ec.Location.ModuleFields
			getsym()
			if ec.Sym != PERIOD {
				error_("period '.' expected after module name")
			}
			getsym()
			if ec.Sym != ATOM {
				error_("atom expected as module field")
			}
			p := modFields
			for p != nil && p.Name != ec.ID {
				p = p.Next
			}
			if p == nil {
				error_("no such field in module")
			}
			ec.Location = p
		}
		if ec.Location.Proc != nil {
			ec.Stk = anonNewNode(ec.Location.Proc, ec.Stk)
		} else {
			ec.Stk = usrNewNode(ec.Location, ec.Stk)
		}
		return
	default:
		error_("factor expected")
	}
}

func stringFromSym() string {
	// in getsym for string, we set ? for simplicity in Go scanner we'll set ec.ID or something
	return ec.ID // we'll adjust scanner to set proper
}

func readTerm() {
	ec.Stk = listNewNode(nil, ec.Stk) // dummy list node , lis will point to program list
	if ec.Sym <= ATOM {
		readFactor()
		// the just pushed factor is now top, set the dummy's lis to it
		dummy := ec.Stk.Next
		dummy.Val = ec.Stk // lis = the factor node
		ec.Stk = dummy
		// factor's next = nil
		if fac, ok := ec.Stk.Val.(*Node); ok && fac != nil {
			fac.Next = nil
		}
		// use dump as build pointer like C
		ec.Dump = listNewNode(nil, ec.Dump)
		ec.Dump.Val = ec.Stk.Val // the current last of program list
		getsym()
		for ec.Sym <= ATOM {
			readFactor()
			// append the new factor to the build list
			last := ec.Dump.Val.(*Node)
			last.Next = ec.Stk
			ec.Stk = ec.Stk.Next
			last.Next.Next = nil
			ec.Dump.Val = last.Next // advance the lis ptr
			getsym()
		}
		ec.Dump = ec.Dump.Next // pop dump temp
	}
}

// getsym - the lexer, complex, ported
func getsym() {
	for {
		for ec.Ch <= ' ' {
			getch()
			if ec.Scanner.Eof {
				ec.Sym = END
				return
			}
		}
		switch ec.Ch {
		case '(':
			getch()
			if ec.Ch == '*' {
				getch()
				for {
					for ec.Ch != '*' {
						getch()
					}
					getch()
					if ec.Ch == ')' {
						break
					}
				}
				getch()
				continue // Start again
			}
			ec.Sym = LPAREN_
			return
		case '#':
			// comment to end of line
			for ec.Ch != '\n' && ec.Ch != 0 {
				getch()
			}
			continue
		case ')':
			ec.Sym = RPAREN
			getch()
			return
		case '[':
			ec.Sym = LBRACK_
			getch()
			return
		case ']':
			ec.Sym = RBRACK
			getch()
			return
		case '{':
			ec.Sym = LBRACE_
			getch()
			return
		case '}':
			ec.Sym = RBRACE
			getch()
			return
		case '.':
			ec.Sym = PERIOD
			getch()
			return
		case ';':
			ec.Sym = SEMICOL
			getch()
			return
		case '\'':
			getch()
			if ec.Ch == '\\' {
				ec.Ch = specialChar()
			}
			ec.Num = int64(ec.Ch)
			ec.Sym = CHAR_
			getch()
			return
		case '"':
			var b strings.Builder
			getch()
			for ec.Ch != '"' && !endOfBuffer() {
				if ec.Ch == '\\' {
					ec.Ch = specialChar()
				}
				b.WriteRune(ec.Ch)
				getch()
			}
			getch()
			ec.ID = b.String()
			ec.Sym = STRING_
			return
		case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			// number or -
			if ec.Ch == '-' && !isDigitPeek() {
				parseAtom()
				return
			}
			var numstr strings.Builder
			numstr.WriteRune(ec.Ch)
			getch()
			for isNumCont(ec.Ch) {
				numstr.WriteRune(ec.Ch)
				getch()
			}
			s := numstr.String()
			if strings.ContainsAny(s, ".eE") {
				d, _ := strconv.ParseFloat(s, 64)
				ec.Dbl = d
				ec.Sym = FLOAT_
			} else {
				n, _ := strconv.ParseInt(s, 0, 64)
				ec.Num = n
				ec.Sym = INTEGER_
			}
			return
		default:
			parseAtom()
			return
		}
	}
}

func parseAtom() {
	var id strings.Builder
	for {
		if id.Len() < ALEN-1 {
			id.WriteRune(ec.Ch)
		}
		getch()
		if !(isAlphaNum(ec.Ch) || ec.Ch == '=' || ec.Ch == '_' || ec.Ch == '-') {
			break
		}
	}
	ec.ID = id.String()
	switch ec.ID {
	case "LIBRA", "DEFINE":
		ec.Sym = LIBRA
		return
	case "HIDE":
		ec.Sym = HIDE
		return
	case "IN":
		ec.Sym = IN
		return
	case "END":
		ec.Sym = END
		return
	case "MODULE":
		ec.Sym = MODULE
		return
	case "PRIVATE":
		ec.Sym = JPRIVATE
		return
	case "PUBLIC":
		ec.Sym = JPUBLIC
		return
	}
	if ec.ID == "!" {
		ec.Sym = PERIOD
		return
	}
	if ec.ID == "==" {
		ec.Sym = EQDEF
		return
	}
	if ec.ID == "true" {
		ec.Sym = BOOLEAN_
		ec.Num = 1
		return
	}
	if ec.ID == "false" {
		ec.Sym = BOOLEAN_
		ec.Num = 0
		return
	}
	if ec.ID == "maxint" {
		ec.Sym = INTEGER_
		ec.Num = MAXINT
		return
	}
	ec.Sym = ATOM
}

func isAlphaNum(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

func isDigitPeek() bool {
	if ec.Scanner.CurrentCol < ec.Scanner.LineLength {
		c := ec.Scanner.LinBuf[ec.Scanner.CurrentCol]
		return c >= '0' && c <= '9'
	}
	return false
}

func isNumCont(r rune) bool {
	return (r >= '0' && r <= '9') || r == '+' || r == '-' || r == 'e' || r == 'E' || r == '.'
}

func specialChar() rune {
	getch()
	switch ec.Ch {
	case 'n':
		return '\n'
	case 't':
		return '\t'
	case 'b':
		return '\b'
	case 'r':
		return '\r'
	case 'f':
		return '\f'
	case '"':
		return '"'
	case '\'':
		return '\''
	default:
		if ec.Ch >= '0' && ec.Ch <= '9' {
			n := int(ec.Ch - '0')
			getch()
			if ec.Ch >= '0' && ec.Ch <= '9' {
				n = n*10 + int(ec.Ch-'0')
				getch()
			}
			if ec.Ch >= '0' && ec.Ch <= '9' {
				n = n*10 + int(ec.Ch-'0')
			}
			return rune(n)
		}
		return ec.Ch
	}
}

func getch() {
	if ec.Scanner.CurrentCol >= ec.Scanner.LineLength {
		// read new line
		ec.Scanner.LineNumber++
		reader := ec.Scanner.LineReader
		if reader == nil {
			// initial
			if ec.Scanner.SrcFile == nil {
				ec.Scanner.SrcFile = os.Stdin
			}
			if ec.Scanner.LineReader == nil {
				ec.Scanner.LineReader = bufio.NewReader(ec.Scanner.SrcFile)
			}
			reader = ec.Scanner.LineReader
		}
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			// error
		}
		if err == io.EOF && len(line) == 0 {
			// pop include level and restore saved buffer state
			ec.Scanner.ILevel--
			if ec.Scanner.ILevel < 0 {
				ec.Scanner.ILevel = 0
				ec.Scanner.Eof = true
				ec.Ch = 0
				return
			}
			ec.Scanner.LineReader = ec.Scanner.InFile[ec.Scanner.ILevel]
			ec.Scanner.LinBuf = ec.Scanner.InBuf[ec.Scanner.ILevel]
			ec.Scanner.CurrentCol = ec.Scanner.InCol[ec.Scanner.ILevel]
			ec.Scanner.LineLength = ec.Scanner.InLen[ec.Scanner.ILevel]
			ec.Scanner.LineNumber = ec.Scanner.InLine[ec.Scanner.ILevel]
			getch()
			return
		}
		ec.Scanner.LinBuf = line + " " // space to help
		ec.Scanner.LineLength = len(ec.Scanner.LinBuf)
		ec.Scanner.CurrentCol = 0
		if ec.EchoFlag > 0 {
			putLine()
		}
		if len(ec.Scanner.LinBuf) > 0 && ec.Scanner.LinBuf[0] == SHELLESCAPE {
			// shell
			cmd := strings.TrimSpace(ec.Scanner.LinBuf[1:])
			// simplistic, ignore or os/exec but skip for now
			fmt.Println("shell:", cmd)
			getch()
			return
		}
	}
	if ec.Scanner.CurrentCol < len(ec.Scanner.LinBuf) {
		ec.Ch = rune(ec.Scanner.LinBuf[ec.Scanner.CurrentCol])
		ec.Scanner.CurrentCol++
	} else {
		ec.Ch = 0
	}
}

func doInclude(filnam string) {
	f, err := openIncludeFile(filnam)
	if err != nil {
		execError("valid file name", "include")
		return
	}
	if ec.Scanner.ILevel+1 >= INPSTACKMAX {
		execError("fewer include files", "include")
	}
	// save current scanner buffer state before switching to new file
	ec.Scanner.InBuf[ec.Scanner.ILevel] = ec.Scanner.LinBuf
	ec.Scanner.InCol[ec.Scanner.ILevel] = ec.Scanner.CurrentCol
	ec.Scanner.InLen[ec.Scanner.ILevel] = ec.Scanner.LineLength
	ec.Scanner.InLine[ec.Scanner.ILevel] = ec.Scanner.LineNumber
	ec.Scanner.ILevel++
	ec.Scanner.InFile[ec.Scanner.ILevel] = bufio.NewReader(f)
	ec.Scanner.LineReader = ec.Scanner.InFile[ec.Scanner.ILevel]
	ec.Scanner.LineNumber = 0
	ec.Scanner.LinBuf = ""
	ec.Scanner.CurrentCol = 0
	ec.Scanner.LineLength = 0
}

func inilinebuffer() {
	ec.Scanner.ILevel = 0
	ec.Scanner.InFile[0] = bufio.NewReader(ec.Scanner.SrcFile)
	ec.Scanner.LineReader = ec.Scanner.InFile[0]
	ec.Scanner.CurrentCol = 0
	ec.Scanner.LineLength = 0
}

func initSymbolTable() {
	ec.SymTab = []*Entry{{Name: "__sentinel0"}}
	ec.SymTabIndex = 1
	// Globals already made in newEC; clear any prior for safety on re-init
	ec.Globals = make(map[string]*Entry)
	ec.Display[0] = nil
	for _, op := range optable {
		if op.name == "" {
			break
		}
		e := &Entry{
			Name: op.name,
			Proc: op.proc,
		}
		ec.SymTab = append(ec.SymTab, e)
		ec.Globals[op.name] = e
	}
	ec.FirstLibra = len(ec.SymTab)
	ec.SymTabIndex = len(ec.SymTab)
}

func definition() {
	if ec.Sym == LIBRA || ec.Sym == JPRIVATE || ec.Sym == HIDE || ec.Sym == MODULE {
		compoundDef()
		if ec.Sym == END || ec.Sym == PERIOD {
			getsym()
		} else {
			error_("END or . expected in compound def")
		}
		return
	}
	if ec.Sym != ATOM {
		return
	}
	name := ec.ID
	enteratom()
	here := ec.Location
	getsym()
	if ec.Sym == EQDEF {
		getsym()
	} else {
		error_("== expected")
	}
	readTerm()
	if here != nil {
		here.Body = ec.Stk.Val.(*Node)
		here.IsModule = false
	}
	if name == "Min2Tre" || name == "M12T" || name == "_symlib" || name == "SYMLIB" || name == "basic-libload" || name == "agglib" || name == "seqlib" || name == "numlib" || name == "_grmlib" || name == "unops" || name == "binops" || name == "show-put" || name == "new-infra" {
		fmt.Printf("DEBUG DEF: name=%q DisplayEnter=%d DisplayLookup=%d body_set=%v level=%d\n", name, ec.DisplayEnter, ec.DisplayLookup, here != nil && here.Body != nil, ec.Scanner.ILevel)
	}
	ec.Stk = ec.Stk.Next
}

func compoundDef() {
	switch ec.Sym {
	case MODULE:
		getsym()
		if ec.Sym != ATOM {
			error_("atom for module name")
		}
		enteratom()
		here := ec.Location
		getsym()
		ec.DisplayEnter++
		ec.DisplayLookup++
		ec.Display[ec.DisplayEnter] = nil
		compoundDef()
		here.IsModule = true
		here.ModuleFields = ec.Display[ec.DisplayEnter]
		ec.DisplayEnter--
		ec.DisplayLookup--
	case JPRIVATE, HIDE:
		wasHide := ec.Sym == HIDE
		getsym()
		if ec.DisplayLookup > ec.DisplayEnter {
			old := ec.Display[ec.DisplayLookup]
			ec.DisplayEnter++
			defSequence()
			ec.DisplayEnter--
			compoundDef()
			ec.Display[ec.DisplayLookup] = old
		} else {
			ec.DisplayEnter++
			ec.DisplayLookup++
			ec.Display[ec.DisplayEnter] = nil
			defSequence()
			hideDefs := ec.Display[ec.DisplayEnter]
			hasInnerIn := ec.Sym == IN
			ec.DisplayEnter--
			compoundDef()
			if wasHide && !hasInnerIn {
				for e := hideDefs; e != nil; e = e.Next {
					e.Next = ec.Display[ec.DisplayEnter]
					ec.Display[ec.DisplayEnter] = e
				}
			}
			ec.DisplayLookup--
		}
	case JPUBLIC, LIBRA, IN:
		getsym()
		defSequence()
	default:
		fmt.Println("warning: empty compound def")
	}
}

func defSequence() {
	definition()
	for ec.Sym == SEMICOL {
		getsym()
		definition()
	}
}

func readterm() {
	readTerm()
}
