package main

import (
	"fmt"
	"os"
)

func main() {
	ec = newEC()
	args := os.Args[1:]
	for len(args) > 0 && args[0][0] == '-' {
		switch args[0] {
		case "-v":
			ec.Verbose = 1
		default:
			fmt.Printf("unknown flag: %s\n", args[0])
			os.Exit(1)
		}
		args = args[1:]
	}
	ec.Argc = len(args)
	ec.Argv = args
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
	initSymbolTable()
	inilinebuffer()

	// load usrlib if present (search cwd and lib/)
	if _, err := findIncludeFile("usrlib.joy"); err == nil {
		doInclude("usrlib.joy")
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
			getsym()
			for ec.Sym == LIBRA || ec.Sym == HIDE || ec.Sym == MODULE {
				compoundDef()
			}
			if ec.Sym == SEMICOL {
				getsym()
			}
			if ec.Sym != END && ec.Sym != PERIOD {
				readterm()
				if ec.Stk != nil && ec.Stk.Op == LIST_ {
					prog := ec.Stk.Val.(*Node)
					ec.Stk = ec.Stk.Next
					exeterm(prog)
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
