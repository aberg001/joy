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
func enterglobal(ec *EC) {
	e := &Entry{Name: ec.ID}
	ec.SymTab = append(ec.SymTab, e)
	ec.Globals[ec.ID] = e
	ec.Location = e
	ec.SymTabIndex = len(ec.SymTab)
}

func lookup(ec *EC) {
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
	enterglobal(ec)
}

func enteratom(ec *EC) {
	if ec.DisplayEnter > 0 {
		e := &Entry{Name: ec.ID}
		ec.SymTab = append(ec.SymTab, e)
		ec.SymTabIndex = len(ec.SymTab)
		e.Next = ec.Display[ec.DisplayEnter]
		ec.Display[ec.DisplayEnter] = e
		ec.Location = e
	} else {
		lookup(ec)
	}
}

// readterm and readfactor for parsing Joy code into list of nodes
func readFactor(ec *EC) {
	switch ec.Sym {
	case LBRACK_:
		{
			// LIST_ node is already on stack from readTerm; location is set there.
			getsym(ec)
			readTerm(ec)
			if ec.Sym != RBRACK {
				error_(ec, "']' expected")
			}
			// after readTerm, stk is a LIST_ node , sym still RBRACK (no consume)
			// the readTerm's caller will handle
			return
		}
	case LBRACE_:
		// set
		getsym(ec)
		var s int64 = 0
		for ec.Sym != RBRACE {
			if ec.Sym != INTEGER_ && ec.Sym != CHAR_ && ec.Sym != BOOLEAN_ {
				error_(ec, "member must be small numeric")
			}
			bit := ec.Num
			if bit < 0 || bit >= SETSIZE {
				error_(ec, "small numeric expected in set")
			}
			s |= (1 << bit)
			getsym(ec)
		}
		ec.Stk = attachLoc(ec, setNewNode(s, ec.Stk))
		// do not consume RBRACE here, like C; caller of readTerm will see it
		return
	case INTEGER_:
		ec.Stk = attachLoc(ec, intNewNode(ec.Num, ec.Stk))
		// getsym done by readTerm caller loop
		return
	case FLOAT_:
		ec.Stk = attachLoc(ec, floatNewNode(ec.Dbl, ec.Stk))
		return
	case STRING_:
		ec.Stk = attachLoc(ec, strNewNode(stringFromSym(ec), ec.Stk))
		return
	case CHAR_:
		ec.Stk = attachLoc(ec, charNewNode(ec.Num, ec.Stk))
		return
	case BOOLEAN_:
		ec.Stk = attachLoc(ec, boolNewNode(ec.Num, ec.Stk))
		return
	case ATOM:
		ec.DefModuleField = nil
		lookup(ec)
		walkedModule := false
		for ec.Location != nil && ec.Location.IsModule {
			walkedModule = true
			modFields := ec.Location.ModuleFields
			getsym(ec)
			if ec.Sym != PERIOD {
				error_(ec, "period '.' expected after module name")
			}
			getsym(ec)
			if ec.Sym != ATOM {
				error_(ec, "atom expected as module field")
			}
			p := modFields
			for p != nil && p.Name != ec.ID {
				p = p.Next
			}
			if p == nil {
				error_(ec, "no such field in module")
			}
			ec.Location = p
		}
		if walkedModule {
			ec.DefModuleField = ec.Location
		}
		ent := resolveEntry(ec.Location)
		if ent.Proc != nil {
			ec.Stk = attachLoc(ec, anonNewNode(ent.Proc, ec.Stk))
		} else {
			ec.Stk = attachLoc(ec, usrNewNode(ent, ec.Stk))
		}
		return
	default:
		error_(ec, "factor expected")
	}
}

func stringFromSym(ec *EC) string {
	// in getsym for string, we set ? for simplicity in Go scanner we'll set ec.ID or something
	return ec.ID // we'll adjust scanner to set proper
}

func readTerm(ec *EC) {
	// LIST_ wrapper for this term; Loc is start of the term / '[' token.
	ec.Stk = attachLoc(ec, listNewNode(nil, ec.Stk)) // dummy list node , lis will point to program list
	if ec.Sym <= ATOM {
		readFactor(ec)
		// the just pushed factor is now top, set the dummy's lis to it
		dummy := ec.Stk.Next
		dummy.Val = ec.Stk // lis = the factor node
		ec.Stk = dummy
		// factor's next = nil
		if fac, ok := ec.Stk.Val.(*Node); ok && fac != nil {
			fac.Next = nil
		}
		// local tail pointer while building the program list (not EC.Dump)
		last, _ := ec.Stk.Val.(*Node)
		getsym(ec)
		for ec.Sym <= ATOM {
			readFactor(ec)
			// append the new factor to the build list
			last.Next = ec.Stk
			ec.Stk = ec.Stk.Next
			last.Next.Next = nil
			last = last.Next
			getsym(ec)
		}
	}
}

// getsym - the lexer, complex, ported
func getsym(ec *EC) {
	for {
		for ec.Ch <= ' ' {
			getch(ec)
		}
		// Token start: Ch is first character of the token; CurrentCol is already past it.
		ec.Scanner.TokenLine = ec.Scanner.LineNumber
		ec.Scanner.TokenCol = ec.Scanner.CurrentCol
		if ec.Scanner.TokenCol < 1 {
			ec.Scanner.TokenCol = 1
		}
		switch ec.Ch {
		case '(':
			getch(ec)
			if ec.Ch == '*' {
				getch(ec)
				for {
					for ec.Ch != '*' {
						getch(ec)
					}
					getch(ec)
					if ec.Ch == ')' {
						break
					}
				}
				getch(ec)
				continue // Start again
			}
			ec.Sym = LPAREN_
			return
		case '#':
			// joy1: currentcolumn = linelength; getch(); goto Start.
			// A first line "#!/usr/bin/env goy" is this same comment, which is
			// what makes a shebang script parse. A later "#!" line, including
			// one in an include, is also just a comment — not the '$' shell escape.
			// LinBuf has no '\n' (stripped when the line was read), so we must
			// jump to end-of-line rather than scanning for a newline — otherwise
			// getch keeps reading subsequent lines and swallows the rest of the file.
			ec.Scanner.CurrentCol = ec.Scanner.LineLength
			getch(ec)
			continue
		case ')':
			ec.Sym = RPAREN
			getch(ec)
			return
		case '[':
			ec.Sym = LBRACK_
			getch(ec)
			return
		case ']':
			ec.Sym = RBRACK
			getch(ec)
			return
		case '{':
			ec.Sym = LBRACE_
			getch(ec)
			return
		case '}':
			ec.Sym = RBRACE
			getch(ec)
			return
		case '.':
			ec.Sym = PERIOD
			getch(ec)
			return
		case ';':
			ec.Sym = SEMICOL
			getch(ec)
			return
		case '\'':
			getch(ec)
			if ec.Ch == '\\' {
				ec.Ch = specialChar(ec)
			}
			ec.Num = int64(ec.Ch)
			ec.Sym = CHAR_
			getch(ec)
			return
		case '"':
			var b strings.Builder
			getch(ec)
			for ec.Ch != '"' && !endOfBuffer(ec) {
				if ec.Ch == '\\' {
					ec.Ch = specialChar(ec)
				}
				b.WriteRune(ec.Ch)
				getch(ec)
			}
			getch(ec)
			ec.ID = b.String()
			ec.Sym = STRING_
			return
		case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			// number or -
			if ec.Ch == '-' && !isDigitPeek(ec) {
				parseAtom(ec)
				return
			}
			var numstr strings.Builder
			numstr.WriteRune(ec.Ch)
			getch(ec)
			for isNumCont(ec.Ch) {
				numstr.WriteRune(ec.Ch)
				getch(ec)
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
			parseAtom(ec)
			return
		}
	}
}

func parseAtom(ec *EC) {
	var id strings.Builder
	for {
		if id.Len() < ALEN-1 {
			id.WriteRune(ec.Ch)
		}
		getch(ec)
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

func isDigitPeek(ec *EC) bool {
	if ec.Scanner.CurrentCol < ec.Scanner.LineLength {
		c := ec.Scanner.LinBuf[ec.Scanner.CurrentCol]
		return c >= '0' && c <= '9'
	}
	return false
}

func isNumCont(r rune) bool {
	return (r >= '0' && r <= '9') || r == '+' || r == '-' || r == 'e' || r == 'E' || r == '.'
}

func specialChar(ec *EC) rune {
	getch(ec)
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
			getch(ec)
			if ec.Ch >= '0' && ec.Ch <= '9' {
				n = n*10 + int(ec.Ch-'0')
				getch(ec)
			}
			if ec.Ch >= '0' && ec.Ch <= '9' {
				n = n*10 + int(ec.Ch-'0')
			}
			return rune(n)
		}
		return ec.Ch
	}
}

func getch(ec *EC) {
	if ec.Scanner.CurrentCol >= ec.Scanner.LineLength {
		if ec.Scanner.NoRead {
			// String/buffer-only scan (evals): do not pull more input or quit.
			ec.Ch = 0
			return
		}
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
				// Main program exhausted: still apply any pending -O (e.g. empty
				// stdin after usrlib) so bad options are reported.
				flushPendingCLIOptions(ec)
				quit()
			}
			ec.Scanner.LineReader = ec.Scanner.InFile[ec.Scanner.ILevel]
			ec.Scanner.LinBuf = ec.Scanner.InBuf[ec.Scanner.ILevel]
			ec.Scanner.CurrentCol = ec.Scanner.InCol[ec.Scanner.ILevel]
			ec.Scanner.LineLength = ec.Scanner.InLen[ec.Scanner.ILevel]
			ec.Scanner.LineNumber = ec.Scanner.InLine[ec.Scanner.ILevel]
			ec.Scanner.FileName = ec.Scanner.InName[ec.Scanner.ILevel]
			// Startup includes finished — apply -O before first main-program line.
			if ec.Scanner.ILevel == 0 {
				flushPendingCLIOptions(ec)
			}
			getch(ec)
			return
		}
		// joy1 linbuf does not store the EOLN character
		line = strings.TrimRight(line, "\r\n")
		ec.Scanner.LinBuf = line + " " // trailing space helps endofbuffer
		ec.Scanner.LineLength = len(ec.Scanner.LinBuf)
		ec.Scanner.CurrentCol = 0
		if ec.EchoFlag > 0 {
			putLine(ec)
		}
		if len(ec.Scanner.LinBuf) > 0 && ec.Scanner.LinBuf[0] == SHELLESCAPE {
			// shell
			cmd := strings.TrimSpace(ec.Scanner.LinBuf[1:])
			// simplistic, ignore or os/exec but skip for now
			fmt.Println("shell:", cmd)
			getch(ec)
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

func doInclude(ec *EC, filnam string) {
	path, err := findIncludeFile(filnam)
	if err != nil {
		execError(ec, "valid file name", "include")
		return
	}
	f, err := os.Open(path)
	if err != nil {
		execError(ec, "valid file name", "include")
		return
	}
	if ec.Scanner.ILevel+1 >= INPSTACKMAX {
		execError(ec, "fewer include files", "include")
	}
	// save current scanner buffer state before switching to new file
	ec.Scanner.InBuf[ec.Scanner.ILevel] = ec.Scanner.LinBuf
	ec.Scanner.InCol[ec.Scanner.ILevel] = ec.Scanner.CurrentCol
	ec.Scanner.InLen[ec.Scanner.ILevel] = ec.Scanner.LineLength
	ec.Scanner.InLine[ec.Scanner.ILevel] = ec.Scanner.LineNumber
	ec.Scanner.InName[ec.Scanner.ILevel] = ec.Scanner.FileName
	ec.Scanner.ILevel++
	ec.Scanner.InFile[ec.Scanner.ILevel] = bufio.NewReader(f)
	ec.Scanner.LineReader = ec.Scanner.InFile[ec.Scanner.ILevel]
	ec.Scanner.LineNumber = 0
	ec.Scanner.LinBuf = ""
	ec.Scanner.CurrentCol = 0
	ec.Scanner.LineLength = 0
	ec.Scanner.FileName = ec.internFile(displayPath(path))
}

func inilinebuffer(ec *EC) {
	ec.Scanner.ILevel = 0
	ec.Scanner.InFile[0] = bufio.NewReader(ec.Scanner.SrcFile)
	ec.Scanner.LineReader = ec.Scanner.InFile[0]
	ec.Scanner.CurrentCol = 0
	ec.Scanner.LineLength = 0
	// FileName set by main / caller when known
}

func initSymbolTable(ec *EC) {
	ec.SymTab = []*Entry{{Name: "__sentinel0"}}
	ec.SymTabIndex = 1
	// Globals already made in newEC; clear any prior for safety on re-init
	ec.Globals = make(map[string]*Entry)
	ec.Display[0] = nil
	registerOptable(ec)
}

func definition(ec *EC) {
	if ec.Sym == LIBRA || ec.Sym == JPRIVATE || ec.Sym == HIDE || ec.Sym == MODULE {
		compoundDef(ec)
		if ec.Sym == END || ec.Sym == PERIOD {
			getsym(ec)
		} else {
			error_(ec, "END or . expected in compound def")
		}
		return
	}
	if ec.Sym != ATOM {
		return
	}
	name := ec.ID
	defPos := ec.currentPos() // name token position
	enteratom(ec)
	here := ec.Location
	getsym(ec)
	if ec.Sym == EQDEF {
		getsym(ec)
	} else {
		error_(ec, "== expected")
	}
	ec.DefModuleField = nil
	readTerm(ec)
	if here != nil {
		body, _ := ec.Stk.Val.(*Node)
		here.IsModule = false
		here.DefLoc = defPos
		here.Alias = nil
		here.Body = body
		// DEFINE name == module.prim keeps the primitive: errors, intern,
		// and helpdetail still see the builtin, and the debug swap still
		// reaches the module field.
		if body != nil && body.Next == nil && body.Op == ANON_FUNCT_ &&
			ec.DefModuleField != nil && ec.DefModuleField.Proc != nil {
			here.Alias = ec.DefModuleField
			here.Body = nil
		}
	}
	_ = name
	ec.Stk = ec.Stk.Next
}

func compoundDef(ec *EC) {
	switch ec.Sym {
	case MODULE:
		getsym(ec)
		if ec.Sym != ATOM {
			error_(ec, "atom for module name")
		}
		enteratom(ec)
		here := ec.Location
		getsym(ec)
		ec.DisplayEnter++
		ec.DisplayLookup++
		ec.Display[ec.DisplayEnter] = nil
		compoundDef(ec)
		here.IsModule = true
		here.ModuleFields = ec.Display[ec.DisplayEnter]
		ec.DisplayEnter--
		ec.DisplayLookup--
	case JPRIVATE, HIDE:
		wasHide := ec.Sym == HIDE
		getsym(ec)
		if ec.DisplayLookup > ec.DisplayEnter {
			old := ec.Display[ec.DisplayLookup]
			ec.DisplayEnter++
			defSequence(ec)
			ec.DisplayEnter--
			compoundDef(ec)
			ec.Display[ec.DisplayLookup] = old
		} else {
			ec.DisplayEnter++
			ec.DisplayLookup++
			ec.Display[ec.DisplayEnter] = nil
			defSequence(ec)
			hideDefs := ec.Display[ec.DisplayEnter]
			hasInnerIn := ec.Sym == IN
			ec.DisplayEnter--
			compoundDef(ec)
			if wasHide && !hasInnerIn {
				for e := hideDefs; e != nil; e = e.Next {
					e.Next = ec.Display[ec.DisplayEnter]
					ec.Display[ec.DisplayEnter] = e
				}
			}
			ec.DisplayLookup--
		}
	case JPUBLIC, LIBRA, IN:
		getsym(ec)
		defSequence(ec)
	default:
		fmt.Println("warning: empty compound def")
	}
}

func defSequence(ec *EC) {
	definition(ec)
	for ec.Sym == SEMICOL {
		getsym(ec)
		definition(ec)
	}
}

func readterm(ec *EC) {
	readTerm(ec)
}
