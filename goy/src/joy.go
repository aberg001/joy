package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/term"
)

// displayPath returns path relative to the working directory when possible.
func displayPath(p string) string {
	if p == "" {
		return p
	}
	if rel, err := filepath.Rel(".", p); err == nil && rel != "" && !strings.HasPrefix(rel, "..") {
		return rel
	}
	// Also try if p is absolute under cwd
	if abs, err := filepath.Abs(p); err == nil {
		if cwd, err2 := os.Getwd(); err2 == nil {
			if rel, err3 := filepath.Rel(cwd, abs); err3 == nil && !strings.HasPrefix(rel, "..") {
				return rel
			}
		}
	}
	return p
}

func main() {
	ec := newEC()
	defer func() {
		if ec.TermOrigState != nil {
			_ = term.Restore(int(os.Stdin.Fd()), ec.TermOrigState)
		}
	}()
	args := os.Args[1:]
	var libFlags []string
	for len(args) > 0 && args[0][0] == '-' {
		switch args[0] {
		case "-v":
			ec.Verbose = 1
		case "-L":
			if len(args) < 2 {
				fmt.Printf("-L requires an argument\n")
				os.Exit(1)
			}
			libFlags = append(libFlags, args[1])
			args = args[2:]
			continue
		default:
			fmt.Printf("unknown flag: %s\n", args[0])
			os.Exit(1)
		}
		args = args[1:]
	}
	ec.Argc = len(args)
	// Store absolute paths when possible so argv matches joy1 / recorded goldens.
	ec.Argv = make([]string, len(args))
	for i, a := range args {
		if abs, err := filepath.Abs(a); err == nil {
			ec.Argv[i] = abs
		} else {
			ec.Argv[i] = a
		}
	}
	if len(args) > 0 {
		f, err := os.Open(args[0])
		if err != nil {
			fmt.Printf("failed to open '%s'\n", args[0])
			os.Exit(1)
		}
		ec.Scanner.SrcFile = f
		// Prefer a path relative to cwd for stable error messages / goldens.
		ec.Scanner.FileName = ec.internFile(displayPath(args[0]))
	} else {
		ec.Scanner.SrcFile = os.Stdin
		ec.Scanner.FileName = ec.internFile("<stdin>")
		if ec.Verbose != 0 {
			fmt.Printf("JOY  -  Go port of joy2\nCopyright approx 2001 by Manfred von Thun, port 2026\n")
		}
	}
	initSymbolTable(ec)
	inilinebuffer(ec)

	// load usrlib if present (search cwd and lib/)
	if _, err := findIncludeFile("usrlib.joy"); err == nil {
		doInclude(ec, "usrlib.joy")
	}

	// load -L libraries
	for _, lib := range libFlags {
		libname := lib
		if !strings.HasSuffix(libname, ".joy") {
			libname += ".joy"
		}
		if _, err := findIncludeFile(libname); err != nil {
			fmt.Fprintf(os.Stderr, "cannot find library '%s'\n", libname)
			os.Exit(1)
		}
		doInclude(ec, libname)
	}

	for {
		aborted := false
		func() {
			defer func() {
				if r := recover(); r != nil {
					if s, ok := r.(string); ok && (s == "abort" || s == "fail") {
						aborted = true
					} else {
						panic(r)
					}
				}
			}()
			getsym(ec)
			// joy1 main.c: compound defs vs ordinary terms.
			// Ordinary path always readterm/exeterm/autoput — even when the
			// first token is PERIOD (empty term). That matters after a parse
			// abort (e.g. bad module field): joy1 leaves an empty list on the
			// stack and the following empty term autoputs "[]".
			if ec.Sym == LIBRA || ec.Sym == HIDE || ec.Sym == MODULE {
				compoundDef(ec)
			} else {
				readterm(ec)
				if ec.Stk != nil && ec.Stk.Op == LIST_ {
					prog := ec.Stk.Val.(*Node)
					ec.Stk = ec.Stk.Next
					exeterm(ec, prog)
				}
				if ec.AutoPut == 2 && ec.Stk != nil {
					writeterm(ec.Stk, os.Stdout)
					fmt.Println()
				} else if ec.AutoPut == 1 && ec.Stk != nil {
					writefactor(ec.Stk, os.Stdout)
					fmt.Println()
					ec.Stk = ec.Stk.Next
				}
				// joy1: soft error only (no abort). get-based REPLs leave
				// the last factor as the current symbol rather than PERIOD.
				if ec.Sym != END && ec.Sym != PERIOD {
					softError(ec, "END or period '.' expected")
				}
			}
		}()
		if aborted {
			continue
		}
	}
}
