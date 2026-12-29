package main

// Slim startup keeps a small global table. Other primitives live in
// one-level modules. -L joy1 re-exports the old flat names.

var coreGlobals = map[string]bool{
	// stack and control
	"id": true, "dup": true, "dupd": true, "swap": true, "swapd": true,
	"pop": true, "popd": true,
	"rollup": true, "rolldown": true, "rotate": true,
	"rollupd": true, "rolldownd": true, "rotated": true,
	"stack": true, "unstack": true, "conts": true,
	"choice": true, "i": true, "dip": true, "ifte": true, "branch": true, "while": true,
	"cons": true, "first": true, "rest": true, "swons": true,
	// integer arithmetic, comparisons, boolean words
	"+": true, "-": true, "*": true, "/": true,
	"plus": true, "minus": true, "mul": true,
	"rem": true, "div": true, "sign": true, "neg": true, "abs": true,
	"succ": true, "pred": true, "max": true, "min": true, "maxint": true,
	"=": true, "!=": true, "<": true, ">": true, "<=": true, ">=": true,
	"equal": true, "compare": true,
	"geql": true, "leql": true, "greater": true, "less": true, "neql": true,
	"and": true, "or": true, "xor": true, "not": true,
	"true": true, "false": true, "null": true,
	// type predicates
	"integer": true, "char": true, "float": true, "string": true,
	"list": true, "set": true, "file": true, "logical": true,
	"user": true, "leaf": true,
	// startup
	"include": true,
}

var primModule = map[string]string{
	"acos": "math", "asin": "math", "atan": "math", "atan2": "math",
	"ceil": "math", "cos": "math", "cosh": "math", "exp": "math",
	"floor": "math", "frexp": "math", "ldexp": "math",
	"log": "math", "log10": "math", "modf": "math", "pow": "math",
	"sin": "math", "sinh": "math", "sqrt": "math", "tan": "math", "tanh": "math",
	"trunc": "math", "strtod": "math", "rand": "math", "srand": "math",

	"clock": "chrono", "time": "chrono", "localtime": "chrono", "gmtime": "chrono",
	"mktime": "chrono", "strftime": "chrono",

	"put": "io", "putch": "io", "putchars": "io", "get": "io",
	"stdin": "io", "stdout": "io", "stderr": "io", "evals": "io",
	"fopen": "io", "fclose": "io", "feof": "io", "ferror": "io", "fflush": "io",
	"fgetch": "io", "fgets": "io", "fput": "io", "fputch": "io",
	"fputchars": "io", "fputstring": "io", "fread": "io",
	"fremove": "io", "frename": "io", "fseek": "io", "ftell": "io", "fwrite": "io",

	"system": "sys", "getenv": "sys", "argc": "sys", "argv": "sys",
	"abort": "sys", "quit": "sys", "gc": "sys",

	"term-flag": "term", "term-raw": "term", "term-restore": "term",
	"term-setflag": "term", "term-size": "term", "term-suspend": "term",

	"debugframe": "dbg", "debugforce": "dbg", "debugerror": "dbg",

	"uncons": "agg", "unswons": "agg", "concat": "agg", "enconcat": "agg",
	"size": "agg", "small": "agg", "take": "agg", "drop": "agg",
	"at": "agg", "of": "agg", "in": "agg", "has": "agg", "setsize": "agg",

	"map": "comb", "step": "comb", "fold": "comb", "filter": "comb",
	"split": "comb", "some": "comb", "all": "comb",
	"linrec": "comb", "binrec": "comb", "genrec": "comb", "tailrec": "comb",
	"primrec": "comb", "treerec": "comb", "treegenrec": "comb", "treestep": "comb",
	"times": "comb", "infra": "comb", "x": "comb",
	"unary": "comb", "unary2": "comb", "unary3": "comb", "unary4": "comb",
	"binary": "comb", "ternary": "comb", "nullary": "comb",
	"app1": "comb", "app2": "comb", "app3": "comb", "app4": "comb",
	"app11": "comb", "app12": "comb",
	"cleave": "comb", "construct": "comb",
	"ifchar": "comb", "iffile": "comb", "iffloat": "comb", "ifinteger": "comb",
	"iflist": "comb", "iflogical": "comb", "ifset": "comb", "ifstring": "comb",
	"opcase": "comb", "case": "comb", "cond": "comb",
	"condlinrec": "comb", "condnestrec": "comb",

	"ord": "str", "chr": "str", "strtol": "str",
	"strtolist": "str", "listtostr": "str",
	"format": "str", "formatf": "str",

	"help": "sys", "helpdetail": "sys", "intern": "sys", "body": "sys",
	"name": "sys", "undefs": "sys", "manual_list": "sys",
	"symtabindex": "sys", "symtabmax": "sys", "_": "sys",

	"setopt": "sys", "getopt": "sys",
}

var builtinModules = []string{
	"math", "chrono", "io", "sys", "term", "dbg", "agg", "comb", "str",
}

func internalPrimitive(name string) bool {
	if name == "" || name[0] == ' ' {
		return true
	}
	return len(name) >= 2 && name[0] == '_' && name[1] == '_'
}

func primHome(name string) string {
	if internalPrimitive(name) || coreGlobals[name] {
		return ""
	}
	return primModule[name]
}

func ensureModule(ec *EC, name string) *Entry {
	if e, ok := ec.Globals[name]; ok {
		return e
	}
	e := &Entry{Name: name, IsModule: true}
	ec.SymTab = append(ec.SymTab, e)
	ec.Globals[name] = e
	ec.SymTabIndex = len(ec.SymTab)
	return e
}

func addModuleField(mod *Entry, field *Entry) {
	if mod.ModuleFields == nil {
		mod.ModuleFields = field
		return
	}
	p := mod.ModuleFields
	for {
		if p.Name == field.Name {
			p.Proc = field.Proc
			return
		}
		if p.Next == nil {
			p.Next = field
			return
		}
		p = p.Next
	}
}

func moduleField(ec *EC, module, name string) *Entry {
	mod := ec.Globals[module]
	if mod == nil {
		return nil
	}
	for p := mod.ModuleFields; p != nil; p = p.Next {
		if p.Name == name {
			return p
		}
	}
	return nil
}

// primitiveEntry finds the builtin for name, including a module field.
// A later DEFINE of the same global name is ignored, so the debug swap
// still reaches the primitive.
func primitiveEntry(ec *EC, name string) *Entry {
	if mod := primModule[name]; mod != "" {
		return moduleField(ec, mod, name)
	}
	return ec.Globals[name]
}

// resolveEntry follows a joy1 re-export to the module primitive.
func resolveEntry(e *Entry) *Entry {
	for e != nil && e.Alias != nil {
		e = e.Alias
	}
	return e
}

func registerOptable(ec *EC) {
	for _, name := range builtinModules {
		ensureModule(ec, name)
	}
	for _, op := range optable {
		if op.name == "" {
			break
		}
		home := primHome(op.name)
		if home == "" {
			if e, ok := ec.Globals[op.name]; ok {
				if e.IsModule {
					continue
				}
				e.Proc = op.proc
				continue
			}
			e := &Entry{Name: op.name, Proc: op.proc}
			ec.SymTab = append(ec.SymTab, e)
			ec.Globals[op.name] = e
			continue
		}
		mod := ensureModule(ec, home)
		addModuleField(mod, &Entry{Name: op.name, Proc: op.proc})
	}
	ec.FirstLibra = len(ec.SymTab)
	ec.SymTabIndex = len(ec.SymTab)
}
