package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	ec := newEC()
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
	} else {
		ec.Scanner.SrcFile = os.Stdin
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
			for ec.Sym == LIBRA || ec.Sym == HIDE || ec.Sym == MODULE {
				compoundDef(ec)
			}
			if ec.Sym == SEMICOL {
				getsym(ec)
			}
			if ec.Sym != END && ec.Sym != PERIOD {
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
			}
		}()
		if aborted {
			continue
		}
	}
}
