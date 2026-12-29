package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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

// lookupSymbolPath resolves "name" or "module.field..." in the global symbol table.
func lookupSymbolPath(ec *EC, path string) (*Entry, error) {
	parts := strings.Split(path, ".")
	if len(parts) == 0 || parts[0] == "" {
		return nil, fmt.Errorf("empty symbol name")
	}
	e, ok := ec.Globals[parts[0]]
	if !ok {
		return nil, fmt.Errorf("unknown symbol %q", parts[0])
	}
	for i := 1; i < len(parts); i++ {
		if !e.IsModule {
			return nil, fmt.Errorf("%q is not a module", strings.Join(parts[:i], "."))
		}
		p := e.ModuleFields
		for p != nil && p.Name != parts[i] {
			p = p.Next
		}
		if p == nil {
			return nil, fmt.Errorf("no field %q in module %s", parts[i], strings.Join(parts[:i], "."))
		}
		e = p
	}
	return e, nil
}

// setoptFromString applies one CLI -Oname=value setting.
// Integer options take a decimal value; debughook takes a symbol path
// (definition body becomes the hook), or empty / "[]" to clear.
func setoptFromString(ec *EC, name, value string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	value = strings.TrimSpace(value)
	switch name {
	case "autoput", "echo", "undeferror", "tracegc", "debug", "debugdepth":
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fmt.Errorf("integer value required, got %q", value)
		}
		setoptApply(ec, name, intNewNode(n, nil))
		return nil
	case "debughook":
		if value == "" || value == "[]" {
			setoptApply(ec, name, listNewNode(nil, nil))
			return nil
		}
		ent, err := lookupSymbolPath(ec, value)
		if err != nil {
			return err
		}
		ent = resolveEntry(ent)
		if ent.IsModule {
			return fmt.Errorf("%q is a module, not a program", value)
		}
		if ent.Proc != nil {
			// Primitive: hook is a single anonymous factor.
			setoptApply(ec, name, listNewNode(anonNewNode(ent.Proc, nil), nil))
			return nil
		}
		if ent.Body == nil {
			return fmt.Errorf("%q has no definition body", value)
		}
		// Install definition body as the hook program (same as [ body... ] setdebughook).
		setoptApply(ec, name, listNewNode(ent.Body, nil))
		return nil
	default:
		return fmt.Errorf("unknown option (want autoput|echo|undeferror|tracegc|debug|debugdepth|debughook)")
	}
}

func applyCLIOptions(ec *EC, specs []string) {
	for _, spec := range specs {
		name, val, ok := strings.Cut(spec, "=")
		if !ok {
			fmt.Fprintf(os.Stderr, "bad -O option (want name=value): %s\n", spec)
			os.Exit(1)
		}
		if err := setoptFromString(ec, name, val); err != nil {
			fmt.Fprintf(os.Stderr, "-O%s: %v\n", strings.TrimSpace(name), err)
			os.Exit(1)
		}
	}
}

// flushPendingCLIOptions applies -O once, when startup includes return to main.
func flushPendingCLIOptions(ec *EC) {
	if len(ec.PendingCLIOptions) == 0 {
		return
	}
	specs := ec.PendingCLIOptions
	ec.PendingCLIOptions = nil
	applyCLIOptions(ec, specs)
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
	var optFlags []string // each "name=value" from -O
	for len(args) > 0 && len(args[0]) > 0 && args[0][0] == '-' {
		a := args[0]
		switch {
		case a == "-v":
			ec.Verbose = 1
			args = args[1:]
		case a == "-d":
			// Shortcut: -L debug -Odebughook=debug.interactive -Odebug=1
			// Load only debug.joy. joy1, inilib, and agglib would change
			// the program's names and library load order.
			libFlags = append(libFlags, "debug")
			optFlags = append(optFlags, "debughook=debug.interactive", "debug=1")
			args = args[1:]
		case a == "-L":
			if len(args) < 2 {
				fmt.Printf("-L requires an argument\n")
				os.Exit(1)
			}
			libFlags = append(libFlags, args[1])
			args = args[2:]
		case a == "-O":
			if len(args) < 2 {
				fmt.Printf("-O requires name=value\n")
				os.Exit(1)
			}
			optFlags = append(optFlags, args[1])
			args = args[2:]
		case strings.HasPrefix(a, "-O"):
			// -Oname=value
			optFlags = append(optFlags, a[2:])
			args = args[1:]
		default:
			fmt.Printf("unknown flag: %s\n", a)
			os.Exit(1)
		}
	}
	ec.Argc = len(args)
	// joy1 keeps the strings the shell passed, after dropping the interpreter
	// name. Absolutizing turned "script one" into a path under the cwd.
	ec.Argv = append([]string(nil), args...)
	if len(args) > 0 {
		scriptFile = true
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
			fmt.Printf("JOY  -  Go port of joy1\nCopyright approx 2001 by Manfred von Thun, port 2026\n")
		}
	}
	initSymbolTable(ec)
	inilinebuffer(ec)

	// Stack startup includes (joy1 style): the main loop reads them before
	// the program/stdin. -O is deferred until the include stack returns to
	// the main program (see flushPendingCLIOptions in getch) so it overrides
	// usrlib standard-setting and can resolve library symbols (debughook).
	if _, err := findIncludeFile("usrlib.joy"); err == nil {
		doInclude(ec, "usrlib.joy")
	}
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
	if ec.Scanner.ILevel == 0 {
		// No startup includes — apply immediately.
		applyCLIOptions(ec, optFlags)
	} else {
		ec.PendingCLIOptions = optFlags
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
			// A file keeps going, like the REPL, but exits non-zero at the end.
			noteScriptAbort()
			continue
		}
	}
}
